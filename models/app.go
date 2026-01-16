package models

import (
	"strings"

	"github.com/UnaPepsi/gofin/api"
	"github.com/UnaPepsi/gofin/player"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
	"github.com/mattn/go-runewidth"
)

const (
	Focused   lipgloss.Color = lipgloss.Color("#00AED9")
	Secondary lipgloss.Color = lipgloss.Color("#5AC9E2")
	Unfocused lipgloss.Color = lipgloss.Color("240")
	Red       lipgloss.Color = lipgloss.Color("#FF5555")
	Green     lipgloss.Color = lipgloss.Color("#7CFC00")
)

var (
	Div       = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder())
	FocusText = lipgloss.NewStyle().Foreground(Focused)
)

type Master struct {
	Width  int
	Height int
	*Search
	*Libraries
	*Albums
	*Tracks
	*Mediabar
}

func (m *Master) Init() tea.Cmd {
	return tea.Batch(
		m.Search.Init(),
		m.Libraries.Init(),
		m.Albums.Init(),
		m.Tracks.Init(),
		m.Mediabar.Init(),
	)
}

func (m *Master) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			if m.NowPlayingId != "" {
				api.ReportPlayback(m.NowPlayingId, uint(m.CurrentSecond), api.Stopped, m.Paused, m.Muted)
			}
			player.NewPlayer().Stop()
			return m, tea.Quit
		case "/":
			if !m.Search.TextInput.Focused() {
				m.Search.SetFocus(true)
				m.Albums.SetFocus(false)
				m.Libraries.SetFocus(false)
				m.Tracks.SetFocus(false)
				return m, textinput.Blink
			}
		case "l":
			if !m.Search.TextInput.Focused() {
				m.Libraries.SetFocus(true)
				m.Albums.SetFocus(false)
				m.Tracks.SetFocus(false)
			}
		case "a":
			if !m.Search.TextInput.Focused() {
				m.Albums.SetFocus(true)
				m.Libraries.SetFocus(false)
				m.Tracks.SetFocus(false)
			}
		case "t":
			if !m.Search.TextInput.Focused() {
				m.Tracks.SetFocus(true)
				m.Albums.SetFocus(false)
				m.Libraries.SetFocus(false)
			}
		case "c":
			if !m.Search.TextInput.Focused() {
				m.Search.TextInput.Reset()
				m.Tracks.filterTracks("")
			}
		}
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, m.updateAll(msg)
	case tea.MouseMsg:
		if msg.Action == tea.MouseActionRelease && msg.Button == tea.MouseButtonLeft {
			m.Libraries.SetFocus(zone.Get("libraries").InBounds(msg))
			m.Albums.SetFocus(zone.Get("albums").InBounds(msg))
			m.Search.SetFocus(zone.Get("search").InBounds(msg))
			m.Tracks.SetFocus(zone.Get("tracks").InBounds(msg) || zone.Get("mediabar").InBounds(msg))
		}
	}
	// return m, tea.Batch(cmds[:]...)
	return m, m.updateFocusedOnly(msg)
}

func (m *Master) updateFocusedOnly(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch {
	case m.Libraries.Focused:
		_, cmd = m.Libraries.Update(msg)
	case m.Albums.Focused:
		_, cmd = m.Albums.Update(msg)
	case m.Tracks.Focused:
		_, cmd = m.Tracks.Update(msg)
	case m.Search.TextInput.Focused():
		_, cmd = m.Search.Update(msg)
	}

	updated, mbCmd := m.Mediabar.Update(msg)
	m.Mediabar = updated
	return tea.Batch(cmd, mbCmd)
}

func (m *Master) updateAll(msg tea.Msg) tea.Cmd {
	cmds := make([]tea.Cmd, 5)
	var cmd tea.Cmd
	_, cmd = m.Libraries.Update(msg)
	cmds[0] = cmd
	_, cmd = m.Albums.Update(msg)
	cmds[1] = cmd
	_, cmd = m.Tracks.Update(msg)
	cmds[2] = cmd
	_, cmd = m.Search.Update(msg)
	cmds[3] = cmd
	_, cmd = m.Mediabar.Update(msg)
	cmds[4] = cmd
	return tea.Batch(cmds...)
}

func (m *Master) View() string {
	return zone.Scan(
		lipgloss.JoinVertical(
			lipgloss.Left,
			zone.Mark("search", m.Search.View()),
			lipgloss.JoinHorizontal(
				lipgloss.Top,
				lipgloss.JoinVertical(
					lipgloss.Left,
					zone.Mark("libraries", m.Libraries.View()),
					zone.Mark("albums", m.Albums.View()),
				),
				zone.Mark("tracks", m.Tracks.View()),
			),
			zone.Mark("mediabar", m.Mediabar.View()),
		),
	)
}

func MainModel() *Master {
	m := &Master{
		Search:    &Search{},
		Libraries: &Libraries{},
		Albums:    &Albums{},
		Tracks:    &Tracks{},
		Mediabar:  &Mediabar{},
	}
	m.Albums.Master = m
	m.Libraries.Master = m
	m.Search.Master = m
	m.Tracks.Master = m
	m.Mediabar.Master = m
	return m
}

func makeTopBorder(title string, totalWidth int, color lipgloss.Color) string {
	totalWidth-- //offset of 1 fixes it idk
	if len(title) == 0 {
		title = "╭─"
	} else {
		title = "╭─ " + title + " "
	}
	title = runewidth.Truncate(title, totalWidth, "─")
	titleWidth := lipgloss.Width(title)
	right := strings.Repeat("─", max(totalWidth-titleWidth, 0)) + "╮"
	return lipgloss.NewStyle().Foreground(color).Render(title + right)
}

func makeTopBorderCentered(title string, totalWidth int, color lipgloss.Color) string {
	title = " " + title + " "
	titleWidth := lipgloss.Width(title)

	remaining := max(totalWidth-titleWidth-2, 0)
	leftCount := remaining / 2
	rightCount := remaining - leftCount

	left := "╭" + strings.Repeat("─", leftCount)
	right := strings.Repeat("─", rightCount) + "╮"
	return lipgloss.NewStyle().
		Foreground(color).
		Render(left + title + right)
}
