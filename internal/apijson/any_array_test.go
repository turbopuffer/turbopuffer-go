package apijson_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/turbopuffer/turbopuffer-go/v2/internal/apijson"
	"github.com/turbopuffer/turbopuffer-go/v2/packages/respjson"
)

func TestDecodeAnyArray(t *testing.T) {
	for name, tt := range map[string]struct {
		data string
		want []any
	}{
		"empty":         {`[]`, []any{}},
		"small numbers": {`[1, -2.5, 9007199254740991, -9007199254740991]`, []any{1.0, -2.5, 9007199254740991.0, -9007199254740991.0}},
		"large integers": {`[9007199254740992, 9007199254740993, -9007199254740992, 18446744073709551615]`, []any{
			respjson.Number("9007199254740992"), respjson.Number("9007199254740993"),
			respjson.Number("-9007199254740992"), respjson.Number("18446744073709551615"),
		}},
		"large floats": {`[1e17, 100000000000000000.0]`, []any{1e17, 1e17}},
		"other types":  {`["a,b", "9007199254740993", true, null, {"a": 1}, [2]]`, []any{"a,b", "9007199254740993", true, nil, map[string]any{"a": 1.0}, []any{2.0}}},
	} {
		t.Run(name, func(t *testing.T) {
			var got map[string]any
			if err := apijson.Unmarshal([]byte(`{"items":`+tt.data+`}`), &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got["items"], tt.want) {
				t.Errorf("got %#v, want %#v", got["items"], tt.want)
			}
		})
	}
}

func TestDecodeAnyArrayRoundTrip(t *testing.T) {
	const data = `{"items":[0,9007199254740992,9007199254740993,18446744073709551615,-9223372036854775808]}`
	var got map[string]any
	if err := apijson.Unmarshal([]byte(data), &got); err != nil {
		t.Fatal(err)
	}
	if out, err := json.Marshal(got); err != nil || string(out) != data {
		t.Errorf("got %s, %v, want %s", out, err, data)
	}
}
