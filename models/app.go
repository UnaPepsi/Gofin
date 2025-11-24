package models

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
	"strings"
)

const (
	Focused   lipgloss.Color = lipgloss.Color("#00AED9")
	Secondary lipgloss.Color = lipgloss.Color("#5AC9E2")
	Unfocused lipgloss.Color = lipgloss.Color("240")
)

var (
	Div       = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder())
	FocusText = lipgloss.NewStyle().Foreground(Focused)
)

type Model struct {
	Width     int
	Height    int
	Search    *Search
	Libraries *Libraries
	Albums    *Albums
	Tracks    *Tracks
}

func (m *Model) Init() tea.Cmd {
	m.Search.Init()
	m.Libraries.Init()
	m.Albums.Init()
	m.Tracks.Init()
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "/":
			if !m.Search.TextInput.Focused() {
				m.Search.TextInput.Focus()
				m.Search.Color = Focused
				return m, textinput.Blink
			}
		}
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
	case tea.MouseMsg:
		if msg.Action != tea.MouseActionRelease || msg.Button != tea.MouseButtonLeft {
			return m, nil
		}
	}
	var cmds [4]tea.Cmd
	lib, cmd := m.Libraries.Update(msg)
	m.Libraries = lib.(*Libraries)
	cmds[0] = cmd
	alb, cmd := m.Albums.Update(msg)
	m.Albums = alb.(*Albums)
	cmds[1] = cmd
	track, cmd := m.Tracks.Update(msg)
	m.Tracks = track.(*Tracks)
	cmds[2] = cmd
	search, cmd := m.Search.Update(msg)
	m.Search = search.(*Search)
	cmds[3] = cmd
	return m, tea.Batch(cmds[:]...)
}

func (m *Model) View() string {
	return zone.Scan(
		lipgloss.JoinVertical(
			lipgloss.Left,
			zone.Mark("search",m.Search.View()),
			lipgloss.JoinHorizontal(
				lipgloss.Top,
				lipgloss.JoinVertical(
					lipgloss.Left,
					zone.Mark("libraries", m.Libraries.View()),
					zone.Mark("albums", m.Albums.View()),
				),
				zone.Mark("tracks", m.Tracks.View()),
			),
		),
	)
}

func MainModel() *Model {
	m := &Model{
		Search:    &Search{},
		Libraries: &Libraries{},
		Albums:    &Albums{},
		Tracks:    &Tracks{},
	}
	m.Albums.Master = m
	m.Libraries.Master = m
	m.Search.Master = m
	m.Tracks.Master = m
	return m
}

func makeTopBorder(title string, totalWidth int, color lipgloss.Color) string {
	totalWidth-- //offset of 1 fixes it idk
	title = "╭─ " + title + " "
	titleWidth := lipgloss.Width(title)
	right := strings.Repeat("─", max(totalWidth-titleWidth, 0)) + "╮"
	return lipgloss.NewStyle().Foreground(color).Render(title + right)
}
