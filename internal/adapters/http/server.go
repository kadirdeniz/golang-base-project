package http

import (
	"context"
	"encoding/json/v2"

	"github.com/gofiber/contrib/v3/swaggerui"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/healthcheck"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"github.com/kadirdeniz/golang-base-project/api"
	"github.com/kadirdeniz/golang-base-project/configs"
	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/middleware"
	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/problem"
	"github.com/kadirdeniz/golang-base-project/pkg/validation"
)

type Router interface {
	Register(router fiber.Router)
}

type Pinger interface {
	Ping(ctx context.Context) error
}

type Logger interface {
	Info(ctx context.Context, msg string, args ...any)
	Error(ctx context.Context, msg string, args ...any)
}

// @title        Golang Base Project API
// @version      1.0
// @servers.url  /api/v1
func NewServer(cfg configs.Config, logger Logger, db Pinger, routers ...Router) *fiber.App {
	app := fiber.New(fiber.Config{
		ReadTimeout:       cfg.API.ReadTimeout,
		WriteTimeout:      cfg.API.WriteTimeout,
		IdleTimeout:       cfg.API.IdleTimeout,
		BodyLimit:         1 << 20,
		StreamRequestBody: true,
		JSONEncoder: func(v any) ([]byte, error) {
			return json.Marshal(v)
		},
		JSONDecoder: func(data []byte, v any) error {
			return json.Unmarshal(data, v, json.RejectUnknownMembers(true))
		},
		StructValidator: validation.New(),
		ErrorHandler:    problem.NewErrorHandler(logger),
	})

	app.Use(middleware.Recover(logger))
	app.Use(requestid.New())
	app.Use(middleware.RequestLog(logger))
	app.Use(middleware.SecurityHeaders())
	app.Use(middleware.RequestTimeout(cfg.API.RequestTimeout))

	app.Get(healthcheck.LivenessEndpoint, healthcheck.New())
	app.Get(healthcheck.ReadinessEndpoint, healthcheck.New(healthcheck.Config{
		Probe: func(c fiber.Ctx) bool {
			return db.Ping(c.Context()) == nil
		},
	}))

	if cfg.API.SwaggerEnabled {
		app.Use(swaggerui.New(swaggerui.Config{
			FileContent: []byte(api.SwaggerInfo.ReadDoc()),
			Path:        "swagger",
			Title:       "Golang Base Project API",
		}))
	}

	v1 := app.Group("/api/v1")
	v1.Use(middleware.RequireJSON())
	for _, router := range routers {
		router.Register(v1)
	}

	return app
}
