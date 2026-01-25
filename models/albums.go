package models

import (
	"strings"

	"github.com/UnaPepsi/gofin/api"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
)

type AlbumType uint

const (
	Album AlbumType = iota
	Artist
)

type Albums struct {
	Viewport viewport.Model
	Cursor   int
	Color    lipgloss.Color
	Focused  bool
	Data     []api.Item
	Rows     []api.Item
	AlbumType
	*Master
	CurrentLibrary string
}

func (a *Albums) Init() tea.Cmd {
	a.Color = Unfocused
	a.AlbumType = Album
	return nil
}

func (a *Albums) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.Viewport.Width = (a.Master.Width - 2) / 8

		libHeight := lipgloss.Height(a.Master.Libraries.View())
		searchHeight := lipgloss.Height(a.Master.Search.View())
		height := a.Master.Height - 6 - (libHeight + searchHeight)

		a.Viewport.Height = height
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			a.SetFocus(false)
		case "k", "up":
			a.MoveUp(1)
		case "j", "down":
			a.MoveDown(1)
		case "ctrl+d":
			a.MoveDown(a.Viewport.Height / 2)
		case "ctrl+u":
			a.MoveUp(a.Viewport.Height / 2)
		case "g", "home":
			a.Cursor = 0
			a.Viewport.GotoTop()
			a.UpdateViewport()
		case "G", "end":
			a.Cursor = len(a.Data) - 1
			a.Viewport.GotoBottom()
			a.UpdateViewport()
		case "enter":
			if len(a.Rows) == 0 {
				break
			}
			a.SetFocus(false)
			switch a.AlbumType {
			case Album:
				a.updateTracksByAlbum(a.Rows[a.Cursor].Id)
			case Artist:
				a.updateTracksByArtist(a.Rows[a.Cursor].Id)
			}
			a.Tracks.SetFocus(true)
		case "right", "tab":
			switch a.AlbumType {
			case Album:
				a.AlbumType = Artist
			case Artist:
				a.AlbumType = Album
			}
			a.updateAlbums(a.CurrentLibrary)
		}
	case tea.MouseMsg:
		switch msg.Button {
		case tea.MouseButtonLeft:
			if msg.Action != tea.MouseActionRelease {
				break
			}
			if len(a.Rows) == 0 {
				break
			}
			zAlb := zone.Get("albums")
			_, mouseY := zAlb.Pos(msg)
			mouseY--
			if mouseY > len(a.Data)-1 || mouseY < 0 {
				break
			}
			a.Cursor = mouseY + a.Viewport.YOffset
			a.UpdateViewport()
			a.SetFocus(false)
			switch a.AlbumType {
			case Album:
				a.updateTracksByAlbum(a.Data[a.Cursor].Id)
			case Artist:
				a.updateTracksByArtist(a.Data[a.Cursor].Id)
			}
			a.Master.Tracks.SetFocus(true)
		case tea.MouseButtonWheelDown:
			a.MoveDown(1)
		case tea.MouseButtonWheelUp:
			a.MoveUp(1)
		}
	}
	return a, nil
}

func (a *Albums) View() string {
	view := a.Viewport.View()
	box := Div.
		BorderForeground(a.Color).
		Render(view)

	var title string
	switch a.AlbumType {
	case Album:
		title = "Albums ->"
	case Artist:
		title = "Artists ->"
	}
	top := makeTopBorder(title, lipgloss.Width(box), a.Color)
	lines := strings.Split(box, "\n")
	lines[0] = top

	out := strings.Join(lines, "\n")
	return out
}

func (a *Albums) MoveDown(amount int) {
	a.Cursor = min(a.Cursor+amount, len(a.Rows)-1)
	if a.Cursor >= a.Viewport.YOffset+a.Viewport.Height {
		a.Viewport.ScrollDown(amount)
	}
	a.UpdateViewport()
}

func (a *Albums) MoveUp(amount int) {
	a.Cursor = max(a.Cursor-amount, 0)
	if a.Cursor < a.Viewport.YOffset {
		a.Viewport.ScrollUp(amount)
	}
	a.UpdateViewport()
}

func (a *Albums) UpdateViewport() {
	var builder strings.Builder
	for i, alb := range a.Rows {
		if i == a.Cursor {
			builder.WriteString(FocusText.Render(alb.Name))
		} else {
			builder.WriteString(alb.Name)
		}
		if i != len(a.Data)-1 { //avoid extra newline at the end of the list
			builder.WriteRune('\n')
		}

	}
	a.Viewport.SetContent(builder.String())
}

func (a *Albums) updateAlbums(library string) {
	a.CurrentLibrary = library
	var err error
	switch a.AlbumType {
	case Album:
		a.Data, err = api.GetAlbums(library, api.SortName, api.Ascending)
	case Artist:
		a.Data, err = api.GetArtists(library, api.SortName, api.Ascending)
	}
	if err != nil {
		return
	}
	a.filterAlbums(a.TextInput.Value())
}

func (a *Albums) SetFocus(b bool) {
	a.Focused = b
	if b {
		a.Color = Focused
	} else {
		a.Color = Unfocused
	}
}

func (a *Albums) filterAlbums(name string) {
	name = strings.ToLower(name)
	rows := make([]api.Item, 0, len(a.Data))
	for _, album := range a.Data {
		if strings.Contains(strings.ToLower(album.Name), name) {
			rows = append(rows, album)
		}
	}
	a.Rows = rows
	a.Viewport.GotoTop()
	a.Cursor = 0
	a.UpdateViewport()
}
