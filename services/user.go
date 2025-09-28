package services

import (
	"spotifyAPI/models"
	"spotifyAPI/repositories"
)

func GetUser(id string) (models.User, error) {
	User, err := repositories.GetUser(id)
	if err != nil {
		return models.User{}, err
	}
	return User, nil
}
func UpdateUser(id string, username string, password string) error {
	err := repositories.UpdateUser(id, username, password)
	if err != nil {
		return err
	}
	return nil
}
func DeleteUser(id string) error {
	err := repositories.DeleteUser(id)
	if err != nil {
		return err
	}
	return nil
}
func GetAllUsers() ([]models.User, error) {
	users, err := repositories.GetAllUsers()
	if err != nil {
		return nil, err
	}
	return users, nil
}
