#ifndef SEQNUM_PLATFORM_DARWIN_H
#define SEQNUM_PLATFORM_DARWIN_H

void seqnum_notify_init(void);
void seqnum_notify(const char *title, const char *body);
int seqnum_copy_text(const char *text);

#endif
