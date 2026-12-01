#import "NativeEngineBridge.h"
#import "NativeEngineValues.h"
#import <UIKit/UIKit.h>
#import <CoreFoundation/CoreFoundation.h>
#import <TargetConditionals.h>
#import <objc/message.h>
#import <objc/runtime.h>
#import <dlfcn.h>
#import <mach-o/dyld.h>
#import <mach-o/loader.h>
#import <mach/machine.h>
#import <fcntl.h>
#import <unistd.h>
#import <sys/stat.h>
#import <errno.h>
#import <math.h>

// These hooks are optional only for programs that contain no QA provider action.
extern BOOL CherriRegisterNativeTestActions(NSError **) __attribute__((weak_import));
extern void CherriSetNativeTestActionObserver(void (^)(id,id,id,NSError *)) __attribute__((weak_import));
extern NSDictionary *CherriNativeTestActionProviderEvidence(NSError **) __attribute__((weak_import));

static NSString *stringOrEmpty(const char *value) {
    return value ? [NSString stringWithUTF8String:value] : @"";
}
static NSDictionary *loadedImageMetadata(NSString *imagePath) {
    uint32_t count = _dyld_image_count();
    if (count > 20000) return @{@"matched":@NO, @"error":@"image-count-bound"};
    for (uint32_t index = 0; index < count; index++) {
        NSString *name = stringOrEmpty(_dyld_get_image_name(index));
        if (![name isEqualToString:imagePath]) continue;
        const struct mach_header *header = _dyld_get_image_header(index);
        if (!header || header->magic != MH_MAGIC_64 || header->ncmds > 4096 ||
            header->sizeofcmds > 4 * 1024 * 1024)
            return @{@"matched":@YES, @"error":@"unobserved-image-layout", @"path":name};
        const uint8_t *cursor = (const uint8_t *)header + sizeof(struct mach_header_64);
        const uint8_t *end = cursor + header->sizeofcmds;
        NSMutableArray *platforms = [NSMutableArray array];
        NSMutableArray *uuids = [NSMutableArray array];
        for (uint32_t commandIndex = 0; commandIndex < header->ncmds; commandIndex++) {
            if (cursor + sizeof(struct load_command) > end)
                return @{@"matched":@YES, @"error":@"load-command-bounds", @"path":name};
            const struct load_command *command = (const struct load_command *)cursor;
            if (command->cmdsize < sizeof(struct load_command) || cursor + command->cmdsize > end)
                return @{@"matched":@YES, @"error":@"load-command-size", @"path":name};
            if (command->cmd == LC_BUILD_VERSION && command->cmdsize >= sizeof(struct build_version_command)) {
                const struct build_version_command *version = (const struct build_version_command *)command;
                [platforms addObject:@{@"platform":@(version->platform),
                    @"minimumOS":@(version->minos), @"sdk":@(version->sdk),
                    @"isIOSSimulator":(version->platform == PLATFORM_IOSSIMULATOR ? @YES : @NO)}];
            }
            if (command->cmd == LC_UUID && command->cmdsize >= sizeof(struct uuid_command)) {
                const struct uuid_command *uuid = (const struct uuid_command *)command;
                [uuids addObject:[[NSUUID alloc] initWithUUIDBytes:uuid->uuid].UUIDString];
            }
            cursor += command->cmdsize;
        }
        return @{@"matched":@YES, @"path":name, @"cpuType":@(header->cputype),
            @"cpuSubtype":@(header->cpusubtype), @"platforms":platforms, @"uuids":uuids};
    }
    return @{@"matched":@NO, @"path":imagePath};
}

static const NSUInteger CherriTraceByteLimit = 64 * 1024 * 1024;
static const NSUInteger CherriTraceEventLimit = 16384;
static char CherriChildControllerObservation;
static char CherriDelegateObservation;

static void CherriRequire(BOOL condition, NSString *code) {
    if (!condition) @throw [NSException exceptionWithName:@"CherriStoredWorkflowObservation"
                                                 reason:code userInfo:nil];
}
static NSError *CherriExceptionError(NSException *exception) {
    return [NSError errorWithDomain:@"CherriStoredWorkflowObservation" code:1
        userInfo:@{NSLocalizedDescriptionKey:exception.reason ?: exception.name}];
}
static id CherriErrorObject(NSError *error) {
    return error ? @{@"nativeClass":NSStringFromClass(error.class), @"domain":error.domain,
                     @"code":@(error.code), @"message":error.localizedDescription ?: @""} : NSNull.null;
}
static BOOL CherriMatches(NSString *value, NSString *pattern) {
    return [value isKindOfClass:NSString.class] &&
        [value rangeOfString:pattern options:NSRegularExpressionSearch].location != NSNotFound;
}
static void CherriObjectMethod(id object, SEL selector, NSUInteger argumentCount) {
    CherriRequire(object != nil, @"MISSING_NATIVE_RECEIVER");
    Method m = class_getInstanceMethod(object_getClass(object), selector);
    CherriRequire(m && method_getNumberOfArguments(m) == argumentCount, @"NATIVE_METHOD_ARGUMENT_SHAPE");
    char *result = method_copyReturnType(m);
    BOOL valid = result && result[0] == '@';
    free(result);
    CherriRequire(valid, @"NATIVE_METHOD_RETURN_SHAPE");
}
static id CherriGet(id object, NSString *name) {
    SEL selector = NSSelectorFromString(name);
    CherriObjectMethod(object, selector, 2);
    return ((id (*)(id,SEL))objc_msgSend)(object,selector);
}
static id CherriOne(id object, NSString *name, id value) {
    SEL selector = NSSelectorFromString(name);
    CherriObjectMethod(object,selector,3);
    return ((id (*)(id,SEL,id))objc_msgSend)(object,selector,value);
}
static void CherriSet(id object, NSString *name, id value) {
    SEL selector = NSSelectorFromString(name);
    Method method = class_getInstanceMethod(object_getClass(object),selector);
    CherriRequire(method && method_getNumberOfArguments(method)==3, @"NATIVE_SETTER_ARGUMENT_SHAPE");
    char *type=method_copyReturnType(method);
    BOOL valid=type && type[0]=='v'; free(type);
    CherriRequire(valid, @"NATIVE_SETTER_RETURN_SHAPE");
    ((void (*)(id,SEL,id))objc_msgSend)(object,selector,value);
}
static BOOL CherriBoolean(id object, NSString *name) {
    SEL selector=NSSelectorFromString(name);
    Method method=class_getInstanceMethod(object_getClass(object),selector);
    CherriRequire(method && method_getNumberOfArguments(method)==2, @"NATIVE_BOOL_GETTER");
    char *type=method_copyReturnType(method);
    BOOL valid=type && (type[0]=='B' || type[0]=='c'); free(type);
    CherriRequire(valid, @"NATIVE_BOOL_TYPE");
    return ((BOOL (*)(id,SEL))objc_msgSend)(object,selector);
}
static void CherriVoid(id object, NSString *name) {
    SEL selector=NSSelectorFromString(name);
    Method method=class_getInstanceMethod(object_getClass(object),selector);
    CherriRequire(method && method_getNumberOfArguments(method)==2, @"NATIVE_VOID_METHOD");
    char *type=method_copyReturnType(method); BOOL valid=type && type[0]=='v';free(type);
    CherriRequire(valid, @"NATIVE_VOID_TYPE");
    ((void (*)(id,SEL))objc_msgSend)(object,selector);
}
static void CherriWriteFD(int fd, NSData *bytes) {
    const uint8_t *buffer=bytes.bytes; NSUInteger offset=0;
    while (offset<bytes.length) {
        ssize_t n=write(fd,buffer+offset,bytes.length-offset);
        if (n<0 && errno==EINTR) continue;
        CherriRequire(n>0, @"ORIGINAL_STREAM_WRITE");
        offset+=(NSUInteger)n;
    }
}
static NSData *CherriJSON(id object) {
    NSError *error=nil;
    NSData *data=[NSJSONSerialization dataWithJSONObject:object options:NSJSONWritingSortedKeys error:&error];
    CherriRequire(data != nil && data.length<=2*1024*1024, @"ORIGINAL_JSON_BYTES");
    NSMutableData *line=[data mutableCopy];[line appendBytes:"\n" length:1];return line;
}
static void CherriWriteOriginal(NSURL *url, NSData *bytes) {
    int fd=open(url.fileSystemRepresentation,O_WRONLY|O_CREAT|O_EXCL|O_NOFOLLOW,0600);
    CherriRequire(fd>=0, @"CREATE_ONLY_ORIGINAL");
    @try { CherriWriteFD(fd,bytes);CherriRequire(fsync(fd)==0, @"SYNC_ORIGINAL"); }
    @finally { close(fd); }
}
static NSData *CherriReadFile(NSURL *url, NSUInteger maximum) {
    int fd=open(url.fileSystemRepresentation,O_RDONLY|O_NOFOLLOW);
    CherriRequire(fd>=0, @"ORIGINAL_FILE_OPEN");
    @try {
        struct stat before,after;
        CherriRequire(fstat(fd,&before)==0 && S_ISREG(before.st_mode) && before.st_nlink==1 &&
                      before.st_size>=0 && (uint64_t)before.st_size<=maximum, @"ORIGINAL_FILE_BOUNDS");
        NSMutableData *data=[NSMutableData dataWithLength:(NSUInteger)before.st_size];
        uint8_t *buffer=data.mutableBytes;NSUInteger offset=0;
        while (offset<data.length) {
            ssize_t n=read(fd,buffer+offset,data.length-offset);
            if (n<0 && errno==EINTR) continue;
            CherriRequire(n>0, @"ORIGINAL_FILE_SHORT_READ");offset+=(NSUInteger)n;
        }
        CherriRequire(fstat(fd,&after)==0 && before.st_dev==after.st_dev &&
            before.st_ino==after.st_ino && before.st_size==after.st_size &&
            before.st_mtimespec.tv_sec==after.st_mtimespec.tv_sec &&
            before.st_mtimespec.tv_nsec==after.st_mtimespec.tv_nsec &&
            before.st_ctimespec.tv_sec==after.st_ctimespec.tv_sec &&
            before.st_ctimespec.tv_nsec==after.st_ctimespec.tv_nsec, @"ORIGINAL_FILE_CHANGED");
        return data;
    } @finally { close(fd); }
}
static NSData *CherriReadPinned(NSDictionary *pin, NSURL *runDirectory, NSUInteger maximum) {
    CherriRequire([pin isKindOfClass:NSDictionary.class] &&
        [[NSSet setWithArray:pin.allKeys] isEqual:[NSSet setWithArray:@[@"path",@"bytes",@"sha256"]]],
        @"EXACT_ORIGINAL_PIN_KEYS");
    NSString *path=pin[@"path"];
    CherriRequire([path isKindOfClass:NSString.class] && path.length>0 &&
        [path isEqualToString:path.stringByStandardizingPath] && ![path.pathComponents containsObject:@".."],
        @"ORIGINAL_PIN_PATH");
    NSURL *url=path.isAbsolutePath ? [NSURL fileURLWithPath:path] :
        [runDirectory URLByAppendingPathComponent:path];
    NSString *prefix=[runDirectory.path stringByAppendingString:@"/"];
    CherriRequire([url.path hasPrefix:prefix] &&
        [url.path isEqualToString:url.URLByResolvingSymlinksInPath.path], @"ORIGINAL_PIN_CONTAINMENT");
    CherriRequire(CherriMatches(pin[@"sha256"],@"^[0-9a-f]{64}$") &&
        [pin[@"bytes"] isKindOfClass:NSNumber.class] &&
        CFGetTypeID((__bridge CFTypeRef)pin[@"bytes"])!=CFBooleanGetTypeID(), @"ORIGINAL_PIN_TYPES");
    NSData *bytes=CherriReadFile(url,maximum);
    CherriRequire(bytes.length==[pin[@"bytes"] unsignedLongLongValue] &&
        [CherriNativeSHA256(bytes) isEqual:pin[@"sha256"]], @"ORIGINAL_PIN_BYTES");
    return bytes;
}

// Block descriptor layout is the Clang Apple Block ABI. The native block's
// own signature decides how it is called; an unobserved signature is rejected.
// https://clang.llvm.org/docs/Block-ABI-Apple.html
static NSString *CherriBlockSignature(id block) {
    struct CherriBlockLayout { void *isa; int flags; int reserved; void *invoke; const void *descriptor; };
    const struct CherriBlockLayout *layout=(__bridge const void *)block;
    CherriRequire(block && layout->descriptor && (layout->flags & (1<<30)), @"NATIVE_BLOCK_HAS_NO_SIGNATURE");
    const uint8_t *descriptor=layout->descriptor;
    descriptor+=2*sizeof(unsigned long);
    if (layout->flags & (1<<25)) descriptor+=2*sizeof(void *);
    const char *signature=*(const char * const *)descriptor;
    CherriRequire(signature && strnlen(signature,1024)<1024, @"NATIVE_BLOCK_SIGNATURE_BOUND");
    return [NSString stringWithUTF8String:signature];
}
static void CherriCompleteNormal(id completion) {
    NSString *encoding=CherriBlockSignature(completion);
    NSMethodSignature *signature=[NSMethodSignature signatureWithObjCTypes:encoding.UTF8String];
    CherriRequire(signature && strcmp(signature.methodReturnType,"v")==0, @"UNSUPPORTED_NATIVE_COMPLETION_RETURN");
    if (signature.numberOfArguments==1) {
        ((void (^)(void))completion)();
        return;
    }
    if (signature.numberOfArguments==2 &&
        strcmp([signature getArgumentTypeAtIndex:1],"@\"NSError\"")==0) {
        ((void (^)(NSError *))completion)(nil);
        return;
    }
    CherriRequire(NO,[@"UNSUPPORTED_NATIVE_COMPLETION_SIGNATURE:" stringByAppendingString:encoding]);
}

