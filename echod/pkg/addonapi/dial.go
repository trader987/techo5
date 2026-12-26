package addonapi

import "context"

// Add-on DIAL ("dial1"): phones on the network find the add-on as a TV their apps cast to. DIAL is
// how YouTube's app (and others) look for a screen on the network: a search over SSDP for the DIAL
// service, answered with the address of the screen's description. The device answers those searches
// for the add-on, as only the daemon listens for them (UDP 1900 is its own, for DLNA); the
// description, and the apps it lists, are the add-on's, served on a TCP port it declared.

// LevelDial1 is the catalog requires level for being found over DIAL (dial.advertise).
const LevelDial1 = "dial1"

// CapDial lets an add-on be found by phones on the network as a screen to cast to: dial.advertise and
// dial.withdraw. An ordinary line on the consent screen: what it serves is on the ports it declared.
const CapDial = "dial"

// DIAL's ops.
const (
	// OpDialAdvertise has the device answer DIAL searches with the add-on's description, until it
	// withdraws or stops.
	OpDialAdvertise = "dial.advertise"
	OpDialWithdraw  = "dial.withdraw"
)

// DialService is the service DIAL searches name (ST), and the device's answers carry.
const DialService = "urn:dial-multiscreen-org:service:dial:1"

// MaxDialPath is the longest path a description may be at.
const MaxDialPath = 200

// DialAdvertise is dial.advertise: the description is at http://<the device's address>:Port Path,
// Port a TCP port the add-on declared and Path starting with "/". UUID, when set, names the screen
// in the answers' USN (uuid:UUID::DialService), so a phone knows it again; else the device makes one
// from the add-on's id.
type DialAdvertise struct {
	Port int    `json:"port"`
	Path string `json:"path"`
	UUID string `json:"uuid,omitempty"`
}

// AdvertiseDial has the device answer DIAL searches with the add-on's description.
func (c *Client) AdvertiseDial(ctx context.Context, a DialAdvertise) error {
	return c.Call(ctx, OpDialAdvertise, a, nil)
}

// WithdrawDial stops it.
func (c *Client) WithdrawDial(ctx context.Context) error {
	return c.Call(ctx, OpDialWithdraw, None{}, nil)
}
