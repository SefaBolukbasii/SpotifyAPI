package services

import (
	"spotifyAPI/repositories"
)

func GetPremiumCupon(id string, cuponId string) error {
	err := repositories.GetPremiumCupon(id, cuponId)
	if err != nil {
		return err
	}
	return nil
}
func GetPremium(id string) error {
	err := repositories.GetPremium(id)
	if err != nil {
		return err
	}
	return nil
}
