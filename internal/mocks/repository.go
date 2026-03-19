package mocks

import (
	"github.com/stretchr/testify/mock"
	"github.com/thxhix/go-loyaltyService/internal/models"
)

type RepositoryMock struct {
	mock.Mock
}

func (m *RepositoryMock) Ping() error {
	return nil
}
func (m *RepositoryMock) RunMigrations() error {
	return nil
}

func (m *RepositoryMock) CheckAlreadyHasUser(login string) (bool, error) {
	args := m.Called(login)
	return args.Bool(0), args.Error(1)
}
func (m *RepositoryMock) RegisterUser(cred models.RegisterRequest) (models.User, error) {
	args := m.Called(cred)
	return args.Get(0).(models.User), args.Error(1)
}
func (m *RepositoryMock) TryLoginUser(cred models.LoginRequest) (models.User, error) {
	args := m.Called(cred)
	return args.Get(0).(models.User), args.Error(1)
}

func (m *RepositoryMock) GetUserCurrentBalance(userID string) (float64, error) {
	args := m.Called(userID)
	return args.Get(0).(float64), args.Error(1)
}
func (m *RepositoryMock) GetUserWithdrawalBalance(userID string) (float64, error) {
	args := m.Called(userID)
	return args.Get(0).(float64), args.Error(1)
}

func (m *RepositoryMock) AddOrder(order *models.Order) error {
	args := m.Called(order)
	return args.Error(0)
}
func (m *RepositoryMock) UpdateOrderStatus(order *models.Order) error {
	args := m.Called(order)
	return args.Error(0)
}

func (m *RepositoryMock) GetOrdersByUser(userID string) (models.OrderResponseList, error) {
	args := m.Called(userID)
	return args.Get(0).(models.OrderResponseList), args.Error(1)
}
func (m *RepositoryMock) GetOrderByNumber(orderNum string) (models.Order, error) {
	args := m.Called(orderNum)
	return args.Get(0).(models.Order), args.Error(1)
}
func (m *RepositoryMock) GetUnreadyOrders() (models.OrderList, error) {
	args := m.Called()
	return args.Get(0).(models.OrderList), args.Error(1)
}

func (m *RepositoryMock) CreateWithdraw(userID string, orderNumber string, sum float64) error {
	args := m.Called(userID, orderNumber, sum)
	return args.Error(0)
}
func (m *RepositoryMock) GetUserWithdrawals(userID string) (models.WithdrawalsResponseList, error) {
	args := m.Called(userID)
	return args.Get(0).(models.WithdrawalsResponseList), args.Error(1)
}
