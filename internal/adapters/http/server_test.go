package http_test

import (
	"errors"
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http"
	"github.com/kadirdeniz/golang-base-project/internal/config"
	httpmocks "github.com/kadirdeniz/golang-base-project/test/mocks/adapters/http"
)

type pingRouter struct{}

func (pingRouter) Register(router fiber.Router) {
	router.Get("/ping", func(c fiber.Ctx) error {
		return c.SendString("pong")
	})
}

type bindRouter struct{}

func (bindRouter) Register(router fiber.Router) {
	router.Post("/bind", func(c fiber.Ctx) error {
		var body struct {
			Title string `json:"title"`
		}
		if err := c.Bind().WithoutAutoHandling().Body(&body); err != nil {
			return err
		}

		return c.SendStatus(fiber.StatusNoContent)
	})
}

type routerFunc func(router fiber.Router)

func (f routerFunc) Register(router fiber.Router) {
	f(router)
}

type reply struct {
	StatusCode int
	Header     nethttp.Header
	Body       string
}

func send(t *testing.T, app *fiber.App, req *nethttp.Request) reply {
	t.Helper()

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second, FailOnTimeout: true})
	require.NoError(t, err)

	content, readErr := io.ReadAll(resp.Body)
	require.NoError(t, readErr)
	require.NoError(t, resp.Body.Close())

	return reply{StatusCode: resp.StatusCode, Header: resp.Header, Body: string(content)}
}

func get(t *testing.T, cfg config.API, logger *httpmocks.Logger, db *httpmocks.Pinger, path string, routers ...http.Router) reply {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), nethttp.MethodGet, path, nil)

	return send(t, http.NewServer(cfg, logger, db, routers...), req)
}

func withPath(path string) any {
	return mock.MatchedBy(func(args []any) bool {
		return slices.Contains(args, any(path))
	})
}

func requestLogger(t *testing.T, path string) *httpmocks.Logger {
	t.Helper()

	logger := httpmocks.NewLogger(t)
	logger.EXPECT().Info(mock.Anything, "Request handled", withPath(path)).Once()

	return logger
}

