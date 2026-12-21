package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv string `env:"APP_ENV" envDefault:"development"`
	HTTPPort string `env:"HTTP_PORT" envDefault:"8443"`
	GRPCPort string `env:"GRPC_PORT" envDefault:"50051"`

	DatabaseURL string 				`env:"DATABASE_URL,required"`
	DBMaxConns int32				`env:"DB_MAX_CONNS" envDefault:"25"`
	DBMinConns int32				`env:"DB_MIN_CONNS" envDefault:"5"`
	DBMaxConnLifetime time.Duration	`env:"DB_MAX_CONN_LIFETIME" envDefault:"1h"`
	DBMaxConnIdleTime time.Duration	`env:"DB_MAX_CONN_IDLE_TIME" envDefault:"30m"`
}

func Load()(*Config, error){
	_ = godotenv.Load();
	var conf Config

	if err := env.Parse(&conf); err != nil{
		return nil, fmt.Errorf("Failed to parse Config: %w", err)
	}

	return &conf , nil
}