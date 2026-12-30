//go:build wireinject

package main

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/google/wire"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/database"
	tododb "github.com/kadirdeniz/golang-base-project/internal/adapters/database/todo"
	"github.com/kadirdeniz/golang-base-project/internal/adapters/http"
	httptodo "github.com/kadirdeniz/golang-base-project/internal/adapters/http/todo"
	"github.com/kadirdeniz/golang-base-project/internal/adapters/logger"
	"github.com/kadirdeniz/golang-base-project/internal/config"
	"github.com/kadirdeniz/golang-base-project/internal/core/ports"
	"github.com/kadirdeniz/golang-base-project/internal/core/services/todo"
)

type application struct {
	server *fiber.App
	logger *logger.Logger
}

func routers(todoRouter *httptodo.Router) []http.Router {
	return []http.Router{todoRouter}
}

func initializeAPI(ctx context.Context, cfg config.Config) (*application, func(), error) {
	panic(wire.Build(
		wire.FieldsOf(new(config.Config), "API", "DB", "Log"),
		logger.New,
		database.NewPool,
		tododb.NewRepository,
		wire.Bind(new(ports.TodoRepository), new(*tododb.Repository)),
		todo.NewService,
		wire.Bind(new(httptodo.Service), new(*todo.Service)),
		httptodo.NewHandler,
		httptodo.NewRouter,
		routers,
		wire.Bind(new(http.Logger), new(*logger.Logger)),
		wire.Bind(new(http.Pinger), new(*pgxpool.Pool)),
		http.NewServer,
		wire.Struct(new(application), "*"),
	))
}
