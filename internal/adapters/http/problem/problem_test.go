package problem_test

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	nethttp "net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/problem"
	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/validation"
	"github.com/kadirdeniz/golang-base-project/internal/core/ports"
	"github.com/kadirdeniz/golang-base-project/test/fibertest"
	problemmocks "github.com/kadirdeniz/golang-base-project/test/mocks/adapters/http/problem"
)

func serve(t *testing.T, logger *problemmocks.Logger, err error) fibertest.Reply {
	t.Helper()

	app := fiber.New(fiber.Config{ErrorHandler: problem.NewErrorHandler(logger)})
	app.Use(requestid.New())
	app.Get("/fail", func(fiber.Ctx) error { return err })

	req := httptest.NewRequestWithContext(t.Context(), nethttp.MethodGet, "/fail", nil)
	req.Header.Set(fiber.HeaderXRequestID, "test-request-id")

	return fibertest.Send(t, app, req)
}

func requireProblem(t *testing.T, resp fibertest.Reply, status int, want string) {
	t.Helper()

	require.Equal(t, status, resp.StatusCode)
	require.Equal(t, "application/problem+json", resp.Header.Get(fiber.HeaderContentType))

	require.JSONEq(t, want, resp.Body)
}

func TestNewErrorHandler(t *testing.T) {
	t.Parallel()

	t.Run("answers with problem details without logging", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name   string
			err    error
			status int
			body   string
		}{
			{
				name:   "a validation error",
				err:    validation.Errors{{Path: []string{"title"}, Code: "too_long"}},
				status: nethttp.StatusUnprocessableEntity,
				body:   `{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/title","code":"too_long"}]}`,
			},
			{
				name:   "a validation error on a name with /",
				err:    validation.Errors{{Path: []string{"a/b"}, Code: "required"}},
				status: nethttp.StatusUnprocessableEntity,
				body:   `{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/a~1b","code":"required"}]}`,
			},
			{
				name:   "a validation error on a name with ~",
				err:    validation.Errors{{Path: []string{"a~b"}, Code: "required"}},
				status: nethttp.StatusUnprocessableEntity,
				body:   `{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/a~0b","code":"required"}]}`,
			},
			{
				name:   "an unknown member in the body",
				err:    &fiber.BindError{Source: fiber.BindSourceBody, Err: &json.SemanticError{JSONPointer: "/id", Err: json.ErrUnknownName}},
				status: nethttp.StatusUnprocessableEntity,
				body:   `{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/id","code":"unknown"}]}`,
			},
			{
				name:   "a member of the wrong type",
				err:    &fiber.BindError{Source: fiber.BindSourceBody, Err: &json.SemanticError{JSONPointer: "/title", JSONKind: '0', GoType: reflect.TypeFor[string]()}},
				status: nethttp.StatusUnprocessableEntity,
				body:   `{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/title","code":"invalid"}]}`,
			},
			{
				name:   "a body of the wrong type",
				err:    &fiber.BindError{Source: fiber.BindSourceBody, Err: &json.SemanticError{JSONKind: '[', GoType: reflect.TypeFor[struct{}]()}},
				status: nethttp.StatusUnprocessableEntity,
				body:   `{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#","code":"invalid"}]}`,
			},
			{
				name:   "a body that is not valid JSON",
				err:    &fiber.BindError{Source: fiber.BindSourceBody, Err: errors.New("unexpected end of JSON input")},
				status: nethttp.StatusBadRequest,
				body:   `{"type":"/problems/malformed-body","title":"The request body is not valid JSON.","status":400,"requestId":"test-request-id"}`,
			},
			{
				name:   "a validation error on a query parameter, always invalid",
				err:    validation.Errors{{Path: []string{"limit"}, Code: "too_long", Parameter: true}},
				status: nethttp.StatusUnprocessableEntity,
				body:   `{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"parameter":"limit","code":"invalid"}]}`,
			},
			{
				name:   "a query parameter that cannot be parsed",
				err:    &fiber.BindError{Source: fiber.BindSourceQuery, Field: "page", Err: errors.New("invalid syntax")},
				status: nethttp.StatusUnprocessableEntity,
				body:   `{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"parameter":"page","code":"invalid"}]}`,
			},
			{
				name:   "a resource that does not exist",
				err:    fmt.Errorf("get todo: %w", ports.ErrNotFound),
				status: nethttp.StatusNotFound,
				body:   `{"type":"/problems/not-found","title":"The resource was not found.","status":404,"requestId":"test-request-id"}`,
			},
			{
				name:   "a Fiber error",
				err:    fiber.ErrNotFound,
				status: nethttp.StatusNotFound,
				body:   `{"type":"about:blank","title":"Not Found","status":404,"requestId":"test-request-id"}`,
			},
			{
				name:   "a Fiber server error, which Recover logs",
				err:    fiber.ErrInternalServerError,
				status: nethttp.StatusInternalServerError,
				body:   `{"type":"/problems/internal-error","title":"Something went wrong.","status":500,"requestId":"test-request-id"}`,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				logger := problemmocks.NewLogger(t)

				requireProblem(t, serve(t, logger, tt.err), tt.status, tt.body)
			})
		}
	})

	t.Run("answers with problem details and logs the error once", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name   string
			err    error
			status int
			body   string
		}{
			{
				name:   "a request that outlived its deadline",
				err:    fmt.Errorf("query: %w", context.DeadlineExceeded),
				status: nethttp.StatusServiceUnavailable,
				body:   `{"type":"/problems/request-timeout","title":"The request took too long.","status":503,"requestId":"test-request-id"}`,
			},
			{
				name:   "an unexpected error",
				err:    errors.New("secret detail"),
				status: nethttp.StatusInternalServerError,
				body:   `{"type":"/problems/internal-error","title":"Something went wrong.","status":500,"requestId":"test-request-id"}`,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				logger := problemmocks.NewLogger(t)
				logger.EXPECT().Error(mock.Anything, "Request failed", []any{
					"requestId", "test-request-id",
					"method", nethttp.MethodGet,
					"path", "/fail",
					"error", tt.err.Error(),
				}).Once()

				requireProblem(t, serve(t, logger, tt.err), tt.status, tt.body)
			})
		}
	})
}
