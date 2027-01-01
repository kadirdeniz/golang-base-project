package validation_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/validation"
)

type body struct {
	Title string `json:"title" validate:"max=1"`
}

type query struct {
	Limit int `query:"limit" validate:"max=1"`
}

func TestValidator_Validate(t *testing.T) {
	t.Parallel()

	t.Run("names a field by its tag and marks a query field as a parameter", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name string
			in   any
			want validation.Errors
		}{
			{name: "json", in: &body{Title: "ab"}, want: validation.Errors{{Path: []string{"title"}, Code: "too_long"}}},
			{name: "query", in: &query{Limit: 2}, want: validation.Errors{{Path: []string{"limit"}, Code: "too_long", Parameter: true}}},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				var errs validation.Errors
				require.ErrorAs(t, validation.New().Validate(tt.in), &errs)
				require.Equal(t, tt.want, errs)
			})
		}
	})
}
