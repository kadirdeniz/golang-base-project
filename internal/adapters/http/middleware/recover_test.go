package middleware_test

import (
	"context"
	nethttp "net/http"
	"net/http/httptest"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/middleware"
	middlewaremocks "github.com/kadirdeniz/golang-base-project/test/mocks/adapters/http/middleware"
)

var _ = Describe("Recover", func() {
	var logger *middlewaremocks.Logger

	BeforeEach(func() {
		logger = &middlewaremocks.Logger{
			ErrorFunc: func(context.Context, string, ...any) {},
		}
	})

	serve := func(ctx SpecContext, path string) *nethttp.Response {
		GinkgoHelper()

		app := fiber.New()
		app.Use(middleware.Recover(logger))
		app.Use(requestid.New())
		app.Get("/panic", func(fiber.Ctx) error { panic("secret detail") })
		app.Get("/ping", func(c fiber.Ctx) error { return c.SendString("pong") })

		resp, err := app.Test(httptest.NewRequestWithContext(ctx, nethttp.MethodGet, path, nil))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(resp.Body.Close)

		return resp
	}

	It("answers a panic with 500 and hides its value", func(ctx SpecContext) {
		resp := serve(ctx, "/panic")

		Expect(resp).To(HaveHTTPStatus(nethttp.StatusInternalServerError))
		Expect(resp).To(HaveHTTPBody("Internal Server Error"))
	})

	It("logs a panic once with its request and stack", func(ctx SpecContext) {
		resp := serve(ctx, "/panic")

		Expect(logger.ErrorCalls()).To(HaveExactElements(SatisfyAll(
			HaveField("Msg", "Panic recovered"),
			HaveField("Args", HaveExactElements(
				"requestId", resp.Header.Get(fiber.HeaderXRequestID),
				"method", nethttp.MethodGet,
				"path", "/panic",
				"panic", "secret detail",
				"stacktrace", ContainSubstring("recover_test.go"),
			)),
		)))
	})

	It("leaves a request without a panic alone", func(ctx SpecContext) {
		Expect(serve(ctx, "/ping")).To(HaveHTTPBody("pong"))

		Expect(logger.ErrorCalls()).To(BeEmpty())
	})
})
