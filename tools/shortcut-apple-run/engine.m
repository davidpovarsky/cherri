// Runs an unsigned Shortcut in Apple's own engine, with no import, signing or screen.
// Loaded into /usr/bin/perl because ActionKit accepts only processes that ship with macOS.
#import <Foundation/Foundation.h>
#import <objc/message.h>
#import <objc/runtime.h>
#import <dlfcn.h>

#define SEND(type, ...) ((type)objc_msgSend)(__VA_ARGS__)
static id get(id object, NSString *name) { return SEND(id (*)(id, SEL), object, NSSelectorFromString(name)); }
static void set(id object, NSString *name, id value) { SEND(void (*)(id, SEL, id), object, NSSelectorFromString(name), value); }
static void flag(id object, NSString *name, BOOL value) { SEND(void (*)(id, SEL, BOOL), object, NSSelectorFromString(name), value); }
static Class K(NSString *name) { return NSClassFromString(name); }

static NSDictionary *plist;
static NSMutableDictionary *stubs;      // action number -> JSON sample, or a list of them
static NSSet *allowed;                 // numbers of the actions that may really run
static NSMutableArray *steps;
static NSMutableDictionary *uses;
static int depth;

// The only actions this program agrees to run: their result depends on their inputs
// alone. A test keeps the list equal to the debugger's, which replaces all others.
static NSString *const pure =
    @"additemtolist adjustdate appendvariable base64encode calculateexpression comment conditional count "
    @"date detect.date detect.dictionary detect.link detect.number detect.text dictionary exit "
    @"format.date format.number getitemfromlist getitemtype gettext gettimebetweendates geturlcomponent getvalueforkey "
    @"getvariable hash list math measurement.create nothing number output "
    @"repeat.count repeat.each round runworkflow setitemname setvalueforkey setvariable statistics "
    @"text.changecase text.combine text.match text.match.getgroup text.replace text.split text.trimwhitespace url "
    @"urlencode ";

static NSString *forbidden(NSDictionary *shortcut) {
    NSSet *known = [NSSet setWithArray:[pure componentsSeparatedByString:@" "]];
    NSArray *actions = shortcut[@"WFWorkflowActions"];
    if (![actions isKindOfClass:NSArray.class]) return @"no actions";
    for (NSDictionary *action in actions) {
        NSString *name = [action isKindOfClass:NSDictionary.class] ? action[@"WFWorkflowActionIdentifier"] : nil;
        if (![name isKindOfClass:NSString.class] || ![name hasPrefix:@"is.workflow.actions."] || ![known containsObject:[name substringFromIndex:20]]) return [name description] ?: @"an unnamed action";
        if ([name hasSuffix:@".runworkflow"]) {
            NSDictionary *parameters = action[@"WFWorkflowActionParameters"];
            NSDictionary *target = [parameters isKindOfClass:NSDictionary.class] ? parameters[@"WFWorkflow"] : nil;
            if (![target isKindOfClass:NSDictionary.class] || ![target[@"isSelf"] boolValue]) return @"another Shortcut";
        }
    }
    return nil;
}

static id plain(id value, int level) {
    if (!value || value == NSNull.null) return NSNull.null;
    if (level > 9) return @"<deep>";
    if ([value isKindOfClass:NSString.class]) return value;
    if ([value isKindOfClass:NSNumber.class]) return isfinite([value doubleValue]) ? value : [value description];
    if ([value isKindOfClass:NSAttributedString.class]) return [value string];
    if ([value isKindOfClass:NSURL.class]) return [value absoluteString];
    if ([value isKindOfClass:NSOrderedSet.class]) value = [value array];
    if ([value isKindOfClass:NSArray.class]) { NSMutableArray *out = NSMutableArray.array; for (id item in value) [out addObject:plain(item, level + 1)]; return out; }
    if ([value isKindOfClass:NSDictionary.class]) { NSMutableDictionary *out = NSMutableDictionary.dictionary; for (id key in value) out[[plain(key, level + 1) description]] = plain(value[key], level + 1); return out; }
    if ([value isKindOfClass:K(@"WFContentCollection")]) return plain(get(value, @"items"), level + 1);
    if ([value isKindOfClass:K(@"WFObjectRepresentation")]) return plain(get(value, @"object"), level + 1);
    if ([value isKindOfClass:K(@"WFFileRepresentation")]) return [NSString stringWithFormat:@"<file %@>", get(value, @"filename")];
    if ([value isKindOfClass:K(@"WFContentItem")]) {
        for (id key in get(value, @"representationsByType")) {
            id found = plain(get(value, @"representationsByType")[key], level + 1);
            return [found isKindOfClass:NSArray.class] && [found count] == 1 ? found[0] : found;
        }
    }
    if ([value isKindOfClass:NSDate.class]) return [[NSISO8601DateFormatter new] stringFromDate:value];
    if ([value respondsToSelector:@selector(displayString)] && get(value, @"displayString")) return get(value, @"displayString"); // a text match, for one
    return [NSString stringWithFormat:@"<%@>", NSStringFromClass([value class])];
}
static id problem(NSError *error) {
    // Stop and Output end a run through this error, so it is not a fault.
    if (!error || ([error.domain isEqual:NSPOSIXErrorDomain] && error.code == 7)) return nil;
    return @{@"domain": error.domain, @"code": @(error.code), @"message": error.localizedDescription ?: @""};
}
static id collection(id sample) {
    id out = [K(@"WFContentCollection") new];
    NSArray *items = [sample isKindOfClass:NSArray.class] ? sample : sample && sample != NSNull.null ? @[sample] : @[];
    for (id item in items) {
        id object = item;
        if ([item isKindOfClass:NSDictionary.class] && item[@"$url"]) object = [NSURL URLWithString:item[@"$url"]] ?: item[@"$url"];
        if ([item isKindOfClass:NSDictionary.class] && item[@"$file"]) {
            id file = SEND(id (*)(id, SEL, id, id, id), K(@"WFFileRepresentation"), NSSelectorFromString(@"fileWithData:ofType:proposedFilename:"), item[@"data"], nil, item[@"$file"]);
            SEND(void (*)(id, SEL, id), out, NSSelectorFromString(@"addFile:"), file);
            continue;
        }
        SEND(void (*)(id, SEL, id), out, NSSelectorFromString(@"addObject:"), object);
    }
    return out;
}

