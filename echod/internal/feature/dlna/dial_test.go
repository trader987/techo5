package dlna

import (
	"strings"
	"testing"
	"time"
)

// A DIAL search, and a search for everything, are answered with each add-on's screen: its
// description on its own port at the address the search reached, named by its UUID.
func TestDialAnswers(t *testing.T) {
	for st, want := range map[string]bool{DialService: true, "ssdp:all": true, "SSDP:ALL": true,
		"upnp:rootdevice": false, deviceType: false} {
		if dialWanted(st) != want {
			t.Errorf("%s: wanted %v", st, !want)
		}
	}
	got := dialAnswers([]dialScreen{{port: 8009, path: "/ssdp/device-desc.xml", uuid: "abc"}}, "192.168.1.5", time.Now())
	if len(got) != 1 {
		t.Fatalf("%d answers", len(got))
	}
	for _, line := range []string{"HTTP/1.1 200 OK\r\n", "LOCATION: http://192.168.1.5:8009/ssdp/device-desc.xml\r\n",
		"ST: " + DialService + "\r\n", "USN: uuid:abc::" + DialService + "\r\n"} {
		if !strings.Contains(got[0], line) {
			t.Errorf("no %q in\n%s", line, got[0])
		}
	}
	if !strings.HasSuffix(got[0], "\r\n\r\n") {
		t.Error("the answer does not end in a blank line")
	}
}

// The UUID made for an add-on is a UUID, and the same each time.
func TestDialUUID(t *testing.T) {
	a, b := dialUUID("x/addon"), dialUUID("x/addon")
	if a != b || len(a) != 36 || a[14] != '5' || dialUUID("x/other") == a {
		t.Errorf("uuids %s %s", a, b)
	}
}
