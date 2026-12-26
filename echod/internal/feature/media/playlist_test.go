package media

import (
	"bufio"
	"strings"
	"testing"
)

func TestPlaylistEntry(t *testing.T) {
	const base = "http://radio.example/listen/station.pls"
	for _, c := range []struct {
		name, body, ct, want string
	}{
		{"pls", "[playlist]\nNumberOfEntries=2\nFile1=https://a.example/live.mp3\nFile2=https://b.example/live.mp3\n", "audio/x-scpls", "https://a.example/live.mp3"},
		{"pls named as text", "\ufeff[Playlist]\r\nfile1 = http://a.example:8000/\r\n", "text/plain", "http://a.example:8000/"},
		{"pls without a type", "[playlist]\nTitle1=Station\nFile1=http://a.example/x\n", "", "http://a.example/x"},
		{"m3u", "#EXTM3U\n#EXTINF:-1,Station\nhttp://a.example/stream\n", "audio/x-mpegurl", "http://a.example/stream"},
		{"m3u relative", "#EXTM3U\nlive.mp3\n", "audio/x-mpegurl", "http://radio.example/listen/live.mp3"},
		{"bare m3u", "http://a.example/stream\r\n", "audio/mpegurl", "http://a.example/stream"},
		{"hls", "#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-TARGETDURATION:10\nseg1.ts\n", "application/vnd.apple.mpegurl", ""},
		{"no stream in it", "[playlist]\nNumberOfEntries=0\n", "audio/x-scpls", ""},
		{"not http", "#EXTM3U\nfile:///etc/passwd\nrtsp://a.example/x\n", "audio/x-mpegurl", ""},
		{"a web page", "<!DOCTYPE html><html>http://a.example/</html>", "text/html", ""},
		{"an address sent as audio", "http://a.example/stream\n", "audio/mpeg", ""},
		{"mp3", "ID3\x03\x00\x00\x00\x00\x00\x00", "audio/mpeg", ""},
	} {
		got, ok := playlistEntry(bufio.NewReader(strings.NewReader(c.body)), c.ct, base)
		if got != c.want || ok != (c.want != "") {
			t.Errorf("%s: %q %v, want %q", c.name, got, ok, c.want)
		}
	}
}

// Audio is looked at no further than a glance: a station's first bytes are not held up for 16 KiB.
func TestAudioIsNotReadAheadForAPlaylist(t *testing.T) {
	r := &countingReader{r: strings.NewReader(strings.Repeat("\xff\xfb\x90\x00", 10000))}
	if _, ok := playlistEntry(bufio.NewReaderSize(r, 64), "audio/mpeg", "http://a.example/"); ok {
		t.Fatal("MP3 was taken for a playlist")
	}
	if r.n > 64 {
		t.Errorf("%d bytes were read to tell audio from a playlist", r.n)
	}
}

type countingReader struct {
	r interface{ Read([]byte) (int, error) }
	n int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += n
	return n, err
}
