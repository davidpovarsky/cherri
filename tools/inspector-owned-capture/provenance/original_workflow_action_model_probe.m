// Read-only native action admission witness for copied synthetic evidence.
// Does not open WFDatabase, execute actions, import, export, or persist records.
// Compile without ARC for checked dynamic init-family dispatch.
#import <Foundation/Foundation.h>
#import <CommonCrypto/CommonDigest.h>
#import <objc/runtime.h>
#import <objc/message.h>
#import <dlfcn.h>

static void need(BOOL condition, NSString *reason) {
    if (!condition) @throw [NSException exceptionWithName:@"CherriNativeModelProbe"
                                                  reason:reason userInfo:nil];
}
static void method(id receiver, const char *name, unsigned arguments, const char *returns) {
    Method value = class_getInstanceMethod(object_getClass(receiver), sel_registerName(name));
    need(value && method_getNumberOfArguments(value) == arguments, @(name));
    char *type = method_copyReturnType(value);
    BOOL valid = type && strchr(returns, type[0]);
    free(type);
    need(valid, @(name));
}
static id get(id receiver, const char *name) {
    method(receiver, name, 2, "@#");
    return ((id(*)(id,SEL))objc_msgSend)(receiver, sel_registerName(name));
}
static NSData *readOriginal(NSString *path) {
    need(path.isAbsolutePath, @"absolute evidence path required");
    NSDictionary *attributes = [[NSFileManager defaultManager] attributesOfItemAtPath:path error:NULL];
    need([attributes[NSFileType] isEqual:NSFileTypeRegular], @"regular evidence file required");
    unsigned long long size = [attributes[NSFileSize] unsignedLongLongValue];
    need(size > 0 && size <= 4 * 1024 * 1024, @"bounded evidence file required");
    NSData *data = [NSData dataWithContentsOfFile:path];
    need(data != nil && data.length == size, @"evidence read changed");
    return data;
}
static NSString *sha256(NSData *data) {
    unsigned char digest[CC_SHA256_DIGEST_LENGTH];
    CC_SHA256(data.bytes, (CC_LONG)data.length, digest);
    NSMutableString *text = [NSMutableString stringWithCapacity:CC_SHA256_DIGEST_LENGTH * 2];
    for (NSUInteger index = 0; index < CC_SHA256_DIGEST_LENGTH; index++)
        [text appendFormat:@"%02x", digest[index]];
    return text;
}
static id plist(NSData *data) {
    NSError *error = nil;
    id value = [NSPropertyListSerialization propertyListWithData:data
        options:NSPropertyListImmutable format:NULL error:&error];
    need(value != nil && error == nil, @"invalid input property list");
    return value;
}
static NSString *binaryPlist(id value) {
    NSError *error = nil;
    NSData *data = [NSPropertyListSerialization dataWithPropertyList:value
        format:NSPropertyListBinaryFormat_v1_0 options:0 error:&error];
    need(data != nil && error == nil && data.length <= 4 * 1024 * 1024,
         @"native serialized property list is invalid or oversized");
    return [data base64EncodedStringWithOptions:0];
}
// One witnessed Apple representation difference. Raw trees and equality flags
// remain in the output; the Python observer independently validates typed trees.
static NSString *const NothingParameterRule = @"wf-nothing-absent-parameters-to-empty/1";
static BOOL nothingParametersAdded(Class actual, NSDictionary *original, NSDictionary *native) {
    Class nothing = NSClassFromString(@"WFNothingAction");
    if (!nothing || actual != nothing ||
        ![original isKindOfClass:NSDictionary.class] ||
        ![native isKindOfClass:NSDictionary.class] ||
        ![original[@"WFWorkflowActionIdentifier"] isEqual:@"is.workflow.actions.nothing"] ||
        ![native[@"WFWorkflowActionIdentifier"] isEqual:@"is.workflow.actions.nothing"] ||
        original[@"WFWorkflowActionParameters"] != nil) return NO;
    id parameters = native[@"WFWorkflowActionParameters"];
    if (![parameters isKindOfClass:NSDictionary.class] || [parameters count] != 0 ||
        native.count != original.count + 1) return NO;
    NSMutableDictionary *remaining = [[native mutableCopy] autorelease];
    [remaining removeObjectForKey:@"WFWorkflowActionParameters"];
    return [remaining isEqual:original];
}
static NSDictionary *difference(NSString *surface, NSUInteger index) {
    return @{@"surface":surface, @"index":@(index), @"rule":NothingParameterRule};
}
int main(int argc, const char **argv) {
    @autoreleasepool {
        @try {
            need(argc == 4, @"usage: probe copied-actions.plist copied-unsigned.shortcut synthetic-name");
            NSString *name = @(argv[3]);
            NSRegularExpression *pattern = [NSRegularExpression
                regularExpressionWithPattern:@"cherri-[a-z0-9-]{1,120}" options:0 error:NULL];
            NSRange full = NSMakeRange(0, name.length);
            need(NSEqualRanges([pattern rangeOfFirstMatchInString:name options:0 range:full], full),
                 @"synthetic name scope required");
            NSString *device = NSProcessInfo.processInfo.environment[@"SIMULATOR_UDID"];
            need(device.length == 36, @"simulator execution required");
            NSData *actionsData = readOriginal(@(argv[1]));
            NSData *unsignedData = readOriginal(@(argv[2]));
            NSArray *stored = plist(actionsData);
            NSDictionary *root = plist(unsignedData);
            need([stored isKindOfClass:NSArray.class] && stored.count > 0 && stored.count <= 2048,
                 @"nonempty bounded action array required");
            need([root isKindOfClass:NSDictionary.class] &&
                 [root[@"WFWorkflowActions"] isKindOfClass:NSArray.class] &&
                 [root[@"WFWorkflowActions"] isEqual:stored], @"unsigned and stored graph mismatch");
            need(dlopen("/System/Library/PrivateFrameworks/WorkflowKit.framework/WorkflowKit",
                        RTLD_LAZY | RTLD_LOCAL) != NULL, @"WorkflowKit unavailable");
            need(dlopen("/System/Library/PrivateFrameworks/ActionKit.framework/ActionKit",
                        RTLD_LAZY | RTLD_LOCAL) != NULL, @"ActionKit unavailable");
            Class actionClass = NSClassFromString(@"WFAction");
            Class missingClass = NSClassFromString(@"WFMissingAction");
            id registry = get(NSClassFromString(@"WFActionRegistry"), "sharedRegistry");
            method(actionClass, "actionsFromSerializedRepresentations:actionRegistry:", 4, "@");
            NSArray *actions = ((id(*)(id,SEL,id,id))objc_msgSend)(actionClass,
                sel_registerName("actionsFromSerializedRepresentations:actionRegistry:"), stored, registry);
            need([actions isKindOfClass:NSArray.class] && actions.count == stored.count,
                 @"native decoded action count mismatch");
            NSMutableArray *rows = [NSMutableArray array];
            NSMutableArray *serialized = [NSMutableArray array];
            NSMutableArray *differences = [NSMutableArray array];
            for (NSUInteger index = 0; index < actions.count; index++) {
                id action = actions[index];
                Class actual = [action class];
                need(actual != actionClass && [actual isSubclassOfClass:actionClass] &&
                     (!missingClass || ![action isKindOfClass:missingClass]) &&
                     ![NSStringFromClass(actual) hasPrefix:@"WFMissing"],
                     @"missing or unrecognized native action");
                NSString *identifier = get(action, "identifier");
                need([identifier isKindOfClass:NSString.class] &&
                     [stored[index] isKindOfClass:NSDictionary.class] &&
                     [identifier isEqual:stored[index][@"WFWorkflowActionIdentifier"]],
                     @"native action identifier mismatch");
                NSDictionary *value = get(action, "serializedRepresentation");
                BOOL equal = [value isKindOfClass:NSDictionary.class] && [value isEqual:stored[index]];
                need(equal || nothingParametersAdded(actual, stored[index], value),
                     @"native action serialization mismatch");
                if (!equal) [differences addObject:difference(@"nativeSerializedActions", index)];
                [serialized addObject:value];
                [rows addObject:@{@"class":NSStringFromClass(actual), @"identifier":identifier,
                                   @"serializedEqualToStored":@(equal)}];
            }
            Class fileClass = NSClassFromString(@"WFWorkflowFile");
            id allocated = [fileClass alloc];
            method(allocated, "initWithDictionary:name:performMigration:", 5, "@");
            id file = ((id(*)(id,SEL,id,id,BOOL))objc_msgSend)(allocated,
                sel_registerName("initWithDictionary:name:performMigration:"), root, name, NO);
            need(file != nil, @"native workflow file constructor failed");
            id fileActions = get(file, "actions");
            need([fileActions isKindOfClass:NSArray.class] && [fileActions count] == stored.count,
                 @"native file action count mismatch");
            method(file, "recordRepresentationWithError:", 3, "@");
            NSError *error = nil;
            id record = ((id(*)(id,SEL,NSError**))objc_msgSend)(file,
                sel_registerName("recordRepresentationWithError:"), &error);
            need(record != nil && error == nil, @"native record constructor failed");
            id recordActions = get(record, "actions");
            need([recordActions isKindOfClass:NSArray.class] && [recordActions count] == stored.count,
                 @"native record payload mismatch");
            for (NSUInteger index = 0; index < stored.count; index++) {
                id value = recordActions[index];
                BOOL equal = [value isKindOfClass:NSDictionary.class] && [value isEqual:stored[index]];
                need(equal || nothingParametersAdded([actions[index] class], stored[index], value),
                     @"native record payload mismatch");
                if (!equal) [differences addObject:difference(@"nativeRecordActions", index)];
            }
            [differences sortUsingComparator:^NSComparisonResult(NSDictionary *left, NSDictionary *right) {
                NSComparisonResult surface = [left[@"surface"] compare:right[@"surface"]];
                return surface == NSOrderedSame ? [left[@"index"] compare:right[@"index"]] : surface;
            }];
            NSDictionary *result = @{
                @"schema":@"cherri-native-action-model/2",
                @"actionsBlobSHA256":sha256(actionsData), @"unsignedSHA256":sha256(unsignedData),
                @"deviceUdid":device,
                @"operatingSystemVersion":NSProcessInfo.processInfo.operatingSystemVersionString,
                @"nativeDecodedActionCount":@(actions.count), @"nativeActions":rows,
                @"nativeSerializedActionsEqualStored":@([serialized isEqual:stored]),
                @"nativeRecordActionsEqualStored":@([recordActions isEqual:stored]),
                @"representationDifferences":differences,
                @"nativeFileActionCount":@([fileActions count]),
                @"nativeRecordPayloadCount":@([recordActions count]),
                @"nativeSerializedActionsPlistBase64":binaryPlist(serialized),
                @"nativeRecordActionsPlistBase64":binaryPlist(recordActions)
            };
            NSData *encoded = [NSJSONSerialization dataWithJSONObject:result
                options:NSJSONWritingSortedKeys error:NULL];
            need(encoded != nil && encoded.length <= 12 * 1024 * 1024, @"bounded JSON output required");
            fwrite(encoded.bytes, 1, encoded.length, stdout);
            fputc('\n', stdout);
            fflush(stdout);
            return 0;
        } @catch (NSException *error) {
            fprintf(stderr, "NATIVE_ACTION_MODEL_REJECTED: %s\n", (error.reason ?: error.name).UTF8String);
            return 1;
        }
    }
}
