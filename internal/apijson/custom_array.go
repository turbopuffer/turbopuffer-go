package apijson

import (
	"strings"

	"github.com/tidwall/gjson"
	"github.com/turbopuffer/turbopuffer-go/v2/packages/respjson"
)

// decodeAnyArray keeps integer literals outside float64's safe integer range
// exact. Calling Value on the whole array would lose the original digits.
// Preserve float64 for small integers, decimals and exponents as before.
// Only direct elements are handled: numbers inside nested arrays and objects
// still decode as float64.
func decodeAnyArray(node gjson.Result) []any {
	// Commas inside strings or nested values only make this an overestimate.
	items := make([]any, 0, strings.Count(node.Raw, ",")+1)
	node.ForEach(func(_, item gjson.Result) bool {
		if item.Type == gjson.Number && (item.Num >= 1<<53 || item.Num <= -1<<53) &&
			!strings.ContainsAny(item.Raw, ".eE") {
			items = append(items, respjson.Number(item.Raw))
		} else {
			items = append(items, item.Value())
		}
		return true
	})
	return items
}
