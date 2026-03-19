package main

import (
	"github.com/thxhix/go-loyaltyService/internal/app"
	"github.com/thxhix/go-loyaltyService/internal/config"
	"log"
)

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatal(err)
	}
	err = app.Run(cfg)
	if err != nil {
		log.Fatal(err)
	}
}
