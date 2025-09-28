package models

type Song struct {
	Id         string `json:"id"`
	Name       string `json:"name"`
	SongerName string `json:"songer_name"`
}
