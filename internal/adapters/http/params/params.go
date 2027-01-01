package params

import (
	"encoding/base64"
	"encoding/json/v2"
	"errors"
	"reflect"
	"slices"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/validation"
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

func (e Errors) Add(parameter, code string) Errors {
	if slices.ContainsFunc(e, func(paramErr Error) bool { return paramErr.Parameter == parameter }) {
		return e
	}

	return append(e, Error{Parameter: parameter, Code: code})
}

func (e Errors) Err() error {
	if len(e) == 0 {
		return nil
	}

	return sorted(e)
}

func Bind(c fiber.Ctx, path, query any) Errors {
	var errs Errors
	allowed := queryKeys(query)
	seen := map[string]bool{}
	for key, value := range c.RequestCtx().QueryArgs().All() {
		name := string(key)
		switch {
		case !slices.Contains(allowed, name):
			errs = errs.Add(name, "unknown")
		case seen[name] || len(value) == 0:
			errs = errs.Add(name, "invalid")
		}
		seen[name] = true
	}

	if path != nil {
		errs = addBindError(errs, c.Bind().WithoutAutoHandling().URI(path))
	}
	if query != nil {
		errs = addBindError(errs, c.Bind().WithoutAutoHandling().Query(query))
	}

	if len(errs) == 0 {
		return nil
	}

	return sorted(errs)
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

func queryKeys(query any) []string {
	if query == nil {
		return nil
	}

	t := reflect.TypeOf(query)
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil
	}

	keys := make([]string, 0, t.NumField())
	for field := range t.Fields() {
		name, _, _ := strings.Cut(field.Tag.Get("query"), ",")
		if name != "" && name != "-" {
			keys = append(keys, name)
		}
	}

	return keys
}

func addBindError(errs Errors, err error) Errors {
	if err == nil {
		return errs
	}

	var fieldErrs validation.Errors
	if errors.As(err, &fieldErrs) {
		for _, fieldErr := range fieldErrs {
			errs = errs.Add(strings.Join(fieldErr.Path, "."), "invalid")
		}

		return errs
	}

	var bindErr *fiber.BindError
	if errors.As(err, &bindErr) && bindErr.Field != "" {
		return errs.Add(strings.Clone(bindErr.Field), "invalid")
	}
	if len(errs) > 0 {
		return errs
	}

	return errs.Add("", "invalid")
}

func sorted(errs Errors) Errors {
	return slices.SortedFunc(slices.Values(errs), func(a, b Error) int {
		return strings.Compare(a.Parameter, b.Parameter)
	})
}
