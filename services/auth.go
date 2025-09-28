package services

import (
	dto "spotifyAPI/DTO"
	"spotifyAPI/models"
	"spotifyAPI/repositories"
)

func Login(username string, password string) (dto.LoginUser, error) {
	User, err := repositories.Login(username, password)
	if err != nil {
		return dto.LoginUser{}, err
	}
	return User, nil
}
func Register(user models.User) error {
	err := repositories.Register(user)
	if err != nil {
		return err
	}
	return nil
}
