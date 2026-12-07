package discord

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Opcode uint32

const (
	Handshake Opcode = iota
	Frame
	Close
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
	duration int64
	position *float64
}

type Presence struct {
	conn  net.Conn
	mutex sync.Mutex
	info  RPCInfo
}

type ReadyResponse struct {
	Evt  string `json:"evt"`
	Data struct {
		User struct {
			Id       string `json:"id"`
			Username string `json:"username"`
		} `json:"user"`
	} `json:"data"`
}

func (p *Presence) send(op Opcode, cmd any) error {
	data, err := json.Marshal(cmd)
	if err != nil {
		log.Printf("Could not parse JSON: %v", err.Error())
		return err
	}
	var message []byte
	message = binary.LittleEndian.AppendUint32(message, uint32(op))
	message = binary.LittleEndian.AppendUint32(message, uint32(len(data)))
	message = append(message, data...)
	log.Println("Full msg:", string(message))
	p.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	_, err = p.conn.Write(message)
	if err != nil {
		log.Printf("Could not write to Discord's IPC: %v\n", err.Error())
		p.conn = nil //this should let Gofin reconnect if connection gets broken
}
	return err
}

func (p *Presence) read() {
	for {
		log.Println("waiting for msg")
		bResp := make([]byte, 1024) //this should be enough... right?
		var resp map[string]any
		// p.conn.SetReadDeadline(time.Time{})
		p.conn.Read(bResp)
		length := binary.LittleEndian.Uint32(bResp[4:])
		if err := json.Unmarshal(bResp[8:8+length], &resp); err != nil { //don't care about the opcode or length
			log.Printf("Could not parse Discord's IPC response: %v\n", err.Error())
			return
		}
		log.Printf("msg received: %v\n", resp)
	}
}

func (p *Presence) connect() {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.conn != nil {
		return
	}
	var err error
	outer:
	for _, path := range []string{os.Getenv("XDG_RUNTIME_DIR"), os.Getenv("TMPDIR"), os.Getenv("TMP"), os.Getenv("TEMP"), "/tmp"} {
		if path == "" {
			continue
		}
		for port := range 11 {
			p.conn, err = net.Dial("unix", fmt.Sprintf("%s/discord-ipc-%d", path, port))
			if err != nil {
				log.Printf("Could not connect to Discor's IPC: %v\n", err.Error())
				continue
			}
			err = p.send(Handshake, map[string]any{"v": 1, "client_id": "1467386457617596447"})
			if err != nil {
				continue
			}
			log.Println("Connected to Discord IPC")
			bResp := make([]byte, 1024) //this should be enough... right?
			var resp ReadyResponse
			p.conn.Read(bResp)
			length := binary.LittleEndian.Uint32(bResp[4:])
			if err = json.Unmarshal(bResp[8:8+length], &resp); err != nil { //don't care about the opcode or length
				log.Printf("Could not parse Discord's IPC response: %v\n", err.Error())
				break outer
			}
			log.Println("Connected as:", resp.Data.User.Username)
			if resp.Evt != "READY" {
				log.Println("Possibly not Discord's connection")
				log.Printf("Event: %v\n", resp.Evt)
			}
			break outer
		}
	}
	if err != nil {
		log.Printf("Could not connect to Discor's IPC: %v\n", err.Error())
		p.conn = nil
		return
	}
	go p.read()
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
	return p.send(Frame, map[string]any{
		"cmd": "SET_ACTIVITY",
		"nonce": uuid.NewString(),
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
	return p.send(Frame, map[string]any{
		"cmd": "SET_ACTIVITY",
		"nonce": uuid.NewString(),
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
