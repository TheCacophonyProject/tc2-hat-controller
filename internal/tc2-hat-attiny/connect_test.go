package attiny

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/TheCacophonyProject/tc2-hat-controller/i2crequest"
)

// A busy I2C bus (the RP2040 holding the lock) must not make the ATtiny controller stop
// tc2-agent and reprogram the ATtiny: the ATtiny was never asked.
func TestConnectDoesNotReprogramWhenI2CBusy(t *testing.T) {
	old := i2cBusyWait
	i2cBusyWait = 1500 * time.Millisecond
	defer func() { i2cBusyWait = old }()
	oldTx := i2crequest.TxImpl
	defer func() { i2crequest.TxImpl = oldTx }()

	calls := 0
	i2crequest.TxImpl = func(address byte, write []byte, readLen, timeout int) ([]byte, error) {
		calls++
		if calls > 8 {
			t.Fatalf("still retrying after %d busy replies: it should have given up waiting", calls)
		}
		return nil, fmt.Errorf("%w: org.cacophony.i2c.BusyTimeout", i2crequest.ErrBusy)
	}

	_, err := connectToATtinyWithRetries(10)
	if !errors.Is(err, i2crequest.ErrBusy) {
		t.Fatalf("expected ErrBusy, got %v", err)
	}
	if calls < 2 {
		t.Fatalf("expected it to keep waiting for the lock, only %d calls", calls)
	}
}
