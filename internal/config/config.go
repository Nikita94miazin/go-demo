package config

import (
	"log"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	PostgresDB       string `env:"POSTGRES_DB,required"`
	PostgresUser     string `env:"POSTGRES_USER,required"`
	PostgresPassword string `env:"POSTGRES_PASSWORD,required"`

	// Optional, with sane defaults for local docker-compose
	PostgresHost string `env:"POSTGRES_HOST" envDefault:"localhost"`
	PostgresPort string `env:"POSTGRES_PORT" envDefault:"5432"`
	PostgresSSL  string `env:"POSTGRES_SSLMODE" envDefault:"disable"`

	TZ      string `env:"TZ" envDefault:"Europe/Kiev"`
	AppPort string `env:"APP_PORT" envDefault:":8080"`

	// JWT
	JWTSecret          string        `env:"JWT_SECRET,required"`
	AccessTokenTTLMin  time.Duration `env:"ACCESS_TTL_MIN" envDefault:"15m"`
	RefreshTokenTTLDur time.Duration `env:"REFRESH_TTL" envDefault:"168h"` // 7d
}

var Cfg Config

func Load() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Error loading .env file: %v", err)
	}

	if err := env.Parse(&Cfg); err != nil {
		log.Fatalf("Error parsing environment variables: %v", err)
	}
}
