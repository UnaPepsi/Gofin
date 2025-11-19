package models

import (
	"log"
	"strings"

	"github.com/UnaPepsi/gofin/api"
	"github.com/UnaPepsi/gofin/player"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type TrackInfo struct {
	Name     string
	Id       string
	Artists  []string
	DurationS uint
}

type Track struct {
	table    table.Model
	tracks   []*TrackInfo
	mediabar *mediabar
}

func (t *Track) Init() tea.Cmd {
	return nil
}

func (t *Track) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			log.Print("bye bye")
			p := player.NewPlayer()
			if !p.IsReady() {
				return t, nil
			}
			p.Stop()
			return t, tea.Quit
		case "enter":
			// log.Printf("Selected: %v. ID: %v", t.table.SelectedRow()[0], t.tracks[t.table.SelectedRow()[0]])
			track := t.tracks[t.table.Cursor()]
			b, err := api.GetSongBytes(track.Id)
			if err != nil {
				//TODO: Add a modal of the error
				log.Println(err.Error())
				return t, nil
			}
			p := player.NewPlayer()
			p.Play(b)
			t.mediabar.StartPlaying(track.Name,track.DurationS)
			return t, nil
		case "p":
			p := player.NewPlayer()
			if !p.IsReady() {
				return t, nil
			}
			p.TogglePause()
		}
	case tea.WindowSizeMsg:
		width := float64(max(0, msg.Width-4))
		t.table.Columns()[0].Width = int(width * 0.45)
		t.table.Columns()[1].Width = int(width * 0.45)
		t.table.Columns()[2].Width = int(width * 0.08)
		t.table.SetWidth(max(0, msg.Width-2))
		if t.mediabar.nowPlaying == "" {
			t.table.SetHeight(max(0, msg.Height-2))
		} else {
			t.table.SetHeight(max(0, msg.Height-2-t.mediabar.Height))
		}
	}
	cmds := make([]tea.Cmd,2)
	table, cmd := t.table.Update(msg)
	t.table = table
	cmds = append(cmds, cmd)
	mediabar, cmd := t.mediabar.Update(msg)
	t.mediabar = mediabar
	cmds = append(cmds, cmd)
	return t, tea.Batch(cmds...)
}

func (t *Track) View() string {
	return background.Render(t.table.View(),"\n",t.mediabar.View())
}

func TrackModel(album string) *Track {
	alb, err := api.GetSongs(album, api.DateCreated, api.Descending)
	if err != nil {
		return &Track{} //I should probably handle it better
	}
	lib := &Track{
		tracks:   make([]*TrackInfo, len(alb)),
		mediabar: MediabarModel(),
	}
	rows := make([]table.Row, len(alb))
	for i := range alb {
		lib.tracks[i] = &TrackInfo{
			Name:     alb[i].Name,
			Id:     alb[i].Id,
			Artists:  alb[i].Artists,
			DurationS: alb[i].FormatSeconds(),
		}
		rows[i] = table.Row{alb[i].Name, strings.Join(alb[i].Artists, ", "), alb[i].FormatDuration()}
	}
	lib.table = table.New(
		table.WithColumns([]table.Column{
			{Title: "Songs"},
			{Title: "Artists"},
			{Title: "Duration"},
		}),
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
