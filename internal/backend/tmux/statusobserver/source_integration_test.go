//go:build integration

package statusobserver

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/MuhametSmaili/hetki/internal/status"
	"github.com/MuhametSmaili/hetki/internal/status/service"
	"github.com/stretchr/testify/require"
)

func TestNativeSourceTracksReportsAcrossRespawn(t *testing.T) {
	runner, server, sampler, id, _ := nativeStreamsFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	out, err := runner.RunLimited(ctx, 4096, "new-window", "-d", "-t", "first:", "-P", "-F", "#{pane_id}", "cat")
	require.NoError(t, err)
	peerID := strings.TrimSpace(out)
	source, err := NewSource(ctx, server, sampler, func(err error) { t.Errorf("unexpected source error: %v", err) })
	require.NoError(t, err)
	defer func() { require.NoError(t, source.Close()) }()
	initial := awaitSourcePane(t, source, id, "")
	peer := awaitSourcePane(t, source, peerID, "")
	_, err = runner.RunLimited(ctx, 4096, "respawn-pane", "-k", "-t", id,
		`stty -echo; read ready; printf '\033]7501;state=idle\007'; exec cat`)
	require.NoError(t, err)
	source.streams.signalChange()
	before := awaitSourcePane(t, source, id, initial.Generation)
	_, err = runner.RunLimited(ctx, 4096, "send-keys", "-t", id, "-l", "--", "ready\n")
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		snapshot, err := source.ReadStatus(ctx)
		return err == nil && snapshot.At(before, time.Now()) == status.Idle
	}, 3*time.Second, 10*time.Millisecond)

	_, err = runner.RunLimited(ctx, 4096, "respawn-pane", "-k", "-t", id, "stty -echo; exec cat")
	require.NoError(t, err)
	source.streams.signalChange()
	after := awaitSourcePane(t, source, id, before.Generation)
	snapshot, err := source.ReadStatus(ctx)

	require.NoError(t, err)
	require.NotEqual(t, before, after)
	require.Equal(t, status.Unreported, snapshot.At(after, time.Now()))
	require.Equal(t, status.Unreported, snapshot.At(peer, time.Now()))
	cancel()
	await(t, source.done)
	source.streams.mu.Lock()
	closed := source.streams.closed
	source.streams.mu.Unlock()
	require.True(t, closed, "cancellation must join subscriptions before source completion")
	require.NoError(t, source.Close())
	_, err = source.ReadStatus(t.Context())
	require.ErrorIs(t, err, service.ErrClosed)
}

func awaitSourcePane(t *testing.T, source *Source, id, previous string) status.PaneRef {
	t.Helper()
	var ref status.PaneRef
	require.Eventually(t, func() bool {
		source.mu.Lock()
		defer source.mu.Unlock()
		row, found := source.panes[id]
		ref = row.pane.Ref
		return found && ref.Generation != previous && row.pane.Scope.Connection != ""
	}, 3*time.Second, 10*time.Millisecond)
	return ref
}

func TestNativeSourceDoesNotReportKilledSessions(t *testing.T) {
	runner, server, sampler, _, _ := nativeStreamsFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	reported := make(chan error, 8)
	source, err := NewSource(ctx, server, sampler, func(err error) {
		select {
		case reported <- err:
		default:
		}
	})
	require.NoError(t, err)
	defer func() { require.NoError(t, source.Close()) }()
	out, err := runner.RunLimited(ctx, 4096, "new-session", "-d", "-s", "second", "-P", "-F", "#{pane_id}", "cat")
	require.NoError(t, err)
	pane := strings.TrimSpace(out)
	awaitSourcePane(t, source, pane, "")

	_, err = runner.RunLimited(ctx, 4096, "kill-session", "-t", "second")
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		source.mu.Lock()
		defer source.mu.Unlock()
		_, found := source.panes[pane]
		return !found
	}, 3*time.Second, 10*time.Millisecond)
	require.Never(t, func() bool { return len(reported) > 0 }, 2500*time.Millisecond, 50*time.Millisecond,
		"a removed session's stream loss must not be reported")
}
