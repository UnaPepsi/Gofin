package player

import (
	"bufio"
	"encoding/json"
	"io"
	"net"
	"os/exec"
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
	socket string //socket address
	conn   net.Conn
	cmd    *exec.Cmd
	stdin  io.WriteCloser
}

func NewPlayer() *Player {
	if player != nil {
		return player
	}
	player = &Player{
		socket: "/tmp/mpvsocket",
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
	return true
}

func (p *Player) Close() {
	p.Stop()
	p.conn.Close()
	p.conn = nil
	p.cmd.Process.Kill()
	p.stdin.Close()
}

func (p *Player) send(cmd []any) []byte {
	if p.conn == nil {
		panic("Not connected")
	}
	c, err := json.Marshal(map[string][]any{
		"command": cmd,
	})
	if err != nil {
		panic("Error while formatting json!" + err.Error())
	}
	c = append(c, '\n')
	_, err = p.conn.Write(c)
	if err != nil {
		panic("Error while sending command! Broken Pipe? " + err.Error())
	}
	reader := bufio.NewReader(p.conn)
	resp, err := reader.ReadBytes('\n')
	if err != nil {
		panic("Error while reading response! Broken Pipe? " + err.Error())
	}
	return resp
}

func (p *Player) VolumeAdd(v int16) int16 {
	p.send([]any{"add", "volume", v})
	currentVol := p.send([]any{"get_property", "volume"})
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
	p.send([]any{"set", "volume", v})
	return v
}

func (p *Player) TogglePause() {
	p.send([]any{"cycle", "pause"})
}

func (p *Player) ToggleMute() {
	p.send([]any{"cycle", "mute"})
}

func (p *Player) Stop() {
	// p.send([]any{"stop", "keep-playlist"})
	p.send([]any{"stop"})
}

func (p *Player) Seek(seconds int) {
	p.send([]any{"seek",seconds})
}
