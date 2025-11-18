package models

import (
	"log"

	"github.com/UnaPepsi/gofin/api"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var background = lipgloss.NewStyle().
	BorderStyle(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("240"))

type library struct {
	table     table.Model
	libraries map[string]string
}

func (l *library) Init() tea.Cmd {
	return nil
}

func (l *library) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return l, tea.Quit
		case "enter":
			log.Printf("Selected: %v. ID: %v", l.table.SelectedRow()[0], l.libraries[l.table.SelectedRow()[0]])
			return l, nil
		}
	case tea.WindowSizeMsg:
		l.table.Columns()[0].Width = max(0, msg.Width-4)
		l.table.SetWidth(max(0, msg.Width-2))
		l.table.SetHeight(max(0, msg.Height-2))
	}
	table, cmd := l.table.Update(msg)
	l.table = table
	return l, cmd
}

func (l *library) View() string {
	return background.Render(l.table.View())
}

func LibraryModel() *library {
	l, err := api.GetLibraries()
	if err != nil {
		return &library{} //I should probably handle it better
	}
	lib := &library{
		libraries: make(map[string]string, len(l)),
	}
	rows := make([]table.Row, len(l))
	for i := range l {
		rows[i] = table.Row{l[i].Name}
		lib.libraries[l[i].Name] = l[i].Id
	}
	lib.table = table.New(
		table.WithColumns([]table.Column{{Title: "Name"}}),
		table.WithRows(rows),
		table.WithFocused(true),
	)
	s := table.DefaultStyles()
	// s.Header = s.Header.Height(5)
	s.Header = s.Header.BorderBottom(true).
		BorderForeground(lipgloss.Color("240")).
		BorderStyle(lipgloss.NormalBorder())
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("#00AED9")).
		Bold(true)
	// s.Cell = s.Cell.
	// Padding(1,0,1)
	lib.table.SetStyles(s)
	return lib
}
