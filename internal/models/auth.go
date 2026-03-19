//go:generate easyjson -all

package models

//easyjson:json
type RegisterRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

//easyjson:json
type LoginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}
