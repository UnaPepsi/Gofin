package player

import (
	"bufio"
	"encoding/json"
	"io"
	"net"
	"os/exec"
	"sync"
)

/*
https://mpv.io/manual/master/#json-ipc
https://mpv.io/manual/master/#json-ipc-set-property
https://mpv.io/manual/master/#properties
https://mpv.io/manual/master/#list-of-input-commands
https://mpv.io/manual/master/#commands-2
*/

var player *Player

type Player struct {
	socket    string //socket address
	conn      net.Conn
	cmd       *exec.Cmd
	stdin     io.WriteCloser
	reqId     uint
	reader    *bufio.Reader
	responses map[uint]chan []byte
	events    chan []byte
	mu        sync.Mutex
}

func NewPlayer() *Player {
	if player != nil {
		return player
	}
	player = &Player{
		socket:    "/tmp/mpvsocket",
		responses: make(map[uint]chan []byte),
		events:    make(chan []byte),
	}
	return player
}

func (p *Player) Play(b []byte) {
	var err error
	//TODO: https://mpv.io/manual/master/#list-of-events for play-queue
	// https://mpv.io/manual/master/#command-interface-mpv-event-file-loaded use this to check which song is playing in gui
	// or just use playerctl xd
	// if p.cmd != nil {
	// 	p.AddToQueue
	// }
	if p.cmd != nil {
		p.Close() //TODO: queue
	}
	p.cmd = exec.Command("mpv", "--no-video", "--no-terminal", "--input-ipc-server="+p.socket, "-")
	p.stdin, err = p.cmd.StdinPipe()
	if err != nil {
		panic("Error while accessing pipe! " + err.Error())
	}
	if err := p.cmd.Start(); err != nil {
		panic("Error executing mpv! " + err.Error())
	}
	_, err = p.stdin.Write(b) //we must write before starting the process... duh
	if err != nil {
		panic("Error while writing to stdin! " + err.Error())
	}
	p.stdin.Close()
	p.connect()
}

func (p *Player) connect() bool { //has to be pointer for p.conn
	var err error
	if p.conn != nil {
		panic("Already connected")
	}
	p.conn, err = net.Dial("unix", p.socket)
	if err != nil {
		panic("Error while trying to connect to mpv: " + err.Error())
	}
	p.reader = bufio.NewReader(p.conn)
	go p.startReader()
	p.send("observe_property", 1, "pause")
	p.send("observe_property", 2, "time-pos")
	return true
}

func (p *Player) Close() {
	p.Stop()
	p.conn.Close()
	p.conn = nil
	p.cmd.Process.Kill()
	p.stdin.Close()
}

func (p *Player) Events() <-chan []byte { //receive only channel
	return p.events
}

func (p *Player) IsReady() bool {
	return p.conn != nil
}

func (p *Player) send(cmd ...any) []byte {
	p.mu.Lock()
	p.reqId++
	id := p.reqId
	ch := make(chan []byte, 1)
	p.responses[p.reqId] = ch
	p.mu.Unlock()
	if p.conn == nil {
		panic("Not connected")
	}
	c, err := json.Marshal(map[string]any{
		"command":    cmd,
		"request_id": p.reqId,
	})
	if err != nil {
		panic("Error while formatting json!" + err.Error())
	}
	c = append(c, '\n')
	_, err = p.conn.Write(c)
	if err != nil {
		panic("Error while sending command! Broken Pipe? " + err.Error())
	}
	resp := <-ch
	p.mu.Lock()
	delete(p.responses, id)
	p.mu.Unlock()
	return resp
}

func (p *Player) startReader() {
	for {
		resp, err := p.reader.ReadBytes('\n')
		if err != nil {
			panic("Error while reading from mpv! Broken Pipe? " + err.Error())
		}
		var msg map[string]any
		if json.Unmarshal(resp, &msg) != nil {
			continue
		}
		if id, ok := msg["request_id"]; ok { //for obverve-property, mpv does not return a request_id field, rather, an id we set when calling send()
			//https://mpv.io/manual/master/#json-ipc-observe-property
			reqId := uint(id.(float64)) //mpv returns floats
			p.mu.Lock()
			p.responses[reqId] <- resp
			p.mu.Unlock()
			continue
		}
		//message is an event
		select { //to prevent deadlocks
		case p.events <- resp:
		default:
		}
	}
}

func (p *Player) VolumeAdd(v int16) int16 {
	p.send("add", "volume", v)
	currentVol := p.send("get_property", "volume")
	var data map[string]*json.RawMessage //https://stackoverflow.com/questions/11066946/partly-json-unmarshal-into-a-map-in-go
	err := json.Unmarshal(currentVol, &data)
	if err != nil {
		panic("Error while trying to get json!: " + err.Error())
	}
	var vol float32
	err = json.Unmarshal(*data["data"], &vol)
	if err != nil {
		panic("Error while trying to get json!: " + err.Error())
	}
	return int16(vol)
}

func (p *Player) VolumeSet(v int16) int16 {
	p.send("set", "volume", v)
	return v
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
}

func (p *Player) Seek(seconds int) {
	p.send("seek", seconds)
}
