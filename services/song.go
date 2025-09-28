package services

import (
	"spotifyAPI/models"
	"spotifyAPI/repositories"
)

func AddSong(song models.Song) error {
	err := repositories.AddSong(song)
	if err != nil {
		return err
	}
	return nil
}
func DeleteSong(id string) error {
	err := repositories.DeleteSong(id)
	if err != nil {
		return err
	}
	return nil
}
func UpdateSong(song models.Song, id string) error {
	err := repositories.UpdateSong(song, id)
	if err != nil {
		return err
	}
	return nil
}
func GetAllSongs(page int) ([]models.Song, error) {
	songs, err := repositories.GetAllSongs(page)
	if err != nil {
		return nil, err
	}
	return songs, nil
}
func GetSong(id string) (models.Song, error) {
	song, err := repositories.GetSong(id)
	if err != nil {
		return models.Song{}, err
	}
	return song, nil
}
