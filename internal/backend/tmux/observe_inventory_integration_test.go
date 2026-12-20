//go:build integration

package tmux

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/MuhametSmaili/hetki/internal/backend/tmux/observe"
	"github.com/stretchr/testify/require"
)

func TestNativeStatusInventoryReportsLinkedPane(t *testing.T) {
	b, server, session, pane := nativeStatusFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	sampler, err := observe.NewSampler(server, b.client)
	require.NoError(t, err)
	_, err = b.client.Run(ctx, "respawn-pane", "-k", "-t", pane, "exec cat")
	require.NoError(t, err)
	waitForNativeCommand(t, ctx, b, pane, "cat")
	peer, err := b.client.Run(ctx, "new-session", "-d", "-s", "linked", "-P", "-F", "#{pane_id}", "exec sleep 60",
		";", "link-window", "-s", session+":0", "-t", "linked:")
	require.NoError(t, err)
	waitForNativeCommand(t, ctx, b, strings.TrimSpace(peer), "sleep")

	inventory, err := sampler.Inventory(ctx, 1)
	require.NoError(t, err)
	facts, found := inventory.Lookup(pane)
	links := 0
	for location := range inventory.Locations() {
		if location.Pane == pane {
			links++
		}
	}

	require.True(t, found)
	require.NoError(t, inventory.Problem(pane))
	require.NotEmpty(t, facts.Root.Identity())
	require.NotEmpty(t, facts.Foreground.Identity())
	require.Equal(t, 2, links)
}

func TestNativeStatusInventoryRetainsDeadPane(t *testing.T) {
	b, server, _, pane := nativeStatusFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	sampler, err := observe.NewSampler(server, b.client)
	require.NoError(t, err)
	_, err = b.client.Run(ctx, "set-window-option", "-t", pane, "remain-on-exit", "on", ";",
		"respawn-pane", "-k", "-t", pane, "exit 0")
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		out, queryErr := b.client.Run(ctx, "display-message", "-p", "-t", pane, "#{pane_dead}")
		return queryErr == nil && strings.TrimSpace(out) == "1"
	}, 2*time.Second, 10*time.Millisecond)

	dead, err := sampler.Inventory(ctx, 1)
	deadPane, found := dead.Lookup(pane)

	require.NoError(t, err)
	require.True(t, found)
	require.True(t, deadPane.Dead)
	require.NoError(t, dead.Problem(pane))
}

func TestNativeStatusInventoryForegroundHandoff(t *testing.T) {
	b, server, _, pane := nativeStatusFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	sampler, err := observe.NewSampler(server, b.client)
	require.NoError(t, err)
	_, err = b.client.Run(ctx, "respawn-pane", "-k", "-t", pane, "env ENV= PS1='hetki-ready> ' /bin/sh -i")
	require.NoError(t, err)
	waitForNativeScreen(t, ctx, b, pane, "hetki-ready>")
	before, err := sampler.Inventory(ctx, 1)
	require.NoError(t, err)
	root, found := before.Lookup(pane)
	require.True(t, found)
	require.NoError(t, before.Problem(pane))
	_, err = b.client.Run(ctx, "send-keys", "-t", pane, "-l", "--", "sleep 60\n")
	require.NoError(t, err)
	waitForNativeCommand(t, ctx, b, pane, "sleep")

	after, err := sampler.Inventory(ctx, 2)
	child, found := after.Lookup(pane)

	require.NoError(t, err)
	require.True(t, found)
	require.NoError(t, after.Problem(pane))
	require.Equal(t, root.Root, child.Root)
	require.NotEqual(t, root.Foreground, child.Foreground)
	require.Equal(t, root.Root, root.Foreground)
}

func waitForNativeCommand(t *testing.T, ctx context.Context, b *TmuxBackend, pane, command string) {
	t.Helper()
	require.Eventually(t, func() bool {
		out, err := b.client.Run(ctx, "display-message", "-p", "-t", pane, "#{pane_current_command}")
		return err == nil && strings.TrimSpace(out) == command
	}, 2*time.Second, 10*time.Millisecond)
}

func waitForNativeScreen(t *testing.T, ctx context.Context, b *TmuxBackend, pane, text string) {
	t.Helper()
	require.Eventually(t, func() bool {
		out, err := b.client.Run(ctx, "capture-pane", "-p", "-t", pane)
		return err == nil && strings.Contains(out, text)
	}, 2*time.Second, 10*time.Millisecond)
}
