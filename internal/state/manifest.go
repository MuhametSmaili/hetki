package state

import (
	"fmt"

	"github.com/MuhametSmaili/hetki/internal/manifest"
)

// FromManifest builds the desired state of a workspace. Unnamed windows are
// named window-N by position.
func FromManifest(ws *manifest.Workspace) *State {
	s := NewState()
	for _, sess := range ws.Sessions {
		session := s.AddSession(sess.Name)
		for i, w := range sess.Windows {
			session.Windows = append(session.Windows, windowFromManifest(w, i))
		}
	}
	return s
}

func windowFromManifest(w manifest.Window, index int) *Window {
	name := w.Name
	if name == "" {
		name = fmt.Sprintf("window-%d", index)
	}
	window := &Window{Name: name, Path: w.Path, Layout: w.Layout}
	for _, p := range w.Panes {
		window.Panes = append(window.Panes, &Pane{Path: p.Path, Command: p.Command, Zoom: p.Zoom})
	}
	return window
}
