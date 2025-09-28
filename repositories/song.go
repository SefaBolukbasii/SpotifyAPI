package repositories

import (
	db "spotifyAPI/config"
	"spotifyAPI/models"
)

func AddSong(song models.Song) error {
	_, err := db.Db.Exec("INSERT INTO t_songs (name,songerName) VALUES ($1,$2)", song.Name, song.SongerName)
	if err != nil {
		return err
	}
	return nil
}
func DeleteSong(id string) error {
	_, err := db.Db.Exec("DELETE FROM t_songs WHERE id = $1 ", id)
	if err != nil {
		return err

	}
	return nil
}
func UpdateSong(song models.Song, id string) error {
	_, err := db.Db.Exec("UPDATE t_songs SET name=$1,songerName=$2 WHERE id=$3", song.Name, song.SongerName, id)
	if err != nil {
		return err

	}
	return nil
}
func GetAllSongs(page int) ([]models.Song, error) {
	offset := page * 10
	rows, err := db.Db.Query("SELECT id,name,songerName from t_songs ORDER BY clickCount DESC LIMIT 10 OFFSET $1", offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var songs []models.Song
	for rows.Next() {
		var song models.Song
		err := rows.Scan(&song.Id, &song.Name, &song.SongerName)
		if err != nil {
			return nil, err
		}
		songs = append(songs, song)
	}
	return songs, nil
}
func GetSong(id string) (models.Song, error) {
	row := db.Db.QueryRow("SELECT name,songerName from t_songs WHERE id=$1", id)
	var song models.Song
	err := row.Scan(&song.Name, &song.SongerName)
	if err != nil {
		return models.Song{}, err
	}
	return song, nil
}
