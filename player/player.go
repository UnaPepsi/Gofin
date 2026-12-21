package player

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"os/exec"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/google/uuid"
)

type Player struct {
	socket        string
	conn          net.Conn
	reader        *bufio.Reader
	playerMutex   sync.Mutex
	mpvMutex      sync.Mutex
	cmd           *exec.Cmd
	stdin         io.WriteCloser
	subscriptions []chan map[string]any
	currentReq    int
	requests      map[int]chan map[string]any
}

var player *Player

func NewPlayer() *Player {
	if player != nil {
		return player
	}
	player = &Player{
		socket:        "/tmp/mpvsocket" + uuid.New().String(),
		subscriptions: make([]chan map[string]any, 0),
		requests:      make(map[int]chan map[string]any),
	}
	return player
}

func (p *Player) connect() error {
	if p.conn != nil { //alr connected
		// log.Println("conn is not nil")
		return nil
	}
	p.cmd = exec.Command(
		"mpv", "--idle", "--no-video", "--no-terminal", "--keep-open=yes", "--keep-open-pause=no",
		"--loop-playlist=inf", "--script=/etc/mpv/scripts/mpris.so", "--input-ipc-server="+p.socket)
	//kill child if parent dies
	p.cmd.SysProcAttr = &syscall.SysProcAttr{
		//no need to change pgid since the parent would be dead anyways
		Pdeathsig: syscall.SIGKILL,
	}

	//https://github.com/golang/go/issues/27505
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		log.Println("attemptuing to start mpv")
		err := p.cmd.Start()
		if err != nil {
			log.Printf("Couldn't start mpv: %v\n", err.Error())
		}

		if err = p.cmd.Wait(); err != nil {
			log.Printf("mpv had an error executing: %v\n", err.Error())
			p.conn = nil
		}
	}()

	var err error
	for i := range 20 {
		log.Println("attempting to connect")
		p.conn, err = net.Dial("unix", p.socket)
		if err != nil {
			log.Println("err connecting", err.Error())
		} else {
			log.Println("connected")
			break
		}
		if i == 19 {
			return errors.New("Couldn't connect to mpv: " + err.Error())
		}
		time.Sleep(2 * time.Second)
	}
	p.reader = bufio.NewReader(p.conn)
	go p.listenMessages()
	p.send("observe_property", 1, "pause")
	p.send("observe_property", 2, "time-pos")
	p.send("observe_property", 3, "volume")
	p.send("observe_property", 4, "duration")
	p.send("observe_property", 5, "media-title")
	p.send("observe_property", 6, "mute")
	return nil
}

func (p *Player) Subscribe(msg chan map[string]any) {
	p.subscriptions = append(p.subscriptions, msg)
}

func (p *Player) send(cmd ...any) (map[string]any, error) {
	if p.conn == nil {
		return nil, errors.New("Player connection is nil")
	}
	p.mpvMutex.Lock()
	reqId := p.currentReq
	respChan := make(chan map[string]any, 1)
	p.requests[reqId] = respChan
	p.currentReq++
	p.mpvMutex.Unlock()
	payload, err := json.Marshal(map[string]any{
		"command":    cmd,
		"request_id": reqId,
	})
	if err != nil {
		return nil, errors.New("Couldn't Marshal command: " + err.Error())
	}
	payload = append(payload, '\n')
	if _, err := p.conn.Write(payload); err != nil {
		return nil, errors.New("Couldn't write to conn: " + err.Error())
	}
	resp := <-respChan
	p.mpvMutex.Lock()
	delete(p.requests, reqId)
	p.mpvMutex.Unlock()
	return resp, nil
}

func (p *Player) listenMessages() {
	for {
		resp, err := p.reader.ReadBytes('\n')
		if err != nil {
			continue
		}

		var msg map[string]any
		if json.Unmarshal(resp, &msg) != nil {
			continue
		}

		if msg["data"] == nil && msg["event"] == "property-change" { //when switching tracks, a time-pos event with no data was sent, idk
			continue
		}

		if id, ok := msg["request_id"]; ok { //message is not an event
			p.requests[int(id.(float64))] <- msg
			continue
		}

		for _, sub := range p.subscriptions {
			select {
			case sub <- msg:
			default:
				log.Println("Subscriber is full. Skipping")
			}
		}
	}
}

func (p *Player) play(url string, method string, args ...any) {
	// log.Println("Called play forrr:", url, method)
	p.playerMutex.Lock()
	defer p.playerMutex.Unlock()
	if err := p.connect(); err != nil {
		log.Println(err.Error())
	}
	combined := append([]any{"loadfile", url, method}, args...)
	p.send(combined...)
}

// Sometimes mpv can't get the title off the url, so we set it manually
func (p *Player) PlayAppend(url string, title string) {
	//https://mpv.io/manual/master/#low-latency-playback:~:text=of%20the%20playlist.-,This%20argument,-will%20be%20ignored
	p.play(url, "append-play", -1,
		map[string]any{
			"force-media-title": title,
		},
	)
}

func (p *Player) PlayNext(url string, title string) {
	//https://mpv.io/manual/master/#low-latency-playback:~:text=of%20the%20playlist.-,This%20argument,-will%20be%20ignored
	p.play(url, "insert-next-play", -1,
		map[string]any{
			"force-media-title": title,
		},
	)
}

func (p *Player) PlayIndex(url string, index uint16, title string) {
	p.play(url, "insert-at-play", index,
		map[string]any{
			"force-media-title": title,
		},
	)
}

func (p *Player) ClearPlaylist() {
	p.send("playlist-clear")
}

func (p *Player) RemoveSong(index uint16) {
	p.send("playlist-remove",index)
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

func (p *Player) SeekRelative(seconds int) {
	p.send("seek", seconds)
}

func (p *Player) SeekPercent(percent float64) {
	p.send("seek", percent, "absolute-percent")
}

func (p *Player) Skip() {
	// p.send("playlist-next","force")
	p.send("playlist-next")
}

func (p *Player) Move(index uint16) {
	p.send("playlist-play-index", index)
}

func (p *Player) Previous() {
	p.send("playlist-prev")
}

func (p *Player) PlaylistPos() (int, error) {
	pos, err := p.send("get_property", "playlist-pos")
	if err != nil {
		log.Printf("Couldn't get path: %v\n", err.Error())
		return -1, err
	}
	return int(pos["data"].(float64)), nil
}

func (p *Player) GetCurrentPath() string {
	path, err := p.send("get_property", "path")
	if err != nil {
		log.Printf("Couldn't get path: %v\n", err.Error())
		return ""
	}
	return path["data"].(string)
}

func (p *Player) GetCurrentArtists() string {
	artists, err := p.send("get_property", "metadata/artist")
	if err != nil {
		log.Printf("Couldn't get artists: %v\n", err.Error())
		return ""
	}
	data, ok := artists["data"]
	if !ok {
		return "" //no artists
	}
	return data.(string)
}

func (p *Player) GetSongDuration() int64 {
	remaining, err := p.send("get_property", "duration")
	if err != nil {
		log.Printf("Couldn't get remaining: %v\n", err.Error())
		return -1
	}
	data, ok := remaining["data"]
	if !ok {
		return -1
	}
	return int64(data.(float64))

}
