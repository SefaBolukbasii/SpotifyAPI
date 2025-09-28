package dto

type LoginUser struct {
	Id          string `json:"id"`
	Username    string `json:"username"`
	AccountType string `json:"account_type"`
	Cash        int    `json:"cash"`
	Roles       string `json:"roles"`
}
