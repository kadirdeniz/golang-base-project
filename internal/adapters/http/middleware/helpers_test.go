package middleware_test

import (
	"context"
	"io"
	nethttp "net/http"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	middlewaremocks "github.com/kadirdeniz/golang-base-project/test/mocks/adapters/http/middleware"
)

type reply struct {
	StatusCode int
	Header     nethttp.Header
	Body       string
}

func send(t *testing.T, app *fiber.App, req *nethttp.Request) reply {
	t.Helper()

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second, FailOnTimeout: true})
	require.NoError(t, err)

	content, readErr := io.ReadAll(resp.Body)
	require.NoError(t, readErr)
	require.NoError(t, resp.Body.Close())

	return reply{StatusCode: resp.StatusCode, Header: resp.Header, Body: string(content)}
}

func argsMatching(want ...any) any {
	return mock.MatchedBy(func(args []any) bool {
		if len(args) != len(want) {
			return false
		}

		for i := range want {
			if check, ok := want[i].(func(any) bool); ok {
				if !check(args[i]) {
					return false
				}
				continue
			}

			if !reflect.DeepEqual(args[i], want[i]) {
				return false
			}
		}

		return true
	})
}

func expectPanicLogged(logger *middlewaremocks.Logger) {
	logger.EXPECT().Error(mock.Anything, "Panic recovered", mock.MatchedBy(func(args []any) bool {
		return len(args) == 10
	})).Once()
}

func nonEmptyString(v any) bool {
	text, ok := v.(string)
	return ok && text != ""
}

type loggedID struct {
	value atomic.Value
}

func (l *loggedID) capture(_ context.Context, _ string, args ...any) {
	l.value.Store(args[1])
}

func (l *loggedID) require(t *testing.T, resp reply) {
	t.Helper()

	require.Equal(t, resp.Header.Get(fiber.HeaderXRequestID), l.value.Load())
}
