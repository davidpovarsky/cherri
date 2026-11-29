#import "NativeTestActionProvider.h"
#import "NativeEngineValues.h"
#import <CoreFoundation/CoreFoundation.h>
#import <objc/message.h>
#import <objc/runtime.h>
#import <mach-o/loader.h>
#import <mach/machine.h>
#import <dlfcn.h>
#import <sys/stat.h>
#import <fcntl.h>
#import <unistd.h>
#import <errno.h>
#import <math.h>

// Source authorities, not expected runtime outputs:
// p15_call_order_test.go: p15C01Custom
//   SHA256 4dfe0da5d869269c435933f622423a47b74d02c6ff5667f7b40a8211b0d17c06
// p15_call_acceptance_test.go: p15C02Custom
//   SHA256 a3e407c248fef627fee62f00d7d730a7787d751b416093b7498528f549cd7aa6
// p15_typed_capture_acceptance_test.go: p15RP14Source
//   SHA256 74f1f2bfa24ff273c1a29ad343cdbb8e5e173f7fcb37f76af3b7a28c26322474
//
// Real iOS 27 /24A434 ABI authority:
// ios-metadata.original.json SHA256
// 7b68701c63cbee0fe1e0bde91e070813566ff5ded90856fa349e554711ccbf39
// The later actual WFActionRequest metadata has actionIdentifier,
// serializedParameters, result, setResult:, and the two-object initializer.
// Actual modern definition objects and dictionary grammar are retained by
// original-ios-instance-intake-02 / ios-instance-inspection.original.json:
// SHA256 70695fd4799f934f9abef23a7de55f9195f123729f73c98e616f5a3205aecec7.
// Custody SHA256 50ed31dc3f0816aebde18dbf9343ff1fb17a2e664a16b3a2e092c4c4a21e534b.
// No test case name, expected value or marker participates in computation.

@protocol CherriObservedActionABI <NSObject>
- (instancetype)initWithIdentifier:(NSString *)identifier definition:(id)definition
              serializedParameters:(NSDictionary *)parameters;
- (NSString *)identifier;
- (NSDictionary *)serializedParameters;
- (id)processedParameters;
- (id)output;
- (void)setOutput:(id)output;
- (id)definition;
- (id)parameterForKey:(NSString *)key;
- (NSDictionary *)parametersByKey;
@end

@protocol CherriObservedProviderABI <NSObject>
- (void)setDelegate:(id)delegate;
@end

@protocol CherriObservedRequestABI <NSObject>
- (NSString *)actionIdentifier;
- (NSDictionary *)serializedParameters;
- (id)result;
- (void)setResult:(id)action;
@end

@protocol CherriObservedRegistryABI <NSObject>
- (NSDictionary *)actionsByIdentifier;
- (void)addActions:(id)actions fromActionProvider:(id)provider;
- (id)createActionWithIdentifier:(NSString *)identifier
          serializedParameters:(NSDictionary *)parameters;
@end

@protocol CherriObservedDefinitionABI <NSObject>
- (instancetype)initWithDictionary:(NSDictionary *)dictionary;
- (id)objectForKey:(NSString *)key;
- (id)definitionByAddingEntriesInDictionary:(NSDictionary *)entries;
- (id)definitionByRemovingKey:(NSString *)key;
@end

@protocol CherriObservedParameterABI <NSObject>
- (NSString *)key;
- (id)definition;
@end

@protocol CherriObservedCollectionABI <NSObject>
- (void)addObject:(id)object;
- (id)items;
@end

static NSString * const CherriC01 = @"com.example.c01.order";
static NSString * const CherriC02 = @"com.example.c02.binding";
static NSString * const CherriTypedCapture = @"com.example.p15.typed-capture";
static const NSUInteger CherriProviderRequestLimit = 256;
static const NSUInteger CherriProviderTextByteLimit = 2 * 1024 * 1024;
static const NSUInteger CherriProviderBinaryByteLimit = 32 * 1024 * 1024;

static NSObject *CherriProviderLock;
static Class CherriProviderClass;
static NSDictionary<NSString *, Class> *CherriActionClasses;
static id CherriProvider;
static NSDictionary<NSString *, id> *CherriDefinitions;
static NSDictionary<NSString *, id> *CherriTemplateActions;
static NSDictionary<NSString *, id> *CherriTemplateActionDefinitions;
static NSDictionary<NSString *, id> *CherriTemplateParameterDefinitions;
static NSDictionary<NSString *, NSArray<NSDictionary *> *> *CherriParameterOrigins;
static NSArray *CherriRegisteredPrototypes;
static CherriNativeTestActionObserver CherriProviderObserver;
static NSMutableArray<NSDictionary *> *CherriProviderObservationErrors;
static NSUInteger CherriProviderInvocations;
static NSUInteger CherriProviderObservationErrorsDropped;
static BOOL CherriProviderRegistrationAttempted;
static BOOL CherriProviderRegistered;
static NSError *CherriProviderRegistrationError;

static NSError *CherriProviderError(NSString *code) {
    return [NSError errorWithDomain:@"CherriNativeTestActionProvider" code:1
        userInfo:@{NSLocalizedDescriptionKey:code}];
}

static void CherriProviderFail(NSString *code) {
    @throw [NSException exceptionWithName:@"CherriNativeTestActionProvider"
                                 reason:code userInfo:nil];
}

static void CherriProviderInitialize(void) {
    static dispatch_once_t once;
    dispatch_once(&once, ^{
        CherriProviderLock = [NSObject new];
        CherriProviderObservationErrors = [NSMutableArray new];
    });
}

static NSArray<NSString *> *CherriIdentifiers(void) {
    return @[CherriC01, CherriC02, CherriTypedCapture];
}

static BOOL CherriOwnedIdentifier(id identifier) {
    return [identifier isKindOfClass:NSString.class] &&
        [CherriIdentifiers() containsObject:identifier];
}

static void CherriRequireMethod(Class cls, BOOL classMethod,
                                NSString *name, const char *encoding) {
    Method method = classMethod
        ? class_getClassMethod(cls, NSSelectorFromString(name))
        : class_getInstanceMethod(cls, NSSelectorFromString(name));
    if (!method || strcmp(method_getTypeEncoding(method), encoding) != 0)
        CherriProviderFail([NSString stringWithFormat:@"OBSERVED_ABI_CHANGED:%@.%@",
            NSStringFromClass(cls),name]);
}

