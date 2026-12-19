package turbopuffer

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"strings"

	"github.com/turbopuffer/turbopuffer-go/v2/packages/param"
	"github.com/turbopuffer/turbopuffer-go/v2/packages/respjson"
)

// Writes send vectors as base64 strings of their elements as little-endian
// float32s instead of as JSON arrays of numbers. That's about half the size,
// and much faster to encode and for the API to parse. The API takes this
// encoding for every vector type, including f16 and i8 ones.

// Base64Vector encodes a vector the way the API takes vectors in writes: as
// standard, padded base64 of its elements as little-endian float32s. Writes
// encode vectors this way automatically, so this is only needed to encode a
// vector ahead of time.
func Base64Vector(v []float32) string {
	buf := make([]byte, 4*len(v))
	for i, f := range v {
		binary.LittleEndian.PutUint32(buf[4*i:], math.Float32bits(f))
	}
	return base64.StdEncoding.EncodeToString(buf)
}

// VectorDtype is the type of a vector's elements, used to decode vectors that
// queries return with [DecodeVector].
type VectorDtype string

const (
	VectorDtypeF32 VectorDtype = "f32"
	VectorDtypeF16 VectorDtype = "f16"
	VectorDtypeI8  VectorDtype = "i8"
)

// DecodeVector decodes a vector that a query returned, like a row's "vector"
// attribute, into float32s.
//
// Queries return vectors as arrays of numbers, which decode as []any, unless
// the query sets `vector_encoding` to [VectorEncodingBase64]. Then they're
// base64 strings of the vector's elements in its own type, dtype: 4-byte
// little-endian floats for f32, 2-byte little-endian half floats for f16, or
// signed bytes for i8. dtype is ignored for arrays of numbers. A nil vector
// decodes as nil.
func DecodeVector(v any, dtype VectorDtype) ([]float32, error) {
	switch v := v.(type) {
	case nil:
		return nil, nil
	case string:
		return decodeBase64Vector(v, dtype)
	case []float32:
		return v, nil
	case []float64:
		return float64sToFloat32s(v), nil
	case []any:
		out := make([]float32, len(v))
		for i, element := range v {
			f, ok := toFloat32(element)
			if !ok {
				return nil, fmt.Errorf("turbopuffer: vector element %d is %T, not a number", i, element)
			}
			out[i] = f
		}
		return out, nil
	case Vector:
		var raw any
		if err := json.Unmarshal([]byte(v.RawJSON()), &raw); err != nil {
			return nil, fmt.Errorf("turbopuffer: decoding vector: %w", err)
		}
		return DecodeVector(raw, dtype)
	default:
		return nil, fmt.Errorf("turbopuffer: can't decode a vector from %T", v)
	}
}

func decodeBase64Vector(s string, dtype VectorDtype) ([]float32, error) {
	data, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("turbopuffer: decoding base64 vector: %w", err)
	}
	var size int
	switch dtype {
	case VectorDtypeF32:
		size = 4
	case VectorDtypeF16:
		size = 2
	case VectorDtypeI8:
		size = 1
	default:
		return nil, fmt.Errorf("turbopuffer: unknown vector dtype %q", dtype)
	}
	if len(data)%size != 0 {
		return nil, fmt.Errorf("turbopuffer: base64 %s vector has %d bytes, not a multiple of %d", dtype, len(data), size)
	}
	out := make([]float32, len(data)/size)
	for i := range out {
		switch dtype {
		case VectorDtypeF32:
			out[i] = math.Float32frombits(binary.LittleEndian.Uint32(data[4*i:]))
		case VectorDtypeF16:
			out[i] = float16ToFloat32(binary.LittleEndian.Uint16(data[2*i:]))
		case VectorDtypeI8:
			out[i] = float32(int8(data[i]))
		}
	}
	return out, nil
}

// float16ToFloat32 converts an IEEE 754 half-precision float to a float32.
func float16ToFloat32(h uint16) float32 {
	sign := uint32(h>>15) << 31
	exp := uint32(h>>10) & 0x1f
	mant := uint32(h) & 0x3ff
	switch {
	case exp == 0x1f: // Infinity or NaN.
		return math.Float32frombits(sign | 0xff<<23 | mant<<13)
	case exp != 0: // Normal.
		return math.Float32frombits(sign | (exp+127-15)<<23 | mant<<13)
	case mant == 0: // Zero.
		return math.Float32frombits(sign)
	default: // Subnormal: mant × 2^-24.
		f := float32(mant) / (1 << 24)
		if sign != 0 {
			f = -f
		}
		return f
	}
}

