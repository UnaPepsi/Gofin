package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

var baseURL string

const Version string = "0.0.1"

var user User

//go:generate go run github.com/dmarkham/enumer -type=SortBy
type SortBy int

const (
	IndexNumber SortBy = iota
	DateLastContentAdded
	IsFavoriteOrLiked
	AirTime
	CriticRating
	PlayCount
	ProductionYear
	CommunityRating
	Random
	SortName
	DatePlayed
	OfficialRating
	DateCreated
	Artist
	Album
	Default
)

type SortOrder string
type PlayBackReport string

const (
	Ascending  SortOrder      = "Ascending"
	Descending SortOrder      = "Descending"
	Started    PlayBackReport = ""
	Progress   PlayBackReport = "/Progress"
	Stopped    PlayBackReport = "/Stopped"
)

var playSessionId string = uuid.NewString()
var EnvPath string

func Init() {
	config, err := os.UserConfigDir()
	if err != nil {
		log.Fatalf("Couldn't get config dir: %v", err.Error())
	}
	EnvPath = config + "/gofin/.env"
	err = godotenv.Load(EnvPath)
	if os.IsNotExist(err) {
		if _, err := os.Create(EnvPath); err != nil {
			log.Fatalf("Couldn't create .env file: %v", err.Error())
		}
		godotenv.Load(EnvPath)
	}
	baseURL = os.Getenv("BASE_URL")
	user = User{
		Id:    os.Getenv("USER_ID"),
		Token: os.Getenv("API_KEY"),
	}
}

func GetUsername() string {
	return user.Name
}

func LoginAPIKey() bool {
	if baseURL == "" || user.Token == "" {
		return false
	}
	req, err := http.NewRequest(http.MethodGet, baseURL+"/Users/"+user.Id, nil)
	if err != nil {
		log.Printf("Failed to initialize request: %v\n", err.Error())
		return false
	}
	req.Header.Set("Authorization", fmt.Sprintf("MediaBrowser Token=%v", user.Token))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("Failed to send HTTP request: %v", err.Error())
		return false
	}
	defer resp.Body.Close()
	var loginResp map[string]any
	if err = json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		log.Printf("Failed to parse response: %v\n", err.Error())
		return false
	}
	user.Name = loginResp["Name"].(string)
	return resp.StatusCode == 200
}

func LoginCredentials(u string, p string) (err error) {
	payloadBytes, err := json.Marshal(map[string]string{
		"Username": u, "Pw": p,
	})
	if err != nil {
		log.Printf("Failed to marshal json: %v\n", err.Error())
		return
	}
	body := bytes.NewReader(payloadBytes)
	req, err := http.NewRequest(http.MethodPost, baseURL+"/Users/AuthenticateByName", body)
	if err != nil {
		log.Printf("Failed to initialize request: %v\n", err.Error())
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization",
		fmt.Sprintf(`MediaBrowser Client="Gofin", Device="Gofin", DeviceId="Gofin-%v", Version="%s"`, uuid.New(), Version))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("Failed to send HTTP request: %v\n", err.Error())
		return
	}
	if resp.StatusCode != 200 {
		err = errors.New("Failed to log-in: Got: " + resp.Status)
		log.Println(err.Error())
		return
	}
	defer resp.Body.Close()
	var authResponse AuthResponse
	if err = json.NewDecoder(resp.Body).Decode(&authResponse); err != nil {
		log.Printf("Failed to parse response: %v\n", err.Error())
		return
	}
	user = User{
		Id:    authResponse.User.Id,
		Token: authResponse.AccessToken,
		Name:  authResponse.User.Name,
	}
	keys, err := godotenv.Read(EnvPath)
	if err != nil {
		log.Printf("Couldn't access .env, skipping saving... %v", err.Error())
		err = nil
		return
	}
	keys["API_KEY"] = user.Token
	keys["USER_ID"] = user.Id
	if err = godotenv.Write(keys, EnvPath); err != nil {
		log.Printf("Couldn't write to .env, skipping saving... %v", err.Error())
		err = nil
		return
	}
	return
}