static void CherriRequireOriginalABI(void) {
    Class action = NSClassFromString(@"WFAction");
    Class provider = NSClassFromString(@"WFActionProvider");
    Class definition = NSClassFromString(@"WFActionDefinition");
    Class registry = NSClassFromString(@"WFActionRegistry");
    Class request = NSClassFromString(@"WFActionRequest");
    Class collection = NSClassFromString(@"WFContentCollection");
    Class parameterDefinition = NSClassFromString(@"WFParameterDefinition");
    if (!action || !provider || !definition || !registry || !request || !collection || !parameterDefinition)
        CherriProviderFail(@"ACTUAL_IOS_PROVIDER_CLASSES_UNAVAILABLE");
    CherriRequireMethod(action, NO, @"initWithIdentifier:definition:serializedParameters:", "@40@0:8@16@24@32");
    CherriRequireMethod(action, NO, @"runWithInput:error:", "v32@0:8@16^@24");
    CherriRequireMethod(action, NO, @"processedParameters", "@16@0:8");
    CherriRequireMethod(action, NO, @"setOutput:", "v24@0:8@16");
    CherriRequireMethod(action, NO, @"output", "@16@0:8");
    CherriRequireMethod(action, NO, @"identifier", "@16@0:8");
    CherriRequireMethod(action, NO, @"serializedParameters", "@16@0:8");
    CherriRequireMethod(action, NO, @"definition", "@16@0:8");
    CherriRequireMethod(action, NO, @"parameterForKey:", "@24@0:8@16");
    CherriRequireMethod(action, NO, @"parametersByKey", "@16@0:8");
    for (Class cls in @[definition, parameterDefinition]) {
        CherriRequireMethod(cls, NO, @"objectForKey:", "@24@0:8@16");
        CherriRequireMethod(cls, NO, @"definitionByAddingEntriesInDictionary:", "@24@0:8@16");
        CherriRequireMethod(cls, NO, @"definitionByRemovingKey:", "@24@0:8@16");
    }
    for (NSString *name in @[@"WFTextInputParameter", @"WFNumberFieldParameter",
                             @"WFContentArrayParameter", @"WFDictionaryParameter"]) {
        Class cls = NSClassFromString(name);
        if (!cls) CherriProviderFail(@"ACTUAL_IOS_PARAMETER_CLASS_UNAVAILABLE");
        CherriRequireMethod(cls, NO, @"key", "@16@0:8");
        CherriRequireMethod(cls, NO, @"definition", "@16@0:8");
    }
    CherriRequireMethod(provider, NO, @"setDelegate:", "v24@0:8@16");
    CherriRequireMethod(provider, NO, @"providerName", "@16@0:8");
    CherriRequireMethod(provider, NO, @"availableActionIdentifiers", "@16@0:8");
    CherriRequireMethod(provider, NO, @"createAllAvailableActions", "@16@0:8");
    CherriRequireMethod(provider, NO, @"createActionsForRequests:", "v24@0:8@16");
    CherriRequireMethod(provider, NO, @"createActionsForRequests:forceLocalActionsOnly:", "v28@0:8@16B24");
    CherriRequireMethod(definition, NO, @"initWithDictionary:", "@24@0:8@16");
    CherriRequireMethod(registry, YES, @"sharedRegistry", "@16@0:8");
    CherriRequireMethod(registry, NO, @"actionsByIdentifier", "@16@0:8");
    CherriRequireMethod(registry, NO, @"addActions:fromActionProvider:", "v32@0:8@16@24");
    CherriRequireMethod(registry, NO, @"createActionWithIdentifier:serializedParameters:", "@32@0:8@16@24");
    CherriRequireMethod(request, NO, @"actionIdentifier", "@16@0:8");
    CherriRequireMethod(request, NO, @"serializedParameters", "@16@0:8");
    CherriRequireMethod(request, NO, @"result", "@16@0:8");
    CherriRequireMethod(request, NO, @"setResult:", "v24@0:8@16");
    CherriRequireMethod(collection, NO, @"init", "@16@0:8");
    CherriRequireMethod(collection, NO, @"addObject:", "v24@0:8@16");
    CherriRequireMethod(collection, NO, @"items", "@16@0:8");
}

// The four template families and wire keys are the actual iOS instance02
// observations. These select parameter processors, never expected case values.
static NSArray<NSDictionary *> *CherriTemplateSpecifications(void) {
    return @[
        @{@"kind":@"text", @"identifier":@"is.workflow.actions.gettext",
          @"actionClass":@"WFTextAction", @"key":@"WFTextActionText",
          @"parameterClass":@"WFTextInputParameter"},
        @{@"kind":@"number", @"identifier":@"is.workflow.actions.number",
          @"actionClass":@"WFNumberAction", @"key":@"WFNumberActionNumber",
          @"parameterClass":@"WFNumberFieldParameter"},
        @{@"kind":@"list", @"identifier":@"is.workflow.actions.list",
          @"actionClass":@"WFListAction", @"key":@"WFItems",
          @"parameterClass":@"WFContentArrayParameter"},
        @{@"kind":@"map", @"identifier":@"is.workflow.actions.dictionary",
          @"actionClass":@"WFDictionaryAction", @"key":@"WFItems",
          @"parameterClass":@"WFDictionaryParameter"}];
}

static BOOL CherriSameTemplateValue(id left, id right, NSUInteger depth, NSUInteger *nodes);

static NSDictionary *CherriDefinitionDictionary(id definition, NSString *className) {
    Class cls=NSClassFromString(className);
    Ivar ivar=cls ? class_getInstanceVariable(cls,"_definition") : NULL;
    if (!definition || object_getClass(definition)!=cls || !ivar ||
        strcmp(ivar_getTypeEncoding(ivar),"@\"NSDictionary\"")!=0)
        CherriProviderFail(@"ACTUAL_DEFINITION_DICTIONARY_ABI");
    id dictionary=object_getIvar(definition,ivar);
    if (![dictionary isKindOfClass:NSDictionary.class] || [dictionary count]>64)
        CherriProviderFail(@"ACTUAL_DEFINITION_DICTIONARY_BOUND");
    for (id key in dictionary) {
        NSUInteger nodes=0;
        if (![key isKindOfClass:NSString.class] || ![key length] ||
            [key lengthOfBytesUsingEncoding:NSUTF8StringEncoding]>1024 ||
            !CherriSameTemplateValue(dictionary[key],
                [(id<CherriObservedDefinitionABI>)definition objectForKey:key],0,&nodes))
            CherriProviderFail(@"ACTUAL_DEFINITION_GETTER_DICTIONARY_JOIN");
    }
    return dictionary;
}

