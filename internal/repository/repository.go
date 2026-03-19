package repository

import (
	"github.com/thxhix/go-loyaltyService/internal/models"
)

type Repository interface {
	Ping() error
	RunMigrations() error

	CheckAlreadyHasUser(login string) (bool, error)
	RegisterUser(cred models.RegisterRequest) (models.User, error)
	TryLoginUser(cred models.LoginRequest) (models.User, error)

	GetUserCurrentBalance(userID string) (float64, error)
	GetUserWithdrawalBalance(userID string) (float64, error)

	AddOrder(order *models.Order) error
	UpdateOrderStatus(order *models.Order) error

	GetOrdersByUser(userID string) (models.OrderResponseList, error)
	GetOrderByNumber(orderNum string) (models.Order, error)
	GetUnreadyOrders() (models.OrderList, error)

	CreateWithdraw(userID string, orderNumber string, sum float64) error
	GetUserWithdrawals(userID string) (models.WithdrawalsResponseList, error)
}
