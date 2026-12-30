//go:build integration

package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	tclog "github.com/testcontainers/testcontainers-go/log"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/database/migrations"
	"github.com/kadirdeniz/golang-base-project/internal/config"
)

const (
	image    = "postgres:18-alpine"
	name     = "app"
	user     = "app"
	password = "app"
	sslMode  = "disable"
)

func Start(ctx context.Context) (config.DB, func(), error) {
	tclog.SetDefault(tclog.NewNoopLogger())

	container, err := tcpostgres.Run(ctx, image,
		tcpostgres.WithDatabase(name),
		tcpostgres.WithUsername(user),
		tcpostgres.WithPassword(password),
		tcpostgres.BasicWaitStrategies(),
	)
	stop := func() { _ = testcontainers.TerminateContainer(container) }
	if err != nil {
		stop()
		return config.DB{}, nil, err
	}

	cfg, err := settings(ctx, container)
	if err != nil {
		stop()
		return config.DB{}, nil, err
	}

	if err := migrate(ctx, container); err != nil {
		stop()
		return config.DB{}, nil, err
	}

	return cfg, stop, nil
}

func settings(ctx context.Context, container *tcpostgres.PostgresContainer) (config.DB, error) {
	host, err := container.Host(ctx)
	if err != nil {
		return config.DB{}, err
	}

	port, err := container.MappedPort(ctx, "5432/tcp")
	if err != nil {
		return config.DB{}, err
	}

	return config.DB{
		Host:             host,
		Port:             port.Num(),
		User:             user,
		Password:         password,
		Name:             name,
		SSLMode:          sslMode,
		MaxConns:         10,
		StatementTimeout: 15 * time.Second,
	}, nil
}

func migrate(ctx context.Context, container *tcpostgres.PostgresContainer) error {
	dsn, err := container.ConnectionString(ctx, "sslmode="+sslMode)
	if err != nil {
		return err
	}

	connConfig, err := pgx.ParseConfig(dsn)
	if err != nil {
		return err
	}

	db := stdlib.OpenDB(*connConfig)
	defer db.Close()

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		return err
	}

	_, err = provider.Up(ctx)
	return err
}
