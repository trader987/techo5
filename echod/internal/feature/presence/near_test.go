//go:build !dot

package presence

import (
	"testing"
	"time"
)

// A proximity reading of nearOn is somebody near, and they stay near for hold after the last one:
// nothing else, the room's background (10 to 16 on the Smart Display), makes anybody near.
func TestAProximityReadingIsSomebodyNearForHold(t *testing.T) {
	f := Get()
	f.mu.Lock()
	f.present, f.lastSeen = false, time.Time{}
	f.mu.Unlock()
	t0 := time.Unix(1_800_000_000, 0)
	near := func() bool { f.mu.Lock(); defer f.mu.Unlock(); return f.present }

	f.nearStep(16, t0)
	if near() {
		t.Fatal("the background reading counted as somebody")
	}
	f.nearStep(900, t0.Add(time.Second))
	if !near() {
		t.Fatal("a hand's reading did not count as somebody")
	}
	f.nearStep(12, t0.Add(time.Second+hold-time.Second))
	if !near() {
		t.Fatal("somebody went before hold was out")
	}
	f.nearStep(12, t0.Add(2*time.Second+hold))
	if near() {
		t.Fatal("somebody still near after hold")
	}
}
