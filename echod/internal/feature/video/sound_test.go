//go:build !dot && !panel

package video

import (
	"strings"
	"testing"
	"time"
)

// The sound alone is decoded from where it starts, plain (not evened out as a film's), at the music
// player's rate, with the network's own options.
func TestSoundArgs(t *testing.T) {
	got := strings.Join(SoundArgs("https://rr1.example/videoplayback?itag=140", "/ca.pem", false, "", 95500*time.Millisecond), " ")
	for _, want := range []string{"-ss 95.500 -i https://rr1.example/videoplayback?itag=140", "-map 0:a:0", "-af aresample=48000",
		"-ac 2 -ar 48000 -f s16le pipe:1", "-ca_file /ca.pem", "-reconnect 1"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %s", want, got)
		}
	}
	if strings.Contains(got, "acompressor") {
		t.Errorf("music evened out: %s", got)
	}
	if got := strings.Join(SoundArgs("http://x/a.m4a", "", false, "", 0), " "); strings.Contains(got, "-ss") {
		t.Errorf("a start of nothing: %s", got)
	}
}
