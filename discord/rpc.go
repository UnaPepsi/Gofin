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

type DisplayType uint8

//go:generate go run github.com/dmarkham/enumer -type=DisplayType
const (
	Gofin DisplayType = iota
	Artists
	Track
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
	image       string
	title       string
	artists     string
	duration    int64
	position    *float64
	displayType DisplayType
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

type ActivityPayload struct {
	Cmd   string            `json:"cmd"`
	Nonce string            `json:"nonce"`
	Args  ActivityArguments `json:"args"`
}

type ActivityArguments struct {
	Pid      int      `json:"pid"`
	Activity Activity `json:"activity"`
}

type Activity struct {
	Type              int                `json:"type"`
	StatusDisplayType DisplayType        `json:"status_display_type"`
	Details           string             `json:"details,omitempty"`
	State             string             `json:"state,omitempty"`
	Assets            ActivityAssets     `json:"assets"`
	Timestamps        ActivityTimestamps `json:"timestamps"`
}

type ActivityAssets struct {
	LargeImage string `json:"large_image,omitempty"`
	LargeUrl   string `json:"large_url,omitempty"`
}

type ActivityTimestamps struct {
	Start int64 `json:"start,omitempty"`
	End   int64 `json:"end,omitempty"`
}

type HandshakePayload struct {
	Version  uint8  `json:"v"`
	ClientID string `json:"client_id"`
}

func (p *Presence) send[Payload ActivityPayload | HandshakePayload](op Opcode, cmd Payload) error {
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
		log.Printf("Attempting to connect to %s\n", path)
		for port := range 11 {
			p.conn, err = net.Dial("unix", fmt.Sprintf("%s/discord-ipc-%d", path, port))
			if err != nil {
				log.Printf("Could not connect to Discor's IPC: %v\n", err.Error())
				continue
			}
			err = p.send(Handshake, HandshakePayload{Version: 1, ClientID: "1467386457617596447"})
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

func (p *Presence) UpdatePresence(title string, artists string, start int64, duration int64, imageURL string, position *float64, displayType DisplayType) error {
	p.connect()
	p.info = RPCInfo{
		title:       title,
		artists:     artists,
		duration:    duration,
		image:       imageURL,
		position:    position,
		displayType: displayType,
	}
	if !p.Connected() {
		return nil
	}
	startOffset := start - int64(*position*1000)
	msg := ActivityPayload{
		Cmd:   "SET_ACTIVITY",
		Nonce: uuid.NewString(),
		Args: ActivityArguments{
			Pid: os.Getpid(),
			Activity: Activity{
				Type:              2,           //listening status
				StatusDisplayType: displayType, //"Listening to <type>"
				Timestamps: ActivityTimestamps{
					Start: startOffset,
					End:   startOffset + duration*1000,
				},
			},
		},
	}
	if title != "" {
		msg.Args.Activity.Details = title
	}
	if artists != "" {
		msg.Args.Activity.State = artists
	}
	if imageURL != "" {
		msg.Args.Activity.Assets.LargeImage = imageURL
	}
	return p.send(Frame, msg)
}

func (p *Presence) Pause() error {
	p.connect()
	if !p.Connected() {
		return nil
	}
	msg := ActivityPayload{
		Cmd:   "SET_ACTIVITY",
		Nonce: uuid.NewString(),
		Args: ActivityArguments{
			Pid: os.Getpid(),
			Activity: Activity{
				Type:              2, //listening status
				StatusDisplayType: p.info.displayType, //"Listening to <type>"
			},
		},
	}
	if p.info.title != "" {
		msg.Args.Activity.Details = p.info.title
	}
	if p.info.artists != "" {
		msg.Args.Activity.State = p.info.artists
	}
	if p.info.image != "" {
		msg.Args.Activity.Assets.LargeImage = p.info.image
	}
	return p.send(Frame, msg)
}

func (p *Presence) ClearActivity() error {
	p.connect()
	if !p.Connected() {
		return nil
	}
	p.info = RPCInfo{}
	msg := ActivityPayload{
		Cmd:   "SET_ACTIVITY",
		Nonce: uuid.NewString(),
		Args: ActivityArguments{
			Pid: os.Getpid(),
		},
	}
	return p.send(Frame, msg)
}

func (p *Presence) UnpauseAndUpdatePos() error {
	return p.UpdatePresence(p.info.title, p.info.artists, time.Now().UnixMilli(), p.info.duration, p.info.image, p.info.position, p.info.displayType)
}

func (p *Presence) Connected() bool {
	return p.conn != nil && p.info.position != nil
}
