package middleware_test

import (
	nethttp "net/http"
	"net/http/httptest"
	"time"

	"github.com/gofiber/fiber/v3"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/middleware"
)

var _ = Describe("RequestTimeout", func() {
	It("gives the request context a deadline within the timeout", func(ctx SpecContext) {
		var (
			deadline time.Time
			ok       bool
			now      time.Time
		)

		app := fiber.New()
		app.Use(middleware.RequestTimeout(50 * time.Millisecond))
		app.Get("/ping", func(c fiber.Ctx) error {
			now = time.Now()
			deadline, ok = c.Context().Deadline()
			return c.SendString("pong")
		})

		resp, err := app.Test(httptest.NewRequestWithContext(ctx, nethttp.MethodGet, "/ping", nil))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(resp.Body.Close)

		Expect(resp).To(HaveHTTPBody("pong"))
		Expect(ok).To(BeTrue())
		Expect(deadline).To(BeTemporally(">", now))
		Expect(deadline).To(BeTemporally("<=", now.Add(50*time.Millisecond)))
	})
})
