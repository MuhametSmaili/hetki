package plan

import (
	"maps"
	"slices"

	"github.com/MuhametSmaili/hetki/internal/state"
)

// FromStateDiff converts a state diff into a plan diff. Missing sessions take
// their windows from desired; extra sessions take their IDs from actual.
func FromStateDiff(sd state.Diff, desired, actual *state.State) Diff {
	pd := Diff{
		Windows: make(map[string]ItemDiff[Window]),
	}

	pd.Sessions.Missing = missingSessions(sd.Sessions.Missing, desired)
	pd.Sessions.Extra = extraSessions(sd.Sessions.Extra, actual)

	for _, sessionName := range slices.Sorted(maps.Keys(sd.Windows)) {
		pd.Windows[sessionName] = windowDiffFromState(sd.Windows[sessionName])
	}

	return pd
}

func missingSessions(names []string, desired *state.State) []Session {
	sessions := make([]Session, 0, len(names))
	for _, name := range names {
		session := desired.Sessions[name]
		ps := Session{Name: name}
		for _, w := range session.Windows {
			ps.Windows = append(ps.Windows, windowFromState(w))
		}
		sessions = append(sessions, ps)
	}
	return sessions
}

func extraSessions(names []string, actual *state.State) []Session {
	sessions := make([]Session, 0, len(names))
	for _, name := range names {
		sessions = append(sessions, Session{ID: actual.Sessions[name].ID, Name: name})
	}
	return sessions
}

func windowDiffFromState(wd state.ItemDiff[state.Window]) ItemDiff[Window] {
	pwd := ItemDiff[Window]{}

	for _, w := range wd.Missing {
		pwd.Missing = append(pwd.Missing, windowFromState(&w))
	}
	for _, w := range wd.Extra {
		pwd.Extra = append(pwd.Extra, windowFromState(&w))
	}
	for _, m := range wd.Mismatched {
		pwd.Mismatched = append(pwd.Mismatched, Mismatch[Window]{
			Desired: windowFromState(&m.Desired),
			Actual:  windowFromState(&m.Actual),
		})
	}
	return pwd
}

func windowFromState(w *state.Window) Window {
	pw := Window{ID: w.ID, Name: w.Name, Path: w.Path, Layout: w.Layout}
	for _, p := range w.Panes {
		pw.Panes = append(pw.Panes, Pane{Path: p.Path, Command: p.Command, Zoom: p.Zoom})
	}
	return pw
}
