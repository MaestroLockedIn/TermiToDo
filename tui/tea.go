package tui

import (
	"log"

	"github.com/Overwatch01/TermToDo/tui/layout"
	"github.com/Overwatch01/TermToDo/tui/state"
	"github.com/Overwatch01/TermToDo/tui/style"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Model struct {
	ScreenWidth  int
	ScreenHeight int
	Width        int
	Height       int
	Tab          layout.Tab
	Layout       layout.Layout
	State        *state.State
	Loaded       bool
}

func (m *Model) updateLayout(tab layout.HeaderTab) {
	m.Layout = layout.GetLayout(tab, m.Width, m.Height)
}

func (m *Model) updateTab(msg tea.KeyType) {
	m.Tab, _ = layout.UpdateTab(msg, m.Tab)
	m.updateLayout(m.Tab.Name)
}

func InitialModel() Model {
	m := Model{}
	m.updateTab(tea.KeyCtrlHome)
	return m
}

func (m Model) Init() tea.Cmd {
	log.Println("Application INIT")
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if !m.Loaded {
		m.State = state.LoadState()
		m.Loaded = true
	}
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "right", "left":
			m.updateTab(msg.Type)
		default:
			m.Layout.Update(msg.Type, msg.String())
		}
	case tea.WindowSizeMsg:
		m.ScreenHeight = msg.Height - 3
		m.ScreenWidth = msg.Width - 3
		m.Width = (msg.Width + style.SCREEN_ALLOWANCE) / 2
		m.Height = (msg.Height + style.SCREEN_ALLOWANCE) / 2
		m.Layout = layout.GetLayout(m.Tab.Name, m.Width, m.Height)
	}
	return m, nil
}

func (m Model) View() string {
	view := lipgloss.NewStyle()
	header := layout.GetHeader(m.Width).Render(m.State)
	footer := layout.GetFooter(m.Width).Render(m.State)
	content := lipgloss.JoinVertical(lipgloss.Left, header, m.Layout.Render(m.State), footer)

	return view.Render(lipgloss.Place(m.ScreenWidth, m.ScreenHeight, lipgloss.Center, lipgloss.Center, content))
}
