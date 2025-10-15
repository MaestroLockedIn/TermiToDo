package main

import (
	"fmt"
	"os"

	"github.com/Overwatch01/TermToDo/tui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	f, err := tea.LogToFile("debug.log", "debug")
	if err != nil {
		fmt.Println("fatal ", err)
		os.Exit(1)
	}
	defer f.Close()

	model := tui.InitialModel()
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Println("Unexpected error has happened ", err)
		os.Exit(1)
	}
}