func TestNewServer(t *testing.T) {
	t.Parallel()

	t.Run("is alive", func(t *testing.T) {
		t.Parallel()

		resp := get(t, config.API{}, httpmocks.NewLogger(t), httpmocks.NewPinger(t), "/livez")

		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.Equal(t, "OK", resp.Body)
	})

	t.Run("is ready while the database answers", func(t *testing.T) {
		t.Parallel()

		db := httpmocks.NewPinger(t)
		db.EXPECT().Ping(mock.Anything).Return(nil).Once()

		resp := get(t, config.API{}, httpmocks.NewLogger(t), db, "/readyz")

		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.Equal(t, "OK", resp.Body)
	})

	t.Run("is not ready while the database does not answer", func(t *testing.T) {
		t.Parallel()

		db := httpmocks.NewPinger(t)
		db.EXPECT().Ping(mock.Anything).Return(errors.New("connection refused")).Once()

		resp := get(t, config.API{}, httpmocks.NewLogger(t), db, "/readyz")

		require.Equal(t, nethttp.StatusServiceUnavailable, resp.StatusCode)
	})

	t.Run("mounts every router under /api/v1", func(t *testing.T) {
		t.Parallel()

		resp := get(t, config.API{}, requestLogger(t, "/api/v1/ping"), httpmocks.NewPinger(t), "/api/v1/ping", pingRouter{})

		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.Equal(t, "pong", resp.Body)
	})

	t.Run("answers an unknown path with 404 problem details", func(t *testing.T) {
		t.Parallel()

		resp := get(t, config.API{}, requestLogger(t, "/api/v1/missing"), httpmocks.NewPinger(t), "/api/v1/missing", pingRouter{})

		require.Equal(t, nethttp.StatusNotFound, resp.StatusCode)
		require.Equal(t, "application/problem+json", resp.Header.Get(fiber.HeaderContentType))
		require.JSONEq(t, `{"type":"about:blank","title":"Not Found","status":404,"requestId":"`+resp.Header.Get(fiber.HeaderXRequestID)+`"}`, resp.Body)
	})

	t.Run("middleware", func(t *testing.T) {
		t.Parallel()

		cfg := config.API{RequestTimeout: 5 * time.Second}

		t.Run("gives every request a deadline within the request timeout", func(t *testing.T) {
			t.Parallel()

			var (
				deadline time.Time
				ok       bool
				now      time.Time
			)

			resp := get(t, cfg, requestLogger(t, "/api/v1/deadline"), httpmocks.NewPinger(t), "/api/v1/deadline", routerFunc(func(router fiber.Router) {
				router.Get("/deadline", func(c fiber.Ctx) error {
					now = time.Now()
					deadline, ok = c.Context().Deadline()
					return c.SendStatus(fiber.StatusNoContent)
				})
			}))

			require.Equal(t, nethttp.StatusNoContent, resp.StatusCode)
			require.True(t, ok)
			require.Greater(t, deadline, now)
			require.LessOrEqual(t, deadline, now.Add(5*time.Second))
		})

		t.Run("adds the security headers", func(t *testing.T) {
			t.Parallel()

			resp := get(t, cfg, requestLogger(t, "/api/v1/ping"), httpmocks.NewPinger(t), "/api/v1/ping", pingRouter{})

			require.Equal(t, "DENY", resp.Header.Get(fiber.HeaderXFrameOptions))
		})

		t.Run("answers a panic with 500 problem details and logs it once", func(t *testing.T) {
			t.Parallel()

			logger := httpmocks.NewLogger(t)
			logger.EXPECT().Error(mock.Anything, "Panic recovered", withPath("/api/v1/panic")).Once()

			resp := get(t, cfg, logger, httpmocks.NewPinger(t), "/api/v1/panic", routerFunc(func(router fiber.Router) {
				router.Get("/panic", func(fiber.Ctx) error { panic("secret detail") })
			}))

			require.Equal(t, nethttp.StatusInternalServerError, resp.StatusCode)
			require.Equal(t, "application/problem+json", resp.Header.Get(fiber.HeaderContentType))
			require.JSONEq(t, `{"type":"/problems/internal-error","title":"Something went wrong.","status":500,"requestId":"`+resp.Header.Get(fiber.HeaderXRequestID)+`"}`, resp.Body)
		})

		t.Run("logs every request once", func(t *testing.T) {
			t.Parallel()

			get(t, cfg, requestLogger(t, "/api/v1/ping"), httpmocks.NewPinger(t), "/api/v1/ping", pingRouter{})
		})
	})

	t.Run("encodes responses with encoding/json/v2, which writes an empty list as []", func(t *testing.T) {
		t.Parallel()

		resp := get(t, config.API{}, requestLogger(t, "/api/v1/list"), httpmocks.NewPinger(t), "/api/v1/list", routerFunc(func(router fiber.Router) {
			router.Get("/list", func(c fiber.Ctx) error {
				return c.JSON(struct {
					Items []string `json:"items"`
				}{})
			})
		}))

		require.JSONEq(t, `{"items":[]}`, resp.Body)
	})

	t.Run("body limit", func(t *testing.T) {
		t.Parallel()

		post := func(t *testing.T, title string) reply {
			t.Helper()

			req := httptest.NewRequestWithContext(t.Context(), nethttp.MethodPost, "/api/v1/bind", strings.NewReader(`{"title":"`+title+`"}`))
			req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
			req.Header.Set(fiber.HeaderXRequestID, "test-request-id")

			return send(t, http.NewServer(config.API{}, requestLogger(t, "/api/v1/bind"), httpmocks.NewPinger(t), bindRouter{}), req)
		}

		t.Run("answers a body over 1 MiB with 413 problem details", func(t *testing.T) {
			t.Parallel()

			resp := post(t, strings.Repeat("a", 2<<20))

			require.Equal(t, nethttp.StatusRequestEntityTooLarge, resp.StatusCode)
			require.Equal(t, "application/problem+json", resp.Header.Get(fiber.HeaderContentType))
			require.JSONEq(t, `{"type":"about:blank","title":"Request Entity Too Large","status":413,"requestId":"test-request-id"}`, resp.Body)
		})

		t.Run("binds a body just under 1 MiB", func(t *testing.T) {
			t.Parallel()

			resp := post(t, strings.Repeat("a", 1<<20-len(`{"title":""}`)-1))

			require.Equal(t, nethttp.StatusNoContent, resp.StatusCode)
		})
	})

	t.Run("applies the timeouts and the body limit", func(t *testing.T) {
		t.Parallel()

		cfg := config.API{ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 2 * time.Minute}

		got := http.NewServer(cfg, httpmocks.NewLogger(t), httpmocks.NewPinger(t)).Config()

		require.Equal(t, 10*time.Second, got.ReadTimeout)
		require.Equal(t, 15*time.Second, got.WriteTimeout)
		require.Equal(t, 2*time.Minute, got.IdleTimeout)
		require.Equal(t, 1<<20, got.BodyLimit)
	})

	t.Run("Swagger is enabled", func(t *testing.T) {
		t.Parallel()

		cfg := config.API{SwaggerEnabled: true}

		t.Run("serves the UI", func(t *testing.T) {
			t.Parallel()

			resp := get(t, cfg, requestLogger(t, "/swagger"), httpmocks.NewPinger(t), "/swagger")

			require.Equal(t, nethttp.StatusOK, resp.StatusCode)
			require.Contains(t, resp.Header.Get(fiber.HeaderContentType), "text/html")
		})

		t.Run("serves the OpenAPI document", func(t *testing.T) {
			t.Parallel()

			resp := get(t, cfg, requestLogger(t, "/swagger.json"), httpmocks.NewPinger(t), "/swagger.json")

			require.Equal(t, nethttp.StatusOK, resp.StatusCode)
			require.Contains(t, resp.Body, `"openapi": "3.1.0"`)
		})
	})

	t.Run("Swagger is disabled", func(t *testing.T) {
		t.Parallel()

		t.Run("does not serve it", func(t *testing.T) {
			t.Parallel()

			for _, path := range []string{"/swagger", "/swagger.json"} {
				t.Run(path, func(t *testing.T) {
					t.Parallel()

					resp := get(t, config.API{}, requestLogger(t, path), httpmocks.NewPinger(t), path)

					require.Equal(t, nethttp.StatusNotFound, resp.StatusCode)
				})
			}
		})
	})
}