@protocol CherriObservedNativeUIKitHost <NSObject>
- (instancetype)initWithView:(UIView *)view viewController:(UIViewController *)controller;
@end

@class CherriNativeFrame;
// The SQLite cached action count is metadata. Current import observations retain
// its value and the separately decoded stored count; no original is projected
// down to the historical schema. Runtime identity still comes from the actual
// stored WorkflowKit reference and complete action graph below.
static BOOL CherriExactKeys(id value, NSArray<NSString *> *keys) {
    return [value isKindOfClass:NSDictionary.class] &&
        [[NSSet setWithArray:[value allKeys]] isEqual:[NSSet setWithArray:keys]];
}
static BOOL CherriBoundedInteger(id value, long long minimum, long long maximum) {
    return [value isKindOfClass:NSNumber.class] &&
        CFGetTypeID((__bridge CFTypeRef)value)!=CFBooleanGetTypeID() &&
        !CFNumberIsFloatType((__bridge CFNumberRef)value) &&
        [value longLongValue]>=minimum && [value longLongValue]<=maximum;
}
static NSData *CherriImportUTF8(id value, NSUInteger maximum) {
    CherriRequire([value isKindOfClass:NSString.class], @"IMPORT_EVIDENCE_STRING");
    NSData *data=[value dataUsingEncoding:NSUTF8StringEncoding];
    CherriRequire(data && data.length<=maximum, @"IMPORT_EVIDENCE_BYTES");
    return data;
}
static id CherriImportJSON(NSData *data) {
    NSError *error=nil;
    id value=[NSJSONSerialization JSONObjectWithData:data options:0 error:&error];
    CherriRequire(value && !error, @"IMPORT_EVIDENCE_JSON");
    return value;
}
static BOOL CherriImportSamePlist(id left, id right) {
    NSError *error=nil;
    return CherriNativePlistsEqual(left,right,&error) && !error;
}
static NSArray *CherriImportModelSurface(id encoded, NSArray *original, NSArray *nativeActions, NSString *surface,
                                        BOOL version2, NSMutableArray *differences) {
    NSData *data=[[NSData alloc] initWithBase64EncodedString:encoded options:0];
    CherriRequire(data && data.length>0 && data.length<=16*1024*1024,
                  @"IMPORT_MODEL_PLIST_BYTES");
    NSError *error=nil;
    id value=[NSPropertyListSerialization propertyListWithData:data
        options:NSPropertyListImmutable format:NULL error:&error];
    CherriRequire([value isKindOfClass:NSArray.class] && [value count]==original.count && !error,
                  @"IMPORT_MODEL_SURFACE_COUNT");
    for (NSUInteger index=0;index<original.count;index++) {
        id expected=original[index], actual=value[index];
        if (CherriImportSamePlist(expected,actual)) continue;
        // This is the existing model/2 representation rule, and only that rule.
        CherriRequire(version2 && [expected isKindOfClass:NSDictionary.class] &&
            [actual isKindOfClass:NSDictionary.class] &&
            [expected[@"WFWorkflowActionIdentifier"] isEqual:@"is.workflow.actions.nothing"] &&
            [nativeActions[index][@"class"] isEqual:@"WFNothingAction"] &&
            !expected[@"WFWorkflowActionParameters"] &&
            [actual[@"WFWorkflowActionParameters"] isKindOfClass:NSDictionary.class] &&
            [actual[@"WFWorkflowActionParameters"] count]==0,
            @"IMPORT_MODEL_SURFACE_DIFFERS");
        NSMutableDictionary *normalized=[actual mutableCopy];
        [normalized removeObjectForKey:@"WFWorkflowActionParameters"];
        CherriRequire(CherriImportSamePlist(expected,normalized), @"IMPORT_MODEL_NON_NOTHING_DIFFERENCE");
        [differences addObject:@{@"surface":surface,@"index":@(index),
            @"rule":@"wf-nothing-absent-parameters-to-empty/1"}];
    }
    return value;
}
static void CherriValidateCountModel(NSDictionary *record, NSDictionary *context, NSArray *actions) {
    NSDictionary *proof=record[@"nativeActionModel"];
    NSArray *base=@[@"schema",@"context",@"rowId",@"workflowUUID",@"actionsBlobSHA256",
        @"actionsBlobBytes",@"actionsTypedSHA256",@"configOriginal",@"buildReceiptOriginal",
        @"configSHA256",@"argv",@"startedUTC",@"completedUTC",@"exitCode",@"timedOut",
        @"parentReaped",@"stdout",@"stderr",@"stdoutSHA256",@"stderrSHA256",@"stdoutFile",
        @"stderrFile",@"actionsFile",@"unsignedFile"];
    BOOL version2=[proof[@"schema"] isEqual:@"cherri-native-action-model-evidence/2"];
    NSArray *fields=version2 ? [base arrayByAddingObjectsFromArray:
        @[@"actionsPlistBase64",@"probeTimeoutSeconds",@"probeElapsedSeconds"]] : base;
    CherriRequire(CherriExactKeys(proof,fields) &&
        (version2 || [proof[@"schema"] isEqual:@"cherri-native-action-model-evidence/1"]) &&
        CherriImportSamePlist(proof[@"context"],context), @"IMPORT_MODEL_EXACT_EVIDENCE");
    for (NSString *key in @[@"rowId",@"workflowUUID",@"actionsBlobSHA256",@"actionsBlobBytes",@"actionsTypedSHA256"])
        CherriRequire(CherriImportSamePlist(proof[key],record[key]), @"IMPORT_MODEL_RECORD_JOIN");
    CherriRequire(CherriMatches(context[@"nativeProbeConfigSHA256"],@"^[0-9a-f]{64}$") &&
        [proof[@"configSHA256"] isEqual:context[@"nativeProbeConfigSHA256"]] &&
        CherriBoundedInteger(proof[@"exitCode"],0,0) &&
        proof[@"timedOut"]==(__bridge id)kCFBooleanFalse &&
        proof[@"parentReaped"]==(__bridge id)kCFBooleanTrue, @"IMPORT_MODEL_PROCESS_JOIN");
    NSData *configBytes=CherriImportUTF8(proof[@"configOriginal"],65536);
    NSData *buildBytes=CherriImportUTF8(proof[@"buildReceiptOriginal"],65536);
    CherriRequire([CherriNativeSHA256(configBytes) isEqual:proof[@"configSHA256"]],
                  @"IMPORT_MODEL_CONFIG_HASH");
    NSDictionary *config=CherriImportJSON(configBytes), *build=CherriImportJSON(buildBytes);
    NSArray *configFields=@[@"schema",@"executablePath",@"executableSHA256",@"sourcePath",
        @"sourceSHA256",@"sourceCommitSha",@"buildReceiptPath",@"buildReceiptSHA256"];
    if (version2) configFields=[configFields arrayByAddingObjectsFromArray:@[@"modelSchema",@"resourceProfile"]];
    CherriRequire(CherriExactKeys(config,configFields) &&
        [config[@"schema"] isEqual:version2 ? @"cherri-native-action-model-probe-config/2" :
                                             @"cherri-native-action-model-probe-config/1"] &&
        [CherriNativeSHA256(buildBytes) isEqual:config[@"buildReceiptSHA256"]],
        @"IMPORT_MODEL_BUILD_HASH");
    CherriRequire(CherriExactKeys(build,@[@"schema",@"sourceCommitSha",@"sourceSHA256",
        @"executableSHA256",@"platform",@"argv",@"sdkPath",@"exitCode"]) &&
        [build[@"schema"] isEqual:@"cherri-native-action-model-probe-build/1"] &&
        [build[@"platform"] isEqual:@"darwin"] && CherriBoundedInteger(build[@"exitCode"],0,0),
        @"IMPORT_MODEL_BUILD_IDENTITY");
    for (NSString *key in @[@"sourceCommitSha",@"sourceSHA256",@"executableSHA256"])
        CherriRequire([build[key] isEqual:config[key]], @"IMPORT_MODEL_BUILD_JOIN");
    for (NSString *key in @[@"sourceSHA256",@"executableSHA256",@"buildReceiptSHA256"])
        CherriRequire(CherriMatches(config[key],@"^[0-9a-f]{64}$"), @"IMPORT_MODEL_BUILD_PIN");
    CherriRequire(CherriMatches(config[@"sourceCommitSha"],@"^[0-9a-f]{40}$"),
                  @"IMPORT_MODEL_SOURCE_IDENTITY");
    if (version2) {
        CherriRequire([config[@"modelSchema"] isEqual:@"cherri-native-action-model/2"] &&
            CherriImportSamePlist(config[@"resourceProfile"],@{@"schema":@"cherri-actionkit-initialization-budget/1",
                @"nativeProbeSeconds":@12,@"observationSeconds":@16}), @"IMPORT_MODEL_FIXED_PROFILE");
        for (NSString *key in @[@"probeTimeoutSeconds",@"probeElapsedSeconds"])
            CherriRequire([proof[key] isKindOfClass:NSNumber.class] &&
                CFGetTypeID((__bridge CFTypeRef)proof[key])!=CFBooleanGetTypeID() &&
                isfinite([proof[key] doubleValue]), @"IMPORT_MODEL_REAL_CLOCK");
        CherriRequire([proof[@"probeTimeoutSeconds"] doubleValue]>0 &&
            [proof[@"probeTimeoutSeconds"] doubleValue]<=12 &&
            [proof[@"probeElapsedSeconds"] doubleValue]>=0 &&
            [proof[@"probeElapsedSeconds"] doubleValue]<=[proof[@"probeTimeoutSeconds"] doubleValue],
            @"IMPORT_MODEL_FIXED_DEADLINE");
        NSData *stored=[[NSData alloc] initWithBase64EncodedString:proof[@"actionsPlistBase64"] options:0];
        CherriRequire(stored && stored.length==[record[@"actionsBlobBytes"] unsignedIntegerValue] &&
            [CherriNativeSHA256(stored) isEqual:record[@"actionsBlobSHA256"]], @"IMPORT_MODEL_STORED_BYTES");
        NSError *error=nil;
        id decoded=[NSPropertyListSerialization propertyListWithData:stored options:NSPropertyListImmutable format:NULL error:&error];
        CherriRequire(!error && CherriImportSamePlist(decoded,actions), @"IMPORT_MODEL_STORED_GRAPH");
    }
    NSData *stdoutBytes=CherriImportUTF8(proof[@"stdout"],16*1024*1024);
    NSData *stderrBytes=CherriImportUTF8(proof[@"stderr"],16*1024*1024);
    CherriRequire([CherriNativeSHA256(stdoutBytes) isEqual:proof[@"stdoutSHA256"]] &&
        [CherriNativeSHA256(stderrBytes) isEqual:proof[@"stderrSHA256"]], @"IMPORT_MODEL_STREAM_HASHES");
    NSDictionary *model=CherriImportJSON(stdoutBytes);
    NSArray *modelFields=@[@"schema",@"actionsBlobSHA256",@"unsignedSHA256",@"nativeDecodedActionCount",
        @"nativeActions",@"nativeSerializedActionsEqualStored",@"nativeFileActionCount",
        @"nativeRecordPayloadCount",@"nativeSerializedActionsPlistBase64",@"nativeRecordActionsPlistBase64",
        @"deviceUdid",@"operatingSystemVersion"];
    if (version2) modelFields=[modelFields arrayByAddingObjectsFromArray:
        @[@"nativeRecordActionsEqualStored",@"representationDifferences"]];
    CherriRequire(CherriExactKeys(model,modelFields) &&
        [model[@"schema"] isEqual:version2 ? @"cherri-native-action-model/2" : @"cherri-native-action-model/1"] &&
        [model[@"deviceUdid"] isEqual:context[@"deviceUdid"]] &&
        [model[@"actionsBlobSHA256"] isEqual:record[@"actionsBlobSHA256"]] &&
        [model[@"unsignedSHA256"] isEqual:context[@"unsignedSHA256"]], @"IMPORT_MODEL_OUTPUT_JOIN");
    for (NSString *key in @[@"nativeDecodedActionCount",@"nativeFileActionCount",@"nativeRecordPayloadCount"])
        CherriRequire(CherriBoundedInteger(model[key],actions.count,actions.count), @"IMPORT_MODEL_DECODED_COUNT");
    NSArray *identifiers=record[@"actionIdentifiers"], *nativeActions=model[@"nativeActions"];
    CherriRequire([identifiers isKindOfClass:NSArray.class] && identifiers.count==actions.count &&
        [nativeActions isKindOfClass:NSArray.class] && nativeActions.count==actions.count, @"IMPORT_MODEL_ACTION_INVENTORY");
    NSMutableArray *differences=[NSMutableArray array];
    NSArray *recordActions=CherriImportModelSurface(model[@"nativeRecordActionsPlistBase64"],actions,nativeActions,
        @"nativeRecordActions",version2,differences);
    NSArray *serialized=CherriImportModelSurface(model[@"nativeSerializedActionsPlistBase64"],actions,nativeActions,
        @"nativeSerializedActions",version2,differences);
    CherriRequire(model[@"nativeSerializedActionsEqualStored"]==
        (CherriImportSamePlist(serialized,actions) ? (__bridge id)kCFBooleanTrue : (__bridge id)kCFBooleanFalse),
        @"IMPORT_MODEL_SERIALIZATION_FLAG");
    if (version2)
        CherriRequire(model[@"nativeRecordActionsEqualStored"]==
            (CherriImportSamePlist(recordActions,actions) ? (__bridge id)kCFBooleanTrue : (__bridge id)kCFBooleanFalse) &&
            CherriImportSamePlist(model[@"representationDifferences"],differences),
            @"IMPORT_MODEL_REPRESENTATION_INVENTORY");
    for (NSUInteger i=0;i<actions.count;i++) {
        NSDictionary *action=nativeActions[i];
        CherriRequire(CherriExactKeys(action,@[@"class",@"identifier",@"serializedEqualToStored"]) &&
            CherriMatches(action[@"class"],@"^[A-Za-z_][A-Za-z0-9_.$]{0,255}$") &&
            ![action[@"class"] isEqual:@"WFAction"] &&
            [[action[@"class"] lowercaseString] rangeOfString:@"missing"].location==NSNotFound &&
            [identifiers[i] isEqual:actions[i][@"WFWorkflowActionIdentifier"]] &&
            [action[@"identifier"] isEqual:identifiers[i]] &&
            action[@"serializedEqualToStored"]==
                (CherriImportSamePlist(serialized[i],actions[i]) ? (__bridge id)kCFBooleanTrue : (__bridge id)kCFBooleanFalse),
            @"IMPORT_MODEL_EVERY_ACTION_IDENTITY");
    }
}
static void CherriValidateImportedCounts(NSDictionary *record, NSDictionary *context, NSArray *actions) {
    NSArray *old=@[@"rowId",@"name",@"workflowUUID",@"actionRowId",@"actionCount",@"hidden",@"tombstoned",
        @"createdUTC",@"modifiedUTC",@"actionsBlobSHA256",@"actionsBlobBytes",@"actionsOriginalFile",
        @"actionsTypedSHA256",@"actionsMatchUnsigned"];
    if (CherriExactKeys(record,old)) {
        CherriRequire(CherriBoundedInteger(record[@"actionCount"],actions.count,actions.count),
                      @"ORIGINAL_ACTION_GRAPH");
        return;
    }
    NSArray *current=[old arrayByAddingObjectsFromArray:@[@"cachedActionCount",@"storedActionCount",
        @"expectedActionCount",@"cachedActionCountMatchesStored",@"countValidation"]];
    BOOL mismatch=record[@"cachedActionCountMatchesStored"]==(__bridge id)kCFBooleanFalse;
    if (mismatch) current=[current arrayByAddingObjectsFromArray:@[@"actionIdentifiers",@"nativeActionModel"]];
    CherriRequire(CherriExactKeys(record,current) &&
        CherriBoundedInteger(record[@"actionCount"],0,5000) &&
        CherriBoundedInteger(record[@"cachedActionCount"],0,5000) &&
        CherriImportSamePlist(record[@"actionCount"],record[@"cachedActionCount"]) &&
        CherriBoundedInteger(record[@"storedActionCount"],actions.count,actions.count) &&
        CherriBoundedInteger(record[@"expectedActionCount"],actions.count,actions.count),
        @"CURRENT_IMPORTED_ACTION_COUNTS");
    BOOL equal=[record[@"cachedActionCount"] unsignedIntegerValue]==actions.count;
    CherriRequire(record[@"cachedActionCountMatchesStored"]==
        (equal ? (__bridge id)kCFBooleanTrue : (__bridge id)kCFBooleanFalse) &&
        [record[@"countValidation"] isEqual:equal ? @"CACHED_MATCHES_STORED" :
            @"NATIVE_ACTION_MODEL_CONFIRMED_METADATA_DISCREPANCY"], @"CURRENT_IMPORTED_COUNT_VALIDATION");
    if (!equal) CherriValidateCountModel(record,context,actions);
}

