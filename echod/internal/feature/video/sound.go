//go:build !dot && !panel

package video

import (
	"context"
	"errors"
	"io"
	"strconv"
	"sync"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/feature/media"
)

// The music player decodes MP3, Ogg, FLAC and WAV itself; what else an add-on plays on it (AAC in MP4,
// as YouTube's sound alone is, or HLS), and any track an add-on starts part way in, is decoded by this
// package's ffmpeg instead: the same decoder a video's sound comes from, run as its own user behind the
// same fence, so what it reaches is what a video's address may (guard.go). media cannot import this
// package (it imports media), so it is handed the decoder.
func init() { media.SetSoundDecoder(DecodeSound) }

// DecodeSound is the sound alone of what is at url, from from on, as the music player's samples (48 kHz
// 16-bit stereo, little-endian) to read. Closing it stops the decoder; one that fails says why at the
// end of what it gave.
func DecodeSound(ctx context.Context, url string, from time.Duration) (io.ReadCloser, error) {
	proxy, err := netGuard(ctx)
	if err != nil {
		return nil, err
	}
	d, err := start(ctx, SoundArgs(url, caFileIf(), config.Get().Diag.InsecureTLS, proxy, from), false, true)
	if err != nil {
		return nil, err
	}
	return &soundOut{d: d}, nil
}

// SoundArgs runs the decoder for the sound alone: the first sound in the address, from from, as plain
// 48 kHz stereo on standard output. Music is not evened out as a film's sound is (soundFilter): it is
// played as it was made, as the music player plays everything else.
func SoundArgs(url, caFile string, insecure bool, proxy string, from time.Duration) []string {
	a := []string{"-hide_banner", "-nostdin", "-loglevel", "error"}
	a = append(a, netArgs(url, caFile, insecure, proxy)...)
	if from > 0 {
		// Before -i: the input is moved through (a Range request into an MP4, the right part of HLS).
		a = append(a, "-ss", strconv.FormatFloat(from.Seconds(), 'f', 3, 64))
	}
	return append(a, "-i", url, "-map", "0:a:0", "-vn", "-sn", "-dn",
		"-af", "aresample=48000", "-ac", strconv.Itoa(soundChannels), "-ar", strconv.Itoa(soundRate),
		"-f", "s16le", "pipe:1")
}

// soundOut is a running DecodeSound.
type soundOut struct {
	d    *decoder
	once sync.Once
}

func (s *soundOut) Read(p []byte) (int, error) {
	n, err := s.d.audio.Read(p)
	if errors.Is(err, io.EOF) {
		// The end of the sound, or of a decoder that failed: which, once it has gone.
		<-s.d.done
		if s.d.err != nil {
			return n, s.d.why()
		}
	}
	return n, err
}

func (s *soundOut) Close() error {
	s.once.Do(s.d.stop)
	return nil
}
