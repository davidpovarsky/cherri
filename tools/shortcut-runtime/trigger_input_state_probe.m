// Synthetic native state serialization. No import, database, event or permission mutation.
// Compile without ARC: dynamically dispatched init-family methods use manual ownership.
#import <Foundation/Foundation.h>
#import <objc/runtime.h>
#import <objc/message.h>
#import <dlfcn.h>

static id g(id object, const char *name) {
    SEL selector = sel_registerName(name);
    if (![object respondsToSelector:selector]) return nil;
    Method method = class_getInstanceMethod(object_getClass(object), selector);
    if (!method) return nil;
    char *type = method_copyReturnType(method);
    BOOL objectResult = type && (type[0] == '@' || type[0] == '#');
    free(type);
    return objectResult ? ((id(*)(id,SEL))objc_msgSend)(object,selector) : nil;
}
static id safe(id value) {
    if (!value) return NSNull.null;
    if (object_isClass(value)) return NSStringFromClass(value);
    if ([value isKindOfClass:NSString.class] || [value isKindOfClass:NSNumber.class] ||
        value == NSNull.null) return value;
    if ([value isKindOfClass:NSArray.class] || [value isKindOfClass:NSSet.class] ||
        [value isKindOfClass:NSOrderedSet.class]) {
        NSMutableArray *result = [NSMutableArray array];
        for (id item in value) [result addObject:safe(item)];
        return result;
    }
    if ([value isKindOfClass:NSDictionary.class]) {
        NSMutableDictionary *result = [NSMutableDictionary dictionary];
        for (id key in value) result[[key description]] = safe(value[key]);
        return result;
    }
    id serialized = g(value,"serializedRepresentation");
    return serialized ? @{@"class":NSStringFromClass([value class]),@"serialized":safe(serialized)}
                      : @{@"class":NSStringFromClass([value class])};
}
static void out(id value) {
    NSError *error = nil;
    NSData *data = [NSJSONSerialization dataWithJSONObject:safe(value)
                   options:NSJSONWritingSortedKeys error:&error];
    if (data) puts([[NSString alloc]initWithData:data encoding:NSUTF8StringEncoding].UTF8String);
    else fprintf(stderr,"%s\n",error.description.UTF8String);
    fflush(stdout);
}
static id init1(NSString *className, const char *selector, id value) {
    Class cls = NSClassFromString(className);
    if (![cls instancesRespondToSelector:sel_registerName(selector)]) return nil;
    return ((id(*)(id,SEL,id))objc_msgSend)([cls alloc],sel_registerName(selector),value);
}
static id restore(Class cls, id value) {
    return ((id(*)(id,SEL,id,id,id))objc_msgSend)([cls alloc],
        sel_registerName("initWithSerializedRepresentation:variableProvider:parameter:"),value,nil,nil);
}
static void state(NSString *label, id value) {
    if (!value) {out(@{@"kind":@"state",@"label":label,@"created":@NO});return;}
    id serialized = g(value,"serializedRepresentation");
    id restored = restore([value class],serialized);
    NSMutableDictionary *row = [@{@"kind":@"state",@"label":label,@"created":@YES,
        @"class":NSStringFromClass([value class]),@"serialized":safe(serialized),
        @"restoredClass":restored?NSStringFromClass([restored class]):NSNull.null,
        @"restored":safe(g(restored,"serializedRepresentation")),
        @"roundTripEqual":@([serialized isEqual:g(restored,"serializedRepresentation")])} mutableCopy];
    for (NSString *key in @[@"variable",@"value",@"variableString",@"variables",@"stringsAndVariables"]) {
        id content = g(restored,key.UTF8String);
        if (content) row[key] = safe(content);
    }
    out(row);
}
int main(void) {
    @autoreleasepool {
        if (!dlopen("/System/Library/PrivateFrameworks/WorkflowKit.framework/WorkflowKit",RTLD_LAZY|RTLD_LOCAL)) return 2;
        out(@{@"kind":@"environment",@"os":NSProcessInfo.processInfo.operatingSystemVersionString,
              @"scope":@"native parameter serialization only",@"eventContext":@NO});
        id property = ((id(*)(id,SEL,id,id))objc_msgSend)(
            [NSClassFromString(@"WFPropertyVariableAggrandizement") alloc],
            sel_registerName("initWithPropertyName:propertyUserInfo:"),@"Associated Content",nil);
        id coercion = ((id(*)(id,SEL,Class))objc_msgSend)(
            [NSClassFromString(@"WFCoercionVariableAggrandizement") alloc],
            sel_registerName("initWithCoercionItemClass:"),NSClassFromString(@"WFStringContentItem"));
        NSArray *variants = @[@{@"name":@"plain",@"aggrandizements":@[]},
            @{@"name":@"associated-content",@"aggrandizements":@[property]},
            @{@"name":@"associated-content-text",@"aggrandizements":@[property,coercion]}];
        for (NSDictionary *variant in variants) {
            @try {
                id variable = ((id(*)(id,SEL,id,id,id))objc_msgSend)(
                    [NSClassFromString(@"WFTriggerInputVariable") alloc],
                    sel_registerName("initWithVariableProvider:triggerIdentifier:aggrandizements:"),
                    nil,@"WFNotificationTrigger",variant[@"aggrandizements"]);
                state([variant[@"name"] stringByAppendingString:@"-direct"],
                      init1(@"WFVariableParameterState","initWithVariable:",variable));
                id text = init1(@"WFVariableString","initWithStringsAndVariables:",@[@"😀 ",variable,@"!"]);
                state([variant[@"name"] stringByAppendingString:@"-inline"],
                      init1(@"WFVariableStringParameterState","initWithVariableString:",text));
                out(@{@"kind":@"nativeVariableString",@"label":variant[@"name"],
                      @"serialized":safe(g(text,"serializedRepresentation")),
                      @"stringsAndVariables":safe(g(text,"stringsAndVariables")),
                      @"aggrandizedClasses":safe(g(variable,"possibleAggrandizedContentClasses"))});
            } @catch (NSException *exception) {
                out(@{@"kind":@"exception",@"label":variant[@"name"],
                      @"name":exception.name,@"reason":exception.reason?:@""});
            }
        }
    }
    return 0;
}
