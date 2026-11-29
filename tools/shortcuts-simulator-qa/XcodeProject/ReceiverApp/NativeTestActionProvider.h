#import <Foundation/Foundation.h>

NS_ASSUME_NONNULL_BEGIN

/// Actual provider execution values only. The observer cannot change the
/// action result and must copy/encode values synchronously while they are live.
typedef void (^CherriNativeTestActionObserver)(
    id action, id _Nullable actualProcessedParameters,
    id _Nullable actualOutput, NSError * _Nullable actualError);

/// Registers only the three original com.example fixture action identifiers.
/// Definitions are derived from actual bundled native template objects and
/// checked through the observed APIs before registration. No Apple action or
/// method is replaced; native execution qualification remains separate.
FOUNDATION_EXPORT BOOL CherriRegisterNativeTestActions(NSError **error);

/// Set before dispatch and clear after it. No expected value is accepted.
FOUNDATION_EXPORT void CherriSetNativeTestActionObserver(
    CherriNativeTestActionObserver _Nullable observer);

/// Actual runtime registration, definition, implementation-image and callback
/// error facts. The owner still has to bind exact source/binary originals.
FOUNDATION_EXPORT NSDictionary * _Nullable
CherriNativeTestActionProviderEvidence(NSError **error);

NS_ASSUME_NONNULL_END
