//go:build integration

package postgres

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tclog "github.com/testcontainers/testcontainers-go/log"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/database/migrations"
	"github.com/kadirdeniz/golang-base-project/internal/config"
)

const (
	image         = "postgres:18-alpine"
	template      = "app"
	adminDatabase = "postgres"
	user          = "app"
	password      = "app"
	sslMode       = "disable"
)

type Server struct {
	settings config.DB
	admin    *pgxpool.Pool
	create   sync.Mutex
	next     atomic.Int64
}

func Start(ctx context.Context) (*Server, func(), error) {
	tclog.SetDefault(tclog.NewNoopLogger())

	container, err := tcpostgres.Run(ctx, image,
		tcpostgres.WithDatabase(template),
		tcpostgres.WithUsername(user),
		tcpostgres.WithPassword(password),
		tcpostgres.BasicWaitStrategies(),
	)
	terminate := func() { _ = testcontainers.TerminateContainer(container) }
	if err != nil {
		terminate()
		return nil, nil, err
	}

	cfg, err := settings(ctx, container)
	if err != nil {
		terminate()
		return nil, nil, err
	}

	if err := migrate(ctx, container); err != nil {
		terminate()
		return nil, nil, err
	}

	admin, err := connectAdmin(ctx, container)
	if err != nil {
		terminate()
		return nil, nil, err
	}

	stop := func() {
		admin.Close()
		terminate()
	}

	return &Server{settings: cfg, admin: admin}, stop, nil
}

func (s *Server) Database(tb testing.TB) config.DB {
	tb.Helper()

	name := fmt.Sprintf("test_%d", s.next.Add(1))
	database := pgx.Identifier{name}.Sanitize()

	s.create.Lock()
	_, err := s.admin.Exec(tb.Context(), "CREATE DATABASE "+database+" TEMPLATE "+pgx.Identifier{template}.Sanitize())
	s.create.Unlock()
	require.NoError(tb, err)

	tb.Cleanup(func() {
		_, err := s.admin.Exec(context.WithoutCancel(tb.Context()), "DROP DATABASE "+database+" WITH (FORCE)")
		require.NoError(tb, err)
	})

	cfg := s.settings
	cfg.Name = name

	return cfg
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

func connectAdmin(ctx context.Context, container *tcpostgres.PostgresContainer) (*pgxpool.Pool, error) {
	dsn, err := container.ConnectionString(ctx, "sslmode="+sslMode)
	if err != nil {
		return nil, err
	}

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	poolConfig.ConnConfig.Database = adminDatabase

	return pgxpool.NewWithConfig(ctx, poolConfig)
}