func LoginQuickConnect(c chan bool) (code string, err error) {
	req, err := http.NewRequest(http.MethodPost, baseURL+"/QuickConnect/Initiate", nil)
	if err != nil {
		log.Printf("Failed to initialize request: %v\n", err.Error())
		return
	}
	id := uuid.New()
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization",
		fmt.Sprintf(`MediaBrowser Client="Gofin", Device="Gofin", DeviceId="Gofin-%v", Version="%s"`, id, Version))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("Failed to send HTTP request: %v\n", err.Error())
		return
	}
	if resp.StatusCode != 200 {
		err = errors.New("Failed to get QuickConnect code, verify that the server has QuickConnect enabled: " + resp.Status)
		log.Println(err.Error())
		return
	}
	defer resp.Body.Close()
	var quickConnect QuickConnectResponse
	if err = json.NewDecoder(resp.Body).Decode(&quickConnect); err != nil {
		log.Printf("Failed to parse response: %v\n", err.Error())
		return
	}
	code = quickConnect.Code
	go loginWithQuickConnectSecret(quickConnect.Secret, id, c)
	return
}

func loginWithQuickConnectSecret(secret string, deviceId uuid.UUID, c chan bool) {
	//Quick Connect codes expire every 10 minutes
	//https://github.com/jellyfin/jellyfin/blob/32d80861211031e5ee66d5068679f43335e2bcbd/Emby.Server.Implementations/QuickConnect/QuickConnectManager.cs#L31C9-L31C40
	timeout := 600
	delay := 5
	for range timeout / delay {
		time.Sleep(time.Duration(delay) * time.Second)
		secretResp, err := http.Get(baseURL + "/QuickConnect/Connect?secret=" + secret)
		if err != nil {
			log.Printf("Failed to get quick connect status: %v\n", err.Error())
			continue
		}
		if secretResp.StatusCode == 404 {
			log.Printf("Quick Connect code expired")
			c <- false
			return
		}
		if secretResp.StatusCode != 200 {
			log.Printf("Failed to get quick connect status: %s\n", secretResp.Status)
			continue
		}
		defer secretResp.Body.Close()
		var qCStatus QuickConnectResponse
		if err = json.NewDecoder(secretResp.Body).Decode(&qCStatus); err != nil {
			log.Printf("Failed to parse response: %v\n", err.Error())
			continue
		}
		if qCStatus.Authenticated {
			payload, err := json.Marshal(map[string]string{
				"Secret": qCStatus.Secret,
			})
			if err != nil {
				log.Printf("Failed to parse json: %v\n", err.Error())
				c <- false
				return
			}
			body := bytes.NewReader(payload)
			qcAuthRq, err := http.NewRequest(http.MethodPost, baseURL+"/Users/AuthenticateWithQuickConnect", body)
			if err != nil {
				log.Printf("Failed to initialize HTTP request: %v\n", err.Error())
				c <- false
				return
			}
			qcAuthRq.Header.Set("Content-Type", "application/json")
			qcAuthRq.Header.Set("Authorization",
				fmt.Sprintf(`MediaBrowser Client="Gofin", Device="Gofin", DeviceId="Gofin-%v", Version="%s"`, deviceId, Version))
			qcAuthResp, err := http.DefaultClient.Do(qcAuthRq)
			if err != nil {
				log.Printf("Failed to send HTTP request:  %v\n", err.Error())
				c <- false
				return
			}
			if qcAuthResp.StatusCode != 200 {
				log.Println("Failed to log-in: Got:", qcAuthResp.StatusCode)
				c <- false
				return
			}
			defer qcAuthResp.Body.Close()
			var authResponse AuthResponse
			if err = json.NewDecoder(qcAuthResp.Body).Decode(&authResponse); err != nil {
				log.Printf("Failed to parse response: %v\n", err.Error())
				c <- false
				return
			}
			user = User{
				Id:    authResponse.User.Id,
				Token: authResponse.AccessToken,
				Name:  authResponse.User.Name,
			}
			c <- true
			keys, err := godotenv.Read(EnvPath)
			if err != nil {
				log.Printf("Couldn't access .env, skipping saving... %v", err.Error())
				return
			}
			keys["API_KEY"] = user.Token
			keys["USER_ID"] = user.Id
			if err = godotenv.Write(keys, EnvPath); err != nil {
				log.Printf("Couldn't write to .env, skipping saving... %v", err.Error())
				return
			}
		}
	}
	c <- false
}

