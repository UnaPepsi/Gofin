package models

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/UnaPepsi/gofin/api"
	"github.com/UnaPepsi/gofin/player"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
	"github.com/mattn/go-runewidth"
	overlay "github.com/rmhubbert/bubbletea-overlay"
)

type Styles struct {
	Header                lipgloss.Style
	Selected              lipgloss.Style
	SelectedTempIndicator lipgloss.Style
	Playing               lipgloss.Style
	Cell                  lipgloss.Style
}

type Column struct {
	Title string
	Width int
}

type Row []string

type Tracks struct {
	Viewport viewport.Model
	Columns  []Column
	Rows     []Row
	Data     []api.Item
	Styles
	Cursor  int
	Focused bool
	lipgloss.Color
	CurrentAlbum  string
	CurrentArtist string
	Sort          *TracksSort
	*Queue
	*Master
	SelectedIndicator int
	LastItemQueue     uint16
	Playlist          []string
}

func (t *Tracks) Init() tea.Cmd {
	t.SelectedIndicator = -1
	s := &t.Styles
	s.Header = lipgloss.NewStyle().
		Foreground(Secondary).
		Bold(true).
		Align(lipgloss.Left)
	s.Selected = lipgloss.NewStyle().
		Foreground(Focused)
	s.SelectedTempIndicator = lipgloss.NewStyle().
		Foreground(Green)
	s.Playing = lipgloss.NewStyle().
		Foreground(Secondary)
	s.Cell = lipgloss.NewStyle().
		PaddingRight(5)
	t.Color = Unfocused
	t.Sort = &TracksSort{Tracks: t}
	t.Sort.Init()
	t.Queue = &Queue{Tracks: t}
	t.Queue.Init()
	return nil
}

// mpv doesn't load every single song at once,
// it loads the first 2 and the next loads when the current finishes
// you can test this yourself, set a local http server, and load songs from it using mpv
func (t *Tracks) LoadSongs(start uint16) {
	p := player.NewPlayer()
	t.Playlist = t.Playlist[:0]

	for _, row := range t.Data[start:] {
		url := api.GetSongURL(row.Id)
		p.PlayAppend(url, row.Name)
		t.Playlist = append(t.Playlist, row.Name)
	}
	// load tracks behind `start` to complete a full album loop
	for _, row := range t.Data[:start] {
		url := api.GetSongURL(row.Id)
		p.PlayAppend(url, row.Name)
		t.Playlist = append(t.Playlist, row.Name)
	}
}

