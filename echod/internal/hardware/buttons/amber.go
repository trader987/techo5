//go:build !dot && !spot && !panel

package buttons

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/layout"
)

// The Lenovo Smart Display 8's controls, as its vendor kernel leaves them (read off a unit 2026-12-20;
// the GPIO names are the ones Lenovo's OEM app opens: VolumeUpGpio, VolumeDownGpio, MicGpio):
//
//   - Vol+ is TLMM GPIO 85, pulled up: 0 while the key is down, 1 otherwise (it read 1 with nothing
//     pressed, 2026-12-20).
//   - Vol- is the PMIC's RESIN line, exported as GPIO 1019 (qpnp-gpiochip-pon), 1 while down. The
//     qpnp_pon input device reports only the power key.
//   - The microphone switch is GPIO 86: 1 with the microphones cut, 0 with them on (privacy reads it).
//     Each move is reported as a tap of the mute button, as on the ThinkSmart and the Smart Clock.
//
// The kernel has no gpio-keys, so they are polled, as the Smart Clock's are.
const (
	amberVolUpGPIO   = 85
	amberVolDownGPIO = 1019
	amberMicGPIO     = 86
	amberPoll        = 40 * time.Millisecond
)

func init() {
	if layout.Amber49() {
		// The codes table (codes_cronos.go) still names all three, which is what Has answers from;
		// no input device here reports them.
		boardPoll = pollAmber
	}
}

// pollAmber reads the Smart Display's controls until ctx ends.
func pollAmber(ctx context.Context, c *Controller) error {
	read := func() (up, down, mic bool, err error) {
		released, err := layout.AmberGPIO(amberVolUpGPIO)
		if err != nil {
			return false, false, false, fmt.Errorf("vol+: %w", err)
		}
		up = !released
		if down, err = layout.AmberGPIO(amberVolDownGPIO); err != nil {
			return false, false, false, fmt.Errorf("vol-: %w", err)
		}
		muted, err := layout.AmberGPIO(amberMicGPIO)
		if err != nil {
			return false, false, false, fmt.Errorf("mic switch: %w", err)
		}
		return up, down, !muted, nil
	}
	up, down, mic, err := read()
	if err != nil {
		return fmt.Errorf("buttons: amber: %w", err)
	}
	slog.Info("amber buttons polled", "vol_up_down", up, "vol_down_down", down, "mic_on", mic)

	var upHeld, downHeld *held
	defer func() {
		if upHeld != nil {
			c.abandon(VolumeUp, upHeld)
		}
		if downHeld != nil {
			c.abandon(VolumeDown, downHeld)
		}
	}()
	// A key already down at start is left until it comes up: its press was before this reader.
	wasUp, wasDown, wasMic := up, down, mic
	t := time.NewTicker(amberPoll)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
		up, down, mic, err := read()
		if err != nil {
			return fmt.Errorf("buttons: amber: %w", err)
		}
		switch {
		case up && !wasUp:
			upHeld = c.pressed(VolumeUp)
		case !up && wasUp && upHeld != nil:
			c.released(VolumeUp, upHeld)
			upHeld = nil
		}
		switch {
		case down && !wasDown:
			downHeld = c.pressed(VolumeDown)
		case !down && wasDown && downHeld != nil:
			c.released(VolumeDown, downHeld)
			downHeld = nil
		}
		if mic != wasMic {
			slog.Info("microphone switch moved", "on", mic)
			c.emit(Mute, Tap)
		}
		wasUp, wasDown, wasMic = up, down, mic
	}
}
