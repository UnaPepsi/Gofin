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
	Favorite
)

type Albums struct {
	Viewport viewport.Model
	Cursor   int
	Color    lipgloss.Color
	Focused  bool
	Data     []api.Item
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
			a.SetFocus(false)
			switch a.AlbumType {
			case Album:
				a.updateTracksByAlbum(a.Data[a.Cursor].Id)
			case Artist:
				a.updateTracksByArtist(a.Data[a.Cursor].Id)
			case Favorite:
				a.updateTracksByFavorite()
			}
			a.Master.Tracks.SetFocus(true)
		case "right", "l", "tab":
			if a.AlbumType >= Favorite {
				a.AlbumType = Album
			} else {
				a.AlbumType++
			}
			a.updateAlbums(a.CurrentLibrary)
		case "left", "h", "shift+tab":
			if a.AlbumType <= 0 {
				a.AlbumType = Favorite
			} else {
				a.AlbumType--
			}
			a.updateAlbums(a.CurrentLibrary)
		}
	case tea.MouseMsg:
		switch msg.Button {
		case tea.MouseButtonLeft:
			if msg.Action != tea.MouseActionRelease {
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
			case Favorite:
				a.updateTracksByFavorite()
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
		title = "Albums <->"
	case Artist:
		title = "Artists <->"
	case Favorite:
		title = "Favorites <->"
	}
	top := makeTopBorder(title, lipgloss.Width(box), a.Color)
	lines := strings.Split(box, "\n")
	lines[0] = top

	out := strings.Join(lines, "\n")
	return out
}

func (a *Albums) MoveDown(amount int) {
	a.Cursor = min(a.Cursor+amount, len(a.Data)-1)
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
	if a.AlbumType == Favorite {
		a.Viewport.SetContent(FocusText.Render("Favorites"))
		return
	}
	var builder strings.Builder
	for i, alb := range a.Data {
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
	case Favorite:
		a.Data = []api.Item{
			{Name: "Favorites"},
		}
	}
	if err != nil {
		return
	}
	a.Cursor = 0
	a.UpdateViewport()
}

func (a *Albums) SetFocus(b bool) {
	a.Focused = b
	if b {
		a.Color = Focused
	} else {
		a.Color = Unfocused
	}
}
