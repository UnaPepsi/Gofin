package models

import (
	"log"
	"strings"

	"github.com/UnaPepsi/gofin/api"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
)

type LibraryType uint

const (
	Library LibraryType = iota
	Favorite
)

type Libraries struct {
	Viewport viewport.Model
	Cursor   int
	Color    lipgloss.Color
	Focused  bool
	Data     []api.Item
	Rows     []api.Item
	LibraryType
	*Master
}

func (l *Libraries) Init() tea.Cmd {
	l.SetFocus(true)
	l.updateLibrary()
	return nil
}

func (l *Libraries) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		l.Viewport.Width = (l.Master.Width - 2) / 8
		l.Viewport.Height = (l.Master.Height - 2) / 4
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			l.SetFocus(false)
		case "k", "up":
			l.MoveUp(1)
		case "j", "down":
			l.MoveDown(1)
		case "ctrl+d":
			l.MoveDown(l.Viewport.Height / 2)
		case "ctrl+u":
			l.MoveUp(l.Viewport.Height / 2)
		case "g", "home":
			l.Cursor = 0
			l.Viewport.GotoTop()
			l.UpdateViewport()
		case "G", "end":
			l.Cursor = len(l.Data) - 1
			l.Viewport.GotoBottom()
			l.UpdateViewport()
		case "enter":
			l.SetFocus(false)
			switch l.LibraryType {
			case Library:
				if len(l.Rows) == 0 {
					break
				}
				l.Master.Albums.updateAlbums(l.Rows[l.Cursor].Id)
				l.Master.Albums.SetFocus(true)
				l.Master.Albums.Viewport.GotoTop()
			case Favorite:
				l.updateTracksByFavorite()
			}
		case "right", "tab":
			switch l.LibraryType {
			case Library:
				l.LibraryType = Favorite
			case Favorite:
				l.LibraryType = Library
			}
			l.updateLibrary()
		}
	case tea.MouseMsg:
		switch msg.Button {
		case tea.MouseButtonLeft:
			if msg.Action != tea.MouseActionRelease {
				break
			}
			if len(l.Rows) == 0 {
				break
			}
			zLib := zone.Get("libraries")
			_, mouseY := zLib.Pos(msg)
			mouseY--
			if l.LibraryType == Favorite && mouseY == 0 {
				l.updateTracksByFavorite()
				break
			}
			if mouseY > len(l.Data)-1 || mouseY < 0 {
				break
			}
			l.Cursor = mouseY + l.Viewport.YOffset
			l.UpdateViewport()
			l.SetFocus(false)
			l.Master.Albums.updateAlbums(l.Data[l.Cursor].Id)
			l.Master.Albums.SetFocus(true)
		case tea.MouseButtonWheelDown:
			l.MoveDown(1)
		case tea.MouseButtonWheelUp:
			l.MoveUp(1)
		}
	}
	vp, cmd := l.Viewport.Update(msg)
	l.Viewport = vp
	return l, cmd
}

func (l *Libraries) View() string {
	view := l.Viewport.View()
	box := Div.
		BorderForeground(l.Color).
		Render(view)

	var title string
	switch l.LibraryType {
	case Library:
		title = "Library ->"
	case Favorite:
		title = "Favorites ->"
	}
	top := makeTopBorder(title, lipgloss.Width(box), l.Color)
	lines := strings.Split(box, "\n")
	lines[0] = top

	out := strings.Join(lines, "\n")
	return out
}

func (t *Libraries) MoveDown(amount int) {
	t.Cursor = min(t.Cursor+amount, len(t.Rows)-1)
	if t.Cursor >= t.Viewport.YOffset+t.Viewport.Height {
		t.Viewport.ScrollDown(amount)
	}
	t.UpdateViewport()
}

func (t *Libraries) MoveUp(amount int) {
	t.Cursor = max(t.Cursor-amount, 0)
	if t.Cursor < t.Viewport.YOffset {
		t.Viewport.ScrollUp(amount)
	}
	t.UpdateViewport()
}

func (l *Libraries) UpdateViewport() {
	if l.LibraryType == Favorite {
		l.Viewport.SetContent(FocusText.Render("Favorites"))
		return
	}
	var builder strings.Builder
	for i, lib := range l.Rows {
		if i == l.Cursor {
			builder.WriteString(FocusText.Render(lib.Name))
		} else {
			builder.WriteString(lib.Name)
		}
		if i != len(l.Data)-1 { //avoid extra newline at the end of the list
			builder.WriteRune('\n')
		}

	}
	l.Viewport.SetContent(builder.String())
}

func (l *Libraries) SetFocus(b bool) {
	l.Focused = b
	if b {
		l.Color = Focused
	} else {
		l.Color = Unfocused
	}
}

func (l *Libraries) updateLibrary() {
	var err error
	switch l.LibraryType {
	case Library:
		l.Data, err = api.GetLibraries()
	case Favorite:
		l.Data = []api.Item{
			{Name: "Favorites"},
		}
	}
	if err != nil {
		log.Printf("Could not get libraries: %v\n", err.Error())
		return
	}
	l.filterLibraries(l.TextInput.Value())
}

func (l *Libraries) filterLibraries(name string) {
	name = strings.ToLower(name)
	rows := make([]api.Item, 0, len(l.Data))
	for _, library := range l.Data {
		if strings.Contains(strings.ToLower(library.Name), name) {
			rows = append(rows, library)
		}
	}
	l.Rows = rows
	l.Viewport.GotoTop()
	l.Cursor = 0
	l.UpdateViewport()
}
