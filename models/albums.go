package models

import (
	"strings"

	"github.com/UnaPepsi/gofin/api"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
)

type Albums struct {
	Viewport viewport.Model
	Cursor   int
	Color    lipgloss.Color
	Focused  bool
	Data     []api.Item
	Master   *Model
}

func (a *Albums) Init() tea.Cmd {
	a.Color = Unfocused
	return nil
}

func (a *Albums) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.Viewport.Width = (a.Master.Width - 2) / 8

		libHeight := lipgloss.Height(a.Master.Libraries.View())
		searchHeight := lipgloss.Height(a.Master.Search.View())
		height := a.Master.Height - 6 - (libHeight + searchHeight)

		a.Viewport.Height = (height)
		// view := a.View()
		// a.Viewport.Height = lipgloss.Height(view)
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			a.SetFocus(false)
		case "k", "up":
			a.MoveUp(1)
			return a, nil
		case "j", "down":
			a.MoveDown(1)
			return a, nil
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
			a.Master.Tracks.updateTracks(a.Data[a.Cursor].Id)
			a.Master.Tracks.CurrentAlbum = a.Data[a.Cursor].Id
			a.Master.Tracks.SetFocus(true)
		}
	case tea.MouseMsg:
		switch msg.Button {
		case tea.MouseButtonLeft:
			if msg.Action != tea.MouseActionRelease {
				break
			}
			zAlb := zone.Get("albums")
			_, mouseY := zAlb.Pos(msg)
			if mouseY > len(a.Data) {
				break
			}
			a.Cursor = mouseY - 1
			a.UpdateViewport()
			a.SetFocus(false)
			a.Master.Tracks.updateTracks(a.Data[a.Cursor].Id)
			a.Master.Tracks.CurrentAlbum = a.Data[a.Cursor].Id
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
	// libHeight := lipgloss.Height(a.Master.Libraries.View())
	// searchHeight := lipgloss.Height(a.Master.Search.View())
	// height := a.Master.Height - 4 - (libHeight + searchHeight)

	view := a.Viewport.View()
	box := Div.
		BorderForeground(a.Color).
		Render(view)

	top := makeTopBorder("Albums", lipgloss.Width(box), a.Color)
	lines := strings.Split(box, "\n")
	lines[0] = top

	out := strings.Join(lines, "\n")
	return out
}

func (a *Albums) MoveDown(amount int) {
	if a.Cursor < len(a.Data)-1 {
		a.Cursor += amount
		if a.Cursor >= a.Viewport.YOffset+a.Viewport.Height {
			a.Viewport.ScrollDown(1)
		}
	}
	a.UpdateViewport()
}

func (a *Albums) MoveUp(amount int) {
	if a.Cursor > 0 {
		a.Cursor -= amount
		if a.Cursor < a.Viewport.YOffset {
			a.Viewport.ScrollUp(1)
		}
	}
	a.UpdateViewport()
}

func (a *Albums) UpdateViewport() {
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
	var err error
	a.Data, err = api.GetAlbums(library, api.SortName, api.Ascending)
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
