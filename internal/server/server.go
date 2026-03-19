package server

import (
	"github.com/go-chi/chi/v5"
	"github.com/thxhix/go-loyaltyService/internal/config"
	"log"
	"net/http"
)

type Server interface {
	StartPooling() error
}

type server struct {
	router *chi.Mux
	cfg    *config.Config
}

func NewServer(router chi.Mux, cfg *config.Config) Server {
	return &server{
		router: &router,
		cfg:    cfg,
	}
}

func (s *server) StartPooling() error {
	log.Println("* * * Сервер запущен на адресе: " + s.cfg.RunAddress + " * * *")
	if err := http.ListenAndServe(s.cfg.RunAddress, s.router); err != nil {
		return err
	}

	return nil
}
