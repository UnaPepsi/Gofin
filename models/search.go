package models

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
)

type Search struct {
	TextInput textinput.Model
	Color     lipgloss.Color
	Master    *Model
}

func (s *Search) Init() tea.Cmd {
	ti := textinput.New()
	ti.Placeholder = "Search songs"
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
			s.Unfocus()
			return s, nil
		case "enter":
			s.Unfocus()
			s.Master.Tracks.Focus()
			return s, nil
		}
	case tea.MouseMsg:
		if msg.Action != tea.MouseActionRelease || msg.Button != tea.MouseButtonLeft {
			return s, nil
		}
		if zone.Get("search").InBounds(msg) {
			s.Color = Focused
			s.TextInput.Focus()
			return s, textinput.Blink
		} else {
			s.Color = Unfocused
			s.TextInput.Blur()
		}
	}
	ti, cmd := s.TextInput.Update(msg)
	if ti.Value() != s.TextInput.Value() {
		s.Master.Tracks.filterTracks(ti.Value())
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

func (s *Search) Focus() {
	s.TextInput.Focus()
	s.Color = Focused
}

func (s *Search) Unfocus() {
	s.TextInput.Blur()
	s.Color = Unfocused
}
