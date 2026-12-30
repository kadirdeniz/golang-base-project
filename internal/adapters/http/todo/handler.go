package todo

import (
	"context"

	"github.com/gofiber/fiber/v3"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/params"
	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
	coretodo "github.com/kadirdeniz/golang-base-project/internal/core/services/todo"
)

type Service interface {
	Create(ctx context.Context, input coretodo.CreateInput) (entities.Todo, error)
}

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// @Summary  Create a todo
// @Tags     todos
// @Accept   json
// @Produce  json
// @Param    body body     CreateRequest true "The todo's title"
// @Success  201  {object} Response
// @Header   201  {string} Location "The new todo's URL"
// @Failure  400  {object} problem.Details
// @Failure  413  {object} problem.Details
// @Failure  415  {object} problem.Details
// @Failure  422  {object} problem.Details
// @Failure  500  {object} problem.Details
// @Failure  503  {object} problem.Details
// @Router   /todos [post]
func (h *Handler) Create(c fiber.Ctx) error {
	if err := params.Read(c).Err(); err != nil {
		return err
	}

	var req CreateRequest
	if err := c.Bind().WithoutAutoHandling().Body(&req); err != nil {
		return err
	}

	t, err := h.service.Create(c.Context(), coretodo.CreateInput{Title: req.Title})
	if err != nil {
		return err
	}

	c.Location(c.Route().Path + "/" + t.ID)

	return c.Status(fiber.StatusCreated).JSON(Response{
		ID:        t.ID,
		Title:     t.Title,
		Completed: t.Completed(),
		CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdatedAt,
	})
}
