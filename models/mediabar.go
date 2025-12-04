package models

import (
	"encoding/json"
	"log"
	"strings"
	"time"

	"github.com/UnaPepsi/gofin/player"
	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Mediabar struct {
	Progress      progress.Model
	DurationS     int
	Paused        bool
	CurrentSecond float64
	NowPlaying    string
	Color         lipgloss.Color
}

type tickMsg time.Time

func (m *Mediabar) Init() tea.Cmd {
	m.Paused = true
	m.Progress = progress.New(progress.WithScaledGradient("#00AED9","#5AC9E2"),progress.WithoutPercentage())
	go func() {
		p := player.NewPlayer()
		for event := range p.Messages() {
			var msg map[string]any
			if err := json.Unmarshal(event, &msg); err != nil {
				log.Printf("Couldn't decode event: %v... Waiting 1 second and skipping", err.Error())
				time.Sleep(1 * time.Second)
				continue
			}
			if eventName, ok := msg["name"]; ok {
				switch eventName {
				case "pause":
					m.Paused = msg["data"].(bool)
				case "time-pos":
					m.CurrentSecond = msg["data"].(float64)
				}
			}
		}
	}()
	return m.tickCmd()
}

func (m *Mediabar) Update(msg tea.Msg) (*Mediabar, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Progress.Width = msg.Width - 2
	case tickMsg:
		return m, m.tickCmd()
	}
	return m, nil
}

func (m *Mediabar) View() string {
	switch {
	case m.NowPlaying == "":
		m.Color = Unfocused
	case m.Paused:
		m.Color = Secondary
	case !m.Paused:
		m.Color = Focused
	}
	box := Div.
		BorderForeground(m.Color).
		Height(1).
		Render(lipgloss.JoinVertical(
			lipgloss.Center,
			m.Progress.ViewAs(m.CurrentSecond / float64(m.DurationS)),
		))
		
	//TODO: add formatted seconds/formatted duration after nowplaying title
	top := makeTopBorder(m.NowPlaying, lipgloss.Width(box), m.Color)
	lines := strings.Split(box, "\n")
	lines[0] = top

	out := strings.Join(lines, "\n")
	return out
}

func (m *Mediabar) tickCmd() tea.Cmd {
	return tea.Tick(500 * time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}
