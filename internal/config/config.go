package config

import (
	"flag"
	"github.com/caarlos0/env/v11"
	"time"
)

type Config struct {
	RunAddress string `env:"RUN_ADDRESS" envDefault:"localhost:8080"`
	PostgresQL string `env:"DATABASE_URI"`

	SecretKey string `env:"SECRET_KEY" envDefault:"secret key"`

	AccrualBaseURL          string        `env:"ACCRUAL_SYSTEM_ADDRESS" envDefault:"http://localhost:8080"`
	AccrualWorkersCount     int           `envDefault:"5"`
	AccrualAdapterRateLimit time.Duration `envDefault:"5s"`
	AccrualWorkerTickRate   time.Duration `envDefault:"10s"`
}

func NewConfig() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}

	cfg.parseFlags()

	return cfg, nil
}

// Заполняем конфиг данными с флагов, если они есть
func (c *Config) parseFlags() {
	runAddress := flag.String("a", c.RunAddress, "Адрес запуска сервера")
	postgres := flag.String("d", c.PostgresQL, "Креды подключения к PostgreSQL")
	accrualAddress := flag.String("r", c.AccrualBaseURL, "Адрес системы расчёта начислений")

	flag.Parse()

	c.RunAddress = *runAddress
	c.PostgresQL = *postgres
	c.AccrualBaseURL = *accrualAddress
}
