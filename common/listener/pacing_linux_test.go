package listener

import (
	"encoding/json"
	"net"
	"syscall"
	"testing"
	"time"

	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common/control"

	"golang.org/x/sys/unix"
)

func TestTCPMaxPacingRate(t *testing.T) {
	for _, rate := range []uint32{0, 125000000} {
		l := New(Options{
			Context: t.Context(),
			Logger:  log.NewNOPFactory().Logger(),
			Listen:  option.ListenOptions{TCPMaxPacingRate: rate, ReuseAddr: true},
		})
		server, err := l.ListenTCP()
		if err != nil {
			t.Fatal(err)
		}
		defer server.Close()
		if err := server.(*net.TCPListener).SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			client, err := net.DialTimeout("tcp4", server.Addr().String(), time.Second)
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			conn, err := server.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			raw, err := conn.(syscall.Conn).SyscallConn()
			if err != nil {
				t.Fatal(err)
			}
			err = control.Raw(raw, func(fd uintptr) error {
				got, err := unix.GetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_MAX_PACING_RATE)
				if err != nil {
					return err
				}
				want := rate
				if want == 0 {
					want = ^uint32(0)
				}
				if uint32(got) != want {
					t.Errorf("got %d, want %d", uint32(got), want)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestTCPMaxPacingRateInvalid(t *testing.T) {
	for _, value := range []string{"-1", "4294967296"} {
		var options option.ListenOptions
		if json.Unmarshal([]byte(`{"tcp_max_pacing_rate":`+value+`}`), &options) == nil {
			t.Errorf("accepted %s", value)
		}
	}
}
