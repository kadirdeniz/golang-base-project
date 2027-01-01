package validation

import (
	"cmp"
	"errors"
	"reflect"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"
	"github.com/go-playground/validator/v10/non-standard/validators"
)

var codes = map[string]string{
	"required": "required",
	"notblank": "required",
	"max":      "too_long",
}

var pathReplacer = strings.NewReplacer("[", ".", "]", "")

type FieldError struct {
	Path      []string
	Code      string
	Parameter bool
}

type Errors []FieldError

func (e Errors) Error() string {
	fields := make([]string, 0, len(e))
	for _, fieldErr := range e {
		fields = append(fields, strings.Join(fieldErr.Path, ".")+": "+fieldErr.Code)
	}

	return "validation failed: " + strings.Join(fields, ", ")
}

type Validator struct {
	validate *validator.Validate
}

func New() *Validator {
	validate := validator.New(validator.WithRequiredStructEnabled())
	validate.RegisterTagNameFunc(fieldName)
	if err := validate.RegisterValidation("notblank", validators.NotBlank); err != nil {
		panic(err)
	}
	if err := validate.RegisterValidation("nocontrol", noControl); err != nil {
		panic(err)
	}

	return &Validator{validate: validate}
}

func (v *Validator) Validate(out any) error {
	err := v.validate.Struct(out)

	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return err
	}

	outType := reflect.Indirect(reflect.ValueOf(out)).Type()
	fieldErrors := make(Errors, 0, len(validationErrors))
	for _, e := range validationErrors {
		field, _ := outType.FieldByName(e.StructField())
		fieldErrors = append(fieldErrors, FieldError{
			Path:      path(e.Namespace()),
			Code:      code(e.Tag()),
			Parameter: field.Tag.Get("query") != "",
		})
	}

	return fieldErrors
}

func noControl(fl validator.FieldLevel) bool {
	return !strings.ContainsFunc(fl.Field().String(), unicode.IsControl)
}

func fieldName(field reflect.StructField) string {
	name, _, _ := strings.Cut(cmp.Or(field.Tag.Get("json"), field.Tag.Get("query")), ",")
	if name == "-" {
		return ""
	}

	return name
}

func code(tag string) string {
	if c, ok := codes[tag]; ok {
		return c
	}

	return "invalid"
}

func path(namespace string) []string {
	_, fields, _ := strings.Cut(namespace, ".")

	return strings.Split(pathReplacer.Replace(fields), ".")
}
