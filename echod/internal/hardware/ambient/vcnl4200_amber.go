//go:build !dot

package ambient

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/lib/i2c"
)

// The Lenovo Smart Display 8 has the ThinkSmart's VCNL4200, at 0x51 on I2C2, but its Android Things
// kernel has no driver for it: Lenovo's OEM app read it from user space, and so does this, through
// /dev/i2c-2 (found 2026-12-20; the part id reads 0x1058). Its registers are 16 bits wide and only
// read back within one transaction, so it is read with SMBus word transfers.
//
// The settings are the kernel vcnl4000 driver's, which the ThinkSmart reads through: the light half
// on with a 50 ms integration, 0.024 lux a count, so a reading here is what the ThinkSmart's would be.
const (
	amberALSBus  = 2
	amberALSAddr = 0x51

	vcnlALSConf = 0x00 // low byte: integration (bits 7..6), ..., shutdown (bit 0); high byte reserved
	vcnlALSData = 0x09
	vcnlID      = 0x0E // 0x1058: slave address option 1, part 0x58

	vcnlOn50ms  = 0x0100 // reserved byte left at its default, 50 ms, on
	vcnlOff     = 0x0101
	vcnlIDPart  = 0x58
	vcnlLuxStep = 0.024
)

type amberVCNL struct{ bus *i2c.Bus }

func openAmberVCNL() (*amberVCNL, error) {
	bus, err := i2c.Open(amberALSBus, amberALSAddr, false)
	if err != nil {
		return nil, err
	}
	fail := func(what string, err error) (*amberVCNL, error) {
		bus.Close()
		return nil, fmt.Errorf("vcnl4200: %s: %w", what, err)
	}
	id, err := bus.ReadWord(vcnlID)
	if err != nil {
		return fail("reading the part id", err)
	}
	if id&0xFF != vcnlIDPart {
		bus.Close()
		return nil, fmt.Errorf("vcnl4200: part id %#04x is not a VCNL4200", id)
	}
	if err := bus.WriteWord(vcnlALSConf, vcnlOn50ms); err != nil {
		return fail("switching it on", err)
	}
	time.Sleep(100 * time.Millisecond) // the first 50 ms reading, with room to spare
	return &amberVCNL{bus: bus}, nil
}

func vcnlLux(n uint16) float64 { return float64(n) * vcnlLuxStep }

func (v *amberVCNL) sample() (float64, bool, error) {
	n, err := v.bus.ReadWord(vcnlALSData)
	if err != nil {
		return 0, false, err
	}
	return vcnlLux(n), true, nil
}

func (v *amberVCNL) close() error {
	_ = v.bus.WriteWord(vcnlALSConf, vcnlOff)
	return v.bus.Close()
}

// startAmberVCNL4200 opens the Smart Display's sensor.
func (s *Sensor) startAmberVCNL4200() error {
	v, err := openAmberVCNL()
	if err != nil {
		return fmt.Errorf("ambient: %w", err)
	}
	s.mu.Lock()
	s.poll = v
	s.mu.Unlock()
	lux, _, _ := v.sample()
	slog.Info("light sensor on", "device", fmt.Sprintf("/dev/i2c-%d 0x%02x", amberALSBus, amberALSAddr), "period", period, "lux", lux)
	return nil
}
