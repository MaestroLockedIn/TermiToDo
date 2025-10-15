package layout

import (
	"github.com/Overwatch01/TermToDo/tui/state"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type footer struct {
	Width int
}

func (f footer) Render(s *state.State) string {
	return lipgloss.NewStyle().
		Width(f.Width).
		BorderStyle(lipgloss.RoundedBorder()).
		SetString("We would have some information here on how to move around").
		Render()
}

func (f footer) Reset() {}

func (f footer) Update(kt tea.KeyType, msg string) {}
