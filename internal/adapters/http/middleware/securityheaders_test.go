package middleware_test

import (
	nethttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/middleware"
	"github.com/kadirdeniz/golang-base-project/test/fibertest"
)

func TestSecurityHeaders(t *testing.T) {
	t.Parallel()

	t.Run("adds", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			header string
			value  string
		}{
			{header: fiber.HeaderXContentTypeOptions, value: "nosniff"},
			{header: fiber.HeaderXFrameOptions, value: "DENY"},
			{header: fiber.HeaderContentSecurityPolicy, value: "frame-ancestors 'none'"},
			{header: fiber.HeaderReferrerPolicy, value: "no-referrer"},
			{header: fiber.HeaderCacheControl, value: "no-store"},
		}

		for _, tt := range tests {
			t.Run(tt.header, func(t *testing.T) {
				t.Parallel()

				app := fiber.New()
				app.Use(middleware.SecurityHeaders())
				app.Get("/ping", func(c fiber.Ctx) error { return c.SendString("pong") })

				resp := fibertest.Send(t, app, httptest.NewRequestWithContext(t.Context(), nethttp.MethodGet, "/ping", nil))

				require.Equal(t, tt.value, resp.Header.Get(tt.header))
				require.Equal(t, "pong", resp.Body)
			})
		}
	})
}
