//go:build !dot && !spot && !panel

package camera

import "testing"

// A frame as MIPI packs it comes out in the Show 5's packing with the same pixels, less the columns
// dropped at the start of each line, whatever the line's padding holds.
func TestRepackCAMSSKeepsThePixels(t *testing.T) {
	const srcW, w, h, line = 24, 16, 3, 32 // 24 pixels are 30 bytes, padded to 32
	px := func(x, y int) uint16 { return uint16((x*37 + y*101 + 5) % 1024) }
	raw := make([]byte, line*h)
	for i := range raw {
		raw[i] = 0xa5 // the padding is never read as a pixel
	}
	for y := 0; y < h; y++ {
		for x := 0; x < srcW; x += 4 {
			g := raw[y*line+x/4*5:]
			var lo byte
			for k := 0; k < 4; k++ {
				v := px(x+k, y)
				g[k] = byte(v >> 2)
				lo |= byte(v&3) << (2 * k)
			}
			g[4] = lo
		}
	}
	for skip := 0; skip < 4; skip++ {
		out := make([]byte, w*10/8*h)
		repackCAMSS(raw, out, line, skip, w, h)
		got := make([]uint16, w)
		for y := 0; y < h; y++ {
			unpackLine(out[y*w*10/8:(y+1)*w*10/8], got)
			for x := range got {
				if want := px(x+skip, y); got[x] != want {
					t.Fatalf("skip %d: pixel (%d,%d) = %d, want %d", skip, x, y, got[x], want)
				}
			}
		}
	}
}

// The ThinkSmart View's sensor: V4L2, blue first once a column is dropped, the live view half the
// frame, and a frame that fits inside what the sensor hands over.
func TestThinkSmartSensor(t *testing.T) {
	s := thinkSmartSensor
	if !s.v4l2 || !s.blueFirst {
		t.Errorf("%+v: V4L2 and BGGR", s)
	}
	if s.outW*2 != s.w || s.outH*2 != s.h || s.w%4 != 0 || s.w*10%8 != 0 {
		t.Errorf("%+v: a half-size live view, and whole groups of four pixels a line", s)
	}
	c := thinkSmartCAMSS
	if c.skip%2 != 1 || s.w+c.skip > int(c.w) || s.h != int(c.h) || (s.w/4+1)*5+5 > c.line {
		t.Errorf("%+v: an odd number of columns dropped, inside the sensor's %dx%d and its %d-byte line", s, c.w, c.h, c.line)
	}
	if s.maxShut > s.frameLines || s.blackCap < 2*s.pedestal {
		t.Errorf("%+v: the shutter stays in a frame, and black covers the pedestal", s)
	}
}

// The Smart Display 8's sensor: V4L2, blue first, flipped vertically by the driver and not
// horizontally (the room the right way round, not as a mirror shows it), the live view half the
// frame, and the whole frame the sensor hands over in its padded line, no column dropped.
func TestAmberSensor(t *testing.T) {
	s, c := amberSensor, amberCAMSS
	if !s.v4l2 || !s.blueFirst || !c.vflip || c.hflip || c.skip != 0 {
		t.Errorf("%+v %+v: V4L2, BGGR, the driver's vertical flip only, every column", s, c)
	}
	if s.outW*2 != s.w || s.outH*2 != s.h || s.w%4 != 0 || s.w != int(c.w) || s.h != int(c.h) || s.w*10/8 > c.line || c.line%8 != 0 {
		t.Errorf("%+v %+v: a half-size live view, the whole frame, whole groups of four in a padded line", s, c)
	}
	if s.maxShut > s.frameLines || s.blackCap < 2*s.pedestal || s.frameLines+8 != int(c.h)+int(c.vblank) {
		t.Errorf("%+v: the shutter stays in the stretched frame, and black covers the pedestal", s)
	}
	if c.gain(64) != 8 || c.gain(0) != 1 || c.gain(1<<20) != 32 {
		t.Errorf("gain: 64 is the default 8, clamped to 1..32")
	}
}

// With no column dropped every pixel comes out, the last group of a line included, in a line with
// no more than its pixels and a little padding (the Smart Display 8's 1296 pixels in 1624 bytes).
func TestRepackCAMSSWholeLine(t *testing.T) {
	const w, h, line = 16, 3, 24 // 16 pixels are 20 bytes, padded to 24
	raw := make([]byte, line*h)
	for i := range raw {
		raw[i] = byte(i*131 + i/7)
	}
	out := make([]byte, w*10/8*h)
	repackCAMSS(raw, out, line, 0, w, h)
	got := make([]uint16, w)
	for y := 0; y < h; y++ {
		unpackLine(out[y*w*10/8:(y+1)*w*10/8], got)
		for x := range got {
			g := raw[y*line+x/4*5:]
			if want := uint16(g[x%4])<<2 | uint16(g[4]>>(2*(x%4))&3); got[x] != want {
				t.Fatalf("pixel (%d,%d) = %d, want %d", x, y, got[x], want)
			}
		}
	}
	// A frame with no byte to spare after the last line.
	repackCAMSS(raw[:line*(h-1)+w*10/8], out, line, 0, w, h)
}

func BenchmarkRepackCAMSSWhole(b *testing.B) {
	const w, h, line = 1296, 972, 1624
	raw := make([]byte, line*h)
	out := make([]byte, w*10/8*h)
	for b.Loop() {
		repackCAMSS(raw, out, line, 0, w, h)
	}
}
