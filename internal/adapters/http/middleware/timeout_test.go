package middleware_test

import (
	nethttp "net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/middleware"
	"github.com/kadirdeniz/golang-base-project/test/fibertest"
)

func TestRequestTimeout(t *testing.T) {
	t.Parallel()

	t.Run("gives the request context a deadline within the timeout", func(t *testing.T) {
		t.Parallel()

		var (
			deadline time.Time
			ok       bool
			now      time.Time
		)

		app := fiber.New()
		app.Use(middleware.RequestTimeout(5 * time.Second))
		app.Get("/ping", func(c fiber.Ctx) error {
			now = time.Now()
			deadline, ok = c.Context().Deadline()
			return c.SendString("pong")
		})

		resp := fibertest.Send(t, app, httptest.NewRequestWithContext(t.Context(), nethttp.MethodGet, "/ping", nil))

		require.Equal(t, "pong", resp.Body)
		require.True(t, ok)
		require.True(t, deadline.After(now))
		require.False(t, deadline.After(now.Add(5*time.Second)))
	})
}
