#ifndef SEQNUM_PLATFORM_DARWIN_H
#define SEQNUM_PLATFORM_DARWIN_H

void seqnum_notify_init(void);
void seqnum_notify(const char *title, const char *body);
// 1 when the user denied notifications (macOS 10.14+), else 0.
int seqnum_notifications_blocked(void);
// Opens this app's page of the Notifications settings; 0 when it could not.
int seqnum_open_notification_settings(void);
// A modal alert with two buttons, on the main thread; 1 when the first one was chosen.
int seqnum_confirm(const char *title, const char *text, const char *yes, const char *no);
int seqnum_copy_text(const char *text);
// The preferred languages, comma separated; the caller frees it.
char *seqnum_languages(void);
// A time in the user's long date and short time format; the caller frees it.
char *seqnum_format_time(double unix_seconds);
// Opens a URL in the default browser; 0 when it could not.
int seqnum_open_url(const char *url);
// The macOS version, e.g. "15.5"; the caller frees it.
char *seqnum_os_version(void);

#endif
