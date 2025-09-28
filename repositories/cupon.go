package repositories

import (
	dto "spotifyAPI/DTO"
	db "spotifyAPI/config"
	"spotifyAPI/models"
)

func CreateCupon(cupon models.Cupon) error {
	if cupon.UserId != "" {
		_, err := db.Db.Exec("INSERT INTO t_cupons (name,discount,userId) VALUES ($1,$2,$3)", cupon.Name, cupon.Discount, cupon.UserId)
		if err != nil {
			return err
		}
	} else {
		_, err := db.Db.Exec("INSERT INTO t_cupons (name,discount) VALUES ($1,$2)", cupon.Name, cupon.Discount)
		if err != nil {
			return err
		}
	}
	return nil
}
func AssignCupon(cuponId string, userId string) error {
	_, err := db.Db.Exec("UPDATE t_cupons SET userId=$1 WHERE id=$2", userId, cuponId)
	if err != nil {
		return err
	}
	return nil
}
func GetCupon(userId string) ([]dto.GetCupon, error) {
	rows, err := db.Db.Query("SELECT id,name,discount FROM t_cupons WHERE userId=$1", userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cupons []dto.GetCupon
	for rows.Next() {
		var cupon dto.GetCupon
		err := rows.Scan(&cupon.Id, &cupon.Name, &cupon.Discount)
		if err != nil {
			return nil, err
		}
		cupons = append(cupons, cupon)
	}
	return cupons, nil
}
func ListCupons() ([]dto.GetCupon, error) {
	rows, err := db.Db.Query("SELECT id,name,discount FROM t_cupons")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cupons []dto.GetCupon
	for rows.Next() {
		var cupon dto.GetCupon
		err := rows.Scan(&cupon.Id, &cupon.Name, &cupon.Discount)
		if err != nil {
			return nil, err
		}
		cupons = append(cupons, cupon)
	}
	return cupons, nil
}
