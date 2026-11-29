#import "NativeEngineValues.h"
#import <UIKit/UIKit.h>
#import <CoreFoundation/CoreFoundation.h>
#import <CommonCrypto/CommonDigest.h>
#import <objc/message.h>
#import <objc/runtime.h>
#import <math.h>
#import <fcntl.h>
#import <unistd.h>
#import <errno.h>

static const NSUInteger CherriValueNodeLimit = 8192;
static const NSUInteger CherriValueDepthLimit = 32;
static const NSUInteger CherriImageByteLimit = 16 * 1024 * 1024;
static const NSUInteger CherriCaseImageByteLimit = 64 * 1024 * 1024;

NSString *CherriNativeSHA256(NSData *data) {
    unsigned char digest[CC_SHA256_DIGEST_LENGTH];
    CC_SHA256_CTX context;
    CC_SHA256_Init(&context);
    const uint8_t *bytes = data.bytes;
    NSUInteger offset = 0;
    while (offset < data.length) {
        CC_LONG count = (CC_LONG)MIN((NSUInteger)UINT32_MAX, data.length - offset);
        CC_SHA256_Update(&context, bytes + offset, count);
        offset += count;
    }
    CC_SHA256_Final(digest, &context);
    NSMutableString *result = [NSMutableString stringWithCapacity:64];
    for (NSUInteger i = 0; i < sizeof(digest); i++) [result appendFormat:@"%02x", digest[i]];
    return result;
}

static void CherriValueFail(NSString *reason) {
    @throw [NSException exceptionWithName:@"CherriNativeValueObservation"
                                   reason:reason userInfo:nil];
}

static id CherriStoredGetter(id object, NSString *name) {
    SEL selector = NSSelectorFromString(name);
    Method method = class_getInstanceMethod(object_getClass(object), selector);
    if (!method || method_getNumberOfArguments(method) != 2) {
        CherriValueFail([@"MISSING_STORED_GETTER:" stringByAppendingString:name]);
    }
    char *type = method_copyReturnType(method);
    BOOL objectReturn = type && type[0] == '@';
    free(type);
    if (!objectReturn) CherriValueFail([@"NON_OBJECT_GETTER:" stringByAppendingString:name]);
    return ((id (*)(id, SEL))objc_msgSend)(object, selector);
}

static BOOL CherriIsClass(id value, NSString *className) {
    Class cls = NSClassFromString(className);
    return cls && [value isKindOfClass:cls];
}

static BOOL CherriIsBoolean(NSNumber *number) {
    return CFGetTypeID((__bridge CFTypeRef)number) == CFBooleanGetTypeID();
}

static NSString *CherriPlistKind(id value) {
    if (value == NSNull.null) return @"null";
    if ([value isKindOfClass:NSString.class]) return @"string";
    if ([value isKindOfClass:NSNumber.class]) {
        if (CherriIsBoolean(value)) return @"boolean";
        return CFNumberIsFloatType((__bridge CFNumberRef)value) ? @"real" : @"integer";
    }
    if ([value isKindOfClass:NSData.class]) return @"data";
    if ([value isKindOfClass:NSDate.class]) return @"date";
    if ([value isKindOfClass:NSArray.class]) return @"array";
    if ([value isKindOfClass:NSDictionary.class]) return @"dictionary";
    CherriValueFail([@"UNSUPPORTED_STORED_PLIST_CLASS:" stringByAppendingString:NSStringFromClass([value class])]);
    return @"unreachable";
}