// Shallow native definition copies must retain opaque resources by identity.
// Foundation containers/scalars may be reboxed, but no value/type coercion is
// accepted. Every comparison is bounded and reads only actual native objects.
static BOOL CherriSameTemplateValue(id left, id right, NSUInteger depth, NSUInteger *nodes) {
    if (++*nodes>4096 || depth>12) CherriProviderFail(@"DEFINITION_COMPARISON_BOUND");
    if (left==right) return YES;
    if (!left || !right) return NO;
    if ([left isKindOfClass:NSString.class])
        return [right isKindOfClass:NSString.class] && [left isEqualToString:right];
    if ([left isKindOfClass:NSNumber.class]) {
        return [right isKindOfClass:NSNumber.class] &&
            (CFGetTypeID((__bridge CFTypeRef)left)==CFBooleanGetTypeID())==
            (CFGetTypeID((__bridge CFTypeRef)right)==CFBooleanGetTypeID()) &&
            strcmp([left objCType],[right objCType])==0 && [left isEqualToNumber:right];
    }
    if ([left isKindOfClass:NSData.class])
        return [right isKindOfClass:NSData.class] && [left isEqualToData:right];
    if ([left isKindOfClass:NSArray.class]) {
        if (![right isKindOfClass:NSArray.class] || [left count]!=[right count] || [left count]>256)
            return NO;
        for (NSUInteger i=0;i<[left count];i++)
            if (!CherriSameTemplateValue(left[i],right[i],depth+1,nodes)) return NO;
        return YES;
    }
    if ([left isKindOfClass:NSDictionary.class]) {
        if (![right isKindOfClass:NSDictionary.class] || [left count]!=[right count] || [left count]>256)
            return NO;
        for (id key in left)
            if (![key isKindOfClass:NSString.class] || !right[key] ||
                !CherriSameTemplateValue(left[key],right[key],depth+1,nodes)) return NO;
        return YES;
    }
    // Localized resources and parameter-definition instances are not replaced,
    // stringified, serialized through descriptions, or compared by appearance.
    return NO;
}

static void CherriRequireDefinitionOverlay(id original, id derived, NSString *className,
                                          NSDictionary *changes, NSArray<NSString *> *removed) {
    NSDictionary *before=CherriDefinitionDictionary(original,className);
    NSDictionary *after=CherriDefinitionDictionary(derived,className);
    NSMutableDictionary *expected=[before mutableCopy];
    for (NSString *key in removed) {
        if (!before[key] || changes[key]) CherriProviderFail(@"DEFINITION_REMOVAL_SCOPE");
        [expected removeObjectForKey:key];
    }
    [expected addEntriesFromDictionary:changes];
    NSUInteger nodes=0;
    if (!CherriSameTemplateValue(expected,after,0,&nodes))
        CherriProviderFail(@"ACTUAL_DEFINITION_TEMPLATE_DELTA");
}

static void CherriLoadOriginalNativeTemplates(id<CherriObservedRegistryABI> registry) {
    NSMutableDictionary *actions=[NSMutableDictionary new];
    NSMutableDictionary *definitions=[NSMutableDictionary new];
    NSMutableDictionary *parameters=[NSMutableDictionary new];
    for (NSDictionary *spec in CherriTemplateSpecifications()) {
        id<CherriObservedActionABI> action=[registry createActionWithIdentifier:spec[@"identifier"]
                                                       serializedParameters:@{}];
        if (!action || object_getClass(action)!=NSClassFromString(spec[@"actionClass"]) ||
            ![[action identifier] isEqualToString:spec[@"identifier"]])
            CherriProviderFail(@"ACTUAL_BUNDLED_TEMPLATE_ACTION");
        id definition=[action definition];
        NSDictionary *dictionary=CherriDefinitionDictionary(definition,@"WFActionDefinition");
        NSArray *items=dictionary[@"Parameters"];
        if (![dictionary[@"ActionClass"] isEqual:spec[@"actionClass"]] ||
            dictionary[@"Class"] || ![dictionary[@"FillingProvider"] isEqual:@"WFBundledActionProvider"] ||
            ![items isKindOfClass:NSArray.class] || items.count!=1)
            CherriProviderFail(@"ACTUAL_BUNDLED_ACTION_DEFINITION_SHAPE");
        id parameterDefinition=items[0];
        NSDictionary *parameterDictionary=CherriDefinitionDictionary(parameterDefinition,@"WFParameterDefinition");
        if (![parameterDictionary[@"Class"] isEqual:spec[@"parameterClass"]] ||
            ![parameterDictionary[@"Key"] isEqual:spec[@"key"]])
            CherriProviderFail(@"ACTUAL_BUNDLED_PARAMETER_DEFINITION_SHAPE");
        id<CherriObservedParameterABI> parameter=[action parameterForKey:spec[@"key"]];
        if (!parameter || object_getClass(parameter)!=NSClassFromString(spec[@"parameterClass"]) ||
            ![[parameter key] isEqual:spec[@"key"]])
            CherriProviderFail(@"ACTUAL_BUNDLED_PARAMETER_INSTANCE");
        CherriRequireDefinitionOverlay(parameterDefinition,[parameter definition],
            @"WFParameterDefinition",@{},@[]);
        if ([spec[@"kind"] isEqual:@"text"]) {
            NSDictionary *output=dictionary[@"Output"];
            if (![output isKindOfClass:NSDictionary.class] ||
                ![output[@"Types"] isEqual:@[@"NSString"]] ||
                ![output[@"Multiple"] isKindOfClass:NSNumber.class] ||
                CFGetTypeID((__bridge CFTypeRef)output[@"Multiple"])!=CFBooleanGetTypeID() ||
                [output[@"Multiple"] boolValue] || !output[@"OutputName"] ||
                !dictionary[@"Name"] || !parameterDictionary[@"Label"] ||
                !parameterDictionary[@"Placeholder"])
                CherriProviderFail(@"ACTUAL_TEXT_TEMPLATE_OUTPUT_OR_RESOURCES");
        }
        actions[spec[@"kind"]]=action;
        definitions[spec[@"kind"]]=definition;
        parameters[spec[@"kind"]]=parameterDefinition;
    }
    CherriTemplateActions=[actions copy];
    CherriTemplateActionDefinitions=[definitions copy];
    CherriTemplateParameterDefinitions=[parameters copy];
    CherriParameterOrigins=@{
        CherriC01:@[@{@"key":@"A",@"kind":@"text"},@{@"key":@"B",@"kind":@"text"}],
        CherriC02:@[@{@"key":@"A",@"kind":@"number"},@{@"key":@"B",@"kind":@"text"}],
        CherriTypedCapture:@[@{@"key":@"number",@"kind":@"number"},
            @{@"key":@"bool",@"kind":@"number"},@{@"key":@"text",@"kind":@"text"},
            @{@"key":@"list",@"kind":@"list"},@{@"key":@"map",@"kind":@"map"},
            @{@"key":@"clipboard",@"kind":@"text"}]};
}

