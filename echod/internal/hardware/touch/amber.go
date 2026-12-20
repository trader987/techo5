//go:build !dot && !spot && !panel

package touch

import "github.com/HuskerMinion/techo5/echod/internal/layout"

// The Lenovo Smart Display 8's touch controller is Himax's vendor driver ("himax-touchscreen", I2C
// 3-0048), reporting the 800 by 1280 portrait panel's axes (0 to 800 across, 0 to 1280 down), the
// ThinkSmart View's arrangement; toFrame turns it a quarter, and over, as the screen is.
func init() {
	if layout.Amber49() {
		deviceName = "himax-touchscreen"
		// The screen is turned over on this board (screen/amber.go), and the touch with it.
		turnedOver = true
	}
}
