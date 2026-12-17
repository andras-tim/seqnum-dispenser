package platform

import (
	"regexp"
	"testing"
)

func TestUserAgentFormat(t *testing.T) {
	ua := UserAgent("1.2.3")
	if !regexp.MustCompile(`^seqnum-tray/1\.2\.3 \([^;()]+; [a-z0-9]+\)$`).MatchString(ua) {
		t.Errorf("user agent %q", ua)
	}
}
