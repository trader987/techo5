//go:build !dot && !spot && !panel

package mic

import "github.com/HuskerMinion/techo5/echod/internal/layout"

// The Lenovo Smart Display 8 has two digital microphones on the codec's decimators, recorded through
// the Qualcomm audio DSP from the tertiary MI2S, as on the ThinkSmart View, but under the vendor 4.9
// kernel's control names: DEC1/DEC2 MUX pick the microphones (item 4 is DMIC1, 5 is DMIC2), DEC1/DEC2
// Volume 108 is +24 dB (Lenovo's mixer_paths.xml as the Smart Display's kiosk image carries it), and
// "MI2S_TX Channels" item 1 is two, and so is "TERT_MI2S_TX Channels" item 1: the back end's own
// count, which Lenovo's mixer_paths.xml leaves unset and which, left at one, gives the same microphone
// in both channels (measured 2026-12-20: every sample of L equal to R; with it set, 1%). They are read through MultiMedia2 (hw:0,1), leaving MultiMedia1 to
// the speaker, two channels of S16_LE at 48 kHz brought down to 16.
//
// Recorded on the unit 2026-12-20 through MultiMedia1: speech and claps to about -22 dBFS over a
// -59 dBFS room. With
// the switch on the device at "cut" (privacy) the capture is digital silence.
//
// The amplifier's feedback reaches QUAT_MI2S_TX while it plays (silent otherwise), which could become
// a hardware echo reference; until that is measured, the reference is the software one (lib/echoref).
var amberKernel = athenaKernel{
	micDevice:   1,
	micChannels: 2,
	micBits:     16,
	micFull:     1 << 15,
	refDevice:   -1,
	controls: []athenaControl{
		{"MultiMedia2 Mixer TERT_MI2S_TX", 1},
		{"DEC1 MUX", 4},
		{"DEC2 MUX", 5},
		{"DEC1 Volume", 108},
		{"DEC2 Volume", 108},
		{"MI2S_TX Channels", 1},
		{"TERT_MI2S_TX Channels", 1},
	},
	softRef:    true,
	micRates:   []int{48000},
	micPeriods: 8,
}

func init() {
	if layout.Amber49() {
		boardKernel = &amberKernel
	}
}
