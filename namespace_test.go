// Generated mock-server tests are disabled and only compile against the generated API.
//go:build ignore

// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package turbopuffer_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/turbopuffer/turbopuffer-go/v2"
	"github.com/turbopuffer/turbopuffer-go/v2/internal/testutil"
	"github.com/turbopuffer/turbopuffer-go/v2/option"
)

func TestNamespaceBranchFrom(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := turbopuffer.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("tpuf_A1..."),
	)
	_, err := client.Namespaces.BranchFrom(context.TODO(), turbopuffer.NamespaceBranchFromParams{
		Namespace:       turbopuffer.String("namespace"),
		SourceNamespace: "source_namespace",
	})
	if err != nil {
		var apierr *turbopuffer.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestNamespaceCopyFromWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := turbopuffer.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("tpuf_A1..."),
	)
	_, err := client.Namespaces.CopyFrom(context.TODO(), turbopuffer.NamespaceCopyFromParams{
		Namespace:       turbopuffer.String("namespace"),
		SourceNamespace: "source_namespace",
		DestEncryption: turbopuffer.EncryptionParam{
			CustomerManaged: &turbopuffer.EncryptionCustomerManagedParam{
				KeyName: "key_name",
				EncryptionContext: map[string]string{
					"foo": "string",
				},
			},
		},
		SourceAPIKey: turbopuffer.String("source_api_key"),
		SourceRegion: turbopuffer.String("source_region"),
	})
	if err != nil {
		var apierr *turbopuffer.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestNamespaceDeleteAll(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := turbopuffer.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("tpuf_A1..."),
	)
	_, err := client.Namespaces.DeleteAll(context.TODO(), turbopuffer.NamespaceDeleteAllParams{
		Namespace: turbopuffer.String("namespace"),
	})
	if err != nil {
		var apierr *turbopuffer.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestNamespaceExplainQueryWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := turbopuffer.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("tpuf_A1..."),
	)
	_, err := client.Namespaces.ExplainQuery(context.TODO(), turbopuffer.NamespaceExplainQueryParams{
		Namespace: turbopuffer.String("namespace"),
		AggregateBy: map[string]any{
			"foo": "bar",
		},
		ComputeAttributes: map[string]any{
			"foo": "bar",
		},
		Consistency: turbopuffer.NamespaceExplainQueryParamsConsistency{
			Strong: &turbopuffer.NamespaceExplainQueryParamsConsistencyStrong{},
		},
		DistanceMetric:    turbopuffer.DistanceMetricCosineDistance,
		ExcludeAttributes: []string{"string"},
		Filters:           map[string]any{},
		GroupBy:           []any{map[string]any{}},
		IncludeAttributes: turbopuffer.IncludeAttributesParam{
			Bool: turbopuffer.Bool(true),
		},
		Limit: turbopuffer.LimitParam{
			Total: 0,
			Per: turbopuffer.LimitPerParam{
				Attributes: []string{"string"},
				Limit:      0,
			},
		},
		Offset:         turbopuffer.Int(0),
		RankBy:         map[string]any{},
		TopK:           turbopuffer.Int(0),
		VectorEncoding: turbopuffer.VectorEncodingFloat,
	})
	if err != nil {
		var apierr *turbopuffer.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestNamespaceHintCacheWarm(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := turbopuffer.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("tpuf_A1..."),
	)
	_, err := client.Namespaces.HintCacheWarm(context.TODO(), turbopuffer.NamespaceHintCacheWarmParams{
		Namespace: turbopuffer.String("namespace"),
	})
	if err != nil {
		var apierr *turbopuffer.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestNamespaceMetadata(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := turbopuffer.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("tpuf_A1..."),
	)
	_, err := client.Namespaces.Metadata(context.TODO(), turbopuffer.NamespaceMetadataParams{
		Namespace: turbopuffer.String("namespace"),
	})
	if err != nil {
		var apierr *turbopuffer.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestNamespaceMultiQueryWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := turbopuffer.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("tpuf_A1..."),
	)
	_, err := client.Namespaces.MultiQuery(context.TODO(), turbopuffer.NamespaceMultiQueryParams{
		Namespace: turbopuffer.String("namespace"),
		Queries: []turbopuffer.NamespaceMultiQueryParamsQuery{{
			AggregateBy: map[string]any{
				"foo": "bar",
			},
			ComputeAttributes: map[string]any{
				"foo": "bar",
			},
			DistanceMetric:    turbopuffer.DistanceMetricCosineDistance,
			ExcludeAttributes: []string{"string"},
			Filters:           map[string]any{},
			GroupBy:           []any{map[string]any{}},
			IncludeAttributes: turbopuffer.IncludeAttributesParam{
				Bool: turbopuffer.Bool(true),
			},
			Limit: turbopuffer.LimitParam{
				Total: 0,
				Per: turbopuffer.LimitPerParam{
					Attributes: []string{"string"},
					Limit:      0,
				},
			},
			Offset: turbopuffer.Int(0),
			RankBy: map[string]any{},
			TopK:   turbopuffer.Int(0),
		}},
		Consistency: turbopuffer.NamespaceMultiQueryParamsConsistency{
			Strong: &turbopuffer.NamespaceMultiQueryParamsConsistencyStrong{},
		},
		Limit: turbopuffer.RerankLimitParam{
			Total: 0,
		},
		Offset:         turbopuffer.Int(0),
		RerankBy:       map[string]any{},
		VectorEncoding: turbopuffer.VectorEncodingFloat,
	})
	if err != nil {
		var apierr *turbopuffer.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestNamespaceOperation(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := turbopuffer.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("tpuf_A1..."),
	)
	_, err := client.Namespaces.Operation(
		context.TODO(),
		"token",
		turbopuffer.NamespaceOperationParams{
			Namespace: turbopuffer.String("namespace"),
		},
	)
	if err != nil {
		var apierr *turbopuffer.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestNamespaceOperationsWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := turbopuffer.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("tpuf_A1..."),
	)
	_, err := client.Namespaces.Operations(context.TODO(), turbopuffer.NamespaceOperationsParams{
		Namespace: turbopuffer.String("namespace"),
		Cursor:    turbopuffer.String("cursor"),
		PageSize:  turbopuffer.Int(1),
	})
	if err != nil {
		var apierr *turbopuffer.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestNamespacePollCopyFrom(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := turbopuffer.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("tpuf_A1..."),
	)
	_, err := client.Namespaces.PollCopyFrom(
		context.TODO(),
		"token",
		turbopuffer.NamespacePollCopyFromParams{
			Namespace: turbopuffer.String("namespace"),
		},
	)
	if err != nil {
		var apierr *turbopuffer.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestNamespaceQueryWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := turbopuffer.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("tpuf_A1..."),
	)
	_, err := client.Namespaces.Query(context.TODO(), turbopuffer.NamespaceQueryParams{
		Namespace: turbopuffer.String("namespace"),
		AggregateBy: map[string]any{
			"foo": "bar",
		},
		ComputeAttributes: map[string]any{
			"foo": "bar",
		},
		Consistency: turbopuffer.NamespaceQueryParamsConsistency{
			Strong: &turbopuffer.NamespaceQueryParamsConsistencyStrong{},
		},
		DistanceMetric:    turbopuffer.DistanceMetricCosineDistance,
		ExcludeAttributes: []string{"string"},
		Filters:           map[string]any{},
		GroupBy:           []any{map[string]any{}},
		IncludeAttributes: turbopuffer.IncludeAttributesParam{
			Bool: turbopuffer.Bool(true),
		},
		Limit: turbopuffer.LimitParam{
			Total: 0,
			Per: turbopuffer.LimitPerParam{
				Attributes: []string{"string"},
				Limit:      0,
			},
		},
		Offset: turbopuffer.Int(0),
		RankBy: map[string]any{},
		RerankBy: turbopuffer.RerankModelParams{
			Attribute: "attribute",
			Model:     "model",
			Query:     "query",
		},
		TopK:           turbopuffer.Int(0),
		VectorEncoding: turbopuffer.VectorEncodingFloat,
	})
	if err != nil {
		var apierr *turbopuffer.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestNamespaceRecallWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := turbopuffer.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("tpuf_A1..."),
	)
	_, err := client.Namespaces.Recall(context.TODO(), turbopuffer.NamespaceRecallParams{
		Namespace:          turbopuffer.String("namespace"),
		Filters:            map[string]any{},
		IncludeGroundTruth: turbopuffer.Bool(true),
		Num:                turbopuffer.Int(0),
		RankBy:             map[string]any{},
		TopK:               turbopuffer.Int(0),
	})
	if err != nil {
		var apierr *turbopuffer.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestNamespaceSchema(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := turbopuffer.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("tpuf_A1..."),
	)
	_, err := client.Namespaces.Schema(context.TODO(), turbopuffer.NamespaceSchemaParams{
		Namespace: turbopuffer.String("namespace"),
	})
	if err != nil {
		var apierr *turbopuffer.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestNamespaceStartCopyFromWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := turbopuffer.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("tpuf_A1..."),
	)
	_, err := client.Namespaces.StartCopyFrom(context.TODO(), turbopuffer.NamespaceStartCopyFromParams{
		Namespace:       turbopuffer.String("namespace"),
		SourceNamespace: "source_namespace",
		DestEncryption: turbopuffer.EncryptionParam{
			CustomerManaged: &turbopuffer.EncryptionCustomerManagedParam{
				KeyName: "key_name",
				EncryptionContext: map[string]string{
					"foo": "string",
				},
			},
		},
		SourceAPIKey: turbopuffer.String("source_api_key"),
		SourceRegion: turbopuffer.String("source_region"),
	})
	if err != nil {
		var apierr *turbopuffer.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestNamespaceUpdateMetadataWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := turbopuffer.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("tpuf_A1..."),
	)
	_, err := client.Namespaces.UpdateMetadata(context.TODO(), turbopuffer.NamespaceUpdateMetadataParams{
		Namespace: turbopuffer.String("namespace"),
		NamespaceMetadataPatch: turbopuffer.NamespaceMetadataPatchParam{
			Pinning: turbopuffer.PinningConfigParam{
				Replicas: turbopuffer.Int(1),
			},
			ReadOnly: turbopuffer.Bool(true),
		},
	})
	if err != nil {
		var apierr *turbopuffer.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestNamespaceUpdateSchemaWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := turbopuffer.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("tpuf_A1..."),
	)
	_, err := client.Namespaces.UpdateSchema(context.TODO(), turbopuffer.NamespaceUpdateSchemaParams{
		Namespace: turbopuffer.String("namespace"),
		Schema: map[string]turbopuffer.AttributeSchemaParam{
			"foo": {
				AttributeSchemaConfig: &turbopuffer.AttributeSchemaConfigParam{
					Type: "string",
					Ann: turbopuffer.AttributeSchemaConfigAnnParam{
						DistanceMetric:  turbopuffer.DistanceMetricCosineDistance,
						LateInteraction: turbopuffer.Bool(true),
					},
					Embed: turbopuffer.AttributeEmbedConfigParam{
						Model:     "model",
						Attribute: turbopuffer.String("attribute"),
						Dims:      turbopuffer.Int(0),
					},
					Filterable: turbopuffer.Bool(true),
					FullTextSearch: turbopuffer.FullTextSearchConfigParam{
						AsciiFolding:    turbopuffer.Bool(true),
						B:               turbopuffer.Float(0),
						CaseSensitive:   turbopuffer.Bool(true),
						K1:              turbopuffer.Float(0),
						Language:        turbopuffer.LanguageArabic,
						MaxTokenLength:  turbopuffer.Int(0),
						RemoveStopwords: turbopuffer.Bool(true),
						Stemming:        turbopuffer.Bool(true),
						Tokenizer:       turbopuffer.TokenizerPreTokenizedArray,
					},
					Fuzzy: turbopuffer.Bool(true),
					Glob:  turbopuffer.Bool(true),
					Regex: turbopuffer.Bool(true),
					SparseKnn: turbopuffer.AttributeSchemaConfigSparseKnnParam{
						DistanceMetric: turbopuffer.SparseDistanceMetricDotProduct,
					},
				},
			},
		},
	})
	if err != nil {
		var apierr *turbopuffer.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestNamespaceWriteWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := turbopuffer.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("tpuf_A1..."),
	)
	_, err := client.Namespaces.Write(context.TODO(), turbopuffer.NamespaceWriteParams{
		Namespace: turbopuffer.String("namespace"),
		BranchFromNamespace: turbopuffer.BranchFromNamespaceParams{
			SourceNamespace: "source_namespace",
		},
		CopyFromNamespace: turbopuffer.CopyFromNamespaceParams{
			SourceNamespace: "source_namespace",
			SourceAPIKey:    turbopuffer.String("source_api_key"),
			SourceRegion:    turbopuffer.String("source_region"),
		},
		CreateNamespace:            turbopuffer.Bool(true),
		DeleteByFilter:             map[string]any{},
		DeleteByFilterAllowPartial: turbopuffer.Bool(true),
		DeleteCondition:            map[string]any{},
		Deletes: []turbopuffer.IDParam{{
			String: turbopuffer.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
		}},
		DisableBackpressure: turbopuffer.Bool(true),
		DistanceMetric:      turbopuffer.DistanceMetricCosineDistance,
		Encryption: turbopuffer.EncryptionParam{
			CustomerManaged: &turbopuffer.EncryptionCustomerManagedParam{
				KeyName: "key_name",
				EncryptionContext: map[string]string{
					"foo": "string",
				},
			},
		},
		PatchByFilter: turbopuffer.NamespaceWriteParamsPatchByFilter{
			Filters: map[string]any{},
			Patch: map[string]any{
				"foo": "bar",
			},
		},
		PatchByFilterAllowPartial: turbopuffer.Bool(true),
		PatchColumns: turbopuffer.ColumnsParam{
			ID: []turbopuffer.IDParam{{
				String: turbopuffer.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			}},
			Vector: turbopuffer.ColumnsVectorParam{
				VectorArray: []turbopuffer.VectorParam{{
					FloatArray: []float64{0},
				}},
			},
		},
		PatchCondition: map[string]any{},
		PatchRows: []turbopuffer.RowParam{{
			ID: turbopuffer.IDParam{
				String: turbopuffer.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			},
			Vector: turbopuffer.VectorParam{
				FloatArray: []float64{0},
			},
		}},
		ReturnAffectedIDs: turbopuffer.Bool(true),
		Schema: map[string]turbopuffer.AttributeSchemaParam{
			"foo": {
				AttributeSchemaConfig: &turbopuffer.AttributeSchemaConfigParam{
					Type: "string",
					Ann: turbopuffer.AttributeSchemaConfigAnnParam{
						DistanceMetric:  turbopuffer.DistanceMetricCosineDistance,
						LateInteraction: turbopuffer.Bool(true),
					},
					Embed: turbopuffer.AttributeEmbedConfigParam{
						Model:     "model",
						Attribute: turbopuffer.String("attribute"),
						Dims:      turbopuffer.Int(0),
					},
					Filterable: turbopuffer.Bool(true),
					FullTextSearch: turbopuffer.FullTextSearchConfigParam{
						AsciiFolding:    turbopuffer.Bool(true),
						B:               turbopuffer.Float(0),
						CaseSensitive:   turbopuffer.Bool(true),
						K1:              turbopuffer.Float(0),
						Language:        turbopuffer.LanguageArabic,
						MaxTokenLength:  turbopuffer.Int(0),
						RemoveStopwords: turbopuffer.Bool(true),
						Stemming:        turbopuffer.Bool(true),
						Tokenizer:       turbopuffer.TokenizerPreTokenizedArray,
					},
					Fuzzy: turbopuffer.Bool(true),
					Glob:  turbopuffer.Bool(true),
					Regex: turbopuffer.Bool(true),
					SparseKnn: turbopuffer.AttributeSchemaConfigSparseKnnParam{
						DistanceMetric: turbopuffer.SparseDistanceMetricDotProduct,
					},
				},
			},
		},
		Sharding: turbopuffer.ShardingConfigParam{
			NumShards: 1,
		},
		UpsertColumns: turbopuffer.ColumnsParam{
			ID: []turbopuffer.IDParam{{
				String: turbopuffer.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			}},
			Vector: turbopuffer.ColumnsVectorParam{
				VectorArray: []turbopuffer.VectorParam{{
					FloatArray: []float64{0},
				}},
			},
		},
		UpsertCondition: map[string]any{},
		UpsertRows: []turbopuffer.RowParam{{
			ID: turbopuffer.IDParam{
				String: turbopuffer.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			},
			Vector: turbopuffer.VectorParam{
				FloatArray: []float64{0},
			},
		}},
	})
	if err != nil {
		var apierr *turbopuffer.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
