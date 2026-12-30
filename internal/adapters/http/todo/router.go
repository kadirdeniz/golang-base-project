package todo

import "github.com/gofiber/fiber/v3"

type Router struct {
	handler *Handler
}

func NewRouter(handler *Handler) *Router {
	return &Router{handler: handler}
}

func (r *Router) Register(router fiber.Router) {
	router.Post("/todos", r.handler.Create)
	router.Get("/todos", r.handler.List)
	router.Get("/todos/:todoId", r.handler.Get)
	router.Patch("/todos/:todoId", r.handler.Update)
	router.Delete("/todos/:todoId", r.handler.Delete)
}
