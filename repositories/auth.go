package repositories

import (
	dto "spotifyAPI/DTO"
	db "spotifyAPI/config"
	"spotifyAPI/models"
)

func Login(username string, password string) (dto.LoginUser, error) {
	row := db.Db.QueryRow("SELECT t_users.id,t_users.username,t_users.accountType,t_users.cash,t_roles.name FROM t_users  INNER JOIN t_roles ON t_users.roleId=t_roles.id WHERE t_users.username = $1 AND t_users.password = $2", username, password)
	var User dto.LoginUser
	err := row.Scan(&User.Id, &User.Username, &User.AccountType, &User.Cash, &User.Roles)
	if err != nil {
		return dto.LoginUser{}, err
	}
	return User, nil
}
func Register(user models.User) error {
	_, err := db.Db.Exec("INSERT INTO t_users (username,password,accountType,cash,roleId) VALUES ($1,$2,$3,$4,(Select id from t_roles where name=$5))", user.Username, user.Password, "free", user.Cash, user.Roles)
	if err != nil {
		return err
	}
	return nil
}
