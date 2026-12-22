package rp2040

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestOnlyOneProgrammerAtATime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "programming.lock")

	release, err := lockProgramming(path)
	if err != nil {
		t.Fatalf("the first programmer couldn't take the lock: %v", err)
	}
	if _, err := lockProgramming(path); !errors.Is(err, errProgrammingInProgress) {
		t.Fatalf("a second programmer should be refused while the first runs, got %v", err)
	}

	release()
	release2, err := lockProgramming(path)
	if err != nil {
		t.Fatalf("the lock should be free once the first programmer is done: %v", err)
	}
	release2()
}
