package http_test

import (
	"context"
	"errors"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/kadirdeniz/golang-base-project/configs"
	"github.com/kadirdeniz/golang-base-project/internal/adapters/http"
	httpmocks "github.com/kadirdeniz/golang-base-project/test/mocks/adapters/http"
)

type pinger struct {
	err error
}

func (p pinger) Ping(context.Context) error {
	return p.err
}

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

var _ = Describe("Server", func() {
	var logger *httpmocks.Logger

	BeforeEach(func() {
		logger = &httpmocks.Logger{
			InfoFunc:  func(context.Context, string, ...any) {},
			ErrorFunc: func(context.Context, string, ...any) {},
		}
	})

	get := func(ctx SpecContext, cfg configs.Config, db http.Pinger, path string, routers ...http.Router) *nethttp.Response {
		GinkgoHelper()

		req := httptest.NewRequestWithContext(ctx, nethttp.MethodGet, path, nil)
		resp, err := http.NewServer(cfg, logger, db, routers...).Test(req)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(resp.Body.Close)

		return resp
	}

	It("is alive", func(ctx SpecContext) {
		resp := get(ctx, configs.Config{}, pinger{}, "/livez")

		Expect(resp).To(HaveHTTPStatus(nethttp.StatusOK))
		Expect(resp).To(HaveHTTPBody("OK"))
	})

	It("is ready while the database answers", func(ctx SpecContext) {
		resp := get(ctx, configs.Config{}, pinger{}, "/readyz")

		Expect(resp).To(HaveHTTPStatus(nethttp.StatusOK))
		Expect(resp).To(HaveHTTPBody("OK"))
	})

	It("is not ready while the database does not answer", func(ctx SpecContext) {
		resp := get(ctx, configs.Config{}, pinger{err: errors.New("connection refused")}, "/readyz")

		Expect(resp).To(HaveHTTPStatus(nethttp.StatusServiceUnavailable))
	})

	It("mounts every router under /api/v1", func(ctx SpecContext) {
		resp := get(ctx, configs.Config{}, pinger{}, "/api/v1/ping", pingRouter{})

		Expect(resp).To(HaveHTTPStatus(nethttp.StatusOK))
		Expect(resp).To(HaveHTTPBody("pong"))
	})

	It("answers an unknown path with 404 problem details", func(ctx SpecContext) {
		resp := get(ctx, configs.Config{}, pinger{}, "/api/v1/missing", pingRouter{})

		Expect(resp).To(HaveHTTPStatus(nethttp.StatusNotFound))
		Expect(resp).To(HaveHTTPHeaderWithValue(fiber.HeaderContentType, "application/problem+json"))
		Expect(resp).To(HaveHTTPBody(MatchJSON(`{"type":"about:blank","title":"Not Found","status":404,"requestId":"` + resp.Header.Get(fiber.HeaderXRequestID) + `"}`)))
	})

	Describe("middleware", func() {
		cfg := configs.Config{API: configs.API{RequestTimeout: 5 * time.Second}}

		It("gives every request a deadline within the request timeout", func(ctx SpecContext) {
			var (
				deadline time.Time
				ok       bool
				now      time.Time
			)

			resp := get(ctx, cfg, pinger{}, "/api/v1/deadline", routerFunc(func(router fiber.Router) {
				router.Get("/deadline", func(c fiber.Ctx) error {
					now = time.Now()
					deadline, ok = c.Context().Deadline()
					return c.SendStatus(fiber.StatusNoContent)
				})
			}))

			Expect(resp).To(HaveHTTPStatus(nethttp.StatusNoContent))
			Expect(ok).To(BeTrue())
			Expect(deadline).To(BeTemporally(">", now))
			Expect(deadline).To(BeTemporally("<=", now.Add(5*time.Second)))
		})

		It("adds the security headers", func(ctx SpecContext) {
			resp := get(ctx, cfg, pinger{}, "/api/v1/ping", pingRouter{})

			Expect(resp).To(HaveHTTPHeaderWithValue(fiber.HeaderXFrameOptions, "DENY"))
		})

		It("answers a panic with 500 problem details and logs it once", func(ctx SpecContext) {
			resp := get(ctx, cfg, pinger{}, "/api/v1/panic", routerFunc(func(router fiber.Router) {
				router.Get("/panic", func(fiber.Ctx) error { panic("secret detail") })
			}))

			Expect(resp).To(HaveHTTPStatus(nethttp.StatusInternalServerError))
			Expect(resp).To(HaveHTTPHeaderWithValue(fiber.HeaderContentType, "application/problem+json"))
			Expect(resp).To(HaveHTTPBody(MatchJSON(`{"type":"/problems/internal-error","title":"Something went wrong.","status":500,"requestId":"` + resp.Header.Get(fiber.HeaderXRequestID) + `"}`)))
			Expect(logger.ErrorCalls()).To(HaveExactElements(HaveField("Msg", "Panic recovered")))
		})

		It("logs every request once", func(ctx SpecContext) {
			get(ctx, cfg, pinger{}, "/api/v1/ping", pingRouter{})

			Expect(logger.InfoCalls()).To(HaveExactElements(HaveField("Msg", "Request handled")))
		})
	})

	It("encodes responses with encoding/json/v2, which writes an empty list as []", func(ctx SpecContext) {
		resp := get(ctx, configs.Config{}, pinger{}, "/api/v1/list", routerFunc(func(router fiber.Router) {
			router.Get("/list", func(c fiber.Ctx) error {
				return c.JSON(struct {
					Items []string `json:"items"`
				}{})
			})
		}))

		Expect(resp).To(HaveHTTPBody(MatchJSON(`{"items":[]}`)))
	})

	Describe("body limit", func() {
		post := func(ctx SpecContext, title string) *nethttp.Response {
			GinkgoHelper()

			req := httptest.NewRequestWithContext(ctx, nethttp.MethodPost, "/api/v1/bind", strings.NewReader(`{"title":"`+title+`"}`))
			req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
			req.Header.Set(fiber.HeaderXRequestID, "test-request-id")

			resp, err := http.NewServer(configs.Config{}, logger, pinger{}, bindRouter{}).Test(req)
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(resp.Body.Close)

			return resp
		}

		It("answers a body over 1 MiB with 413 problem details", func(ctx SpecContext) {
			resp := post(ctx, strings.Repeat("a", 2<<20))

			Expect(resp).To(HaveHTTPStatus(nethttp.StatusRequestEntityTooLarge))
			Expect(resp).To(HaveHTTPHeaderWithValue(fiber.HeaderContentType, "application/problem+json"))
			Expect(resp).To(HaveHTTPBody(MatchJSON(`{"type":"about:blank","title":"Request Entity Too Large","status":413,"requestId":"test-request-id"}`)))
		})

		It("binds a body just under 1 MiB", func(ctx SpecContext) {
			resp := post(ctx, strings.Repeat("a", 1<<20-len(`{"title":""}`)-1))

			Expect(resp).To(HaveHTTPStatus(nethttp.StatusNoContent))
		})
	})

	It("applies the timeouts and the body limit", func() {
		cfg := configs.Config{API: configs.API{ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 2 * time.Minute}}

		Expect(http.NewServer(cfg, logger, pinger{}).Config()).To(SatisfyAll(
			HaveField("ReadTimeout", 10*time.Second),
			HaveField("WriteTimeout", 15*time.Second),
			HaveField("IdleTimeout", 2*time.Minute),
			HaveField("BodyLimit", 1<<20),
		))
	})

	When("Swagger is enabled", func() {
		cfg := configs.Config{API: configs.API{SwaggerEnabled: true}}

		It("serves the UI", func(ctx SpecContext) {
			resp := get(ctx, cfg, pinger{}, "/swagger")

			Expect(resp).To(HaveHTTPStatus(nethttp.StatusOK))
			Expect(resp).To(HaveHTTPHeaderWithValue(fiber.HeaderContentType, ContainSubstring("text/html")))
		})

		It("serves the OpenAPI document", func(ctx SpecContext) {
			resp := get(ctx, cfg, pinger{}, "/swagger.json")

			Expect(resp).To(HaveHTTPStatus(nethttp.StatusOK))
			Expect(resp).To(HaveHTTPBody(ContainSubstring(`"openapi": "3.1.0"`)))
		})
	})

	When("Swagger is disabled", func() {
		DescribeTable("does not serve it",
			func(ctx SpecContext, path string) {
				Expect(get(ctx, configs.Config{}, pinger{}, path)).To(HaveHTTPStatus(nethttp.StatusNotFound))
			},
			Entry(nil, "/swagger"),
			Entry(nil, "/swagger.json"),
		)
	})
})