@interface CherriNativeStoredWorkflowEngine ()
@property(nonatomic) NSDictionary *request;
@property(nonatomic) NSDictionary *context;
@property(nonatomic) NSURL *runDirectory;
@property(nonatomic) NSURL *directory;
@property(nonatomic) NSString *prefix;
@property(nonatomic) NSArray *originalActions;
@property(nonatomic) BOOL dedicated53;
@property(nonatomic) NSDictionary *workflowRegistry;
@property(nonatomic) NSDictionary<NSString *,NSArray *> *originalActionsByRole;
@property(nonatomic) NSDictionary<NSString *,NSDictionary *> *storedActionsPinsByRole;
@property(nonatomic) id database;
@property(nonatomic) id rootController;
@property(nonatomic) id nativeUserInterface;
@property(nonatomic) NSDictionary *nativeUserInterfaceFacts;
@property(nonatomic) NSMapTable *framesByController;
@property(nonatomic) NSMutableArray<CherriNativeFrame *> *frames;
@property(nonatomic) CherriNativeValueEncoder *encoder;
@property(nonatomic) int traceFD;
@property(nonatomic) int providerFD;
@property(nonatomic) NSUInteger sequence;
@property(nonatomic) NSUInteger traceBytes;
@property(nonatomic) NSUInteger providerBytes;
@property(nonatomic) NSUInteger invocationCounter;
@property(nonatomic) BOOL terminal;
@property(nonatomic) BOOL closing;
@property(nonatomic) NSError *observationError;
@property(nonatomic) NSDictionary *storedActionsPin;
- (void)frameWillStart:(CherriNativeFrame *)frame;
- (void)prepareAction:(id)action input:(id)input frame:(CherriNativeFrame *)frame;
- (void)completeAction:(id)action error:(NSError *)error frame:(CherriNativeFrame *)frame;
- (void)finishFrame:(CherriNativeFrame *)frame error:(NSError *)error cancelled:(BOOL)cancelled;
- (void)attachChild:(id)controller parent:(CherriNativeFrame *)parent action:(id)action;
- (void)observationFailed:(NSError *)error;
- (BOOL)emptyDedicatedRole:(NSString *)role;
- (NSDictionary *)emptyDedicatedPolicyForRole:(NSString *)role;
- (NSArray *)dedicatedOriginalActionsForRole:(NSString *)role entry:(NSDictionary *)entry originals:(NSDictionary *)originals;
- (void)loadDedicatedWorkflowRegistry;
- (NSString *)dedicatedRoleForWorkflow:(id)workflow;
- (void)validateDedicatedFrameParent:(CherriNativeFrame *)frame;
@end

@interface CherriNativeFrame : NSObject
@property(nonatomic,weak) CherriNativeStoredWorkflowEngine *engine;
@property(nonatomic) id controller;
@property(nonatomic) id originalDelegate;
@property(nonatomic) NSString *frameId;
@property(nonatomic) NSString *parentFrameId;
@property(nonatomic) NSString *parentInvocationId;
@property(nonatomic) NSArray *actions;
@property(nonatomic) NSArray *originalActions;
@property(nonatomic) NSString *workflowRole;
@property(nonatomic) NSMapTable *active;
@property(nonatomic) NSHashTable *observedRunActions;
@property(nonatomic) BOOL started;
@property(nonatomic) BOOL finished;
@property(nonatomic) BOOL observingDelegate;
@property(nonatomic) BOOL restoringDelegate;
- (void)install;
- (NSArray<NSDictionary *> *)restore;
@end

@implementation CherriNativeFrame
- (BOOL)respondsToSelector:(SEL)selector {
    if (selector==NSSelectorFromString(@"userInterfaceForWorkflowController:"))
        return self.engine.nativeUserInterface != nil || [self.originalDelegate respondsToSelector:selector];
    return [super respondsToSelector:selector] || [self.originalDelegate respondsToSelector:selector];
}
- (id)forwardingTargetForSelector:(SEL)selector {
    return [self.originalDelegate respondsToSelector:selector] ? self.originalDelegate :
        [super forwardingTargetForSelector:selector];
}
- (void)install {
    self.active=[NSMapTable mapTableWithKeyOptions:NSPointerFunctionsStrongMemory|NSPointerFunctionsObjectPointerPersonality
                                    valueOptions:NSPointerFunctionsStrongMemory];
    self.observedRunActions=[NSHashTable hashTableWithOptions:NSPointerFunctionsStrongMemory|NSPointerFunctionsObjectPointerPersonality];
    self.originalDelegate=CherriGet(self.controller,@"delegate");
    CherriRequire(self.originalDelegate!=self, @"DELEGATE_RECURSION");
    [self.controller addObserver:self forKeyPath:@"delegate" options:NSKeyValueObservingOptionNew
                        context:&CherriDelegateObservation];
    self.observingDelegate=YES;self.restoringDelegate=YES;
    CherriSet(self.controller,@"setDelegate:",self);
    self.restoringDelegate=NO;
}
- (NSArray<NSDictionary *> *)restore {
    self.restoringDelegate=YES;
    NSMutableArray *errors=[NSMutableArray array];
    for (id action in self.observedRunActions) {
        @try {
            [action removeObserver:self forKeyPath:@"workflowController" context:&CherriChildControllerObservation];
        } @catch(NSException *exception) {
            [errors addObject:@{@"operation":@"remove-child-controller-observer",
                @"actualClass":NSStringFromClass([action class]),
                @"error":CherriErrorObject(CherriExceptionError(exception))}];
        }
    }
    [self.observedRunActions removeAllObjects];
    if (self.observingDelegate) {
        @try {
            [self.controller removeObserver:self forKeyPath:@"delegate" context:&CherriDelegateObservation];
            self.observingDelegate=NO;
        } @catch(NSException *exception) {
            [errors addObject:@{@"operation":@"remove-delegate-observer",
                @"error":CherriErrorObject(CherriExceptionError(exception))}];
        }
    }
    @try {
        if (CherriGet(self.controller,@"delegate")==self)
            CherriSet(self.controller,@"setDelegate:",self.originalDelegate);
        CherriRequire(CherriGet(self.controller,@"delegate")==self.originalDelegate, @"ORIGINAL_DELEGATE_NOT_RESTORED");
    } @catch(NSException *exception) {
        [errors addObject:@{@"operation":@"restore-original-delegate",
            @"error":CherriErrorObject(CherriExceptionError(exception))}];
    }
    return [errors copy];
}
- (void)observeValueForKeyPath:(NSString *)keyPath ofObject:(id)object
                       change:(NSDictionary *)change context:(void *)context {
    @try {
        if (context==&CherriChildControllerObservation) {
            id child=change[NSKeyValueChangeNewKey];
            if (child && child!=NSNull.null) [self.engine attachChild:child parent:self action:object];
        } else if (context==&CherriDelegateObservation) {
            if (!self.restoringDelegate && !self.finished) {
                id next=CherriGet(object,@"delegate");
                if (next!=self) {
                    self.originalDelegate=next;
                    self.restoringDelegate=YES;
                    CherriSet(object,@"setDelegate:",self);
                    self.restoringDelegate=NO;
                }
            }
        } else [super observeValueForKeyPath:keyPath ofObject:object change:change context:context];
    } @catch (NSException *exception) { [self.engine observationFailed:CherriExceptionError(exception)]; }
}
- (void)workflowControllerWillRun:(id)controller {
    @try {
        CherriRequire(controller==self.controller, @"FRAME_CONTROLLER_IDENTITY");
        [self.engine frameWillStart:self];
        if ([self.originalDelegate respondsToSelector:_cmd])
            ((void (*)(id,SEL,id))objc_msgSend)(self.originalDelegate,_cmd,controller);
    } @catch (NSException *exception) { [self.engine observationFailed:CherriExceptionError(exception)]; }
}
- (void)workflowController:(id)controller prepareToRunAction:(id)action
                 withInput:(id)input completionHandler:(id)completion {
    @try {
        CherriRequire(controller==self.controller, @"PREPARE_CONTROLLER_IDENTITY");
        [self.engine prepareAction:action input:input frame:self];
        if ([self.originalDelegate respondsToSelector:_cmd])
            ((void (*)(id,SEL,id,id,id,id))objc_msgSend)(self.originalDelegate,_cmd,controller,action,input,completion);
        else CherriCompleteNormal(completion);
    } @catch (NSException *exception) { [self.engine observationFailed:CherriExceptionError(exception)]; }
}
- (void)workflowController:(id)controller didRunAction:(id)action error:(NSError *)error {
    @try {
        CherriRequire(controller==self.controller, @"COMPLETION_CONTROLLER_IDENTITY");
        [self.engine completeAction:action error:error frame:self];
        if ([self.originalDelegate respondsToSelector:_cmd])
            ((void (*)(id,SEL,id,id,id))objc_msgSend)(self.originalDelegate,_cmd,controller,action,error);
    } @catch (NSException *exception) { [self.engine observationFailed:CherriExceptionError(exception)]; }
}
- (void)workflowController:(id)controller didRunAction:(id)action error:(NSError *)error
        completionHandler:(id)completion {
    @try {
        CherriRequire(controller==self.controller, @"COMPLETION_CONTROLLER_IDENTITY");
        [self.engine completeAction:action error:error frame:self];
        if ([self.originalDelegate respondsToSelector:_cmd]) {
            ((void (*)(id,SEL,id,id,id,id))objc_msgSend)(self.originalDelegate,_cmd,controller,action,error,completion);
        } else {
            SEL simple=NSSelectorFromString(@"workflowController:didRunAction:error:");
            if ([self.originalDelegate respondsToSelector:simple])
                ((void (*)(id,SEL,id,id,id))objc_msgSend)(self.originalDelegate,simple,controller,action,error);
            CherriCompleteNormal(completion);
        }
    } @catch (NSException *exception) { [self.engine observationFailed:CherriExceptionError(exception)]; }
}
- (void)workflowController:(id)controller didFinishRunningWithError:(NSError *)error cancelled:(BOOL)cancelled {
    @try {
        CherriRequire(controller==self.controller, @"FINISH_CONTROLLER_IDENTITY");
        [self.engine finishFrame:self error:error cancelled:cancelled];
        if ([self.originalDelegate respondsToSelector:_cmd])
            ((void (*)(id,SEL,id,id,BOOL))objc_msgSend)(self.originalDelegate,_cmd,controller,error,cancelled);
    } @catch (NSException *exception) { [self.engine observationFailed:CherriExceptionError(exception)]; }
}
- (id)userInterfaceForWorkflowController:(id)controller {
    SEL selector=_cmd;
    if ([self.originalDelegate respondsToSelector:selector])
        return ((id (*)(id,SEL,id))objc_msgSend)(self.originalDelegate,selector,controller);
    return self.engine.nativeUserInterface;
}
@end

