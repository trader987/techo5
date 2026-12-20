//go:build !dot && !spot && !panel

package speaker

import "github.com/HuskerMinion/techo5/echod/internal/layout"

// The Lenovo Smart Display 8 (APQ8053 on Lenovo's vendor 4.9 kernel) plays through the Qualcomm audio
// DSP: MultiMedia1 (hw:0,0) reaches the TI TAS5825M on the quaternary MI2S through a mixer route, off
// until it is set (Android Things' audio_mapping.xml puts the speaker on QUAT_MI2S_RX; the device
// tree's qcom,msm-ext-pa, which says "primary", does not). With the route off the front end has no
// back end and does not open ("no backend DAIs enabled"), so it is the openSequence too.
//
// Nothing in the kernel drives the amplifier: the store's /init raises its enable line (GPIO 68) and
// plays Lenovo's register table into it over I2C while I2S runs, as Lenovo's OEM app did, before the
// daemon starts. It keeps playing across streams stopping and starting after that (checked on the
// unit 2026-12-20). The table carries Lenovo's tuning and its own level, so there is no driver tuning
// and no hardware volume: the curve is applied in software, up to the card's full scale. The table
// leaves the amplifier's own volume at 0 dB (0x3d, 0x3e = 0x30) and its DSP carries Lenovo's limiter,
// so full scale is the loudest Android played; 10 dB under it, as on the Smart Clock, was too quiet
// at three quarters (2026-12-20).
//
// The card is sent 16 bits at 48 kHz, which played cleanly. The vendor kernel's front end refuses a
// period under 1024 frames (256 to 768 fail to open; 1024, 1536 and 2048 play, measured 2026-12-20),
// where the ThinkSmart View's mainline one takes 480: asked for 960, the ring stalled and every write
// timed out. Periods are rounded up to 1024, as on the Smart Clock.
var amberRoutes = []kctl{
	{name: "QUAT_MI2S_RX Audio Mixer MultiMedia1", level: 1},
}

const amberTrimDB = 0.0

// onAmber picks the Smart Display's value over any other.
func onAmber[T any](amber, other T) T {
	if layout.Amber49() {
		return amber
	}
	return other
}

func init() {
	if layout.Amber49() {
		DriverTuning = false
		periodStep = 1024
		// The q6 driver takes one of its DSP buffers for every write, so the loop's 768-frame periods
		// would use up the ring's four before it is full and starts: gathered into whole ones.
		wholePeriods = true
	}
}
