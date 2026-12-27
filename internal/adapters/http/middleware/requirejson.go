package middleware

import "github.com/gofiber/fiber/v3"

func RequireJSON() fiber.Handler {
	return func(c fiber.Ctx) error {
		if c.HasBody() && !c.Is("json") {
			return fiber.ErrUnsupportedMediaType
		}

		return c.Next()
	}
}
