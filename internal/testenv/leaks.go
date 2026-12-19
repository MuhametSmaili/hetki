package testenv

import (
	"fmt"
	"os"
	"testing"
	"time"

	"go.uber.org/goleak"
)

// leakWait covers a stopped daemon child that has released its lock but not
// exited yet: race builds sleep about a second at exit, and the parent's reaper
// goroutine ends only when the child does. It stays well below the lifetime of
// a fixture daemon, so a child that a test never stopped still fails the suite.
const leakWait = 5 * time.Second

// RunWithoutLeaks runs the suite and returns its exit code. After a passing
// run, it fails the suite if goroutines remain once leakWait has elapsed.
// Call it from TestMain as os.Exit(testenv.RunWithoutLeaks(m)).
func RunWithoutLeaks(m *testing.M) int {
	code := m.Run()
	if code != 0 {
		return code
	}

	if err := findLeaks(leakWait); err != nil {
		fmt.Fprintf(os.Stderr, "goleak: errors on successful test run: %v\n", err)
		return 1
	}

	return 0
}

// findLeaks retries goleak.Find, which waits briefly on each attempt, until no
// goroutines remain or wait has elapsed.
func findLeaks(wait time.Duration) error {
	deadline := time.Now().Add(wait)
	for {
		err := goleak.Find()
		if err == nil || time.Now().After(deadline) {
			return err
		}
	}
}
