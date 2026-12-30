package problem

import (
	"context"
	"encoding/json/v2"
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/gofiber/utils/v2"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/params"
	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/validation"
	"github.com/kadirdeniz/golang-base-project/internal/core/ports"
)

var pointerEscaper = strings.NewReplacer("~", "~0", "/", "~1")

var known = []struct {
	err     error
	details Details
}{
	{context.DeadlineExceeded, Details{
		Type:   "/problems/request-timeout",
		Title:  "The request took too long.",
		Status: fiber.StatusServiceUnavailable,
	}},
	{params.ErrCursorMismatch, Details{
		Type:   "/problems/invalid-cursor",
		Title:  "The cursor is not valid for this request.",
		Status: fiber.StatusBadRequest,
	}},
	{ports.ErrNotFound, Details{
		Type:   "/problems/not-found",
		Title:  "The resource was not found.",
		Status: fiber.StatusNotFound,
	}},
}

type Logger interface {
	Error(ctx context.Context, msg string, args ...any)
}

type Details struct {
	Type      string       `json:"type"`
	Title     string       `json:"title"`
	Status    int          `json:"status"`
	RequestID string       `json:"requestId"`
	Errors    []FieldError `json:"errors,omitempty"`
}

type FieldError struct {
	Pointer   string `json:"pointer,omitempty"`
	Parameter string `json:"parameter,omitempty"`
	Code      string `json:"code"`
}

func NewErrorHandler(logger Logger) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		body, failed := describe(err)
		body.RequestID = requestid.FromContext(c)
		if failed {
			logger.Error(c.Context(), "Request failed",
				"requestId", body.RequestID,
				"method", c.Method(),
				"path", c.Path(),
				"error", err.Error(),
			)
		}

		return c.Status(body.Status).JSON(body, "application/problem+json")
	}
}

func describe(err error) (Details, bool) {
	var validationErrors validation.Errors
	if errors.As(err, &validationErrors) {
		fieldErrors := make([]FieldError, 0, len(validationErrors))
		for _, e := range validationErrors {
			fieldErrors = append(fieldErrors, FieldError{
				Pointer: pointer(e.Path),
				Code:    e.Code,
			})
		}

		return validationProblem(fieldErrors), false
	}

	var paramErrors params.Errors
	if errors.As(err, &paramErrors) {
		fieldErrors := make([]FieldError, 0, len(paramErrors))
		for _, e := range paramErrors {
			fieldErrors = append(fieldErrors, FieldError{
				Parameter: e.Parameter,
				Code:      e.Code,
			})
		}

		return Details{
			Type:   "/problems/invalid-parameters",
			Title:  "The request parameters are not valid.",
			Status: fiber.StatusBadRequest,
			Errors: fieldErrors,
		}, false
	}

	var bindErr *fiber.BindError
	if errors.As(err, &bindErr) {
		var semanticErr *json.SemanticError
		if errors.As(bindErr.Err, &semanticErr) {
			code := "invalid"
			if errors.Is(semanticErr, json.ErrUnknownName) {
				code = "unknown"
			}

			return validationProblem([]FieldError{{
				Pointer: "#" + string(semanticErr.JSONPointer),
				Code:    code,
			}}), false
		}

		return Details{
			Type:   "/problems/malformed-body",
			Title:  "The request body is not valid JSON.",
			Status: fiber.StatusBadRequest,
		}, false
	}

	for _, k := range known {
		if errors.Is(err, k.err) {
			return k.details, k.details.Status >= fiber.StatusInternalServerError
		}
	}

	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		if fiberErr.Code == fiber.StatusInternalServerError {
			return Details{
				Type:   "/problems/internal-error",
				Title:  "Something went wrong.",
				Status: fiber.StatusInternalServerError,
			}, false
		}

		return Details{
			Type:   "about:blank",
			Title:  utils.StatusMessage(fiberErr.Code),
			Status: fiberErr.Code,
		}, false
	}

	return Details{
		Type:   "/problems/internal-error",
		Title:  "Something went wrong.",
		Status: fiber.StatusInternalServerError,
	}, true
}

func validationProblem(fieldErrors []FieldError) Details {
	return Details{
		Type:   "/problems/validation-error",
		Title:  "Your request is not valid.",
		Status: fiber.StatusUnprocessableEntity,
		Errors: fieldErrors,
	}
}

func pointer(path []string) string {
	tokens := make([]string, 0, len(path))
	for _, token := range path {
		tokens = append(tokens, pointerEscaper.Replace(token))
	}

	return "#/" + strings.Join(tokens, "/")
}
