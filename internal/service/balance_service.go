package service

import (
	"github.com/thxhix/go-loyaltyService/internal/models"
	"github.com/thxhix/go-loyaltyService/internal/repository"
)

type BalanceService interface {
	GetUserBalance(userID string) (models.BalanceResponse, error)
	GetCurrentBalance(userID string) (float64, error)
	GetWithdrawalBalance(userID string) (float64, error)
	MakeWithdraw(userID string, dto *models.WithdrawRequest) error
	GetWithdrawalsList(userID string) (models.WithdrawalsResponseList, error)
}

type balanceService struct {
	db repository.Repository
}

func NewBalanceService(repository repository.Repository) BalanceService {
	return &balanceService{
		db: repository,
	}
}

func (s *balanceService) GetUserBalance(userID string) (models.BalanceResponse, error) {
	var data = models.BalanceResponse{}

	current, err := s.GetCurrentBalance(userID)
	if err != nil {
		return data, err
	}
	data.Current = current

	withdrawal, err := s.GetWithdrawalBalance(userID)
	if err != nil {
		return data, err
	}
	data.Withdrawn = withdrawal

	return data, nil
}

func (s *balanceService) GetCurrentBalance(userID string) (float64, error) {
	return s.db.GetUserCurrentBalance(userID)
}

func (s *balanceService) GetWithdrawalBalance(userID string) (float64, error) {
	return s.db.GetUserWithdrawalBalance(userID)
}

func (s *balanceService) MakeWithdraw(userID string, dto *models.WithdrawRequest) error {
	return s.db.CreateWithdraw(userID, dto.OrderNumber, dto.Amount)
}

func (s *balanceService) GetWithdrawalsList(userID string) (models.WithdrawalsResponseList, error) {
	var err error

	list, err := s.db.GetUserWithdrawals(userID)
	if err != nil {
		return nil, err
	}

	return list, err
}
