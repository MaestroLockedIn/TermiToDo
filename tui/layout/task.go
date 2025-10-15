package layout

import (
	"log"
	"strings"

	"github.com/Overwatch01/TermToDo/tui/state"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type task struct {
	Width     int
	Height    int
	TextInput textinput.Model
	IsSet     bool
	Tasks     []string
	State     *state.State
}

func init() {
	log.Println("TASKKK INITIALIZATION")
}

func (t *task) Render(state *state.State) string {
	t.State = state
	view := lipgloss.NewStyle().
		Width(t.Width).
		Height(t.Height).
		BorderStyle(lipgloss.RoundedBorder())
	textInputView := t.getInputView()
	buttonView := t.getButtonView()
	top := lipgloss.JoinHorizontal(lipgloss.Right, textInputView, buttonView)
	bottom := t.getTasksView()
	return view.Render(lipgloss.Place(t.Width, 0, lipgloss.Center, lipgloss.Center, lipgloss.JoinVertical(lipgloss.Top, top, bottom)))
}

func (t *task) getInputView() string {
	width := int(float32(t.Width) * 0.6)
	return lipgloss.NewStyle().
		Width(width).
		MarginLeft(1).
		BorderStyle(lipgloss.RoundedBorder()).
		SetString(t.getTextInput().View()).
		Render()
}

func (t *task) getButtonView() string {
	width := int(float32(t.Width) * 0.2)
	text := lipgloss.Place(width, 0, lipgloss.Center, lipgloss.Center, "Enter")
	return lipgloss.NewStyle().
		Width(width).
		BorderStyle(lipgloss.RoundedBorder()).
		SetString(text).
		Bold(true).
		Render()
}

func (t *task) getTasksView() string {
	views := make([]string, 0)
	var view string
	width := t.Width
	currWidthVal := 0
	taskWidth := 20

	for _, task := range t.State.Tasks {
		view = lipgloss.JoinHorizontal(0, view, getTaskView(task))
		currWidthVal += taskWidth
		if currWidthVal+taskWidth >= width-40 {
			views = append(views, view)
			view = ""
			currWidthVal = 0
		}
	}

	if view != "" {
		views = append(views, view)
	}

	var v strings.Builder

	for _, i := range views {
		v.WriteString(i)
	}

	return v.String()
}

func getTaskView(task string) string {
	if len(task) > 30 {
		task = task[:27] + "..."
	}
	view := lipgloss.NewStyle().
		Width(30).
		// MaxWidth(30).
		Height(10).
		Margin(1).
		Padding(1, 0, 0, 0).
		BorderStyle(lipgloss.DoubleBorder()).
		BorderForeground(lipgloss.Color("45")).
		SetString(" " + task)

	text := lipgloss.PlaceHorizontal(view.GetWidth(), lipgloss.Center, "Detail")

	detailView := lipgloss.NewStyle().
		Width(view.GetWidth()).
		Height(2).
		BorderForeground(lipgloss.Color("26")).
		Foreground(lipgloss.Color("205")).
		Background(lipgloss.Color("205")).
		SetString(text).
		Render()

	return view.Render(lipgloss.PlaceVertical(view.GetHeight(), lipgloss.Bottom, detailView))
}

func (t task) Reset() {
	t.resetTextInput()
}

func (t *task) Update(kt tea.KeyType, msg string) {
	switch kt {
	case tea.KeyBackspace:
		t.clearTextInput()
	case tea.KeySpace:
		t.updateTextInput(" ")
	case tea.KeyEnter:
		t.addTask(t.getTextInput().Value())
		t.resetTextInput()
	case tea.KeyRunes:
		t.updateTextInput(msg)
	}
}

func (t *task) getTextInput() textinput.Model {
	if !t.IsSet {
		ti := textinput.New()
		ti.Placeholder = "Enter your task"
		ti.Cursor.Blink = true
		ti.Focus()
		ti.Width = t.Width
		t.TextInput = ti
		t.IsSet = true
	}
	return t.TextInput
}

func (t *task) updateTextInput(val string) {
	t.TextInput.SetValue(t.TextInput.Value() + val)
	t.TextInput.CursorEnd()
}

func (t *task) clearTextInput() {
	msg := t.TextInput.Value()
	if len(msg) > 0 {
		msg = msg[0 : len(msg)-1]
		t.TextInput.SetValue(msg)
	}
}

func (t *task) resetTextInput() {
	t.TextInput.SetValue("")
}

func (t *task) addTask(task string) {
	if len(task) > 0 {
		t.State.Tasks = append(t.State.Tasks, task)
	}
}
