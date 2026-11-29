// Additional synthetic wire-shape probes.
#import <Foundation/Foundation.h>
#import <objc/runtime.h>
#import <objc/message.h>
#import <dlfcn.h>
static id g(id o,const char*s){SEL x=sel_registerName(s);return [o respondsToSelector:x]?((id(*)(id,SEL))objc_msgSend)(o,x):nil;}
static id g1(id o,const char*s,id a){SEL x=sel_registerName(s);return [o respondsToSelector:x]?((id(*)(id,SEL,id))objc_msgSend)(o,x,a):nil;}
static id safe(id x){if(!x)return NSNull.null;if([x isKindOfClass:NSData.class])return @{@"$data":[x base64EncodedStringWithOptions:0]};if([x isKindOfClass:NSDate.class])return @{@"$date":@([x timeIntervalSince1970])};if([x isKindOfClass:NSArray.class]){NSMutableArray*a=[NSMutableArray array];for(id i in x)[a addObject:safe(i)];return a;}if([x isKindOfClass:NSDictionary.class]){NSMutableDictionary*d=[NSMutableDictionary dictionary];for(id k in x)d[k]=safe(x[k]);return d;}if([x isKindOfClass:NSString.class]||[x isKindOfClass:NSNumber.class]||x==NSNull.null)return x;return @{@"$class":NSStringFromClass([x class])};}
static void out(id x){NSData*d=[NSJSONSerialization dataWithJSONObject:safe(x) options:NSJSONWritingSortedKeys error:nil];if(d)puts([[NSString alloc]initWithData:d encoding:NSUTF8StringEncoding].UTF8String);}
static id create(NSString*i,NSDictionary*p){return g1([NSClassFromString(@"WorkflowKit.WFNewTrigger") alloc],"initWithSerializedRepresentation:",@{@"WFTriggerIdentifier":i,@"WFTriggerUUID":@"10000000-0000-4000-8000-000000000001",@"WFTriggerSerializedParameters":p});}
static void sample(NSString*i,NSDictionary*p){@try{id t=create(i,p);NSMutableDictionary*states=[NSMutableDictionary dictionary];for(NSString*k in p){id s=g1(t,"parameterStateForKey:",k);states[k]=safe(g(s,"serializedRepresentation"));}NSError*e=nil;id x=((id(*)(id,SEL,NSError**))objc_msgSend)(t,sel_registerName("exportWithError:"),&e);out(@{@"id":i,@"input":p,@"states":states,@"serialized":g(t,"serializedRepresentation")?:@{},@"ok":@(x!=nil),@"error":e.localizedDescription?:@""});}@catch(NSException*e){out(@{@"id":i,@"input":p,@"exception":e.reason?:@""});}}
int main(){@autoreleasepool{if(!dlopen("/System/Library/PrivateFrameworks/WorkflowKit.framework/WorkflowKit",RTLD_LAZY|RTLD_LOCAL))return 2;
NSDictionary*loc=@{@"locationName":@"Synthetic",@"placemark":@{@"location":@{@"latitude":@0.0,@"longitude":@0.0,@"altitude":@0.0,@"horizontalAccuracy":@0.0,@"verticalAccuracy":@-1.0,@"course":@-1.0,@"speed":@-1.0,@"timestamp":[NSDate dateWithTimeIntervalSince1970:0]}}};
sample(@"WFArriveLocationTrigger",@{@"WFArriveLocation":loc,@"WFArriveTimeRange":@NO});
sample(@"WFEmailTrigger",@{@"WFEmailAccount":@{@"accountIdentifier":@"synthetic",@"cachedDescription":@"Synthetic"},@"WFEmailSubjectContains":@"Synthetic"});
for(NSNumber*f in @[@3,@4,@5])sample(@"WFTimeOfDayTrigger",@{@"WFTimeEvent":@"time",@"WFTimeComponents":@{@"hour":@8,@"minute":@30},@"WFRecurrence":@{@"frequency":f,@"interval":@1}});
id t=create(@"WFNotificationTrigger",@{});id def=g(g1(t,"parameterForKey:",@"Conditions"),"defaultSerializedRepresentation");if(def)sample(@"WFNotificationTrigger",@{@"SelectedApps":@{@"BundleIdentifier":@"com.davidpovarsky.NotebookHebrew"},@"Conditions":def});
}return 0;}
