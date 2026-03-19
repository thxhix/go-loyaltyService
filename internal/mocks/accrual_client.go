package mocks

import (
	"github.com/stretchr/testify/mock"
	"github.com/thxhix/go-loyaltyService/internal/models"
)

type AccrualClientMock struct {
	mock.Mock
}

func (m *AccrualClientMock) GetOrderStatus(orderNumber string) (*models.AccrualResponseDTO, error) {
	args := m.Called(orderNumber)
	return args.Get(0).(*models.AccrualResponseDTO), args.Error(1)
}