func (t *Tracks) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		width := t.Master.Width - lipgloss.Width(t.Master.Libraries.View()) - 2
		height := lipgloss.Height(t.Master.Libraries.View()) + lipgloss.Height(t.Master.Albums.View()) - 3
		t.Viewport.Width = width
		t.Viewport.Height = height

		durationWidth := lipgloss.Width("Duration")
		t.Columns = []Column{
			{Title: "Name", Width: (width - durationWidth) / 2},
			{Title: "Artists", Width: (width - durationWidth) / 2},
			{Title: "Duration", Width: durationWidth},
			{Title: "id", Width: 0},
			{Title: "index", Width: 0},
		}
		t.UpdateViewport()

		filter, _ := t.Sort.Update(msg)
		t.Sort = filter.(*TracksSort)
		return t, nil
	case tea.KeyMsg:
		if t.Sort.IsActive {
			filter, _ := t.Sort.Update(msg)
			t.Sort = filter.(*TracksSort)
			return t, nil
		}
		if t.Queue.IsActive {
			queue, _ := t.Queue.Update(msg)
			t.Queue = queue.(*Queue)
			return t, nil
		}
		p := player.NewPlayer()
		switch msg.String() {
		case "esc":
			t.SetFocus(false)
		case "k", "up":
			t.MoveUp(1)
		case "j", "down":
			t.MoveDown(1)
		case "g", "home":
			t.MoveUp(t.Cursor)
			t.UpdateViewport()
		case "G", "end":
			t.MoveDown(len(t.Rows))
			t.UpdateViewport()
		case "ctrl+d":
			t.MoveDown(t.Viewport.Height / 2)
		case "ctrl+u":
			t.MoveUp(t.Viewport.Height / 2)
		case "pgdown":
			t.MoveDown(t.Viewport.Height)
		case "pgup":
			t.MoveUp(t.Viewport.Height)
		case "enter":
			if len(t.Rows) == 0 {
				break
			}
			p.Stop()
			t.LastItemQueue = 0
			i := t.Cursor
			song := t.Rows[i]
			index, _ := strconv.Atoi(song[4])
			go func() {
				t.SelectedIndicator = i
				t.UpdateViewport()
				t.LoadSongs(uint16(index))
				t.SelectedIndicator = -1
				t.UpdateViewport()
			}()
		case "N":
			t.LastItemQueue++
			i := t.Cursor
			song := t.Rows[i]
			index, err := p.PlaylistPos()
			index++
			if err != nil {
				t.LastItemQueue--
				break
			}
			// if index < 0 {
			// 	t.Playlist = t.Playlist[:0]
			// 	t.Playlist = append(t.Playlist, song[0])
			// } else {
			// 	t.Playlist = InsertAt(t.Playlist, song[0], uint(index))
			// }
			t.Playlist = InsertAt(t.Playlist, song[0], uint(index))
			go func() {
				t.SelectedIndicator = i
				t.UpdateViewport()
				url := api.GetSongURL(song[3])
				p.PlayNext(url, song[0])
				t.SelectedIndicator = -1
				t.UpdateViewport()
			}()
		case "A":
			t.LastItemQueue++
			index := t.LastItemQueue
			pPos, err := p.PlaylistPos()
			pPos++
			if err != nil {
				t.LastItemQueue--
				break
			}
			//if we've already gone past the last item in queue
			if pPos > int(t.LastItemQueue) {
				index = uint16(pPos)
				t.LastItemQueue = index
			}
			i := t.Cursor
			song := t.Rows[i]
			if index > uint16(len(t.Playlist)) {
				t.Playlist = append(t.Playlist, song[0])
			} else {
				t.Playlist = InsertAt(t.Playlist, song[0], uint(index))
			}
			go func() {
				t.SelectedIndicator = i
				t.UpdateViewport()
				url := api.GetSongURL(song[3])
				p.PlayIndex(url, index, song[0])
				t.SelectedIndicator = -1
				t.UpdateViewport()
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
			t.Sort.IsActive = true
		case "q":
			t.Queue.UpdateViewport()
			t.Queue.IsActive = true
		}
	case tea.MouseMsg:
		if t.Sort.IsActive {
			filter, _ := t.Sort.Update(msg)
			t.Sort = filter.(*TracksSort)
			return t, nil
		}
		if t.Queue.IsActive {
			queue, _ := t.Queue.Update(msg)
			t.Queue = queue.(*Queue)
			return t, nil
		}
		switch msg.Button {
		case tea.MouseButtonLeft:
			if msg.Action != tea.MouseActionRelease {
				break
			}
			zTracks := zone.Get("tracks")
			_, mouseY := zTracks.Pos(msg)
			mouseY -= 2
			if mouseY > len(t.Rows)-1 || mouseY < 0 {
				break
			}
			i := mouseY + t.Viewport.YOffset
			t.Cursor = i
			t.UpdateViewport()

			t.LastItemQueue = 0
			song := t.Rows[i]
			index, _ := strconv.Atoi(song[4])
			go func() {
				t.SelectedIndicator = i
				t.UpdateViewport()
				p := player.NewPlayer()
				p.Stop()
				t.LoadSongs(uint16(index))
				t.SelectedIndicator = -1
				t.UpdateViewport()
			}()
		case tea.MouseButtonWheelDown:
			if zone.Get("tracks").InBounds(msg) || zone.Get("mediabar").InBounds(msg) {
				t.MoveDown(1)
			}
		case tea.MouseButtonWheelUp:
			if zone.Get("tracks").InBounds(msg) || zone.Get("mediabar").InBounds(msg) {
				t.MoveUp(1)
			}
		}
	}
	return t, nil
}

func (t *Tracks) View() string {
	view := t.headersView() + "\n" + t.Viewport.View()
	box := Div.
		BorderForeground(t.Color).
		Render(view)

	top := makeTopBorder("Tracks", lipgloss.Width(box), t.Color)
	lines := strings.Split(box, "\n")
	lines[0] = top

	out := strings.Join(lines, "\n")
	if t.Sort.IsActive {
		return overlay.Composite(zone.Mark("track_sort", t.Sort.View()), out, overlay.Center, overlay.Center, 0, 0)
	}
	if t.Queue.IsActive {
		return overlay.Composite(zone.Mark("track_queue", t.Queue.View()), out, overlay.Center, overlay.Center, 0, 0)
	}
	return out
}

func (t *Tracks) MoveDown(amount int) {
	t.Cursor = min(t.Cursor+amount, len(t.Data)-1)
	if t.Cursor >= t.Viewport.YOffset+t.Viewport.Height {
		t.Viewport.ScrollDown(amount)
	}
	t.UpdateViewport()
}

func (t *Tracks) MoveUp(amount int) {
	t.Cursor = max(t.Cursor-amount, 0)
	if t.Cursor < t.Viewport.YOffset {
		t.Viewport.ScrollUp(amount)
	}
	t.UpdateViewport()
}

