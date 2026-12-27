package middleware_test

import (
	nethttp "net/http"
	"net/http/httptest"

	"github.com/gofiber/fiber/v3"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/middleware"
)

var _ = Describe("SecurityHeaders", func() {
	DescribeTable("adds",
		func(ctx SpecContext, header, value string) {
			app := fiber.New()
			app.Use(middleware.SecurityHeaders())
			app.Get("/ping", func(c fiber.Ctx) error { return c.SendString("pong") })

			resp, err := app.Test(httptest.NewRequestWithContext(ctx, nethttp.MethodGet, "/ping", nil))
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(resp.Body.Close)

			Expect(resp).To(HaveHTTPHeaderWithValue(header, value))
			Expect(resp).To(HaveHTTPBody("pong"))
		},
		Entry(nil, fiber.HeaderXContentTypeOptions, "nosniff"),
		Entry(nil, fiber.HeaderXFrameOptions, "DENY"),
		Entry(nil, fiber.HeaderContentSecurityPolicy, "frame-ancestors 'none'"),
		Entry(nil, fiber.HeaderReferrerPolicy, "no-referrer"),
		Entry(nil, fiber.HeaderCacheControl, "no-store"),
	)
})
