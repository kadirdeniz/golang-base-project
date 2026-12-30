package patch_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/patch"
)

type person struct {
	Given string `json:"given"`
}

func decode(data string, out any) error {
	return json.Unmarshal([]byte(data), out, json.RejectUnknownMembers(true))
}

func TestField(t *testing.T) {
	t.Parallel()

	t.Run("tells an absent member, null and a value apart", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name string
			body string
			want patch.Field[string]
		}{
			{name: "absent", body: `{}`, want: patch.Field[string]{}},
			{name: "null", body: `{"member":null}`, want: patch.Field[string]{Null: true}},
			{name: "a value", body: `{"member":"Buy milk"}`, want: patch.Field[string]{Value: "Buy milk", Set: true}},
			{name: "the zero value", body: `{"member":""}`, want: patch.Field[string]{Set: true}},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				var req struct {
					Member patch.Field[string] `json:"member"`
				}
				require.NoError(t, decode(tt.body, &req))
				require.Equal(t, tt.want, req.Member)
			})
		}
	})

	t.Run("reports a value of the wrong type at the member's pointer", func(t *testing.T) {
		t.Parallel()

		var req struct {
			Member patch.Field[bool] `json:"member"`
		}
		err := decode(`{"member":"true"}`, &req)

		var semanticErr *json.SemanticError
		require.ErrorAs(t, err, &semanticErr)
		require.Equal(t, jsontext.Pointer("/member"), semanticErr.JSONPointer)
		require.NotErrorIs(t, err, json.ErrUnknownName)
	})

	t.Run("reports malformed JSON as a syntax error", func(t *testing.T) {
		t.Parallel()

		var req struct {
			Member patch.Field[string] `json:"member"`
		}
		err := decode(`{"member":nul}`, &req)

		var syntacticErr *jsontext.SyntacticError
		require.ErrorAs(t, err, &syntacticErr)
		var semanticErr *json.SemanticError
		require.NotErrorAs(t, err, &semanticErr)
	})

	t.Run("decodes the value with the decoder's options", func(t *testing.T) {
		t.Parallel()

		var req struct {
			Member patch.Field[person] `json:"member"`
		}
		err := decode(`{"member":{"given":"Ada","family":"Lovelace"}}`, &req)

		var semanticErr *json.SemanticError
		require.ErrorAs(t, err, &semanticErr)
		require.ErrorIs(t, err, json.ErrUnknownName)
		require.Equal(t, jsontext.Pointer("/member/family"), semanticErr.JSONPointer)
	})
}
