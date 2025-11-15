package api

type User struct {
	// Name  string
	Id    string
	Token string
}

type AuthResponse struct {
	User struct {
		// Name string `json:"Name"`
		Id string `json:"Id"`
	} `json:"User"`
	AccessToken string `json:"AccessToken"`
}

type AlbumResponse struct {
	Items []Album `json:"Items"`
}

type Album struct {
	Name string `json:"Name"`
	Id   string `json:"Id"`
}
