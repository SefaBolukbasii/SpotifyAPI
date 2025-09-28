package repositories

import (
	"errors"
	dto "spotifyAPI/DTO"
	db "spotifyAPI/config"
	"spotifyAPI/models"
)

func GetMyPlaylists(id string) ([]dto.GetPlaylist, error) {
	rows, err := db.Db.Query("SELECT id,name FROM t_playlists WHERE userId=$1", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var playlists []dto.GetPlaylist
	for rows.Next() {
		var playlist dto.GetPlaylist
		err := rows.Scan(&playlist.Id, &playlist.Name)
		if err != nil {
			return nil, err
		}
		playlists = append(playlists, playlist)
	}
	return playlists, nil
}
func GetMyPlaylistID(id string, userId string) (dto.GetPlaylist, error) {
	row := db.Db.QueryRow("SELECT id,name FROM t_playlists WHERE id=$1 AND userId=$2", id, userId)
	var playlist dto.GetPlaylist
	err := row.Scan(&playlist.Id, &playlist.Name)
	if err != nil {
		return dto.GetPlaylist{}, err
	}
	return playlist, nil
}
func AddPlaylist(playlist models.Playlist, userId string) error {
	_, err := db.Db.Exec("INSERT INTO t_playlists (name,userId) VALUES ($1,$2)", playlist.Name, userId)
	if err != nil {
		return err
	}
	return nil
}
func DeletePlaylist(id string, userId string) error {
	_, err := db.Db.Exec("DELETE FROM t_playlists WHERE id = $1 AND userId=$2", id, userId)
	if err != nil {
		return err
	}
	return nil
}
func PlaylistAddSong(playlistId string, songId string, userId string, accountType string) error {
	var KontrolId string
	err := db.Db.QueryRow("SELECT userId FROM t_playlists WHERE id=$1", playlistId).Scan(&KontrolId)
	if err != nil {
		return err
	}
	if KontrolId == userId {
		if accountType == "premium" {
			_, err := db.Db.Exec("INSERT INTO t_playlist_songs (playlistId,songId) VALUES ($1,$2) ", playlistId, songId)
			if err != nil {
				return err
			}
			return nil
		} else if accountType == "free" {
			var songCount int
			err := db.Db.QueryRow("SELECT COUNT(*) FROM t_playlist_songs WHERE playlistId=$1", playlistId).Scan(&songCount)
			if err != nil {
				return err
			}
			if songCount < 5 {
				_, err := db.Db.Exec("INSERT INTO t_playlist_songs (playlistId,songId) VALUES ($1,$2) ", playlistId, songId)
				if err != nil {
					return err
				}
				return nil
			} else {
				return errors.New("you have reached the limit of 5 songs in your playlist")
			}
		} else {
			return errors.New("invalid account type")
		}
	}
	return errors.New("you are not the owner of this playlist")
}
func GetPlaylistUser(userId string) ([]models.Playlist, error) {
	rows, err := db.Db.Query(`
    SELECT 
        t_playlists.id,
        t_playlists.name,
        t_songs.id,
        t_songs.name,
        t_songs.songerName
    FROM 
        t_playlists
    INNER JOIN 
        t_playlist_songs ON t_playlist_songs.playlistId = t_playlists.id
    INNER JOIN 
        t_songs ON t_songs.id = t_playlist_songs.songId
    WHERE 
        t_playlists.userId = $1
`, userId)
	if err != nil {
		return nil, err
	}
	playlistMap := make(map[string]*models.Playlist)
	for rows.Next() {
		var (
			playlistId   string
			playlistName string
			songId       string
			songName     string
			songerName   string
		)
		err := rows.Scan(&playlistId, &playlistName, &songId, &songName, &songerName)
		if err != nil {
			return nil, err
		}
		pl, ok := playlistMap[playlistId]
		if !ok {
			pl = &models.Playlist{
				Id:   playlistId,
				Name: playlistName,
			}
			playlistMap[playlistId] = pl
		}
		pl.Songs = append(pl.Songs, models.Song{
			Id:         songId,
			Name:       songName,
			SongerName: songerName,
		})
	}
	var playlists []models.Playlist
	for _, p := range playlistMap {
		playlists = append(playlists, *p)
	}
	return playlists, nil
}
func GetPlaylistSongUser(songId string) (models.Song, error) {
	row := db.Db.QueryRow("SELECT t_songs.id,t_songs.name,t_songs.songerName from t_songs where t_songs.id=$1", songId)
	var song models.Song
	err := row.Scan(&song.Id, &song.Name, &song.SongerName)
	if err != nil {
		return models.Song{}, err
	}
	return song, nil
}
