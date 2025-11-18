package main

import (
	"fmt"
	"log"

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
	p := tea.NewProgram(models.LoginModel(), tea.WithAltScreen())
	if err,_ := p.Run(); err != nil {
		fmt.Printf("err")
	}
}
