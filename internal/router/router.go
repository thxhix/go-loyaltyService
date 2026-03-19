package router

import (
	"github.com/go-chi/chi/v5"
	"github.com/thxhix/go-loyaltyService/internal/config"
	"github.com/thxhix/go-loyaltyService/internal/handler"
	"github.com/thxhix/go-loyaltyService/internal/middleware"
)

func NewRouter(handler handler.Handler, cfg *config.Config) *chi.Mux {
	router := chi.NewRouter()

	router.Route("/", func(r chi.Router) {
		r.Use(middleware.GzipMiddleware)
		r.Route("/api", func(r chi.Router) {
			r.Route("/user", func(r chi.Router) {
				r.Post("/register", handler.Register)
				r.Post("/login", handler.Login)

				r.Group(func(r chi.Router) {
					r.Use(middleware.AuthMiddleware(cfg))
					r.Post("/orders", handler.LoadOrder)
					r.Get("/orders", handler.GetOrdersList)
					r.Route("/balance", func(r chi.Router) {
						r.Get("/", handler.GetBalance)
						r.Post("/withdraw", handler.Withdraw)
					})
					r.Get("/withdrawals", handler.WithdrawalsList)
				})
			})
		})
	})

	return router
}
