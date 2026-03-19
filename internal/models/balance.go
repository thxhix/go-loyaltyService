//go:generate easyjson -all

package models

import (
	"time"
)

//easyjson:json
type BalanceResponse struct {
	Current   float64 `json:"current"`
	Withdrawn float64 `json:"withdrawn"`
}

//easyjson:json
type WithdrawRequest struct {
	OrderNumber string  `json:"order"`
	Amount      float64 `json:"sum"`
}

//easyjson:json
type WithdrawalsResponse struct {
	OrderNumber    string    `json:"order"`
	Amount         float64   `json:"sum"`
	ProcessedAt    time.Time `json:"-"`
	ProcessedAtRFC string    `json:"processed_at"`
}

func (m *WithdrawalsResponse) FormatFields() {
	m.ProcessedAtRFC = m.ProcessedAt.Format(time.RFC3339)
}

//easyjson:json
type WithdrawalsResponseList []*WithdrawalsResponse
