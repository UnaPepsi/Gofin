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
	overlay "github.com/rmhubbert/bubbletea-overlay"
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
	*About
}

func (m *Master) Init() tea.Cmd {
	return tea.Batch(
		m.Search.Init(),
		m.Libraries.Init(),
		m.Albums.Init(),
		m.Tracks.Init(),
		m.Mediabar.Init(),
		m.About.Init(),
	)
}

func (m *Master) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		p := player.NewPlayer()
		if m.About.IsActive && msg.String() != "ctrl+c" {
			_, cmd := m.About.Update(msg)
			return m, cmd
		}
		switch msg.String() {
		case "ctrl+c":
			if m.NowPlayingId != "" && (m.About.Settings>>2)&1 == 1 {
				api.ReportPlayback(m.NowPlayingId, uint(m.CurrentSecond), api.Stopped, m.Paused, m.Muted)
			}
			p.Stop()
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
				m.Libraries.filterLibraries("")
				m.Albums.filterAlbums("")
			}
		case "?":
			if !m.Search.TextInput.Focused() {
				m.About.IsActive = !m.About.IsActive
				return m, nil
			}
		case "S":
			if !m.Search.TextInput.Focused() {
				p.Skip()
			}
		case "P":
			if !m.Search.TextInput.Focused() {
				p.Previous()
			}
		case "p":
			if !m.Search.TextInput.Focused() && !m.Queue.IsActive {
				p.TogglePause()
			}
		case "m":
			if !m.Search.TextInput.Focused() {
				p.ToggleMute()
			}
		case "shift+down":
			if !m.Search.TextInput.Focused() {
				p.VolumeAdd(-5)
			}
		case "shift+up":
			if !m.Search.TextInput.Focused() {
				p.VolumeAdd(5)
			}
		case "shift+left":
			if !m.Search.TextInput.Focused() {
				p.SeekRelative(-5)
			}
		case "shift+right":
			if !m.Search.TextInput.Focused() {
				p.SeekRelative(5)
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
	return m, m.updateFocusedOnly(msg)
}

func (m *Master) updateFocusedOnly(msg tea.Msg) tea.Cmd {
	cmd := make([]tea.Cmd, 3)
	if m.About.IsActive {
		_, cmd[2] = m.About.Update(msg)
	} else {
		switch {
		case m.Libraries.Focused:
			_, cmd[0] = m.Libraries.Update(msg)
		case m.Albums.Focused:
			_, cmd[0] = m.Albums.Update(msg)
		case m.Tracks.Focused:
			_, cmd[0] = m.Tracks.Update(msg)
		case m.Search.TextInput.Focused():
			_, cmd[0] = m.Search.Update(msg)
		}
	}

	var mb *Mediabar
	mb, cmd[1] = m.Mediabar.Update(msg)
	m.Mediabar = mb
	return tea.Batch(cmd...)
}

func (m *Master) updateAll(msg tea.Msg) tea.Cmd {
	cmds := make([]tea.Cmd, 6)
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
	_, cmd = m.About.Update(msg)
	cmds[5] = cmd
	return tea.Batch(cmds...)
}

func (m *Master) View() string {
	out := zone.Scan(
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
	if m.About.IsActive {
		return overlay.Composite(m.About.View(), out, overlay.Center, overlay.Center, 0, 0)
	}
	return out
}

func MainModel() *Master {
	m := &Master{
		Search:    &Search{},
		Libraries: &Libraries{},
		Albums:    &Albums{},
		Tracks:    &Tracks{},
		Mediabar:  &Mediabar{},
		About:     &About{},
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
