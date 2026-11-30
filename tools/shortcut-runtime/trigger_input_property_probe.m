// Read-only native notification properties and variable serialization.
// Compile without ARC: dynamic init-family dispatch uses manual ownership.
#import <Foundation/Foundation.h>
#import <objc/runtime.h>
#import <objc/message.h>
#import <dlfcn.h>
static id g(id o,const char*s){SEL x=sel_registerName(s);if(![o respondsToSelector:x])return nil;Method m=class_getInstanceMethod(object_getClass(o),x);if(!m)return nil;char*r=method_copyReturnType(m);BOOL ok=r&&(r[0]=='@'||r[0]=='#');free(r);return ok?((id(*)(id,SEL))objc_msgSend)(o,x):nil;}
static id safe(id x){if(!x)return NSNull.null;if(object_isClass(x))return NSStringFromClass(x);if([x isKindOfClass:NSString.class]||[x isKindOfClass:NSNumber.class]||x==NSNull.null)return x;if([x isKindOfClass:NSSet.class]){NSMutableArray*a=[NSMutableArray array];for(id v in x)[a addObject:safe(v)];return [a sortedArrayUsingComparator:^NSComparisonResult(id a,id b){return [[a description] compare:[b description]];}];}if([x isKindOfClass:NSArray.class]){NSMutableArray*a=[NSMutableArray array];for(id v in x)[a addObject:safe(v)];return a;}if([x isKindOfClass:NSDictionary.class]){NSMutableDictionary*d=[NSMutableDictionary dictionary];for(id k in x)d[[k description]]=safe(x[k]);return d;}return @{@"class":NSStringFromClass([x class])};}
static void out(id x){NSError*e=nil;NSData*d=[NSJSONSerialization dataWithJSONObject:safe(x) options:NSJSONWritingSortedKeys error:&e];if(d)puts([[NSString alloc]initWithData:d encoding:NSUTF8StringEncoding].UTF8String);else fprintf(stderr,"JSON: %s\n",e.description.UTF8String);fflush(stdout);}
static NSArray*methods(Class c){unsigned n=0;Method*m=class_copyMethodList(c,&n);NSMutableArray*a=[NSMutableArray array];for(unsigned i=0;i<n;i++)[a addObject:@{@"selector":NSStringFromSelector(method_getName(m[i])),@"encoding":@(method_getTypeEncoding(m[i]))}];free(m);return a;}
static id variable(NSArray*a){return ((id(*)(id,SEL,id,id,id))objc_msgSend)([NSClassFromString(@"WFTriggerInputVariable") alloc],sel_registerName("initWithVariableProvider:triggerIdentifier:aggrandizements:"),nil,@"WFNotificationTrigger",a);}
int main(){@autoreleasepool{if(!dlopen("/System/Library/PrivateFrameworks/WorkflowKit.framework/WorkflowKit",RTLD_LAZY|RTLD_LOCAL))return 2;
out(@{@"kind":@"environment",@"os":[NSProcessInfo processInfo].operatingSystemVersionString});
Class c=NSClassFromString(@"WFNotificationContentItem");NSArray*props=g(c,"properties");out(@{@"kind":@"propertyMethods",@"methods":methods(NSClassFromString(@"WFContentProperty"))});
for(id p in props){@try{NSMutableDictionary*d=[NSMutableDictionary dictionary];for(NSString*s in @[@"name",@"propertyName",@"key",@"localizedName",@"localizedLabel",@"displayName",@"contentClasses",@"outputClasses",@"propertyUserInfo",@"userInfo",@"type",@"valueType",@"outputTypes",@"keyPath",@"propertyClasses",@"valueItemClass",@"parameterDefinition"]){id v=g(p,s.UTF8String);if(v)d[s]=safe(v);}out(@{@"kind":@"property",@"metadata":d});
NSString*name=g(p,"name");if(![name isKindOfClass:NSString.class])continue;
id ag=((id(*)(id,SEL,id,id))objc_msgSend)([NSClassFromString(@"WFPropertyVariableAggrandizement") alloc],sel_registerName("initWithPropertyName:propertyUserInfo:"),name,nil);
id v=variable(@[ag]);id rep=g(v,"serializedRepresentation");
id restored=((id(*)(id,SEL,id,id))objc_msgSend)([NSClassFromString(@"WFTriggerInputVariable") alloc],sel_registerName("initWithDictionary:variableProvider:"),rep,nil);
out(@{@"kind":@"propertyReference",@"name":name,@"aggrandizement":safe(g(ag,"dictionary")),@"serialized":safe(rep),@"restored":safe(g(restored,"serializedRepresentation")),@"possibleAggrandizedContentClasses":safe(g(v,"possibleAggrandizedContentClasses")),@"restoredClass":restored?NSStringFromClass([restored class]):NSNull.null});
}@catch(NSException*e){out(@{@"kind":@"exception",@"reason":e.reason?:@""});}}
id co=((id(*)(id,SEL,Class))objc_msgSend)([NSClassFromString(@"WFCoercionVariableAggrandizement") alloc],sel_registerName("initWithCoercionItemClass:"),NSClassFromString(@"WFStringContentItem"));
out(@{@"kind":@"coercionReference",@"aggrandizement":safe(g(co,"dictionary")),@"serialized":safe(g(variable(@[co]),"serializedRepresentation"))});
Class base=class_getSuperclass(NSClassFromString(@"WFTriggerInputVariable"));out(@{@"kind":@"variableBaseMethods",@"class":NSStringFromClass(base),@"classMethods":methods(object_getClass(base)),@"instanceMethods":methods(base)});
Class token=NSClassFromString(@"WFTextTokenString");if(token)out(@{@"kind":@"tokenStringMethods",@"classMethods":methods(object_getClass(token)),@"instanceMethods":methods(token)});
}return 0;}
