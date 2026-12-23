package listener

import (
	"encoding/json"
	"math"
	"net"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common/control"

	"golang.org/x/sys/unix"
)

func TestTCPMaxPacingRate(t *testing.T) {
	// Some emulators expose TCP_INFO but reject SO_MAX_PACING_RATE.
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_STREAM, unix.IPPROTO_TCP)
	if err != nil {
		t.Fatal(err)
	}
	err = setTCPMaxPacingRate(uintptr(fd), 125000000)
	unix.Close(fd)
	if err == unix.ENOPROTOOPT {
		t.Skip("SO_MAX_PACING_RATE unavailable")
	}
	if err != nil {
		t.Fatal(err)
	}

	for _, rate := range []uint32{0, 1, 125000000, 1250000000, math.MaxInt32} {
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
				info, err := unix.GetsockoptTCPInfo(int(fd), unix.IPPROTO_TCP, unix.TCP_INFO)
				if err != nil {
					return err
				}
				got := info.Max_pacing_rate
				if rate == 0 {
					// Unlimited is ULONG_MAX, determined by the kernel's word size.
					if got != math.MaxUint32 && got != math.MaxUint64 {
						t.Errorf("unexpected default pacing limit %d", got)
					}
				} else if got != uint64(rate) {
					t.Errorf("got %d, want %d", got, rate)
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

func TestTCPMaxPacingRateUint32(t *testing.T) {
	for _, value := range []string{"2147483648", "4294967294", "4294967295"} {
		var options option.ListenOptions
		if err := json.Unmarshal([]byte(`{"tcp_max_pacing_rate":`+value+`}`), &options); err != nil {
			t.Fatal(err)
		}
		if strconv.FormatUint(uint64(options.TCPMaxPacingRate), 10) != value {
			t.Errorf("decoded %s as %d", value, options.TCPMaxPacingRate)
		}
	}
}
