package middleware

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/healthcheck"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

func RequestLog(logger Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		if c.Path() == healthcheck.LivenessEndpoint || c.Path() == healthcheck.ReadinessEndpoint {
			return c.Next()
		}

		start := time.Now()
		if err := c.Next(); err != nil {
			if handlerErr := c.App().ErrorHandler(c, err); handlerErr != nil {
				_ = c.SendStatus(fiber.StatusInternalServerError)
			}
		}

		logger.Info(c.Context(), "Request handled",
			"requestId", requestid.FromContext(c),
			"method", c.Method(),
			"path", c.Path(),
			"status", c.Response().StatusCode(),
			"latency", time.Since(start).String(),
		)

		return nil
	}
}
