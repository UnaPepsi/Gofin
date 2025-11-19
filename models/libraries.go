package models

import (
	"log"

	"github.com/UnaPepsi/gofin/api"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Library struct {
	table     table.Model
	libraries map[string]string
}

func (l *Library) Init() tea.Cmd {
	return nil
}

func (l *Library) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return l, tea.Quit
		case "enter":
			log.Printf("Selected: %v. ID: %v", l.table.SelectedRow()[0], l.libraries[l.table.SelectedRow()[0]])
			album := AlbumModel(l.libraries[l.table.SelectedRow()[0]])
			return album, func() tea.Msg {
				return tea.WindowSizeMsg{
					Width:  l.table.Width()+2, //adding 2 we cancel the other 2 that gets substracted... xd
					Height:  l.table.Height()+4,
				}
			}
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

func (l *Library) View() string {
	return background.Render(l.table.View())
}

func LibraryModel() *Library {
	l, err := api.GetLibraries()
	if err != nil {
		return &Library{} //I should probably handle it better
	}
	lib := &Library{
		libraries: make(map[string]string, len(l)),
	}
	rows := make([]table.Row, len(l))
	for i := range l {
		rows[i] = table.Row{l[i].Name}
		lib.libraries[l[i].Name] = l[i].Id
	}
	lib.table = table.New(
		table.WithColumns([]table.Column{{Title: "Libraries"}}),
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
