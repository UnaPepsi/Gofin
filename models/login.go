package models

import (
	"strings"

	"github.com/UnaPepsi/gofin/api"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type login struct {
	inputs       []textinput.Model
	focusedInput int
	modalBox     lipgloss.Style
	modal        string
	errMessage   string
	width        int
	height       int
	loading      string
	quickConnect string
}

type LoggedIn struct{}
type LoginFailed struct {
	Reason string
}

func LoginModel() *login {
	l := &login{
		inputs:       make([]textinput.Model, 3),
		focusedInput: 0,
		modalBox: lipgloss.NewStyle().
			BorderForeground(Focused).
			Border(lipgloss.RoundedBorder()).
			Padding(1, 2).
			Align(lipgloss.Center, lipgloss.Center),
		quickConnect: "Press C-z to login with Quick Connect",
	}
	var t textinput.Model
	for i := range l.inputs {
		t = textinput.New()
		t.Width = 40
		t.TextStyle = lipgloss.NewStyle().Foreground(Secondary)
		t.PromptStyle = FocusText
		switch i {
		case 0:
			t.Placeholder = "Server URI"
		case 1:
			t.Placeholder = "Username"
		case 2:
			t.Placeholder = "Password"
			t.EchoMode = textinput.EchoPassword
			t.EchoCharacter = '*'
		}
		if l.focusedInput == i {
			t.Focus()
		}
		l.inputs[i] = t
	}
	return l
}

func (l *login) Init() tea.Cmd {
	return textinput.Blink
}

func (l *login) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case LoggedIn:
		lib := MainModel()
		cmd := lib.Init()
		return lib, tea.Batch(
			cmd,
			func() tea.Msg {
				return tea.WindowSizeMsg{
					Width:  l.width,
					Height: l.height,
				}
			},
		)
	case LoginFailed:
		l.loading = ""
		l.errMessage = msg.Reason
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return l, tea.Quit
		case "enter":
			if l.loading != "" {
				break
			}
			l.loading = "."
			l.errMessage = ""
			return l, func() tea.Msg {
				if len(l.inputs[0].Value()) == 0 || len(l.inputs[1].Value()) == 0 || len(l.inputs[2].Value()) == 0 {
					return LoginFailed{Reason: "Please fill out all the fields"}
				}
				if err := api.SetServerURL(l.inputs[0].Value()); err != nil {
					return LoginFailed{Reason: "Couldn't save URI"}
				}
				if err := api.LoginCredentials(l.inputs[1].Value(), l.inputs[2].Value()); err != nil {
					return LoginFailed{Reason: "Couldn't connect to server"}
				}
				return LoggedIn{}
			}

		case "tab", "down":
			if l.focusedInput >= len(l.inputs)-1 {
				break
			}
			l.inputs[l.focusedInput].Blur()
			l.focusedInput++
			l.inputs[l.focusedInput].Focus()
			return l, textinput.Blink
		case "shift+tab", "up":
			if l.focusedInput <= 0 {
				break
			}
			l.inputs[l.focusedInput].Blur()
			l.focusedInput--
			l.inputs[l.focusedInput].Focus()
			return l, textinput.Blink
		case "ctrl+z":
			return l, func() tea.Msg {
				uri := l.inputs[0].Value()
				if len(uri) == 0 {
					return LoginFailed{Reason: "Please set the Server URI"}
				}
				api.SetServerURL(uri)
				l.loading = "."
				l.errMessage = ""
				connected := make(chan bool)
				code, err := api.LoginQuickConnect(connected)
				if err != nil {
					return LoginFailed{Reason: "Couldn't login with quick connect (Bad Server URI?)"}
				}
				l.loading = ""
				l.quickConnect = "Enter code " + code + " to login"
				if <-connected {
					return LoggedIn{}
				}
				l.quickConnect = "Press C-z to login with Quick Connect"
				return LoginFailed{Reason: "Couldn't login with quick connect"}
			}
		}
	case tea.WindowSizeMsg:
		l.width = msg.Width
		l.height = msg.Height
	}
	return l, l.updateInputs(msg)
}

func (l *login) updateInputs(msg tea.Msg) tea.Cmd {
	i := l.focusedInput
	var cmd tea.Cmd
	l.inputs[i], cmd = l.inputs[i].Update(msg)
	return cmd
}

func (l *login) View() string {
	var b strings.Builder
	b.WriteString(
		FocusText.
			Bold(true).
			Align(lipgloss.Center, lipgloss.Center).
			Render("Gofin"),
	)
	b.WriteString("\n\n")
	for _, i := range l.inputs {
		b.WriteString(i.View())
		b.WriteRune('\n')
	}
	b.WriteRune('\n')
	if l.errMessage != "" {
		b.WriteString(
			lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#FF0000")). //dark red
				Render(l.errMessage),
		)
	} else if l.loading != "" {
		l.loading += "."
		if l.loading == "...." {
			l.loading = "."
		}
		b.WriteString(l.loading)
	} else {
		b.WriteString(FocusText.Render(l.quickConnect))
	}
	modal := lipgloss.Place(
		l.width,
		l.height,
		lipgloss.Center,
		lipgloss.Center,
		l.modalBox.Render(b.String()),
	)
	return modal
}
