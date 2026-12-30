package middleware_test

import (
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/middleware"
	"github.com/kadirdeniz/golang-base-project/test/fibertest"
	middlewaremocks "github.com/kadirdeniz/golang-base-project/test/mocks/adapters/http/middleware"
)

func newRecoverApp(logger *middlewaremocks.Logger) *fiber.App {
	app := fiber.New()
	app.Use(middleware.Recover(logger))
	app.Use(requestid.New())
	app.Get("/panic", func(fiber.Ctx) error { panic("secret detail") })
	app.Get("/ping", func(c fiber.Ctx) error { return c.SendString("pong") })

	return app
}

func newRecoverRequest(t *testing.T, path string) *nethttp.Request {
	t.Helper()

	return httptest.NewRequestWithContext(t.Context(), nethttp.MethodGet, path, nil)
}

func expectPanicLogged(logger *middlewaremocks.Logger) {
	logger.EXPECT().Error(mock.Anything, "Panic recovered", mock.MatchedBy(func(args []any) bool {
		return len(args) == 10
	})).Once()
}

func TestRecover(t *testing.T) {
	t.Parallel()

	t.Run("answers a panic with 500 and hides its value", func(t *testing.T) {
		t.Parallel()

		logger := middlewaremocks.NewLogger(t)
		expectPanicLogged(logger)

		resp := fibertest.Send(t, newRecoverApp(logger), newRecoverRequest(t, "/panic"))

		require.Equal(t, nethttp.StatusInternalServerError, resp.StatusCode)
		require.Equal(t, "Internal Server Error", resp.Body)
	})

	t.Run("logs a panic once with its request and stack", func(t *testing.T) {
		t.Parallel()

		var id loggedID
		logger := middlewaremocks.NewLogger(t)
		logger.EXPECT().Error(mock.Anything, "Panic recovered", argsMatching(
			"requestId", nonEmptyString,
			"method", nethttp.MethodGet,
			"path", "/panic",
			"panic", "secret detail",
			"stacktrace", func(v any) bool {
				stack, ok := v.(string)
				return ok && strings.Contains(stack, "recover_test.go")
			},
		)).Run(id.capture).Once()

		id.require(t, fibertest.Send(t, newRecoverApp(logger), newRecoverRequest(t, "/panic")))
	})

	t.Run("leaves a request without a panic alone", func(t *testing.T) {
		t.Parallel()

		logger := middlewaremocks.NewLogger(t)

		require.Equal(t, "pong", fibertest.Send(t, newRecoverApp(logger), newRecoverRequest(t, "/ping")).Body)
	})
}
