package tmux

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestStatusStateCarriesRowsInServerQuery(t *testing.T) {
	t.Setenv("TMUX", "")
	metadata := fmt.Sprintf("/fixture/socket|%d|123|3.8\n", os.Getpid())
	rows := "0\n0\n$1|dev|@1|shell|0|layout|0|1|%1|0|1|/fixture|cat|1|1|/bin/sh\n"
	calls := 0
	b := &TmuxBackend{client: &MockClient{RunLimitedFunc: func(_ context.Context, limit int, args ...string) (string, error) {
		calls++
		require.Contains(t, args, "display-message")
		require.Contains(t, args, "list-panes")
		require.LessOrEqual(t, len(metadata)+len(rows), limit)
		return metadata + rows, nil
	}}}

	state, server, err := b.QueryStateAndServer(t.Context())

	require.NoError(t, err)
	require.Equal(t, 1, calls)
	require.Equal(t, os.Getpid(), server.PID)
	require.NotEmpty(t, server.Birth)
	require.Len(t, state.Sessions, 1)
	require.Equal(t, "/bin/sh", state.Sessions[0].DefaultShell)
	require.Equal(t, "%1", state.Sessions[0].Windows[0].Panes[0].ID)
}

func TestStatusStateUsesStateQueryTimeout(t *testing.T) {
	t.Setenv("TMUX", "")
	metadata := fmt.Sprintf("/fixture/socket|%d|123|3.8\n", os.Getpid())
	var remaining time.Duration
	b := &TmuxBackend{client: &MockClient{RunLimitedFunc: func(ctx context.Context, _ int, _ ...string) (string, error) {
		deadline, ok := ctx.Deadline()
		require.True(t, ok)
		remaining = time.Until(deadline)
		return metadata + "0\n0\n", nil
	}}}

	_, _, err := b.QueryStateAndServer(t.Context())

	require.NoError(t, err)
	require.Greater(t, remaining, 2*time.Second)
	require.LessOrEqual(t, remaining, queryTimeout)
}

func TestStatusStateRejectsIncompleteAcquisition(t *testing.T) {
	t.Setenv("TMUX", "")
	metadata := fmt.Sprintf("/fixture/socket|%d|123|3.8\n", os.Getpid())
	for name, output := range map[string]string{
		"missing separator":  strings.TrimSuffix(metadata, "\n"),
		"oversized metadata": strings.Repeat("x", 8193) + "\n0\n0\n",
		"invalid rows":       metadata + "not a picker inventory",
	} {
		t.Run(name, func(t *testing.T) {
			b := &TmuxBackend{client: &MockClient{RunLimitedFunc: func(context.Context, int, ...string) (string, error) {
				return output, nil
			}}}

			state, server, err := b.QueryStateAndServer(t.Context())

			require.Error(t, err)
			require.Empty(t, state.Sessions)
			require.Empty(t, server)
		})
	}
}
