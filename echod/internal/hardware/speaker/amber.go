//go:build !dot && !spot && !panel

package speaker

import (
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/layout"
)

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
// boardOutputLate is, on the Smart Display 8's mainline kernel, what the sound goes through after the
// card's ring that the card's delay does not count: the Qualcomm audio DSP's buffers (q6asm, q6adm, the
// AFE) and the TAS5825M's own processing. The software echo reference is stamped that much later.
// Measured 2026-12-25 with pink noise from the speaker: the microphones heard it 979 samples at 16 kHz
// (61 ms) after the reference, which is read Lead (5 ms) early on purpose, so 56 ms the delay readings
// did not see. Without it the echo sat at the far end of the canceller's 64 ms of taps, and it took
// 0 to 5 dB off a reply.
var boardOutputLate = func() time.Duration {
	if layout.AmberMainline() {
		return 56 * time.Millisecond
	}
	return 0
}()

func onAmber[T any](amber, other T) T {
	if layout.Amber49() {
		return amber
	}
	return other
}

// amberSpeakerCurve is the speaker's volume curve on the Smart Display, on either kernel. Nothing
// in hardware turns it down (the table leaves the amplifier at 0 dB, and on mainline the driver's
// volume is not written), so the curve is the whole range, and the common one's first step, -45 dB,
// was too loud for a quiet room at night (2026-12-21). The bottom nine steps go down to -60 dB
// instead, evenly, and from step 10 the curve is the common one.
var amberSpeakerCurve = [VolumeSteps + 1]float64{
	-90, -60, -56.8, -53.7, -50.5, -47.3, -44.2, -41, -37.8, -34.7,
	-31.5, -30, -28.5, -27, -25.5, -24, -22.8, -21.6, -20.4, -19.2,
	-18, -16.8, -15.6, -14.4, -13.2, -12, -10.8, -9.6, -8.4, -7.2, -6,
}

func init() {
	if layout.Amber() {
		volumeCurves[OutputSpeaker] = amberSpeakerCurve
	}
	if layout.Amber49() {
		DriverTuning = false
		periodStep = 1024
		// The q6 driver takes one of its DSP buffers for every write, so the loop's 768-frame periods
		// would use up the ring's four before it is full and starts: gathered into whole ones.
		wholePeriods = true
	}
}
