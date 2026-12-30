package todo_test

import (
	nethttp "net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/mock"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http"
	httptodo "github.com/kadirdeniz/golang-base-project/internal/adapters/http/todo"
	"github.com/kadirdeniz/golang-base-project/internal/config"
	"github.com/kadirdeniz/golang-base-project/test/fibertest"
	httpmocks "github.com/kadirdeniz/golang-base-project/test/mocks/adapters/http"
)

func withTodosPath() any {
	return mock.MatchedBy(func(args []any) bool {
		return slices.Contains(args, any("/api/v1/todos"))
	})
}

func serve(t *testing.T, req *nethttp.Request, service httptodo.Service, loggedErrors ...string) fibertest.Reply {
	t.Helper()

	logger := httpmocks.NewLogger(t)
	logger.EXPECT().Info(mock.Anything, "Request handled", withTodosPath()).Once()
	for _, msg := range loggedErrors {
		logger.EXPECT().Error(mock.Anything, msg, withTodosPath()).Once()
	}
	router := httptodo.NewRouter(httptodo.NewHandler(service))
	cfg := config.API{RequestTimeout: 5 * time.Second}

	return fibertest.Send(t, http.NewServer(cfg, logger, httpmocks.NewPinger(t), router), req)
}

func post(t *testing.T, service httptodo.Service, body, contentType string, loggedErrors ...string) fibertest.Reply {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), nethttp.MethodPost, "/api/v1/todos", strings.NewReader(body))
	if contentType != "" {
		req.Header.Set(fiber.HeaderContentType, contentType)
	}
	req.Header.Set(fiber.HeaderXRequestID, "test-request-id")

	return serve(t, req, service, loggedErrors...)
}
