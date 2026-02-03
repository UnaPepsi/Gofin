package main

import (
	"log"
	"os"

	"github.com/UnaPepsi/gofin/api"
	"github.com/UnaPepsi/gofin/models"
	tea "github.com/charmbracelet/bubbletea"
	zone "github.com/lrstanley/bubblezone"
)

func main() {
	//for now, you need mpv, and mpv-mpris (for playerctl)
	config, err := os.UserConfigDir()
	if err != nil {
		log.Fatalf("Couldn't get config directory: %v", err.Error())
		return
	}
	if err := os.MkdirAll(config+"/gofin",os.ModePerm); err != nil {
		log.Fatalf("Couldn't create config dir: %v", err.Error())
		return
	}
	f, err := tea.LogToFile(config+"/gofin/log", "log: ")
	if err != nil {
		log.Fatalf("Couldn't access log file: %v", err.Error())
	}
	defer f.Close()
	zone.NewGlobal()
	api.Init()
	if !api.LoginAPIKey() {
		p := tea.NewProgram(models.LoginModel(), tea.WithAltScreen(), tea.WithMouseAllMotion())
		if _, err := p.Run(); err != nil {
			log.Fatalf("An error ocurred: %v", err.Error())
		}
	} else {
		p := tea.NewProgram(models.MainModel(), tea.WithAltScreen(), tea.WithMouseAllMotion())
		if _, err := p.Run(); err != nil {
			log.Fatalf("An error ocurred: %v", err.Error())
		}
	}
}