func SetServerURL(u string) (err error) {
	keys, err := godotenv.Read(EnvPath)
	if err != nil {
		log.Printf("Couldn't access .env: %v", err.Error())
		return
	}
	keys["BASE_URL"] = u
	if err = godotenv.Write(keys, EnvPath); err != nil {
		log.Printf("Couldn't write to .env: %v", err.Error())
		return
	}
	baseURL = u
	// godotenv.Overload()
	// baseURL = os.Getenv("BASE_URL")
	return
}

func GetLibraries() (libraries []Item, err error) {
	params := url.Values{}
	params.Add("StartIndex", "0")
	// params.Add("Recursive","true")
	params.Add("SortOrder", "Ascending")
	params.Add("SortBy", "SortName")
	url := baseURL + "/Users/" + user.Id + "/Items?" + params.Encode()
	log.Printf("Trying to get libaries: %s\n", url)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		log.Printf("Failed to initialize request: %v\n", err.Error())
		return
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("MediaBrowser Token=%v", user.Token))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("Failed to send HTTP request: %v\n", err.Error())
	}
	defer resp.Body.Close()
	var libraryResponse ItemsResponse
	if err = json.NewDecoder(resp.Body).Decode(&libraryResponse); err != nil {
		log.Printf("Failed to parse response: %v\n", err.Error())
		return
	}
	libraries = libraryResponse.Items
	return
}

func GetAlbums(library string, sortBy SortBy, sortOrder SortOrder) (albums []Item, err error) {
	params := url.Values{}
	params.Add("StartIndex", "0")
	params.Add("Recursive", "true")
	params.Add("SortOrder", string(sortOrder))
	params.Add("SortBy", sortBy.String())
	params.Add("IncludeItemTypes", "MusicAlbum")
	params.Add("ParentId", library)
	url := baseURL + "/Users/" + user.Id + "/Items?" + params.Encode()
	log.Printf("Trying to get albums: %s\n", url)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		log.Printf("Failed to initialize request: %v\n", err.Error())
		return
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("MediaBrowser Token=%v", user.Token))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("Failed to send HTTP request: %v\n", err.Error())
	}
	defer resp.Body.Close()
	var albumsResponse ItemsResponse
	if err = json.NewDecoder(resp.Body).Decode(&albumsResponse); err != nil {
		log.Printf("Failed to parse response: %v\n", err.Error())
		return
	}
	albums = albumsResponse.Items
	return
}

// pretty sure if library is empty it returns all artists
func GetArtists(library string, sortBy SortBy, sortOrder SortOrder) (artists []Item, err error) {
	params := url.Values{}
	params.Add("SortOrder", string(Ascending))
	params.Add("SortBy", SortName.String())
	params.Add("MediaTypes", "Audio")
	params.Add("ParentId", library)
	url := baseURL + "/Artists?" + params.Encode()
	log.Printf("Trying to get artists: %s\n", url)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		log.Printf("Failed to initialize request: %v\n", err.Error())
		return
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("MediaBrowser Token=%v", user.Token))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("Failed to send HTTP request: %v\n", err.Error())
	}
	defer resp.Body.Close()
	var artistsResponse ItemsResponse
	if err = json.NewDecoder(resp.Body).Decode(&artistsResponse); err != nil {
		log.Printf("Failed to parse response: %v\n", err.Error())
		return
	}
	artists = artistsResponse.Items
	return

}

func GetAlbumSongs(album string, sortBy SortBy, sortOrder SortOrder) ([]Item, error) {
	m := map[string]string{"ParentId": album}
	return getSongs(m, sortBy, sortOrder)
}

func GetArtistSongs(artist string, sortBy SortBy, sortOrder SortOrder) ([]Item, error) {
	m := map[string]string{"ArtistIds": artist}
	return getSongs(m, sortBy, sortOrder)
}

func GetOnlyFavoriteSongs(sortBy SortBy, sortOrder SortOrder) ([]Item, error) {
	m := map[string]string{"IsFavorite": "true"}
	return getSongs(m, sortBy, sortOrder)
}

