package service

import (
	"database/sql"
	"github.com/thxhix/go-loyaltyService/internal/errors"
	"github.com/thxhix/go-loyaltyService/internal/models"
	"github.com/thxhix/go-loyaltyService/internal/repository"
	"github.com/thxhix/go-loyaltyService/internal/validate"
)

type OrderService interface {
	LoadOrder(userID string, orderNum string) error
	GetOrdersList(userID string) (models.OrderResponseList, error)
}

type orderService struct {
	db repository.Repository
}

func NewOrderService(repository repository.Repository) OrderService {
	return &orderService{
		db: repository,
	}
}

func (s *orderService) LoadOrder(userID string, orderNum string) error {
	if orderNum == "" || !validate.IsValidLuhn(orderNum) {
		return errors.ErrOrderInvalidNumber
	}

	var err error

	order, err := s.db.GetOrderByNumber(orderNum)
	if err != nil && err != sql.ErrNoRows {
		return err
	}

	if err == sql.ErrNoRows {
		err = s.db.AddOrder(&models.Order{
			Number: orderNum,
			UserID: userID,
		})
		if err != nil {
			return err
		}
		return nil
	} else {
		if order.UserID != userID {
			return errors.ErrOrderLoadedByOtherUser
		}
		return errors.ErrOrderAlreadyExist
	}
}

func (s *orderService) GetOrdersList(userID string) (models.OrderResponseList, error) {
	var err error

	orders, err := s.db.GetOrdersByUser(userID)
	if err != nil {
		return nil, err
	}

	return orders, err
}
