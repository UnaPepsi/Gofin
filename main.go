package main

import (
	"fmt"
	"log"
	"time"

	"github.com/UnaPepsi/gofin/api"
	"github.com/UnaPepsi/gofin/player"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	//for now, you need mpv, and mpv-mpris (for playerctl)
	f, err := tea.LogToFile("log", "log: ")
	if err != nil {
		log.Fatalf("Couldn't access log file: %v", err.Error())
	}
	defer f.Close()
	if err != nil {
		fmt.Println("err")
		if _, ok := err.(*api.BadRequest); ok {
			fmt.Println("err login")
		}
		return
	}
	api.Init()
	libraries, err := api.GetLibraries()
	if err != nil {
		fmt.Print("asd"+err.Error())
		return
	}
	fmt.Print(libraries)
	// p := tea.NewProgram(models.LoginModel(),tea.WithAltScreen())
	// if _, err := p.Run(); err != nil {
	// 	log.Fatalf("An error occurred while running tea: %v", err.Error())
	// }
	fmt.Println("asd")
	albums, err := api.GetAlbums(libraries[0].Id,api.SortName)
	if err != nil {
		fmt.Print("asd"+err.Error())
		return
	}
	fmt.Printf("albums: %v\n",albums)
	fmt.Println(libraries[0].Id)
	fmt.Println(albums[0].FormatDuration())
	songs, _ := api.GetSongs(albums[0].Id,api.DateCreated)
	fmt.Println(len(songs))
	fmt.Println(songs[0].FormatDuration())
	fmt.Println(songs[0].Name)
	p := player.NewPlayer()
	b, err := api.GetSongBytes(songs[0].Id)
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	p.Play(b)
	time.Sleep(3*time.Second)
	p.VolumeAdd(-20)
}
