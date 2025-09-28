package services

import (
	dto "spotifyAPI/DTO"
	"spotifyAPI/models"
	"spotifyAPI/repositories"
	"time"
)

func GetMyPlaylists(id string) ([]dto.GetPlaylist, error) {
	playlist, err := repositories.GetMyPlaylists(id)
	if err != nil {
		return nil, err
	}
	return playlist, nil
}
func GetMyPlaylistID(id string, userId string) (dto.GetPlaylist, error) {
	playlist, err := repositories.GetMyPlaylistID(id, userId)
	if err != nil {
		return dto.GetPlaylist{}, err
	}
	return playlist, nil
}
func AddPlaylist(playlist models.Playlist, userId string) error {
	err := repositories.AddPlaylist(playlist, userId)
	if err != nil {
		return err
	}
	return nil
}
func DeletePlaylist(id string, userId string) error {
	err := repositories.DeletePlaylist(id, userId)
	if err != nil {
		return err
	}
	return nil
}
func PlaylistAddSong(playlistID string, songID string, userId string, account_type string, expire_str string) error {
	var account_type_tmp string
	expireTime, err := time.Parse(time.RFC3339, expire_str)
	if err != nil {
		return err
	}
	// Şu anki zamanla karşılaştır
	if time.Now().After(expireTime) {
		account_type_tmp = "free"
	} else {
		account_type_tmp = "premium"
	}
	err = repositories.PlaylistAddSong(playlistID, songID, userId, account_type_tmp)
	if err != nil {
		return err
	}
	return nil
}
func GetPlaylistUser(userId string) ([]models.Playlist, error) {
	playlists, err := repositories.GetPlaylistUser(userId)
	if err != nil {
		return nil, err
	}
	return playlists, nil
}
func GetPlaylistSongUser(songID string) (models.Song, error) {
	song, err := repositories.GetPlaylistSongUser(songID)
	if err != nil {
		return models.Song{}, err
	}
	return song, nil
}
