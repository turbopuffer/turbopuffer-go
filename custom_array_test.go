package turbopuffer_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/turbopuffer/turbopuffer-go/v2"
	"github.com/turbopuffer/turbopuffer-go/v2/packages/respjson"
)

func TestQueryArrayIntegers(t *testing.T) {
	// Copying a row into another write must not merge adjacent IDs or
	// round MaxUint64 past the range of the attribute.
	const ids = `[0,9007199254740991,9007199254740992,9007199254740993,18446744073709551615]`
	const signed = `[-9223372036854775808,-9007199254740993,-9007199254740991]`
	var response turbopuffer.NamespaceQueryResponse
	if err := json.Unmarshal([]byte(`{"rows":[{"related":`+ids+`,"offsets":`+signed+`}]}`), &response); err != nil {
		t.Fatal(err)
	}
	row := response.Rows[0]
	for key, want := range map[string]string{"related": ids, "offsets": signed} {
		got, err := json.Marshal(row[key])
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("%s: got %s, want %s", key, got, want)
		}
	}
}

func TestQueryArrayIntegerBoundary(t *testing.T) {
	// Marshaled output is the same for both types at exactly ±2^53, so check
	// the decoded types.
	const data = `{"rows":[{"ids":[9007199254740991,9007199254740992,-9007199254740991,-9007199254740992]}]}`
	var response turbopuffer.NamespaceQueryResponse
	if err := json.Unmarshal([]byte(data), &response); err != nil {
		t.Fatal(err)
	}
	want := []any{
		float64(9007199254740991), respjson.Number("9007199254740992"),
		float64(-9007199254740991), respjson.Number("-9007199254740992"),
	}
	if got := response.Rows[0]["ids"]; !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, want %#v", got, want)
	}
}

func TestMultiQueryArrayTypes(t *testing.T) {
	var response turbopuffer.NamespaceMultiQueryResponse
	const data = `{"results":[
		{"aggregations":{"distinct":[42,9007199254740993]}},
		{"rows":[{"id":42,"vector":[1,-2.5,1e17,9007199254740993],"empty":[],"tags":["a","b"]}]}
	]}`
	if err := json.Unmarshal([]byte(data), &response); err != nil {
		t.Fatal(err)
	}
	want := []any{float64(42), respjson.Number("9007199254740993")}
	if got := response.Results[0].Aggregations["distinct"]; !reflect.DeepEqual(got, want) {
		t.Errorf("distinct: got %#v, want %#v", got, want)
	}
	row := response.Results[1].Rows[0]
	if row["id"] != respjson.Number("42") || !reflect.DeepEqual(row["empty"], []any{}) ||
		!reflect.DeepEqual(row["tags"], []any{"a", "b"}) {
		t.Errorf("unexpected attribute types: %#v", row)
	}
	values := []any{float64(1), -2.5, 1e17, respjson.Number("9007199254740993")}
	if got := row["vector"]; !reflect.DeepEqual(got, values) {
		t.Errorf("vector: got %#v, want %#v", got, values)
	}
	vector, err := turbopuffer.DecodeVector(row["vector"], turbopuffer.VectorDtypeF32)
	if err != nil || !reflect.DeepEqual(vector, []float32{1, -2.5, 1e17, 9007199254740993}) {
		t.Errorf("DecodeVector: got %v, %v", vector, err)
	}
}
