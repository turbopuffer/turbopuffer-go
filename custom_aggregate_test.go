package turbopuffer

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/turbopuffer/turbopuffer-go/v2/option"
)

func TestAggregateExpressionsRequestBody(t *testing.T) {
	var body []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"aggregation_groups": [], "billing": {"billable_logical_bytes_queried": 0, "billable_logical_bytes_returned": 0}, "performance": {"approx_namespace_size": 0, "cache_hit_ratio": 0, "cache_temperature": "hot", "exhaustive_search_count": 0, "query_execution_ms": 0, "server_total_ms": 0}}`))
	}))
	defer server.Close()

	client := NewClient(
		option.WithAPIKey("tpuf_test"),
		option.WithBaseURL(server.URL),
		option.WithMaxRetries(0),
	)
	ns := client.Namespace("ns")
	_, err := ns.Query(context.Background(), NamespaceQueryParams{
		AggregateBy: map[string]AggregateBy{
			"count":      NewAggregateByCount(),
			"total":      NewAggregateBySum("price"),
			"total_expr": NewAggregateBySumExpr(NewAggregateExprAttr("price")),
			"avg_duration_ms": NewAggregateByAvgExpr(NewAggregateExprSub(
				NewAggregateExprAttr("finished_at"),
				NewAggregateExprAttr("created_at"),
			)),
			"p99": NewAggregateByApproxPercentileExpr(NewAggregateExprMul(
				NewAggregateExprAttr("price"),
				NewAggregateExprOperandLiteral(100),
			), 0.99),
			"bonus": NewAggregateBySumExpr(NewAggregateExprAdd(
				NewAggregateExprAttr("quantity"),
				NewAggregateExprCast(NumericTypeInt, NewAggregateExprAttr("bonus")),
			)),
		},
		GroupBy: []GroupBy{
			NewGroupByAttr("region"),
			NewGroupByExpr("hour", NewAggregateExprDateTrunc(DateUnitHour, NewAggregateExprAttr("created_at"))),
			NewGroupByExpr("tag", NewGroupByFunctionForEachUnique("tags")),
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	var got, want any
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("request body is not JSON: %v: %s", err, body)
	}
	_ = json.Unmarshal([]byte(`{
		"aggregate_by": {
			"count": ["Count"],
			"total": ["Sum", "price"],
			"total_expr": ["Sum", "price"],
			"avg_duration_ms": ["Avg", ["Sub", "finished_at", "created_at"]],
			"p99": ["ApproxPercentile", ["Mul", "price", 100], 0.99],
			"bonus": ["Sum", ["Add", "quantity", ["Cast", "int", "bonus"]]]
		},
		"group_by": ["region", {"hour": ["DateTrunc", "hour", "created_at"]}, {"tag": ["ForEachUnique", "tags"]}]
	}`), &want)
	gotJSON, _ := json.Marshal(got)
	wantJSON, _ := json.Marshal(want)
	if string(gotJSON) != string(wantJSON) {
		t.Fatalf("request body:\n got  %s\n want %s", gotJSON, wantJSON)
	}
}
