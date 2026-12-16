package turbopuffer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/turbopuffer/turbopuffer-go/v2/option"
	"github.com/turbopuffer/turbopuffer-go/v2/packages/param"
)

func TestBase64Vector(t *testing.T) {
	// Same as the Python and Rust SDKs.
	for _, tc := range []struct {
		vector []float32
		want   string
	}{
		{[]float32{0.5, -1.25, 3.0}, "AAAAPwAAoL8AAEBA"},
		{[]float32{1.0}, "AACAPw=="},
		{[]float32{1.0, 2.0}, "AACAPwAAAEA="},
		{[]float32{}, ""},
		{nil, ""},
	} {
		if got := Base64Vector(tc.vector); got != tc.want {
			t.Errorf("Base64Vector(%v) = %q, want %q", tc.vector, got, tc.want)
		}
	}
}

func TestDecodeVector(t *testing.T) {
	f16 := func(halves ...uint16) string {
		buf := make([]byte, 2*len(halves))
		for i, h := range halves {
			buf[2*i], buf[2*i+1] = byte(h), byte(h>>8)
		}
		return base64.StdEncoding.EncodeToString(buf)
	}
	i8 := base64.StdEncoding.EncodeToString([]byte{5, 0xf4, 100, 0x80})

	for _, tc := range []struct {
		name  string
		value any
		dtype VectorDtype
		want  []float32
	}{
		{"f32", "AAAAPwAAoL8AAEBA", VectorDtypeF32, []float32{0.5, -1.25, 3.0}},
		{"f32 padded", "AACAPw==", VectorDtypeF32, []float32{1.0}},
		{"f16", f16(0x3c00, 0xc000, 0x3800, 0x0000, 0x8000, 0x0001, 0x7bff), VectorDtypeF16,
			[]float32{1, -2, 0.5, 0, float32(math.Copysign(0, -1)), 1.0 / (1 << 24), 65504}},
		{"i8", i8, VectorDtypeI8, []float32{5, -12, 100, -128}},
		{"empty", "", VectorDtypeF32, []float32{}},
		{"numbers", []any{1.0, -2.5, json.Number("3"), 4}, VectorDtypeF16, []float32{1, -2.5, 3, 4}},
		{"float32s", []float32{1, 2}, VectorDtypeF32, []float32{1, 2}},
		{"float64s", []float64{1, 2}, VectorDtypeF32, []float32{1, 2}},
		{"nil", nil, VectorDtypeF32, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DecodeVector(tc.value, tc.dtype)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}

	t.Run("f16 infinity and NaN", func(t *testing.T) {
		got, err := DecodeVector(f16(0x7c00, 0xfc00, 0x7e00), VectorDtypeF16)
		if err != nil {
			t.Fatal(err)
		}
		if !math.IsInf(float64(got[0]), 1) || !math.IsInf(float64(got[1]), -1) || !math.IsNaN(float64(got[2])) {
			t.Errorf("got %v, want [+Inf -Inf NaN]", got)
		}
	})

	t.Run("round trips Base64Vector", func(t *testing.T) {
		vector := []float32{0.1, -3.75, 1e30, float32(math.Inf(-1))}
		got, err := DecodeVector(Base64Vector(vector), VectorDtypeF32)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, vector) {
			t.Errorf("got %v, want %v", got, vector)
		}
	})

	for _, tc := range []struct {
		name  string
		value any
		dtype VectorDtype
	}{
		{"bad base64", "not base64!", VectorDtypeF32},
		{"bad length", "AAA=", VectorDtypeF32},
		{"unknown dtype", "AACAPw==", VectorDtype("f64")},
		{"non-number", []any{1.0, "two"}, VectorDtypeF32},
		{"unsupported type", 42, VectorDtypeF32},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := DecodeVector(tc.value, tc.dtype); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

// marshalJSON marshals v and unmarshals it into a generic value, to compare
// the JSON that would be sent.
func marshalJSON(t *testing.T, v any) any {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func assertJSON(t *testing.T, got any, want string) {
	t.Helper()
	var wantValue any
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatal(err)
	}
	if gotValue := marshalJSON(t, got); !reflect.DeepEqual(gotValue, wantValue) {
		gotJSON, _ := json.Marshal(gotValue)
		t.Errorf("got  %s\nwant %s", gotJSON, want)
	}
}

func vectorSchema() map[string]AttributeSchemaParam {
	return map[string]AttributeSchemaParam{
		"image": {AttributeSchemaConfig: &AttributeSchemaConfigParam{
			Type: "[3]f16",
			Ann:  AttributeSchemaConfigAnnParam{DistanceMetric: DistanceMetricCosineDistance},
		}},
		"overridden": {AttributeSchemaConfig: &AttributeSchemaConfigParam{
			Type: "[2]f32",
			Ann:  param.Override[AttributeSchemaConfigAnnParam](true),
		}},
		"disabled": {AttributeSchemaConfig: &AttributeSchemaConfigParam{
			Type: "[2]f32",
			Ann:  param.Override[AttributeSchemaConfigAnnParam](false),
		}},
		"unindexed": {AttributeSchemaConfig: &AttributeSchemaConfigParam{Type: "[2]f32"}},
		"tags": {AttributeSchemaConfig: &AttributeSchemaConfigParam{
			Type: "[][2]f32",
			Ann:  param.Override[AttributeSchemaConfigAnnParam](true),
		}},
	}
}

func TestBeforeSendEncodesUpsertRows(t *testing.T) {
	params := NamespaceWriteParams{
		Schema: vectorSchema(),
		UpsertRows: []RowParam{
			{
				"id":         1,
				"vector":     []float32{1, 2},
				"image":      []any{5.0, -12.0, 100.0},
				"overridden": []float64{1, 2},
				"disabled":   []float32{1, 2},
				"unindexed":  []float32{1, 2},
				"tags":       []any{[]float32{1, 2}},
				"title":      "Overnight oats",
				"scores":     []float32{1, 2},
			},
			{"id": 2, "vector": []float32{}, "image": nil},
			{"id": 3, "vector": "AACAPwAAAEA="},
			{"id": 4, "vector": VectorParam{FloatArray: []float32{1, 2}}},
			{"id": 5, "vector": VectorParam{String: param.NewOpt("AACAPwAAAEA=")}},
		},
	}
	assertJSON(t, params.beforeSend().UpsertRows, `[
		{
			"id": 1,
			"vector": "AACAPwAAAEA=",
			"image": "AACgQAAAQMEAAMhC",
			"overridden": "AACAPwAAAEA=",
			"disabled": [1, 2],
			"unindexed": [1, 2],
			"tags": [[1, 2]],
			"title": "Overnight oats",
			"scores": [1, 2]
		},
		{"id": 2, "vector": [], "image": null},
		{"id": 3, "vector": "AACAPwAAAEA="},
		{"id": 4, "vector": "AACAPwAAAEA="},
		{"id": 5, "vector": "AACAPwAAAEA="}
	]`)
}

func TestBeforeSendEncodesUpsertColumns(t *testing.T) {
	params := NamespaceWriteParams{
		Schema: vectorSchema(),
		UpsertColumns: ColumnsParam{
			"id":     {1, 2},
			"vector": {[]float32{1, 2}, []float64{3, 4}},
			"image":  {[]any{1.0, 2.0}, nil},
			"views":  {1, 2},
		},
	}
	assertJSON(t, params.beforeSend().UpsertColumns, `{
		"id": [1, 2],
		"vector": ["AACAPwAAAEA=", "AABAQAAAgEA="],
		"image": ["AACAPwAAAEA=", null],
		"views": [1, 2]
	}`)

	// A single flat vector column for every document is left as numbers.
	params = NamespaceWriteParams{
		UpsertColumns: ColumnsParam{"id": {1, 2}, "vector": {1.0, 2.0, 3.0, 4.0}},
	}
	assertJSON(t, params.beforeSend().UpsertColumns, `{"id": [1, 2], "vector": [1, 2, 3, 4]}`)
}

func TestBeforeSendLeavesPatchesAlone(t *testing.T) {
	// The API rejects vectors in patches whatever their encoding, so they're
	// sent as they are.
	params := NamespaceWriteParams{
		PatchRows:    []RowParam{{"id": 1, "vector": []float32{1, 2}}},
		PatchColumns: ColumnsParam{"id": {1}, "vector": {[]float32{1, 2}}},
	}
	got := params.beforeSend()
	assertJSON(t, got.PatchRows, `[{"id": 1, "vector": [1, 2]}]`)
	assertJSON(t, got.PatchColumns, `{"id": [1], "vector": [[1, 2]]}`)
}

func TestBeforeSendDoesNotMutateParams(t *testing.T) {
	vector := []float32{1, 2}
	column := []any{[]float32{1, 2}}
	rows := []RowParam{{"id": 1, "vector": vector}, {"id": 2, "title": "unchanged"}}
	columns := ColumnsParam{"id": {1}, "vector": column}
	params := NamespaceWriteParams{UpsertRows: rows, UpsertColumns: columns}

	got := params.beforeSend()

	if _, ok := rows[0]["vector"].([]float32); !ok {
		t.Errorf("caller's row changed: %v", rows[0])
	}
	if _, ok := columns["vector"][0].([]float32); !ok {
		t.Errorf("caller's columns changed: %v", columns)
	}
	if _, ok := column[0].([]float32); !ok {
		t.Errorf("caller's column changed: %v", column)
	}
	if _, ok := params.UpsertRows[0]["vector"].([]float32); !ok {
		t.Errorf("caller's params changed: %v", params.UpsertRows)
	}
	if got.UpsertRows[0]["vector"] != "AACAPwAAAEA=" || got.UpsertColumns["vector"][0] != "AACAPwAAAEA=" {
		t.Errorf("vectors not encoded: %v %v", got.UpsertRows, got.UpsertColumns)
	}

	// Writes without vectors to encode reuse the caller's rows and columns.
	unchanged := NamespaceWriteParams{
		UpsertRows:    []RowParam{{"id": 1, "vector": "AACAPw=="}},
		UpsertColumns: ColumnsParam{"id": {1}},
	}
	got = unchanged.beforeSend()
	if &got.UpsertRows[0] != &unchanged.UpsertRows[0] {
		t.Error("rows were copied although nothing changed")
	}
	if reflect.ValueOf(got.UpsertColumns).Pointer() != reflect.ValueOf(unchanged.UpsertColumns).Pointer() {
		t.Error("columns were copied although nothing changed")
	}
}

func TestBeforeSendIsIdempotent(t *testing.T) {
	params := NamespaceWriteParams{
		Schema:        vectorSchema(),
		UpsertRows:    []RowParam{{"id": 1, "vector": []float32{1, 2}, "image": []float32{1, 2, 3}}},
		UpsertColumns: ColumnsParam{"id": {1}, "vector": {[]float32{1, 2}}},
	}
	once := params.beforeSend()
	twice := once.beforeSend()
	if !reflect.DeepEqual(marshalJSON(t, once), marshalJSON(t, twice)) {
		t.Errorf("encoding twice changed the params:\n%v\n%v", marshalJSON(t, once), marshalJSON(t, twice))
	}
}

// TestWriteSendsBase64Vectors checks that writes go through beforeSend, which
// generated code calls once stlc generates the hook into namespace.go. It's
// skipped until then.
func TestWriteSendsBase64Vectors(t *testing.T) {
	src, err := os.ReadFile("namespace.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "beforeSend()") {
		t.Skip("namespace.go doesn't call the beforeSend hook yet; it arrives when the SDK is regenerated")
	}

	var body []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v2/namespaces/ns" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		body, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"billing": {"billable_logical_bytes_written": 0}, "message": "OK", "rows_affected": 1, "status": "OK"}`))
	}))
	defer server.Close()

	client := NewClient(
		option.WithAPIKey("tpuf_test"),
		option.WithBaseURL(server.URL),
		option.WithMaxRetries(0),
	)
	rows := []RowParam{{"id": 1, "vector": []float32{1, 2}}}
	ns := client.Namespace("ns")
	_, err = ns.Write(context.Background(), NamespaceWriteParams{
		UpsertRows: rows,
		PatchRows:  []RowParam{{"id": 2, "vector": []float32{1, 2}}},
	})
	if err != nil {
		t.Fatal(err)
	}

	var got any
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("%v: %s", err, body)
	}
	assertJSON(t, got, `{
		"upsert_rows": [{"id": 1, "vector": "AACAPwAAAEA="}],
		"patch_rows": [{"id": 2, "vector": [1, 2]}]
	}`)
	if _, ok := rows[0]["vector"].([]float32); !ok {
		t.Errorf("caller's rows changed: %v", rows)
	}
}