static BOOL CherriPlistEqualAtDepth(id left, id right, NSUInteger depth, NSUInteger *nodes) {
    if (depth > CherriValueDepthLimit || ++(*nodes) > CherriValueNodeLimit)
        CherriValueFail(@"STORED_PLIST_COMPARISON_BOUNDS");
    NSString *kind = CherriPlistKind(left);
    if (![kind isEqualToString:CherriPlistKind(right)]) return NO;
    if ([kind isEqualToString:@"array"]) {
        NSArray *a = left, *b = right;
        if (a.count != b.count) return NO;
        for (NSUInteger i = 0; i < a.count; i++)
            if (!CherriPlistEqualAtDepth(a[i], b[i], depth + 1, nodes)) return NO;
        return YES;
    }
    if ([kind isEqualToString:@"dictionary"]) {
        NSDictionary *a = left, *b = right;
        if (a.count != b.count) return NO;
        for (id key in a) {
            if (![key isKindOfClass:NSString.class]) CherriValueFail(@"NON_STRING_STORED_PLIST_KEY");
            if (!b[key] || !CherriPlistEqualAtDepth(a[key], b[key], depth + 1, nodes)) return NO;
        }
        return YES;
    }
    if ([kind isEqualToString:@"real"]) {
        double a = [left doubleValue], b = [right doubleValue];
        if (!isfinite(a) || !isfinite(b)) CherriValueFail(@"NONFINITE_STORED_PLIST_REAL");
        // Preserve a signed zero instead of merging it with the other zero.
        return a == b && (a != 0 || signbit(a) == signbit(b));
    }
    return [left isEqual:right];
}

BOOL CherriNativePlistsEqual(id left, id right, NSError **error) {
    @try {
        if (!left || !right) CherriValueFail(@"ABSENT_STORED_PLIST");
        NSUInteger nodes = 0;
        return CherriPlistEqualAtDepth(left, right, 0, &nodes);
    } @catch (NSException *exception) {
        if (error) *error = [NSError errorWithDomain:@"CherriNativeValueObservation" code:1
            userInfo:@{NSLocalizedDescriptionKey:exception.reason ?: exception.name}];
        return NO;
    }
}

@interface CherriNativeValueEncoder ()
@property(nonatomic) NSURL *directory;
@property(nonatomic) NSString *memberPrefix;
@property(nonatomic) NSUInteger nodes;
@property(nonatomic) NSUInteger imageBytes;
@end

@implementation CherriNativeValueEncoder

- (instancetype)initWithDirectory:(NSURL *)directory memberPrefix:(NSString *)memberPrefix {
    self = [super init];
    if (self) {
        _directory = directory;
        _memberPrefix = [memberPrefix copy];
        _imageBytes = 0;
    }
    return self;
}

- (NSDictionary *)encodeValue:(id)value error:(NSError **)error {
    @synchronized (self) {
        @try {
            self.nodes = 0;
            return [self value:value depth:0 representationKeys:NO];
        } @catch (NSException *exception) {
            if (error) *error = [NSError errorWithDomain:@"CherriNativeValueObservation" code:2
                userInfo:@{NSLocalizedDescriptionKey:exception.reason ?: exception.name}];
            return nil;
        }
    }
}

