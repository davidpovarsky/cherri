// Validate actual compiler-produced synthetic trigger rows using Apple WorkflowKit.
#import <Foundation/Foundation.h>
#import <objc/runtime.h>
#import <objc/message.h>
#import <dlfcn.h>
static id g(id o,const char*s){SEL x=sel_registerName(s);return [o respondsToSelector:x]?((id(*)(id,SEL))objc_msgSend)(o,x):nil;}
static id g1(id o,const char*s,id a){SEL x=sel_registerName(s);return [o respondsToSelector:x]?((id(*)(id,SEL,id))objc_msgSend)(o,x,a):nil;}
static id safe(id x){if(!x)return NSNull.null;if([x isKindOfClass:NSData.class])return @{@"$data":[x base64EncodedStringWithOptions:0]};if([x isKindOfClass:NSDate.class])return @{@"$date":@([x timeIntervalSince1970])};if([x isKindOfClass:NSArray.class]){NSMutableArray*a=[NSMutableArray array];for(id i in x)[a addObject:safe(i)];return a;}if([x isKindOfClass:NSDictionary.class]){NSMutableDictionary*d=[NSMutableDictionary dictionary];for(id k in x)d[k]=safe(x[k]);return d;}if([x isKindOfClass:NSString.class]||[x isKindOfClass:NSNumber.class]||x==NSNull.null)return x;return @{@"$class":NSStringFromClass([x class])};}
static void out(id x){NSData*d=[NSJSONSerialization dataWithJSONObject:safe(x) options:NSJSONWritingSortedKeys error:nil];if(d)puts([[NSString alloc]initWithData:d encoding:NSUTF8StringEncoding].UTF8String);}
int main(int argc,char **argv){@autoreleasepool{
if(argc!=2||!dlopen("/System/Library/PrivateFrameworks/WorkflowKit.framework/WorkflowKit",RTLD_LAZY|RTLD_LOCAL))return 2;
NSData*data=[[NSData alloc]initWithBase64EncodedString:[NSString stringWithUTF8String:argv[1]] options:0];
NSError*err=nil;NSDictionary*root=[NSPropertyListSerialization propertyListWithData:data options:0 format:nil error:&err];
if(!root){out(@{@"parseError":err.localizedDescription?:@"unknown"});return 3;}
NSArray*rows=root[@"WFWorkflowTriggers"];if(![rows isKindOfClass:NSArray.class]||rows.count!=14)return 4;
int failed=0;
for(NSDictionary*r in rows){@try{
id t=g1([NSClassFromString(@"WorkflowKit.WFNewTrigger") alloc],"initWithSerializedRepresentation:",r);
NSDictionary *input=r[@"WFTriggerSerializedParameters"],*rep=g(t,"serializedRepresentation"),*returned=rep[@"WFTriggerSerializedParameters"];
NSMutableArray*lost=[NSMutableArray array];for(NSString*k in input){
id state=g1(t,"parameterStateForKey:",k);
id re=g(state,"serializedRepresentation");if(!re||!returned[k]){[lost addObject:k];}
}
NSError*e=nil;id exported=((id(*)(id,SEL,NSError**))objc_msgSend)(t,sel_registerName("exportWithError:"),&e);
BOOL sameID=[rep[@"WFTriggerIdentifier"] isEqual:r[@"WFTriggerIdentifier"]],sameUUID=[rep[@"WFTriggerUUID"] isEqual:r[@"WFTriggerUUID"]];
BOOL versionOK=(!r[@"WFTriggerMinimumClientVersion"]&&!rep[@"WFTriggerMinimumClientVersion"])||[r[@"WFTriggerMinimumClientVersion"] isEqual:rep[@"WFTriggerMinimumClientVersion"]];
BOOL ok=exported!=nil&&lost.count==0&&sameID&&sameUUID&&versionOK;
if(!ok)failed++;
out(@{@"id":r[@"WFTriggerIdentifier"],@"input":r,@"serialized":rep?:@{},@"exportSucceeded":@(exported!=nil),@"lost":lost,@"sameIdentifier":@(sameID),@"sameUUID":@(sameUUID),@"minimumVersionPreserved":@(versionOK),@"ok":@(ok),@"error":e.localizedDescription?:@""});
}@catch(NSException*e){failed++;out(@{@"id":r[@"WFTriggerIdentifier"]?:@"unknown",@"ok":@NO,@"exception":e.reason?:@""});}}
return failed?5:0;}}
