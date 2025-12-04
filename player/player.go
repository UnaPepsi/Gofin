package player

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"os/exec"
	"sync"
	"time"
)

type Player struct {
	socket   string
	messages chan []byte
	conn     net.Conn
	reader   *bufio.Reader
	mutex    sync.Mutex
	cmd      *exec.Cmd
	stdin    io.WriteCloser
}

var player *Player

func NewPlayer() *Player {
	if player != nil {
		return player
	}
	player = &Player{
		socket:   "/tmp/mpvsocket",
		messages: make(chan []byte),
	}
	return player
}

func (p *Player) connect(startingSongUrl string) error {
	log.Println("called!")
	if p.conn != nil { //alr connected
		log.Println("conn is not nil")
		return nil
	}
	p.cmd = exec.Command("mpv", "--no-video", "--no-terminal", "--script=/etc/mpv/scripts/mpris.so", "--input-ipc-server="+p.socket, startingSongUrl)
	log.Println("attemptuing to start mpv")
	err := p.cmd.Start()
	if err != nil {
		log.Printf("Couldn't start mpv: %v\n", err.Error())
		return err
	}
	for i := range 20 {
		log.Println("attempting to connect")
		p.conn, err = net.Dial("unix", p.socket)
		time.Sleep(200 * time.Millisecond)
		if err != nil {
			log.Println("err connecting", err.Error())
		}
		if i == 20 {
			return errors.New("Couldn't connect to mpv: " + err.Error())
		}
	}
	log.Println("connected")
	log.Println("done")
	p.reader = bufio.NewReader(p.conn)
	go p.listenMessages()
	p.send("observe_property", 1, "pause")
	p.send("observe_property", 2, "time-pos")
	p.send("observe_property", 3, "volume")
	// p.send("enable_event", "file-loaded")
	return nil
}

func (p *Player) Messages() <-chan []byte { //receive only channel
	return p.messages
}

func (p *Player) send(cmd ...any) error {
	if p.conn == nil {
		return errors.New("Player connection is nil")
	}
	payload, err := json.Marshal(map[string]any{
		"command": cmd,
		// "request_id": p.reqId,
	})
	if err != nil {
		return errors.New("Couldn't Marshal command: " + err.Error())
	}
	payload = append(payload, '\n')
	if _, err := p.conn.Write(payload); err != nil {
		return errors.New("Couldn't write to conn: " + err.Error())
	}
	return nil
}

func (p *Player) listenMessages() {
	for {
		resp, err := p.reader.ReadBytes('\n')
		if err != nil {

		}
		var msg map[string]any
		if json.Unmarshal(resp, &msg) != nil {
			continue
		}
		if _, ok := msg["error"]; ok { //message is not an event, we ignore it
			continue
		}
		if msg["data"] == nil { //when switching tracks, a time-pos event with no data was sent, idk
			continue
		}
		p.messages <- resp
	}
}

func (p *Player) Play(url string) {
	log.Println("play called")
	p.mutex.Lock()
	if p.conn != nil {
		defer p.send("loadfile", url, "append-play")
	}
	var err error
	if err = p.connect(url); err != nil {
		log.Println(err.Error())
	}
	p.mutex.Unlock()
}

func (p *Player) VolumeAdd(v int16) {
	p.send("add", "volume", v)
}

func (p *Player) VolumeSet(v int16) {
	p.send("set", "volume", v)
}

func (p *Player) TogglePause() {
	p.send("cycle", "pause")
}

func (p *Player) ToggleMute() {
	p.send("cycle", "mute")
}

func (p *Player) Stop() {
	// p.send("stop", "keep-playlist")
	p.send("stop")
	// p.send("seek", 99, "absolute-percent")
}

func (p *Player) Seek(seconds int) {
	p.send("seek", seconds)
}

func (p *Player) Skip() {
	// p.send("playlist-next","force")
	p.send("playlist-next")
}
