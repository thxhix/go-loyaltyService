//go:generate easyjson -all

package models

import (
	"database/sql"
	"time"
)

const (
	StatusNew        = 1
	StatusProcessing = 2
	StatusInvalid    = 3
	StatusProcessed  = 4
)

type OrderStatus string

const (
	StatusNewResponse        OrderStatus = "NEW"
	StatusProcessingResponse OrderStatus = "PROCESSING"
	StatusInvalidResponse    OrderStatus = "INVALID"
	StatusProcessedResponse  OrderStatus = "PROCESSED"
)

func MapInternalStatusToResponse(status int) OrderStatus {
	switch status {
	case StatusNew:
		return StatusNewResponse
	case StatusProcessing:
		return StatusProcessingResponse
	case StatusInvalid:
		return StatusInvalidResponse
	case StatusProcessed:
		return StatusProcessedResponse
	default:
		return StatusInvalidResponse
	}
}

type Order struct {
	ID        string          `db:"id"`
	Number    string          `db:"number"`
	UserID    string          `db:"user_id"`
	Status    int             `db:"status"`
	Accrual   sql.NullFloat64 `db:"accrual"`
	Withdrawn sql.NullFloat64 `db:"withdrawn"`
	CreatedAt time.Time       `db:"created_at"`
}

//easyjson:json
type OrderList []*Order

//easyjson:json
type OrderResponse struct {
	Accrual      float64   `json:"accrual,omitempty"`
	Number       string    `json:"number"`
	Status       int       `json:"-"`
	StatusText   string    `json:"status"`
	CreatedAt    time.Time `json:"-"`
	CreatedAtRFC string    `json:"uploaded_at"`
}

func (m *OrderResponse) FormatFields(accrual *sql.NullFloat64) {
	m.CreatedAtRFC = m.CreatedAt.Format(time.RFC3339)
	m.StatusText = string(MapInternalStatusToResponse(m.Status))
	if accrual.Valid {
		m.Accrual = accrual.Float64
	}
}

//easyjson:json
type OrderResponseList []*OrderResponse
