package serve

import (
	"strconv"
	"sync"
	"testing"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// dialDevice records what the device was asked to answer DIAL searches with.
type dialDevice struct {
	*fakeDevice
	mu   sync.Mutex
	what map[string]string // by add-on id: "port path uuid"
}

func (d *dialDevice) AdvertiseDial(id string, port int, path, uuid string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.what[id] = strconv.Itoa(port) + " " + path + " " + uuid
	return nil
}

func (d *dialDevice) WithdrawDial(id string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.what, id)
}

func (d *dialDevice) get(id string) (string, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	w, ok := d.what[id]
	return w, ok
}

func dialGrant(caps ...string) func(dir string) Grant {
	return func(dir string) Grant {
		g := everything(dir)
		g.Caps, g.TCPPorts = caps, []int{8009, 8010}
		return g
	}
}

// dial.advertise needs the capability, a TCP port the add-on declared and a path; the device is told
// what to answer with, and stops when the add-on withdraws or stops.
func TestDialAdvertise(t *testing.T) {
	r := newRig(t, dialGrant(addonapi.CapDial))
	d := &dialDevice{fakeDevice: r.d, what: map[string]string{}}
	r.s.Device = d
	c := r.dial()
	for name, a := range map[string]addonapi.DialAdvertise{
		"undeclared port": {Port: 8181, Path: "/dd.xml"},
		"no slash":        {Port: 8009, Path: "dd.xml"},
		"space":           {Port: 8009, Path: "/d d.xml"},
		"bad uuid":        {Port: 8009, Path: "/dd.xml", UUID: "a\r\nb"},
	} {
		if err := c.AdvertiseDial(ctx(t), a); code(err) != addonapi.CodeBadRequest {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := c.AdvertiseDial(ctx(t), addonapi.DialAdvertise{Port: 8010, Path: "/ssdp/device-desc.xml", UUID: "1234-ab"}); err != nil {
		t.Fatal(err)
	}
	if w, _ := d.get("meals"); w != "8010 /ssdp/device-desc.xml 1234-ab" {
		t.Errorf("advertised %q", w)
	}
	if err := c.WithdrawDial(ctx(t)); err != nil {
		t.Fatal(err)
	}
	if _, ok := d.get("meals"); ok {
		t.Error("still advertised after withdrawing")
	}
	if err := c.AdvertiseDial(ctx(t), addonapi.DialAdvertise{Port: 8009, Path: "/dd.xml"}); err != nil {
		t.Fatal(err)
	}
	r.s.Close("meals")
	if _, ok := d.get("meals"); ok {
		t.Error("still advertised after the add-on stopped")
	}
}

// Without the capability, and on a device that does not answer DIAL, it is refused.
func TestDialRefused(t *testing.T) {
	r := newRig(t, dialGrant(addonapi.CapTimers))
	r.s.Device = &dialDevice{fakeDevice: r.d, what: map[string]string{}}
	if err := r.dial().AdvertiseDial(ctx(t), addonapi.DialAdvertise{Port: 8009, Path: "/dd.xml"}); code(err) != addonapi.CodeDenied {
		t.Errorf("without the capability: %v", err)
	}
	r2 := newRig(t, dialGrant(addonapi.CapDial))
	if err := r2.dial().AdvertiseDial(ctx(t), addonapi.DialAdvertise{Port: 8009, Path: "/dd.xml"}); code(err) != addonapi.CodeUnavailable {
		t.Errorf("on a device without DIAL: %v", err)
	}
}
