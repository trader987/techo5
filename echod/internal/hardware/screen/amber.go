//go:build !dot && !spot && !panel

package screen

import "github.com/HuskerMinion/techo5/echod/internal/layout"

// The Lenovo Smart Display 8's /dev/fb0 is the vendor kernel's MDSS framebuffer ("mdssfb_80000"):
// 800 by 1280, 32 bits, two pages (virtual 800 by 2560) that FBIOPAN_DISPLAY flips between, as on the
// Echo Shows. The panel goes dark when the last process closes the node, so the daemon keeps it open
// while it runs, which it does anyway. Its backlight is the Shows' own node, leds/lcd-backlight, 0 to
// 255 (the default here). Read off a unit 2026-12-20 (TECHO5 tests T1, T2 in the port's notes).
//
// The unblank is harmless on MDSS and makes sure the panel is on after a handoff (handoff.go), as it
// is for the ThinkSmart View's DRM fbdev.
func init() {
	if layout.Amber() {
		unblankOnOpen = true
		// The device stands landscape with its speaker grille on the left, as seen from the front; the
		// quarter turn alone put the picture upside down there (2026-12-20, first boot).
		turnedOver = true
	}
}