static NSDictionary<NSString *,id> *CherriOriginalNativeDefinitions(void) {
    if (!CherriTemplateActionDefinitions || !CherriTemplateParameterDefinitions ||
        !CherriActionClasses || !CherriProviderClass)
        CherriProviderFail(@"ACTUAL_NATIVE_TEMPLATE_OR_CLASS_UNBOUND");
    NSMutableDictionary *result=[NSMutableDictionary dictionaryWithCapacity:3];
    id<CherriObservedDefinitionABI> textTemplate=CherriTemplateActionDefinitions[@"text"];
    for (NSString *identifier in CherriIdentifiers()) {
        NSMutableArray *parameters=[NSMutableArray new];
        for (NSDictionary *origin in CherriParameterOrigins[identifier]) {
            id<CherriObservedDefinitionABI> original=CherriTemplateParameterDefinitions[origin[@"kind"]];
            NSDictionary *changes=@{@"Key":origin[@"key"]};
            id derived=[original definitionByAddingEntriesInDictionary:changes];
            CherriRequireDefinitionOverlay(original,derived,@"WFParameterDefinition",changes,@[]);
            [parameters addObject:derived];
        }
        NSDictionary *changes=@{@"ActionClass":NSStringFromClass(CherriActionClasses[identifier]),
            @"FillingProvider":NSStringFromClass(CherriProviderClass),@"Parameters":[parameters copy]};
        id<CherriObservedDefinitionABI> definition=[textTemplate definitionByAddingEntriesInDictionary:changes];
        NSArray *removed=@[];
        if ([identifier isEqualToString:CherriTypedCapture]) {
            definition=[definition definitionByRemovingKey:@"Output"];
            removed=@[@"Output"];
        }
        CherriRequireDefinitionOverlay(textTemplate,definition,@"WFActionDefinition",changes,removed);
        result[identifier]=definition;
    }
    return [result copy];
}

// JSON-safe facts from actual objects. Opaque localized resources remain opaque;
// their pointer preservation was checked above. No description/string coercion
// stands in for an observed native definition or parameter value.
static NSDictionary *CherriDefinitionValueFact(id value, NSUInteger depth, NSUInteger *nodes) {
    if (++*nodes>4096 || depth>12) CherriProviderFail(@"DEFINITION_FACT_BOUND");
    if (!value) return @{@"kind":@"absent",@"present":@NO};
    NSMutableDictionary *fact=[@{@"present":@YES,@"nativeClass":NSStringFromClass(object_getClass(value))} mutableCopy];
    if ([value isKindOfClass:NSString.class]) {
        if ([value lengthOfBytesUsingEncoding:NSUTF8StringEncoding]>65536)
            CherriProviderFail(@"DEFINITION_FACT_TEXT_BOUND");
        fact[@"kind"]=@"string";fact[@"value"]=value;
    } else if ([value isKindOfClass:NSNumber.class]) {
        BOOL boolean=CFGetTypeID((__bridge CFTypeRef)value)==CFBooleanGetTypeID();
        fact[@"kind"]=boolean ? @"boolean" : @"number";
        fact[@"objCType"]=[NSString stringWithUTF8String:[value objCType]];
        if (boolean) fact[@"value"]=[value boolValue] ? @YES : @NO;
        else {
            if (!isfinite([value doubleValue])) CherriProviderFail(@"DEFINITION_FACT_NONFINITE_NUMBER");
            fact[@"numberString"]=[value stringValue];
        }
    } else if ([value isKindOfClass:NSArray.class]) {
        if ([value count]>256) CherriProviderFail(@"DEFINITION_FACT_ARRAY_BOUND");
        NSMutableArray *items=[NSMutableArray new];
        for (id item in value) [items addObject:CherriDefinitionValueFact(item,depth+1,nodes)];
        fact[@"kind"]=@"array";fact[@"items"]=items;
    } else if ([value isKindOfClass:NSDictionary.class]) {
        if ([value count]>256) CherriProviderFail(@"DEFINITION_FACT_DICTIONARY_BOUND");
        for (id key in value)
            if (![key isKindOfClass:NSString.class]) CherriProviderFail(@"DEFINITION_FACT_DICTIONARY_KEY");
        NSMutableArray *entries=[NSMutableArray new];
        for (NSString *key in [[value allKeys] sortedArrayUsingSelector:@selector(compare:)])
            [entries addObject:@{@"key":key,@"value":CherriDefinitionValueFact(value[key],depth+1,nodes)}];
        fact[@"kind"]=@"dictionary";fact[@"entries"]=entries;
    } else if (object_getClass(value)==NSClassFromString(@"WFParameterDefinition")) {
        fact[@"kind"]=@"parameter-definition";
        fact[@"dictionary"]=CherriDefinitionValueFact(
            CherriDefinitionDictionary(value,@"WFParameterDefinition"),depth+1,nodes);
    } else {
        fact[@"kind"]=@"opaque-object";
    }
    return fact;
}

static NSDictionary *CherriActualDefinitionFacts(id definition, NSString *className) {
    NSUInteger nodes=0;
    NSDictionary *facts=CherriDefinitionValueFact(CherriDefinitionDictionary(definition,className),0,&nodes);
    return @{@"nativeClass":NSStringFromClass(object_getClass(definition)),
        @"dictionary":facts,@"nodesObserved":@(nodes)};
}

