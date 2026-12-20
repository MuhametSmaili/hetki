package statusobserver

import (
	"errors"
	"slices"
	"strconv"
	"time"

	"github.com/MuhametSmaili/hetki/internal/backend/tmux/observe"
	"github.com/MuhametSmaili/hetki/internal/status"
	"github.com/MuhametSmaili/hetki/internal/status/service"
)

// Validation includes inventory, connection startup and a possible capture ahead
// of the next recovery pass. It is never extended by output or a stream reset.
const sourceValidation = 10 * time.Second

type sourcePane struct {
	facts    observe.Pane
	root     observe.Process
	valid    bool
	stream   Scope
	pane     service.Pane
	protocol *protocolBinding
}

func (s *Source) prepare(inventory observe.Inventory) error {
	if s.inspect != nil {
		s.inspect(inventory)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if inventory.Server() != s.server {
		return observe.ErrServerChanged
	}

	if inventory.Revision() <= s.nativeRevision {
		return ErrStaleInventory
	}

	s.expireProtocols(time.Now())

	rows := make(map[string]sourcePane)
	panes := make([]service.Pane, 0)
	for id, facts := range inventory.All() {
		row := s.reconcilePane(s.panes[id], facts, inventory.Problem(id) == nil)
		rows[id] = row
		panes = append(panes, row.pane)
	}

	s.revision++
	if err := s.core.UpdateInventory(service.Inventory{
		Revision:   s.revision,
		ValidUntil: inventory.StartedAt().Add(sourceValidation),
		Panes:      panes,
	}); err != nil {
		return err
	}

	s.panes = rows
	s.locations = slices.Collect(inventory.Locations())
	s.validatedUntil = inventory.StartedAt().Add(sourceValidation)
	if err := s.bindProtocols(); err != nil {
		return err
	}

	s.nativeRevision = inventory.Revision()
	return nil
}

func (s *Source) reconcilePane(previous sourcePane, facts observe.Pane, valid bool) sourcePane {
	ref := previous.pane.Ref
	if newPaneLife(previous, facts) {
		s.generation++
		ref = status.PaneRef{
			Server:     s.server,
			ID:         facts.ID,
			Generation: s.epoch + ":" + strconv.FormatUint(s.generation, 10),
		}
	}

	row := sourcePane{
		facts:  facts,
		root:   previous.root,
		valid:  valid,
		stream: previous.stream,
		pane:   service.Pane{Ref: ref},
	}
	if facts.Root.Identity() != "" {
		row.root = facts.Root
	}

	row.pane.Scope = row.serviceScope()
	row.protocol = reconcileProtocol(previous, row)
	return row
}

func newPaneLife(previous sourcePane, facts observe.Pane) bool {
	if previous.pane.Ref.ID == "" || previous.facts.Dead && !facts.Dead {
		return true
	}

	if previous.facts.RootPID > 0 && facts.RootPID > 0 && previous.facts.RootPID != facts.RootPID {
		return true
	}

	return facts.Root.Identity() != "" && previous.root.Identity() != "" && facts.Root != previous.root
}

func (p sourcePane) serviceScope() service.Scope {
	scope := service.Scope{
		Root:       p.facts.Root.Identity(),
		Foreground: p.facts.Foreground.Identity(),
	}
	if p.valid && !p.facts.Dead && p.stream.Connection != "" && p.stream.Root == p.facts.Root && p.stream.Foreground == p.facts.Foreground {
		scope.Connection = p.stream.Connection + ":" + strconv.FormatUint(p.stream.Generation, 10)
	}
	return scope
}

func (s *Source) publish(inventory observe.Inventory, acquisitionErr error) error {
	s.mu.Lock()
	err := s.publishLocked(inventory)
	s.mu.Unlock()

	if acquisitionErr != nil || err != nil {
		s.report(errors.Join(acquisitionErr, err))
	}

	if errors.Is(err, service.ErrClosed) || errors.Is(err, service.ErrStale) {
		return err
	}
	return nil
}

// publishLocked invalidates cached status after a failed acquisition, which
// publish receives as a zero inventory. A successful inventory was already
// applied by prepare.
func (s *Source) publishLocked(inventory observe.Inventory) error {
	if inventory.Revision() != 0 {
		return nil
	}

	s.validatedUntil = time.Time{}
	for _, row := range s.panes {
		if row.protocol != nil {
			row.protocol.reset()
		}
	}
	s.revision++
	return s.core.Invalidate(s.revision)
}
