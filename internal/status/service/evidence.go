package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/MuhametSmaili/hetki/internal/status"
)

// Target is issued before collection. Generation checks prevent a result from
// crossing an observed lifetime/configuration change, including change-and-back.
type Target struct {
	Pane       Pane
	generation uint64
	service    *Service
}

// SameGeneration compares evidence validity. Zero targets never identify a valid
// generation.
func (t Target) SameGeneration(other Target) bool {
	return t.service != nil && t.service == other.service && t.generation == other.generation &&
		t.Pane.Ref == other.Pane.Ref
}

func (s *Service) Target(pane status.PaneRef) (Target, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed || !time.Now().Before(s.validUntil) {
		return Target{}, false
	}

	row, exists := s.panes[pane.ID]
	if !exists || row.pane.Ref != pane || !row.pane.available() {
		return Target{}, false
	}

	return Target{
		Pane:       row.pane,
		generation: row.generation,
		service:    s,
	}, true
}

// Apply records a protocol report for a target. Sequence increases in pane order
// and is assigned before acquisition, not when asynchronous work finishes.
// Reports carry no deadline; the inventory lease bounds their validity.
// Sources timestamp outcome transitions before coalescing observations.
func (s *Service) Apply(target Target, sequence uint64, value status.Value) error {
	if err := validateEvidence(sequence, value); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return ErrClosed
	}

	now := time.Now()
	row, exists := s.panes[target.Pane.Ref.ID]
	if !exists || target.service != s || !row.accepts(target, sequence, s.validUntil, now) {
		return ErrStale
	}

	if row.value != value {
		value.State = status.State(strings.Clone(string(value.State)))
		value.Outcome = status.Outcome(strings.Clone(string(value.Outcome)))
		row.value = value
		s.changed()
	}
	row.sequence = sequence
	s.panes[row.pane.Ref.ID] = row
	return nil
}

func (r record) accepts(target Target, sequence uint64, validUntil, now time.Time) bool {
	return sameEvidenceScope(r.pane, target.Pane) && r.generation == target.generation &&
		r.pane.available() && sequence > r.sequence && now.Before(validUntil)
}

func validateEvidence(sequence uint64, value status.Value) error {
	if sequence == 0 {
		return fmt.Errorf("status evidence requires a sequence")
	}

	if err := value.Validate(); err != nil {
		return err
	}

	if !value.ValidUntil.IsZero() {
		return fmt.Errorf("protocol evidence cannot have a heartbeat lease")
	}

	return nil
}
