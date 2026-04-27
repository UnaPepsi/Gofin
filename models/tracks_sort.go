package models

import (
	"strings"
	"unicode"

	"github.com/UnaPepsi/gofin/api"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
)

type TracksSort struct {
	IsActive    bool
	SortBy      api.SortBy
	SortOrder   api.SortOrder
	Viewport    viewport.Model
	Cursor      int
	Tracks      *Tracks
	SortOptions []string
	style       lipgloss.Style
}

func (ts *TracksSort) Init() tea.Cmd {
	//TODO: set preferences in .env
	ts.SortBy = api.Name
	ts.SortOrder = api.Descending
	ts.SortOptions = api.SortByStrings()
	ts.UpdateViewport()

	ts.style = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		Padding(0, 1).
		Align(lipgloss.Center, lipgloss.Center).
		BorderForeground(Secondary)
	return nil
}

func (ts *TracksSort) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		ts.UpdateViewport()
	case tea.KeyMsg:
		switch msg.String() {
		case "k", "up":
			ts.MoveUp(1)
		case "j", "down":
			ts.MoveDown(1)
		case "g":
			ts.Cursor = 0
			ts.Viewport.GotoTop()
			ts.UpdateViewport()
		case "G":
			ts.Cursor = len(ts.SortOptions) - 1
			ts.Viewport.GotoBottom()
			ts.UpdateViewport()
		case "enter":
			ts.SortBy, _ = api.SortByString(ts.SortOptions[ts.Cursor])
			ts.Tracks.reloadTracks()
			ts.IsActive = false
		case "A", "left":
			ts.SortOrder = api.Ascending
		case "D", "right":
			ts.SortOrder = api.Descending
		case "f", "escape":
			ts.IsActive = false
		}
	case tea.MouseMsg:
		switch msg.Button {
		case tea.MouseButtonLeft:
			if msg.Action != tea.MouseActionRelease {
				break
			}
			zFilter := zone.Get("track_sort")
			_, mouseY := zFilter.Pos(msg)
			if mouseY > len(ts.SortOptions) || mouseY <= 0 {
				break
			}
			ts.SortBy, _ = api.SortByString(ts.SortOptions[mouseY-1])
			ts.Tracks.reloadTracks()
			ts.IsActive = false
		case tea.MouseButtonWheelDown:
			ts.MoveDown(1)
		case tea.MouseButtonWheelUp:
			ts.MoveUp(1)
		}
	}
	return ts, nil
}

func (ts *TracksSort) UpdateViewport() {
	var widest int
	var builder strings.Builder
	for i, op := range ts.SortOptions {
		op = addSpaceUpper(op)
		if w := lipgloss.Width(op); w > widest {
			widest = w
		}
		if i == ts.Cursor {
			builder.WriteString(FocusText.Render(op))
		} else {
			builder.WriteString(op)
		}
		if i != len(ts.SortOptions)-1 { //avoid extra newline at the end of the list
			builder.WriteRune('\n')
		}

	}
	ts.Viewport.Height = min(len(ts.SortOptions), ts.Tracks.Viewport.Height-2)
	ts.Viewport.Width = widest
	ts.Viewport.SetContent(builder.String())
}

func (ts *TracksSort) MoveDown(amount int) {
	if ts.Cursor < len(ts.SortOptions)-1 {
		ts.Cursor += amount
		if ts.Cursor >= ts.Viewport.YOffset+ts.Viewport.Height {
			ts.Viewport.ScrollDown(1)
		}
	}
	ts.UpdateViewport()
}

func (ts *TracksSort) MoveUp(amount int) {
	if ts.Cursor > 0 {
		ts.Cursor -= amount
		if ts.Cursor < ts.Viewport.YOffset {
			ts.Viewport.ScrollUp(1)
		}
	}
	ts.UpdateViewport()
}

func (ts *TracksSort) View() string {
	box := ts.style.Render(ts.Viewport.View())
	top := makeTopBorderCentered("Sort Tracks", lipgloss.Width(box), Secondary)
	lines := strings.Split(box, "\n")
	lines[0] = top

	sortOut := strings.Join(lines, "\n")

	asc := "(A)scending "
	desc := "(D)escending"
	if ts.SortOrder == api.Ascending {
		asc = FocusText.Render(asc)
	} else {
		desc = FocusText.Render(desc)
	}
	ascDescOut := ts.style.Render(
		lipgloss.JoinHorizontal(lipgloss.Center, asc, desc),
	)

	render := lipgloss.Place(
		ts.Viewport.Width,
		ts.Viewport.Height,
		lipgloss.Center,
		lipgloss.Center,
		lipgloss.JoinVertical(
			lipgloss.Center,
			sortOut, ascDescOut,
		),
	)
	return render
}

func addSpaceUpper(s string) string {
	//https://stackoverflow.com/a/33264434
	var builder strings.Builder
	for i, c := range s {
		if unicode.IsUpper(c) && i != 0 {
			builder.WriteRune(' ')
		}
		builder.WriteRune(c)
	}
	return builder.String()
}
