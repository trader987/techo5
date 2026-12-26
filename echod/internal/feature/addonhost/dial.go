package addonhost

import (
	"github.com/HuskerMinion/techo5/echod/internal/feature/addons/catalog"
	"github.com/HuskerMinion/techo5/echod/internal/feature/dlna"
)

// DIAL (dial1): the device answers the network's DIAL searches for an add-on that asked, as only the
// daemon listens on SSDP's port (dlna/dial.go). serve checked the port is one of the add-on's own.

func (d *device) AdvertiseDial(id string, port int, path, uuid string) error {
	dlna.AdvertiseDial(id, port, path, uuid)
	return nil
}

func (d *device) WithdrawDial(id string) { dlna.WithdrawDial(id) }

// tcpPorts is the TCP ports an add-on declared, those of a range included (a range of a few hundred
// at most, as the catalog allows).
func tcpPorts(ports []catalog.Port) []int {
	var out []int
	for _, p := range ports {
		if p.Proto != "tcp" {
			continue
		}
		if p.Port > 0 {
			out = append(out, p.Port)
		}
		for n := p.From; p.From > 0 && n <= p.To && n-p.From < 1024; n++ {
			out = append(out, n)
		}
	}
	return out
}