- (NSDictionary *)image:(UIImage *)image base:(NSMutableDictionary *)base {
    CGImageRef cgImage = image.CGImage;
    if (!cgImage) CherriValueFail(@"IMAGE_HAS_NO_ACTUAL_CGIMAGE");
    size_t width = CGImageGetWidth(cgImage), height = CGImageGetHeight(cgImage);
    if (width == 0 || height == 0 || width > 65536 || height > 65536 || width > 16777216 / height ||
        !isfinite(image.scale) || image.scale <= 0 ||
        image.imageOrientation < 0 || image.imageOrientation > 7)
        CherriValueFail(@"ACTUAL_IMAGE_GEOMETRY_BOUNDS");
    NSData *png = UIImagePNGRepresentation(image);
    if (!png || png.length == 0 || png.length > CherriImageByteLimit)
        CherriValueFail(@"ACTUAL_IMAGE_PNG_BOUNDS");
    NSString *digest = CherriNativeSHA256(png);
    NSString *name = [digest stringByAppendingString:@".png"];
    NSURL *images = [self.directory URLByAppendingPathComponent:@"images" isDirectory:YES];
    NSError *error = nil;
    if (![NSFileManager.defaultManager createDirectoryAtURL:images withIntermediateDirectories:NO
        attributes:@{NSFilePosixPermissions:@0700} error:&error] &&
        error.code != NSFileWriteFileExistsError) CherriValueFail(@"IMAGE_DIRECTORY_CREATE");
    NSNumber *isDirectory = nil, *isSymlink = nil;
    if (![images getResourceValue:&isDirectory forKey:NSURLIsDirectoryKey error:&error] ||
        ![images getResourceValue:&isSymlink forKey:NSURLIsSymbolicLinkKey error:&error] ||
        !isDirectory.boolValue || isSymlink.boolValue) CherriValueFail(@"IMAGE_DIRECTORY_IDENTITY");
    NSURL *path = [images URLByAppendingPathComponent:name];
    int fd = open(path.fileSystemRepresentation, O_WRONLY | O_CREAT | O_EXCL | O_NOFOLLOW, 0600);
    if (fd < 0 && errno == EEXIST) {
        NSNumber *link = nil, *regular = nil;
        if (![path getResourceValue:&link forKey:NSURLIsSymbolicLinkKey error:&error] ||
            ![path getResourceValue:&regular forKey:NSURLIsRegularFileKey error:&error] ||
            link.boolValue || !regular.boolValue) CherriValueFail(@"IMAGE_EXISTING_FILE_IDENTITY");
        NSData *existing = [NSData dataWithContentsOfURL:path options:NSDataReadingMappedIfSafe error:&error];
        if (![existing isEqualToData:png]) CherriValueFail(@"IMAGE_EXISTING_BYTES_CHANGED");
    } else if (fd < 0) {
        CherriValueFail(@"IMAGE_ORIGINAL_OPEN");
    } else {
        BOOL complete = YES;
        if (self.imageBytes > CherriCaseImageByteLimit - png.length) {
            close(fd);
            CherriValueFail(@"CASE_IMAGE_BYTE_BOUND");
        }
        const uint8_t *bytes = png.bytes;
        NSUInteger written = 0;
        while (written < png.length) {
            ssize_t n = write(fd, bytes + written, png.length - written);
            if (n < 0 && errno == EINTR) continue;
            if (n <= 0) { complete = NO; break; }
            written += (NSUInteger)n;
        }
        if (fsync(fd) != 0) complete = NO;
        if (close(fd) != 0) complete = NO;
        if (!complete) CherriValueFail(@"IMAGE_ORIGINAL_WRITE");
        self.imageBytes += png.length;
    }
    base[@"kind"] = @"UIIMAGE_CGIMAGE";
    base[@"pixelWidth"] = @(width);
    base[@"pixelHeight"] = @(height);
    base[@"imageScale"] = @(image.scale);
    base[@"imageOrientation"] = @(image.imageOrientation);
    base[@"pngOriginal"] = @{@"path":[NSString stringWithFormat:@"%@/images/%@",self.memberPrefix,name],
                            @"bytes":@(png.length), @"sha256":digest};
    return base;
}

