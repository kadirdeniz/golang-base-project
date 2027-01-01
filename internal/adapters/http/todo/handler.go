package todo

import (
	"context"

	"github.com/gofiber/fiber/v3"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/params"
	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
	"github.com/kadirdeniz/golang-base-project/internal/core/ports"
	coretodo "github.com/kadirdeniz/golang-base-project/internal/core/services/todo"
)

type Service interface {
	Create(ctx context.Context, input coretodo.CreateInput) (entities.Todo, error)
	Get(ctx context.Context, id string) (entities.Todo, error)
	List(ctx context.Context, query ports.TodoListQuery) (ports.TodoPage, error)
	Update(ctx context.Context, id string, input coretodo.UpdateInput) (entities.Todo, error)
	Delete(ctx context.Context, id string) error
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
	if err := params.Bind(c, nil, nil).Err(); err != nil {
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

	return c.Status(fiber.StatusCreated).JSON(toResponse(t))
}

// @Summary      List todos
// @Description  A page of todos. To fetch the next page, send nextCursor as cursor with the same sort and completed.
// @Tags         todos
// @Produce      json
// @Param        limit     query    int    false "The page size; a larger value is lowered to 100" minimum(1) maximum(100) default(20)
// @Param        cursor    query    string false "The nextCursor of the previous page"
// @Param        sort      query    string false "The order; a leading - means descending" Enums(createdAt,-createdAt,title,-title) default(-createdAt)
// @Param        completed query    bool   false "Only completed (true) or open (false) todos; absent means all"
// @Success      200       {object} ListResponse
// @Failure      400       {object} problem.Details
// @Failure      500       {object} problem.Details
// @Failure      503       {object} problem.Details
// @Router       /todos [get]
func (h *Handler) List(c fiber.Ctx) error {
	var q listQuery
	errs := params.Bind(c, nil, &q)
	position, ok := q.decodeCursor()
	if !ok {
		errs = errs.Add("cursor", "invalid")
	}
	if err := errs.Err(); err != nil {
		return err
	}

	req := q.toRequest(position)
	query, err := req.toQuery()
	if err != nil {
		return err
	}

	page, err := h.service.List(c.Context(), query)
	if err != nil {
		return err
	}

	resp, err := req.toListResponse(page)
	if err != nil {
		return err
	}

	return c.JSON(resp)
}

// @Summary  Get a todo
// @Tags     todos
// @Produce  json
// @Param    todoId path     string true "The todo's id" format(uuid)
// @Success  200    {object} Response
// @Failure  400    {object} problem.Details
// @Failure  404    {object} problem.Details
// @Failure  500    {object} problem.Details
// @Failure  503    {object} problem.Details
// @Router   /todos/{todoId} [get]
func (h *Handler) Get(c fiber.Ctx) error {
	var path todoPath
	if err := params.Bind(c, &path, nil).Err(); err != nil {
		return err
	}

	t, err := h.service.Get(c.Context(), path.ID)
	if err != nil {
		return err
	}

	return c.JSON(toResponse(t))
}

// @Summary      Update a todo
// @Description  The body is a JSON merge patch; application/merge-patch+json is accepted with the same semantics as application/json.
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        todoId path     string        true "The todo's id" format(uuid)
// @Param        body   body     UpdateRequest true "The members to change; an absent member is left unchanged"
// @Success      200    {object} Response
// @Failure      400    {object} problem.Details
// @Failure      404    {object} problem.Details
// @Failure      413    {object} problem.Details
// @Failure      415    {object} problem.Details
// @Failure      422    {object} problem.Details
// @Failure      500    {object} problem.Details
// @Failure      503    {object} problem.Details
// @Router       /todos/{todoId} [patch]
func (h *Handler) Update(c fiber.Ctx) error {
	var path todoPath
	if err := params.Bind(c, &path, nil).Err(); err != nil {
		return err
	}

	var req UpdateRequest
	if err := c.Bind().WithoutAutoHandling().JSON(&req); err != nil {
		return err
	}

	input, err := req.toInput(c.App().Config().StructValidator)
	if err != nil {
		return err
	}

	t, err := h.service.Update(c.Context(), path.ID, input)
	if err != nil {
		return err
	}

	return c.JSON(toResponse(t))
}

// @Summary  Delete a todo
// @Tags     todos
// @Param    todoId path string true "The todo's id" format(uuid)
// @Success  204
// @Failure  400    {object} problem.Details
// @Failure  404    {object} problem.Details
// @Failure  500    {object} problem.Details
// @Failure  503    {object} problem.Details
// @Router   /todos/{todoId} [delete]
func (h *Handler) Delete(c fiber.Ctx) error {
	var path todoPath
	if err := params.Bind(c, &path, nil).Err(); err != nil {
		return err
	}

	if err := h.service.Delete(c.Context(), path.ID); err != nil {
		return err
	}

	return c.SendStatus(fiber.StatusNoContent)
}
