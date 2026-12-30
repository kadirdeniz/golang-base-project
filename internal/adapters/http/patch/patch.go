package patch

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

type Field[T any] struct {
	Value T
	Set   bool
	Null  bool
}

func (f *Field[T]) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if dec.PeekKind() == jsontext.KindNull {
		if _, err := dec.ReadToken(); err != nil {
			return err
		}
		*f = Field[T]{Null: true}

		return nil
	}

	var value T
	if err := json.UnmarshalDecode(dec, &value); err != nil {
		return err
	}
	*f = Field[T]{Value: value, Set: true}

	return nil
}
