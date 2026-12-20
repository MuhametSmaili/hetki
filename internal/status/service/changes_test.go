package service_test

import (
	"testing"

	"github.com/MuhametSmaili/hetki/internal/status"
	"github.com/stretchr/testify/require"
)

func TestChangesWakeOnActivityInvalidationAndClose(t *testing.T) {
	pane := fixturePane()
	core := fixtureService(t, pane)
	target := targetFor(t, core, pane)
	_, changes := core.Changes()

	require.NoError(t, core.Apply(target, 1, status.Value{State: status.Blocked}))

	select {
	case <-changes:
	default:
		t.Fatal("activity did not wake readers")
	}
	_, changes = core.Changes()
	require.NoError(t, core.Invalidate(2))
	select {
	case <-changes:
	default:
		t.Fatal("invalidation did not wake readers")
	}
	_, changes = core.Changes()
	require.NoError(t, core.Close())
	select {
	case <-changes:
	default:
		t.Fatal("close did not wake readers")
	}
}
