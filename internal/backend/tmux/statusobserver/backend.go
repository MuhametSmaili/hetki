package statusobserver

import (
	"context"

	"github.com/MuhametSmaili/hetki/internal/backend"
	"github.com/MuhametSmaili/hetki/internal/backend/tmux"
	"github.com/MuhametSmaili/hetki/internal/backend/tmux/observe"
	"github.com/MuhametSmaili/hetki/internal/status/daemon"
)

// Backend is the tmux backend with status tracking.
type Backend struct {
	*tmux.TmuxBackend
}

// QueryStatusState gets the picker rows and the status daemon target in one
// tmux request, so both describe the same server.
func (b Backend) QueryStatusState(ctx context.Context) (backend.StateResult, daemon.Target, error) {
	state, server, err := b.QueryStateAndServer(ctx)
	if err != nil {
		return state, nil, err
	}

	return state, target{server: server}, nil
}

type target struct {
	server observe.Server
}

func (t target) Identity() string { return t.server.Identity() }

func (t target) Validate(ctx context.Context) error { return t.server.Validate(ctx) }

func (t target) Connect(ctx context.Context) (*daemon.Client, error) {
	return EnsureDaemon(ctx, t.server, "")
}
