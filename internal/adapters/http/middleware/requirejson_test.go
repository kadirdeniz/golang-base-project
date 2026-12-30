package middleware_test

import (
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/middleware"
	"github.com/kadirdeniz/golang-base-project/test/fibertest"
)

func serveRequireJSON(t *testing.T, req *nethttp.Request) fibertest.Reply {
	t.Helper()

	app := fiber.New()
	app.Use(middleware.RequireJSON())
	app.All("/todos", func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusNoContent) })

	return fibertest.Send(t, app, req)
}

func TestRequireJSON(t *testing.T) {
	t.Parallel()

	t.Run("passes a JSON body", func(t *testing.T) {
		t.Parallel()

		for _, contentType := range []string{"application/json", "application/json; charset=utf-8"} {
			t.Run(contentType, func(t *testing.T) {
				t.Parallel()

				req := httptest.NewRequestWithContext(t.Context(), nethttp.MethodPost, "/todos", strings.NewReader(`{"title":"Buy milk"}`))
				req.Header.Set(fiber.HeaderContentType, contentType)

				require.Equal(t, nethttp.StatusNoContent, serveRequireJSON(t, req).StatusCode)
			})
		}
	})

	t.Run("passes a merge patch or JSON body on PATCH", func(t *testing.T) {
		t.Parallel()

		for _, contentType := range []string{"application/merge-patch+json", "application/merge-patch+json; charset=utf-8", "application/json"} {
			t.Run(contentType, func(t *testing.T) {
				t.Parallel()

				req := httptest.NewRequestWithContext(t.Context(), nethttp.MethodPatch, "/todos", strings.NewReader(`{"completed":true}`))
				req.Header.Set(fiber.HeaderContentType, contentType)

				require.Equal(t, nethttp.StatusNoContent, serveRequireJSON(t, req).StatusCode)
			})
		}
	})

	t.Run("answers 415 with Accept-Patch to a PATCH body of another media type", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name        string
			contentType string
		}{
			{name: "text", contentType: fiber.MIMETextPlain},
			{name: "no Content-Type", contentType: ""},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				req := httptest.NewRequestWithContext(t.Context(), nethttp.MethodPatch, "/todos", strings.NewReader(`{"completed":true}`))
				if tt.contentType != "" {
					req.Header.Set(fiber.HeaderContentType, tt.contentType)
				}

				resp := serveRequireJSON(t, req)

				require.Equal(t, nethttp.StatusUnsupportedMediaType, resp.StatusCode)
				require.Equal(t, "application/merge-patch+json, application/json", resp.Header.Get(fiber.HeaderAcceptPatch))
			})
		}
	})

	t.Run("answers 415 without Accept-Patch to a merge patch body on POST", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequestWithContext(t.Context(), nethttp.MethodPost, "/todos", strings.NewReader(`{"title":"Buy milk"}`))
		req.Header.Set(fiber.HeaderContentType, "application/merge-patch+json")

		resp := serveRequireJSON(t, req)

		require.Equal(t, nethttp.StatusUnsupportedMediaType, resp.StatusCode)
		require.Empty(t, resp.Header.Get(fiber.HeaderAcceptPatch))
	})

	t.Run("answers 415 to a body of another media type", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name        string
			body        string
			contentType string
		}{
			{name: "text", body: `Buy milk`, contentType: fiber.MIMETextPlain},
			{name: "a form", body: `title=Buy+milk`, contentType: fiber.MIMEApplicationForm},
			{
				name:        "a multipart form",
				body:        "--b\r\nContent-Disposition: form-data; name=\"title\"\r\n\r\nBuy milk\r\n--b--\r\n",
				contentType: fiber.MIMEMultipartForm + "; boundary=b",
			},
			{name: "XML", body: `<CreateRequest><title>Buy milk</title></CreateRequest>`, contentType: fiber.MIMEApplicationXML},
			{name: "no Content-Type", body: `{"title":"Buy milk"}`, contentType: ""},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				req := httptest.NewRequestWithContext(t.Context(), nethttp.MethodPost, "/todos", strings.NewReader(tt.body))
				if tt.contentType != "" {
					req.Header.Set(fiber.HeaderContentType, tt.contentType)
				}

				require.Equal(t, nethttp.StatusUnsupportedMediaType, serveRequireJSON(t, req).StatusCode)
			})
		}
	})

	t.Run("answers 415 to a chunked body without a Content-Type", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequestWithContext(t.Context(), nethttp.MethodPost, "/todos", strings.NewReader(`{"title":"Buy milk"}`))
		req.ContentLength = -1
		req.TransferEncoding = []string{"chunked"}

		require.Equal(t, nethttp.StatusUnsupportedMediaType, serveRequireJSON(t, req).StatusCode)
	})

	t.Run("passes a request without a body or a Content-Type", func(t *testing.T) {
		t.Parallel()

		for _, method := range []string{nethttp.MethodGet, nethttp.MethodPost} {
			t.Run(method, func(t *testing.T) {
				t.Parallel()

				req := httptest.NewRequestWithContext(t.Context(), method, "/todos", nil)

				require.Equal(t, nethttp.StatusNoContent, serveRequireJSON(t, req).StatusCode)
			})
		}
	})
}
