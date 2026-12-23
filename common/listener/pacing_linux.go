package listener

import "golang.org/x/sys/unix"

func setTCPMaxPacingRate(fd uintptr, rate uint32) error {
	return unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_MAX_PACING_RATE, int(rate))
}
