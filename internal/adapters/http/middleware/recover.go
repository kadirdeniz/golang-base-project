package middleware

import (
	"runtime/debug"

	"github.com/gofiber/fiber/v3"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

func Recover(logger Logger) fiber.Handler {
	return recoverer.New(recoverer.Config{
		EnableStackTrace: true,
		StackTraceHandler: func(c fiber.Ctx, e any) {
			logger.Error(c.Context(), "Panic recovered",
				"requestId", requestid.FromContext(c),
				"method", c.Method(),
				"path", c.Path(),
				"panic", e,
				"stacktrace", string(debug.Stack()),
			)
		},
		PanicHandler: func(fiber.Ctx, any) error {
			return fiber.ErrInternalServerError
		},
	})
}