static NSArray<NSDictionary *> *CherriActualParameterFacts(id<CherriObservedActionABI> action) {
    NSString *identifier=[action identifier];
    NSArray *origins=CherriParameterOrigins[identifier];
    NSDictionary *actual=[action parametersByKey];
    if (![actual isKindOfClass:NSDictionary.class] || actual.count!=origins.count)
        CherriProviderFail(@"ACTUAL_PROVIDER_PARAMETER_INVENTORY");
    NSMutableArray *facts=[NSMutableArray new];
    for (NSDictionary *origin in origins) {
        NSString *key=origin[@"key"];
        id<CherriObservedParameterABI> parameter=[action parameterForKey:key];
        id original=CherriTemplateParameterDefinitions[origin[@"kind"]];
        NSDictionary *originalDictionary=CherriDefinitionDictionary(original,@"WFParameterDefinition");
        if (!parameter || actual[key]!=parameter ||
            object_getClass(parameter)!=NSClassFromString(originalDictionary[@"Class"]) ||
            ![[parameter key] isEqual:key])
            CherriProviderFail(@"ACTUAL_PROVIDER_PARAMETER_INSTANCE");
        id definition=[parameter definition];
        CherriRequireDefinitionOverlay(original,definition,@"WFParameterDefinition",@{@"Key":key},@[]);
        [facts addObject:@{@"key":[parameter key],@"templateKind":origin[@"kind"],
            @"actualClass":NSStringFromClass(object_getClass(parameter)),
            @"definition":CherriActualDefinitionFacts(definition,@"WFParameterDefinition")}];
    }
    return [facts copy];
}

static NSDictionary *CherriRegistryActions(id<CherriObservedRegistryABI> registry) {
    id value = [registry actionsByIdentifier];
    if (![value isKindOfClass:NSDictionary.class])
        CherriProviderFail(@"ACTUAL_REGISTRY_ACTION_MAP_TYPE");
    return value;
}

static id CherriCreateAction(NSString *identifier, NSDictionary *parameters) {
    Class cls = CherriActionClasses[identifier];
    id definition = CherriDefinitions[identifier];
    if (!cls || !definition || ![parameters isKindOfClass:NSDictionary.class])
        CherriProviderFail(@"PROVIDER_REQUEST_OR_DEFINITION_UNBOUND");
    id<CherriObservedActionABI> action = [(id<CherriObservedActionABI>)[cls alloc]
        initWithIdentifier:identifier definition:definition serializedParameters:parameters];
    if (!action || object_getClass(action) != cls ||
        ![[action identifier] isEqualToString:identifier])
        CherriProviderFail(@"PROVIDER_ACTUAL_ACTION_CONSTRUCTION");
    // WFAction owns its normal serialized state handling. No source envelope,
    // UUID, binding or resolved value is substituted by this provider.
    return action;
}

static void CherriNotifyProvider(id action, id parameters, id output, NSError *error) {
    CherriNativeTestActionObserver observer;
    NSUInteger ordinal;
    @synchronized (CherriProviderLock) {
        ordinal = ++CherriProviderInvocations;
        observer = [CherriProviderObserver copy];
    }
    if (!observer) return;
    @try {
        observer(action, parameters, output, error);
    } @catch (NSException *exception) {
        // An observation failure cannot manufacture or change an action value.
        // It remains an independently visible reason for the owner to fail.
        @synchronized (CherriProviderLock) {
            if (CherriProviderObservationErrors.count < 256)
                [CherriProviderObservationErrors addObject:@{
                    @"ordinal":@(ordinal), @"name":exception.name ?: @"",
                    @"reason":exception.reason ?: @""}];
            else if (CherriProviderObservationErrorsDropped < NSUIntegerMax)
                CherriProviderObservationErrorsDropped += 1;
        }
    }
}

static NSString *CherriActualABText(id parameters, BOOL numericA) {
    if (![parameters isKindOfClass:NSDictionary.class])
        CherriProviderFail(@"PROVIDER_RESOLVED_PARAMETERS_NOT_DICTIONARY");
    id a = parameters[@"A"], b = parameters[@"B"];
    if (![b isKindOfClass:NSString.class])
        CherriProviderFail(@"PROVIDER_B_NOT_ACTUAL_TEXT");
    if (numericA) {
        if (![a isKindOfClass:NSNumber.class] ||
            CFGetTypeID((__bridge CFTypeRef)a) == CFBooleanGetTypeID() ||
            !isfinite([a doubleValue]))
            CherriProviderFail(@"PROVIDER_A_NOT_ACTUAL_NUMBER");
    } else if (![a isKindOfClass:NSString.class]) {
        CherriProviderFail(@"PROVIDER_A_NOT_ACTUAL_TEXT");
    }
    if ([b lengthOfBytesUsingEncoding:NSUTF8StringEncoding] > CherriProviderTextByteLimit ||
        (!numericA && [a lengthOfBytesUsingEncoding:NSUTF8StringEncoding] > CherriProviderTextByteLimit))
        CherriProviderFail(@"PROVIDER_ACTUAL_TEXT_BYTE_BOUND");
    // Public deterministic provider semantics: a JSON object with exactly A/B,
    // sorted keys, and the actual resolved values. No oracle/marker lookup.
    NSError *error = nil;
    NSData *data = [NSJSONSerialization dataWithJSONObject:@{@"A":a,@"B":b}
        options:NSJSONWritingSortedKeys error:&error];
    if (!data || error || data.length > 2 * CherriProviderTextByteLimit + 1024)
        CherriProviderFail(@"PROVIDER_ACTUAL_AB_SERIALIZATION");
    NSString *text = [[NSString alloc] initWithData:data encoding:NSUTF8StringEncoding];
    if (!text) CherriProviderFail(@"PROVIDER_ACTUAL_AB_UTF8");
    return text;
}

