package service_test

import (
	"database/sql"
	"github.com/stretchr/testify/assert"
	"github.com/thxhix/go-loyaltyService/internal/errors"
	"github.com/thxhix/go-loyaltyService/internal/mocks"
	"github.com/thxhix/go-loyaltyService/internal/models"
	"github.com/thxhix/go-loyaltyService/internal/service"
	"testing"
	"time"
)

func TestOrderService_LoadOrder(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)

	number := "4539148803436467"

	order := &models.Order{
		Number: number,
		UserID: "1",
	}

	mockRepo.On("GetOrderByNumber", number).Return(models.Order{}, sql.ErrNoRows)
	mockRepo.On("AddOrder", order).Return(nil)

	s := service.NewOrderService(mockRepo)

	err := s.LoadOrder(order.UserID, order.Number)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestOrderService_LoadOrder_Invalid_Luhn(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)

	number := "4539148803"

	order := &models.Order{
		Number: number,
		UserID: "1",
	}

	s := service.NewOrderService(mockRepo)

	err := s.LoadOrder(order.UserID, order.Number)

	assert.ErrorIs(t, errors.ErrOrderInvalidNumber, err)
	mockRepo.AssertExpectations(t)
}

func TestOrderService_LoadOrder_By_Other_User(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)

	number := "4539148803436467"

	order := &models.Order{
		Number: number,
		UserID: "1",
	}

	mockRepo.On("GetOrderByNumber", number).Return(*order, nil)

	s := service.NewOrderService(mockRepo)

	err := s.LoadOrder("2", order.Number)

	assert.ErrorIs(t, errors.ErrOrderLoadedByOtherUser, err)
	mockRepo.AssertExpectations(t)
}

func TestOrderService_LoadOrder_Already_Exists(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)

	number := "4539148803436467"

	order := &models.Order{
		Number: number,
		UserID: "1",
	}

	mockRepo.On("GetOrderByNumber", number).Return(*order, nil)

	s := service.NewOrderService(mockRepo)

	err := s.LoadOrder("1", order.Number)

	assert.ErrorIs(t, errors.ErrOrderAlreadyExist, err)
	mockRepo.AssertExpectations(t)
}

func TestOrderService_GetOrdersList(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)

	ordersList := models.OrderResponseList{
		&models.OrderResponse{
			Accrual:      333.3,
			Number:       "4539148803436467",
			Status:       1,
			StatusText:   string(models.StatusNewResponse),
			CreatedAt:    time.Now(),
			CreatedAtRFC: time.Now().Format(time.RFC3339),
		},
	}

	mockRepo.On("GetOrdersByUser", "1").Return(ordersList, nil)

	s := service.NewOrderService(mockRepo)

	list, err := s.GetOrdersList("1")

	assert.NoError(t, err)
	assert.NotEmpty(t, list)
	mockRepo.AssertExpectations(t)
}

func TestOrderService_GetOrdersList_Empty(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)

	ordersList := models.OrderResponseList{}

	mockRepo.On("GetOrdersByUser", "1").Return(ordersList, nil)

	s := service.NewOrderService(mockRepo)

	list, err := s.GetOrdersList("1")

	assert.NoError(t, err)
	assert.Empty(t, list)
	mockRepo.AssertExpectations(t)
}