func GetSong(song string) (Item, error) {
	m := map[string]string{
		"Ids":song,
		"Limit":"1",
	}
	items, err := getSongs(m, Random, Descending) //sortBy and sortOrder shouldn't matter anyways
	if err != nil {
		return Item{}, err
	}
	return items[0], nil
}

func getSongs(p map[string]string, sortBy SortBy, sortOrder SortOrder) (songs []Item, err error) {
	params := url.Values{}
	params.Add("StartIndex", "0")
	params.Add("SortOrder", string(sortOrder))
	params.Add("SortBy", sortBy.String())
	params.Add("MediaTypes", "Audio")
	params.Add("Recursive", "true")
	params.Add("Fields", "ProviderIds")
	for k, v := range p {
		params.Add(k, v)
	}
	url := baseURL + "/Users/" + user.Id + "/Items?" + params.Encode()
	log.Printf("Trying to get songs: %s\n", url)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		log.Printf("Failed to initialize request: %v\n", err.Error())
		return
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("MediaBrowser Token=%v", user.Token))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("Failed to send HTTP request: %v\n", err.Error())
	}
	defer resp.Body.Close()
	var songsResponse ItemsResponse
	if err = json.NewDecoder(resp.Body).Decode(&songsResponse); err != nil {
		log.Printf("Failed to parse response: %v\n", err.Error())
		return
	}
	songs = songsResponse.Items
	return
}

func GetSongURL(song string) string {
	// return baseURL + "/Items/" + song + "/Download?api_key=" + user.Token
	return baseURL + "/Audio/" + song + "/stream?static=true&playSessionId=" + playSessionId
}

func GetSongImageURL(song string, width int, height int, musicBrainz bool) string {
	if musicBrainz {
		item, err := GetSong(song)
		if err != nil {
			log.Printf("Couldn't get song: %v\n", err.Error())
			return ""
		} else if item.ProviderIds.MBTrack == "" {
			log.Println("Couldn't get MusicBrainz track id. Is it in Jellyfin's metadata?")
			return ""
		}
		return "https://coverartarchive.org/release/" + item.ProviderIds.MBTrack + "/front"
	}
	params := url.Values{}
	params.Add("FillWidth", strconv.Itoa(width))
	params.Add("FillHeight", strconv.Itoa(height))
	return baseURL + "/Items/" + song + "/Images/Primary?" + params.Encode()
}

// unused
func GetSongBytes(song string) (b []byte, err error) {
	url := baseURL + "/Items/" + song + "/Download?api_key=" + user.Token
	resp, err := http.Get(url)
	if err != nil {
		log.Printf("Failed to send HTTP request: %v\n", err.Error())
		return
	}
	if resp.StatusCode >= 300 {
		err = errors.New("Failed to get song: Got: " + resp.Status)
		log.Println(err.Error())
		return
	}
	b, err = io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Failed to parse song body: %v", err.Error())
		return
	}
	return
}

func ReportPlayback(song string, seconds uint, reportType PlayBackReport, isPaused bool, isMuted bool) (err error) {
	ticks := SecondsToTicks(seconds)
	payloadBytes, err := json.Marshal(map[string]any{
		"CanSeek":       true,
		"ItemId":        song,
		"PositionTicks": ticks,
		"IsPaused":      isPaused,
		"IsMuted":       isMuted,
		"PlaySessionId": playSessionId,
	})
	if err != nil {
		log.Printf("Failed to marshal json: %v\n", err.Error())
		return
	}
	body := bytes.NewReader(payloadBytes)
	url := baseURL + "/Sessions/Playing" + string(reportType)
	log.Printf("Trying to report playback: %s. %d. %s\n", url, ticks, playSessionId)
	req, err := http.NewRequest(http.MethodPost, url, body)
	if err != nil {
		log.Printf("Failed to initialize request: %v\n", err.Error())
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("MediaBrowser Token=%v", user.Token))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("Failed to send HTTP request: %v\n", err.Error())
	}
	defer resp.Body.Close()
	if resp.StatusCode != 204 {
		err = errors.New("Failed to report playback state. Got: " + resp.Status)
		log.Println(err.Error())
	}
	return
}

// songs only
func SecondsToTicks(s uint) uint {
	return s * 1_000 * 10_000
}
