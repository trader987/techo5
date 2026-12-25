package serve

import (
	"regexp"
	"slices"
	"strings"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// Add-on DIAL ("dial1"): the device answers the network's DIAL searches for an add-on that asked,
// with the address of the description it serves on a TCP port it declared. What is checked is here;
// the answering is the device's (DialAdvertiser), so the fake daemon's add-on is held to the same.

// DialAdvertiser is the device's side of DIAL. A Device that is not one answers dial.advertise
// unavailable.
type DialAdvertiser interface {
	// AdvertiseDial has the device answer DIAL searches for add-on id with its description at port
	// and path, the screen named uuid; it replaces what the add-on advertised before.
	AdvertiseDial(id string, port int, path, uuid string) error
	// WithdrawDial stops answering for it; nothing when it advertises nothing.
	WithdrawDial(id string)
}

// dialUUID is what a screen's name may be: what UPnP's UUIDs are, and nothing that could break a
// header line.
var dialUUID = regexp.MustCompile(`^[0-9A-Za-z-]{1,64}$`)

func (s *Server) dialAdvertise(c *conn, req addonapi.Request) (any, error) {
	var d addonapi.DialAdvertise
	if err := args(req, &d); err != nil {
		return nil, err
	}
	switch {
	case !slices.Contains(c.a.grant.TCPPorts, d.Port):
		return nil, bad("port %d is not a TCP port the add-on declared", d.Port)
	case !strings.HasPrefix(d.Path, "/") || len(d.Path) > addonapi.MaxDialPath || strings.ContainsFunc(d.Path, func(r rune) bool { return control(r) || r == ' ' || r > 0x7e }):
		return nil, bad("path is a URL path starting with /, of at most %d characters", addonapi.MaxDialPath)
	case d.UUID != "" && !dialUUID.MatchString(d.UUID):
		return nil, bad("uuid is letters, digits and dashes, at most 64")
	}
	a, ok := s.Device.(DialAdvertiser)
	if !ok {
		return nil, addonapi.Errorf(addonapi.CodeUnavailable, "this device does not answer DIAL searches")
	}
	if err := a.AdvertiseDial(c.a.grant.ID, d.Port, d.Path, d.UUID); err != nil {
		return nil, err
	}
	return nil, nil
}

func (s *Server) dialWithdraw(c *conn, req addonapi.Request) (any, error) {
	if err := args(req, &addonapi.None{}); err != nil {
		return nil, err
	}
	if a, ok := s.Device.(DialAdvertiser); ok {
		a.WithdrawDial(c.a.grant.ID)
	}
	return nil, nil
}

// dialClose stops answering for an add-on that stops.
func (s *Server) dialClose(a *addon) {
	if !a.grant.Has(addonapi.CapDial) {
		return
	}
	if d, ok := s.Device.(DialAdvertiser); ok {
		d.WithdrawDial(a.grant.ID)
	}
}
