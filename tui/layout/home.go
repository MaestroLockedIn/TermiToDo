package layout

import (
	"github.com/Overwatch01/TermToDo/tui/state"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type home struct {
	Width  int
	Height int
}

func (h home) Render(s *state.State) string {
	return lipgloss.NewStyle().
		Width(h.Width).
		Height(h.Height).
		BorderStyle(lipgloss.RoundedBorder()).
		SetString(content()).
		Render()
}

func content() string {
	return "the text and designed meant to be displayed on the front end"
}

func (h home) Reset() {
}

func (h home) Update(kt tea.KeyType, msg string) {
}
