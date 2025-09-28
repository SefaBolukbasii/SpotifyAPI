package repositories

import (
	db "spotifyAPI/config"
	"spotifyAPI/models"
)

func GetUser(id string) (models.User, error) {
	row := db.Db.QueryRow("SELECT t_users.id,t_users.username,t_users.accountType,t_users.cash,t_roles.name FROM t_users  INNER JOIN t_roles ON t_users.roleId=t_roles.id WHERE t_users.id = $1", id)
	var User models.User
	err := row.Scan(&User.Id, &User.Username, &User.AccountType, &User.Cash, &User.Roles)
	if err != nil {
		return models.User{}, err
	}
	return User, nil
}
func UpdateUser(id string, username string, password string) error {
	_, err := db.Db.Exec("UPDATE t_users SET username = $1, password = $2 WHERE id = $3", username, password, id)
	if err != nil {
		return err
	}
	return nil
}
func DeleteUser(id string) error {
	_, err := db.Db.Exec("DELETE FROM t_users WHERE id = $1", id)
	if err != nil {
		return err
	}
	return nil
}
func GetAllUsers() ([]models.User, error) {
	rows, err := db.Db.Query("SELECT t_users.id,t_users.username,t_users.accountType,t_users.cash,t_roles.name FROM t_users  INNER JOIN t_roles ON t_users.roleId=t_roles.id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var User models.User
		err := rows.Scan(&User.Id, &User.Username, &User.AccountType, &User.Cash, &User.Roles)
		if err != nil {
			return nil, err
		}
		users = append(users, User)
	}
	return users, nil
}
func GetPremiumCupon(id string, cuponId string) error {
	row := db.Db.QueryRow("SELECT discount FROM t_cupons WHERE id = $1 and userId=$2", cuponId, id)
	var discount int
	err := row.Scan(&discount)
	if err != nil {
		return err
	}
	kalanCash := 50 - discount
	_, err = db.Db.Exec("DELETE FROM t_cupons WHERE id = $1", cuponId)
	if err != nil {
		return err
	}
	_, err = db.Db.Exec("UPDATE t_users SET accountType = 'premium',cash=cash-$1 WHERE id = $2", kalanCash, id)
	if err != nil {
		return err
	}
	return nil

}
func GetPremium(id string) error {
	_, err := db.Db.Exec("UPDATE t_users SET accountType = 'premium',cash=cash-50 WHERE id = $1", id)
	if err != nil {
		return err
	}
	return nil
}
