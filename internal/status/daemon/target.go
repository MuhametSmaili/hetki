package daemon

import "context"

// Target is the backend server incarnation that one status daemon serves.
// Identity keys its evidence. Validate reports whether that incarnation still
// runs, without starting anything. Connect starts or reuses its daemon.
type Target interface {
	Identity() string
	Validate(context.Context) error
	Connect(context.Context) (*Client, error)
}
