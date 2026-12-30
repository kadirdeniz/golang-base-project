package middleware_test

import (
	"errors"
	nethttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/healthcheck"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/middleware"
	"github.com/kadirdeniz/golang-base-project/test/fibertest"
	middlewaremocks "github.com/kadirdeniz/golang-base-project/test/mocks/adapters/http/middleware"
)

func serveRequestLog(t *testing.T, logger *middlewaremocks.Logger, errorHandler fiber.ErrorHandler, path string) fibertest.Reply {
	t.Helper()

	app := fiber.New(fiber.Config{ErrorHandler: errorHandler})
	app.Use(requestid.New())
	app.Use(middleware.RequestLog(logger))
	app.Get("/ping", func(c fiber.Ctx) error { return c.SendString("pong") })
	app.Get("/fail", func(fiber.Ctx) error { return errors.New("database is down") })
	app.Get(healthcheck.LivenessEndpoint, healthcheck.New())
	app.Get(healthcheck.ReadinessEndpoint, healthcheck.New())

	return fibertest.Send(t, app, httptest.NewRequestWithContext(t.Context(), nethttp.MethodGet, path, nil))
}

func TestRequestLog(t *testing.T) {
	t.Parallel()

	t.Run("logs every request once at Info without its query or error", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name   string
			target string
			path   string
			status int
		}{
			{name: "a served request", target: "/ping?token=secret", path: "/ping", status: nethttp.StatusOK},
			{name: "a rejected request", target: "/missing", path: "/missing", status: nethttp.StatusNotFound},
			{name: "a failed request", target: "/fail", path: "/fail", status: nethttp.StatusInternalServerError},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				var id loggedID
				logger := middlewaremocks.NewLogger(t)
				logger.EXPECT().Info(mock.Anything, "Request handled", argsMatching(
					"requestId", nonEmptyString,
					"method", nethttp.MethodGet,
					"path", tt.path,
					"status", tt.status,
					"latency", func(v any) bool {
						_, ok := v.(string)
						return ok
					},
				)).Run(id.capture).Once()

				resp := serveRequestLog(t, logger, fiber.DefaultErrorHandler, tt.target)

				require.Equal(t, tt.status, resp.StatusCode)
				id.require(t, resp)
			})
		}
	})

	t.Run("answers 500 when the error handler fails", func(t *testing.T) {
		t.Parallel()

		logger := middlewaremocks.NewLogger(t)
		logger.EXPECT().Info(mock.Anything, "Request handled", mock.MatchedBy(func(args []any) bool {
			for i := 0; i+1 < len(args); i++ {
				if args[i] == "status" && args[i+1] == nethttp.StatusInternalServerError {
					return true
				}
			}

			return false
		})).Once()

		resp := serveRequestLog(t, logger, func(fiber.Ctx, error) error { return errors.New("handler is broken") }, "/fail")

		require.Equal(t, nethttp.StatusInternalServerError, resp.StatusCode)
	})

	t.Run("leaves out the health checks", func(t *testing.T) {
		t.Parallel()

		for _, path := range []string{healthcheck.LivenessEndpoint, healthcheck.ReadinessEndpoint} {
			t.Run(path, func(t *testing.T) {
				t.Parallel()

				logger := middlewaremocks.NewLogger(t)

				resp := serveRequestLog(t, logger, fiber.DefaultErrorHandler, path)

				require.Equal(t, nethttp.StatusOK, resp.StatusCode)
			})
		}
	})
}
