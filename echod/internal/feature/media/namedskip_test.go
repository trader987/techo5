package media

import (
	"sync"
	"testing"

	"github.com/HuskerMinion/techo5/echod/internal/hardware/speaker"
)

// skipperFake takes the skips of the one title it is given.
type skipperFake struct {
	mine *Title
	mu   sync.Mutex
	got  []Transport
}

func (f *skipperFake) Reaches(t *Title) bool { return t == f.mine }
func (f *skipperFake) Skip(t *Title, how Transport) {
	f.mu.Lock()
	f.got = append(f.got, how)
	f.mu.Unlock()
}

// A track whose program has a queue of its own takes next and previous: the screen offers them
// (SkipReaches) and they go to it, not to the device's stations. Another track's do not.
func TestANamedTracksSkipsGoToItsProgram(t *testing.T) {
	prev := namedSkipper.Load()
	t.Cleanup(func() { namedSkipper.Store(prev) })
	mine := &Title{Title: "Song"}
	f := &skipperFake{mine: mine}
	SetNamedSkipper(f)

	s := NewStream(speaker.NewDriver(speaker.New()), speaker.New(), func() {}, func(string) {})
	p := &Player{stream: s}
	s.start(&track{item: "http://192.0.2.1/song.m4a", title: mine, guarded: true})
	if !p.SkipReaches() {
		t.Error("the screen does not offer skips")
	}
	p.Transport(TransportNext)
	p.Transport(TransportPrevious)
	f.mu.Lock()
	got := append([]Transport(nil), f.got...)
	f.mu.Unlock()
	if len(got) != 2 || got[0] != TransportNext || got[1] != TransportPrevious {
		t.Errorf("skips %v", got)
	}

	s.start(&track{item: "http://192.0.2.1/other.mp3", title: &Title{Title: "Other"}, guarded: true})
	if p.SkipReaches() {
		t.Error("skips offered for a track nobody takes them for")
	}
}
