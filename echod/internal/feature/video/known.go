//go:build !dot && !panel

package video

import (
	"fmt"
	"strconv"
	"strings"
)

// Info is what probing would have found for k: the probe's own words for it put together and read as
// a probe's are (ParseProbe), so every check a probed video goes through (codec, size, what the device
// decodes in time, the sound) is made of it the same way. withSound is whether the sound has an address
// of its own (Request.AudioURL), the second input.
func (k Known) Info(withSound bool) (Info, error) {
	for _, s := range []string{k.Codec, k.Profile, k.AudioCodec} {
		if strings.ContainsAny(s, "(),:\n[]") {
			return Info{}, fmt.Errorf("%q is not a codec's name", s)
		}
	}
	if k.Width <= 0 || k.Height <= 0 || k.FPS <= 0 {
		return Info{}, fmt.Errorf("a picture of %dx%d at %v frames a second", k.Width, k.Height, k.FPS)
	}
	var b strings.Builder
	b.WriteString("Input #0, hls, from 'known':\n")
	if k.Duration > 0 {
		d := k.Duration.Seconds()
		h, m := int(d)/3600, int(d)/60%60
		fmt.Fprintf(&b, "  Duration: %02d:%02d:%05.2f, start: 0.000000, bitrate: N/A\n", h, m, d-float64(h*3600+m*60))
	} else {
		b.WriteString("  Duration: N/A, start: 0.000000, bitrate: N/A\n")
	}
	codec := k.Codec
	if k.Profile != "" {
		codec += " (" + k.Profile + ")"
	}
	fps := strconv.FormatFloat(k.FPS, 'f', -1, 64)
	fmt.Fprintf(&b, "  Stream #0:0: Video: %s, yuv420p(tv, bt709), %dx%d [SAR 1:1 DAR %d:%d], %s fps, %s tbr, 90k tbn\n",
		codec, k.Width, k.Height, k.Width, k.Height, fps, fps)
	sound := ""
	if k.AudioCodec != "" {
		sound = "Audio: " + k.AudioCodec + ", 44100 Hz, stereo, fltp"
		if !withSound {
			b.WriteString("  Stream #0:1: " + sound + "\n")
		}
	}
	info, err := ParseProbe(b.String())
	if err != nil || !withSound {
		return info, err
	}
	if sound == "" {
		return info, fmt.Errorf("no sound said for the sound's own address")
	}
	s, _ := ParseProbe("Input #0, hls, from 'known':\n  Stream #0:0: " + sound + "\n")
	if s.AudioIndex < 0 {
		return info, fmt.Errorf("its sound is %s, which this device does not decode", k.AudioCodec)
	}
	info.AudioIndex, info.AudioCodec, info.AudioInput = s.AudioIndex, s.AudioCodec, 1
	return info, nil
}