func (t *Tracks) headersView() string {
	cols := make([]string, len(t.Columns))
	s := t.Styles.Header
	for i, col := range t.Columns {
		if col.Width <= 0 {
			continue
		}
		cell := s.Width(col.Width).MaxWidth(col.Width).Inline(true).
			Render(runewidth.Truncate(col.Title, col.Width, "..."))
		cols[i] = cell
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, cols...)
}

func (t *Tracks) renderRow(index int) string {
	cols := make([]string, len(t.Columns))
	row := t.Rows[index]
	for i, col := range t.Columns {
		if col.Width <= 0 {
			continue
		}
		cell := t.Styles.Cell.Width(col.Width).MaxWidth(col.Width).Inline(true).
			Render(runewidth.Truncate(row[i], col.Width-1, "..."))
		if i == 2 {
			cell = t.Styles.Cell.Width(col.Width).MaxWidth(col.Width).
				PaddingLeft(3). //Right-shift duration
				Render(runewidth.Truncate(row[i], col.Width-1, "..."))
		}
		if index == t.SelectedIndicator {
			cell = t.Styles.SelectedTempIndicator.Render(cell)
		} else if t.Cursor == index {
			cell = t.Styles.Selected.Render(cell)
		} else if row[3] == t.Master.Mediabar.NowPlayingId {
			cell = t.Styles.Playing.Render(cell)
		}
		cols[i] = cell
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, cols...)
}

func (t *Tracks) UpdateViewport() {
	rows := make([]string, len(t.Rows))
	for i := range t.Rows {
		rows[i] = t.renderRow(i)
	}
	t.Viewport.SetContent(lipgloss.JoinVertical(lipgloss.Left, rows...))
}

func (t *Tracks) filterTracks(name string) {
	name = strings.ToLower(name)
	rows := make([]Row, 0, len(t.Data))
	for i, track := range t.Data {
		if strings.Contains(strings.ToLower(track.Name), name) {
			rows = append(rows, Row{
				track.Name,
				strings.Join(track.Artists, ", "),
				track.FormatDuration(),
				track.Id,
				strconv.Itoa(i),
			},
			)
		}
	}
	t.Cursor = 0
	t.Rows = rows
	t.Viewport.GotoTop()
	t.UpdateViewport()
}

func (t *Tracks) reloadTracks() {
	if t.CurrentAlbum != "" {
		t.updateTracksByAlbum(t.CurrentAlbum)
	} else if t.CurrentArtist != "" {
		t.updateTracksByArtist(t.CurrentArtist)
	} else {
		t.updateTracksByFavorite()
	}
}

func (t *Tracks) updateTracksByAlbum(album string) {
	if album == "" {
		return
	}
	var err error
	t.Data, err = api.GetAlbumSongs(album, t.Sort.SortBy, t.Sort.SortOrder)
	if err != nil {
		log.Printf("Couldn't get tracks: %v", err.Error())
		return
	}
	t.CurrentAlbum = album
	t.CurrentArtist = ""
	t.refreshRowsData()
}

func (t *Tracks) updateTracksByArtist(artist string) {
	if artist == "" {
		return
	}
	var err error
	t.Data, err = api.GetArtistSongs(artist, t.Sort.SortBy, t.Sort.SortOrder)
	if err != nil {
		log.Printf("Couldn't get tracks: %v", err.Error())
		return
	}
	t.CurrentArtist = artist
	t.CurrentAlbum = ""
	t.refreshRowsData()
}

func (t *Tracks) updateTracksByFavorite() {
	var err error
	t.Data, err = api.GetOnlyFavoriteSongs(t.Sort.SortBy, t.Sort.SortOrder)
	if err != nil {
		log.Printf("Couldn't get tracks: %v", err.Error())
		return
	}
	t.CurrentArtist = ""
	t.CurrentAlbum = ""
	t.refreshRowsData()
}

func (t *Tracks) refreshRowsData() {
	t.Rows = make([]Row, len(t.Data))
	for i, track := range t.Data {
		t.Rows[i] = Row{
			track.Name,
			strings.Join(track.Artists, ", "),
			track.FormatDuration(),
			track.Id,
			strconv.Itoa(i),
		}
	}
	t.UpdateViewport()
	t.Viewport.GotoTop()
}

func (t *Tracks) SetFocus(b bool) {
	t.Focused = b
	if b {
		t.Color = Focused
	} else {
		t.Color = Unfocused
	}
}

func (t *Tracks) GetNameFromId(id string) string {
	for _, t := range t.Data {
		if t.Id == id {
			return t.Name
		}
	}
	return ""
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

func InsertAt[T any](slice []T, item T, index uint) []T {
	r := append([]T{item}, slice[index:]...)
	return append(slice[:index], r...)
}
