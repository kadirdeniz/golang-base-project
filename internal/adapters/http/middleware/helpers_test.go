package middleware_test

import (
	"context"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/test/fibertest"
)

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

func (l *loggedID) require(t *testing.T, resp fibertest.Reply) {
	t.Helper()

	require.Equal(t, resp.Header.Get(fiber.HeaderXRequestID), l.value.Load())
}
