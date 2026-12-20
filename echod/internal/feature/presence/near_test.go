//go:build !dot

package presence

import (
	"os"
	"path/filepath"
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

// The mainline kernel's VCNL4200: found by its IIO name, set to 4.9's pulse and LED, read as a decimal.
func TestIIONear(t *testing.T) {
	root := t.TempDir()
	other := filepath.Join(root, "iio:device0")
	dev := filepath.Join(root, "iio:device2")
	for _, d := range []string{other, dev} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(p, v string) {
		if err := os.WriteFile(p, []byte(v), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(other, "name"), "bma253\n")
	write(filepath.Join(dev, "name"), "vcnl4000\n")
	write(filepath.Join(dev, "in_proximity_raw"), "412.000000000\n")
	write(filepath.Join(dev, "in_proximity_integration_time"), "0.000096\n")
	write(filepath.Join(dev, "in_proximity_calibbias"), "0.120000\n")
	defer func(r string) { iioRoot = r }(iioRoot)
	iioRoot = root
	s, err := openIIONear()
	if err != nil {
		t.Fatal(err)
	}
	if n, err := s.read(); err != nil || n != 412 {
		t.Fatalf("read = %d, %v; want 412", n, err)
	}
	for _, kv := range iioNearSettings {
		if b, _ := os.ReadFile(filepath.Join(dev, kv[0])); string(b) != kv[1] {
			t.Errorf("%s = %q, want %q", kv[0], b, kv[1])
		}
	}
}
