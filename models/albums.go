package models

import (
	"log"

	"github.com/UnaPepsi/gofin/api"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Album struct {
	table     table.Model
	albums map[string]string
}

func (alb *Album) Init() tea.Cmd {
	return nil
}

func (alb *Album) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return alb, tea.Quit
		case "enter":
			log.Printf("Selected: %v. ID: %v", alb.table.SelectedRow()[0], alb.albums[alb.table.SelectedRow()[0]])
			album := TrackModel(alb.albums[alb.table.SelectedRow()[0]])
			return album, func() tea.Msg {
				return tea.WindowSizeMsg{
					Width:  alb.table.Width()+2, //adding 2 we cancel the other 2 that gets substracted... xd
					Height:  alb.table.Height()+4,
				}
			}
		}
	case tea.WindowSizeMsg:
		alb.table.Columns()[0].Width = max(0, msg.Width-4)
		alb.table.SetWidth(max(0, msg.Width-2))
		alb.table.SetHeight(max(0, msg.Height-2))
	}
	table, cmd := alb.table.Update(msg)
	alb.table = table
	return alb, cmd
}

func (alb *Album) View() string {
	return background.Render(alb.table.View())
}

func AlbumModel(library string) *Album {
	alb, err := api.GetAlbums(library,api.SortName,api.Ascending)
	if err != nil {
		return &Album{} //I should probably handle it better
	}
	lib := &Album{
		albums: make(map[string]string, len(alb)),
	}
	rows := make([]table.Row, len(alb))
	for i := range alb {
		rows[i] = table.Row{alb[i].Name}
		lib.albums[alb[i].Name] = alb[i].Id
	}
	lib.table = table.New(
		table.WithColumns([]table.Column{{Title: "Albums"}}),
		table.WithRows(rows),
		table.WithFocused(true),
	)
	s := table.DefaultStyles()
	s.Header = s.Header.BorderBottom(true).
		BorderForeground(lipgloss.Color("240")).
		BorderStyle(lipgloss.NormalBorder())
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("#00AED9")).
		Bold(true)
	lib.table.SetStyles(s)
	return lib
}

