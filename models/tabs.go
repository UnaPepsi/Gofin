package models

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// type tModel interface {
// 	TriggerSelected(t *tabs) (tea.Model, tea.Cmd)
// }

var background = lipgloss.NewStyle().
	BorderStyle(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("240"))

type tabs struct {
	model tea.Model
}

func (t *tabs) Init() tea.Cmd {
	return nil
}

func (t *tabs) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			return t, tea.Quit //TODO: on music model make the player instance stop
		// case tea.KeyEnter:
		// 	// t.models[t.selectedIndex].(tModel).TriggerSelected(t)
		}
	}
	m, cmd := t.model.Update(msg)
	t.model = m
	return t, cmd
}

func (t *tabs) View() string {
	return t.model.View()
}

func TabsModel() *tabs {
	return &tabs{
		model: LibraryModel(),
	}
}
