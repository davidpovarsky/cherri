// Read-only, synthetic native parameter construction.
#import <Foundation/Foundation.h>
#import <objc/runtime.h>
#import <objc/message.h>
#import <dlfcn.h>
#import <CoreLocation/CoreLocation.h>
#import <MapKit/MapKit.h>
static id g(id o,const char*s){SEL x=sel_registerName(s);return [o respondsToSelector:x]?((id(*)(id,SEL))objc_msgSend)(o,x):nil;}
static id g1(id o,const char*s,id a){SEL x=sel_registerName(s);return [o respondsToSelector:x]?((id(*)(id,SEL,id))objc_msgSend)(o,x,a):nil;}
static id g2(id o,const char*s,id a,id b){SEL x=sel_registerName(s);return [o respondsToSelector:x]?((id(*)(id,SEL,id,id))objc_msgSend)(o,x,a,b):nil;}
static id safe(id x){if(!x)return NSNull.null;if([x isKindOfClass:NSData.class])return @{@"$data":[x base64EncodedStringWithOptions:0]};if([x isKindOfClass:NSDate.class])return @{@"$date":@([x timeIntervalSince1970])};if([x isKindOfClass:NSArray.class]){NSMutableArray*a=[NSMutableArray array];for(id i in x)[a addObject:safe(i)];return a;}if([x isKindOfClass:NSDictionary.class]){NSMutableDictionary*d=[NSMutableDictionary dictionary];for(id k in x)d[k]=safe(x[k]);return d;}if([x isKindOfClass:NSString.class]||[x isKindOfClass:NSNumber.class]||x==NSNull.null)return x;return @{@"$class":NSStringFromClass([x class])};}
static void out(id x){NSData*d=[NSJSONSerialization dataWithJSONObject:safe(x) options:NSJSONWritingSortedKeys error:nil];if(d)puts([[NSString alloc]initWithData:d encoding:NSUTF8StringEncoding].UTF8String);}
static id create(NSString*i,NSDictionary*p){return g1([NSClassFromString(@"WorkflowKit.WFNewTrigger") alloc],"initWithSerializedRepresentation:",@{@"WFTriggerIdentifier":i,@"WFTriggerUUID":@"10000000-0000-4000-8000-000000000001",@"WFTriggerSerializedParameters":p});}
static void sample(NSString*i,NSDictionary*p){@try{id t=create(i,p);NSMutableDictionary*states=[NSMutableDictionary dictionary];for(NSString*k in p){id s=g1(t,"parameterStateForKey:",k);states[k]=safe(g(s,"serializedRepresentation"));}NSError*e=nil;id x=((id(*)(id,SEL,NSError**))objc_msgSend)(t,sel_registerName("exportWithError:"),&e);out(@{@"id":i,@"input":p,@"states":states,@"serialized":g(t,"serializedRepresentation")?:@{},@"ok":@(x!=nil),@"error":e.localizedDescription?:@""});}@catch(NSException*e){out(@{@"id":i,@"input":p,@"exception":e.reason?:@""});}}
int main(){@autoreleasepool{if(!dlopen("/System/Library/PrivateFrameworks/WorkflowKit.framework/WorkflowKit",RTLD_LAZY|RTLD_LOCAL))return 2;
for(NSString*idn in @[@"WFEmailTrigger",@"WFMessageTrigger"]){@try{BOOL mail=[idn isEqual:@"WFEmailTrigger"];NSString*k=mail?@"WFEmailSender":@"WFMessageSender";NSString*handle=mail?@"test@example.invalid":@"+12025550100";id c=g1([NSClassFromString(@"WFContactFieldEntry") alloc],"initWithHandleString:",handle);id cs=g1([NSClassFromString(mail?@"WFEmailAddressSubstitutableState":@"WFContactHandleSubstitutableState") alloc],"initWithEntries:",@[c]);id rep=g(cs,"serializedRepresentation");if(rep){sample(idn,@{k:rep});if(mail)sample(idn,@{@"WFEmailRecipient":rep,@"WFEmailSubjectContains":@"Synthetic"});}}@catch(NSException*e){out(@{@"id":idn,@"exception":e.reason?:@""});}}
@try{Class lv=NSClassFromString(@"WFLocationValue");Class st=NSClassFromString(@"WFLocationParameterState");MKPlacemark*pm=[[MKPlacemark alloc]initWithCoordinate:CLLocationCoordinate2DMake(0.0,0.0)];
NSArray*values=@[g1([lv alloc],"initWithLocationName:",@"Synthetic"),g2([lv alloc],"initWithLocationName:placemark:",@"Synthetic",pm)];
for(id value in values){id r=g1(st,"serializedRepresentationFromValue:",value);if(r){out(@{@"locationRepresentation":safe(r)});sample(@"WFArriveLocationTrigger",@{@"WFArriveLocation":r,@"WFArriveTimeRange":@NO});sample(@"WFLeaveLocationTrigger",@{@"WFLeaveLocation":r,@"WFLeaveTimeRange":@YES,@"WFLeaveStartTimeComponents":@{@"hour":@8,@"minute":@30},@"WFLeaveEndTimeComponents":@{@"hour":@17,@"minute":@0}});}}}@catch(NSException*e){out(@{@"locationException":e.reason?:@""});}
}return 0;}
