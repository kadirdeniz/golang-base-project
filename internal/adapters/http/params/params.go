package params

import (
	"encoding/base64"
	"encoding/json/v2"
	"errors"
	"slices"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

var ErrCursorMismatch = errors.New("cursor does not match the request")

type Error struct {
	Parameter string
	Code      string
}

type Errors []Error

func (e Errors) Error() string {
	parameters := make([]string, 0, len(e))
	for _, paramErr := range e {
		parameters = append(parameters, paramErr.Parameter+": "+paramErr.Code)
	}

	return "invalid parameters: " + strings.Join(parameters, ", ")
}

type Values struct {
	c      fiber.Ctx
	query  map[string][]string
	errors map[string]string
}

func Read(c fiber.Ctx, allowed ...string) *Values {
	v := &Values{c: c, query: map[string][]string{}, errors: map[string]string{}}
	for key, value := range c.RequestCtx().QueryArgs().All() {
		name := string(key)
		if !slices.Contains(allowed, name) {
			v.record(name, "unknown")
			continue
		}

		v.query[name] = append(v.query[name], string(value))
	}

	for name, values := range v.query {
		if len(values) > 1 {
			v.Invalid(name)
		}
	}

	return v
}

func (v *Values) Get(name string) (string, bool) {
	values := v.query[name]
	if len(values) != 1 {
		return "", false
	}

	if values[0] == "" {
		v.Invalid(name)
		return "", false
	}

	return values[0], true
}

func (v *Values) Invalid(name string) {
	v.record(name, "invalid")
}

func (v *Values) PathUUID(name string) string {
	value := v.c.Params(name)
	id, err := uuid.Parse(value)
	if err != nil || !strings.EqualFold(id.String(), value) {
		v.Invalid(name)
		return ""
	}

	return id.String()
}

func (v *Values) Err() error {
	if len(v.errors) == 0 {
		return nil
	}

	errs := make(Errors, 0, len(v.errors))
	for name, code := range v.errors {
		errs = append(errs, Error{Parameter: name, Code: code})
	}
	slices.SortFunc(errs, func(a, b Error) int {
		return strings.Compare(a.Parameter, b.Parameter)
	})

	return errs
}

func (v *Values) record(name, code string) {
	if _, ok := v.errors[name]; !ok {
		v.errors[name] = code
	}
}

func EncodeCursor(payload any) (string, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(data), nil
}

func DecodeCursor(s string, payload any) error {
	data, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, payload, json.RejectUnknownMembers(true))
}
