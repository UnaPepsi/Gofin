package models

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/UnaPepsi/gofin/player"
	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tickMsg time.Time

type mediabar struct {
	currentSecond     uint
	songLengthSeconds uint
	progress          progress.Model
	isPaused          bool
	nowPlaying        string
	Height            int
}

var songStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#00AED9")).
	Bold(true).
	BorderForeground(lipgloss.Color("240")).
	BorderStyle(lipgloss.RoundedBorder())

func (m *mediabar) Init() tea.Cmd {
	p := player.NewPlayer()
	go func() {
		for e := range p.Events() {
			var msg map[string]any
			err := json.Unmarshal(e, &msg)
			if err != nil {
				log.Printf("Couldn't decode event: %v\nWaiting 1 second and skipping", err.Error())
				time.Sleep(1 * time.Second)
				continue
			}
			if eventName, ok := msg["name"]; ok {
				switch eventName {
				case "pause":
					m.isPaused = msg["data"].(bool)
				case "time-pos":
					m.currentSecond = uint(msg["data"].(float64))
				}
			}
		}
	}()
	return tickCmd()
}
//make this not a model and just combine it with models/tracks ig
func (m *mediabar) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case tickMsg:
		if !m.isPaused && m.nowPlaying != "" {
			m.currentSecond++
			log.Print(m.currentSecond)
		}
		return m, tickCmd()
	}
	return m, nil
}

func (m *mediabar) View() string {
	if m.nowPlaying == "" {
		return ""
	}
	return songStyle.Render(fmt.Sprintf("%s (%s)\n %s",
		m.nowPlaying,
		m.formatDuration(),
		m.progress.ViewAs(float64(m.currentSecond)/float64(m.songLengthSeconds)),
	))
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		log.Print("tick")
		return tickMsg(t)
	})
}

func (m *mediabar) formatDuration() string {
	minutes := m.songLengthSeconds / 60
	seconds := m.songLengthSeconds % 60
	minutesF, secondsF := fmt.Sprintf("%d", minutes), fmt.Sprintf("%d", seconds)
	if minutes < 10 {
		minutesF = "0" + minutesF
	}
	if seconds < 10 {
		secondsF = "0" + secondsF
	}
	return minutesF + ":" + secondsF
}

func (m *mediabar) StartPlaying(name string, durationSecs uint) {
	m.currentSecond = 0
	m.songLengthSeconds = durationSecs
	m.nowPlaying = name
	m.isPaused = false
}

func MediabarModel() *mediabar {
	return &mediabar{
		progress: progress.New(progress.WithScaledGradient("#00AED9", "#5AC9E2")),
	}
}
