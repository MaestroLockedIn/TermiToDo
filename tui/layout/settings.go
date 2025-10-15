package layout

import (
	"github.com/Overwatch01/TermToDo/tui/state"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type settings struct {
	Width  int
	Height int
}

func (s settings) Render(st *state.State) string {
	return lipgloss.NewStyle().
		Width(s.Width).
		Height(s.Height).
		BorderStyle(lipgloss.RoundedBorder()).
		SetString("This is the page for the tasks we are to do").
		Render()
}

func (s settings) Reset() {
}

func (s settings) Update(kt tea.KeyType, msg string) {}
