#import <Foundation/Foundation.h>

NS_ASSUME_NONNULL_BEGIN

// Encodes observed objects without asking ContentKit to coerce them.
@interface CherriNativeValueEncoder : NSObject
- (instancetype)initWithDirectory:(NSURL *)directory memberPrefix:(NSString *)memberPrefix;
- (nullable NSDictionary *)encodeValue:(nullable id)value error:(NSError **)error;
@end

// Foundation's isEqual: considers some unlike numeric plist types equal.
BOOL CherriNativePlistsEqual(id left, id right, NSError **error);
NSString *CherriNativeSHA256(NSData *data);

NS_ASSUME_NONNULL_END
