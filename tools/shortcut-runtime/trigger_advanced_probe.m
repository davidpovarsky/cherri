// Synthetic advanced trigger wire witnesses, no trigger activation.
#import <Foundation/Foundation.h>
#import <objc/runtime.h>
#import <objc/message.h>
#import <dlfcn.h>
static id g(id o,const char*s){SEL x=sel_registerName(s);return [o respondsToSelector:x]?((id(*)(id,SEL))objc_msgSend)(o,x):nil;}
static id g1(id o,const char*s,id a){SEL x=sel_registerName(s);return [o respondsToSelector:x]?((id(*)(id,SEL,id))objc_msgSend)(o,x,a):nil;}
static id safe(id x){if(!x)return NSNull.null;if([x isKindOfClass:NSData.class])return @{@"$data":[x base64EncodedStringWithOptions:0]};if([x isKindOfClass:NSDate.class])return @{@"$date":@([x timeIntervalSince1970])};if([x isKindOfClass:NSArray.class]){NSMutableArray*a=[NSMutableArray array];for(id i in x)[a addObject:safe(i)];return a;}if([x isKindOfClass:NSDictionary.class]){NSMutableDictionary*d=[NSMutableDictionary dictionary];for(id k in x)d[k]=safe(x[k]);return d;}if([x isKindOfClass:NSString.class]||[x isKindOfClass:NSNumber.class]||x==NSNull.null)return x;return @{@"$class":NSStringFromClass([x class])};}
static void out(id x){NSData*d=[NSJSONSerialization dataWithJSONObject:safe(x) options:NSJSONWritingSortedKeys error:nil];if(d)puts([[NSString alloc]initWithData:d encoding:NSUTF8StringEncoding].UTF8String);}
static id create(NSString*i,NSDictionary*p){return g1([NSClassFromString(@"WorkflowKit.WFNewTrigger") alloc],"initWithSerializedRepresentation:",@{@"WFTriggerIdentifier":i,@"WFTriggerUUID":@"10000000-0000-4000-8000-000000000001",@"WFTriggerSerializedParameters":p});}
static void sample(NSString*i,NSDictionary*p){@try{id t=create(i,p);NSError*e=nil;id x=((id(*)(id,SEL,NSError**))objc_msgSend)(t,sel_registerName("exportWithError:"),&e);out(@{@"id":i,@"input":p,@"serialized":g(t,"serializedRepresentation")?:@{},@"ok":@(x!=nil),@"error":e.localizedDescription?:@""});}@catch(NSException*e){out(@{@"id":i,@"input":p,@"exception":e.reason?:@""});}}
static id row(NSString*property,int op,BOOL removable,NSString*k,id v){return @{@"Property":property,@"Operator":@(op),@"Removable":@(removable),@"Values":@{k:v}};}
static id pred(int prefix,NSArray*rows){return @{@"WFSerializationType":@"WFContentPredicateTableTemplate",@"Value":@{@"WFActionParameterFilterPrefix":@(prefix),@"WFContentPredicateBoundedDate":@NO,@"WFActionParameterFilterTemplates":rows}};}
int main(){@autoreleasepool{if(!dlopen("/System/Library/PrivateFrameworks/WorkflowKit.framework/WorkflowKit",RTLD_LAZY|RTLD_LOCAL))return 2;
id email=@{@"WFSerializationType":@"WFContactFieldValue",@"Value":@{@"WFContactFieldValues":@[@{@"EntryType":@2,@"SerializedEntry":@{@"link.contentkit.emailaddress":@"test@example.invalid"}}]}};
id phone=@{@"WFSerializationType":@"WFContactFieldValue",@"Value":@{@"WFContactFieldValues":@[@{@"EntryType":@1,@"SerializedEntry":@{@"link.contentkit.phonenumber":@"+12025550100"}}]}};
for(NSNumber*prefix in @[@0,@1]){
sample(@"WFNotificationTrigger",@{@"SelectedApps":@{@"BundleIdentifier":@"com.davidpovarsky.NotebookHebrew"},@"Conditions":pred(prefix.intValue,@[row(@"Title",0,YES,@"Title",@"Synthetic"),row(@"Subtitle",0,YES,@"Subtitle",@"Sub"),row(@"Body",0,YES,@"Body",@"Body")])});
sample(@"WFEmailTrigger",@{@"WFEmailConditions":pred(prefix.intValue,@[row(@"Sender",0,NO,@"Email",email),row(@"Subject",1,YES,@"Text",@"Synthetic"),row(@"Account",0,YES,@"Account",@{@"accountIdentifier":@"synthetic",@"cachedDescription":@"Synthetic"}),row(@"Recipient",0,YES,@"Email",email)])});
sample(@"WFMessageTrigger",@{@"WFMessageConditions":pred(prefix.intValue,@[row(@"Sender",0,NO,@"Sender",phone),row(@"Message",1,YES,@"Text",@"Synthetic")])});
}
sample(@"WFWifiTrigger",@{@"WFConnectionType":@"joined",@"WFNetworks":@[@"Synthetic A",@"Synthetic B"],@"WFRunAfterConnectionInterruption":@YES});
sample(@"WFBluetoothTrigger",@{@"WFBluetoothConnectionType":@"both",@"WFSelectedDevices":@[@"10000000-0000-4000-8000-000000000001",@"10000000-0000-4000-8000-000000000002"]});
sample(@"WFBatteryLevelTrigger",@{@"WFBatteryLevel":@65,@"WFBatteryLevelComparison":@"rises_above"});
sample(@"WFTimeOfDayTrigger",@{@"WFTimeEvent":@"time",@"WFTimeComponents":@{@"hour":@8,@"minute":@30},@"WFRecurrence":@{@"frequency":@4,@"interval":@2,@"weekdays":@[@{@"weekday":@"mon"},@{@"weekday":@"fri"}]}});
sample(@"WFTimeOfDayTrigger",@{@"WFTimeEvent":@"time",@"WFTimeComponents":@{@"hour":@8,@"minute":@30},@"WFRecurrence":@{@"frequency":@5,@"interval":@1,@"daysOfTheMonth":@[@1,@15],@"weekdays":@[@{@"weekday":@"tue",@"n":@2}],@"months":@[@1,@4],@"hours":@[@8],@"minutes":@[@30],@"seconds":@[@0],@"setPositions":@[@1],@"end":@{@"count":@5},@"matchingPolicy":@"nextTime",@"repeatedTimePolicy":@"last"}});
Class c=NSClassFromString(@"WFTriggerInputVariable");id v=((id(*)(id,SEL,id,id,id))objc_msgSend)([c alloc],sel_registerName("initWithVariableProvider:triggerIdentifier:aggrandizements:"),nil,@"WFNotificationTrigger",@[]);out(@{@"triggerInput":safe(g(v,"serializedRepresentation"))});
}return 0;}