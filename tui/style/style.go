package style

import (
	"github.com/charmbracelet/lipgloss"
)

func MainStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("10"))
}

const SCREEN_ALLOWANCE int = 15