@implementation CherriNativeStoredWorkflowEngine

+ (void)startIfConfigured {
    static CherriNativeStoredWorkflowEngine *retainedEngine;
    NSDictionary *environment=NSProcessInfo.processInfo.environment;
    NSString *path=environment[@"CHERRI_NATIVE_ENGINE_REQUEST"];
    if (!path.length) return;
    if (retainedEngine) return;
    retainedEngine=[self new];
    retainedEngine.traceFD=-1;retainedEngine.providerFD=-1;
    dispatch_async(dispatch_get_main_queue(), ^{
        @try { [retainedEngine startRequestAtPath:path expectedSHA256:environment[@"CHERRI_NATIVE_ENGINE_REQUEST_SHA256"]]; }
        @catch (NSException *exception) { [retainedEngine observationFailed:CherriExceptionError(exception)]; }
    });
}

- (NSDictionary *)typed:(id)value {
    NSError *error=nil;NSDictionary *node=[self.encoder encodeValue:value error:&error];
    CherriRequire(node!=nil,error.localizedDescription ?: @"TYPED_VALUE_ENCODING_FAILED");
    return node;
}
- (NSDictionary *)pinAtName:(NSString *)name maximum:(NSUInteger)maximum {
    NSData *bytes=CherriReadFile([self.directory URLByAppendingPathComponent:name],maximum);
    return @{@"path":[self.prefix stringByAppendingPathComponent:name],
             @"bytes":@(bytes.length), @"sha256":CherriNativeSHA256(bytes)};
}
- (void)event:(NSString *)kind frame:(CherriNativeFrame *)frame detail:(NSDictionary *)detail {
    CherriRequire(!self.terminal && self.traceFD>=0 && self.sequence<CherriTraceEventLimit,
                  @"EVENT_AFTER_TERMINAL_OR_BOUND");
    NSDictionary *identity=self.dedicated53 ? self.workflowRegistry[frame.workflowRole] : self.context;
    CherriRequire(identity!=nil, @"EVENT_FRAME_REGISTRY_IDENTITY");
    NSDictionary *event=@{@"schema":self.dedicated53 ? @"cherri-dedicated53-value-events/1" :
                                                      @"cherri-native-complete-value-events/2",
        @"sequence":@(self.sequence),@"runNonce":self.context[@"runNonce"],
        @"workflowUUID":identity[@"workflowUUID"],@"unsignedSHA256":identity[@"unsignedSHA256"],
        @"uptime":@(NSProcessInfo.processInfo.systemUptime),@"frameId":frame.frameId,
        @"kind":kind,@"detail":detail};
    NSData *bytes=CherriJSON(event);
    CherriRequire(self.traceBytes<=CherriTraceByteLimit-bytes.length, @"TRACE_BYTE_BOUND");
    CherriWriteFD(self.traceFD,bytes);self.traceBytes+=bytes.length;self.sequence++;
}
- (void)progressState:(NSString *)state frame:(CherriNativeFrame *)frame action:(NSDictionary *)action
     prepareSequence:(id)prepareSequence {
    NSDictionary *progress=@{@"schema":@"cherri-native-complete-progress/1",
        @"runNonce":self.context[@"runNonce"],@"shortcutName":self.context[@"name"],
        @"deviceUdid":self.context[@"deviceUdid"],@"executionProtocol":self.context[@"executionProtocol"],
        @"state":state,@"uptime":@(NSProcessInfo.processInfo.systemUptime),
        @"frameId":frame.frameId ?: (id)NSNull.null,
        @"invocationId":action[@"invocationId"] ?: (id)NSNull.null,
        @"index":action[@"index"] ?: (id)NSNull.null,
        @"identifier":action[@"identifier"] ?: (id)NSNull.null,
        @"prepareSequence":prepareSequence ?: NSNull.null};
    NSString *name=[NSString stringWithFormat:@"native-progress-%@.json",self.request[@"commandId"]];
    NSURL *destination=[self.runDirectory URLByAppendingPathComponent:name];
    NSURL *temporary=[self.runDirectory URLByAppendingPathComponent:
        [NSString stringWithFormat:@".%@.%@.tmp",name,NSUUID.UUID.UUIDString]];
    CherriWriteOriginal(temporary,CherriJSON(progress));
    CherriRequire(rename(temporary.fileSystemRepresentation,destination.fileSystemRepresentation)==0,
                  @"PROGRESS_ATOMIC_REPLACE");
}
- (NSString *)dedicatedRoleForWorkflow:(id)workflow {
    CherriRequire(self.dedicated53 && workflow, @"DEDICATED_WORKFLOW_REQUIRED");
    id identifier=CherriGet(workflow,@"workflowID"), name=CherriGet(workflow,@"name");
    NSString *found=nil;
    for (NSString *role in self.workflowRegistry) {
        NSDictionary *entry=self.workflowRegistry[role];
        if ([identifier isEqual:entry[@"workflowUUID"]] && [name isEqual:entry[@"name"]]) {
            CherriRequire(found==nil, @"DEDICATED_WORKFLOW_REGISTRY_AMBIGUOUS");
            found=role;
        }
    }
    CherriRequire(found!=nil, @"DEDICATED_WORKFLOW_NOT_IN_IMPORTED_REGISTRY");
    return found;
}
- (void)validateWorkflow:(id)workflow {
    NSString *role=self.dedicated53 ? [self dedicatedRoleForWorkflow:workflow] : nil;
    NSDictionary *identity=self.dedicated53 ? self.workflowRegistry[role] : self.context;
    NSArray *original=self.dedicated53 ? self.originalActionsByRole[role] : self.originalActions;
    CherriRequire(workflow && [CherriGet(workflow,@"workflowID") isEqual:identity[@"workflowUUID"]] &&
        [CherriGet(workflow,@"name") isEqual:identity[@"name"]], @"ACTUAL_STORED_WORKFLOW_IDENTITY");
    CherriRequire(CherriGet(workflow,@"database")!=nil && CherriGet(workflow,@"storageProvider")!=nil &&
                  CherriGet(workflow,@"reference")!=nil, @"GENUINE_STORED_WORKFLOW_REQUIRED");
    id record=CherriGet(workflow,@"record");id actions=CherriGet(record,@"actions");
    NSError *error=nil;
    CherriRequire([actions isKindOfClass:NSArray.class] &&
        CherriNativePlistsEqual(actions,original,&error),
        error.localizedDescription ?: @"ENTIRE_STORED_ACTION_GRAPH_DIFFERS");
}
- (NSDictionary *)identityForAction:(id)action frame:(CherriNativeFrame *)frame {
    NSUInteger index=[frame.actions indexOfObjectIdenticalTo:action];
    CherriRequire(index!=NSNotFound && index<frame.originalActions.count, @"ORIGINAL_ACTION_INDEX");
    NSDictionary *stored=frame.originalActions[index];
    NSString *identifier=CherriGet(action,@"identifier");
    id uuid=CherriGet(action,@"UUID");
    CherriRequire([identifier isKindOfClass:NSString.class] &&
                  [identifier isEqual:stored[@"WFWorkflowActionIdentifier"]], @"ORIGINAL_ACTION_IDENTIFIER");
    id originalUUID=stored[@"WFWorkflowActionParameters"][@"UUID"];
    if (originalUUID)
        CherriRequire([originalUUID isKindOfClass:NSString.class] && [uuid isEqual:originalUUID],
                      @"ORIGINAL_ACTION_UUID");
    if (uuid) CherriRequire([uuid isKindOfClass:NSString.class] &&
                            [[NSUUID alloc] initWithUUIDString:uuid]!=nil, @"ACTUAL_ACTION_UUID_TYPE");
    return @{@"index":@(index),@"actualUUID":uuid ?: NSNull.null,
             @"identifier":identifier,@"actualClass":NSStringFromClass([action class])};
}
- (CherriNativeFrame *)newFrame:(id)controller parent:(CherriNativeFrame *)parent invocation:(NSString *)invocation {
    CherriRequire(self.frames.count<128 && [self.framesByController objectForKey:controller]==nil,
                  @"FRAME_BOUND_OR_DUPLICATE_CONTROLLER");
    CherriNativeFrame *frame=[CherriNativeFrame new];frame.engine=self;frame.controller=controller;
    frame.frameId=[NSString stringWithFormat:@"frame-%lu",(unsigned long)self.frames.count];
    frame.parentFrameId=parent.frameId;frame.parentInvocationId=invocation;
    [self.frames addObject:frame];[self.framesByController setObject:frame forKey:controller];
    [frame install];return frame;
}
- (NSDictionary *)nativeImageForClass:(Class)cls {
    CherriRequire(cls!=Nil, @"ACTUAL_NATIVE_CLASS_REQUIRED");
    NSDictionary *facts=loadedImageMetadata(stringOrEmpty(class_getImageName(cls)));
    NSArray *platforms=facts[@"platforms"], *uuids=facts[@"uuids"];
    CherriRequire(facts[@"matched"]==(__bridge id)kCFBooleanTrue && !facts[@"error"] &&
        [facts[@"cpuType"] intValue]==CPU_TYPE_ARM64 && platforms.count==1 && uuids.count==1 &&
        [platforms[0][@"platform"] unsignedIntegerValue]==PLATFORM_IOSSIMULATOR &&
        [[NSUUID alloc] initWithUUIDString:uuids[0]]!=nil, @"ACTUAL_LOADED_IOS_SIMULATOR_CLASS_IMAGE");
    return @{@"className":NSStringFromClass(cls),@"loadedImage":facts};
}
- (void)configureNativeUserInterface {
    CherriRequire(NSThread.isMainThread, @"NATIVE_UI_MAIN_THREAD_REQUIRED");
    CherriRequire(dlopen("/System/Library/PrivateFrameworks/WorkflowUICore.framework/WorkflowUICore",
        RTLD_NOW|RTLD_LOCAL)!=NULL, @"ACTUAL_WORKFLOW_UI_CORE_LOAD");
    Class cls=NSClassFromString(@"WFConcreteUIKitUserInterface");
    Protocol *hostProtocol=objc_getProtocol("WFUserInterfaceHost");
    Protocol *uikitProtocol=objc_getProtocol("WFUIKitUserInterface");
    CherriRequire(cls && hostProtocol && uikitProtocol && class_conformsToProtocol(cls,hostProtocol) &&
        class_conformsToProtocol(cls,uikitProtocol), @"ACTUAL_NATIVE_UI_PROTOCOLS");
    Method initializer=class_getInstanceMethod(cls,NSSelectorFromString(@"initWithView:viewController:"));
    CherriRequire(initializer && strcmp(method_getTypeEncoding(initializer),"@32@0:8@16@24")==0,
        @"ACTUAL_NATIVE_UI_INITIALIZER_ABI");
    NSMutableArray<UIWindow *> *windows=[NSMutableArray array];
    for (UIScene *scene in UIApplication.sharedApplication.connectedScenes) {
        if (![scene isKindOfClass:UIWindowScene.class]) continue;
        for (UIWindow *window in ((UIWindowScene *)scene).windows)
            if (window.isKeyWindow && !window.hidden && window.rootViewController)
                [windows addObject:window];
    }
    CherriRequire(windows.count==1, @"UNIQUE_CURRENT_RECEIVER_WINDOW");
    UIWindow *window=windows.firstObject;
    UIViewController *controller=window.rootViewController;
    NSUInteger depth=0;
    while (controller.presentedViewController) {
        CherriRequire(++depth<=8 && !controller.presentedViewController.isBeingDismissed,
            @"NATIVE_UI_PRESENTATION_CHAIN");
        controller=controller.presentedViewController;
    }
    UIView *view=controller.view;
    CherriRequire(view.window==window, @"ACTUAL_PRESENTING_VIEW_WINDOW");
    UIApplicationState applicationState=UIApplication.sharedApplication.applicationState;
    UIWindowScene *windowScene=window.windowScene;
    CherriRequire(windowScene &&
        [UIApplication.sharedApplication.connectedScenes containsObject:windowScene],
        @"ACTUAL_CONNECTED_RECEIVER_WINDOW_SCENE");
    UISceneActivationState sceneActivationState=windowScene.activationState;
    NSString *sceneSessionIdentifier=windowScene.session.persistentIdentifier;
    CherriRequire([sceneSessionIdentifier isKindOfClass:NSString.class] &&
        sceneSessionIdentifier.length, @"ACTUAL_RECEIVER_SCENE_SESSION");
    NSDictionary *foreground=@{@"schema":@"cherri-native-original-foreground/1",
        @"runNonce":self.context[@"runNonce"],@"deviceUdid":self.context[@"deviceUdid"],
        @"applicationState":@(applicationState),@"sceneActivationState":@(sceneActivationState),
        @"sceneSessionIdentifier":sceneSessionIdentifier,
        @"windowIsKeyWindow":window.isKeyWindow ? @YES : @NO,
        @"windowHidden":window.hidden ? @YES : @NO,
        @"viewBoundToCurrentWindow":view.window==window ? @YES : @NO};
    CherriWriteOriginal([self.directory URLByAppendingPathComponent:@"native-foreground.original.json"],
        CherriJSON(foreground));
    CherriRequire(applicationState==UIApplicationStateActive &&
        sceneActivationState==UISceneActivationStateForegroundActive,
        @"ACTUAL_FOREGROUND_ACTIVE_RECEIVER_REQUIRED");
    self.nativeUserInterface=[(id<CherriObservedNativeUIKitHost>)[cls alloc] initWithView:view viewController:controller];
    CherriRequire(self.nativeUserInterface && object_getClass(self.nativeUserInterface)==cls &&
        CherriGet(self.nativeUserInterface,@"view")==view &&
        CherriGet(self.nativeUserInterface,@"viewController")==controller, @"ACTUAL_NATIVE_UI_HOST_BINDING");
    NSString *type=CherriGet(self.nativeUserInterface,@"userInterfaceType");
    CherriRequire([type isKindOfClass:NSString.class] && type.length, @"ACTUAL_NATIVE_UI_TYPE");
    self.nativeUserInterfaceFacts=@{@"schema":@"cherri-native-original-user-interface/1",
        @"runNonce":self.context[@"runNonce"],@"deviceUdid":self.context[@"deviceUdid"],
        @"hostImage":[self nativeImageForClass:cls],@"userInterfaceType":type,
        @"viewClass":NSStringFromClass(view.class),@"viewControllerClass":NSStringFromClass(controller.class),
        @"windowClass":NSStringFromClass(window.class),@"viewBoundToCurrentWindow":@YES,
        @"isRunningWithExternalUI":CherriBoolean(self.nativeUserInterface,@"isRunningWithExternalUI") ? @YES : @NO,
        @"isRunningWithSiriUI":CherriBoolean(self.nativeUserInterface,@"isRunningWithSiriUI") ? @YES : @NO,
        @"isRunningWithToolKitClient":CherriBoolean(self.nativeUserInterface,@"isRunningWithToolKitClient") ? @YES : @NO};
    CherriWriteOriginal([self.directory URLByAppendingPathComponent:@"native-ui-host.original.json"],
        CherriJSON(self.nativeUserInterfaceFacts));
}
- (BOOL)emptyDedicatedRole:(NSString *)role {
    return self.dedicated53 && [role isEqual:@"target"] &&
        [@[@"M02/exact_native/actions_0",@"M02/migration/source_0"] containsObject:self.context[@"fixtureId"]];
}
- (NSDictionary *)emptyDedicatedPolicyForRole:(NSString *)role {
    CherriRequire([self emptyDedicatedRole:role], @"DEDICATED_EMPTY_CASE_ROLE");
    NSDictionary *entry=self.workflowRegistry[role];
    return @{@"schema":@"cherri-native-empty-target-policy/1",@"caseId":self.context[@"fixtureId"],
        @"role":role,@"targetName":entry[@"name"],@"unsignedSHA256":entry[@"unsignedSHA256"],
        @"packetSHA256":self.context[@"packetSHA256"]};
}
- (NSArray *)dedicatedOriginalActionsForRole:(NSString *)role entry:(NSDictionary *)entry
                                  originals:(NSDictionary *)originals {
    BOOL empty=[self emptyDedicatedRole:role];
    NSMutableDictionary *roleContext=[self.context mutableCopy];
    for (NSString *key in @[@"name",@"workflowUUID",@"unsignedSHA256",@"signedSHA256",@"storedGraphSHA256"])
        roleContext[key]=entry[key];
    roleContext[@"phaseId"]=[NSString stringWithFormat:@"import-%@-%@",role,self.context[@"runNonce"]];
    NSError *error=nil;
    NSData *unsignedBytes=CherriReadPinned(originals[@"unsignedOriginal"],self.runDirectory,16*1024*1024);
    CherriRequire([CherriNativeSHA256(unsignedBytes) isEqual:roleContext[@"unsignedSHA256"]], @"UNSIGNED_CONTEXT_PIN");
    NSData *importBytes=CherriReadPinned(originals[@"importReceiptOriginal"],self.runDirectory,2*1024*1024);
    NSDictionary *importRecord=[NSJSONSerialization JSONObjectWithData:importBytes options:0 error:&error];
    NSArray *importKeys=@[@"schema",@"context",@"nativeRecord",@"beforeObservationSHA256",@"afterObservationSHA256",
        @"beforeExactNameAbsent",@"afterExactNameUnique",@"storedActionsMatchUnsigned",@"formalAcceptanceGranted",@"runtimeExecuted"];
    if (empty) importKeys=[importKeys arrayByAddingObject:@"emptyTargetPolicy"];
    CherriRequire([importRecord isKindOfClass:NSDictionary.class] &&
        [[NSSet setWithArray:importRecord.allKeys] isEqual:[NSSet setWithArray:importKeys]] &&
        [importRecord[@"schema"] isEqual:@"cherri-new-native-library-record/1"], @"ORIGINAL_IMPORT_RECEIPT_SCHEMA");
    for (NSString *key in @[@"beforeExactNameAbsent",@"afterExactNameUnique",@"storedActionsMatchUnsigned"])
        CherriRequire(importRecord[key]==(__bridge id)kCFBooleanTrue, @"ORIGINAL_IMPORT_NOT_UNIQUE");
    for (NSString *key in @[@"formalAcceptanceGranted",@"runtimeExecuted"])
        CherriRequire(importRecord[key]==(__bridge id)kCFBooleanFalse, @"IMPORT_IS_NOT_RUNTIME_ACCEPTANCE");
    for (NSString *key in @[@"beforeObservationSHA256",@"afterObservationSHA256"])
        CherriRequire(CherriMatches(importRecord[key],@"^[0-9a-f]{64}$"), @"ORIGINAL_IMPORT_OBSERVATION_PIN");
    NSDictionary *importContext=importRecord[@"context"];
    NSArray *importContextKeys=@[@"schema",@"runId",@"runNonce",@"deviceUdid",@"phaseId",@"expectedName",
        @"compilerCommitSha",@"builtHarnessCommitSha",@"controllerCommitSha",@"unsignedSHA256",@"signedSHA256"];
    CherriRequire(CherriExactKeys(importContext,importContextKeys) ||
        (CherriExactKeys(importContext,[importContextKeys arrayByAddingObject:@"nativeProbeConfigSHA256"]) &&
         CherriMatches(importContext[@"nativeProbeConfigSHA256"],@"^[0-9a-f]{64}$")),
        @"ORIGINAL_IMPORT_CONTEXT_SCHEMA");
    CherriRequire([importContext[@"schema"] isEqual:@"cherri-simulator-library-import-context/1"],
        @"ORIGINAL_IMPORT_CONTEXT_SCHEMA");
    for (NSString *key in importContextKeys) {
        if ([key isEqual:@"schema"]) continue;
        NSString *nativeKey=[key isEqual:@"expectedName"] ? @"name" : key;
        CherriRequire([importContext[key] isEqual:roleContext[nativeKey]], @"ORIGINAL_IMPORT_CONTEXT_JOIN");
    }
    NSDictionary *record=importRecord[@"nativeRecord"];
    CherriRequire([record isKindOfClass:NSDictionary.class] &&
        [record[@"name"] isEqual:roleContext[@"name"]] &&
        [record[@"workflowUUID"] isEqual:roleContext[@"workflowUUID"]] &&
        [record[@"actionsTypedSHA256"] isEqual:roleContext[@"storedGraphSHA256"]] &&
        record[@"actionsMatchUnsigned"]==(__bridge id)kCFBooleanTrue &&
        record[@"hidden"]==(__bridge id)kCFBooleanFalse && record[@"tombstoned"]==(__bridge id)kCFBooleanFalse,
        @"ORIGINAL_IMPORTED_RECORD_IDENTITY");
    for (NSString *key in @[@"rowId",@"actionRowId",@"actionsBlobBytes"])
        CherriRequire([record[key] isKindOfClass:NSNumber.class] &&
            CFGetTypeID((__bridge CFTypeRef)record[key])!=CFBooleanGetTypeID() &&
            !CFNumberIsFloatType((__bridge CFNumberRef)record[key]) &&
            [record[key] longLongValue]>0, @"ORIGINAL_IMPORTED_RECORD_INTEGER");
    CherriRequire(CherriMatches(record[@"actionsBlobSHA256"],@"^[0-9a-f]{64}$"), @"ORIGINAL_IMPORTED_BLOB_PIN");
    if (empty) {
        CherriRequire(CherriImportSamePlist(importRecord[@"emptyTargetPolicy"],
            [self emptyDedicatedPolicyForRole:role]), @"DEDICATED_EMPTY_IMPORT_POLICY");
        for (NSString *key in @[@"actionCount",@"cachedActionCount",@"storedActionCount",@"expectedActionCount"])
            CherriRequire(CherriBoundedInteger(record[key],0,0), @"DEDICATED_EMPTY_COUNTS_EXACT_ZERO");
        CherriRequire(record[@"cachedActionCountMatchesStored"]==(__bridge id)kCFBooleanTrue &&
            [record[@"countValidation"] isEqual:@"CACHED_MATCHES_STORED"] && !record[@"nativeActionModel"],
            @"DEDICATED_EMPTY_HAS_NO_MODEL_EXCEPTION");
    }
    CherriWriteOriginal([self.directory URLByAppendingPathComponent:
        [NSString stringWithFormat:@"native-import-binding-%@.original.json",role]],importBytes);
    id plist=[NSPropertyListSerialization propertyListWithData:unsignedBytes options:NSPropertyListImmutable format:NULL error:&error];
    NSArray *actions=[plist isKindOfClass:NSDictionary.class] ? plist[@"WFWorkflowActions"] : nil;
    CherriRequire([plist isKindOfClass:NSDictionary.class] &&
        [plist[@"WFWorkflowName"] isEqual:entry[@"name"]], @"DEDICATED_UNSIGNED_NAME");
    CherriRequire([actions isKindOfClass:NSArray.class] && actions.count<=2048 &&
        ((actions.count==0)==empty) && actions.count==[entry[@"actionCount"] unsignedIntegerValue],
        @"DEDICATED_ORIGINAL_ACTION_GRAPH");
    CherriValidateImportedCounts(record,importContext,actions);
    return actions;
}
- (void)loadDedicatedWorkflowRegistry {
    CherriRequire(self.dedicated53 &&
        CherriMatches(self.context[@"fixtureId"],@"^(T01|FN04|M02)/[A-Za-z0-9_/-]{1,128}$") &&
        CherriMatches(self.context[@"packetToken"],@"^[0-9a-f]{32}$") &&
        ![self.context[@"packetToken"] isEqual:@"00000000000000000000000000000000"] &&
        CherriMatches(self.context[@"packetSHA256"],@"^[0-9a-f]{64}$") &&
        CherriMatches(self.context[@"workflowRegistrySHA256"],@"^[0-9a-f]{64}$"),
        @"DEDICATED_SOURCE_PACKET_CONTEXT");
    BOOL main=[self.context[@"fixtureId"] hasPrefix:@"M02/"];
    NSArray *roles=main ? @[@"target",@"caller"] : @[@"target"];
    NSString *rootRole=main ? @"caller" : @"target";
    CherriRequire([self.context[@"rootRole"] isEqual:rootRole] &&
        [self.context[@"phaseId"] isEqual:[NSString stringWithFormat:@"import-%@-%@",rootRole,self.context[@"runNonce"]]],
        @"DEDICATED_ROOT_IMPORT_ROLE");
    NSData *registryBytes=CherriReadPinned(self.request[@"workflowRegistryOriginal"],self.runDirectory,65536);
    CherriRequire([CherriNativeSHA256(registryBytes) isEqual:self.context[@"workflowRegistrySHA256"]],
                  @"DEDICATED_REGISTRY_ORIGINAL_SHA");
    NSDictionary *registry=CherriImportJSON(registryBytes);
    CherriRequire(CherriExactKeys(registry,roles) && CherriExactKeys(self.request[@"workflowOriginals"],roles),
                  @"DEDICATED_EXACT_REGISTRY_ROLES");
    NSError *error=nil;
    NSData *canonical=[NSJSONSerialization dataWithJSONObject:registry
        options:NSJSONWritingSortedKeys|NSJSONWritingWithoutEscapingSlashes error:&error];
    CherriRequire(canonical && !error && [canonical isEqual:registryBytes], @"DEDICATED_CANONICAL_REGISTRY_BYTES");
    self.workflowRegistry=registry;
    NSMutableDictionary *graphs=[NSMutableDictionary dictionary];
    NSMutableSet *names=[NSMutableSet set], *identifiers=[NSMutableSet set];
    NSRange separator=[self.context[@"fixtureId"] rangeOfString:@"/"];
    NSString *requirement=[self.context[@"fixtureId"] substringToIndex:separator.location];
    NSString *caseId=[self.context[@"fixtureId"] substringFromIndex:separator.location+1];
    NSString *caseHash=[CherriNativeSHA256([caseId dataUsingEncoding:NSUTF8StringEncoding]) substringToIndex:16];
    NSUInteger totalActions=0;
    for (NSString *role in roles) {
        NSDictionary *entry=registry[role];
        CherriRequire(CherriExactKeys(entry,@[@"name",@"workflowUUID",@"unsignedSHA256",@"signedSHA256",
                                            @"storedGraphSHA256",@"actionCount"]) &&
            CherriBoundedInteger(entry[@"actionCount"],0,2048) &&
            (([entry[@"actionCount"] unsignedIntegerValue]==0)==[self emptyDedicatedRole:role]),
            @"DEDICATED_REGISTRY_EXACT_GRAPH_BOUND");
        NSString *prefix=[role isEqual:@"caller"] ? @"CherriD53Caller_" :
            [NSString stringWithFormat:@"CherriD53_%@_",requirement];
        NSString *name=[NSString stringWithFormat:@"%@%@_%@",prefix,caseHash,self.context[@"packetToken"]];
        CherriRequire([entry[@"name"] isEqual:name] &&
            [[[NSUUID alloc] initWithUUIDString:entry[@"workflowUUID"]].UUIDString isEqual:entry[@"workflowUUID"]] &&
            ![names containsObject:name] && ![identifiers containsObject:entry[@"workflowUUID"]],
            @"DEDICATED_IMPORTED_NAME_UUID");
        [names addObject:name];[identifiers addObject:entry[@"workflowUUID"]];
        for (NSString *key in @[@"unsignedSHA256",@"signedSHA256",@"storedGraphSHA256"])
            CherriRequire(CherriMatches(entry[key],@"^[0-9a-f]{64}$"), @"DEDICATED_REGISTRY_PIN");
        NSDictionary *originals=self.request[@"workflowOriginals"][role];
        CherriRequire(CherriExactKeys(originals,@[@"unsignedOriginal",@"importReceiptOriginal"]),
                      @"DEDICATED_WORKFLOW_ORIGINAL_PINS");
        graphs[role]=[self dedicatedOriginalActionsForRole:role entry:entry originals:originals];
        totalActions+=[graphs[role] count];
        CherriRequire(totalActions<=2048, @"DEDICATED_TOTAL_ORIGINAL_ACTION_BOUND");
    }
    self.originalActionsByRole=[graphs copy];
    NSDictionary *root=registry[rootRole], *rootOriginals=self.request[@"workflowOriginals"][rootRole];
    for (NSString *key in @[@"name",@"workflowUUID",@"unsignedSHA256",@"signedSHA256",@"storedGraphSHA256"])
        CherriRequire([self.context[key] isEqual:root[key]], @"DEDICATED_ROOT_CONTEXT_JOIN");
    CherriRequire(CherriImportSamePlist(self.request[@"unsignedOriginal"],rootOriginals[@"unsignedOriginal"]) &&
        CherriImportSamePlist(self.request[@"importReceiptOriginal"],rootOriginals[@"importReceiptOriginal"]),
        @"DEDICATED_ROOT_ORIGINAL_ALIASES");
    CherriWriteOriginal([self.directory URLByAppendingPathComponent:@"workflow-registry.original.json"],registryBytes);
}
- (void)validateDedicatedFrameParent:(CherriNativeFrame *)frame {
    CherriRequire(self.dedicated53 && self.workflowRegistry[frame.workflowRole], @"DEDICATED_FRAME_ROLE");
    if (!frame.parentFrameId) {
        CherriRequire(!frame.parentInvocationId && [frame.workflowRole isEqual:self.context[@"rootRole"]],
                      @"DEDICATED_ACTUAL_ROOT_ROLE");
        return;
    }
    CherriNativeFrame *parent=nil;
    for (CherriNativeFrame *candidate in self.frames)
        if ([candidate.frameId isEqual:frame.parentFrameId]) {
            CherriRequire(parent==nil, @"DEDICATED_AMBIGUOUS_PARENT_FRAME");parent=candidate;
        }
    CherriRequire(parent && parent.started && !parent.finished && [frame.workflowRole isEqual:@"target"],
                  @"DEDICATED_TARGET_CHILD_ROLE");
    NSDictionary *invocation=nil;
    for (id action in parent.active.keyEnumerator) {
        NSDictionary *candidate=[parent.active objectForKey:action];
        if ([candidate[@"invocationId"] isEqual:frame.parentInvocationId]) {
            CherriRequire(invocation==nil, @"DEDICATED_AMBIGUOUS_PARENT_INVOCATION");invocation=candidate;
        }
    }
    CherriRequire(invocation && parent.originalActions.count>0 &&
        [invocation[@"identifier"] isEqual:@"is.workflow.actions.runworkflow"] &&
        CherriBoundedInteger(invocation[@"index"],0,parent.originalActions.count-1), @"DEDICATED_ACTUAL_PARENT_CALL");
    NSDictionary *call=parent.originalActions[[invocation[@"index"] unsignedIntegerValue]];
    NSDictionary *parameters=call[@"WFWorkflowActionParameters"];
    NSString *targetName=self.workflowRegistry[@"target"][@"name"];
    BOOL caller=[parent.workflowRole isEqual:@"caller"];
    CherriRequire(caller || [parent.workflowRole isEqual:@"target"], @"DEDICATED_PARENT_ROLE");
    CherriRequire(!caller || (parent.originalActions.count==1 && [invocation[@"index"] unsignedIntegerValue]==0),
                  @"DEDICATED_SINGLE_CALLER_ACTION");
    CherriRequire([call[@"WFWorkflowActionIdentifier"] isEqual:@"is.workflow.actions.runworkflow"] &&
        [parameters[@"WFWorkflowName"] isEqual:targetName] &&
        CherriImportSamePlist(parameters[@"WFWorkflow"],@{@"isSelf":caller ? @NO : @YES,@"workflowName":targetName}),
        @"DEDICATED_ORIGINAL_CALL_SELECTOR");
}

