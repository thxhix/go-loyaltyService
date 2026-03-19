package service_test

import (
	"context"
	"database/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/thxhix/go-loyaltyService/internal/adapter/accrual"
	"github.com/thxhix/go-loyaltyService/internal/config"
	"github.com/thxhix/go-loyaltyService/internal/errors"
	"github.com/thxhix/go-loyaltyService/internal/mocks"
	"github.com/thxhix/go-loyaltyService/internal/models"
	"github.com/thxhix/go-loyaltyService/internal/service"
	"testing"
	"time"
)

func TestAccrualService_GetOrders_Success(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)
	cfg := &config.Config{}

	a := accrual.NewHTTPAccrualClient(cfg)
	s := service.NewAccrualService(mockRepo, a)

	getOrdersReturn := models.OrderList{
		&models.Order{ID: "1", Number: "1234567890", UserID: "1", Status: 1, CreatedAt: time.Now()},
	}
	mockRepo.On("GetUnreadyOrders").Return(getOrdersReturn, nil)

	ctx := context.Background()
	defer ctx.Done()

	orders, err := s.GetOrders(ctx)

	assert.NoError(t, err)
	assert.NotEmpty(t, orders)
	mockRepo.AssertExpectations(t)
}

func TestAccrualService_GetOrders_Empty(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)
	cfg := &config.Config{}

	a := accrual.NewHTTPAccrualClient(cfg)
	s := service.NewAccrualService(mockRepo, a)

	getOrdersReturn := models.OrderList{}
	mockRepo.On("GetUnreadyOrders").Return(getOrdersReturn, sql.ErrNoRows)

	ctx := context.Background()
	defer ctx.Done()

	orders, err := s.GetOrders(ctx)

	assert.ErrorIs(t, err, sql.ErrNoRows)
	assert.Empty(t, orders)
	mockRepo.AssertExpectations(t)
}

func TestAccrualService_CheckAndUpdateOrder_ProcessedAccrualStatus(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)
	mockAccrual := new(mocks.AccrualClientMock)

	order := &models.Order{
		ID:     "1",
		Number: "1234567890",
		Status: models.StatusProcessing,
		UserID: "1",
	}

	mockRepo.On("GetOrderByNumber", order.Number).Return(*order, nil)
	mockAccrual.On("GetOrderStatus", order.Number).Return(&models.AccrualResponseDTO{
		Order:  order.Number,
		Status: models.StatusProcessedAccrual,
	}, nil)
	mockRepo.On("UpdateOrderStatus", mock.MatchedBy(func(o *models.Order) bool {
		return o.Status == models.StatusProcessed
	})).Return(nil)

	s := service.NewAccrualService(mockRepo, mockAccrual)

	err := s.CheckAndUpdateOrder(context.Background(), order.Number)
	assert.NoError(t, err)

	mockRepo.AssertExpectations(t)
	mockAccrual.AssertExpectations(t)
}

func TestAccrualService_CheckAndUpdateOrder_UnknownStatus(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)
	mockAccrual := new(mocks.AccrualClientMock)

	order := &models.Order{
		ID:     "1",
		Number: "1234567890",
		Status: models.StatusProcessing,
		UserID: "1",
	}

	mockRepo.On("GetOrderByNumber", order.Number).Return(*order, nil)
	mockAccrual.On("GetOrderStatus", order.Number).Return(&models.AccrualResponseDTO{
		Order:  order.Number,
		Status: "WRONG",
	}, nil)

	s := service.NewAccrualService(mockRepo, mockAccrual)

	err := s.CheckAndUpdateOrder(context.Background(), order.Number)
	assert.ErrorIs(t, err, errors.ErrAccrualRequestStatusInvalid)
}

func TestAccrualService_CheckAndUpdateOrder_InvalidAccrualStatus(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)
	mockAccrual := new(mocks.AccrualClientMock)

	order := &models.Order{
		ID:     "1",
		Number: "9999",
		Status: models.StatusProcessing,
		UserID: "1",
	}

	mockRepo.On("GetOrderByNumber", order.Number).Return(*order, nil)
	mockAccrual.On("GetOrderStatus", order.Number).Return(&models.AccrualResponseDTO{
		Order:  order.Number,
		Status: models.StatusInvalidAccrual,
	}, nil)
	mockRepo.On("UpdateOrderStatus", mock.MatchedBy(func(o *models.Order) bool {
		return o.Status == models.StatusInvalid
	})).Return(nil)

	s := service.NewAccrualService(mockRepo, mockAccrual)

	err := s.CheckAndUpdateOrder(context.Background(), order.Number)
	assert.NoError(t, err)

	mockRepo.AssertExpectations(t)
	mockAccrual.AssertExpectations(t)
}

func TestAccrualService_CheckAndUpdateOrder_WrongOrder(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)
	mockAccrual := new(mocks.AccrualClientMock)

	order := &models.Order{
		Number: "1234567890",
	}

	mockRepo.On("GetOrderByNumber", order.Number).Return(models.Order{}, sql.ErrNoRows)

	s := service.NewAccrualService(mockRepo, mockAccrual)

	err := s.CheckAndUpdateOrder(context.Background(), order.Number)
	assert.Error(t, err)

	mockRepo.AssertExpectations(t)
	mockAccrual.AssertExpectations(t)
}

func TestAccrualService_CheckAndUpdateOrder_AccrualError(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)
	mockAccrual := new(mocks.AccrualClientMock)

	order := &models.Order{
		ID:     "1",
		Number: "1234567890",
		Status: models.StatusProcessing,
		UserID: "1",
	}

	mockRepo.On("GetOrderByNumber", order.Number).Return(*order, nil)
	mockAccrual.On("GetOrderStatus", order.Number).Return(&models.AccrualResponseDTO{}, errors.ErrAccrualRequestCode)

	s := service.NewAccrualService(mockRepo, mockAccrual)

	err := s.CheckAndUpdateOrder(context.Background(), order.Number)
	assert.ErrorIs(t, err, errors.ErrAccrualRequestCode)

	mockRepo.AssertExpectations(t)
	mockAccrual.AssertExpectations(t)
}
