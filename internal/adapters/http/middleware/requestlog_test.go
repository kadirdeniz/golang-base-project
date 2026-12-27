package middleware_test

import (
	"context"
	"errors"
	nethttp "net/http"
	"net/http/httptest"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/healthcheck"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/middleware"
	middlewaremocks "github.com/kadirdeniz/golang-base-project/test/mocks/adapters/http/middleware"
)

var _ = Describe("RequestLog", func() {
	var (
		logger       *middlewaremocks.Logger
		errorHandler fiber.ErrorHandler
	)

	BeforeEach(func() {
		logger = &middlewaremocks.Logger{
			InfoFunc:  func(context.Context, string, ...any) {},
			ErrorFunc: func(context.Context, string, ...any) {},
		}
		errorHandler = fiber.DefaultErrorHandler
	})

	serve := func(ctx SpecContext, path string) *nethttp.Response {
		GinkgoHelper()

		app := fiber.New(fiber.Config{ErrorHandler: errorHandler})
		app.Use(requestid.New())
		app.Use(middleware.RequestLog(logger))
		app.Get("/ping", func(c fiber.Ctx) error { return c.SendString("pong") })
		app.Get("/fail", func(fiber.Ctx) error { return errors.New("database is down") })
		app.Get(healthcheck.LivenessEndpoint, healthcheck.New())
		app.Get(healthcheck.ReadinessEndpoint, healthcheck.New())

		resp, err := app.Test(httptest.NewRequestWithContext(ctx, nethttp.MethodGet, path, nil))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(resp.Body.Close)

		return resp
	}

	DescribeTable("logs every request once at Info without its query or error",
		func(ctx SpecContext, target, path string, status int) {
			resp := serve(ctx, target)

			Expect(resp).To(HaveHTTPStatus(status))
			Expect(logger.InfoCalls()).To(HaveExactElements(SatisfyAll(
				HaveField("Msg", "Request handled"),
				HaveField("Args", HaveExactElements(
					"requestId", resp.Header.Get(fiber.HeaderXRequestID),
					"method", nethttp.MethodGet,
					"path", path,
					"status", status,
					"latency", BeAssignableToTypeOf(""),
				)),
			)))
			Expect(logger.ErrorCalls()).To(BeEmpty())
		},
		Entry("a served request", "/ping?token=secret", "/ping", nethttp.StatusOK),
		Entry("a rejected request", "/missing", "/missing", nethttp.StatusNotFound),
		Entry("a failed request", "/fail", "/fail", nethttp.StatusInternalServerError),
	)

	It("answers 500 when the error handler fails", func(ctx SpecContext) {
		errorHandler = func(fiber.Ctx, error) error { return errors.New("handler is broken") }

		Expect(serve(ctx, "/fail")).To(HaveHTTPStatus(nethttp.StatusInternalServerError))

		Expect(logger.InfoCalls()).To(HaveExactElements(HaveField("Args", ContainElements("status", nethttp.StatusInternalServerError))))
	})

	DescribeTable("leaves out the health checks",
		func(ctx SpecContext, path string) {
			Expect(serve(ctx, path)).To(HaveHTTPStatus(nethttp.StatusOK))

			Expect(logger.InfoCalls()).To(BeEmpty())
			Expect(logger.ErrorCalls()).To(BeEmpty())
		},
		Entry(nil, healthcheck.LivenessEndpoint),
		Entry(nil, healthcheck.ReadinessEndpoint),
	)
})
