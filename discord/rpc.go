package discord

import (
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var presence *Presence

func NewPresence() *Presence {
	if presence != nil {
		return presence
	}
	presence = &Presence{}
	return presence
}

type RPCInfo struct {
	image    string
	title    string
	artists  string
	start    int64
	duration int64
	position *float64
}

type Presence struct {
	conn  *websocket.Conn
	mutex sync.Mutex
	info  RPCInfo
}

type ReadyResponse struct {
	Evt string `json:"evt"`
	Data struct {
		User struct {
			Id string `json:"id"`
			Username string `json:"username"`
		} `json:"user"`
	} `json:"data"`
}

func (p *Presence) connect() {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.conn != nil {
		return
	}
	var err error
	for port := 6463; port <= 6472; port++ {
		p.conn, _, err = websocket.DefaultDialer.Dial(fmt.Sprintf("ws://127.0.0.1:%d/?v=1&client_id=1467386457617596447&encode=json", port), nil)
		if err != nil {
			log.Printf("Could not connect to Discor's WS: %v\n", err.Error())
		} else {
			log.Println("Connected to Discord WS")
			var resp ReadyResponse
			p.conn.ReadJSON(&resp)
			log.Println("Connected as:", resp.Data.User.Username)
			if resp.Evt != "READY" {
				log.Println("Possibly not Discord's connection")
			}
			break
		}
	}
	if err != nil {
		log.Printf("Could not connect to Discor's WS: %v\n", err.Error())
		p.conn = nil
	}
}

func (p *Presence) UpdatePresence(title string, artists string, start int64, duration int64, imageURL string, position *float64) error {
	p.connect()
	p.info = RPCInfo{
		title:    title,
		artists:  artists,
		duration: duration,
		image:    imageURL,
		position: position,
	}
	if !p.Connected() {
		return nil
	}
	startOffset := start - int64(*position*1000)
	return p.conn.WriteJSON(map[string]any{
		"cmd": "SET_ACTIVITY",
		"args": map[string]any{
			"pid": os.Getpid(),
			"activity": map[string]any{
				"type":                2, //listening status
				"status_display_type": 0, //"Listening to Gofin"
				"details":             title,
				"state":               artists,
				"assets": map[string]any{
					"large_image": imageURL,
					// "large_url":   imageURL,
				},
				"timestamps": map[string]any{
					"start": startOffset,
					"end":   startOffset + duration*1000,
				},
			},
		},
	})
}

func (p *Presence) Pause() error {
	p.connect()
	if !p.Connected() {
		return nil
	}
	return p.conn.WriteJSON(map[string]any{
		"cmd": "SET_ACTIVITY",
		"args": map[string]any{
			"pid": os.Getpid(),
			"activity": map[string]any{
				"type":                2, //listening status
				"status_display_type": 0, //"Listening to Gofin"
				"details":             p.info.title,
				"state":               p.info.artists,
				"assets": map[string]any{
					"large_image": p.info.image,
					// "large_url":   p.info.image,
				},
			},
		},
	})
}

func (p *Presence) UnpauseAndUpdatePos() error {
	return p.UpdatePresence(p.info.title, p.info.artists, time.Now().UnixMilli(), p.info.duration, p.info.image, p.info.position)
}

func (p *Presence) Connected() bool {
	return p.conn != nil && p.info.position != nil
}
