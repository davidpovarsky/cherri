// Synthetic macOS trigger clock-state probe; never installs or enables triggers.
#import <Foundation/Foundation.h>
#import <objc/runtime.h>
#import <objc/message.h>
#import <dlfcn.h>
static id g(id o,const char*s){SEL x=sel_registerName(s);return [o respondsToSelector:x]?((id(*)(id,SEL))objc_msgSend)(o,x):nil;}
static id g1(id o,const char*s,id a){SEL x=sel_registerName(s);return [o respondsToSelector:x]?((id(*)(id,SEL,id))objc_msgSend)(o,x,a):nil;}
static id safe(id x){if(!x)return NSNull.null;if([x isKindOfClass:NSData.class])return @{@"$data":[x base64EncodedStringWithOptions:0]};if([x isKindOfClass:NSDate.class])return @{@"$date":@([x timeIntervalSince1970])};if([x isKindOfClass:NSArray.class]){NSMutableArray*a=[NSMutableArray array];for(id i in x)[a addObject:safe(i)];return a;}if([x isKindOfClass:NSDictionary.class]){NSMutableDictionary*d=[NSMutableDictionary dictionary];for(id k in x)d[k]=safe(x[k]);return d;}if([x isKindOfClass:NSString.class]||[x isKindOfClass:NSNumber.class]||x==NSNull.null)return x;return @{@"$class":NSStringFromClass([x class])};}
static void out(id x){NSError*e=nil;NSData*d=[NSJSONSerialization dataWithJSONObject:safe(x) options:NSJSONWritingSortedKeys error:&e];if(d)puts([[NSString alloc]initWithData:d encoding:NSUTF8StringEncoding].UTF8String);else fprintf(stderr,"%s\n",e.description.UTF8String);}
static id create(NSString*i,NSDictionary*p){return g1([NSClassFromString(@"WorkflowKit.WFNewTrigger") alloc],"initWithSerializedRepresentation:",@{@"WFTriggerIdentifier":i,@"WFTriggerUUID":@"10000000-0000-4000-8000-000000000001",@"WFTriggerSerializedParameters":p});}
static void sample(NSString*i,NSDictionary*p){@try{id t=create(i,p);NSMutableDictionary*states=[NSMutableDictionary dictionary];for(NSString*k in p){id s=g1(t,"parameterStateForKey:",k);id parameter=g1(t,"parameterForKey:",k);states[k]=@{@"stateClass":s?NSStringFromClass([s class]):NSNull.null,@"parameterClass":parameter?NSStringFromClass([parameter class]):NSNull.null,@"serialized":safe(g(s,"serializedRepresentation"))};}
NSMutableDictionary*toggles=[NSMutableDictionary dictionary];for(NSString*k in @[@"__enabled__",@"__notify__",@"__show_confirmation__"]){id parameter=g1(t,"parameterForKey:",k);id st=g1(t,"parameterStateForKey:",k);toggles[k]=@{@"default":safe(g(parameter,"defaultSerializedRepresentation")),@"state":safe(g(st,"serializedRepresentation"))};}
id serialized=g(t,"serializedRepresentation");id restored=g1([NSClassFromString(@"WorkflowKit.WFNewTrigger") alloc],"initWithSerializedRepresentation:",serialized);id restoredSerialized=g(restored,"serializedRepresentation");NSError*plistError=nil;NSData*xml=[NSPropertyListSerialization dataWithPropertyList:serialized format:NSPropertyListXMLFormat_v1_0 options:0 error:&plistError];NSError*e=nil;id ex=((id(*)(id,SEL,NSError**))objc_msgSend)(t,sel_registerName("exportWithError:"),&e);out(@{@"id":i,@"input":p,@"states":states,@"serialized":safe(serialized),@"restored":safe(restoredSerialized),@"nativeRoundTripEqual":@([serialized isEqual:restoredSerialized]),@"nativePlistXML":xml?[[NSString alloc]initWithData:xml encoding:NSUTF8StringEncoding]:NSNull.null,@"deviceToggleDefaultsOnly":toggles,@"exportSucceeded":@(ex!=nil),@"export":safe(ex),@"error":e?@{@"domain":e.domain,@"code":@(e.code),@"description":e.localizedDescription}:NSNull.null});}@catch(NSException*e){out(@{@"id":i,@"exception":e.reason?:@""});}}
int main(){@autoreleasepool{if(!dlopen("/System/Library/PrivateFrameworks/WorkflowKit.framework/WorkflowKit",RTLD_LAZY|RTLD_LOCAL))return 2;
out(@{@"kind":@"environment",@"os":[NSProcessInfo processInfo].operatingSystemVersionString});
NSDate*start=[NSDate dateWithTimeIntervalSince1970:978337800];NSDate*end=[NSDate dateWithTimeIntervalSince1970:978368400];
sample(@"WFArriveLocationTrigger",@{@"WFArriveTimeRange":@YES,@"WFArriveStartTime":start,@"WFArriveEndTime":end});
sample(@"WFLeaveLocationTrigger",@{@"WFLeaveTimeRange":@YES,@"WFLeaveStartTime":start,@"WFLeaveEndTime":end});
sample(@"WFTimeOfDayTrigger",@{@"WFTimeEvent":@"time",@"WFTime":start});
sample(@"WFNotificationTrigger",@{});
}return 0;}
