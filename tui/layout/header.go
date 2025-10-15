package layout

import (
	"errors"

	"github.com/Overwatch01/TermToDo/tui/state"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type header struct {
	Width int
	tabs  []Tab
}

type HeaderTab string

const (
	Home     HeaderTab = "Home"
	Task     HeaderTab = "Task"
	Settings HeaderTab = "Settings"
	About    HeaderTab = "About"
)

type Tab struct {
	Name     HeaderTab
	IsActive bool
	Index    int
}

var h header

func init() {
	h.tabs = []Tab{
		{Name: Home, IsActive: true},
		{Name: Task, Index: 1},
		{Name: About, Index: 2},
		{Name: Settings, Index: 3},
	}
}

func (header header) Render(s *state.State) string {
	h.Width = header.Width
	return lipgloss.NewStyle().
		Width(header.Width).
		BorderStyle(lipgloss.RoundedBorder()).
		SetString(getItems()).
		Render()
}

func (header header) Reset() {}

func (header header) Update(kt tea.KeyType, msg string) {}

func getItem(t Tab) string {
	text := lipgloss.Place((h.Width/len(h.tabs))-2, 0, lipgloss.Center, lipgloss.Center, string(t.Name))
	style := lipgloss.NewStyle().
		BorderForeground(lipgloss.Color("57")).
		BorderStyle(lipgloss.RoundedBorder())

	if t.IsActive {
		style = style.
			Foreground(lipgloss.Color("205")).
			Bold(true)
	}

	return style.SetString(text).Render()
}

func getItems() string {
	renderedItems := make([]string, 0)
	for _, tab := range h.tabs {
		renderedItems = append(renderedItems, getItem(tab))
	}
	return lipgloss.JoinHorizontal(lipgloss.Right, renderedItems...)
}

func UpdateTab(msg tea.KeyType, current Tab) (Tab, error) {
	switch msg {
	case tea.KeyRight:
		return getNextTab(current), nil
	case tea.KeyLeft:
		return getPreviousTab(current), nil
	case tea.KeyCtrlHome:
		return resetTab(current), nil
	default:
		return Tab{}, errors.New("Tab not found ")
	}
}

func resetTab(current Tab) Tab {
	h.tabs[current.Index].IsActive = false
	h.tabs[0].IsActive = true
	return h.tabs[0]
}

func getNextTab(current Tab) Tab {
	if current.Index == len(h.tabs)-1 {
		return current
	}
	h.tabs[current.Index].IsActive = false
	h.tabs[current.Index+1].IsActive = true
	return h.tabs[current.Index+1]
}

func getPreviousTab(current Tab) Tab {
	if current.Index == 0 {
		return current
	}

	h.tabs[current.Index].IsActive = false
	h.tabs[current.Index-1].IsActive = true
	return h.tabs[current.Index-1]
}
