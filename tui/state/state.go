package state

type State struct {
	Tasks []string
}

func LoadState() *State {
	return &State{
		Tasks: make([]string, 0),
	}
}
