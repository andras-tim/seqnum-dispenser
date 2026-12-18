//go:build darwin && cgo

#import <Cocoa/Cocoa.h>
#import <UserNotifications/UserNotifications.h>

#include <string.h>

#include "platform_darwin.h"

// Shows our banners also while the app is active: a menu bar app becomes active when its menu is clicked.
@interface SeqnumNotificationDelegate : NSObject <UNUserNotificationCenterDelegate>
@end

@implementation SeqnumNotificationDelegate
- (void)userNotificationCenter:(UNUserNotificationCenter *)center
       willPresentNotification:(UNNotification *)notification
         withCompletionHandler:(void (^)(UNNotificationPresentationOptions))completionHandler {
  completionHandler(UNNotificationPresentationOptionBanner | UNNotificationPresentationOptionList);
}
@end

static SeqnumNotificationDelegate *seqnumDelegate;

void seqnum_notify_init(void) {
  UNUserNotificationCenter *center = [UNUserNotificationCenter currentNotificationCenter];
  seqnumDelegate = [[SeqnumNotificationDelegate alloc] init];
  center.delegate = seqnumDelegate;
  [center requestAuthorizationWithOptions:(UNAuthorizationOptionAlert | UNAuthorizationOptionSound)
                        completionHandler:^(BOOL granted, NSError *error){
                        }];
}

void seqnum_notify(const char *title, const char *body) {
  UNMutableNotificationContent *content = [[UNMutableNotificationContent alloc] init];
  content.title = [NSString stringWithUTF8String:title];
  content.body = [NSString stringWithUTF8String:body];
  UNNotificationRequest *request =
      [UNNotificationRequest requestWithIdentifier:[[NSUUID UUID] UUIDString] content:content trigger:nil];
  [[UNUserNotificationCenter currentNotificationCenter] addNotificationRequest:request withCompletionHandler:nil];
}

int seqnum_copy_text(const char *text) {
  NSPasteboard *pb = [NSPasteboard generalPasteboard];
  [pb clearContents];
  return [pb setString:[NSString stringWithUTF8String:text] forType:NSPasteboardTypeString] ? 1 : 0;
}

char *seqnum_languages(void) {
  NSString *list = [[NSLocale preferredLanguages] componentsJoinedByString:@","];
  return strdup([list UTF8String]);
}

char *seqnum_format_time(double unix_seconds) {
  NSDateFormatter *f = [[NSDateFormatter alloc] init];
  f.dateStyle = NSDateFormatterLongStyle;
  f.timeStyle = NSDateFormatterShortStyle;
  NSString *text = [f stringFromDate:[NSDate dateWithTimeIntervalSince1970:unix_seconds]];
  return strdup([text UTF8String]);
}
