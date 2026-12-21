//go:build !dot && !spot && !panel

package speaker

import "testing"

// The Smart Display's curve is quieter only at the bottom: it rises every step and joins the common
// curve at step 10.
func TestAmberSpeakerCurve(t *testing.T) {
	c := amberSpeakerCurve
	if c[0] > mute || c[1] != -60 {
		t.Errorf("bottom = %v, %v", c[0], c[1])
	}
	for i := 2; i <= VolumeSteps; i++ {
		if c[i] <= c[i-1] {
			t.Errorf("step %d = %v, not above step %d = %v", i, c[i], i-1, c[i-1])
		}
	}
	common := volumeCurves[OutputHeadphone]
	for i := 10; i <= VolumeSteps; i++ {
		if c[i] != common[i] {
			t.Errorf("step %d = %v, common curve %v", i, c[i], common[i])
		}
	}
}
