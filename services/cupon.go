package services

import (
	dto "spotifyAPI/DTO"
	"spotifyAPI/models"
	"spotifyAPI/repositories"
)

func CreateCupon(cupon models.Cupon) error {
	err := repositories.CreateCupon(cupon)
	if err != nil {
		return err
	}
	return nil
}
func AssignCupon(a dto.CuponAssign) error {
	cuponId := a.CuponID
	userId := a.UserID
	err := repositories.AssignCupon(cuponId, userId)
	if err != nil {
		return err
	}
	return nil
}
func GetCupon(userId string) ([]dto.GetCupon, error) {
	cupons, err := repositories.GetCupon(userId)
	if err != nil {
		return nil, err
	}
	return cupons, nil
}
func ListCupons() ([]dto.GetCupon, error) {
	cupons, err := repositories.ListCupons()
	if err != nil {
		return nil, err
	}
	return cupons, nil
}
