package middleware_test

import (
	nethttp "net/http"
	"net/http/httptest"
	"strings"

	"github.com/gofiber/fiber/v3"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/middleware"
)

var _ = Describe("RequireJSON", func() {
	serve := func(req *nethttp.Request) *nethttp.Response {
		GinkgoHelper()

		app := fiber.New()
		app.Use(middleware.RequireJSON())
		app.All("/todos", func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusNoContent) })

		resp, err := app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(resp.Body.Close)

		return resp
	}

	DescribeTable("passes a JSON body",
		func(ctx SpecContext, contentType string) {
			req := httptest.NewRequestWithContext(ctx, nethttp.MethodPost, "/todos", strings.NewReader(`{"title":"Buy milk"}`))
			req.Header.Set(fiber.HeaderContentType, contentType)

			Expect(serve(req)).To(HaveHTTPStatus(nethttp.StatusNoContent))
		},
		Entry(nil, "application/json"),
		Entry(nil, "application/json; charset=utf-8"),
	)

	DescribeTable("answers 415 to a body of another media type",
		func(ctx SpecContext, body, contentType string) {
			req := httptest.NewRequestWithContext(ctx, nethttp.MethodPost, "/todos", strings.NewReader(body))
			if contentType != "" {
				req.Header.Set(fiber.HeaderContentType, contentType)
			}

			Expect(serve(req)).To(HaveHTTPStatus(nethttp.StatusUnsupportedMediaType))
		},
		Entry("text", `Buy milk`, fiber.MIMETextPlain),
		Entry("a form", `title=Buy+milk`, fiber.MIMEApplicationForm),
		Entry("a multipart form",
			"--b\r\nContent-Disposition: form-data; name=\"title\"\r\n\r\nBuy milk\r\n--b--\r\n",
			fiber.MIMEMultipartForm+"; boundary=b"),
		Entry("XML", `<CreateRequest><title>Buy milk</title></CreateRequest>`, fiber.MIMEApplicationXML),
		Entry("no Content-Type", `{"title":"Buy milk"}`, ""),
	)

	It("answers 415 to a chunked body without a Content-Type", func(ctx SpecContext) {
		req := httptest.NewRequestWithContext(ctx, nethttp.MethodPost, "/todos", strings.NewReader(`{"title":"Buy milk"}`))
		req.ContentLength = -1
		req.TransferEncoding = []string{"chunked"}

		Expect(serve(req)).To(HaveHTTPStatus(nethttp.StatusUnsupportedMediaType))
	})

	DescribeTable("passes a request without a body or a Content-Type",
		func(ctx SpecContext, method string) {
			Expect(serve(httptest.NewRequestWithContext(ctx, method, "/todos", nil))).To(HaveHTTPStatus(nethttp.StatusNoContent))
		},
		Entry(nil, nethttp.MethodGet),
		Entry(nil, nethttp.MethodPost),
	)
})