- (void)startRequestAtPath:(NSString *)path expectedSHA256:(NSString *)digest {
    CherriRequire(TARGET_OS_SIMULATOR && NSThread.isMainThread, @"IOS_SIMULATOR_MAIN_THREAD_REQUIRED");
    NSArray *arguments=NSProcessInfo.processInfo.arguments;
    CherriRequire(!NSProcessInfo.processInfo.environment[@"CHERRI_TRIGGER_SHORTCUT_URL"] &&
        ![arguments containsObject:@"--trigger-shortcut-url"] &&
        ![arguments containsObject:@"--trigger-self-callback"], @"EXCLUSIVE_NATIVE_ENGINE_LAUNCH");
    CherriRequire(CherriMatches(digest,@"^[0-9a-f]{64}$") && path.isAbsolutePath, @"REQUEST_PIN_REQUIRED");
    NSData *bytes=CherriReadFile([NSURL fileURLWithPath:path],2*1024*1024);
    CherriRequire([CherriNativeSHA256(bytes) isEqual:digest], @"REQUEST_ORIGINAL_SHA256");
    NSError *error=nil;
    NSDictionary *request=[NSJSONSerialization JSONObjectWithData:bytes options:0 error:&error];
    NSArray *keys=@[@"schema",@"runNonce",@"caseId",@"deviceUdid",@"compilerSource",@"controllerCommitSha",
        @"commandId",@"workflowUUID",@"shortcutName",@"runDirectory",@"unsignedOriginal",
        @"importReceiptOriginal",@"inputSeed",@"context"];
    self.dedicated53=[request[@"schema"] isEqual:@"cherri-ios-stored-dedicated53-engine-request/1"];
    if (self.dedicated53) keys=[keys arrayByAddingObjectsFromArray:@[@"workflowRegistryOriginal",@"workflowOriginals"]];
    CherriRequire([request isKindOfClass:NSDictionary.class] &&
        [[NSSet setWithArray:request.allKeys] isEqual:[NSSet setWithArray:keys]] &&
        (self.dedicated53 || [request[@"schema"] isEqual:@"cherri-ios-stored-workflow-engine-request/1"]), @"REQUEST_SCHEMA");
    self.request=request;self.context=request[@"context"];
    NSArray *contextKeys=@[@"compilerCommitSha",@"compilerTreeSha",@"sourceReceiptSHA256",@"builtHarnessCommitSha",
        @"controllerCommitSha",@"runId",@"runNonce",@"deviceUdid",@"deviceRuntimeIdentifier",@"phaseId",
        @"fixtureId",@"name",@"workflowUUID",@"unsignedSHA256",@"signedSHA256",@"storedGraphSHA256",
        @"executionProtocol",@"platform",@"signedImportExercised",@"construction",@"macOSDiagnostic",@"receiverSelfTest"];
    if (self.dedicated53) contextKeys=[contextKeys arrayByAddingObjectsFromArray:
        @[@"packetToken",@"packetSHA256",@"workflowRegistrySHA256",@"rootRole"]];
    CherriRequire([self.context isKindOfClass:NSDictionary.class] &&
        [[NSSet setWithArray:self.context.allKeys] isEqual:[NSSet setWithArray:contextKeys]], @"EXACT_CASE_CONTEXT");
    NSDictionary *aliases=@{@"runNonce":@"runNonce",@"caseId":@"fixtureId",@"deviceUdid":@"deviceUdid",
        @"compilerSource":@"compilerCommitSha",@"controllerCommitSha":@"controllerCommitSha",
        @"workflowUUID":@"workflowUUID",@"shortcutName":@"name"};
    for (NSString *key in aliases) CherriRequire([request[key] isEqual:self.context[aliases[key]]], @"REQUEST_CONTEXT_ALIAS");
    CherriRequire(CherriMatches(self.context[@"runNonce"],@"^[0-9a-f]{32}$") &&
        [request[@"commandId"] isEqual:[@"runtime-original-" stringByAppendingString:self.context[@"runNonce"]]],
        @"RUN_NONCE_COMMAND_ID");
    for (NSString *key in @[@"compilerCommitSha",@"compilerTreeSha",@"builtHarnessCommitSha",@"controllerCommitSha"])
        CherriRequire(CherriMatches(self.context[key],@"^[0-9a-f]{40}$"), @"SOURCE_COMMIT_IDENTITY");
    for (NSString *key in @[@"sourceReceiptSHA256",@"unsignedSHA256",@"signedSHA256",@"storedGraphSHA256"])
        CherriRequire(CherriMatches(self.context[key],@"^[0-9a-f]{64}$"), @"SOURCE_BYTE_IDENTITY");
    CherriRequire([self.context[@"platform"] isEqual:@"iOS"] &&
        [self.context[@"executionProtocol"] isEqual:self.dedicated53 ?
            @"ios-imported-dedicated53-engine/1" : @"ios-imported-workflow-engine/1"] &&
        [self.context[@"construction"] isEqual:@"actual-signed-imported-stored-workflow"] &&
        self.context[@"signedImportExercised"]==(__bridge id)kCFBooleanTrue &&
        self.context[@"macOSDiagnostic"]==(__bridge id)kCFBooleanFalse &&
        self.context[@"receiverSelfTest"]==(__bridge id)kCFBooleanFalse, @"NATIVE_PROTOCOL_CONTEXT");
    CherriRequire([NSProcessInfo.processInfo.environment[@"SIMULATOR_UDID"] isEqual:self.context[@"deviceUdid"]] &&
        [NSBundle.mainBundle.bundleIdentifier isEqual:@"org.cherrilang.qa.Receiver"], @"ACTUAL_EXECUTOR_DEVICE");
    NSString *directory=request[@"runDirectory"];
    CherriRequire([directory isKindOfClass:NSString.class] && directory.isAbsolutePath &&
                  [directory isEqual:directory.stringByStandardizingPath], @"RUN_DIRECTORY");
    self.runDirectory=[NSURL fileURLWithPath:directory isDirectory:YES];
    CherriRequire([self.runDirectory.path isEqual:self.runDirectory.URLByResolvingSymlinksInPath.path], @"RUN_DIRECTORY_SYMLINK");
    BOOL isDirectory=NO;
    CherriRequire([NSFileManager.defaultManager fileExistsAtPath:directory isDirectory:&isDirectory] && isDirectory, @"EXISTING_SHARED_RUN_DIRECTORY");
    self.prefix=[@"native-engine-" stringByAppendingString:self.context[@"runNonce"]];
    self.directory=[self.runDirectory URLByAppendingPathComponent:self.prefix isDirectory:YES];
    CherriRequire([NSFileManager.defaultManager createDirectoryAtURL:self.directory withIntermediateDirectories:NO
        attributes:@{NSFilePosixPermissions:@0700} error:&error], @"CREATE_ONLY_ENGINE_DIRECTORY");
    CherriWriteOriginal([self.directory URLByAppendingPathComponent:@"request.original.json"],bytes);
    if (self.dedicated53) [self loadDedicatedWorkflowRegistry];
    NSData *unsignedBytes=CherriReadPinned(request[@"unsignedOriginal"],self.runDirectory,16*1024*1024);
    CherriRequire([CherriNativeSHA256(unsignedBytes) isEqual:self.context[@"unsignedSHA256"]], @"UNSIGNED_CONTEXT_PIN");
    NSData *importBytes=CherriReadPinned(request[@"importReceiptOriginal"],self.runDirectory,2*1024*1024);
    NSDictionary *importRecord=[NSJSONSerialization JSONObjectWithData:importBytes options:0 error:&error];
    NSArray *importKeys=@[@"schema",@"context",@"nativeRecord",@"beforeObservationSHA256",@"afterObservationSHA256",
        @"beforeExactNameAbsent",@"afterExactNameUnique",@"storedActionsMatchUnsigned",@"formalAcceptanceGranted",@"runtimeExecuted"];
    CherriRequire([importRecord isKindOfClass:NSDictionary.class] &&
        [[NSSet setWithArray:importRecord.allKeys] isEqual:[NSSet setWithArray:importKeys]] &&
        [importRecord[@"schema"] isEqual:@"cherri-new-native-library-record/1"], @"ORIGINAL_IMPORT_RECEIPT_SCHEMA");
    for (NSString *key in @[@"beforeExactNameAbsent",@"afterExactNameUnique",@"storedActionsMatchUnsigned"])
        CherriRequire(importRecord[key]==(__bridge id)kCFBooleanTrue, @"ORIGINAL_IMPORT_NOT_UNIQUE");
    for (NSString *key in @[@"formalAcceptanceGranted",@"runtimeExecuted"])
        CherriRequire(importRecord[key]==(__bridge id)kCFBooleanFalse, @"IMPORT_IS_NOT_RUNTIME_ACCEPTANCE");
    for (NSString *key in @[@"beforeObservationSHA256",@"afterObservationSHA256"])
        CherriRequire(CherriMatches(importRecord[key],@"^[0-9a-f]{64}$"), @"ORIGINAL_IMPORT_OBSERVATION_PIN");
    NSDictionary *importContext=importRecord[@"context"];
    NSArray *importContextKeys=@[@"schema",@"runId",@"runNonce",@"deviceUdid",@"phaseId",@"expectedName",
        @"compilerCommitSha",@"builtHarnessCommitSha",@"controllerCommitSha",@"unsignedSHA256",@"signedSHA256"];
    CherriRequire(CherriExactKeys(importContext,importContextKeys) ||
        (CherriExactKeys(importContext,[importContextKeys arrayByAddingObject:@"nativeProbeConfigSHA256"]) &&
         CherriMatches(importContext[@"nativeProbeConfigSHA256"],@"^[0-9a-f]{64}$")),
        @"ORIGINAL_IMPORT_CONTEXT_SCHEMA");
    CherriRequire([importContext[@"schema"] isEqual:@"cherri-simulator-library-import-context/1"],
        @"ORIGINAL_IMPORT_CONTEXT_SCHEMA");
    for (NSString *key in importContextKeys) {
        if ([key isEqual:@"schema"]) continue;
        NSString *nativeKey=[key isEqual:@"expectedName"] ? @"name" : key;
        CherriRequire([importContext[key] isEqual:self.context[nativeKey]], @"ORIGINAL_IMPORT_CONTEXT_JOIN");
    }
    NSDictionary *record=importRecord[@"nativeRecord"];
    CherriRequire([record isKindOfClass:NSDictionary.class] &&
        [record[@"name"] isEqual:self.context[@"name"]] &&
        [record[@"workflowUUID"] isEqual:self.context[@"workflowUUID"]] &&
        [record[@"actionsTypedSHA256"] isEqual:self.context[@"storedGraphSHA256"]] &&
        record[@"actionsMatchUnsigned"]==(__bridge id)kCFBooleanTrue &&
        record[@"hidden"]==(__bridge id)kCFBooleanFalse && record[@"tombstoned"]==(__bridge id)kCFBooleanFalse,
        @"ORIGINAL_IMPORTED_RECORD_IDENTITY");
    for (NSString *key in @[@"rowId",@"actionRowId",@"actionsBlobBytes"])
        CherriRequire([record[key] isKindOfClass:NSNumber.class] &&
            CFGetTypeID((__bridge CFTypeRef)record[key])!=CFBooleanGetTypeID() &&
            !CFNumberIsFloatType((__bridge CFNumberRef)record[key]) &&
            [record[key] longLongValue]>0, @"ORIGINAL_IMPORTED_RECORD_INTEGER");
    CherriRequire(CherriMatches(record[@"actionsBlobSHA256"],@"^[0-9a-f]{64}$"), @"ORIGINAL_IMPORTED_BLOB_PIN");
    CherriWriteOriginal([self.directory URLByAppendingPathComponent:@"native-import-binding.original.json"],importBytes);
    id plist=[NSPropertyListSerialization propertyListWithData:unsignedBytes options:NSPropertyListImmutable format:NULL error:&error];
    self.originalActions=[plist isKindOfClass:NSDictionary.class] ? plist[@"WFWorkflowActions"] : nil;
    CherriRequire([self.originalActions isKindOfClass:NSArray.class] && self.originalActions.count>0 &&
                  self.originalActions.count<=2048, @"ORIGINAL_ACTION_GRAPH");
    CherriValidateImportedCounts(record,importContext,self.originalActions);
    self.encoder=[[CherriNativeValueEncoder alloc] initWithDirectory:self.directory memberPrefix:self.prefix];
    CherriRequire(dlopen("/System/Library/PrivateFrameworks/WorkflowKit.framework/WorkflowKit",RTLD_NOW|RTLD_LOCAL)!=NULL,
                  @"ACTUAL_WORKFLOWKIT_LOAD");
    [self configureNativeUserInterface];
    Protocol *protocol=objc_getProtocol("WFWorkflowControllerDelegate");
    CherriRequire(protocol!=nil, @"ACTUAL_CONTROLLER_DELEGATE_PROTOCOL");
    class_addProtocol(CherriNativeFrame.class,protocol);
    BOOL needsProvider=NO;
    NSArray *providerGraphs=self.dedicated53 ? self.originalActionsByRole.allValues : @[self.originalActions];
    for (NSArray *graph in providerGraphs)
        for (NSDictionary *action in graph)
            if ([action[@"WFWorkflowActionIdentifier"] hasPrefix:@"com.example."]) needsProvider=YES;
    if (needsProvider) {
        CherriRequire(CherriRegisterNativeTestActions!=NULL && CherriSetNativeTestActionObserver!=NULL &&
                      CherriNativeTestActionProviderEvidence!=NULL, @"ACTUAL_QA_PROVIDER_IMPLEMENTATION_REQUIRED");
        CherriRequire(CherriRegisterNativeTestActions(&error),error.localizedDescription ?: @"QA_PROVIDER_REGISTRATION");
        NSDictionary *providerFacts=CherriNativeTestActionProviderEvidence(&error);
        CherriRequire(providerFacts!=nil,error.localizedDescription ?: @"QA_PROVIDER_FACTS_REQUIRED");
        CherriWriteOriginal([self.directory URLByAppendingPathComponent:@"provider-registration.original.json"],
                            CherriJSON(providerFacts));
        self.providerFD=open([[self.directory URLByAppendingPathComponent:@"provider-invocations.original.jsonl"] fileSystemRepresentation],
                            O_WRONLY|O_CREAT|O_EXCL|O_NOFOLLOW,0600);
        CherriRequire(self.providerFD>=0, @"PROVIDER_ORIGINAL_CREATE");
        __weak typeof(self) weakSelf=self;
        CherriSetNativeTestActionObserver(^(id action,id parameters,id output,NSError *providerError) {
            [weakSelf observeProviderAction:action parameters:parameters output:output error:providerError];
        });
    }
    self.database=CherriGet((id)NSClassFromString(@"WFDatabase"),@"defaultDatabase");
    id reference=CherriOne(self.database,@"referenceForWorkflowID:",self.context[@"workflowUUID"]);
    CherriRequire(reference!=nil, @"ACTUAL_IMPORTED_REFERENCE_NOT_FOUND");
    Class workflowClass=NSClassFromString(@"WFWorkflow");
    SEL load=NSSelectorFromString(@"workflowWithReference:database:error:");
    CherriObjectMethod((id)workflowClass,load,5);
    id workflow=((id (*)(id,SEL,id,id,NSError **))objc_msgSend)((id)workflowClass,load,reference,self.database,&error);
    CherriRequire(workflow!=nil,error.localizedDescription ?: @"ACTUAL_STORED_WORKFLOW_LOAD");
    [self validateWorkflow:workflow];
    id stored=CherriGet(CherriGet(workflow,@"record"),@"actions");
    NSData *storedBytes=[NSPropertyListSerialization dataWithPropertyList:stored format:NSPropertyListBinaryFormat_v1_0 options:0 error:&error];
    CherriRequire(storedBytes!=nil && storedBytes.length<=16*1024*1024, @"ACTUAL_STORED_ACTIONS_SERIALIZATION");
    CherriWriteOriginal([self.directory URLByAppendingPathComponent:@"stored-actions.original.plist"],storedBytes);
    self.storedActionsPin=[self pinAtName:@"stored-actions.original.plist" maximum:16*1024*1024];
    if (self.dedicated53) {
        NSMutableDictionary *pins=[NSMutableDictionary dictionary];
        for (NSString *role in @[@"target",@"caller"]) {
            if (!self.workflowRegistry[role]) continue;
            NSDictionary *entry=self.workflowRegistry[role];
            id memberWorkflow=workflow;
            if (![role isEqual:self.context[@"rootRole"]]) {
                id memberReference=CherriOne(self.database,@"referenceForWorkflowID:",entry[@"workflowUUID"]);
                CherriRequire(memberReference!=nil, @"DEDICATED_IMPORTED_REFERENCE_NOT_FOUND");
                error=nil;
                memberWorkflow=((id (*)(id,SEL,id,id,NSError **))objc_msgSend)((id)workflowClass,load,
                    memberReference,self.database,&error);
                CherriRequire(memberWorkflow && !error, error.localizedDescription ?: @"DEDICATED_STORED_WORKFLOW_LOAD");
            }
            [self validateWorkflow:memberWorkflow];
            CherriRequire([[self dedicatedRoleForWorkflow:memberWorkflow] isEqual:role], @"DEDICATED_LOADED_ROLE");
            id memberActions=CherriGet(CherriGet(memberWorkflow,@"record"),@"actions");
            NSData *memberBytes=[NSPropertyListSerialization dataWithPropertyList:memberActions
                format:NSPropertyListBinaryFormat_v1_0 options:0 error:&error];
            CherriRequire(memberBytes && memberBytes.length<=16*1024*1024, @"DEDICATED_STORED_ACTIONS_BYTES");
            NSString *name=[NSString stringWithFormat:@"stored-actions-%@.original.plist",role];
            CherriWriteOriginal([self.directory URLByAppendingPathComponent:name],memberBytes);
            pins[role]=[self pinAtName:name maximum:16*1024*1024];
        }
        self.storedActionsPinsByRole=[pins copy];
    }
    NSDictionary *seed=request[@"inputSeed"];
    CherriRequire([seed isKindOfClass:NSDictionary.class] &&
        [[NSSet setWithArray:seed.allKeys] isEqual:[NSSet setWithArray:@[@"mode",@"original"]]], @"INPUT_SEED_SCHEMA");
    id input=nil;
    if ([seed[@"mode"] isEqual:@"none"]) {
        CherriRequire(seed[@"original"]==NSNull.null, @"NONE_SEED_HAS_NO_ORIGINAL");
    } else {
        NSData *seedBytes=CherriReadPinned(seed[@"original"],self.runDirectory,16*1024*1024);
        id value=nil;
        if ([seed[@"mode"] isEqual:@"dictionary-json"]) {
            value=[NSJSONSerialization JSONObjectWithData:seedBytes options:0 error:&error];
            CherriRequire([value isKindOfClass:NSDictionary.class], @"CALLER_INPUT_IS_ACTUAL_DICTIONARY");
        } else if (self.dedicated53 && [seed[@"mode"] isEqual:@"utf8-text"]) {
            value=[[NSString alloc] initWithData:seedBytes encoding:NSUTF8StringEncoding];
            CherriRequire([self.context[@"fixtureId"] hasPrefix:@"FN04/"] &&
                [value isEqual:[@"CHERRI-CALLER-" stringByAppendingString:self.context[@"runNonce"]]],
                @"DEDICATED_ORIGINAL_CALLER_TEXT_INPUT");
        } else if ([seed[@"mode"] isEqual:@"png-image"]) {
            value=[UIImage imageWithData:seedBytes];
            CherriRequire([value isKindOfClass:UIImage.class] && [value CGImage]!=NULL, @"CALLER_INPUT_IS_ACTUAL_IMAGE");
        } else CherriRequire(NO, @"UNSUPPORTED_INPUT_SEED");
        input=[[NSClassFromString(@"WFContentCollection") alloc] init];
        CherriSet(input,@"addObject:",value);
    }
    self.frames=[NSMutableArray array];
    self.framesByController=[NSMapTable mapTableWithKeyOptions:NSPointerFunctionsStrongMemory|NSPointerFunctionsObjectPointerPersonality valueOptions:NSPointerFunctionsStrongMemory];
    self.rootController=[[NSClassFromString(@"WFWorkflowController") alloc] init];
    CherriRequire(self.rootController!=nil, @"ACTUAL_CONTROLLER_CONSTRUCTION");
    CherriSet(self.rootController,@"setWorkflow:",workflow);
    CherriSet(self.rootController,@"setInput:",input);
    CherriRequire(!CherriBoolean(self.rootController,@"shouldDisablePrivacyPrompts"), @"NORMAL_PRIVACY_PROMPTS_REQUIRED");
    [self newFrame:self.rootController parent:nil invocation:nil];
    self.traceFD=open([[self.directory URLByAppendingPathComponent:@"native-values.original.jsonl"] fileSystemRepresentation],
                      O_WRONLY|O_CREAT|O_EXCL|O_NOFOLLOW,0600);
    CherriRequire(self.traceFD>=0, @"NATIVE_TRACE_ORIGINAL_CREATE");
    NSMutableArray *classImages=[NSMutableArray array];
    for (NSString *name in @[@"WFDatabase",@"WFWorkflow",@"WFWorkflowController",@"WFContentCollection",@"WFConcreteUIKitUserInterface"])
        [classImages addObject:[self nativeImageForClass:NSClassFromString(name)]];
    NSDictionary *implementation=@{@"schema":@"cherri-native-engine-implementation-observation/1",
        @"bundleIdentifier":NSBundle.mainBundle.bundleIdentifier ?: @"",
        @"executableSHA256":CherriNativeSHA256(CherriReadFile(NSBundle.mainBundle.executableURL,64*1024*1024)),
        @"systemVersion":UIDevice.currentDevice.systemVersion,
        @"operatingSystemVersion":NSProcessInfo.processInfo.operatingSystemVersionString,
        @"deviceUdid":NSProcessInfo.processInfo.environment[@"SIMULATOR_UDID"] ?: @"",
        @"workflowClass":NSStringFromClass([workflow class]),
        @"storageClass":NSStringFromClass([CherriGet(workflow,@"storageProvider") class]),
        @"controllerClass":NSStringFromClass([self.rootController class]),
        @"nativeClassImages":classImages,@"nativeUserInterfaceClass":NSStringFromClass([self.nativeUserInterface class])};
    CherriWriteOriginal([self.directory URLByAppendingPathComponent:@"implementation-observation.original.json"],CherriJSON(implementation));
    __weak typeof(self) weakSelf=self;
    dispatch_after(dispatch_time(DISPATCH_TIME_NOW,30*NSEC_PER_SEC),dispatch_get_main_queue(),^{
        if (!weakSelf.terminal)
            [weakSelf observationFailed:[NSError errorWithDomain:@"CherriStoredWorkflowObservation" code:30
                userInfo:@{NSLocalizedDescriptionKey:@"ORIGINAL_NATIVE_CASE_DEADLINE"}]];
    });
    CherriVoid(self.rootController,@"run");
}

