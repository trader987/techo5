//go:build !dot && !spot && !panel

package camera

import (
	"bytes"
	"math/rand/v2"
	"testing"
	"time"
)

// asThinkSmart makes the ThinkSmart View's sensor this test's, and puts the packing back after it.
func asThinkSmart(t *testing.T) {
	useSensor(t, thinkSmartSensor)
	m, r := mipiRaw, repackRaw
	t.Cleanup(func() { mipiRaw, repackRaw = m, r })
}

// Everything the cores make or measure of a frame is the same from the camera's own packing as from the frame
// packed again first, as it was before.
func TestMIPIFramesReadAsRepackedOnes(t *testing.T) {
	asThinkSmart(t)
	rnd := rand.New(rand.NewPCG(1, 2))
	raw := make([]byte, camssLine*camssH)
	for y := range camssH {
		for i := range camssLine {
			// A picture with shape, for the levels: brighter to the right and down, and noise.
			raw[y*camssLine+i] = uint8(20 + i*100/camssLine + y*60/camssH + rnd.IntN(40))
		}
	}
	type result struct {
		tone             tone
		meter            float64
		luma, nv12, yuyv []byte
		full, half       []byte
	}
	of := func(raw []byte) (r result) {
		frame := func() *Frame { return &Frame{raw: raw, At: time.Now()} }
		r.tone, r.meter, r.luma = stats(raw), meter(raw), frame().Luma(64, 48)
		r.nv12, r.yuyv = make([]byte, 1280*960*3/2), make([]byte, sensorW*sensorH*2)
		if !frame().FullNV12(r.nv12, 1280, 1280*960, 8, 10, 1280, 960, 1280, 960) || !frame().FullYUYV(r.yuyv) {
			t.Fatal("not developed")
		}
		r.full, r.half = frame().Full().Pix, frame().Image().Pix
		return r
	}
	mipiRaw, repackRaw = false, nil
	want := of(repackMIPI(raw))
	mipiRaw, repackRaw = true, repackMIPI
	got := of(raw)
	if got.tone != want.tone || got.meter != want.meter {
		t.Errorf("measured %+v and %v, want %+v and %v", got.tone, got.meter, want.tone, want.meter)
	}
	for _, c := range []struct {
		name      string
		got, want []byte
	}{{"luma", got.luma, want.luma}, {"NV12", got.nv12, want.nv12}, {"YUYV", got.yuyv, want.yuyv}, {"full", got.full, want.full}, {"half", got.half, want.half}} {
		if len(c.want) == 0 || !bytes.Equal(c.got, c.want) {
			t.Errorf("%s: not the same picture", c.name)
		}
	}
	if want.tone.white <= want.tone.black || want.luma[0] == want.luma[len(want.luma)-1] {
		t.Error("the frame has nothing in it to measure: the test shows nothing")
	}
}

// Only a frame somebody develops on the cores is packed again, and once.
func TestMIPIFrameIsRepackedOnDemand(t *testing.T) {
	asThinkSmart(t)
	n := 0
	mipiRaw, repackRaw = true, func(raw []byte) []byte { n++; return repackMIPI(raw) }
	f := &Frame{raw: make([]byte, camssLine*camssH), At: time.Now()}
	stats(f.raw)
	meter(f.raw)
	f.Luma(64, 48)
	if f.Dims(); n != 0 {
		t.Errorf("packed again %d times to measure it", n)
	}
	f.Image()
	f.Full()
	f.FullYUYV(make([]byte, sensorW*sensorH*2))
	if n != 1 {
		t.Errorf("packed again %d times, want once", n)
	}
}

// What the cores spend on every measured frame, for the two packings.
func BenchmarkStatsMIPI(b *testing.B) {
	raw := make([]byte, camssLine*camssH)
	w, h, m := sensorW, sensorH, mipiRaw
	defer func() { sensorW, sensorH, mipiRaw = w, h, m }()
	sensorW, sensorH, mipiRaw = thinkSmartSensor.w, thinkSmartSensor.h, true
	for b.Loop() {
		stats(raw)
	}
}

// The constants the unpacked frames are read by are the View's own layout, and only the View hands them out.
func TestMIPILayoutIsTheViews(t *testing.T) {
	if camssLine != thinkSmartCAMSS.line || camssSkip != thinkSmartCAMSS.skip || camssH != int(thinkSmartCAMSS.h) {
		t.Errorf("line %d skip %d h %d, the View's spec is %+v", camssLine, camssSkip, camssH, thinkSmartCAMSS)
	}
	m := mipiRaw
	defer func() { mipiRaw = m }()
	raw := make([]byte, amberCAMSS.line*int(amberCAMSS.h))
	w, h := sensorW, sensorH
	defer func() { sensorW, sensorH = w, h }()
	sensorW, sensorH = amberSensor.w, amberSensor.h
	mipiRaw = false
	if out := camssRepacker(amberCAMSS)(raw); &out[0] == &raw[0] {
		t.Error("the Smart Display 8's frame was handed out as it came")
	}
	mipiRaw = true
	if out := camssRepacker(thinkSmartCAMSS)(raw); &out[0] != &raw[0] {
		t.Error("the View's frame was packed again")
	}
}