static NSDictionary *runWorkflow(id input);

@interface CherriObserver : NSObject
@property id workflow; @property BOOL done; @property id output; @property NSError *error; @property int level;
@end
@implementation CherriObserver
- (void)workflowController:(id)controller didRunAction:(id)action error:(NSError *)error {
    NSInteger index = SEND(NSInteger (*)(id, SEL, id), self.workflow, NSSelectorFromString(@"indexOfAction:"), action);
    NSMutableDictionary *step = [@{@"action": @(index + 1), @"out": plain(get(action, @"output"), 0)} mutableCopy];
    if (self.level > 1) step[@"level"] = @(self.level);
    if (problem(error)) step[@"error"] = problem(error);
    if (stubs[[@(index + 1) stringValue]]) step[@"sample"] = @YES;
    @synchronized (steps) { [steps addObject:step]; }
}
- (void)workflowController:(id)controller didFinishRunningWithError:(NSError *)error cancelled:(BOOL)cancelled {
    self.output = get(controller, @"output"); self.error = error; self.done = YES;
}
@end

static void stubbed(id self, SEL _cmd) {
    id workflow = get(self, @"workflow");
    NSInteger index = SEND(NSInteger (*)(id, SEL, id), workflow, NSSelectorFromString(@"indexOfAction:"), self);
    NSString *key = [@(index + 1) stringValue];
    void (^finish)(id, NSError *) = ^(id output, NSError *error) { if (output) set(self, @"setOutput:", output); set(self, @"finishRunningWithError:", error); };
    if (stubs[key] || ![allowed containsObject:key]) {
        NSDictionary *stub = stubs[key]; NSArray *values = stub[@"values"]; int used;
        @synchronized (uses) { used = [uses[key] intValue]; uses[key] = @(used + 1); }
        finish(values.count ? collection(values[MIN(used, (int)values.count - 1)]) : nil,
               stub[@"fail"] ? [NSError errorWithDomain:@"CherriSample" code:1 userInfo:@{NSLocalizedDescriptionKey: stub[@"fail"]}] : nil);
        return;
    }
    // A Shortcut that calls itself, as compiled functions do. Apple's version asks a service that needs a signed-in screen.
    id parameters = get(self, @"processedParameters");
    id input = parameters[@"WFInput"] ?: get(self, @"input");
    // Not dispatch_async: a nested run needs the main queue, which stays blocked inside its own blocks.
    CFRunLoopPerformBlock(CFRunLoopGetMain(), kCFRunLoopDefaultMode, ^{
        NSDictionary *child = runWorkflow(input);
        finish(child[@"output"], child[@"error"]);
    });
    CFRunLoopWakeUp(CFRunLoopGetMain());
}

static void replace(id action) {
    static NSMutableSet *made; if (!made) made = NSMutableSet.set;
    NSString *name = [@"CherriStub_" stringByAppendingString:NSStringFromClass(object_getClass(action))];
    Class stub = NSClassFromString(name);
    if (!stub) {
        stub = objc_allocateClassPair(object_getClass(action), name.UTF8String, 0);
        class_addMethod(stub, NSSelectorFromString(@"checkUserInterfaceAndRun"), (IMP)stubbed, "v16@0:8");
        objc_registerClassPair(stub);
    }
    object_setClass(action, stub);
}

