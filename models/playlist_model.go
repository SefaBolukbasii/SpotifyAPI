package models

type Playlist struct {
	Id     string `json:"id"`
	Name   string `json:"name"`
	UserId string `json:"user_id"`
	Songs  []Song `json:"songs"`
}
