package dto

type CuponAssign struct {
	CuponID string `json:"cuponId"`
	UserID  string `json:"userId"`
}

type GetCupon struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	Discount int    `json:"discount"`
}
