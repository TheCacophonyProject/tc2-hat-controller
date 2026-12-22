package rp2040

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// programmingLockPath is locked (flock) for as long as the RP2040 is being programmed or its
// flash erased. A lock, not a file whose presence means "busy", because the kernel releases it
// when the process holding it dies, however it dies, so it can't be left behind by a crash or
// a power loss. tc2-agent takes the same lock to wait for a programmer that is still running
// before it uses the RUN and BOOT pins, which it does as soon as it starts.
const programmingLockPath = "/run/lock/tc2-rp2040-programming.lock"

// errProgrammingInProgress is returned when another process is already programming the RP2040.
// Two programmers at once would bit-bang SWD over each other and corrupt the flash.
var errProgrammingInProgress = errors.New("the RP2040 is already being programmed")

// lockProgramming takes the exclusive programming lock without waiting, and returns the
// function that releases it. It must be held until the pins are released.
func lockProgramming(path string) (release func(), err error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, fmt.Errorf("failed to open the programming lock %s: %v", path, err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, errProgrammingInProgress
		}
		return nil, fmt.Errorf("failed to lock %s: %v", path, err)
	}
	return func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}, nil
}
