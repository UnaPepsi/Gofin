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
		if !a.Focused {
			return a, nil
		}
		switch msg.String() {
		case "esc":
			a.Unfocus()
		case "k", "up":
			if a.Cursor > 0 {
				a.Cursor--
				if a.Cursor < a.Viewport.YOffset {
					a.Viewport.ScrollUp(1)
				}
			}
			a.UpdateViewport()
			return a, nil
		case "j", "down":
			if a.Cursor < len(a.Data)-1 {
				a.Cursor++
				if a.Cursor >= a.Viewport.YOffset+a.Viewport.Height {
					a.Viewport.ScrollDown(1)
				}
			}
			a.UpdateViewport()
			return a, nil
		case "g":
			a.Cursor = 0
			a.Viewport.GotoTop()
		case "G":
			a.Cursor = len(a.Data) - 1
			a.Viewport.GotoBottom()
		case "enter":
			a.Unfocus()
			a.Master.Tracks.updateTracks(a.Data[a.Cursor].Id)
			a.Master.Tracks.CurrentAlbum = a.Data[a.Cursor].Id
			a.Master.Tracks.Focus()
		}
	case tea.MouseMsg:
		if msg.Action != tea.MouseActionRelease || msg.Button != tea.MouseButtonLeft {
			return a, nil
		}
		if zone.Get("albums").InBounds(msg) {
			//TODO: get what item was clicked and select it
			// tea.MouseAction(tea.MouseButtonWheelDown) or something for scrolling
			a.Focus()
		} else {
			a.Unfocus()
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

func (a *Albums) Focus() {
	a.Focused = true
	a.Color = Focused
}
func (a *Albums) Unfocus() {
	a.Focused = false
	a.Color = Unfocused
}
