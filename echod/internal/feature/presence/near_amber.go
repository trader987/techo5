//go:build !dot

package presence

import (
	"fmt"

	"github.com/HuskerMinion/techo5/echod/internal/layout"
	"github.com/HuskerMinion/techo5/echod/internal/lib/i2c"
)

// The Smart Display 8's VCNL4200 (hardware/ambient reads its light half, from the same /dev/i2c-2): the
// proximity half has registers of its own, so the two are run apart. PS_CONF1/2 switch it on with the
// longest pulse (9T) and 16-bit readings, the IR LED at its default 50 mA; PS_DATA is the reading.
const (
	amberNearBus  = 2
	amberNearAddr = 0x51

	vcnlPSConf = 0x03
	vcnlPSData = 0x08
	vcnlPSOn   = 0x080E // PS_HD (16 bits), PS_IT 9T, on
	vcnlPSOff  = 0x0001 // PS_SD, as the part starts
)

func init() {
	if layout.Amber49() {
		openNear = openAmberNear
	}
}

type amberNear struct{ bus *i2c.Bus }

func openAmberNear() (nearSensor, error) {
	bus, err := i2c.Open(amberNearBus, amberNearAddr, false)
	if err != nil {
		return nil, err
	}
	if err := bus.WriteWord(vcnlPSConf, vcnlPSOn); err != nil {
		bus.Close()
		return nil, fmt.Errorf("vcnl4200: switching the proximity half on: %w", err)
	}
	return amberNear{bus: bus}, nil
}

func (a amberNear) read() (int, error) {
	n, err := a.bus.ReadWord(vcnlPSData)
	return int(n), err
}

func (a amberNear) close() error {
	_ = a.bus.WriteWord(vcnlPSConf, vcnlPSOff)
	return a.bus.Close()
}
