// Read-only WorkflowKit interoperability probe. Synthetic configuration only.
// Run from a temporary directory. Never reads a user's shortcuts database.
#import <Foundation/Foundation.h>
#import <objc/runtime.h>
#import <objc/message.h>
#import <dlfcn.h>

static id get(id o,const char *s){SEL x=sel_registerName(s);return [o respondsToSelector:x]?((id(*)(id,SEL))objc_msgSend)(o,x):nil;}
static id get1(id o,const char *s,id a){SEL x=sel_registerName(s);return [o respondsToSelector:x]?((id(*)(id,SEL,id))objc_msgSend)(o,x,a):nil;}
static void output(id x){NSError *err=nil;NSData *d=[NSJSONSerialization dataWithJSONObject:x options:NSJSONWritingSortedKeys error:&err];if(d)puts([[NSString alloc]initWithData:d encoding:NSUTF8StringEncoding].UTF8String);}
static id create(NSString *name,NSDictionary *params){return get1([NSClassFromString(@"WorkflowKit.WFNewTrigger") alloc],"initWithSerializedRepresentation:",@{@"WFTriggerIdentifier":name,@"WFTriggerUUID":@"10000000-0000-4000-8000-000000000001",@"WFTriggerSerializedParameters":params});}
int main(){@autoreleasepool{
 if(!dlopen("/System/Library/PrivateFrameworks/WorkflowKit.framework/WorkflowKit",RTLD_LAZY|RTLD_LOCAL)){fprintf(stderr,"%s\n",dlerror());return 2;}
 if(!NSClassFromString(@"WorkflowKit.WFNewTrigger"))return 3;
 unsigned n=0;Class *cs=objc_copyClassList(&n);NSMutableSet *names=[NSMutableSet set];
 for(unsigned i=0;i<n;i++){Class c=cs[i];if(c==NSClassFromString(@"WFTrigger"))continue;for(Class s=class_getSuperclass(c);s;s=class_getSuperclass(s)){if(s==NSClassFromString(@"WFTrigger")){[names addObject:NSStringFromClass(c)];break;}}}free(cs);
 // Supplement class enumeration with known registry candidates. An empty
 // parameter list is NOT evidence that the identifier is supported.
 [names addObjectsFromArray:@[@"WFFileTrigger",@"WFFolderTrigger",@"WFDiskMountTrigger",@"WFExternalDriveTrigger",@"WFExternalDriveConnectionTrigger",@"WFWindowTrigger",@"WFExternalStorageTrigger"]];
 for(NSString *name in [[names allObjects] sortedArrayUsingSelector:@selector(compare:)]){@try{
 id t=create(name,@{});NSArray *ps=get(t,"parameters");NSMutableArray *rows=[NSMutableArray array];
 for(id p in ps){id d=get(p,"defaultSerializedRepresentation");NSMutableArray *opts=[NSMutableArray array];for(id s in get(p,"staticPossibleStates")){id repr=get(s,"serializedRepresentation");if(repr)[opts addObject:repr];}
 [rows addObject:@{@"key":get(p,"key")?:@"?",@"class":NSStringFromClass([p class]),@"default":d?:[NSNull null],@"enum":opts}];}
 output(@{@"kind":@"definition",@"id":name,@"params":rows});}
 @catch(NSException *e){output(@{@"kind":@"error",@"id":name,@"reason":e.reason?:@"unknown"});}}
 NSArray *samples=@[
 @[@"WFAppInFocusTrigger",@{@"WFAppState":@"closed",@"WFSelectedApps":@{@"BundleIdentifier":@"com.apple.mobilenotes"}}],
 @[@"WFAppInFocusTrigger",@{@"WFAppState":@"opened",@"WFSelectedApps":@{@"BundleIdentifier":@"com.example.notebook"}}],
 @[@"WFAppInFocusTrigger",@{@"WFAppState":@"both",@"WFSelectedApps":@[@{@"BundleIdentifier":@"com.apple.mobilenotes"},@{@"BundleIdentifier":@"com.example.notebook"}]}],
 @[@"WFNotificationTrigger",@{@"SelectedApps":@{@"BundleIdentifier":@"com.example.notebook"}}],
 @[@"WFNotificationTrigger",@{@"SelectedApps":@[@{@"BundleIdentifier":@"com.example.notebook"},@{@"BundleIdentifier":@"com.apple.mobilenotes"}]}],
 @[@"WFAirplaneModeTrigger",@{@"WFAirplaneModeType":@"off"}],
 @[@"WFLowPowerModeTrigger",@{@"WFLowPowerModeType":@"both"}],
 @[@"WFCarPlayConnectionTrigger",@{@"WFCarPlayConnectionType":@"disconnect"}],
 @[@"WFKeyboardTrigger",@{@"WFConnectionType":@"both"}],
 @[@"WFSleepTrigger",@{@"WFSleepMode":@"wake_up"}],
 @[@"WFTimeOfDayTrigger",@{@"WFTimeEvent":@"time",@"WFTimeComponents":@{@"hour":@8,@"minute":@30},@"WFRecurrence":@{@"frequency":@3,@"interval":@1}}],
 @[@"WFTimeOfDayTrigger",@{@"WFTimeEvent":@"sunrise",@"WFTimeOffset":@"15_mins_after",@"WFRecurrence":@{@"frequency":@3,@"interval":@1}}],
 @[@"WFAlarmTrigger",@{@"WFAlarmState":@"stopped"}],
 @[@"WFWorkoutTrigger",@{@"WFWorkoutEvent":@"end"}]
 ];
 for(NSArray *row in samples){@try{
 id t=create(row[0],row[1]);NSError *err=nil;
 id ex=((id(*)(id,SEL,NSError**))objc_msgSend)(t,sel_registerName("exportWithError:"),&err);
 output(@{@"kind":@"sample",@"id":row[0],@"input":row[1],@"serialized":get(t,"serializedRepresentation")?:@{},@"exportSucceeded":@(ex!=nil),@"exportError":err.localizedDescription?:@""});
 }@catch(NSException *e){output(@{@"kind":@"sampleError",@"id":row[0],@"input":row[1],@"reason":e.reason?:@"unknown"});}}
 Class c=NSClassFromString(@"WFTriggerInputVariable");Class ic=(Class)get1(c,"contentItemClassForTriggerWithIdentifier:",@"WFNotificationTrigger");output(@{@"kind":@"triggerInput",@"id":@"WFNotificationTrigger",@"contentClass":ic?NSStringFromClass(ic):@"nil"});
 }return 0;}