static void CherriRunWithInput(id self, SEL command, id input, NSError **error) {
    (void)command;
    (void)input; // WFAction's original parameter processor has resolved inputs.
    id parameters = nil, output = nil;
    NSError *actualError = nil;
    @try {
        id<CherriObservedActionABI> action = self;
        NSString *identifier = [action identifier];
        if (!CherriOwnedIdentifier(identifier) ||
            object_getClass(self) != CherriActionClasses[identifier])
            CherriProviderFail(@"PROVIDER_FOREIGN_ACTION_EXECUTION");
        parameters = [action processedParameters];
        if (![parameters isKindOfClass:NSDictionary.class])
            CherriProviderFail(@"PROVIDER_RESOLVED_PARAMETERS_NOT_DICTIONARY");
        Class collectionClass = NSClassFromString(@"WFContentCollection");
        id<CherriObservedCollectionABI> collection = [collectionClass new];
        if (!collection) CherriProviderFail(@"PROVIDER_REAL_OUTPUT_COLLECTION");
        if ([identifier isEqualToString:CherriTypedCapture]) {
            for (NSString *key in @[@"number",@"bool",@"text",@"list",@"map",@"clipboard"])
                if (!parameters[key]) CherriProviderFail(@"PROVIDER_CAPTURE_MISSING_RESOLVED_FIELD");
            // Read all six real resolved fields without class conversion,
            // defaults, flattening or a desired-value assertion. The actual
            // collector copies their native representations in the observer.
            // An actual empty collection is the provider's Void result.
        } else {
            [collection addObject:CherriActualABText(parameters, [identifier isEqualToString:CherriC02])];
        }
        output = collection;
        [action setOutput:output];
        if ([action output] != output)
            CherriProviderFail(@"PROVIDER_OUTPUT_ASSIGNMENT_CHANGED");
    } @catch (NSException *exception) {
        actualError = CherriProviderError(exception.reason ?: exception.name);
    }
    if (error) *error = actualError;
    CherriNotifyProvider(self, parameters, output, actualError);
}

static id CherriProviderName(id self, SEL command) {
    (void)command;return NSStringFromClass(object_getClass(self));
}

static id CherriAvailableIdentifiers(id self, SEL command) {
    (void)self;(void)command;return [NSSet setWithArray:CherriIdentifiers()];
}

static id CherriCreateAllActions(id self, SEL command) {
    (void)self;(void)command;
    NSMutableSet *actions = [NSMutableSet setWithCapacity:3];
    for (NSString *identifier in CherriIdentifiers())
        [actions addObject:CherriCreateAction(identifier, @{})];
    return [actions copy];
}

static void CherriCreateRequests(id self, SEL command, id requests) {
    (void)self;(void)command;
    if (![requests isKindOfClass:NSArray.class] &&
        ![requests isKindOfClass:NSSet.class] &&
        ![requests isKindOfClass:NSOrderedSet.class])
        CherriProviderFail(@"PROVIDER_REQUEST_COLLECTION");
    if ([requests count] > CherriProviderRequestLimit)
        CherriProviderFail(@"PROVIDER_REQUEST_BOUND");
    Class requestClass = NSClassFromString(@"WFActionRequest");
    for (id request in requests) {
        if (![request isKindOfClass:requestClass])
            CherriProviderFail(@"PROVIDER_REAL_ACTION_REQUEST_REQUIRED");
        id<CherriObservedRequestABI> actual = request;
        NSString *identifier = [actual actionIdentifier];
        if (!CherriOwnedIdentifier(identifier)) continue; // Other providers retain their IDs.
        if ([actual result]) CherriProviderFail(@"PROVIDER_REQUEST_ALREADY_HAS_RESULT");
        NSDictionary *parameters = [actual serializedParameters];
        if (![parameters isKindOfClass:NSDictionary.class])
            CherriProviderFail(@"PROVIDER_REQUEST_SERIALIZED_PARAMETERS");
        [actual setResult:CherriCreateAction(identifier, parameters)];
    }
}

static void CherriCreateRequestsLocal(id self, SEL command, id requests, BOOL localOnly) {
    (void)localOnly; // All three actual implementations are always local.
    CherriCreateRequests(self, command, requests);
}

static Class CherriNewSubclass(Class parent, const char *name,
                               NSArray<NSDictionary *> *methods) {
    if (objc_lookUpClass(name)) CherriProviderFail(@"PROVIDER_CLASS_NAME_ALREADY_REGISTERED");
    Class cls = objc_allocateClassPair(parent, name, 0);
    if (!cls) CherriProviderFail(@"PROVIDER_CLASS_ALLOCATION");
    for (NSDictionary *row in methods) {
        SEL selector = NSSelectorFromString(row[@"selector"]);
        IMP implementation = (IMP)[row[@"implementation"] pointerValue];
        Method original = class_getInstanceMethod(parent, selector);
        if (!original || !class_addMethod(cls, selector, implementation, method_getTypeEncoding(original))) {
            objc_disposeClassPair(cls);CherriProviderFail(@"PROVIDER_NEW_METHOD_REGISTRATION");
        }
    }
    objc_registerClassPair(cls);
    return cls;
}

static NSDictionary *CherriMethod(NSString *selector, IMP implementation) {
    return @{@"selector":selector,@"implementation":[NSValue valueWithPointer:(const void *)implementation]};
}

