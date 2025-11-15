package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

var baseURL string
var version string = "0.0.1"

var user User

func Init() {
	godotenv.Load()
	baseURL = os.Getenv("BASE_URL")
	user = User{
		Id: os.Getenv("USER_ID"),
		Token: os.Getenv("API_KEY"),
	}
}

func LoginCredentials(u string, p string) (err error) {
	payloadBytes, err := json.Marshal(map[string]string{
		"Username": u, "Pw": p,
	})
	if err != nil {
		fmt.Printf("Failed to marshal json: %v\n", err.Error())
		return
	}
	body := bytes.NewReader(payloadBytes)
	req, err := http.NewRequest(http.MethodPost, baseURL+"/Users/AuthenticateByName", body)
	if err != nil {
		fmt.Printf("Failed to initialize request: %v\n", err.Error())
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization",
		fmt.Sprintf(`MediaBrowser Client="Gofin", Device="Gofin", DeviceId="Gofin-%v", Version="%s"`, uuid.New(), version))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Printf("Failed to send HTTP request: %v\n", err.Error())
		return
	}
	if resp.StatusCode != 200 {
		err = &BadLogin{
			resp.StatusCode, "Failed to log-in: Got: " + resp.Status,
		}
		fmt.Println(err.Error())
		return
	}
	defer resp.Body.Close()
	var authResponse AuthResponse
	if err = json.NewDecoder(resp.Body).Decode(&authResponse); err != nil {
		fmt.Printf("Failed to parse response: %v\n", err.Error())
		return
	}
	user = User{
		Id:    authResponse.User.Id,
		Token: authResponse.AccessToken,
	}
	keys, err := godotenv.Read(".env")
	if err != nil {
		fmt.Printf("Couldn't access .env, skipping saving... %v", err.Error())
		err = nil
		return
	}
	keys["API_KEY"] = user.Token
	keys["USER_ID"] = user.Id
	if err = godotenv.Write(keys, ".env"); err != nil {
		fmt.Printf("Couldn't write to .env, skipping saving... %v", err.Error())
		err = nil
		return
	}
	return
}

func SetServerURL(u string) (err error) {
	keys, err := godotenv.Unmarshal(".env")
	if err != nil {
		fmt.Printf("Couldn't access .env: %v", err.Error())
		return
	}
	keys["BASE_URL"] = u
	if err = godotenv.Write(keys, ".env"); err != nil {
		fmt.Printf("Couldn't write to .env: %v", err.Error())
		return
	}
	baseURL = u
	// godotenv.Overload()
	// baseURL = os.Getenv("BASE_URL")
	return
}

func GetAlbums() (albums []Album, err error) {
	fmt.Print(baseURL+"asd")
	req, err := http.NewRequest(http.MethodGet,baseURL+"/Users/"+user.Id+"/Items", nil)
	if err != nil {
		fmt.Printf("Failed to initialize request: %v\n", err.Error())
		return
	}
	params := url.Values{}
	params.Add("Limit","100")
	params.Add("StartIndex","0")
	params.Add("Recursive","true")
	params.Add("IncludeItemTypes","MusicAlbum")
	params.Add("SortOrder","Ascending")
	params.Add("SortBy","SortName")
	// params.Add("excludeItemTypes","Audio,MusicVideo,Series,Movie,Episode,Folder,Playlist")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("MediaBrowser Token=%v",user.Token))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Printf("Failed to send HTTP request: %v\n", err.Error())
	}
	defer resp.Body.Close()
	var albumResponse AlbumResponse
	if err = json.NewDecoder(resp.Body).Decode(&albumResponse); err != nil {
		fmt.Printf("Failed to parse response: %v\n", err.Error())
		return
	}
	albums = albumResponse.Items
	return
}
