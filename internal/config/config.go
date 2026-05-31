package config

import (
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	Env                 string        `env:"APP_ENV" envDefault:"development"`
	Port                string        `env:"PORT" envDefault:"8080"`
	TransactionsCSVPath string        `env:"TRANSACTIONS_CSV_PATH" envDefault:"/Users/frankyung/Documents/workspace/tech-interviews/go/sample-transactions.csv"`
	ReadTimeout         time.Duration `env:"READ_TIMEOUT" envDefault:"5s"`
	WriteTimeout        time.Duration `env:"WRITE_TIMEOUT" envDefault:"10s"`
	IdleTimeout         time.Duration `env:"IDLE_TIMEOUT" envDefault:"60s"`
	ShutdownTimeout     time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`
}

func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{}
	if err := env.Parse(&cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}
