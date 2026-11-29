// Synthetic trigger parameter-state and serialization witness.
#import <Foundation/Foundation.h>
#import <objc/runtime.h>
#import <objc/message.h>
#import <dlfcn.h>
static id g(id o,const char*s){SEL x=sel_registerName(s);return [o respondsToSelector:x]?((id(*)(id,SEL))objc_msgSend)(o,x):nil;}
static id g1(id o,const char*s,id a){SEL x=sel_registerName(s);return [o respondsToSelector:x]?((id(*)(id,SEL,id))objc_msgSend)(o,x,a):nil;}
static id safe(id x){if(!x)return NSNull.null;if([x isKindOfClass:NSData.class])return @{@"$data":[x base64EncodedStringWithOptions:0]};if([x isKindOfClass:NSDate.class])return @{@"$date":@([x timeIntervalSince1970])};if([x isKindOfClass:NSArray.class]){NSMutableArray*a=[NSMutableArray array];for(id i in x)[a addObject:safe(i)];return a;}if([x isKindOfClass:NSDictionary.class]){NSMutableDictionary*d=[NSMutableDictionary dictionary];for(id k in x)d[k]=safe(x[k]);return d;}if([x isKindOfClass:NSString.class]||[x isKindOfClass:NSNumber.class]||x==NSNull.null)return x;return @{@"$class":NSStringFromClass([x class])};}
static void out(id x){NSData*d=[NSJSONSerialization dataWithJSONObject:safe(x) options:NSJSONWritingSortedKeys error:nil];if(d)puts([[NSString alloc]initWithData:d encoding:NSUTF8StringEncoding].UTF8String);}
static id create(NSString*i,NSDictionary*p){return g1([NSClassFromString(@"WorkflowKit.WFNewTrigger") alloc],"initWithSerializedRepresentation:",@{@"WFTriggerIdentifier":i,@"WFTriggerUUID":@"10000000-0000-4000-8000-000000000001",@"WFTriggerSerializedParameters":p});}
static void sample(NSString*i, NSDictionary*p){@try{id t=create(i,p);NSMutableDictionary*states=[NSMutableDictionary dictionary];for(NSString*k in p){id s=g1(t,"parameterStateForKey:",k);states[k]=safe(g(s,"serializedRepresentation"));}NSError*e=nil;id x=((id(*)(id,SEL,NSError**))objc_msgSend)(t,sel_registerName("exportWithError:"),&e);out(@{@"id":i,@"input":p,@"states":states,@"serialized":g(t,"serializedRepresentation")?:@{},@"ok":@(x!=nil),@"error":e.localizedDescription?:@""});}@catch(NSException*e){out(@{@"id":i,@"input":p,@"exception":e.reason?:@""});}}
int main(){@autoreleasepool{if(!dlopen("/System/Library/PrivateFrameworks/WorkflowKit.framework/WorkflowKit",RTLD_LAZY|RTLD_LOCAL))return 2;
NSString*u=@"10000000-0000-4000-8000-000000000001";
for(id v in @[@{@"alarmID":u,@"cachedDescription":@"Synthetic",@"isSleepAlarm":@NO},@[@{@"alarmID":u,@"cachedDescription":@"Synthetic",@"isSleepAlarm":@NO}]]){
 sample(@"WFAlarmTrigger",@{@"WFAlarmState":@"stopped",@"WFAlarms":v});}
for(id v in @[@{@"activityType":@13},@[@{@"activityType":@13},@{@"activityType":@37}]]){
 sample(@"WFWorkoutTrigger",@{@"WFWorkoutEvent":@"both",@"WFWorkoutTypes":v});}
sample(@"WFWalletTransactionTrigger",@{@"WFWalletCards":@{@"passUniqueID":@"synthetic",@"cachedDescription":@"Synthetic"}});
sample(@"WFWalletTransactionTrigger",@{@"WFWalletMerchantTypes":@{@"merchantType":@1}});
sample(@"WFWalletTransactionTrigger",@{@"WFWalletMerchants":@{@"displayName":@"Synthetic",@"uniqueIdentifier":@"synthetic",@"logoURL":@"",@"merchantType":@1}});
sample(@"WFWalletTransactionTrigger",@{});
sample(@"WFAlarmTrigger",@{@"WFAlarmState":@"stopped"});
sample(@"WFWorkoutTrigger",@{@"WFWorkoutEvent":@"both"});
sample(@"WFEmailTrigger",@{@"WFEmailSubjectContains":@"SYNTHETIC"});
sample(@"WFMessageTrigger",@{@"WFMessageContains":@"SYNTHETIC"});
sample(@"WFNFCTrigger",@{@"WFNFCTag":@{@"Identifier":@"synthetic-test",@"DisplayString":@"Synthetic"}});
sample(@"WFUserFocusActivityTrigger",@{@"WFFocusMode":@{@"Identifier":@"synthetic-test",@"DisplayString":@"Synthetic"},@"WFFocusEvent":@"both"});
sample(@"WFSoundRecognitionTrigger",@{@"WFSounds":@[@"dog",@"doorbell"]});
sample(@"WFTimeOfDayTrigger",@{@"WFTimeEvent":@"time",@"WFTimeComponents":@{@"hour":@8,@"minute":@30},@"WFRecurrence":@{@"frequency":@3,@"interval":@1}});
sample(@"WFTimeOfDayTrigger",@{@"WFTimeEvent":@"sunrise",@"WFTimeOffset":@"15_mins_after",@"WFRecurrence":@{@"frequency":@3,@"interval":@1}});
sample(@"WFNotificationTrigger",@{@"SelectedApps":@{@"BundleIdentifier":@"com.davidpovarsky.NotebookHebrew"},@"Title":@"Synthetic",@"Subtitle":@"sub",@"Body":@"body"});
for(NSString*i in @[@"WFArriveLocationTrigger",@"WFLeaveLocationTrigger",@"WFFileTrigger",@"WFFolderTrigger",@"WFDiskMountTrigger"])sample(i,@{});
}return 0;}
