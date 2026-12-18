package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/MuhametSmaili/hetki/internal/tui/list"
)

type ActionID string

const (
	ActionQuit             ActionID = "quit"
	ActionMoveUp           ActionID = "move_up"
	ActionMoveDown         ActionID = "move_down"
	ActionMoveTop          ActionID = "move_top"
	ActionMoveBottom       ActionID = "move_bottom"
	ActionPageUp           ActionID = "page_up"
	ActionPageDown         ActionID = "page_down"
	ActionFilter           ActionID = "filter"
	ActionNextMatch        ActionID = "next_match"
	ActionPrevMatch        ActionID = "previous_match"
	ActionClearFilter      ActionID = "clear_filter"
	ActionContextMenu      ActionID = "context_menu"
	ActionCreateSession    ActionID = "create_session"
	ActionCreateWindow     ActionID = "create_window"
	ActionRename           ActionID = "rename_window"
	ActionRenameSession    ActionID = "rename_session"
	ActionDelete           ActionID = "delete_window"
	ActionDeleteSession    ActionID = "delete_session"
	ActionExpand           ActionID = "expand"
	ActionCollapse         ActionID = "collapse"
	ActionExpandAll        ActionID = "expand_all"
	ActionCollapseAll      ActionID = "collapse_all"
	ActionBackspace        ActionID = "backspace"
	ActionDeleteWord       ActionID = "delete_word"
	ActionDeleteToStart    ActionID = "delete_to_start"
	ActionCancel           ActionID = "cancel"
	ActionConfirm          ActionID = "confirm"
	ActionRefresh          ActionID = "refresh"
	ActionToggleProjection ActionID = "toggle_projection"
	ActionToggleScope      ActionID = "toggle_scope"
	ActionTogglePreview    ActionID = "toggle_preview"
	ActionOpen             ActionID = "open"
	ActionLastSession      ActionID = "last_session"
)

// declaredActions is the authoritative action set that key bindings may name.
var declaredActions = [...]ActionID{
	ActionQuit,
	ActionMoveUp,
	ActionMoveDown,
	ActionMoveTop,
	ActionMoveBottom,
	ActionPageUp,
	ActionPageDown,
	ActionFilter,
	ActionNextMatch,
	ActionPrevMatch,
	ActionClearFilter,
	ActionContextMenu,
	ActionCreateSession,
	ActionCreateWindow,
	ActionRename,
	ActionRenameSession,
	ActionDelete,
	ActionDeleteSession,
	ActionExpand,
	ActionCollapse,
	ActionExpandAll,
	ActionCollapseAll,
	ActionBackspace,
	ActionDeleteWord,
	ActionDeleteToStart,
	ActionCancel,
	ActionConfirm,
	ActionRefresh,
	ActionToggleProjection,
	ActionToggleScope,
	ActionTogglePreview,
	ActionOpen,
	ActionLastSession,
}

type actionHandler func(model, list.ItemID) (tea.Model, tea.Cmd)

// handlerFor returns the handler for action. A switch rather than a map keeps
// dispatch free of package initialization, because handlers dispatch actions.
func handlerFor(action ActionID) (actionHandler, bool) {
	switch action {
	case ActionQuit:
		return handleQuit, true
	case ActionMoveUp:
		return handleMoveUp, true
	case ActionMoveDown:
		return handleMoveDown, true
	case ActionMoveTop:
		return handleMoveTop, true
	case ActionMoveBottom:
		return handleMoveBottom, true
	case ActionPageUp:
		return handlePageUp, true
	case ActionPageDown:
		return handlePageDown, true
	case ActionFilter:
		return handleFilter, true
	case ActionNextMatch:
		return handleNextMatch, true
	case ActionPrevMatch:
		return handlePrevMatch, true
	case ActionClearFilter:
		return handleClearFilter, true
	case ActionContextMenu:
		return handleContextMenu, true
	case ActionCreateSession:
		return handleCreateSession, true
	case ActionCreateWindow:
		return handleCreateWindow, true
	case ActionRename:
		return handleRename, true
	case ActionRenameSession:
		return handleRenameSession, true
	case ActionDelete:
		return handleDelete, true
	case ActionDeleteSession:
		return handleDeleteSession, true
	case ActionExpand:
		return handleExpand, true
	case ActionCollapse:
		return handleCollapse, true
	case ActionExpandAll:
		return handleExpandAll, true
	case ActionCollapseAll:
		return handleCollapseAll, true
	case ActionBackspace:
		return handleBackspace, true
	case ActionDeleteWord:
		return handleDeleteWord, true
	case ActionDeleteToStart:
		return handleDeleteToStart, true
	case ActionCancel:
		return handleCancel, true
	case ActionConfirm:
		return handleConfirm, true
	case ActionRefresh:
		return handleRefresh, true
	case ActionToggleProjection:
		return handleToggleProjection, true
	case ActionToggleScope:
		return handleToggleScope, true
	case ActionTogglePreview:
		return handleTogglePreview, true
	case ActionOpen:
		return handleOpen, true
	case ActionLastSession:
		return handleLastSession, true
	}

	return nil, false
}

func (m model) dispatchAction(action ActionID, itemID list.ItemID) (tea.Model, tea.Cmd) {
	handler, ok := handlerFor(action)
	if !ok {
		m.err = fmt.Errorf("action %q is not implemented", action)
		return m, nil
	}
	return handler(m, itemID)
}

type ActionRequest struct {
	ActionID ActionID
	ItemID   list.ItemID
	Value    *string
	// Values is nil before submission. An empty map still means submission.
	Values    map[string]string
	Confirmed bool

	// PaneID overrides a window's Open target, never its mutation target.
	PaneID string
}

type InputPrompt struct {
	Title        string
	Prompt       string
	InitialValue string
	SubmitStatus string
	// Fields replaces Prompt and InitialValue when it has entries.
	Fields      []InputField
	SubmitLabel string
}

// InputKind selects text input or directory input.
type InputKind string

const (
	InputText      InputKind = "text"
	InputDirectory InputKind = "directory"
)

// InputField describes a text or directory field.
type InputField struct {
	ID           string
	Label        string
	Kind         InputKind
	InitialValue string
	Placeholder  string
	Required     bool
	// BasePath is the fixed base directory for relative paths.
	BasePath string
}

type Confirmation struct {
	Title        string
	Body         string
	SubmitStatus string
}

type MenuEntry struct {
	Action ActionID
	Label  string
}

type ItemMenu struct {
	Title   string
	Entries []MenuEntry
}

type ActionResult struct {
	// View is committed only with an accepted Snapshot; empty leaves it unchanged.
	View         ViewMode
	Message      string
	Snapshot     *list.Snapshot
	Status       *StatusUpdate
	SelectItemID list.ItemID
	Input        *InputPrompt
	Confirmation *Confirmation
	Menu         *ItemMenu
	Navigation   list.ItemID
}
