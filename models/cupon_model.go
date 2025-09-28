package models

type Cupon struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	Discount int    `json:"discount"`
	UserId   string `json:"user_id"`
}
