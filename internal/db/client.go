package db

import (
	"context"
	"fmt"
	"time"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	_ "github.com/lib/pq"

	"go-demo/ent"
	"go-demo/internal/config"
)

func NewClient() (*ent.Client, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		config.Cfg.PostgresHost,
		config.Cfg.PostgresPort,
		config.Cfg.PostgresUser,
		config.Cfg.PostgresPassword,
		config.Cfg.PostgresDB,
		config.Cfg.PostgresSSL,
	)

	drv, err := sql.Open(dialect.Postgres, dsn)
	if err != nil {
		return nil, err
	}
	drv.DB().SetMaxOpenConns(20)
	drv.DB().SetMaxIdleConns(5)
	drv.DB().SetConnMaxLifetime(30 * time.Minute)

	// quick connectivity check
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := drv.DB().PingContext(ctx); err != nil {
		return nil, err
	}

	return ent.NewClient(ent.Driver(drv)), nil
}
