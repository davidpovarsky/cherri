// Synthetic Foundation plist date wire acceptance; no Shortcuts import or event.
#import <Foundation/Foundation.h>
static void out(id value){NSError*error=nil;NSData*data=[NSJSONSerialization dataWithJSONObject:value options:NSJSONWritingSortedKeys error:&error];if(data)puts([[NSString alloc]initWithData:data encoding:NSUTF8StringEncoding].UTF8String);}
static id dateInfo(id value){return [value isKindOfClass:NSDate.class]?@{@"class":NSStringFromClass([value class]),@"unixSeconds":@([value timeIntervalSince1970]),@"referenceSeconds":@([value timeIntervalSinceReferenceDate])}:NSNull.null;}
int main(){@autoreleasepool{
out(@{@"kind":@"environment",@"os":NSProcessInfo.processInfo.operatingSystemVersionString});
for(NSString*text in @[@"2001-01-01T08:30:00Z",@"2001-01-01T08:30:00.125Z",@"2001-01-01T08:30:00.123456789Z",@"2001-01-01T08:30:00+02:00"]){
NSString*xml=[NSString stringWithFormat:@"<?xml version=\"1.0\" encoding=\"UTF-8\"?><plist version=\"1.0\"><dict><key>date</key><date>%@</date></dict></plist>",text];
NSError*error=nil;NSDictionary*parsed=[NSPropertyListSerialization propertyListWithData:[xml dataUsingEncoding:NSUTF8StringEncoding] options:0 format:nil error:&error];
out(@{@"kind":@"xmlParse",@"input":text,@"accepted":@(parsed!=nil),@"date":dateInfo(parsed[@"date"]),@"error":error?@{@"domain":error.domain,@"code":@(error.code),@"description":error.localizedDescription}:NSNull.null});
}
NSDate*date=[NSDate dateWithTimeIntervalSinceReferenceDate:30600.125];NSDictionary*value=@{@"date":date};
for(NSNumber*format in @[@(NSPropertyListXMLFormat_v1_0),@(NSPropertyListBinaryFormat_v1_0)]){
NSError*error=nil;NSData*data=[NSPropertyListSerialization dataWithPropertyList:value format:format.unsignedIntegerValue options:0 error:&error];
NSDictionary*parsed=data?[NSPropertyListSerialization propertyListWithData:data options:0 format:nil error:&error]:nil;
out(@{@"kind":@"nativeSerializeParse",@"format":format,@"input":dateInfo(date),@"restored":dateInfo(parsed[@"date"]),@"equal":@([date isEqual:parsed[@"date"]]),@"xml":format.unsignedIntegerValue==NSPropertyListXMLFormat_v1_0&&data?[[NSString alloc]initWithData:data encoding:NSUTF8StringEncoding]:NSNull.null,@"error":error.localizedDescription?:NSNull.null});
}
}return 0;}
