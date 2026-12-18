//go:build darwin && cgo

#import <Cocoa/Cocoa.h>
#import <UserNotifications/UserNotifications.h>

#include <string.h>

#include "platform_darwin.h"

// Shows our banners also while the app is active: a menu bar app becomes active when its menu is clicked.
// macOS 10.14+ has UserNotifications; the macOS 10.13 build (Go 1.20) falls back to NSUserNotification. The
// framework is weak-linked there by the deployment target, so the app starts without it.
@interface SeqnumNotificationDelegate : NSObject <UNUserNotificationCenterDelegate, NSUserNotificationCenterDelegate>
@end

@implementation SeqnumNotificationDelegate
- (void)userNotificationCenter:(UNUserNotificationCenter *)center
       willPresentNotification:(UNNotification *)notification
         withCompletionHandler:(void (^)(UNNotificationPresentationOptions))completionHandler
    API_AVAILABLE(macos(10.14)) {
  if (@available(macOS 11.0, *)) {
    completionHandler(UNNotificationPresentationOptionBanner | UNNotificationPresentationOptionList);
  } else {
    completionHandler(UNNotificationPresentationOptionAlert);
  }
}

#pragma clang diagnostic push
#pragma clang diagnostic ignored "-Wdeprecated-declarations"
- (BOOL)userNotificationCenter:(NSUserNotificationCenter *)center
     shouldPresentNotification:(NSUserNotification *)notification {
  return YES;
}
#pragma clang diagnostic pop
@end

static SeqnumNotificationDelegate *seqnumDelegate;

void seqnum_notify_init(void) {
  seqnumDelegate = [[SeqnumNotificationDelegate alloc] init];
  if (@available(macOS 10.14, *)) {
    UNUserNotificationCenter *center = [UNUserNotificationCenter currentNotificationCenter];
    center.delegate = seqnumDelegate;
    [center requestAuthorizationWithOptions:(UNAuthorizationOptionAlert | UNAuthorizationOptionSound)
                          completionHandler:^(BOOL granted, NSError *error){
                          }];
  } else {
#pragma clang diagnostic push
#pragma clang diagnostic ignored "-Wdeprecated-declarations"
    [NSUserNotificationCenter defaultUserNotificationCenter].delegate = seqnumDelegate;
#pragma clang diagnostic pop
  }
}

void seqnum_notify(const char *title, const char *body) {
  NSString *t = [NSString stringWithUTF8String:title];
  NSString *b = [NSString stringWithUTF8String:body];
  if (@available(macOS 10.14, *)) {
    UNMutableNotificationContent *content = [[UNMutableNotificationContent alloc] init];
    content.title = t;
    content.body = b;
    UNNotificationRequest *request =
        [UNNotificationRequest requestWithIdentifier:[[NSUUID UUID] UUIDString] content:content trigger:nil];
    [[UNUserNotificationCenter currentNotificationCenter] addNotificationRequest:request withCompletionHandler:nil];
  } else {
#pragma clang diagnostic push
#pragma clang diagnostic ignored "-Wdeprecated-declarations"
    NSUserNotification *n = [[NSUserNotification alloc] init];
    n.title = t;
    n.informativeText = b;
    [[NSUserNotificationCenter defaultUserNotificationCenter] deliverNotification:n];
#pragma clang diagnostic pop
  }
}

int seqnum_notifications_blocked(void) {
  if (@available(macOS 10.14, *)) {
    __block int blocked = 0;
    dispatch_semaphore_t done = dispatch_semaphore_create(0);
    [[UNUserNotificationCenter currentNotificationCenter]
        getNotificationSettingsWithCompletionHandler:^(UNNotificationSettings *settings) {
          blocked = settings.authorizationStatus == UNAuthorizationStatusDenied ? 1 : 0;
          dispatch_semaphore_signal(done);
        }];
    if (dispatch_semaphore_wait(done, dispatch_time(DISPATCH_TIME_NOW, 2 * NSEC_PER_SEC)) != 0) {
      return 0;
    }
    return blocked;
  }
  return 0;
}

int seqnum_open_notification_settings(void) {
  NSString *url = @"x-apple.systempreferences:com.apple.preference.notifications";
  if (@available(macOS 13.0, *)) {
    // System Settings opens the app's own page by its bundle id
    url = [NSString stringWithFormat:@"x-apple.systempreferences:com.apple.Notifications-Settings.extension?id=%@",
                                     [[NSBundle mainBundle] bundleIdentifier] ?: @""];
  }
  NSURL *u = [NSURL URLWithString:url];
  return u && [[NSWorkspace sharedWorkspace] openURL:u] ? 1 : 0;
}

int seqnum_confirm(const char *title, const char *text, const char *yes, const char *no) {
  NSString *t = [NSString stringWithUTF8String:title], *x = [NSString stringWithUTF8String:text];
  NSString *y = [NSString stringWithUTF8String:yes], *n = [NSString stringWithUTF8String:no];
  __block int chosen = 0;
  void (^ask)(void) = ^{
    [NSApp activateIgnoringOtherApps:YES];
    NSAlert *alert = [[NSAlert alloc] init];
    alert.messageText = t;
    alert.informativeText = x;
    [alert addButtonWithTitle:y];
    [alert addButtonWithTitle:n];
    chosen = [alert runModal] == NSAlertFirstButtonReturn ? 1 : 0;
  };
  if ([NSThread isMainThread]) {
    ask();
  } else {
    dispatch_sync(dispatch_get_main_queue(), ask);
  }
  return chosen;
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

int seqnum_open_url(const char *url) {
  NSURL *u = [NSURL URLWithString:[NSString stringWithUTF8String:url]];
  return u && [[NSWorkspace sharedWorkspace] openURL:u] ? 1 : 0;
}

char *seqnum_os_version(void) {
  NSOperatingSystemVersion v = [[NSProcessInfo processInfo] operatingSystemVersion];
  NSString *text = v.patchVersion ? [NSString stringWithFormat:@"%ld.%ld.%ld", (long)v.majorVersion,
                                        (long)v.minorVersion, (long)v.patchVersion]
                                  : [NSString stringWithFormat:@"%ld.%ld", (long)v.majorVersion, (long)v.minorVersion];
  return strdup([text UTF8String]);
}

char *seqnum_format_time(double unix_seconds) {
  NSDateFormatter *f = [[NSDateFormatter alloc] init];
  f.dateStyle = NSDateFormatterLongStyle;
  f.timeStyle = NSDateFormatterShortStyle;
  NSString *text = [f stringFromDate:[NSDate dateWithTimeIntervalSince1970:unix_seconds]];
  return strdup([text UTF8String]);
}
