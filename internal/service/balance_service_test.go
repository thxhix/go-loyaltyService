package service_test

import (
	"github.com/stretchr/testify/assert"
	"github.com/thxhix/go-loyaltyService/internal/mocks"
	"github.com/thxhix/go-loyaltyService/internal/models"
	"github.com/thxhix/go-loyaltyService/internal/service"
	"testing"
)

func TestBalanceService_GetUserBalance_Success(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)
	s := service.NewBalanceService(mockRepo)

	userID := "user-123"

	mockRepo.On("GetUserCurrentBalance", userID).Return(150.75, nil)
	mockRepo.On("GetUserWithdrawalBalance", userID).Return(50.25, nil)

	balance, err := s.GetUserBalance(userID)

	assert.NoError(t, err)
	assert.Equal(t, 150.75, balance.Current)
	assert.Equal(t, 50.25, balance.Withdrawn)

	mockRepo.AssertExpectations(t)
}

func TestBalanceService_GetCurrentBalance_Success(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)
	s := service.NewBalanceService(mockRepo)

	userID := "user-123"
	mockRepo.On("GetUserCurrentBalance", userID).Return(200.50, nil)

	currentBalance, err := s.GetCurrentBalance(userID)

	assert.NoError(t, err)
	assert.Equal(t, 200.50, currentBalance)

	mockRepo.AssertExpectations(t)
}

func TestBalanceService_GetWithdrawalBalance_Success(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)
	s := service.NewBalanceService(mockRepo)

	userID := "user-123"
	mockRepo.On("GetUserWithdrawalBalance", userID).Return(75.00, nil)

	withdrawnBalance, err := s.GetWithdrawalBalance(userID)

	assert.NoError(t, err)
	assert.Equal(t, 75.00, withdrawnBalance)

	mockRepo.AssertExpectations(t)
}

func TestBalanceService_MakeWithdraw_Success(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)
	s := service.NewBalanceService(mockRepo)

	userID := "user-123"
	withdrawRequest := &models.WithdrawRequest{
		OrderNumber: "order-789",
		Amount:      30.00,
	}

	mockRepo.On("CreateWithdraw", userID, withdrawRequest.OrderNumber, withdrawRequest.Amount).Return(nil)

	err := s.MakeWithdraw(userID, withdrawRequest)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestBalanceService_GetWithdrawalsList_Success(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)
	s := service.NewBalanceService(mockRepo)

	userID := "user-123"
	withdrawalsList := models.WithdrawalsResponseList{
		&models.WithdrawalsResponse{OrderNumber: "order-1", Amount: 25.00},
		&models.WithdrawalsResponse{OrderNumber: "order-2", Amount: 30.50},
	}

	mockRepo.On("GetUserWithdrawals", userID).Return(withdrawalsList, nil)

	list, err := s.GetWithdrawalsList(userID)

	assert.NoError(t, err)
	assert.Len(t, list, 2)
	assert.Equal(t, withdrawalsList, list)

	mockRepo.AssertExpectations(t)
}