- (void)frameWillStart:(CherriNativeFrame *)frame {
    @synchronized(self) {
        CherriRequire(!frame.started && !frame.finished, @"FRAME_START_EXACTLY_ONCE");
        id workflow=CherriGet(frame.controller,@"workflow");
        [self validateWorkflow:workflow];
        frame.workflowRole=self.dedicated53 ? [self dedicatedRoleForWorkflow:workflow] : nil;
        frame.originalActions=self.dedicated53 ? self.originalActionsByRole[frame.workflowRole] : self.originalActions;
        if (self.dedicated53) [self validateDedicatedFrameParent:frame];
        frame.actions=CherriGet(workflow,@"actions");
        CherriRequire([frame.actions isKindOfClass:NSArray.class] &&
                      frame.actions.count==frame.originalActions.count, @"ACTUAL_ACTION_COUNT");
        for (id action in frame.actions) [self identityForAction:action frame:frame];
        frame.started=YES;
        NSDictionary *input=[self typed:CherriGet(frame.controller,@"input")];
        if (!frame.parentFrameId) {
            NSMutableDictionary *start=[@{@"schema":self.dedicated53 ? @"cherri-dedicated53-stored-engine-start/1" :
                @"cherri-native-stored-engine-start/1",@"context":self.context,
                @"dispatchInvocationId":self.request[@"commandId"],@"storedWorkflowUUID":self.context[@"workflowUUID"],
                @"storedGraphSHA256":self.context[@"storedGraphSHA256"],@"rootFrameId":frame.frameId,@"input":input} mutableCopy];
            if (self.dedicated53) start[@"workflowRegistry"]=self.workflowRegistry;
            CherriWriteOriginal([self.directory URLByAppendingPathComponent:@"engine-start.original.json"],CherriJSON(start));
        }
        NSDictionary *identity=self.dedicated53 ? self.workflowRegistry[frame.workflowRole] : self.context;
        [self event:@"frame-start" frame:frame detail:@{@"parentFrameId":frame.parentFrameId ?: (id)NSNull.null,
            @"parentInvocationId":frame.parentInvocationId ?: (id)NSNull.null,
            @"storedWorkflowUUID":identity[@"workflowUUID"],@"storedGraphSHA256":identity[@"storedGraphSHA256"],
            @"input":input}];
    }
}
- (void)prepareAction:(id)action input:(id)input frame:(CherriNativeFrame *)frame {
    @synchronized(self) {
        CherriRequire(frame.started && !frame.finished && [frame.active objectForKey:action]==nil, @"ACTUAL_ACTION_PREPARE_ORDER");
        NSMutableDictionary *identity=[[self identityForAction:action frame:frame] mutableCopy];
        identity[@"invocationId"]=[NSString stringWithFormat:@"invocation-%lu",(unsigned long)self.invocationCounter++];
        [frame.active setObject:identity forKey:action];
        NSUInteger prepareSequence=self.sequence;
        NSMutableDictionary *detail=[identity mutableCopy];detail[@"input"]=[self typed:input];
        // This is the controller's actual resolved-parameter snapshot at prepare time.
        detail[@"processedParameters"]=[self typed:CherriGet(frame.controller,@"pendingProcessedParameters")];
        [self event:@"action-will-run" frame:frame detail:detail];
        [self progressState:@"active" frame:frame action:identity prepareSequence:@(prepareSequence)];
        Class nested=NSClassFromString(@"WFRunWorkflowAction");
        if (nested && [action isKindOfClass:nested] && ![frame.observedRunActions containsObject:action]) {
            [frame.observedRunActions addObject:action];
            [action addObserver:frame forKeyPath:@"workflowController"
                options:NSKeyValueObservingOptionNew|NSKeyValueObservingOptionInitial context:&CherriChildControllerObservation];
        }
    }
}
- (void)attachChild:(id)controller parent:(CherriNativeFrame *)parent action:(id)action {
    @synchronized(self) {
        NSDictionary *invocation=[parent.active objectForKey:action];
        CherriRequire(parent.started && !parent.finished && invocation &&
            [invocation[@"identifier"] isEqual:@"is.workflow.actions.runworkflow"], @"GENUINE_ACTIVE_RUN_WORKFLOW_PARENT");
        CherriNativeFrame *existing=[self.framesByController objectForKey:controller];
        if (existing) {
            CherriRequire([existing.parentInvocationId isEqual:invocation[@"invocationId"]], @"CHILD_CONTROLLER_PARENT_CHANGED");
            return;
        }
        if (self.dedicated53)
            for (CherriNativeFrame *frame in self.frames)
                CherriRequire(![frame.parentInvocationId isEqual:invocation[@"invocationId"]],
                              @"DEDICATED_EXACT_ONE_CHILD_PER_RUN_ACTION");
        CherriRequire(!CherriBoolean(controller,@"isRunning"), @"CHILD_OBSERVER_ATTACHED_TOO_LATE");
        [self newFrame:controller parent:parent invocation:invocation[@"invocationId"]];
    }
}
- (void)completeAction:(id)action error:(NSError *)error frame:(CherriNativeFrame *)frame {
    @synchronized(self) {
        NSDictionary *active=[frame.active objectForKey:action];
        CherriRequire(frame.started && !frame.finished && active!=nil, @"ACTION_COMPLETION_WITHOUT_PREPARE");
        NSDictionary *identity=[self identityForAction:action frame:frame];
        for (NSString *key in identity) CherriRequire([identity[key] isEqual:active[key]], @"ACTION_IDENTITY_CHANGED");
        NSMutableDictionary *detail=[active mutableCopy];detail[@"error"]=CherriErrorObject(error);
        detail[@"inputAtCompletion"]=[self typed:CherriGet(action,@"input")];
        detail[@"output"]=[self typed:CherriGet(action,@"output")];
        detail[@"controllerPendingInput"]=[self typed:CherriGet(frame.controller,@"pendingActionInput")];
        [self event:@"action-completed" frame:frame detail:detail];
        [frame.active removeObjectForKey:action];
    }
}
- (void)observeProviderAction:(id)action parameters:(id)parameters output:(id)output error:(NSError *)error {
    @try {
        @synchronized(self) {
            CherriNativeFrame *found=nil;NSDictionary *invocation=nil;
            for (CherriNativeFrame *frame in self.frames) {
                NSDictionary *candidate=[frame.active objectForKey:action];
                if (candidate) { CherriRequire(found==nil, @"PROVIDER_MULTIPLE_ACTIVE_FRAMES");found=frame;invocation=candidate; }
            }
            CherriRequire(found && self.providerFD>=0 && !self.terminal, @"PROVIDER_ACTUAL_INVOCATION_JOIN");
            NSData *bytes=CherriJSON(@{@"schema":@"cherri-native-test-provider-invocation/1",
                @"runNonce":self.context[@"runNonce"],@"frameId":found.frameId,
                @"invocationId":invocation[@"invocationId"],@"actualAction":invocation,
                @"uptime":@(NSProcessInfo.processInfo.systemUptime),@"processedParameters":[self typed:parameters],
                @"output":[self typed:output],@"error":CherriErrorObject(error)});
            CherriRequire(self.providerBytes<=CherriTraceByteLimit-bytes.length, @"PROVIDER_TRACE_BYTE_BOUND");
            CherriWriteFD(self.providerFD,bytes);self.providerBytes+=bytes.length;
        }
    } @catch(NSException *exception) { [self observationFailed:CherriExceptionError(exception)]; }
}
- (void)finishFrame:(CherriNativeFrame *)frame error:(NSError *)error cancelled:(BOOL)cancelled {
    @synchronized(self) {
        CherriRequire(frame.started && !frame.finished, @"FRAME_FINISH_EXACTLY_ONCE");
        [self event:@"frame-finished" frame:frame detail:@{@"cancelled":cancelled ? @YES : @NO,
            @"error":CherriErrorObject(error),@"output":[self typed:CherriGet(frame.controller,@"output")],
            @"actionOutputsAtFinish":[self typed:CherriGet(frame.controller,@"actionOutputs")]}];
        frame.finished=YES;
        [self.framesByController removeObjectForKey:frame.controller];
        if (!frame.parentFrameId) [self closeTerminalWithError:error cancelled:cancelled];
    }
}
- (void)closeTerminalWithError:(NSError *)error cancelled:(BOOL)cancelled {
    CherriRequire(!self.terminal && !self.closing, @"TERMINAL_ALREADY_CLOSING_OR_WRITTEN");
    self.closing=YES;
    BOOL allClosed=YES;
    for (CherriNativeFrame *frame in self.frames)
        if (!frame.started || !frame.finished || frame.active.count) allClosed=NO;
    NSMutableArray *cleanupErrors=[NSMutableArray array];
    NSMutableArray *frameCleanup=[NSMutableArray array];
    for (CherriNativeFrame *frame in self.frames) {
        NSArray *errors=nil;
        @try { errors=[frame restore]; }
        @catch(NSException *exception) {
            errors=@[@{@"operation":@"restore-frame", @"error":CherriErrorObject(CherriExceptionError(exception))}];
        }
        [frameCleanup addObject:@{@"frameId":frame.frameId,@"errors":errors ?: @[]}];
        [cleanupErrors addObjectsFromArray:errors ?: @[]];
    }
    // Preserve current provider facts after execution, before releasing the
    // copy-only observer. Neither failure may skip later cleanup.
    if (self.providerFD>=0) {
        @try {
            NSError *providerError=nil;
            NSDictionary *facts=CherriNativeTestActionProviderEvidence(&providerError);
            CherriRequire(facts!=nil,providerError.localizedDescription ?: @"FINAL_PROVIDER_FACTS_REQUIRED");
            CherriWriteOriginal([self.directory URLByAppendingPathComponent:@"provider-final.original.json"],CherriJSON(facts));
            CherriRequire([facts[@"observationErrors"] isKindOfClass:NSArray.class] &&
                [facts[@"observationErrors"] count]==0 && [facts[@"observationErrorsDropped"] unsignedIntegerValue]==0,
                @"PROVIDER_OBSERVATION_ERROR_RECORDED");
        } @catch(NSException *exception) {
            [cleanupErrors addObject:@{@"operation":@"retain-final-provider-facts",
                @"error":CherriErrorObject(CherriExceptionError(exception))}];
        }
    }
    @try {
        if (CherriSetNativeTestActionObserver) CherriSetNativeTestActionObserver(nil);
    } @catch(NSException *exception) {
        [cleanupErrors addObject:@{@"operation":@"clear-provider-observer",
            @"error":CherriErrorObject(CherriExceptionError(exception))}];
    }
    for (NSString *stream in @[@"native-trace",@"provider-trace"]) {
        int fd=[stream isEqual:@"native-trace"] ? self.traceFD : self.providerFD;
        if ([stream isEqual:@"native-trace"]) self.traceFD=-1; else self.providerFD=-1;
        if (fd<0) continue;
        if (fsync(fd)!=0)
            [cleanupErrors addObject:@{@"operation":@"sync-original-stream",@"stream":stream,@"errno":@(errno)}];
        if (close(fd)!=0)
            [cleanupErrors addObject:@{@"operation":@"close-original-stream",@"stream":stream,@"errno":@(errno)}];
    }
    @try { [self progressState:@"finished" frame:nil action:nil prepareSequence:nil]; }
    @catch(NSException *exception) {
        [cleanupErrors addObject:@{@"operation":@"write-final-progress",
            @"error":CherriErrorObject(CherriExceptionError(exception))}];
    }
    CherriWriteOriginal([self.directory URLByAppendingPathComponent:@"engine-cleanup.original.json"],
        CherriJSON(@{@"schema":@"cherri-native-stored-engine-cleanup/1",
            @"runNonce":self.context[@"runNonce"],@"frames":frameCleanup,
            @"errors":cleanupErrors,@"complete":cleanupErrors.count==0 ? @YES : @NO}));
    NSError *terminalError=error ?: self.observationError;
    if ((!allClosed || cleanupErrors.count) && !terminalError)
        terminalError=[NSError errorWithDomain:@"CherriStoredWorkflowObservation" code:2
            userInfo:@{NSLocalizedDescriptionKey:cleanupErrors.count ? @"NATIVE_OBSERVATION_CLEANUP_FAILED" :
                @"NATIVE_FRAME_OR_INVOCATION_NOT_CLOSED"}];
    NSDictionary *trace=self.sequence ? [self pinAtName:@"native-values.original.jsonl" maximum:CherriTraceByteLimit] : (id)NSNull.null;
    NSDictionary *terminal=@{@"schema":self.dedicated53 ? @"cherri-dedicated53-stored-engine-terminal/1" :
        @"cherri-native-stored-engine-terminal/1",@"context":self.context,
        @"dispatchInvocationId":self.request[@"commandId"],@"rootFrameId":self.frames.firstObject.frameId ?: (id)NSNull.null,
        @"outcome":(!terminalError && !cancelled && allClosed && !cleanupErrors.count) ? @"COMPLETED" : @"FAILED",
        @"error":CherriErrorObject(terminalError),@"cancelled":cancelled ? @YES : @NO,
        @"nativeTraceOriginal":trace,
        (self.dedicated53 ? @"storedActionsOriginals" : @"storedActionsOriginal"):
            (self.dedicated53 ? self.storedActionsPinsByRole : self.storedActionsPin) ?: (id)NSNull.null,
        @"finishedUptime":@(NSProcessInfo.processInfo.systemUptime)};
    CherriWriteOriginal([self.directory URLByAppendingPathComponent:@"engine-terminal.original.json"],CherriJSON(terminal));
    self.terminal=YES;
}
- (void)observationFailed:(NSError *)error {
    @synchronized(self) {
        if (self.terminal) return;
        if (!self.observationError) self.observationError=error;
        if (self.closing) return;
        @try {
            if (self.rootController) {
                SEL cancel=NSSelectorFromString(@"cancel");
                if ([self.rootController respondsToSelector:cancel]) CherriVoid(self.rootController,@"cancel");
                else if ([self.rootController respondsToSelector:NSSelectorFromString(@"stop")]) CherriVoid(self.rootController,@"stop");
            }
            if (self.directory && self.context && !self.terminal)
                [self closeTerminalWithError:error cancelled:YES];
        } @catch(NSException *exception) {
            // A missing or incomplete terminal remains an actual failed observation.
            NSLog(@"Cherri native observation stopped: %@",exception.reason);
        }
    }
}
@end
