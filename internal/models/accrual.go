//go:generate easyjson -all

package models

const (
	StatusRegisteredAccrual string = "REGISTERED"
	StatusInvalidAccrual    string = "INVALID"
	StatusProcessingAccrual string = "PROCESSING"
	StatusProcessedAccrual  string = "PROCESSED"
)

func MapAccrualStatusToInternal(status string) (int, bool) {
	switch status {
	case StatusRegisteredAccrual:
		return StatusNew, true
	case StatusProcessingAccrual:
		return StatusProcessing, true
	case StatusInvalidAccrual:
		return StatusInvalid, true
	case StatusProcessedAccrual:
		return StatusProcessed, true
	default:
		return 0, false
	}
}

//easyjson:json
type AccrualResponseDTO struct {
	Order   string  `json:"order"`
	Status  string  `json:"status"`
	Accrual float64 `json:"accrual"`
}
