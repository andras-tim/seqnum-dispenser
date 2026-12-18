#ifndef SEQNUM_PLATFORM_DARWIN_H
#define SEQNUM_PLATFORM_DARWIN_H

void seqnum_notify_init(void);
void seqnum_notify(const char *title, const char *body);
int seqnum_copy_text(const char *text);
// The preferred languages, comma separated; the caller frees it.
char *seqnum_languages(void);
// A time in the user's long date and short time format; the caller frees it.
char *seqnum_format_time(double unix_seconds);

#endif
