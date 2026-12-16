package models

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/UnaPepsi/gofin/api"
	"github.com/UnaPepsi/gofin/discord"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/joho/godotenv"
)

type About struct {
	Settings      int8
	SettingsNames []string
	ReportDelay   uint16
	delayInput    textinput.Model
	IsActive      bool
	Cursor        int8
	style         lipgloss.Style
}

func (a *About) Init() tea.Cmd {
	s := os.Getenv("SETTINGS")
	i, err := strconv.Atoi(s)
	if err == nil {
		a.Settings = int8(i)
	}
	s = os.Getenv("DELAY_REPORTS")
	i, err = strconv.Atoi(s)
	if err == nil {
		a.ReportDelay = uint16(i)
	} else {
		a.ReportDelay = 30
	}
	a.style = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		Padding(0, 1).
		Align(lipgloss.Center, lipgloss.Center).
		BorderForeground(Secondary)
	a.SettingsNames = []string{
		"Enable Discord RPC",
		"Use MusicBrainz images instead of Jellyfin",
		"Report playback to Jellyfin",
		"Delay between playback reports in seconds",
		"Discord RPC preview type (-> <- keys)",
	}
	a.delayInput = textinput.New()
	a.delayInput.Placeholder = "(0-300)"
	a.delayInput.Prompt = ""
	a.delayInput.Width = 6
	a.delayInput.CharLimit = 3
	return nil
}

func (a *About) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "down", "j", "tab":
			a.Cursor = min(4, a.Cursor+1)
			if a.Cursor == 3 {
				return a, a.delayInput.Focus()
			}else {
				a.delayInput.Blur()
			}
			return a, textinput.Blink
		case "up", "k", "shift+tab":
			a.Cursor = max(0, a.Cursor-1)
			if a.Cursor == 3 {
				return a, a.delayInput.Focus()
			}
			a.delayInput.Blur()
		case "enter":
			if a.Cursor < 3 {
				a.Settings ^= 1 << a.Cursor
			}
		case "?":
			a.IsActive = false
			keys, err := godotenv.Read(api.EnvPath)
			if err != nil {
				log.Printf("Couldn't read keys from .env: %v\n", err.Error())
				break
			}
			keys["SETTINGS"] = strconv.Itoa(int(a.Settings))
			if a.delayInput.Value() != "" { //user changed value
				keys["DELAY_REPORTS"] = a.delayInput.Value()
				delay, err := strconv.Atoi(a.delayInput.Value())
				if err != nil {
					log.Printf("Couldn't set report delay: %v\n", err.Error())
					break
				}
				a.ReportDelay = uint16(delay)
			}
			if err = godotenv.Write(keys, api.EnvPath); err != nil {
				log.Printf("Couldn't write to env: %v\n", err.Error())
			}
		case "left", "h":
			if a.Cursor == 4 {
				curr := (((a.Settings >> 3) - 1)+3)%3
				a.Settings &= 7
				curr <<= 3
				a.Settings |= curr
			}
		case "right", "l":
			if a.Cursor == 4 {
				curr := (((a.Settings >> 3) + 1)+3)%3
				a.Settings &= 7
				curr <<= 3
				a.Settings |= curr
			}
		}
	}
	ti, cmd := a.delayInput.Update(msg)
	val := ti.Value()
	var cleaned strings.Builder
	for _, r := range val {
		if r >= 48 && r <= 57 {
			cleaned.WriteRune(r)
		}
	}
	ti.SetValue(cleaned.String())
	a.delayInput = ti
	return a, cmd
}

func (a *About) RenderOptions() string {
	var builder strings.Builder
	style := lipgloss.NewStyle()
	for i := range 3 {
		if a.Cursor == int8(i) {
			style = style.Foreground(Focused)
		} else {
			style = style.Foreground(lipgloss.NoColor{})
		}
		if (a.Settings>>i)&1 == 1 {
			builder.WriteString(style.Render("[X] " + a.SettingsNames[i]))
		} else {
			builder.WriteString(style.Render("[ ] " + a.SettingsNames[i]))
		}
		builder.WriteRune('\n')
	}
	if a.Cursor == 3 {
		style = style.Foreground(Focused)
	} else {
		style = style.Foreground(lipgloss.NoColor{})
	}
	builder.WriteString(style.Render(a.SettingsNames[3] + " " + a.delayInput.View()))
	builder.WriteRune('\n')
	if a.Cursor == 4 {
		style = style.Foreground(Focused)
	} else {
		style = style.Foreground(lipgloss.NoColor{})
	}
	builder.WriteString(style.Render(a.SettingsNames[4] + " " + discord.DisplayTypeStrings()[a.Settings >> 3]))
	return builder.String()
}

func (a *About) View() string {
	box := a.style.Render(
		"Logged-in as: "+api.GetUsername()+"\n\n",
		a.RenderOptions()+"\n\n"+
			"Gofin v"+api.Version+"\n"+
			"Made with ❤ by guimx",
	)
	top := makeTopBorderCentered("About", lipgloss.Width(box), Secondary)
	lines := strings.Split(box, "\n")
	lines[0] = top
	return strings.Join(lines, "\n")
}
