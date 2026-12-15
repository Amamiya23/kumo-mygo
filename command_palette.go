package kumo

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

// CommandItem names a command by a unique, nonempty ID. Title and Keywords
// are searchable. Detail and Shortcut are hints; the app binds shortcuts.
type CommandItem = command.Item

// CommandPaletteState holds Open and Query signals. Set Label, Placeholder,
// EmptyText and dimensions before opening. Closing clears Query.
type CommandPaletteState = command.State

// NewCommandPaletteState starts closed at Kumo's 2xl maximum width.
func NewCommandPaletteState() *CommandPaletteState {
	s := command.NewState()
	s.Width = 672
	return s
}

// CommandPalette mounts a modal native command search. Keep state across
// openings and set state.Open to show it. A flat slice or a reactive list
// supplies rows. MyGo ranks matches, skips disabled rows, keeps the input
// focused, and restores focus on dismissal. Enter and click close before
// dispatching the chosen ID. Escape and outside clicks dismiss without it.
func CommandPalette[V ui.ListValue[CommandItem]](state *CommandPaletteState, items V, choose func(id string)) {
	command.Palette(state, items, choose)
}
