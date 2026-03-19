package service

import (
	"context"
	"database/sql"
	"github.com/thxhix/go-loyaltyService/internal/adapter/accrual"
	"github.com/thxhix/go-loyaltyService/internal/errors"
	"github.com/thxhix/go-loyaltyService/internal/models"
	"github.com/thxhix/go-loyaltyService/internal/repository"
	"log"
)

type AccrualService interface {
	GetOrders(ctx context.Context) (models.OrderList, error)
	CheckAndUpdateOrder(ctx context.Context, orderNumber string) error
}

type accrualService struct {
	db      repository.Repository
	adapter accrual.AccrualClient
}

func NewAccrualService(repository repository.Repository, adapter accrual.AccrualClient) AccrualService {
	return &accrualService{
		db:      repository,
		adapter: adapter,
	}
}

func (s *accrualService) GetOrders(ctx context.Context) (models.OrderList, error) {
	return s.db.GetUnreadyOrders()
}

func (s *accrualService) CheckAndUpdateOrder(ctx context.Context, orderNumber string) error {
	order, err := s.db.GetOrderByNumber(orderNumber)
	if err != nil {
		return err
	}

	response, err := s.adapter.GetOrderStatus(orderNumber)
	if err != nil {
		return err
	}

	switch response.Status {
	case models.StatusRegisteredAccrual, models.StatusProcessingAccrual:
		return nil

	case models.StatusInvalidAccrual, models.StatusProcessedAccrual:
		if response.Status == models.StatusInvalidAccrual {
			order.Status = models.StatusInvalid
		} else if response.Status == models.StatusProcessedAccrual {
			order.Status = models.StatusProcessed
			order.Accrual = sql.NullFloat64{
				Float64: response.Accrual,
				Valid:   true,
			}
		}

		err = s.db.UpdateOrderStatus(&order)
		if err != nil {
			return err
		}
		return nil

	default:
		log.Print(errors.ErrAccrualRequestStatusInvalid.Error() + " " + response.Status + " " + orderNumber)
		return errors.ErrAccrualRequestStatusInvalid
	}
}
