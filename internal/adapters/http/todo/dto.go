package todo

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/patch"
	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/validation"
	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
	coretodo "github.com/kadirdeniz/golang-base-project/internal/core/services/todo"
)

var errNullPatch = errors.New("a merge patch must be a JSON object")

type CreateRequest struct {
	Title string `json:"title" validate:"required,notblank,nocontrol,max=200"`
}

type UpdateRequest struct {
	Title     patch.Field[string] `json:"title" swaggertype:"string" maxLength:"200"`
	Completed patch.Field[bool]   `json:"completed" swaggertype:"boolean"`
}

type updateRequest UpdateRequest

type updateTitle struct {
	Title string `json:"title" validate:"required,notblank,nocontrol,max=200"`
}

type Response struct {
	ID        string    `json:"id" format:"uuid"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"createdAt" format:"date-time"`
	UpdatedAt time.Time `json:"updatedAt" format:"date-time"`
}

func (r *UpdateRequest) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if dec.PeekKind() == jsontext.KindNull {
		if _, err := dec.ReadToken(); err != nil {
			return err
		}

		return errNullPatch
	}

	return json.UnmarshalDecode(dec, (*updateRequest)(r))
}

func (r *UpdateRequest) toInput(validator fiber.StructValidator) (coretodo.UpdateInput, error) {
	var nulls validation.Errors
	if r.Title.Null {
		nulls = append(nulls, validation.FieldError{Path: []string{"title"}, Code: "required"})
	}
	if r.Completed.Null {
		nulls = append(nulls, validation.FieldError{Path: []string{"completed"}, Code: "required"})
	}
	if len(nulls) > 0 {
		return coretodo.UpdateInput{}, nulls
	}

	var input coretodo.UpdateInput
	if r.Title.Set {
		if err := validator.Validate(updateTitle{Title: r.Title.Value}); err != nil {
			return coretodo.UpdateInput{}, err
		}
		input.Title = &r.Title.Value
	}
	if r.Completed.Set {
		input.Completed = &r.Completed.Value
	}

	return input, nil
}

func toResponse(t entities.Todo) Response {
	return Response{
		ID:        t.ID,
		Title:     t.Title,
		Completed: t.Completed(),
		CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdatedAt,
	}
}
