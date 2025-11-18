package main

import (
	"log"
	"os"

	"github.com/UnaPepsi/gofin/api"
	"github.com/UnaPepsi/gofin/models"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	//for now, you need mpv, and mpv-mpris (for playerctl)
	f, err := tea.LogToFile("log", "log: ")
	if err != nil {
		log.Fatalf("Couldn't access log file: %v", err.Error())
	}
	defer f.Close()
	api.Init()
	if !api.LoginAPIKey() {
		p := tea.NewProgram(models.LoginModel(), tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			log.Fatalf("An error ocurred: %v", err.Error())
		}
	}
	p := tea.NewProgram(models.LibraryModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Fatalf("An error ocurred: %v", err.Error())
	}
}
