package models

import (
	"fmt"
	"strings"

	"github.com/UnaPepsi/gofin/api"
	"github.com/UnaPepsi/gofin/player"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
)

type Tracks struct {
	Table          *table.Model
	Color          lipgloss.Color
	Focused        bool
	Items          map[string]TrackInfo
	ItemsOrganized []table.Row //to avoid tracks being shuffled when searching
	Master         *Model
	Queue          []string
}

type TrackInfo struct {
	Id        string
	Artists   []string
	DurationS uint
}

func (t *Tracks) Init() tea.Cmd {
	t.Queue = make([]string, 0)
	ti := table.New()
	t.Table = &ti
	s := table.Styles{}
	s.Header = lipgloss.NewStyle().
		Foreground(Secondary).
		Bold(true).
		Align(lipgloss.Right)
	s.Selected = lipgloss.NewStyle().
		Foreground(Focused).
		Bold(false)
	t.Table.SetStyles(s)
	t.Color = Unfocused
	p := player.NewPlayer()
	go func() {
		messages := make(chan map[string]any, 10)
		p.Subscribe(messages)
		for msg := range messages {
			if eventType, ok := msg["event"]; ok {
				switch eventType {
				case "end-file":
					if msg["reason"] == "eof" { //"eof" & "stop"
						p := player.NewPlayer()
						if !p.IsPlaylistFinished() || len(t.Queue) > 0 {
							t.Queue = t.Queue[1:]
							t.Master.Mediabar.NowPlayingFallback = t.Queue[0]
						}
					}
				}
			}
		}
	}()
	return nil
}

func (t *Tracks) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// t.Table.SetWidth(msg.Width - ((msg.Width - 2) / 8) - 8)
		// t.Table.SetWidth(lipgloss.Width(t.Master.Libraries.View()))
		// t.Table.SetHeight(msg.Height - 7)
		width := t.Master.Width - lipgloss.Width(t.Master.Libraries.View()) - 2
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
		p := player.NewPlayer()
		switch msg.String() {
		case "esc":
			t.Unfocus()
		case "enter":
			clear(t.Queue)
			go func() {
				p.Stop()
				song := t.Items[t.Table.SelectedRow()[0]]
				p.Play(api.GetSongURL(song.Id))

				t.Master.Mediabar.NowPlayingFallback = t.Table.SelectedRow()[0]
			}()
		case "A":
			t.Queue = append(t.Queue, t.Table.SelectedRow()[0])
			go func() {
				song := t.Items[t.Table.SelectedRow()[0]]
				p.Play(api.GetSongURL(song.Id))

			}()
			return t, nil
		case "S":
			p.Skip()
		case "P":
			p.Previous()
		case "p":
			p.TogglePause()
		case "m":
			p.ToggleMute()
		case "shift+down":
			p.VolumeAdd(-5)
		case "shift+up":
			p.VolumeAdd(5)
		case "shift+left":
			p.SeekRelative(-5)
		case "shift+right":
			p.SeekRelative(5)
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

	t.Items = make(map[string]TrackInfo, len(tracks))
	t.ItemsOrganized = make([]table.Row, len(tracks))
	for i, track := range tracks {
		t.Items[track.Name] = TrackInfo{
			Id:        track.Id,
			Artists:   track.Artists,
			DurationS: track.FormatSeconds(),
		}
		t.ItemsOrganized[i] = table.Row{track.Name, strings.Join(track.Artists, ", "), track.FormatDuration()}
	}

	t.Table.SetRows(t.ItemsOrganized)
	t.Table.GotoTop()
}

func (t *Tracks) filterTracks(name string) {
	if len(name) == 0 {
		t.Table.SetRows(t.ItemsOrganized)
		t.Table.GotoTop()
		return
	}

	rows := make([]table.Row, 0)
	for i, track := range t.ItemsOrganized {
		if strings.Contains(track[0], name) {
			rows = append(rows, t.ItemsOrganized[i])
		}
	}
	t.Table.SetRows(rows)
	t.Table.GotoTop()
}

func FormatDurationSeconds(totalSeconds int) string {
	minutes := totalSeconds / 60
	seconds := totalSeconds % 60
	minutesF, secondsF := fmt.Sprintf("%d", minutes), fmt.Sprintf("%d", seconds)
	if minutes < 10 {
		minutesF = "0" + minutesF
	}
	if seconds < 10 {
		secondsF = "0" + secondsF
	}
	return minutesF + ":" + secondsF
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
