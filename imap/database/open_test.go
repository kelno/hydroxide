package database

import (
	"testing"
	"time"
)

// A database left open must make a second Open fail, not wait forever: the
// IMAP backend opens it during a login that every other login waits for.
func TestOpenTimesOutWhenLocked(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	saved := openTimeout
	openTimeout = 100 * time.Millisecond
	t.Cleanup(func() { openTimeout = saved })

	first, err := Open("user.db")
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()

	done := make(chan error, 1)
	go func() {
		second, err := Open("user.db")
		if err == nil {
			second.Close()
		}
		done <- err
	}()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("second Open of a locked database succeeded")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("second Open of a locked database still waiting")
	}
}
