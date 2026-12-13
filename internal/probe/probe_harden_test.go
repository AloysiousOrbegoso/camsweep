package probe

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"testing"
	"time"
)

// hardenServer answers every connection with reply and then keeps it open.
func hardenServer(t *testing.T, reply string) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	release := make(chan struct{})
	t.Cleanup(func() { close(release); l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				br := bufio.NewReader(c)
				for {
					line, err := br.ReadString('\n')
					if err != nil || line == "\r\n" {
						break
					}
				}
				_, _ = io.WriteString(c, reply)
				<-release
			}()
		}
	}()
	_, p, _ := net.SplitHostPort(l.Addr().String())
	port, _ := strconv.Atoi(p)
	return port
}

func TestHardenCleanDropsTerminalControls(t *testing.T) {
	if got := clean("a\u009b31m\u202eb\x1bc\x85d"); got != "a 31m b c d" && got != "a 31m b cd" {
		t.Errorf("clean = %q", got)
	}
}

// A 101 reply turns the body into the raw connection, which the client timeout
// does not close.
func TestHardenSwitchingProtocolsDoesNotHang(t *testing.T) {
	port := hardenServer(t, "HTTP/1.1 101 Switching Protocols\r\nServer: cam\r\nConnection: Upgrade\r\nUpgrade: x\r\n\r\n")
	done := make(chan HTTPInfo, 1)
	go func() {
		info, _ := fetchHTTP(context.Background(), NewLocalHTTPClient(500*time.Millisecond), "127.0.0.1", port, false)
		done <- info
	}()
	select {
	case info := <-done:
		if info.Status != 101 || info.Server != "cam" {
			t.Errorf("got %+v", info)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("fetchHTTP hung")
	}
}

func TestHardenHugeHeadersAreRefused(t *testing.T) {
	port := hardenServer(t, "HTTP/1.1 200 OK\r\nX-Pad: "+strings.Repeat("a", 1<<20)+"\r\nContent-Length: 0\r\n\r\n")
	if _, err := fetchHTTP(context.Background(), NewLocalHTTPClient(2*time.Second), "127.0.0.1", port, false); err == nil {
		t.Error("accepted 1 MiB of headers")
	}
}

func TestHardenRTSPStopsOnCancel(t *testing.T) {
	port := hardenServer(t, "")
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(100*time.Millisecond, cancel)
	start := time.Now()
	_, _ = optionsRTSP(ctx, "127.0.0.1", port, 5*time.Second)
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("returned after %v", d)
	}
}

func TestHardenNetBIOSStopsOnCancel(t *testing.T) {
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 137})
	if err != nil {
		t.Skipf("port 137 not available: %v", err)
	}
	defer c.Close()
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(100*time.Millisecond, cancel)
	start := time.Now()
	_, _ = NetBIOSName(ctx, netip.MustParseAddr("127.0.0.1"), 5*time.Second)
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("returned after %v", d)
	}
}
