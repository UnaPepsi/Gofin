package main

import (
	"fmt"
	"log"

	"github.com/UnaPepsi/gofin/api"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	f, err := tea.LogToFile("log", "log: ")
	if err != nil {
		log.Fatalf("Couldn't access log file: %v", err.Error())
	}
	defer f.Close()
	if err != nil {
		fmt.Println("err")
		if _, ok := err.(*api.BadLogin); ok {
			fmt.Println("err login")
		}
		return
	}
	api.Init()
	albums, err := api.GetAlbums()
	if err != nil {
		fmt.Print("asd"+err.Error())
		return
	}
	fmt.Print(albums)
	// p := tea.NewProgram(models.LoginModel(),tea.WithAltScreen())
	// if _, err := p.Run(); err != nil {
	// 	log.Fatalf("An error occurred while running tea: %v", err.Error())
	// }
	fmt.Print("asd")
}
