package api

import "fmt"

type User struct {
	Name  string
	Id    string
	Token string
}

type AuthResponse struct {
	User struct {
		Name string `json:"Name"`
		Id   string `json:"Id"`
	} `json:"User"`
	SessionInfo struct {
		Id string `json:"Id"`
	} `json:"SessionInfo"`
	AccessToken string `json:"AccessToken"`
}

type QuickConnectResponse struct {
	Authenticated bool   `json:"Authenticated"`
	Secret        string `json:"Secret"`
	Code          string `json:"Code"`
}

type ItemsResponse struct {
	Items []Item `json:"Items"`
}

type Item struct { //Libraries, Albums, Songs
	Name         string   `json:"Name"`
	Id           string   `json:"Id"`
	RunTimeTicks uint64   `json:"RunTimeTicks"` //for songs only
	Artists      []string `json:"Artists"`      //for songs only
	ProviderIds  struct { //songs only
		MBTrack string `json:"MusicBrainzTrack"`
	} `json:"ProviderIds"`
}

// songs only obv
func (s Item) FormatDuration() string {
	totalSeconds := s.RunTimeTicks / 10_000 / 1_000
	minutes := totalSeconds / 60
	seconds := totalSeconds % 60
	minutesF, secondsF := fmt.Sprintf("%d", minutes), fmt.Sprintf("%d", seconds)
	if minutes < 10 {
		minutesF = "0" + minutesF
	}
	if seconds < 10 {
		secondsF = "0" + secondsF
	}
	return minutesF + ":" + secondsF
}