// beforeSend encodes the vectors that a write upserts as base64. It's called
// by [NamespaceService.Write] before the request is sent.
//
// It encodes the "vector" attribute, and any other attribute that the write's
// schema gives an ANN index, except vector arrays ([] types), which don't take
// base64. Patches aren't encoded, since the API rejects vectors in patches
// whatever their encoding. Values that aren't arrays of numbers, like strings
// that are already encoded and nil, are left alone, as are empty vectors and a
// "vector" column that's one flat array of numbers for every document.
//
// It never changes the caller's params: rows, columns and slices that it
// changes are copied.
func (r NamespaceWriteParams) beforeSend() NamespaceWriteParams {
	if len(r.UpsertRows) == 0 && len(r.UpsertColumns) == 0 {
		return r
	}
	attributes := vectorAttributes(r.Schema)
	r.UpsertRows = encodeRowVectors(r.UpsertRows, attributes)
	r.UpsertColumns = encodeColumnVectors(r.UpsertColumns, attributes)
	return r
}

// vectorAttributes returns the names of the attributes whose vectors are
// encoded as base64: "vector", and any other attribute with an ANN index that
// isn't a vector array.
func vectorAttributes(schema map[string]AttributeSchemaParam) map[string]bool {
	attributes := map[string]bool{"vector": true}
	for name, s := range schema {
		config := s.AttributeSchemaConfig
		if config == nil || strings.HasPrefix(config.Type, "[]") || !annEnabled(config.Ann) {
			continue
		}
		attributes[name] = true
	}
	return attributes
}

// annEnabled reports whether an attribute's ann setting enables an ANN index:
// it's set, and isn't false or null.
func annEnabled(ann AttributeSchemaConfigAnnParam) bool {
	if param.IsOmitted(ann) || param.IsNull(ann) {
		return false
	}
	if override, ok := ann.Overrides(); ok {
		data, err := json.Marshal(override)
		if err != nil {
			return false
		}
		data = bytes.TrimSpace(data)
		return !bytes.Equal(data, []byte("false")) && !bytes.Equal(data, []byte("null"))
	}
	return true
}

// encodeRowVectors returns rows with their vectors encoded, copying rows only
// if any vector changes.
func encodeRowVectors(rows []RowParam, attributes map[string]bool) []RowParam {
	var out []RowParam
	for i, row := range rows {
		var encodedRow RowParam
		for name, value := range row {
			if !attributes[name] {
				continue
			}
			encoded, ok := encodeVector(value)
			if !ok {
				continue
			}
			if encodedRow == nil {
				encodedRow = maps.Clone(row)
			}
			encodedRow[name] = encoded
		}
		if encodedRow == nil {
			continue
		}
		if out == nil {
			out = make([]RowParam, len(rows))
			copy(out, rows)
		}
		out[i] = encodedRow
	}
	if out == nil {
		return rows
	}
	return out
}

// encodeColumnVectors returns columns with their vectors encoded, copying
// columns only if any vector changes.
func encodeColumnVectors(columns ColumnsParam, attributes map[string]bool) ColumnsParam {
	var out ColumnsParam
	for name, values := range columns {
		if !attributes[name] {
			continue
		}
		var encodedValues []any
		for i, value := range values {
			// A flat "vector" column has numbers here, which are left alone.
			encoded, ok := encodeVector(value)
			if !ok {
				continue
			}
			if encodedValues == nil {
				encodedValues = make([]any, len(values))
				copy(encodedValues, values)
			}
			encodedValues[i] = encoded
		}
		if encodedValues == nil {
			continue
		}
		if out == nil {
			out = maps.Clone(columns)
		}
		out[name] = encodedValues
	}
	if out == nil {
		return columns
	}
	return out
}

// encodeVector encodes a value that's a non-empty array of numbers as base64,
// and reports whether it did.
func encodeVector(value any) (string, bool) {
	switch v := value.(type) {
	case []float32:
		if len(v) > 0 {
			return Base64Vector(v), true
		}
	case []float64:
		if len(v) > 0 {
			return Base64Vector(float64sToFloat32s(v)), true
		}
	case []any:
		if len(v) == 0 {
			return "", false
		}
		elements := make([]float32, len(v))
		for i, element := range v {
			f, ok := toFloat32(element)
			if !ok {
				return "", false
			}
			elements[i] = f
		}
		return Base64Vector(elements), true
	case VectorParam:
		if _, overridden := v.Overrides(); !overridden && len(v.FloatArray) > 0 {
			return Base64Vector(v.FloatArray), true
		}
	}
	return "", false
}

func float64sToFloat32s(v []float64) []float32 {
	out := make([]float32, len(v))
	for i, f := range v {
		out[i] = float32(f)
	}
	return out
}

func toFloat32(v any) (float32, bool) {
	switch v := v.(type) {
	case float64:
		return float32(v), true
	case float32:
		return v, true
	case int:
		return float32(v), true
	case int8:
		return float32(v), true
	case int16:
		return float32(v), true
	case int32:
		return float32(v), true
	case int64:
		return float32(v), true
	case uint8:
		return float32(v), true
	case uint16:
		return float32(v), true
	case uint32:
		return float32(v), true
	case uint64:
		return float32(v), true
	case json.Number:
		f, err := v.Float64()
		return float32(f), err == nil
	case respjson.Number:
		f, err := v.Float64()
		return float32(f), err == nil
	}
	return 0, false
}
