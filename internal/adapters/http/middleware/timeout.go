package middleware

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"
)

func RequestTimeout(timeout time.Duration) fiber.Handler {
	return func(c fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.Context(), timeout)
		defer cancel()
		c.SetContext(ctx)
		return c.Next()
	}
}
