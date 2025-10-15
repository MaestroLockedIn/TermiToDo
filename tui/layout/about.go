package layout

import (
	"github.com/Overwatch01/TermToDo/tui/state"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type about struct {
	Width  int
	Height int
}

func (a about) Render(s *state.State) string {
	return lipgloss.NewStyle().
		Width(a.Width).
		Height(a.Height).
		BorderStyle(lipgloss.RoundedBorder()).
		SetString("This is the page for the tasks we are to do").
		Render()
}

func (a about) Reset() {
}

func (a about) Update(kt tea.KeyType, msg string) {}
