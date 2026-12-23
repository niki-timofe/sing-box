//go:build !linux

package listener

import "errors"

func setTCPMaxPacingRate(_ uintptr, _ uint32) error {
	return errors.ErrUnsupported
}
