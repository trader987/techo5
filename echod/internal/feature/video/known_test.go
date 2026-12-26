//go:build !dot && !panel

package video

import (
	"testing"
	"time"
)

// What a playlist says comes out as what probing YouTube's playlists finds (the real probes' words, of a
// 720x720 picture at 25 frames a second and its sound of its own).
func TestKnownIsWhatTheProbeFinds(t *testing.T) {
	probed, err := ParseProbe(`Input #0, hls, from 'https://manifest.googlevideo.com/x':
  Duration: 00:02:52.64, start: 0.040000, bitrate: 1 kb/s
  Program 0 
  Stream #0:0[0x0]: Video: h264 (Main) ([27][0][0][0] / 0x001B), yuv420p(tv, bt709), 720x720 [SAR 1:1 DAR 1:1], 25 fps, 25 tbr, 90k tbn, start 0.040000
`)
	if err != nil {
		t.Fatal(err)
	}
	probed.AudioIndex, probed.AudioCodec, probed.AudioInput = 0, "aac", 1
	k := Known{Codec: "h264", Profile: "Main", Width: 720, Height: 720, FPS: 25, Duration: 172640 * time.Millisecond, AudioCodec: "aac"}
	got, err := k.Info(true)
	if err != nil {
		t.Fatal(err)
	}
	if got != probed {
		t.Errorf("known  %+v\nprobed %+v", got, probed)
	}

	// The sound in the picture's own input; a live stream says no length.
	got, err = Known{Codec: "h264", Width: 1280, Height: 720, FPS: 30, AudioCodec: "aac"}.Info(false)
	if err != nil || got.AudioIndex != 0 || got.AudioInput != 0 || got.Duration != 0 || got.Width != 1280 {
		t.Errorf("%+v %v", got, err)
	}
}

// What the device would refuse, it refuses from the playlist's word too; and words that are not a
// codec's are not read as one.
func TestKnownIsCheckedAsAProbeIs(t *testing.T) {
	for _, k := range []Known{
		{Codec: "vp9", Width: 1280, Height: 720, FPS: 30},
		{Codec: "h264), yuv420p, 2x2 (", Width: 640, Height: 360, FPS: 30},
		{Codec: "h264", Width: 0, Height: 360, FPS: 30},
	} {
		if _, err := k.Info(false); err == nil {
			t.Errorf("%+v taken", k)
		}
	}
	if _, err := (Known{Codec: "h264", Width: 640, Height: 360, FPS: 30}).Info(true); err == nil {
		t.Error("a sound of its own with no sound said taken")
	}
}
