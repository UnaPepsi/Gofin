package models

import (
	"strings"

	"github.com/UnaPepsi/gofin/api"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
)

type Libraries struct {
	Viewport viewport.Model
	Cursor   int
	Color    lipgloss.Color
	Focused  bool
	Data     []api.Item
	Master   *Model
}

func (l *Libraries) Init() tea.Cmd {
	l.Color = Unfocused
	var err error
	l.Data, err = api.GetLibraries()
	if err != nil {
		return nil
	}

	var builder strings.Builder
	for i, lib := range l.Data {
		builder.WriteString(lib.Name)
		if i != len(l.Data)-1 { //avoid extra newline at the end of the list
			builder.WriteRune('\n')
		}
	}

	l.Viewport.SetContent(builder.String())
	return nil
}

func (l *Libraries) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		l.Viewport.Width = (l.Master.Width - 2) / 8
		l.Viewport.Height = (l.Master.Height - 2) / 4
	case tea.KeyMsg:
		if !l.Focused {
			return l, nil
		}
		switch msg.String() {
		case "esc":
			l.Unfocus()
		case "k", "up":
			if l.Cursor > 0 {
				l.Cursor--
				if l.Cursor < l.Viewport.YOffset {
					l.Viewport.ScrollUp(1)
				}
				return l, nil
			}
		case "j", "down":
			if l.Cursor < len(l.Data)-1 {
				l.Cursor++
				if l.Cursor >= l.Viewport.YOffset+l.Viewport.Height{
					l.Viewport.ScrollDown(1)
				}
				return l, nil
			}
		case "g":
			l.Cursor = 0
			l.Viewport.GotoTop()
		case "G":
			l.Cursor = len(l.Data) - 1
			l.Viewport.GotoBottom()
		case "enter":
			l.Master.Albums.updateAlbums(l.Data[l.Cursor].Id)
			l.Unfocus()
			l.Master.Albums.Focus()
			l.Master.Albums.Viewport.GotoTop()
		}
	case tea.MouseMsg:
		if msg.Action != tea.MouseActionRelease || msg.Button != tea.MouseButtonLeft {
			return l, nil
		}
		if zone.Get("libraries").InBounds(msg) {
			//TODO: get what item was clicked and select it
			// tea.MouseAction(tea.MouseButtonWheelDown) or something for scrolling
			l.Focus()
		} else {
			l.Unfocus()
		}
	}
	vp, cmd := l.Viewport.Update(msg)
	l.Viewport = vp
	return l, cmd
}

func (l *Libraries) View() string {
	view := l.Viewport.View()
	for i, lib := range l.Data {
		if l.Cursor == i {
			view = strings.Replace(view, lib.Name, FocusText.Render(lib.Name), i+1)
			// view = strings.Replace(view, fmt.Sprintf("%s%d",lib.Name,i),FocusText.Render(fmt.Sprintf("%s%d",lib.Name,i)),1)
			// builder.WriteString(lib.Name + "\n")
		}
	}
	box := Div.
		BorderForeground(l.Color).
		// Width((l.Master.Width - 2) / 8).
		// Height((l.Master.Height - 2) / 4).
		Render(view)

	top := makeTopBorder("Libraries", lipgloss.Width(box), l.Color)
	lines := strings.Split(box, "\n")
	lines[0] = top

	out := strings.Join(lines, "\n")
	return out
}

func (l *Libraries) Focus() {
	l.Focused = true
	l.Color = Focused
}
func (l *Libraries) Unfocus() {
	l.Focused = false
	l.Color = Unfocused
}
