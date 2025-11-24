package models

import (
	"strings"

	"github.com/UnaPepsi/gofin/api"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
)

type Tracks struct {
	Table   *table.Model
	Color   lipgloss.Color
	Focused bool
	Items   []TrackInfo
	Master  *Model
}

type TrackInfo struct {
	Name      string
	Id        string
	Artists   []string
	DurationS uint
}

func (t *Tracks) Init() tea.Cmd {
	ti := table.New()
	t.Table = &ti
	s := table.Styles{}
	s.Header = lipgloss.NewStyle().
		Foreground(Secondary).
		Bold(true)
	s.Selected = lipgloss.NewStyle().
		Foreground(Focused).
		Bold(false)
	t.Table.SetStyles(s)
	t.Color = Unfocused
	return nil
}

func (t *Tracks) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// t.Table.SetWidth(msg.Width - ((msg.Width - 2) / 8) - 8)
		// t.Table.SetWidth(lipgloss.Width(t.Master.Libraries.View()))
		// t.Table.SetHeight(msg.Height - 7)
		width := t.Master.Width - lipgloss.Width(t.Master.Libraries.View()) - 4
		height := lipgloss.Height(t.Master.Libraries.View()) + lipgloss.Height(t.Master.Albums.View()) - 2
		t.Table.SetWidth(width)
		t.Table.SetHeight(height)

		durationWidth := lipgloss.Width("Duration")
		columns := []table.Column{
			{Title: "Name", Width: (width - durationWidth) / 2},
			{Title: "Artists", Width: (width - durationWidth) / 2},
			{Title: "Duration", Width: durationWidth},
		}
		t.Table.SetColumns(columns)
	case tea.KeyMsg:
		if !t.Focused {
			return t, nil
		}
		switch msg.String() {
		case "esc":
			t.Unfocus()
		}
	case tea.MouseMsg:
		if msg.Action != tea.MouseActionRelease || msg.Button != tea.MouseButtonLeft {
			return t, nil
		}
		if zone.Get("tracks").InBounds(msg) {
			//TODO: get what item was clicked and select it
			// tea.MouseAction(tea.MouseButtonWheelDown) or something for scrolling
			t.Focus()
		} else {
			t.Unfocus()
		}
	}
	table, cmd := t.Table.Update(msg)
	t.Table = &table
	return t, cmd
}

func (t *Tracks) View() string {
	box := Div.
		BorderForeground(t.Color).
		// Width((t.Master.Width - 2) / 8).
		// Height((t.Master.Height - 2) / 4).
		Render(t.Table.View())

	top := makeTopBorder("Tracks", lipgloss.Width(box), t.Color)
	lines := strings.Split(box, "\n")
	lines[0] = top

	out := strings.Join(lines, "\n")
	return out
}

func (t *Tracks) updateTracks(album string) {
	tracks, err := api.GetSongs(album, api.DateCreated, api.Descending)
	if err != nil {
		return
	}

	t.Items = make([]TrackInfo, len(tracks))
	rows := make([]table.Row, len(tracks))
	for i, track := range tracks {
		t.Items[i] = TrackInfo{
			Name:      track.Name,
			Id:        track.Id,
			Artists:   track.Artists,
			DurationS: track.FormatSeconds(),
		}
		rows[i] = table.Row{track.Name, strings.Join(track.Artists, ", "), track.FormatDuration()}
	}

	t.Table.SetRows(rows)
	t.Table.GotoTop()
}

func (t *Tracks) Focus() {
	t.Focused = true
	t.Color = Focused
	t.Table.Focus()
}
func (t *Tracks) Unfocus() {
	t.Focused = false
	t.Color = Unfocused
	t.Table.Blur()
}