static NSDictionary *runWorkflow(id input) {
    if (++depth > 40) { depth--; return @{@"error": [NSError errorWithDomain:@"CherriRun" code:2 userInfo:@{NSLocalizedDescriptionKey: @"The Shortcut called itself 40 times."}]}; }
    id record = [K(@"WFWorkflowRecord") new];
    set(record, @"setActions:", plist[@"WFWorkflowActions"]); set(record, @"setName:", @"CherriDebug");
    flag(record, @"setHasOutputFallback:", [plist[@"WFWorkflowHasOutputFallback"] boolValue]);
    flag(record, @"setHasShortcutInputVariables:", [plist[@"WFWorkflowHasShortcutInputVariables"] boolValue]);
    NSError *error = nil;
    id workflow = SEND(id (*)(id, SEL, id, id, id, NSError **), [K(@"WFWorkflow") alloc], NSSelectorFromString(@"initWithRecord:reference:storageProvider:error:"), record, nil, nil, &error);
    if (!workflow) { depth--; return @{@"error": error}; }
    flag(workflow, @"setSaveDisabled:", YES);
    NSArray *actions = get(workflow, @"actions");
    for (NSUInteger i = 0; i < actions.count; i++) {
        NSDictionary *target = plist[@"WFWorkflowActions"][i][@"WFWorkflowActionParameters"][@"WFWorkflow"];
        BOOL callsItself = [get(actions[i], @"identifier") isEqual:@"is.workflow.actions.runworkflow"] && [target isKindOfClass:NSDictionary.class] && [target[@"isSelf"] boolValue];
        // Only what the request allows may touch this Mac; anything else gets its sample, or nothing.
        if (callsItself || ![allowed containsObject:[@(i + 1) stringValue]]) replace(actions[i]);
    }
    CherriObserver *observer = [CherriObserver new]; observer.workflow = workflow; observer.level = depth;
    id controller = [K(@"WFWorkflowController") new];
    set(controller, @"setWorkflow:", workflow); set(controller, @"setInput:", input ?: [K(@"WFContentCollection") new]); set(controller, @"setDelegate:", observer);
    SEND(void (*)(id, SEL), controller, NSSelectorFromString(@"run"));
    while (!observer.done) [NSRunLoop.currentRunLoop runMode:NSDefaultRunLoopMode beforeDate:[NSDate dateWithTimeIntervalSinceNow:0.01]];
    depth--;
    NSMutableDictionary *out = NSMutableDictionary.dictionary;
    if (observer.output) out[@"output"] = observer.output;
    if (problem(observer.error)) out[@"error"] = observer.error;
    return out;
}

static void print(NSDictionary *report) {
    @synchronized (steps) {
        NSData *data = [NSJSONSerialization dataWithJSONObject:report options:NSJSONWritingSortedKeys | NSJSONWritingWithoutEscapingSlashes error:nil];
        fwrite(data.bytes, 1, data.length, stdout); fputc('\n', stdout); fflush(stdout);
    }
}

__attribute__((visibility("default"))) void cherri_run(void) {
    @autoreleasepool {
        const char *path = getenv("CHERRI_RUN_INPUT"); NSTimeInterval limit = getenv("CHERRI_RUN_SECONDS") ? atof(getenv("CHERRI_RUN_SECONDS")) : 20;
        steps = NSMutableArray.array; uses = NSMutableDictionary.dictionary;
        for (NSString *name in @[@"WorkflowKit", @"ActionKit"]) if (!dlopen([NSString stringWithFormat:@"/System/Library/PrivateFrameworks/%@.framework/%@", name, name].UTF8String, RTLD_NOW | RTLD_GLOBAL)) { print(@{@"unavailable": @(dlerror())}); _exit(3); }
        NSDictionary *request = [NSDictionary dictionaryWithContentsOfFile:@(path)];
        if (![request[@"shortcut"] isKindOfClass:NSDictionary.class]) { print(@{@"unavailable": @"the request could not be read"}); _exit(3); }
        NSString *refused = forbidden(request[@"shortcut"]);
        if (refused) { print(@{@"unavailable": [@"refused to run " stringByAppendingString:refused]}); _exit(3); }
        plist = request[@"shortcut"]; stubs = [request[@"stubs"] mutableCopy] ?: NSMutableDictionary.dictionary; allowed = [NSSet setWithArray:request[@"allowed"] ?: @[]];
        if ([NSTimeZone timeZoneWithName:request[@"timeZone"] ?: @""]) NSTimeZone.defaultTimeZone = [NSTimeZone timeZoneWithName:request[@"timeZone"]];
        // The engine can wait forever for something a server cannot give.
        dispatch_after(dispatch_time(DISPATCH_TIME_NOW, limit * NSEC_PER_SEC), dispatch_get_global_queue(0, 0), ^{ print(@{@"steps": [steps copy], @"timedOut": @YES}); _exit(4); });
        NSDate *start = NSDate.date;
        NSDictionary *result = runWorkflow(request[@"input"] ? collection(request[@"input"]) : nil);
        NSMutableDictionary *report = [@{@"steps": steps, @"output": plain(result[@"output"], 0), @"seconds": @(round(-start.timeIntervalSinceNow * 1000) / 1000)} mutableCopy];
        if (result[@"error"]) report[@"error"] = problem(result[@"error"]);
        print(report); _exit(0);
    }
}
