package dlna

import (
	"context"
	"crypto/sha1"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/ipv4"
)

// DIAL for add-ons: phones find a screen to cast to by searching the network for the DIAL service
// over SSDP, and the screen answers with where its description is. Only the daemon may listen on
// SSDP's port, so it answers for the add-ons that asked (dial.advertise), each with its own
// description on a TCP port of its own. It is not the renderer's: it runs while an add-on asks for
// it, whether or not DLNA is on, on a socket of its own beside the renderer's (both take the group's
// searches).

// DialService is the service DIAL searches name.
const DialService = "urn:dial-multiscreen-org:service:dial:1"

// dialScreen is one add-on's screen: its description at http://<device>:port path, and the UUID its
// answers name it by.
type dialScreen struct {
	port       int
	path, uuid string
}

var dial struct {
	mu      sync.Mutex
	screens map[string]dialScreen // by add-on id
	stop    context.CancelFunc    // the responder running, while any screen is
}

// AdvertiseDial answers DIAL searches for add-on id with its description at port and path, until
// WithdrawDial. uuid empty is one made from the device and the add-on, the same each time.
func AdvertiseDial(id string, port int, path, uuid string) {
	if uuid == "" {
		uuid = dialUUID(udn() + "/" + id)
	}
	dial.mu.Lock()
	defer dial.mu.Unlock()
	if dial.screens == nil {
		dial.screens = map[string]dialScreen{}
	}
	dial.screens[id] = dialScreen{port: port, path: path, uuid: uuid}
	if dial.stop == nil {
		ctx, cancel := context.WithCancel(context.Background())
		dial.stop = cancel
		go dialRespond(ctx)
	}
	slog.Info("dlna: answering DIAL searches for an add-on", "addon", id, "port", port)
}

// WithdrawDial stops answering for add-on id; with no add-on left the responder stops.
func WithdrawDial(id string) {
	dial.mu.Lock()
	defer dial.mu.Unlock()
	if _, ok := dial.screens[id]; !ok {
		return
	}
	delete(dial.screens, id)
	if len(dial.screens) == 0 && dial.stop != nil {
		dial.stop()
		dial.stop = nil
	}
	slog.Info("dlna: no longer answering DIAL searches for an add-on", "addon", id)
}

func dialScreens() []dialScreen {
	dial.mu.Lock()
	defer dial.mu.Unlock()
	var all []dialScreen
	for _, s := range dial.screens {
		all = append(all, s)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].port < all[j].port })
	return all
}

// dialUUID is a UUID (version 5's shape) made from seed.
func dialUUID(seed string) string {
	h := sha1.Sum([]byte(seed))
	h[6] = h[6]&0x0f | 0x50
	h[8] = h[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", h[0:4], h[4:6], h[6:8], h[8:10], h[10:16])
}

// dialWanted is whether a search is for DIAL screens.
func dialWanted(st string) bool {
	return strings.EqualFold(st, DialService) || strings.EqualFold(st, "ssdp:all")
}

// dialAnswers is the answers to a DIAL search, from host (the device's address the search reached).
func dialAnswers(screens []dialScreen, host string, now time.Time) []string {
	var out []string
	for _, s := range screens {
		out = append(out, "HTTP/1.1 200 OK\r\n"+
			fmt.Sprintf("CACHE-CONTROL: max-age=%d\r\n", maxAge)+
			"DATE: "+now.UTC().Format(http.TimeFormat)+"\r\n"+
			"EXT:\r\n"+
			"LOCATION: http://"+net.JoinHostPort(host, strconv.Itoa(s.port))+s.path+"\r\n"+
			"SERVER: "+serverName+"\r\n"+
			"ST: "+DialService+"\r\n"+
			"USN: uuid:"+s.uuid+"::"+DialService+"\r\n\r\n")
	}
	return out
}

// dialRespond answers DIAL searches until ctx ends.
func dialRespond(ctx context.Context) {
	group, err := net.ResolveUDPAddr("udp4", ssdpAddr)
	if err != nil {
		return
	}
	var listen *net.UDPConn
	for wait := 2 * time.Second; ; wait = min(wait*2, time.Minute) {
		listen, err = net.ListenMulticastUDP("udp4", nil, group)
		if err == nil {
			break
		}
		slog.Warn("dlna: listening for DIAL searches failed", "err", err, "again in", wait)
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
	stop := context.AfterFunc(ctx, func() { listen.Close() })
	defer stop()
	pc := ipv4.NewPacketConn(listen)
	go func() { // joined afresh now and then, as the renderer does (rejoin)
		for {
			rejoin(pc, group)
			select {
			case <-ctx.Done():
				return
			case <-time.After(aliveEvery):
			}
		}
	}()
	buf := make([]byte, 2048)
	allowed := newBucket(repliesPerSecond, replyBurst, time.Now)
	for {
		n, from, err := listen.ReadFromUDP(buf)
		if err != nil {
			if ctx.Err() == nil {
				slog.Warn("dlna: reading DIAL searches failed", "err", err)
			}
			return
		}
		s, ok := parseSearch(buf[:n])
		if !ok || !dialWanted(s.st) || !local(from.IP) || !allowed.take() {
			continue
		}
		select {
		case replying <- struct{}{}:
			go func() {
				defer func() { <-replying }()
				dialReply(ctx, from, s.wait())
			}()
		default:
		}
	}
}

func dialReply(ctx context.Context, to *net.UDPAddr, wait time.Duration) {
	select {
	case <-ctx.Done():
		return
	case <-time.After(wait):
	}
	conn, err := net.DialUDP("udp4", nil, to)
	if err != nil {
		return
	}
	defer conn.Close()
	host := conn.LocalAddr().(*net.UDPAddr).IP.String()
	for _, m := range dialAnswers(dialScreens(), host, time.Now()) {
		_, _ = conn.Write([]byte(m))
	}
}
