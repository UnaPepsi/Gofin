package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

var baseURL string
var version string = "0.0.1"

var user User

type SortBy string

const (
	IndexNumber          SortBy = "IndexNumber"
	ParentIndexNumber    SortBy = "ParentIndexNumber"
	SeriesDatePlayed     SortBy = "SeriesDatePlayed"
	DateLastContentAdded SortBy = "DateLastContentAdded"
	IsFavoriteOrLiked    SortBy = "IsFavoriteOrLiked"
	Studio               SortBy = "Studio"
	AirTime              SortBy = "AirTime"
	VideoBitRate         SortBy = "VideoBitRate"
	SeriesSortName       SortBy = "SeriesSortName"
	IsPlayed             SortBy = "IsPlayed"
	IsUnplayed           SortBy = "IsUnplayed"
	IsFolder             SortBy = "IsFolder"
	CriticRating         SortBy = "CriticRating"
	PlayCount            SortBy = "PlayCount"
	ProductionYear       SortBy = "ProductionYear"
	CommunityRating      SortBy = "CommunityRating"
	Runtime              SortBy = "Runtime"
	Random               SortBy = "Random"
	Name                 SortBy = "Name"
	SortName             SortBy = "SortName"
	StartDate            SortBy = "StartDate"
	PremiereDate         SortBy = "PremiereDate"
	DatePlayed           SortBy = "DatePlayed"
	OfficialRating       SortBy = "OfficialRating"
	DateCreated          SortBy = "DateCreated"
	Artist               SortBy = "Artist"
	AlbumArtist          SortBy = "AlbumArtist"
	Album                SortBy = "Album"
	AiredEpisodeOrder    SortBy = "AiredEpisodeOrder"
	Default              SortBy = "Default"
)

type SortOrder string

const (
	Ascending  SortOrder = "Ascending"
	Descending SortOrder = "Descending"
)

func Init() {
	godotenv.Load()
	baseURL = os.Getenv("BASE_URL")
	user = User{
		Id:    os.Getenv("USER_ID"),
		Token: os.Getenv("API_KEY"),
	}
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
		fmt.Sprintf(`MediaBrowser Client="Gofin", Device="Gofin", DeviceId="Gofin-%v", Version="%s"`, uuid.New(), version))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("Failed to send HTTP request: %v\n", err.Error())
		return
	}
	if resp.StatusCode != 200 {
		err = &BadRequest{
			resp.StatusCode, "Failed to log-in: Got: " + resp.Status,
		}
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
	}
	keys, err := godotenv.Read(".env")
	if err != nil {
		log.Printf("Couldn't access .env, skipping saving... %v", err.Error())
		err = nil
		return
	}
	keys["API_KEY"] = user.Token
	keys["USER_ID"] = user.Id
	if err = godotenv.Write(keys, ".env"); err != nil {
		log.Printf("Couldn't write to .env, skipping saving... %v", err.Error())
		err = nil
		return
	}
	return
}

func SetServerURL(u string) (err error) {
	keys, err := godotenv.Unmarshal(".env")
	if err != nil {
		log.Printf("Couldn't access .env: %v", err.Error())
		return
	}
	keys["BASE_URL"] = u
	if err = godotenv.Write(keys, ".env"); err != nil {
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
	// params.Add("SortBy", "SortName")
	params.Add("SortBy", string(sortBy))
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

// TODO: maybe add a fake album thats just favorites?
func GetSongs(album string, sortBy SortBy, sortOrder SortOrder) (songs []Item, err error) {
	params := url.Values{}
	params.Add("StartIndex", "0")
	params.Add("SortOrder", string(sortOrder))
	// params.Add("SortBy", "DateCreated")
	params.Add("SortBy", string(sortBy))
	params.Add("MediaTypes", "Audio")
	params.Add("ParentId", album)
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
	return baseURL + "/Audio/" + song + "/stream?static=true"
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
		err = &BadRequest{
			resp.StatusCode, "Failed to get song: Got: " + resp.Status,
		}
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
