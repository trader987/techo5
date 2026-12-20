//go:build !dot && !spot && !panel

package privacy

import (
	"errors"
	"fmt"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/layout"
)

// The Lenovo Smart Display 8 cuts its microphones with a slide switch, which software cannot move.
// GPIO 86 reads where it is (Lenovo's OEM app names it MicGpio): 1 with the microphones cut, 0 with
// them on; the capture reads digital silence while it is 1 (measured on a unit 2026-12-20). buttons
// reports each move as a tap of the mute button.
const amberMicGPIO = 86

type amberMute struct{}

func (amberMute) Get() (bool, error) {
	muted, err := layout.AmberGPIO(amberMicGPIO)
	if err != nil {
		return false, fmt.Errorf("privacy: %w", err)
	}
	return muted, nil
}

func (amberMute) HardwareActs(bool) bool { return true }

func (amberMute) Lag() time.Duration { return 0 }

func (m amberMute) Set(muted bool) error {
	is, err := m.Get()
	if err != nil {
		return err
	}
	if is == muted {
		return nil
	}
	if !muted {
		return ErrButtonOnly
	}
	return errors.New("privacy: the microphones are muted with the switch on the device")
}

func (m amberMute) Toggle() (bool, error) {
	is, err := m.Get()
	if err != nil {
		return false, err
	}
	return !is, m.Set(!is)
}

func init() {
	if layout.Amber49() {
		boardMute = amberMute{}
	}
}
