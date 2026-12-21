package models

import (
	"log"
	"strings"

	"github.com/UnaPepsi/gofin/api"
	"github.com/UnaPepsi/gofin/discord"
	"github.com/UnaPepsi/gofin/player"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
	"github.com/mattn/go-runewidth"
)

type Queue struct {
	IsActive bool
	Viewport viewport.Model
	Cursor   int
	style    lipgloss.Style
	*Tracks
	Pos      int
	buffer 	 int
}

func (q *Queue) Init() tea.Cmd {
	q.style = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		Padding(0, 1).
		Align(lipgloss.Center, lipgloss.Center).
		BorderForeground(Secondary)
	q.buffer = -1
	return nil
}

func (q *Queue) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		q.UpdateViewport()
	case tea.KeyMsg:
		p := player.NewPlayer()
		switch msg.String() {
		case "k", "up":
			q.MoveUp(1)
		case "j", "down":
			q.MoveDown(1)
		case "g", "home":
			q.MoveUp(q.Cursor)
		case "G", "end":
			q.MoveDown(len(q.Playlist))
		case "y":
			if len(q.Playlist) == 0 {
				break
			}
			q.buffer = q.Cursor
		case "p":
			if q.buffer == -1 {
				break
			}
			song := q.Playlist[q.buffer]
			index := q.Cursor+1
			if index >= len(q.Playlist) {
				q.Playlist = append(q.Playlist, song)
			}else{
				InsertAt(q.Playlist, song, uint(index))
			}
			p.PlayIndex(api.GetSongURL(song.Id),uint16(index),song.Name)
			if index <= int(q.LastItemQueue) {
				q.LastItemQueue++
			}
			q.UpdateViewport()
		case "d":
			p.RemoveSong(uint16(q.Cursor))
			if q.Cursor >= len(q.Playlist) -1 {
				q.Playlist = q.Playlist[:q.Cursor]
				q.Cursor = max(0,q.Cursor-1)
			}else{
				q.Playlist = append(q.Playlist[:q.Cursor], q.Playlist[q.Cursor+1:]...)
			}
			if q.Cursor == q.buffer {
				q.buffer = -1
			}
			if q.Cursor <= int(q.LastItemQueue) {
				q.LastItemQueue = max(0,q.LastItemQueue-1)
			}
			q.Viewport.ScrollUp(1)
			q.UpdateViewport()

			if len(q.Playlist) == 0{
				go discord.NewPresence().ClearActivity()
			}
			log.Println(q.Playlist)
		case "enter":
			p.Move(uint16(q.Cursor))
			q.IsActive = false
		case "q", "escape":
			q.buffer = -1
			q.IsActive = false
		}
	case tea.MouseMsg:
		p := player.NewPlayer()
		switch msg.Button {
		case tea.MouseButtonLeft:
			if msg.Action != tea.MouseActionRelease {
				break
			}
			zFilter := zone.Get("track_queue")
			_, mouseY := zFilter.Pos(msg)
			if mouseY > len(q.Playlist) || mouseY == 0{
				break
			}
			p.Move(uint16(mouseY-1))
			q.IsActive = false
		case tea.MouseButtonWheelDown:
			q.MoveDown(1)
		case tea.MouseButtonWheelUp:
			q.MoveUp(1)
		}
	}
	return q, nil
}

func (q *Queue) Shift() {
	p := player.NewPlayer()
	q.Pos, _ = p.PlaylistPos()
	q.Cursor = q.Pos
	q.Viewport.SetYOffset(q.Pos)
	q.UpdateViewport()
}

func (q *Queue) UpdateViewport() {
	var builder strings.Builder
	for i, op := range q.Playlist {
		trunc := runewidth.Truncate(op.Name, q.Columns[0].Width, "...")
		if i == q.Cursor {
			builder.WriteString(FocusText.Render(trunc))
		} else if i == q.Pos {
			builder.WriteString(q.Playing.Render(trunc))
		} else {
			builder.WriteString(trunc)
		}
		if i != len(q.Playlist)-1 { //avoid extra newline at the end of the list
			builder.WriteRune('\n')
		}

	}
	q.Viewport.Height = min(len(q.Playlist), q.Tracks.Viewport.Height-2)
	q.Viewport.Width = q.Columns[0].Width
	q.Viewport.SetContent(builder.String())
}

func (q *Queue) MoveDown(amount int) {
	q.Cursor = min(q.Cursor+amount, len(q.Playlist)-1)
	if q.Cursor >= q.Viewport.YOffset+q.Viewport.Height {
		q.Viewport.ScrollDown(amount)
	}
	q.UpdateViewport()
}

func (q *Queue) MoveUp(amount int) {
	q.Cursor = max(q.Cursor-amount, 0)
	if q.Cursor < q.Viewport.YOffset {
		q.Viewport.ScrollUp(amount)
	}
	q.UpdateViewport()
}

func (q *Queue) View() string {
	box := q.style.Render(q.Viewport.View())
	top := makeTopBorderCentered("Queue", lipgloss.Width(box), Secondary)
	lines := strings.Split(box, "\n")
	lines[0] = top

	out := strings.Join(lines, "\n")

	return lipgloss.Place(
		q.Viewport.Width,
		q.Viewport.Height,
		lipgloss.Center,
		lipgloss.Center,
		out,
	)
}