- (NSDictionary *)value:(id)value depth:(NSUInteger)depth representationKeys:(BOOL)representationKeys {
    if (depth > CherriValueDepthLimit || ++self.nodes > CherriValueNodeLimit)
        CherriValueFail(@"OBSERVED_VALUE_BOUNDS");
    if (!value) return @{@"present":@NO, @"nativeClass":NSNull.null, @"kind":@"NIL"};
    NSMutableDictionary *base = [@{@"present":@YES,
        @"nativeClass":NSStringFromClass([value class])} mutableCopy];
    if (value == NSNull.null) {
        base[@"kind"] = @"NSNULL";
    } else if ([value isKindOfClass:UIImage.class]) {
        return [self image:value base:base];
    } else if ([value isKindOfClass:NSAttributedString.class]) {
        base[@"kind"] = @"NSATTRIBUTEDSTRING";
        base[@"plainString"] = [self value:[value string] depth:depth + 1 representationKeys:NO];
    } else if ([value isKindOfClass:NSString.class]) {
        if ([value lengthOfBytesUsingEncoding:NSUTF8StringEncoding] > 2 * 1024 * 1024)
            CherriValueFail(@"OBSERVED_STRING_BYTE_BOUND");
        base[@"kind"] = @"NSSTRING";
        base[@"value"] = value;
    } else if ([value isKindOfClass:NSNumber.class]) {
        CFTypeID type = CFGetTypeID((__bridge CFTypeRef)value), boolean = CFBooleanGetTypeID();
        base[@"cfTypeId"] = @(type);
        base[@"cfBooleanTypeId"] = @(boolean);
        if (type == boolean) {
            base[@"kind"] = @"CFBOOLEAN";
            base[@"value"] = [value boolValue] ? @YES : @NO;
        } else {
            if (!isfinite([value doubleValue])) CherriValueFail(@"OBSERVED_NONFINITE_NUMBER");
            base[@"kind"] = @"NSNUMBER";
            base[@"value"] = value;
        }
    } else if (CherriIsClass(value, @"WFObjectType")) {
        base[@"kind"] = @"WFOBJECTTYPE";
        base[@"declaredClassName"] = [self value:CherriStoredGetter(value, @"className")
            depth:depth + 1 representationKeys:NO];
    } else if (CherriIsClass(value, @"WFObjectRepresentation")) {
        base[@"kind"] = @"WFOBJECTREPRESENTATION";
        base[@"observationSource"] = @"stored-object-getter";
        base[@"object"] = [self value:CherriStoredGetter(value, @"object")
            depth:depth + 1 representationKeys:NO];
    } else if (CherriIsClass(value, @"WFNumberContentItem")) {
        base[@"kind"] = @"WFNUMBERCONTENTITEM";
        base[@"number"] = [self value:CherriStoredGetter(value, @"number")
            depth:depth + 1 representationKeys:NO];
    } else if (CherriIsClass(value, @"WFContentCollection")) {
        id items = CherriStoredGetter(value, @"items");
        if (![items isKindOfClass:NSArray.class] && ![items isKindOfClass:NSOrderedSet.class])
            CherriValueFail(@"CONTENT_COLLECTION_ITEM_CONTAINER");
        base[@"kind"] = @"WFCONTENTCOLLECTION";
        base[@"itemContainerClass"] = NSStringFromClass([items class]);
        base[@"cardinality"] = @([items count]);
        NSMutableArray *rows = [NSMutableArray array];
        for (id item in items) [rows addObject:[self value:item depth:depth + 1 representationKeys:NO]];
        base[@"items"] = rows;
    } else if (CherriIsClass(value, @"WFContentItem")) {
        if (CherriIsClass(value, @"WFStringContentItem")) base[@"kind"] = @"WFSTRINGCONTENTITEM";
        else if (CherriIsClass(value, @"WFDictionaryContentItem")) base[@"kind"] = @"WFDICTIONARYCONTENTITEM";
        else if (CherriIsClass(value, @"WFImageContentItem")) base[@"kind"] = @"WFIMAGECONTENTITEM";
        else base[@"kind"] = @"WFCONTENTITEM";
        base[@"representationSource"] = @"stored-representationsByType";
        id representations = CherriStoredGetter(value, @"storedRepresentationsByType");
        if (![representations isKindOfClass:NSDictionary.class])
            CherriValueFail(@"CONTENT_ITEM_REPRESENTATION_CONTAINER");
        base[@"representations"] = [self value:representations depth:depth + 1 representationKeys:YES];
    } else if ([value isKindOfClass:NSArray.class] || [value isKindOfClass:NSOrderedSet.class]) {
        base[@"kind"] = [value isKindOfClass:NSArray.class] ? @"NSARRAY" : @"NSORDEREDSET";
        base[@"cardinality"] = @([value count]);
        NSMutableArray *rows = [NSMutableArray array];
        for (id item in value) [rows addObject:[self value:item depth:depth + 1 representationKeys:NO]];
        base[@"items"] = rows;
    } else if ([value isKindOfClass:NSDictionary.class]) {
        base[@"kind"] = @"NSDICTIONARY";
        base[@"cardinality"] = @([value count]);
        NSMutableArray *entries = [NSMutableArray array];
        for (id key in value) {
            if (![key isKindOfClass:NSString.class] &&
                !(representationKeys && CherriIsClass(key, @"WFObjectType")))
                CherriValueFail(@"OBSERVED_DICTIONARY_KEY_CLASS");
            [entries addObject:@{@"key":[self value:key depth:depth + 1 representationKeys:NO],
                @"value":[self value:value[key] depth:depth + 1 representationKeys:NO]}];
        }
        // Keep the native enumeration order; it is not a language-level ordering claim.
        base[@"entries"] = entries;
    } else {
        // This record remains an explicit unsupported observation in the strict decoder.
        // Description/string coercion would hide the actual native type.
        base[@"kind"] = @"UNOBSERVED";
    }
    return base;
}

@end
