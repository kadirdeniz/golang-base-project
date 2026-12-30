package todo_test

import (
	"io"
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

func withPath(path string) any {
	return mock.MatchedBy(func(args []any) bool {
		return slices.Contains(args, any(path))
	})
}

func serve(t *testing.T, req *nethttp.Request, service httptodo.Service, loggedErrors ...string) fibertest.Reply {
	t.Helper()

	logger := httpmocks.NewLogger(t)
	logger.EXPECT().Info(mock.Anything, "Request handled", withPath(req.URL.EscapedPath())).Once()
	for _, msg := range loggedErrors {
		logger.EXPECT().Error(mock.Anything, msg, withPath(req.URL.EscapedPath())).Once()
	}
	router := httptodo.NewRouter(httptodo.NewHandler(service))
	cfg := config.API{RequestTimeout: 5 * time.Second}

	return fibertest.Send(t, http.NewServer(cfg, logger, httpmocks.NewPinger(t), router), req)
}

func send(t *testing.T, service httptodo.Service, method, target, body, contentType string, loggedErrors ...string) fibertest.Reply {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequestWithContext(t.Context(), method, target, reader)
	if contentType != "" {
		req.Header.Set(fiber.HeaderContentType, contentType)
	}
	req.Header.Set(fiber.HeaderXRequestID, "test-request-id")

	return serve(t, req, service, loggedErrors...)
}

func post(t *testing.T, service httptodo.Service, body, contentType string, loggedErrors ...string) fibertest.Reply {
	t.Helper()

	return send(t, service, nethttp.MethodPost, "/api/v1/todos", body, contentType, loggedErrors...)
}