static NSDictionary *CherriImplementationImage(void) {
    Dl_info info = {0};
    if (!dladdr((const void *)&CherriRunWithInput, &info) || !info.dli_fbase || !info.dli_fname)
        CherriProviderFail(@"PROVIDER_IMPLEMENTATION_IMAGE_UNOBSERVED");
    const struct mach_header_64 *header = info.dli_fbase;
    if (header->magic != MH_MAGIC_64 || header->cputype != CPU_TYPE_ARM64 ||
        header->ncmds == 0 || header->ncmds > 4096 || header->sizeofcmds > 16 * 1024 * 1024)
        CherriProviderFail(@"PROVIDER_ACTUAL_MACHO_HEADER");
    const uint8_t *cursor = (const uint8_t *)(header + 1);
    const uint8_t *end = cursor + header->sizeofcmds;
    NSUInteger platform = 0;NSString *uuid = nil;
    for (uint32_t i = 0; i < header->ncmds; i++) {
        if ((NSUInteger)(end - cursor) < sizeof(struct load_command))
            CherriProviderFail(@"PROVIDER_MACHO_COMMAND_BOUND");
        const struct load_command *load = (const void *)cursor;
        if (load->cmdsize < sizeof(*load) || load->cmdsize > (NSUInteger)(end - cursor))
            CherriProviderFail(@"PROVIDER_MACHO_COMMAND_SIZE");
        if (load->cmd == LC_BUILD_VERSION) {
            if (load->cmdsize < sizeof(struct build_version_command))
                CherriProviderFail(@"PROVIDER_PLATFORM_COMMAND");
            NSUInteger actual = ((const struct build_version_command *)load)->platform;
            if (platform && platform != actual) CherriProviderFail(@"PROVIDER_MULTIPLE_PLATFORMS");
            platform = actual;
        } else if (load->cmd == LC_UUID) {
            if (uuid || load->cmdsize < sizeof(struct uuid_command))
                CherriProviderFail(@"PROVIDER_IMAGE_UUID_COMMAND");
            uuid = [[[NSUUID alloc] initWithUUIDBytes:((const struct uuid_command *)load)->uuid] UUIDString];
        }
        cursor += load->cmdsize;
    }
    if (cursor != end || platform != 7 || !uuid)
        CherriProviderFail(@"PROVIDER_NOT_ACTUAL_IOS_SIMULATOR_IMAGE");
    NSString *path = [NSString stringWithUTF8String:info.dli_fname];
    int fd = open(info.dli_fname,O_RDONLY|O_NOFOLLOW);
    struct stat before,after;
    if (!path || fd < 0) CherriProviderFail(@"PROVIDER_BINARY_OPEN");
    if (fstat(fd,&before) || !S_ISREG(before.st_mode) ||
        before.st_size <= 0 || before.st_size > CherriProviderBinaryByteLimit) {
        close(fd);CherriProviderFail(@"PROVIDER_BINARY_BOUND");
    }
    NSMutableData *data = [NSMutableData dataWithCapacity:(NSUInteger)before.st_size];
    uint8_t buffer[65536];BOOL complete = YES;
    for (;;) {
        ssize_t n=read(fd,buffer,sizeof(buffer));
        if (n < 0 && errno == EINTR) continue;
        if (n < 0) { complete=NO;break; }
        if (n == 0) break;
        if (data.length + (NSUInteger)n > CherriProviderBinaryByteLimit) { complete=NO;break; }
        [data appendBytes:buffer length:(NSUInteger)n];
    }
    if (fstat(fd,&after)) complete=NO;
    if (close(fd)) complete=NO;
    if (!complete || before.st_dev != after.st_dev || before.st_ino != after.st_ino ||
        before.st_size != after.st_size || before.st_mtimespec.tv_sec != after.st_mtimespec.tv_sec ||
        before.st_mtimespec.tv_nsec != after.st_mtimespec.tv_nsec || data.length != (NSUInteger)before.st_size)
        CherriProviderFail(@"PROVIDER_BINARY_ORIGINAL_CHANGED");
    return @{@"path":path,@"platform":@(platform),@"imageUUID":uuid,
             @"binarySHA256":CherriNativeSHA256(data),@"binaryBytes":@(data.length)};
}

void CherriSetNativeTestActionObserver(CherriNativeTestActionObserver observer) {
    CherriProviderInitialize();
    @synchronized (CherriProviderLock) { CherriProviderObserver = [observer copy]; }
}

BOOL CherriRegisterNativeTestActions(NSError **error) {
    CherriProviderInitialize();
    @synchronized (CherriProviderLock) {
        if (CherriProviderRegistered) {
            NSError *currentError = nil;
            if (!CherriNativeTestActionProviderEvidence(&currentError)) {
                if (error) *error = currentError;
                return NO;
            }
            if (error) *error = nil;
            return YES;
        }
        if (CherriProviderRegistrationAttempted) {
            if (error) *error = CherriProviderRegistrationError ?: CherriProviderError(@"PROVIDER_PREVIOUS_ATTEMPT_FAILED");
            return NO;
        }
        CherriProviderRegistrationAttempted = YES;
        @try {
            CherriRequireOriginalABI();
            (void)CherriImplementationImage();
            Class registryClass=NSClassFromString(@"WFActionRegistry");
            id<CherriObservedRegistryABI> registry =
                ((id(*)(id,SEL))objc_msgSend)(registryClass,NSSelectorFromString(@"sharedRegistry"));
            if (!registry) CherriProviderFail(@"PROVIDER_ACTUAL_REGISTRY_UNAVAILABLE");
            // Read the actual bundled objects before adding any QA action.
            // Their definitions retain all opaque native presentation resources.
            CherriLoadOriginalNativeTemplates(registry);
            NSDictionary *before=[CherriRegistryActions(registry) copy];
            for (NSString *identifier in CherriIdentifiers())
                if (before[identifier]) CherriProviderFail(@"PROVIDER_IDENTIFIER_ALREADY_OWNED");
            for (NSString *name in @[@"CherriOriginalC01OrderAction",
                @"CherriOriginalC02BindingAction",@"CherriOriginalTypedCaptureAction",
                @"CherriOriginalFixtureActionProvider"])
                if (NSClassFromString(name)) CherriProviderFail(@"PROVIDER_CLASS_NAME_ALREADY_REGISTERED");
            Class actionClass=NSClassFromString(@"WFAction");
            NSArray *runMethods=@[CherriMethod(@"runWithInput:error:",(IMP)CherriRunWithInput)];
            CherriActionClasses=@{
                CherriC01:CherriNewSubclass(actionClass,"CherriOriginalC01OrderAction",runMethods),
                CherriC02:CherriNewSubclass(actionClass,"CherriOriginalC02BindingAction",runMethods),
                CherriTypedCapture:CherriNewSubclass(actionClass,"CherriOriginalTypedCaptureAction",runMethods)};
            CherriProviderClass=CherriNewSubclass(NSClassFromString(@"WFActionProvider"),
                "CherriOriginalFixtureActionProvider",@[
                CherriMethod(@"providerName",(IMP)CherriProviderName),
                CherriMethod(@"availableActionIdentifiers",(IMP)CherriAvailableIdentifiers),
                CherriMethod(@"createAllAvailableActions",(IMP)CherriCreateAllActions),
                CherriMethod(@"createActionsForRequests:",(IMP)CherriCreateRequests),
                CherriMethod(@"createActionsForRequests:forceLocalActionsOnly:",(IMP)CherriCreateRequestsLocal)]);
            CherriDefinitions=CherriOriginalNativeDefinitions();
            if (![[NSSet setWithArray:CherriDefinitions.allKeys]
                    isEqualToSet:[NSSet setWithArray:CherriIdentifiers()]])
                CherriProviderFail(@"PROVIDER_EXACT_DEFINITION_IDENTIFIER_SCOPE");
            CherriProvider=[CherriProviderClass new];
            [(id<CherriObservedProviderABI>)CherriProvider setDelegate:registry];
            NSSet *actions=CherriCreateAllActions(CherriProvider,NSSelectorFromString(@"createAllAvailableActions"));
            if (actions.count != 3) CherriProviderFail(@"PROVIDER_PROTOTYPE_COUNT");
            for (id<CherriObservedActionABI> prototype in actions) {
                CherriRequireDefinitionOverlay(CherriDefinitions[[prototype identifier]],
                    [prototype definition],@"WFActionDefinition",@{},@[]);
                (void)CherriActualParameterFacts(prototype);
            }
            [registry addActions:actions fromActionProvider:CherriProvider];
            NSDictionary *after=[CherriRegistryActions(registry) copy];
            if (after.count != before.count + 3) CherriProviderFail(@"PROVIDER_UNEXPECTED_REGISTRATION_SCOPE");
            NSMutableArray *prototypes=[NSMutableArray arrayWithCapacity:3];
            for (NSString *identifier in CherriIdentifiers()) {
                id prototype=after[identifier];
                if (!prototype || object_getClass(prototype)!=CherriActionClasses[identifier] ||
                    ![[(id<CherriObservedActionABI>)prototype identifier] isEqualToString:identifier])
                    CherriProviderFail(@"PROVIDER_ACTUAL_REGISTRATION_NOT_OBSERVED");
                [prototypes addObject:prototype];
                id created=[registry createActionWithIdentifier:identifier serializedParameters:@{}];
                if (!created || object_getClass(created)!=CherriActionClasses[identifier] ||
                    ![[(id<CherriObservedActionABI>)created identifier] isEqualToString:identifier])
                    CherriProviderFail(@"PROVIDER_ACTUAL_REQUEST_ROUTE_NOT_OBSERVED");
                CherriRequireDefinitionOverlay(CherriDefinitions[identifier],
                    [(id<CherriObservedActionABI>)created definition],@"WFActionDefinition",@{},@[]);
                (void)CherriActualParameterFacts(created);
            }
            for (NSString *identifier in before)
                if (after[identifier] != before[identifier])
                    CherriProviderFail(@"PROVIDER_CHANGED_FOREIGN_REGISTRATION");
            CherriRegisteredPrototypes=[prototypes copy];
            CherriProviderRegistered=YES;
            if (error) *error=nil;
            return YES;
        } @catch (NSException *exception) {
            CherriProviderRegistrationError=CherriProviderError(exception.reason ?: exception.name);
            if (error) *error=CherriProviderRegistrationError;
            return NO;
        }
    }
}

