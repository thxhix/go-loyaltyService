package handler

import (
	"github.com/thxhix/go-loyaltyService/internal/config"
	"github.com/thxhix/go-loyaltyService/internal/service"
)

type Handler struct {
	config         *config.Config
	authService    service.AuthService
	orderService   service.OrderService
	balanceService service.BalanceService
}

func NewHandler(config *config.Config, auth service.AuthService, order service.OrderService, balance service.BalanceService) *Handler {
	return &Handler{
		config:         config,
		authService:    auth,
		orderService:   order,
		balanceService: balance,
	}
}
