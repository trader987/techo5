package media

import (
	"context"
	"io"
	"sync/atomic"
	"time"
)

// SoundDecoder decodes what the player cannot itself (AAC in MP4, HLS), or a track from a point part
// way in: the sound alone at url from from, as the speaker's samples (48 kHz 16-bit stereo). It is the
// video feature's ffmpeg, handed over by it (video.DecodeSound): this package cannot import it.
type SoundDecoder func(ctx context.Context, url string, from time.Duration) (io.ReadCloser, error)

var soundDecoder atomic.Pointer[SoundDecoder]

// SetSoundDecoder hands the player the decoder; a device with none (no video feature) leaves what it
// cannot decode as it was, and a track started part way in plays from its start.
func SetSoundDecoder(f SoundDecoder) { soundDecoder.Store(&f) }

// decoderFor is the decoder to play t through, nil when the player decodes it itself: only a track an
// add-on started (guarded), whose format the player does not know (failed with unplayable) or that
// starts part way in.
func decoderFor(t *track, err error) SoundDecoder {
	if !t.guarded || (t.start <= 0 && !IsUnplayable(err)) {
		return nil
	}
	if f := soundDecoder.Load(); f != nil {
		return *f
	}
	return nil
}
