//go:build !dot && !spot

package lenscover

import "github.com/HuskerMinion/techo5/echod/internal/layout"

// The Lenovo Smart Display 8 has a slider over its camera too, but its stock 4.9 kernel puts no gpio-keys in
// front of it: GPIO 87 (Lenovo's OEM app names it CameraGpio) reads 1 with the slider open and 0 with
// it across the lens (moved by hand on a unit, 2026-12-20). It is read from the pin, as its volume
// buttons and its microphone switch are (coverPin).
const amberCoverGPIO = 87

// amberPin reads the cover's pin, true for open; tests stand in for sysfs.
var amberPin = func() (bool, error) { return layout.AmberGPIO(amberCoverGPIO) }

func init() {
	if layout.Amber49() {
		coverPin = amberCovered
	}
}

func amberCovered() (bool, error) {
	open, err := amberPin()
	return !open, err
}
