package models

import (
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/UnaPepsi/gofin/api"
	"github.com/UnaPepsi/gofin/discord"
	"github.com/UnaPepsi/gofin/player"
	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
)

type Mediabar struct {
	Progress        progress.Model
	DurationSeconds float64
	Paused          bool
	CurrentSecond   float64
	NowPlaying      string
	NowPlayingId    string
	Muted           bool
	Color           lipgloss.Color
	*Master
}

type tickMsg time.Time

var r = regexp.MustCompile(".+Audio/(?P<Id>.+)/.+")

func (m *Mediabar) Init() tea.Cmd {
	m.Paused = true
	m.Color = Unfocused
	m.Progress = progress.New(progress.WithScaledGradient("#00AED9", "#5AC9E2"), progress.WithoutPercentage())
	go m.listenEvents()
	go m.reportPlayback()
	return m.tickCmd()
}

func (m *Mediabar) listenEvents() {
	p := player.NewPlayer()
	messages := make(chan map[string]any, 20)
	p.Subscribe(messages)
	for msg := range messages {
		switch msg["event"] {
		case "seek":
			if m.NowPlayingId != "" && (m.About.Settings>>2)&1 == 1 {
				go api.ReportPlayback(m.NowPlayingId, uint(m.CurrentSecond), api.Progress, m.Paused, m.Muted)
				if m.About.Settings&1 == 0 || !m.Paused { //Discord would start moving the mediabar
					go discord.NewPresence().UnpauseAndUpdatePos()
				}
			}
		case "property-change":
			switch msg["name"] {
			case "pause":
				m.Paused = msg["data"].(bool)
				if m.NowPlayingId != "" && (m.About.Settings>>2)&1 == 1 {
					go api.ReportPlayback(m.NowPlayingId, uint(m.CurrentSecond), api.Progress, m.Paused, m.Muted)
				}
				if m.About.Settings&1 == 0 {
					continue
				}
				pre := discord.NewPresence()
				if m.Paused {
					go pre.Pause()
				} else {
					go pre.UnpauseAndUpdatePos()
				}
			case "duration":
				m.DurationSeconds = msg["data"].(float64)
			case "media-title":
				if m.NowPlayingId != "" && (m.About.Settings>>2)&1 == 1 {
					go api.ReportPlayback(m.NowPlayingId, uint(m.CurrentSecond), api.Stopped, m.Paused, m.Muted)
				}

				//https://stackoverflow.com/a/66053163
				path := p.GetCurrentPath()
				matches := r.FindStringSubmatch(path)
				idIndex := r.SubexpIndex("Id")
				m.NowPlayingId = matches[idIndex]
				m.NowPlaying = msg["data"].(string)
				m.Shift()
				m.Tracks.UpdateViewport() //updates nowplaying color on tracks

				if (m.About.Settings>>2)&1 == 1 {
					go api.ReportPlayback(m.NowPlayingId, 0, api.Started, m.Paused, m.Muted)
				}

				if m.About.Settings&1 == 0 {
					continue
				}
				go func() {
					var duration int64
					for range 10 { //mpv says "Note that the file duration is not always exactly known, so this is an estimate."
						duration = p.GetSongDuration() //just incase "media-title" gets ran before "duration"
						position := &m.CurrentSecond
						if duration != -1 {
							image := api.GetSongImageURL(
								m.NowPlayingId,
								1024, 1024,
								(m.About.Settings>>1)&1 == 1)
							if image == "" {
								image = "https://github.com/jellyfin/jellyfin-ux/blob/master/logos/PNG-4x/jellyfin-icon--color-on-dark.png?raw=true"
							}
							go discord.NewPresence().
								UpdatePresence(m.NowPlaying, p.GetCurrentArtists(), time.Now().UnixMilli(),
									duration,
									image,
									position,discord.DisplayType(m.Settings>>3))
							break
						}
						log.Println("couldn't get duration")
						time.Sleep(2 * time.Second)
					}
				}()
			case "time-pos":
				m.CurrentSecond = msg["data"].(float64)
			case "mute", "volume":
				data := msg["data"]
				muted, mOk := data.(bool)
				vol, vOk := data.(float64)
				m.Muted = (mOk && muted) || (vOk && vol <= 0)
			}
		}
	}
}

func (m *Mediabar) reportPlayback() {
	for {
		np := m.NowPlayingId
		s := m.CurrentSecond
		if np != "" && (m.About.Settings>>2)&1 == 1 {
			log.Printf("Reporting playback for %s, at second: %v\n", np, s)
			api.ReportPlayback(np, uint(s), api.Progress, m.Paused, m.Muted)
		}
		time.Sleep(time.Duration(m.About.ReportDelay) * time.Second)
	}
}

func (m *Mediabar) Update(msg tea.Msg) (*Mediabar, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Progress.Width = msg.Width - 2
	case tea.MouseMsg:
		if msg.Action != tea.MouseActionRelease || msg.Button != tea.MouseButtonLeft {
			return m, nil
		}
		z := zone.Get("mediabar")
		if !z.InBounds(msg) {
			return m, nil
		}
		x, _ := z.Pos(msg)
		endX := z.EndX
		percent := float64(x) / float64(endX) * 100
		p := player.NewPlayer()
		p.SeekPercent(percent)
	case tickMsg:
		return m, m.tickCmd()
	}
	return m, nil
}

func (m *Mediabar) View() string {
	switch {
	case m.Muted:
		m.Color = Red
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
			m.Progress.ViewAs(m.CurrentSecond/float64(m.DurationSeconds)),
		))

	var formatted string
	if m.NowPlaying == "" {
		formatted = ""
	} else {
		currentF := FormatDurationSeconds(int(m.CurrentSecond))
		durationF := FormatDurationSeconds(int(m.DurationSeconds))
		formatted = fmt.Sprintf("%s (%s/%s)", m.NowPlaying, currentF, durationF)
	}

	top := makeTopBorder(formatted, lipgloss.Width(box), m.Color)
	lines := strings.Split(box, "\n")
	lines[0] = top

	out := strings.Join(lines, "\n")
	return out
}

func (m *Mediabar) tickCmd() tea.Cmd {
	return tea.Tick(500*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}
