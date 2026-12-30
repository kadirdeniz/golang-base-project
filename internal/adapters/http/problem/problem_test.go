package problem_test

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	nethttp "net/http"
	"net/http/httptest"
	"reflect"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/problem"
	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/validation"
	problemmocks "github.com/kadirdeniz/golang-base-project/test/mocks/adapters/http/problem"
)

var _ = Describe("NewErrorHandler", func() {
	var logger *problemmocks.Logger

	BeforeEach(func() {
		logger = &problemmocks.Logger{
			ErrorFunc: func(context.Context, string, ...any) {},
		}
	})

	serve := func(ctx SpecContext, err error) *nethttp.Response {
		GinkgoHelper()

		app := fiber.New(fiber.Config{ErrorHandler: problem.NewErrorHandler(logger)})
		app.Use(requestid.New())
		app.Get("/fail", func(fiber.Ctx) error { return err })

		req := httptest.NewRequestWithContext(ctx, nethttp.MethodGet, "/fail", nil)
		req.Header.Set(fiber.HeaderXRequestID, "test-request-id")

		resp, testErr := app.Test(req)
		Expect(testErr).NotTo(HaveOccurred())
		DeferCleanup(resp.Body.Close)

		return resp
	}

	DescribeTable("answers with problem details without logging",
		func(ctx SpecContext, err error, status int, body string) {
			resp := serve(ctx, err)

			Expect(resp).To(HaveHTTPStatus(status))
			Expect(resp).To(HaveHTTPHeaderWithValue(fiber.HeaderContentType, "application/problem+json"))
			Expect(resp).To(HaveHTTPBody(MatchJSON(body)))
			Expect(logger.ErrorCalls()).To(BeEmpty())
		},
		Entry("a validation error",
			validation.Errors{{Path: []string{"title"}, Code: "too_long"}},
			nethttp.StatusUnprocessableEntity,
			`{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/title","code":"too_long"}]}`),
		Entry("a validation error on a name with /",
			validation.Errors{{Path: []string{"a/b"}, Code: "required"}},
			nethttp.StatusUnprocessableEntity,
			`{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/a~1b","code":"required"}]}`),
		Entry("a validation error on a name with ~",
			validation.Errors{{Path: []string{"a~b"}, Code: "required"}},
			nethttp.StatusUnprocessableEntity,
			`{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/a~0b","code":"required"}]}`),
		Entry("an unknown member in the body",
			&fiber.BindError{Source: fiber.BindSourceBody, Err: &json.SemanticError{JSONPointer: "/id", Err: json.ErrUnknownName}},
			nethttp.StatusUnprocessableEntity,
			`{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/id","code":"unknown"}]}`),
		Entry("a member of the wrong type",
			&fiber.BindError{Source: fiber.BindSourceBody, Err: &json.SemanticError{JSONPointer: "/title", JSONKind: '0', GoType: reflect.TypeFor[string]()}},
			nethttp.StatusUnprocessableEntity,
			`{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/title","code":"invalid"}]}`),
		Entry("a body of the wrong type",
			&fiber.BindError{Source: fiber.BindSourceBody, Err: &json.SemanticError{JSONKind: '[', GoType: reflect.TypeFor[struct{}]()}},
			nethttp.StatusUnprocessableEntity,
			`{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#","code":"invalid"}]}`),
		Entry("a body that is not valid JSON",
			&fiber.BindError{Source: fiber.BindSourceBody, Err: errors.New("unexpected end of JSON input")},
			nethttp.StatusBadRequest,
			`{"type":"/problems/malformed-body","title":"The request body is not valid JSON.","status":400,"requestId":"test-request-id"}`),
		Entry("a Fiber error",
			fiber.ErrNotFound,
			nethttp.StatusNotFound,
			`{"type":"about:blank","title":"Not Found","status":404,"requestId":"test-request-id"}`),
		Entry("a Fiber server error, which Recover logs",
			fiber.ErrInternalServerError,
			nethttp.StatusInternalServerError,
			`{"type":"/problems/internal-error","title":"Something went wrong.","status":500,"requestId":"test-request-id"}`),
	)

	DescribeTable("answers with problem details and logs the error once",
		func(ctx SpecContext, err error, status int, body string) {
			resp := serve(ctx, err)

			Expect(resp).To(HaveHTTPStatus(status))
			Expect(resp).To(HaveHTTPHeaderWithValue(fiber.HeaderContentType, "application/problem+json"))
			Expect(resp).To(HaveHTTPBody(MatchJSON(body)))
			Expect(logger.ErrorCalls()).To(HaveExactElements(SatisfyAll(
				HaveField("Msg", "Request failed"),
				HaveField("Args", HaveExactElements(
					"requestId", "test-request-id",
					"method", nethttp.MethodGet,
					"path", "/fail",
					"error", err.Error(),
				)),
			)))
		},
		Entry("a request that outlived its deadline",
			fmt.Errorf("query: %w", context.DeadlineExceeded),
			nethttp.StatusServiceUnavailable,
			`{"type":"/problems/request-timeout","title":"The request took too long.","status":503,"requestId":"test-request-id"}`),
		Entry("an unexpected error",
			errors.New("secret detail"),
			nethttp.StatusInternalServerError,
			`{"type":"/problems/internal-error","title":"Something went wrong.","status":500,"requestId":"test-request-id"}`),
	)
})
