package todo_test

import (
	"context"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/kadirdeniz/golang-base-project/configs"
	"github.com/kadirdeniz/golang-base-project/internal/adapters/http"
	httptodo "github.com/kadirdeniz/golang-base-project/internal/adapters/http/todo"
	httpmocks "github.com/kadirdeniz/golang-base-project/test/mocks/adapters/http"
)

type pinger struct{}

func (pinger) Ping(context.Context) error {
	return nil
}

func serve(req *nethttp.Request, service httptodo.Service) *nethttp.Response {
	GinkgoHelper()

	logger := &httpmocks.Logger{
		InfoFunc:  func(context.Context, string, ...any) {},
		ErrorFunc: func(context.Context, string, ...any) {},
	}
	router := httptodo.NewRouter(httptodo.NewHandler(service))
	cfg := configs.Config{API: configs.API{RequestTimeout: 5 * time.Second}}

	resp, err := http.NewServer(cfg, logger, pinger{}, router).Test(req)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(resp.Body.Close)

	return resp
}

func post(ctx SpecContext, service httptodo.Service, body, contentType string) *nethttp.Response {
	GinkgoHelper()

	req := httptest.NewRequestWithContext(ctx, nethttp.MethodPost, "/api/v1/todos", strings.NewReader(body))
	if contentType != "" {
		req.Header.Set(fiber.HeaderContentType, contentType)
	}
	req.Header.Set(fiber.HeaderXRequestID, "test-request-id")

	return serve(req, service)
}
