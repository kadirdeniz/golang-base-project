package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
)

const mergePatchJSON = "application/merge-patch+json"

func RequireJSON() fiber.Handler {
	return func(c fiber.Ctx) error {
		if !c.HasBody() || c.Is("json") {
			return c.Next()
		}

		if c.Method() == fiber.MethodPatch {
			if strings.EqualFold(c.MediaType(), mergePatchJSON) {
				return c.Next()
			}

			c.Set(fiber.HeaderAcceptPatch, mergePatchJSON+", "+fiber.MIMEApplicationJSON)
		}

		return fiber.ErrUnsupportedMediaType
	}
}
