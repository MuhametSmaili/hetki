package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/MuhametSmaili/hetki/internal/status"
)

const maxIdentityBytes = 256

// Scope fields are incarnation tokens, not PIDs or reusable command names.
// Command is optional and identifies a command incarnation when available.
type Scope struct {
	Root       string
	Foreground string
	Connection string
	Command    string
}

type Pane struct {
	Ref   status.PaneRef
	Scope Scope
}

// Inventory is complete for this server. Revision is assigned before acquisition
// and increases across updates and invalidations, so late work cannot undo them.
// It orders collection, not UI changes. ValidUntil bounds native validation age.
type Inventory struct {
	Revision   uint64
	ValidUntil time.Time
	Panes      []Pane
}

func (s *Service) UpdateInventory(inventory Inventory) error {
	if err := validateInventory(s.server, inventory); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return ErrClosed
	}

	now := time.Now()
	if inventory.Revision <= s.revision || !now.Before(inventory.ValidUntil) {
		return ErrStale
	}

	continuous := now.Before(s.validUntil)
	panes := make(map[string]record, len(inventory.Panes))
	for _, pane := range inventory.Panes {
		previous := s.panes[pane.Ref.ID]
		row := s.reconcile(previous, pane, continuous)
		panes[row.pane.Ref.ID] = row
	}

	s.panes = panes
	s.revision = inventory.Revision
	s.validUntil = inventory.ValidUntil
	s.changed()
	return nil
}

func (s *Service) reconcile(previous record, pane Pane, continuous bool) record {
	if previous.pane == pane && continuous {
		return previous
	}

	row := previous
	row.pane = clonePane(pane)
	if continuous && sameEvidenceScope(previous.pane, pane) {
		return row
	}

	s.generation++
	row.generation = s.generation
	row.sequence = 0
	row.value = status.Value{}
	samePane := previous.pane.Ref == pane.Ref
	if samePane && previous.value.State != status.Unreported {
		row.value.State = status.Unknown
	}
	// A new scope cannot revive a withdrawn or ended reporter without a report.
	if samePane && (previous.value.OutcomeEnded || previous.value.State == status.Withdrawn) {
		row.value.State = status.Withdrawn
	}

	return row
}

func sameEvidenceScope(previous, next Pane) bool {
	return previous.Ref == next.Ref && previous.Scope == next.Scope
}

// UpdateScope replaces one pane's validated stream scope without extending the
// inventory deadline. Revision orders this change with complete inventories and
// invalidations. Changed scopes revoke outstanding targets immediately.
func (s *Service) UpdateScope(revision uint64, ref status.PaneRef, scope Scope) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return ErrClosed
	}

	previous, found := s.panes[ref.ID]
	if revision <= s.revision || !found || previous.pane.Ref != ref {
		return ErrStale
	}

	pane := previous.pane
	pane.Scope = scope
	if err := validatePane(s.server, pane); err != nil {
		return err
	}

	s.panes[ref.ID] = s.reconcile(previous, pane, time.Now().Before(s.validUntil))
	s.revision = revision
	s.changed()
	return nil
}

// Invalidate revokes outstanding targets immediately without retiring panes.
// A newer inventory and fresh evidence are required.
func (s *Service) Invalidate(revision uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return ErrClosed
	}

	if revision <= s.revision {
		return ErrStale
	}

	for id, row := range s.panes {
		s.generation++
		row.generation = s.generation
		row.sequence = 0
		if row.value.State != status.Unreported && row.value.State != status.Withdrawn {
			state := status.Unknown
			if row.value.OutcomeEnded {
				state = status.Withdrawn
			}
			row.value = status.Value{State: state}
		}
		s.panes[id] = row
	}

	s.revision = revision
	s.validUntil = time.Time{}
	s.changed()
	return nil
}

func (p Pane) available() bool {
	return p.Scope.Root != "" && p.Scope.Foreground != "" && p.Scope.Connection != ""
}

// Small identity substrings must not retain a whole inventory response buffer.
func clonePane(pane Pane) Pane {
	pane.Ref.Server = strings.Clone(pane.Ref.Server)
	pane.Ref.ID = strings.Clone(pane.Ref.ID)
	pane.Ref.Generation = strings.Clone(pane.Ref.Generation)
	pane.Scope.Root = strings.Clone(pane.Scope.Root)
	pane.Scope.Foreground = strings.Clone(pane.Scope.Foreground)
	pane.Scope.Connection = strings.Clone(pane.Scope.Connection)
	pane.Scope.Command = strings.Clone(pane.Scope.Command)
	return pane
}

func validateInventory(server string, inventory Inventory) error {
	if inventory.Revision == 0 || len(inventory.Panes) > status.MaxPanes {
		return fmt.Errorf("status inventory requires a revision and at most %d panes", status.MaxPanes)
	}

	seen := make(map[string]struct{}, len(inventory.Panes))
	for _, pane := range inventory.Panes {
		if err := validatePane(server, pane); err != nil {
			return err
		}

		if _, duplicate := seen[pane.Ref.ID]; duplicate {
			return fmt.Errorf("status inventory contains duplicate pane IDs")
		}
		seen[pane.Ref.ID] = struct{}{}
	}

	return nil
}

func validatePane(server string, pane Pane) error {
	if pane.Ref.Server != server || pane.Ref.ID == "" || pane.Ref.Generation == "" {
		return fmt.Errorf("status pane requires matching server, ID and generation")
	}

	identities := []string{
		pane.Ref.ID, pane.Ref.Generation,
		pane.Scope.Root, pane.Scope.Foreground, pane.Scope.Connection, pane.Scope.Command,
	}
	for _, identity := range identities {
		if len(identity) > maxIdentityBytes {
			return fmt.Errorf("status identity exceeds %d bytes", maxIdentityBytes)
		}
	}

	return nil
}
