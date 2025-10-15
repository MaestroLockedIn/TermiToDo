package layout

import (
	"github.com/Overwatch01/TermToDo/tui/state"
	tea "github.com/charmbracelet/bubbletea"
)

type Layout interface {
	Render(state *state.State) string
	Reset()
	Update(kt tea.KeyType, msg string)
}

func GetLayout(tab HeaderTab, width, height int) Layout {
	var layout Layout
	switch tab {
	case Home:
		layout = home{Width: width, Height: height}
	case Task:
		layout = &task{Width: width, Height: height}
	case About:
		layout = about{Width: width, Height: height}
	case Settings:
		layout = settings{Width: width, Height: height}
	}
	return layout
}

func GetHeader(width int) Layout {
	return header{Width: width}
}

func GetFooter(width int) Layout {
	return footer{Width: width}
}
