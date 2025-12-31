package models

import (
	"fmt"
	"github.com/UnaPepsi/gofin/api"
	"github.com/UnaPepsi/gofin/player"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
	overlay "github.com/rmhubbert/bubbletea-overlay"
	"strings"
)

type Tracks struct {
	Table          *table.Model
	Color          lipgloss.Color
	Focused        bool
	ItemsOrganized []table.Row //to avoid tracks being shuffled when searching
	Master         *Model
	Filter         *TracksSort
	CurrentAlbum   string
}

type TrackInfo struct {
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
		Bold(true).
		Align(lipgloss.Right).
		PaddingRight(1)
	s.Selected = lipgloss.NewStyle().
		Foreground(Focused).
		Bold(false)
	s.Cell = lipgloss.NewStyle().
		PaddingRight(1)
	t.Table.SetStyles(s)
	t.Color = Unfocused
	t.Filter = &TracksSort{Tracks: t}
	t.Filter.Init()
	return nil
}

// mpv doesn't load every single song at once,
// it loads the first 2 and the next loads when the current finishes
// you can test this yourself, set a local http server, and load songs from it using mpv
func (t *Tracks) LoadSongs(start uint16) {
	p := player.NewPlayer()

	// last song, without this, pressing enter on the last song doesn't load anything after since this is the last item
	// skip if theres only 1 song, otherwise this would result in an infinite recursion
	if len(t.ItemsOrganized)-1 <= int(start) && len(t.ItemsOrganized) != 1 {
		row := t.ItemsOrganized[start]
		url := api.GetSongURL(row[3])
		p.PlayAppend(url)
		t.LoadSongs(0)
	}
	for _, row := range t.ItemsOrganized[start:] {
		url := api.GetSongURL(row[3])
		p.PlayAppend(url)
	}
}

func (t *Tracks) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		width := t.Master.Width - lipgloss.Width(t.Master.Libraries.View()) - 2
		height := lipgloss.Height(t.Master.Libraries.View()) + lipgloss.Height(t.Master.Albums.View()) - 2
		t.Table.SetWidth(width)
		t.Table.SetHeight(height)

		durationWidth := lipgloss.Width("Duration")
		columns := []table.Column{
			{Title: "Name", Width: (width-durationWidth)/2 - 1},
			{Title: "Artists", Width: (width-durationWidth)/2 - 2},
			{Title: "Duration", Width: durationWidth},
			{Title: "id", Width: 0},
		}
		t.Table.SetColumns(columns)

		filter, _ := t.Filter.Update(msg)
		t.Filter = filter.(*TracksSort)
		return t, nil
	case tea.KeyMsg:
		if t.Filter.IsActive {
			filter, _ := t.Filter.Update(msg)
			t.Filter = filter.(*TracksSort)
			return t, nil
		}
		p := player.NewPlayer()
		switch msg.String() {
		case "esc":
			t.SetFocus(false)
		case "enter":
			p.Stop()
			id := t.Table.SelectedRow()[3]
			var index uint16
			for i, row := range t.ItemsOrganized {
				if row[3] == id {
					index = uint16(i)
					break
				}
			}
			go func() {
				t.LoadSongs(index)
			}()
		case "N":
			song := t.Table.SelectedRow()
			go func() {
				url := api.GetSongURL(song[3])
				p.PlayNext(url)
			}()
		case "A":
			song := t.Table.SelectedRow()
			go func() {
				url := api.GetSongURL(song[3])
				p.PlayAppend(url)
			}()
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
		case "f":
			t.Filter.IsActive = true
			return t, nil //f moves table down
		}
	case tea.MouseMsg:
		switch msg.Button {
		case tea.MouseButtonLeft:
			if msg.Action != tea.MouseActionRelease {
				break
			}
				//TODO: get what item was clicked and select it
		case tea.MouseButtonWheelDown:
			if zone.Get("tracks").InBounds(msg) || zone.Get("mediabar").InBounds(msg) {
				t.Table.MoveDown(1)
			}
		case tea.MouseButtonWheelUp:
			if zone.Get("tracks").InBounds(msg) || zone.Get("mediabar").InBounds(msg) {
				t.Table.MoveUp(1)
			}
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
	if t.Filter.IsActive {
		return overlay.Composite(t.Filter.View(), out, overlay.Center, overlay.Center, 0, 0)
	}
	return out
}

func (t *Tracks) updateTracks(album string) {
	if album == "" {
		return
	}
	tracks, err := api.GetSongs(album, t.Filter.SortBy, t.Filter.SortOrder)
	if err != nil {
		return
	}

	t.ItemsOrganized = make([]table.Row, len(tracks))
	for i, track := range tracks {
		t.ItemsOrganized[i] = table.Row{track.Name, strings.Join(track.Artists, ", "), track.FormatDuration(), track.Id}
	}

	t.Table.SetRows(t.ItemsOrganized)
	t.Table.GotoTop()
}

func (t *Tracks) reloadTracks() {
	t.updateTracks(t.CurrentAlbum)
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

func (t *Tracks) GetNameFromId(id string) string {
	for _, row := range t.ItemsOrganized {
		if row[3] == id {
			return row[0]
		}
	}
	return ""
}

func (t *Tracks) SetFocus(b bool) {
	t.Focused = b
	if b {
		t.Color = Focused
		t.Table.Focus()
	} else {
		t.Color = Unfocused
		t.Table.Blur()
	}
}