NSDictionary *CherriNativeTestActionProviderEvidence(NSError **error) {
    CherriProviderInitialize();
    @synchronized (CherriProviderLock) {
        @try {
            if (!CherriProviderRegistered)
                CherriProviderFail(@"PROVIDER_REGISTRATION_NOT_COMPLETED");
            NSDictionary *image=CherriImplementationImage();
            Class registryClass=NSClassFromString(@"WFActionRegistry");
            id<CherriObservedRegistryABI> registry=
                ((id(*)(id,SEL))objc_msgSend)(registryClass,NSSelectorFromString(@"sharedRegistry"));
            NSDictionary *actual=CherriRegistryActions(registry);
            NSMutableArray *registrations=[NSMutableArray arrayWithCapacity:3];
            for (id<CherriObservedActionABI> prototype in CherriRegisteredPrototypes) {
                NSString *identifier=[prototype identifier];Class cls=object_getClass(prototype);
                if (actual[identifier] != prototype || cls != CherriActionClasses[identifier] ||
                    class_getSuperclass(cls) != NSClassFromString(@"WFAction") ||
                    method_getImplementation(class_getInstanceMethod(cls,NSSelectorFromString(@"runWithInput:error:"))) != (IMP)CherriRunWithInput)
                    CherriProviderFail(@"PROVIDER_CURRENT_REGISTRATION_CHANGED");
                CherriRequireDefinitionOverlay(CherriDefinitions[identifier],
                    [prototype definition],@"WFActionDefinition",@{},@[]);
                [registrations addObject:@{@"identifier":identifier,
                    @"actualClass":NSStringFromClass(cls),
                    @"actualSuperclass":NSStringFromClass(class_getSuperclass(cls)),
                    @"actualProviderClass":NSStringFromClass(object_getClass(CherriProvider)),
                    @"definitionFacts":CherriActualDefinitionFacts([prototype definition],@"WFActionDefinition"),
                    @"parameters":CherriActualParameterFacts(prototype),
                    @"loadedImage":image}];
            }
            NSMutableArray *templates=[NSMutableArray new];
            for (NSDictionary *spec in CherriTemplateSpecifications()) {
                id<CherriObservedActionABI> action=CherriTemplateActions[spec[@"kind"]];
                CherriRequireDefinitionOverlay(CherriTemplateActionDefinitions[spec[@"kind"]],
                    [action definition],@"WFActionDefinition",@{},@[]);
                [templates addObject:@{@"kind":spec[@"kind"],@"identifier":[action identifier],
                    @"actualClass":NSStringFromClass(object_getClass(action)),
                    @"definitionFacts":CherriActualDefinitionFacts([action definition],@"WFActionDefinition"),
                    @"parameterDefinitionFacts":CherriActualDefinitionFacts(
                        CherriTemplateParameterDefinitions[spec[@"kind"]],@"WFParameterDefinition")}];
            }
            if (error) *error=nil;
            return @{@"schema":@"cherri-native-original-provider-implementation/2",
                @"definitionAuthority":@{
                    @"schema":@"cherri-ios-workflowkit-instance-capability/1",
                    @"metadataSHA256":@"70695fd4799f934f9abef23a7de55f9195f123729f73c98e616f5a3205aecec7",
                    @"custodySHA256":@"50ed31dc3f0816aebde18dbf9343ff1fb17a2e664a16b3a2e092c4c4a21e534b"},
                @"definitionTemplates":templates,
                @"registrations":registrations,@"invocationCount":@(CherriProviderInvocations),
                @"observationErrors":[CherriProviderObservationErrors copy],
                @"observationErrorsDropped":@(CherriProviderObservationErrorsDropped)};
        } @catch (NSException *exception) {
            if (error) *error=CherriProviderError(exception.reason ?: exception.name);
            return nil;
        }
    }
}
