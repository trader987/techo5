package media

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// decodeCall is what the stand-in decoder was asked.
type decodeCall struct {
	url  string
	from time.Duration
}

// fakeDecoder stands in for the video feature's ffmpeg: a second of silence for each call, recorded.
func fakeDecoder(t *testing.T) func() []decodeCall {
	t.Helper()
	var mu sync.Mutex
	var calls []decodeCall
	prev := soundDecoder.Load()
	SetSoundDecoder(func(_ context.Context, url string, from time.Duration) (io.ReadCloser, error) {
		mu.Lock()
		calls = append(calls, decodeCall{url, from})
		mu.Unlock()
		return io.NopCloser(bytes.NewReader(make([]byte, 48000*frame))), nil
	})
	t.Cleanup(func() { soundDecoder.Store(prev) })
	return func() []decodeCall {
		mu.Lock()
		defer mu.Unlock()
		return append([]decodeCall(nil), calls...)
	}
}

// aacServer answers with what the player does not decode itself, as YouTube's sound alone is: AAC in MP4.
func aacServer(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "audio/mp4")
		_, _ = w.Write(append([]byte("\x00\x00\x00\x18ftypdash"), make([]byte, 4096)...))
	}))
	t.Cleanup(srv.Close)
	// The guarded client refuses loopback, which the test server is on.
	prev := guardedClient
	guardedClient = streamClient
	t.Cleanup(func() { guardedClient = prev })
	return srv.URL + "/song.m4a"
}

// An add-on's track the player cannot decode itself goes through the sound decoder, and plays.
func TestAnAddonsAACPlaysThroughTheDecoder(t *testing.T) {
	calls := fakeDecoder(t)
	url := aacServer(t)
	s := liveStream(t)
	tr := s.playFrom(url, false, &Title{Title: "Song"}, true, 0)
	waitDone(t, tr)
	if tr.failed != nil {
		t.Errorf("failed: %v", tr.failed)
	}
	if got := calls(); len(got) != 1 || got[0].url != url || got[0].from != 0 {
		t.Errorf("decoder asked %+v", got)
	}
}

// One started part way in is decoded from there, and is heard from there.
func TestAnAddonsTrackStartsWhereItWasAsked(t *testing.T) {
	calls := fakeDecoder(t)
	url := aacServer(t)
	s := liveStream(t)
	title := &Title{Title: "Song"}
	tr := s.playFrom(url, false, title, true, 90*time.Second)
	if _, _, at, ok := s.Named(title); ok && at < 90*time.Second {
		t.Errorf("heard at %v, before where it starts", at)
	}
	waitDone(t, tr)
	if got := calls(); len(got) != 1 || got[0].from != 90*time.Second {
		t.Errorf("decoder asked %+v", got)
	}
}

// Home Assistant's own tracks never go through it: what the device cannot decode is the music
// library's (library.go), as it was.
func TestOnlyAddonsTracksGoThroughTheDecoder(t *testing.T) {
	calls := fakeDecoder(t)
	url := aacServer(t)
	s := liveStream(t)
	tr := s.play(url, false, nil, false)
	waitDone(t, tr)
	if !IsUnplayable(tr.failed) {
		t.Errorf("failed with %v, want unplayable", tr.failed)
	}
	if got := calls(); len(got) != 0 {
		t.Errorf("decoder asked %+v", got)
	}
}
