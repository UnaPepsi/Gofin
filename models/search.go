package models

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Search struct {
	TextInput textinput.Model
	Color     lipgloss.Color
	*Master
}

func (s *Search) Init() tea.Cmd {
	ti := textinput.New()
	ti.Placeholder = "Press \"/\" to search"
	ti.Prompt = " "
	ti.Width = 1000
	s.TextInput = ti
	s.Color = Unfocused
	return nil
}

func (s *Search) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			s.SetFocus(false)
			return s, nil
		case "enter":
			s.SetFocus(false)
			s.Master.Tracks.SetFocus(true)
			return s, nil
		}
	case tea.MouseMsg:
		if !s.TextInput.Focused() {
			return s, nil
		}
		if msg.Action != tea.MouseActionRelease || msg.Button != tea.MouseButtonLeft {
			return s, nil
		}
		return s, textinput.Blink
	}
	ti, cmd := s.TextInput.Update(msg)
	if ti.Value() != s.TextInput.Value() {
		s.filterTracks(ti.Value())
		s.filterLibraries(ti.Value())
		s.filterAlbums(ti.Value())
	}
	s.TextInput = ti
	return s, cmd
}

func (s *Search) View() string {
	box := Div.
		BorderForeground(s.Color).
		Width(s.Master.Width - 2).
		Height(lipgloss.Height("whoever is reading this. I love you")).
		Render(s.TextInput.View())

	top := makeTopBorder("Search", lipgloss.Width(box), s.Color)
	lines := strings.Split(box, "\n")
	lines[0] = top

	out := strings.Join(lines, "\n")
	return out
}

func (s *Search) SetFocus(b bool) {
	if b {
		s.TextInput.Focus()
		s.Color = Focused
	} else {
		s.Color = Unfocused
		s.TextInput.Blur()
	}
}
