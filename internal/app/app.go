package app

import (
	"context"
	"github.com/thxhix/go-loyaltyService/internal/adapter/accrual"
	"github.com/thxhix/go-loyaltyService/internal/config"
	"github.com/thxhix/go-loyaltyService/internal/handler"
	"github.com/thxhix/go-loyaltyService/internal/repository/postgres"
	"github.com/thxhix/go-loyaltyService/internal/router"
	"github.com/thxhix/go-loyaltyService/internal/server"
	"github.com/thxhix/go-loyaltyService/internal/service"
	"github.com/thxhix/go-loyaltyService/internal/worker"
)

func Run(cfg *config.Config) error {
	db, err := postgres.NewPostgres(cfg)
	if err != nil {
		return err
	}

	err = db.RunMigrations()
	if err != nil {
		return err
	}

	accrualAdapter := accrual.NewHTTPAccrualClient(cfg)

	authService := service.NewAuthService(db, cfg)
	orderService := service.NewOrderService(db)
	balanceService := service.NewBalanceService(db)
	accrualService := service.NewAccrualService(db, accrualAdapter)

	h := handler.NewHandler(cfg, authService, orderService, balanceService)
	r := router.NewRouter(*h, cfg)
	s := server.NewServer(*r, cfg)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	accrualWorker := worker.NewAccrualWorker(accrualService, cfg)
	go accrualWorker.Start(ctx)

	err = s.StartPooling()

	return err
}
