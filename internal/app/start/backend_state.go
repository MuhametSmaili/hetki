package start

import (
	"github.com/MuhametSmaili/hetki/internal/backend"
	"github.com/MuhametSmaili/hetki/internal/state"
)

func stateFromBackend(result backend.StateResult) *state.State {
	s := state.NewState()
	for _, sess := range result.Sessions {
		session := s.AddSession(sess.Name)
		session.ID = sess.ID
		for _, w := range sess.Windows {
			session.Windows = append(session.Windows, windowFromBackend(w))
		}
	}
	return s
}

func windowFromBackend(w backend.Window) *state.Window {
	window := &state.Window{ID: w.ID, Name: w.Name, Path: w.Path, Layout: w.Layout}
	for _, p := range w.Panes {
		window.Panes = append(window.Panes, &state.Pane{ID: p.ID, Index: p.Index, Path: p.Path, Command: p.Command, Zoom: p.Zoom})
	}
	return window
}
