// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package turbopuffer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/turbopuffer/turbopuffer-go/v2/internal/apijson"
	"github.com/turbopuffer/turbopuffer-go/v2/internal/apiquery"
	shimjson "github.com/turbopuffer/turbopuffer-go/v2/internal/encoding/json"
	"github.com/turbopuffer/turbopuffer-go/v2/internal/requestconfig"
	"github.com/turbopuffer/turbopuffer-go/v2/option"
	"github.com/turbopuffer/turbopuffer-go/v2/packages/pagination"
	"github.com/turbopuffer/turbopuffer-go/v2/packages/param"
	"github.com/turbopuffer/turbopuffer-go/v2/packages/respjson"
	"github.com/turbopuffer/turbopuffer-go/v2/shared/constant"
)

// NamespaceService contains methods and other services that help with interacting
// with the turbopuffer API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewNamespaceService] method instead.
type NamespaceService struct {
	Options []option.RequestOption
}

// NewNamespaceService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewNamespaceService(opts ...option.RequestOption) (r NamespaceService) {
	r = NamespaceService{}
	r.Options = opts
	return
}

// Create an instant, copy-on-write clone of a namespace. See
// https://turbopuffer.com/docs/branching.
func (r *NamespaceService) BranchFrom(ctx context.Context, params NamespaceBranchFromParams, opts ...option.RequestOption) (res *NamespaceBranchFromResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.Namespace, precfg.DefaultNamespace)
	if params.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("v2/namespaces/%s?stainless_overload=branchFrom", url.PathEscape(params.Namespace.Value))
	// Custom code can change params before they're sent by declaring an unexported
	// method that returns a modified copy, in a file of its own:
	//
	//	func (r NamespaceBranchFromParams) beforeSend() NamespaceBranchFromParams
	if hook, ok := any(params).(interface {
		beforeSend() NamespaceBranchFromParams
	}); ok {
		params = hook.beforeSend()
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Copy all documents from another namespace into this one. See
// https://turbopuffer.com/docs/write#param-copy_from_namespace.
func (r *NamespaceService) CopyFrom(ctx context.Context, params NamespaceCopyFromParams, opts ...option.RequestOption) (res *NamespaceCopyFromResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.Namespace, precfg.DefaultNamespace)
	if params.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("v2/namespaces/%s?stainless_overload=copyFrom", url.PathEscape(params.Namespace.Value))
	// Custom code can change params before they're sent by declaring an unexported
	// method that returns a modified copy, in a file of its own:
	//
	//	func (r NamespaceCopyFromParams) beforeSend() NamespaceCopyFromParams
	if hook, ok := any(params).(interface {
		beforeSend() NamespaceCopyFromParams
	}); ok {
		params = hook.beforeSend()
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Delete a namespace and all of its documents. This can't be undone. See
// https://turbopuffer.com/docs/delete-namespace.
func (r *NamespaceService) DeleteAll(ctx context.Context, body NamespaceDeleteAllParams, opts ...option.RequestOption) (res *NamespaceDeleteAllResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&body.Namespace, precfg.DefaultNamespace)
	if body.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("v2/namespaces/%s", url.PathEscape(body.Namespace.Value))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Explain a query plan.
func (r *NamespaceService) ExplainQuery(ctx context.Context, params NamespaceExplainQueryParams, opts ...option.RequestOption) (res *NamespaceExplainQueryResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.Namespace, precfg.DefaultNamespace)
	if params.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("v2/namespaces/%s/explain_query", url.PathEscape(params.Namespace.Value))
	// Custom code can change params before they're sent by declaring an unexported
	// method that returns a modified copy, in a file of its own:
	//
	//	func (r NamespaceExplainQueryParams) beforeSend() NamespaceExplainQueryParams
	if hook, ok := any(params).(interface {
		beforeSend() NamespaceExplainQueryParams
	}); ok {
		params = hook.beforeSend()
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Signal turbopuffer to prepare for low-latency requests. See
// https://turbopuffer.com/docs/warm-cache.
func (r *NamespaceService) HintCacheWarm(ctx context.Context, query NamespaceHintCacheWarmParams, opts ...option.RequestOption) (res *NamespaceHintCacheWarmResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&query.Namespace, precfg.DefaultNamespace)
	if query.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/namespaces/%s/hint_cache_warm", url.PathEscape(query.Namespace.Value))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Get metadata about a namespace. See https://turbopuffer.com/docs/metadata.
func (r *NamespaceService) Metadata(ctx context.Context, query NamespaceMetadataParams, opts ...option.RequestOption) (res *NamespaceMetadata, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&query.Namespace, precfg.DefaultNamespace)
	if query.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("v2/namespaces/%s/metadata", url.PathEscape(query.Namespace.Value))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Run multiple queries against a namespace concurrently, such as for a hybrid
// search. Returns each query's results separately, or a single combined list when
// `rerank_by` is set. See https://turbopuffer.com/docs/query#multi-queries.
func (r *NamespaceService) MultiQuery(ctx context.Context, params NamespaceMultiQueryParams, opts ...option.RequestOption) (res *NamespaceMultiQueryResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.Namespace, precfg.DefaultNamespace)
	if params.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("v2/namespaces/%s/query?stainless_overload=multiQuery", url.PathEscape(params.Namespace.Value))
	// Custom code can change params before they're sent by declaring an unexported
	// method that returns a modified copy, in a file of its own:
	//
	//	func (r NamespaceMultiQueryParams) beforeSend() NamespaceMultiQueryParams
	if hook, ok := any(params).(interface {
		beforeSend() NamespaceMultiQueryParams
	}); ok {
		params = hook.beforeSend()
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Retrieve the current status of an asynchronous operation and its result once it
// finishes. Requires an API key with the `read` role. See
// https://turbopuffer.com/docs/operations.
func (r *NamespaceService) Operation(ctx context.Context, token string, query NamespaceOperationParams, opts ...option.RequestOption) (res *Operation, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&query.Namespace, precfg.DefaultNamespace)
	if query.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if token == "" {
		err = errors.New("missing required token parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/namespaces/%s/operations/%s", url.PathEscape(query.Namespace.Value), url.PathEscape(token))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List running and recently finished asynchronous operations in a namespace,
// ordered by start time. Requires an API key with admin permissions. The list
// omits the `result` field, even for finished operations. Poll an individual
// operation by token for its result.
func (r *NamespaceService) Operations(ctx context.Context, params NamespaceOperationsParams, opts ...option.RequestOption) (res *pagination.OperationPage[Operation], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.Namespace, precfg.DefaultNamespace)
	if params.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/namespaces/%s/operations", url.PathEscape(params.Namespace.Value))
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, params, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// List running and recently finished asynchronous operations in a namespace,
// ordered by start time. Requires an API key with admin permissions. The list
// omits the `result` field, even for finished operations. Poll an individual
// operation by token for its result.
func (r *NamespaceService) OperationsAutoPaging(ctx context.Context, params NamespaceOperationsParams, opts ...option.RequestOption) *pagination.OperationPageAutoPager[Operation] {
	return pagination.NewOperationPageAutoPager(r.Operations(ctx, params, opts...))
}

// Retrieve the current status of a copy operation. See
// https://turbopuffer.com/docs/api-overview#asynchronous-requests.
func (r *NamespaceService) PollCopyFrom(ctx context.Context, token string, query NamespacePollCopyFromParams, opts ...option.RequestOption) (res *CopyFromNamespaceOperation, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&query.Namespace, precfg.DefaultNamespace)
	if query.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if token == "" {
		err = errors.New("missing required token parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/namespaces/%s/operations/%s?stainless_overload=pollCopyFrom", url.PathEscape(query.Namespace.Value), url.PathEscape(token))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Query, filter, full-text search and vector search documents. See
// https://turbopuffer.com/docs/query.
func (r *NamespaceService) Query(ctx context.Context, params NamespaceQueryParams, opts ...option.RequestOption) (res *NamespaceQueryResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.Namespace, precfg.DefaultNamespace)
	if params.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("v2/namespaces/%s/query", url.PathEscape(params.Namespace.Value))
	// Custom code can change params before they're sent by declaring an unexported
	// method that returns a modified copy, in a file of its own:
	//
	//	func (r NamespaceQueryParams) beforeSend() NamespaceQueryParams
	if hook, ok := any(params).(interface {
		beforeSend() NamespaceQueryParams
	}); ok {
		params = hook.beforeSend()
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Evaluate recall. Runs a sample of approximate nearest neighbor (ANN) searches
// alongside exhaustive searches for the same query vectors, and reports how many
// of the true nearest neighbors the ANN searches found. See
// https://turbopuffer.com/docs/recall.
func (r *NamespaceService) Recall(ctx context.Context, params NamespaceRecallParams, opts ...option.RequestOption) (res *NamespaceRecallResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.Namespace, precfg.DefaultNamespace)
	if params.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/namespaces/%s/_debug/recall", url.PathEscape(params.Namespace.Value))
	// Custom code can change params before they're sent by declaring an unexported
	// method that returns a modified copy, in a file of its own:
	//
	//	func (r NamespaceRecallParams) beforeSend() NamespaceRecallParams
	if hook, ok := any(params).(interface {
		beforeSend() NamespaceRecallParams
	}); ok {
		params = hook.beforeSend()
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Get namespace schema. See https://turbopuffer.com/docs/schema.
func (r *NamespaceService) Schema(ctx context.Context, query NamespaceSchemaParams, opts ...option.RequestOption) (res *NamespaceSchemaResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&query.Namespace, precfg.DefaultNamespace)
	if query.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/namespaces/%s/schema", url.PathEscape(query.Namespace.Value))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Start copying all documents from another namespace into this one. Returns an
// operation token without waiting for the copy to finish. Use the token to poll
// for progress and the result. See
// https://turbopuffer.com/docs/api-overview#asynchronous-requests.
func (r *NamespaceService) StartCopyFrom(ctx context.Context, params NamespaceStartCopyFromParams, opts ...option.RequestOption) (res *NamespaceStartCopyFromResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.Namespace, precfg.DefaultNamespace)
	if params.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("v2/namespaces/%s/async?stainless_overload=startCopyFrom", url.PathEscape(params.Namespace.Value))
	// Custom code can change params before they're sent by declaring an unexported
	// method that returns a modified copy, in a file of its own:
	//
	//	func (r NamespaceStartCopyFromParams) beforeSend() NamespaceStartCopyFromParams
	if hook, ok := any(params).(interface {
		beforeSend() NamespaceStartCopyFromParams
	}); ok {
		params = hook.beforeSend()
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Update metadata configuration for a namespace. See
// https://turbopuffer.com/docs/metadata#change-metadata.
func (r *NamespaceService) UpdateMetadata(ctx context.Context, params NamespaceUpdateMetadataParams, opts ...option.RequestOption) (res *NamespaceMetadata, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.Namespace, precfg.DefaultNamespace)
	if params.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/namespaces/%s/metadata", url.PathEscape(params.Namespace.Value))
	// Custom code can change params before they're sent by declaring an unexported
	// method that returns a modified copy, in a file of its own:
	//
	//	func (r NamespaceUpdateMetadataParams) beforeSend() NamespaceUpdateMetadataParams
	if hook, ok := any(params).(interface {
		beforeSend() NamespaceUpdateMetadataParams
	}); ok {
		params = hook.beforeSend()
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Update namespace schema. See
// https://turbopuffer.com/docs/schema#change-the-schema.
func (r *NamespaceService) UpdateSchema(ctx context.Context, params NamespaceUpdateSchemaParams, opts ...option.RequestOption) (res *NamespaceUpdateSchemaResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.Namespace, precfg.DefaultNamespace)
	if params.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/namespaces/%s/schema", url.PathEscape(params.Namespace.Value))
	// Custom code can change params before they're sent by declaring an unexported
	// method that returns a modified copy, in a file of its own:
	//
	//	func (r NamespaceUpdateSchemaParams) beforeSend() NamespaceUpdateSchemaParams
	if hook, ok := any(params).(interface {
		beforeSend() NamespaceUpdateSchemaParams
	}); ok {
		params = hook.beforeSend()
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Create, update, or delete documents. See https://turbopuffer.com/docs/write.
func (r *NamespaceService) Write(ctx context.Context, params NamespaceWriteParams, opts ...option.RequestOption) (res *NamespaceWriteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	precfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	requestconfig.UseDefaultParam(&params.Namespace, precfg.DefaultNamespace)
	if params.Namespace.Value == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("v2/namespaces/%s", url.PathEscape(params.Namespace.Value))
	// Custom code can change params before they're sent by declaring an unexported
	// method that returns a modified copy, in a file of its own:
	//
	//	func (r NamespaceWriteParams) beforeSend() NamespaceWriteParams
	if hook, ok := any(params).(interface {
		beforeSend() NamespaceWriteParams
	}); ok {
		params = hook.beforeSend()
	}
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type AggregationGroup map[string]any

// Configuration options for automatic embedding.
type AttributeEmbedConfig struct {
	// The model to use for embedding. See our documentation for a list of models
	// supported in each region.
	Model string `json:"model" api:"required"`
	// The name of an existing vector attribute to store embeddings in. If omitted,
	// turbopuffer will generate a computed vector attribute named
	// `$embed_<attribute>`.
	Attribute string `json:"attribute"`
	// The dimensionality to embed at. If not set, will pick the default for this
	// model. If you're storing embeddings in an existing attribute, this can be
	// omitted, and may not be set to a value other than the dimensions of that
	// attribute.
	Dims int64 `json:"dims"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Model       respjson.Field
		Attribute   respjson.Field
		Dims        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AttributeEmbedConfig) RawJSON() string { return r.JSON.raw }
func (r *AttributeEmbedConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this AttributeEmbedConfig to a AttributeEmbedConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// AttributeEmbedConfigParam.Overrides()
func (r AttributeEmbedConfig) ToParam() AttributeEmbedConfigParam {
	return param.Override[AttributeEmbedConfigParam](json.RawMessage(r.RawJSON()))
}

// Configuration options for automatic embedding.
//
// The property Model is required.
type AttributeEmbedConfigParam struct {
	// The model to use for embedding. See our documentation for a list of models
	// supported in each region.
	Model string `json:"model" api:"required"`
	// The name of an existing vector attribute to store embeddings in. If omitted,
	// turbopuffer will generate a computed vector attribute named
	// `$embed_<attribute>`.
	Attribute param.Opt[string] `json:"attribute,omitzero"`
	// The dimensionality to embed at. If not set, will pick the default for this
	// model. If you're storing embeddings in an existing attribute, this can be
	// omitted, and may not be set to a value other than the dimensions of that
	// attribute.
	Dims param.Opt[int64] `json:"dims,omitzero"`
	paramObj
}

func (r AttributeEmbedConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow AttributeEmbedConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AttributeEmbedConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func AttributeSchemaParamAttributeSchemaConfig(type_ AttributeType) AttributeSchemaParam {
	var variant AttributeSchemaConfigParam
	variant.Type = type_
	return AttributeSchemaParam{AttributeSchemaConfig: &variant}
}

func AttributeSchemaParamAttributeSchemaDrop(drop bool) AttributeSchemaParam {
	var variant AttributeSchemaDropParam
	variant.Drop = drop
	return AttributeSchemaParam{AttributeSchemaDrop: &variant}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AttributeSchemaParam struct {
	AttributeSchemaConfig *AttributeSchemaConfigParam `json:",omitzero,inline"`
	AttributeSchemaDrop   *AttributeSchemaDropParam   `json:",omitzero,inline"`
	paramUnion
}

func (u AttributeSchemaParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.AttributeSchemaConfig, u.AttributeSchemaDrop)
}
func (u *AttributeSchemaParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *AttributeSchemaParam) asAny() any {
	if !param.IsOmitted(u.AttributeSchemaConfig) {
		return u.AttributeSchemaConfig
	} else if !param.IsOmitted(u.AttributeSchemaDrop) {
		return u.AttributeSchemaDrop
	}
	return nil
}

// Detailed configuration for an attribute attached to a document.
type AttributeSchemaConfig struct {
	// The data type of the attribute. Valid values: string, int, uint, float, uuid,
	// datetime, bool, []string, []int, []uint, []float, []uuid, []datetime, []bool,
	// [DIMS]f16, [DIMS]f32, {}f16.
	Type AttributeType `json:"type" api:"required"`
	// Whether to create an approximate nearest neighbor index for the attribute. Can
	// be a boolean or a detailed configuration object.
	Ann AttributeSchemaConfigAnn `json:"ann"`
	// Whether to automatically embed this string attribute into a vector attribute.
	// Can be a model name, a detailed configuration object, or `null` to remove an
	// existing embedding configuration.
	Embed AttributeEmbedConfig `json:"embed" api:"nullable"`
	// Whether or not the attributes can be used in filters.
	Filterable bool `json:"filterable"`
	// Whether this attribute can be used as part of a BM25 full-text search. Requires
	// the `string` or `[]string` type, and by default, BM25-enabled attributes are not
	// filterable. You can override this by setting `filterable: true`.
	FullTextSearch FullTextSearchConfig `json:"full_text_search"`
	// Whether to enable Fuzzy filters on this attribute.
	Fuzzy bool `json:"fuzzy"`
	// Whether to enable Glob filters on this attribute.
	Glob bool `json:"glob"`
	// Whether to enable Regex filters on this attribute.
	Regex bool `json:"regex"`
	// Whether to create a sparse kNN index for the attribute. Requires the `{}f16`
	// type.
	SparseKnn AttributeSchemaConfigSparseKnn `json:"sparse_knn"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type           respjson.Field
		Ann            respjson.Field
		Embed          respjson.Field
		Filterable     respjson.Field
		FullTextSearch respjson.Field
		Fuzzy          respjson.Field
		Glob           respjson.Field
		Regex          respjson.Field
		SparseKnn      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AttributeSchemaConfig) RawJSON() string { return r.JSON.raw }
func (r *AttributeSchemaConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this AttributeSchemaConfig to a AttributeSchemaConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// AttributeSchemaConfigParam.Overrides()
func (r AttributeSchemaConfig) ToParam() AttributeSchemaConfigParam {
	return param.Override[AttributeSchemaConfigParam](json.RawMessage(r.RawJSON()))
}

// Configuration options for ANN (Approximate Nearest Neighbor) indexing.
type AttributeSchemaConfigAnn struct {
	// A function used to calculate vector similarity.
	//
	// Any of "cosine_distance", "euclidean_squared".
	DistanceMetric DistanceMetric `json:"distance_metric"`
	// Opt in to late-interaction (MUVERA) indexing. Only valid on fixed-dim `[][N]f32`
	// vector array attributes, and is required to enable an ANN index on such
	// attributes. Defaults to `false`.
	LateInteraction bool `json:"late_interaction"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DistanceMetric  respjson.Field
		LateInteraction respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AttributeSchemaConfigAnn) RawJSON() string { return r.JSON.raw }
func (r *AttributeSchemaConfigAnn) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether to create a sparse kNN index for the attribute. Requires the `{}f16`
// type.
type AttributeSchemaConfigSparseKnn struct {
	// A function used to calculate sparse vector similarity.
	//
	// Any of "dot_product".
	DistanceMetric SparseDistanceMetric `json:"distance_metric" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DistanceMetric respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AttributeSchemaConfigSparseKnn) RawJSON() string { return r.JSON.raw }
func (r *AttributeSchemaConfigSparseKnn) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Detailed configuration for an attribute attached to a document.
//
// The property Type is required.
type AttributeSchemaConfigParam struct {
	// The data type of the attribute. Valid values: string, int, uint, float, uuid,
	// datetime, bool, []string, []int, []uint, []float, []uuid, []datetime, []bool,
	// [DIMS]f16, [DIMS]f32, {}f16.
	Type AttributeType `json:"type" api:"required"`
	// Whether or not the attributes can be used in filters.
	Filterable param.Opt[bool] `json:"filterable,omitzero"`
	// Whether to enable Fuzzy filters on this attribute.
	Fuzzy param.Opt[bool] `json:"fuzzy,omitzero"`
	// Whether to enable Glob filters on this attribute.
	Glob param.Opt[bool] `json:"glob,omitzero"`
	// Whether to enable Regex filters on this attribute.
	Regex param.Opt[bool] `json:"regex,omitzero"`
	// Whether to automatically embed this string attribute into a vector attribute.
	// Can be a model name, a detailed configuration object, or `null` to remove an
	// existing embedding configuration.
	Embed AttributeEmbedConfigParam `json:"embed,omitzero"`
	// Whether to create an approximate nearest neighbor index for the attribute. Can
	// be a boolean or a detailed configuration object.
	Ann AttributeSchemaConfigAnnParam `json:"ann,omitzero"`
	// Whether this attribute can be used as part of a BM25 full-text search. Requires
	// the `string` or `[]string` type, and by default, BM25-enabled attributes are not
	// filterable. You can override this by setting `filterable: true`.
	FullTextSearch FullTextSearchConfigParam `json:"full_text_search,omitzero"`
	// Whether to create a sparse kNN index for the attribute. Requires the `{}f16`
	// type.
	SparseKnn AttributeSchemaConfigSparseKnnParam `json:"sparse_knn,omitzero"`
	paramObj
}

func (r AttributeSchemaConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow AttributeSchemaConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AttributeSchemaConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration options for ANN (Approximate Nearest Neighbor) indexing.
type AttributeSchemaConfigAnnParam struct {
	// Opt in to late-interaction (MUVERA) indexing. Only valid on fixed-dim `[][N]f32`
	// vector array attributes, and is required to enable an ANN index on such
	// attributes. Defaults to `false`.
	LateInteraction param.Opt[bool] `json:"late_interaction,omitzero"`
	// A function used to calculate vector similarity.
	//
	// Any of "cosine_distance", "euclidean_squared".
	DistanceMetric DistanceMetric `json:"distance_metric,omitzero"`
	paramObj
}

func (r AttributeSchemaConfigAnnParam) MarshalJSON() (data []byte, err error) {
	type shadow AttributeSchemaConfigAnnParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AttributeSchemaConfigAnnParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether to create a sparse kNN index for the attribute. Requires the `{}f16`
// type.
//
// The property DistanceMetric is required.
type AttributeSchemaConfigSparseKnnParam struct {
	// A function used to calculate sparse vector similarity.
	//
	// Any of "dot_product".
	DistanceMetric SparseDistanceMetric `json:"distance_metric,omitzero" api:"required"`
	paramObj
}

func (r AttributeSchemaConfigSparseKnnParam) MarshalJSON() (data []byte, err error) {
	type shadow AttributeSchemaConfigSparseKnnParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AttributeSchemaConfigSparseKnnParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Drops the attribute from the namespace. Cannot be combined with other schema
// settings.
//
// The property Drop is required.
type AttributeSchemaDropParam struct {
	// Must be `true`.
	Drop bool `json:"drop" api:"required"`
	paramObj
}

func (r AttributeSchemaDropParam) MarshalJSON() (data []byte, err error) {
	type shadow AttributeSchemaDropParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AttributeSchemaDropParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AttributeType = string

// Additional (optional) parameters for a single BM25 query clause.
type Bm25ClauseParams struct {
	// Whether to treat the last token in the query input as a literal prefix.
	LastAsPrefix param.Opt[bool] `json:"last_as_prefix,omitzero"`
	paramObj
}

func (r Bm25ClauseParams) MarshalJSON() (data []byte, err error) {
	type shadow Bm25ClauseParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *Bm25ClauseParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for branching from another namespace.
//
// The property SourceNamespace is required.
type BranchFromNamespaceParams struct {
	// The namespace to create an instant, copy-on-write clone of.
	SourceNamespace string `json:"source_namespace" api:"required"`
	paramObj
}

func (r BranchFromNamespaceParams) MarshalJSON() (data []byte, err error) {
	type shadow BranchFromNamespaceParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BranchFromNamespaceParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A list of documents in columnar format. Each key is a column name, mapped to an
// array of values for that column.
//
// The property ID is required.
type ColumnsParam struct {
	// The IDs of the documents.
	ID []IDParam `json:"id,omitzero" api:"required" format:"uuid"`
	// The vector embeddings of the documents, one per document.
	Vector      ColumnsVectorParam `json:"vector,omitzero"`
	ExtraFields map[string][]any   `json:"-"`
	paramObj
}

func (r ColumnsParam) MarshalJSON() (data []byte, err error) {
	type shadow ColumnsParam
	return param.MarshalWithExtras(r, (*shadow)(&r), r.ExtraFields)
}
func (r *ColumnsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ColumnsVectorParam struct {
	VectorArray []VectorParam `json:",omitzero,inline"`
	Vector      *VectorParam  `json:",omitzero,inline"`
	paramUnion
}

func (u ColumnsVectorParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.VectorArray, u.Vector)
}
func (u *ColumnsVectorParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *ColumnsVectorParam) asAny() any {
	if !param.IsOmitted(u.VectorArray) {
		return &u.VectorArray
	} else if !param.IsOmitted(u.Vector) {
		return u.Vector.asAny()
	}
	return nil
}

// Additional (optional) parameters for the ContainsAllTokens filter.
type ContainsAllTokensFilterParams struct {
	// Whether to treat the last token in the query input as a literal prefix.
	LastAsPrefix param.Opt[bool] `json:"last_as_prefix,omitzero"`
	paramObj
}

func (r ContainsAllTokensFilterParams) MarshalJSON() (data []byte, err error) {
	type shadow ContainsAllTokensFilterParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContainsAllTokensFilterParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Additional (optional) parameters for the ContainsAnyToken filter.
type ContainsAnyTokenFilterParams struct {
	// Whether to treat the last token in the query input as a literal prefix.
	LastAsPrefix param.Opt[bool] `json:"last_as_prefix,omitzero"`
	paramObj
}

func (r ContainsAnyTokenFilterParams) MarshalJSON() (data []byte, err error) {
	type shadow ContainsAnyTokenFilterParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContainsAnyTokenFilterParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CopyFromNamespaceOperation contains all possible properties and values from
// [CopyFromNamespaceOperationRunning], [CopyFromNamespaceOperationFinished].
//
// Use the [CopyFromNamespaceOperation.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type CopyFromNamespaceOperation struct {
	StartTime time.Time `json:"start_time"`
	// Any of "running", "finished".
	Status string `json:"status"`
	Token  string `json:"token"`
	// This field is from variant [CopyFromNamespaceOperationRunning].
	Progress string `json:"progress"`
	// This field is from variant [CopyFromNamespaceOperationRunning].
	ProgressPercent float64 `json:"progress_percent"`
	Type            string  `json:"type"`
	// This field is from variant [CopyFromNamespaceOperationFinished].
	FinishTime time.Time `json:"finish_time"`
	// This field is from variant [CopyFromNamespaceOperationFinished].
	Result CopyFromNamespaceOperationResult `json:"result"`
	JSON   struct {
		StartTime       respjson.Field
		Status          respjson.Field
		Token           respjson.Field
		Progress        respjson.Field
		ProgressPercent respjson.Field
		Type            respjson.Field
		FinishTime      respjson.Field
		Result          respjson.Field
		raw             string
	} `json:"-"`
}

// anyCopyFromNamespaceOperation is implemented by each variant of
// [CopyFromNamespaceOperation] to add type safety for the return type of
// [CopyFromNamespaceOperation.AsAny]
type anyCopyFromNamespaceOperation interface {
	implCopyFromNamespaceOperation()
}

func (CopyFromNamespaceOperationRunning) implCopyFromNamespaceOperation()  {}
func (CopyFromNamespaceOperationFinished) implCopyFromNamespaceOperation() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := CopyFromNamespaceOperation.AsAny().(type) {
//	case turbopuffer.CopyFromNamespaceOperationRunning:
//	case turbopuffer.CopyFromNamespaceOperationFinished:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u CopyFromNamespaceOperation) AsAny() anyCopyFromNamespaceOperation {
	switch u.Status {
	case "running":
		return u.AsRunning()
	case "finished":
		return u.AsFinished()
	}
	return nil
}

func (u CopyFromNamespaceOperation) AsRunning() (v CopyFromNamespaceOperationRunning) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CopyFromNamespaceOperation) AsFinished() (v CopyFromNamespaceOperationFinished) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u CopyFromNamespaceOperation) RawJSON() string { return u.JSON.raw }

func (r *CopyFromNamespaceOperation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The copy is still in progress.
type CopyFromNamespaceOperationRunning struct {
	// The time at which the operation started.
	StartTime time.Time        `json:"start_time" api:"required" format:"date-time"`
	Status    constant.Running `json:"status" default:"running"`
	// The token to use when polling the operation.
	Token string `json:"token"`
	// A freeform description of the operation's progress. May be absent, and its
	// format may change.
	Progress string `json:"progress"`
	// A best-effort estimation of the percentage of work completed, from 0 to 100. May
	// not be present.
	ProgressPercent float64 `json:"progress_percent"`
	// The kind of operation identified by the token.
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		StartTime       respjson.Field
		Status          respjson.Field
		Token           respjson.Field
		Progress        respjson.Field
		ProgressPercent respjson.Field
		Type            respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CopyFromNamespaceOperationRunning) RawJSON() string { return r.JSON.raw }
func (r *CopyFromNamespaceOperationRunning) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The copy has finished, successfully or not.
type CopyFromNamespaceOperationFinished struct {
	// The time at which the operation finished.
	FinishTime time.Time `json:"finish_time" api:"required" format:"date-time"`
	// The result of the copy.
	Result CopyFromNamespaceOperationResult `json:"result" api:"required"`
	// The time at which the operation started.
	StartTime time.Time         `json:"start_time" api:"required" format:"date-time"`
	Status    constant.Finished `json:"status" default:"finished"`
	// The token to use when polling the operation.
	Token string `json:"token"`
	// The kind of operation identified by the token.
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FinishTime  respjson.Field
		Result      respjson.Field
		StartTime   respjson.Field
		Status      respjson.Field
		Token       respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CopyFromNamespaceOperationFinished) RawJSON() string { return r.JSON.raw }
func (r *CopyFromNamespaceOperationFinished) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CopyFromNamespaceOperationResult contains all possible properties and values
// from [CopyFromNamespaceOperationResultSuccess],
// [CopyFromNamespaceOperationResultError].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type CopyFromNamespaceOperationResult struct {
	// This field is from variant [CopyFromNamespaceOperationResultSuccess].
	Success WriteResult `json:"success"`
	// This field is from variant [CopyFromNamespaceOperationResultError].
	Error OperationError `json:"error"`
	JSON  struct {
		Success respjson.Field
		Error   respjson.Field
		raw     string
	} `json:"-"`
}

func (u CopyFromNamespaceOperationResult) AsSuccess() (v CopyFromNamespaceOperationResultSuccess) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CopyFromNamespaceOperationResult) AsError() (v CopyFromNamespaceOperationResultError) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u CopyFromNamespaceOperationResult) RawJSON() string { return u.JSON.raw }

func (r *CopyFromNamespaceOperationResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The copy succeeded.
type CopyFromNamespaceOperationResultSuccess struct {
	// The copy succeeded, with the result of its write.
	Success WriteResult `json:"success" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Success     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CopyFromNamespaceOperationResultSuccess) RawJSON() string { return r.JSON.raw }
func (r *CopyFromNamespaceOperationResultSuccess) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The copy failed.
type CopyFromNamespaceOperationResultError struct {
	// The copy failed, with its error.
	Error OperationError `json:"error" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Error       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CopyFromNamespaceOperationResultError) RawJSON() string { return r.JSON.raw }
func (r *CopyFromNamespaceOperationResultError) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for copying documents from another namespace.
//
// The property SourceNamespace is required.
type CopyFromNamespaceParams struct {
	// The namespace to copy documents from.
	SourceNamespace string `json:"source_namespace" api:"required"`
	// (Optional) An API key for the organization containing the source namespace. Omit
	// to copy from the same organization.
	SourceAPIKey param.Opt[string] `json:"source_api_key,omitzero"`
	// (Optional) The region of the source namespace, e.g. `aws-us-east-1`. Omit to
	// copy from the same region.
	SourceRegion param.Opt[string] `json:"source_region,omitzero"`
	paramObj
}

func (r CopyFromNamespaceParams) MarshalJSON() (data []byte, err error) {
	type shadow CopyFromNamespaceParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CopyFromNamespaceParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Additional parameters for the Decay operator.
type DecayParams struct {
	// An exponent that helps further control the shape of the Decay function.
	Exponent param.Opt[float64] `json:"exponent,omitzero"`
	// The midpoint of the Decay operator.
	Midpoint any `json:"midpoint,omitzero"`
	paramObj
}

func (r DecayParams) MarshalJSON() (data []byte, err error) {
	type shadow DecayParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DecayParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A function used to calculate vector similarity.
type DistanceMetric string

const (
	DistanceMetricCosineDistance   DistanceMetric = "cosine_distance"
	DistanceMetricEuclideanSquared DistanceMetric = "euclidean_squared"
)

// Additional (optional) parameters for the Embed expression.
type EmbedParams struct {
	// The model to use for embedding, overriding the model configured for the
	// attribute.
	Model param.Opt[string] `json:"model,omitzero"`
	paramObj
}

func (r EmbedParams) MarshalJSON() (data []byte, err error) {
	type shadow EmbedParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EmbedParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Encryption contains all possible properties and values from
// [EncryptionCustomerManaged], [EncryptionDefault].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type Encryption struct {
	// This field is from variant [EncryptionCustomerManaged].
	KeyName string `json:"key_name"`
	Mode    string `json:"mode"`
	// This field is from variant [EncryptionCustomerManaged].
	EncryptionContext map[string]string `json:"encryption_context"`
	JSON              struct {
		KeyName           respjson.Field
		Mode              respjson.Field
		EncryptionContext respjson.Field
		raw               string
	} `json:"-"`
}

func (u Encryption) AsCustomerManaged() (v EncryptionCustomerManaged) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u Encryption) AsDefault() (v EncryptionDefault) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u Encryption) RawJSON() string { return u.JSON.raw }

func (r *Encryption) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this Encryption to a EncryptionParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EncryptionParam.Overrides()
func (r Encryption) ToParam() EncryptionParam {
	return param.Override[EncryptionParam](json.RawMessage(r.RawJSON()))
}

// Encrypt the namespace with a customer-managed encryption key (CMEK).
type EncryptionCustomerManaged struct {
	// The identifier of the CMEK key to use for encryption. For GCP, the
	// fully-qualified resource name of the key. For AWS, the ARN of the key.
	KeyName string                   `json:"key_name" api:"required"`
	Mode    constant.CustomerManaged `json:"mode" default:"customer-managed"`
	// The AWS KMS encryption context to send with every request that uses the key.
	// Only supported on AWS, and must be enabled for your organization. Keys may not
	// start with `tpuf:` or `aws:`.
	EncryptionContext map[string]string `json:"encryption_context"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		KeyName           respjson.Field
		Mode              respjson.Field
		EncryptionContext respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EncryptionCustomerManaged) RawJSON() string { return r.JSON.raw }
func (r *EncryptionCustomerManaged) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Use the default server-side encryption (SSE).
type EncryptionDefault struct {
	Mode constant.Default `json:"mode" default:"default"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Mode        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EncryptionDefault) RawJSON() string { return r.JSON.raw }
func (r *EncryptionDefault) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func EncryptionParamCustomerManaged(keyName string) EncryptionParam {
	var variant EncryptionCustomerManagedParam
	variant.KeyName = keyName
	return EncryptionParam{CustomerManaged: &variant}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type EncryptionParam struct {
	CustomerManaged *EncryptionCustomerManagedParam `json:",omitzero,inline"`
	Default         *EncryptionDefaultParam         `json:",omitzero,inline"`
	paramUnion
}

func (u EncryptionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.CustomerManaged, u.Default)
}
func (u *EncryptionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *EncryptionParam) asAny() any {
	if !param.IsOmitted(u.CustomerManaged) {
		return u.CustomerManaged
	} else if !param.IsOmitted(u.Default) {
		return u.Default
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u EncryptionParam) GetKeyName() *string {
	if vt := u.CustomerManaged; vt != nil {
		return &vt.KeyName
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u EncryptionParam) GetEncryptionContext() map[string]string {
	if vt := u.CustomerManaged; vt != nil {
		return vt.EncryptionContext
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u EncryptionParam) GetMode() *string {
	if vt := u.CustomerManaged; vt != nil {
		return (*string)(&vt.Mode)
	} else if vt := u.Default; vt != nil {
		return (*string)(&vt.Mode)
	}
	return nil
}

// Encrypt the namespace with a customer-managed encryption key (CMEK).
//
// The properties KeyName, Mode are required.
type EncryptionCustomerManagedParam struct {
	// The identifier of the CMEK key to use for encryption. For GCP, the
	// fully-qualified resource name of the key. For AWS, the ARN of the key.
	KeyName string `json:"key_name" api:"required"`
	// The AWS KMS encryption context to send with every request that uses the key.
	// Only supported on AWS, and must be enabled for your organization. Keys may not
	// start with `tpuf:` or `aws:`.
	EncryptionContext map[string]string `json:"encryption_context,omitzero"`
	// This field can be elided, and will marshal its zero value as "customer-managed".
	Mode constant.CustomerManaged `json:"mode" default:"customer-managed"`
	paramObj
}

func (r EncryptionCustomerManagedParam) MarshalJSON() (data []byte, err error) {
	type shadow EncryptionCustomerManagedParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EncryptionCustomerManagedParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func NewEncryptionDefaultParam() EncryptionDefaultParam {
	return EncryptionDefaultParam{
		Mode: "default",
	}
}

// Use the default server-side encryption (SSE).
//
// This struct has a constant value, construct it with [NewEncryptionDefaultParam].
type EncryptionDefaultParam struct {
	Mode constant.Default `json:"mode" default:"default"`
	paramObj
}

func (r EncryptionDefaultParam) MarshalJSON() (data []byte, err error) {
	type shadow EncryptionDefaultParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EncryptionDefaultParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration options for full-text search.
type FullTextSearchConfig struct {
	// Whether to convert each non-ASCII character in a token to its ASCII equivalent,
	// if one exists (e.g., à -> a). Defaults to `false` (i.e., no folding).
	AsciiFolding bool `json:"ascii_folding"`
	// The `b` document length normalization parameter for BM25. Defaults to `0.75`.
	B float64 `json:"b"`
	// Whether searching is case-sensitive. Defaults to `false` (i.e.
	// case-insensitive).
	CaseSensitive bool `json:"case_sensitive"`
	// The `k1` term saturation parameter for BM25. Defaults to `1.2`.
	K1 float64 `json:"k1"`
	// Describes the language of a text attribute. Defaults to `english`.
	//
	// Any of "arabic", "danish", "dutch", "english", "finnish", "french", "german",
	// "greek", "hungarian", "italian", "norwegian", "portuguese", "romanian",
	// "russian", "spanish", "swedish", "tamil", "turkish".
	Language Language `json:"language"`
	// Maximum length of a token in bytes. Tokens larger than this value during
	// tokenization will be filtered out. Has to be between `1` and `254` (inclusive).
	// Defaults to `39`.
	MaxTokenLength int64 `json:"max_token_length"`
	// Removes common words from the text based on language. Defaults to `true` (i.e.
	// remove common words).
	RemoveStopwords bool `json:"remove_stopwords"`
	// Language-specific stemming for the text. Defaults to `false` (i.e., do not
	// stem).
	Stemming bool `json:"stemming"`
	// The tokenizer to use for full-text search on an attribute. Defaults to `word_v4`
	// for new namespaces.
	//
	// Any of "pre_tokenized_array", "word_v0", "word_v1", "word_v2", "word_v3",
	// "word_v4", "whitespace", "smartcn", "kuromoji", "nori".
	Tokenizer Tokenizer `json:"tokenizer"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsciiFolding    respjson.Field
		B               respjson.Field
		CaseSensitive   respjson.Field
		K1              respjson.Field
		Language        respjson.Field
		MaxTokenLength  respjson.Field
		RemoveStopwords respjson.Field
		Stemming        respjson.Field
		Tokenizer       respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FullTextSearchConfig) RawJSON() string { return r.JSON.raw }
func (r *FullTextSearchConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this FullTextSearchConfig to a FullTextSearchConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// FullTextSearchConfigParam.Overrides()
func (r FullTextSearchConfig) ToParam() FullTextSearchConfigParam {
	return param.Override[FullTextSearchConfigParam](json.RawMessage(r.RawJSON()))
}

// Configuration options for full-text search.
type FullTextSearchConfigParam struct {
	// Whether to convert each non-ASCII character in a token to its ASCII equivalent,
	// if one exists (e.g., à -> a). Defaults to `false` (i.e., no folding).
	AsciiFolding param.Opt[bool] `json:"ascii_folding,omitzero"`
	// The `b` document length normalization parameter for BM25. Defaults to `0.75`.
	B param.Opt[float64] `json:"b,omitzero"`
	// Whether searching is case-sensitive. Defaults to `false` (i.e.
	// case-insensitive).
	CaseSensitive param.Opt[bool] `json:"case_sensitive,omitzero"`
	// The `k1` term saturation parameter for BM25. Defaults to `1.2`.
	K1 param.Opt[float64] `json:"k1,omitzero"`
	// Maximum length of a token in bytes. Tokens larger than this value during
	// tokenization will be filtered out. Has to be between `1` and `254` (inclusive).
	// Defaults to `39`.
	MaxTokenLength param.Opt[int64] `json:"max_token_length,omitzero"`
	// Removes common words from the text based on language. Defaults to `true` (i.e.
	// remove common words).
	RemoveStopwords param.Opt[bool] `json:"remove_stopwords,omitzero"`
	// Language-specific stemming for the text. Defaults to `false` (i.e., do not
	// stem).
	Stemming param.Opt[bool] `json:"stemming,omitzero"`
	// Describes the language of a text attribute. Defaults to `english`.
	//
	// Any of "arabic", "danish", "dutch", "english", "finnish", "french", "german",
	// "greek", "hungarian", "italian", "norwegian", "portuguese", "romanian",
	// "russian", "spanish", "swedish", "tamil", "turkish".
	Language Language `json:"language,omitzero"`
	// The tokenizer to use for full-text search on an attribute. Defaults to `word_v4`
	// for new namespaces.
	//
	// Any of "pre_tokenized_array", "word_v0", "word_v1", "word_v2", "word_v3",
	// "word_v4", "whitespace", "smartcn", "kuromoji", "nori".
	Tokenizer Tokenizer `json:"tokenizer,omitzero"`
	paramObj
}

func (r FullTextSearchConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow FullTextSearchConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FullTextSearchConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An edit distance threshold for the Fuzzy filter.
//
// The properties Distance, MinQueryChars are required.
type FuzzyMaxEditDistanceParam struct {
	// The maximum edit distance to allow.
	Distance int64 `json:"distance" api:"required"`
	// Minimum number of characters in a query where this distance applies. Must be at
	// least 3 · (distance + 1).
	MinQueryChars int64 `json:"min_query_chars" api:"required"`
	paramObj
}

func (r FuzzyMaxEditDistanceParam) MarshalJSON() (data []byte, err error) {
	type shadow FuzzyMaxEditDistanceParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FuzzyMaxEditDistanceParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Additional parameters for the Fuzzy filter.
//
// The property MaxEditDistance is required.
type FuzzyParams struct {
	// Maximum edit distance allowed at each query length. Queries shorter than the
	// first threshold return no matches.
	MaxEditDistance []FuzzyMaxEditDistanceParam `json:"max_edit_distance,omitzero" api:"required"`
	// Whether searching with Fuzzy filter is case-sensitive. Defaults to `true` (i.e.
	// case-sensitive).
	CaseSensitive param.Opt[bool] `json:"case_sensitive,omitzero"`
	paramObj
}

func (r FuzzyParams) MarshalJSON() (data []byte, err error) {
	type shadow FuzzyParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FuzzyParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Additional (optional) parameters for the Highlight compute expression.
type HighlightConfigParams struct {
	// The maximum number of fragments to return. Defaults to `3`.
	FragmentLimit param.Opt[int64] `json:"fragment_limit,omitzero"`
	// How to split a text attribute into fragments for highlighting.
	//
	// Any of "none", "sentence", "paragraph", "word".
	FragmentBy HighlightFragmentBy `json:"fragment_by,omitzero"`
	// The units to report highlighted fragment offsets in.
	//
	// Any of "utf-8", "utf-16", "codepoints".
	IncludeOffsets HighlightOffsetUnits `json:"include_offsets,omitzero"`
	// How to rank candidate fragments within the attribute before selecting the top
	// `fragment_limit`. Defaults to the query's `rank_by`.
	RankFragmentsBy any `json:"rank_fragments_by,omitzero"`
	paramObj
}

func (r HighlightConfigParams) MarshalJSON() (data []byte, err error) {
	type shadow HighlightConfigParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *HighlightConfigParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How to split a text attribute into fragments for highlighting.
type HighlightFragmentBy string

const (
	HighlightFragmentByNone      HighlightFragmentBy = "none"
	HighlightFragmentBySentence  HighlightFragmentBy = "sentence"
	HighlightFragmentByParagraph HighlightFragmentBy = "paragraph"
	HighlightFragmentByWord      HighlightFragmentBy = "word"
)

// The units to report highlighted fragment offsets in.
type HighlightOffsetUnits string

const (
	HighlightOffsetUnitsUtf8       HighlightOffsetUnits = "utf-8"
	HighlightOffsetUnitsUtf16      HighlightOffsetUnits = "utf-16"
	HighlightOffsetUnitsCodepoints HighlightOffsetUnits = "codepoints"
)

// ID contains all possible properties and values from [string], [int64].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: String Int]
type ID struct {
	// This field will be present if the value is a [string] instead of an object.
	String string `json:",inline"`
	// This field will be present if the value is a [int64] instead of an object.
	Int  int64 `json:",inline"`
	JSON struct {
		String respjson.Field
		Int    respjson.Field
		raw    string
	} `json:"-"`
}

func (u ID) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ID) AsInt() (v int64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ID) RawJSON() string { return u.JSON.raw }

func (r *ID) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this ID to a IDParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// IDParam.Overrides()
func (r ID) ToParam() IDParam {
	return param.Override[IDParam](json.RawMessage(r.RawJSON()))
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type IDParam struct {
	String param.Opt[string] `json:",omitzero,inline"`
	Int    param.Opt[int64]  `json:",omitzero,inline"`
	paramUnion
}

func (u IDParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.String, u.Int)
}
func (u *IDParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *IDParam) asAny() any {
	if !param.IsOmitted(u.String) {
		return &u.String.Value
	} else if !param.IsOmitted(u.Int) {
		return &u.Int.Value
	}
	return nil
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type IncludeAttributesParam struct {
	Bool        param.Opt[bool] `json:",omitzero,inline"`
	StringArray []string        `json:",omitzero,inline"`
	paramUnion
}

func (u IncludeAttributesParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.Bool, u.StringArray)
}
func (u *IncludeAttributesParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *IncludeAttributesParam) asAny() any {
	if !param.IsOmitted(u.Bool) {
		return &u.Bool.Value
	} else if !param.IsOmitted(u.StringArray) {
		return &u.StringArray
	}
	return nil
}

// Describes the language of a text attribute. Defaults to `english`.
type Language string

const (
	LanguageArabic     Language = "arabic"
	LanguageDanish     Language = "danish"
	LanguageDutch      Language = "dutch"
	LanguageEnglish    Language = "english"
	LanguageFinnish    Language = "finnish"
	LanguageFrench     Language = "french"
	LanguageGerman     Language = "german"
	LanguageGreek      Language = "greek"
	LanguageHungarian  Language = "hungarian"
	LanguageItalian    Language = "italian"
	LanguageNorwegian  Language = "norwegian"
	LanguagePortuguese Language = "portuguese"
	LanguageRomanian   Language = "romanian"
	LanguageRussian    Language = "russian"
	LanguageSpanish    Language = "spanish"
	LanguageSwedish    Language = "swedish"
	LanguageTamil      Language = "tamil"
	LanguageTurkish    Language = "turkish"
)

// Limits the documents returned by a query.
//
// The property Total is required.
type LimitParam struct {
	// Limits the total number of documents returned.
	Total int64 `json:"total" api:"required"`
	// Limits the number of documents with the same value for a set of attributes (the
	// "limit key") that can appear in the results.
	Per LimitPerParam `json:"per,omitzero"`
	paramObj
}

func (r LimitParam) MarshalJSON() (data []byte, err error) {
	type shadow LimitParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *LimitParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Limits the number of documents with the same value for a set of attributes (the
// "limit key") that can appear in the results.
//
// The properties Attributes, Limit are required.
type LimitPerParam struct {
	// The attributes to include in the limit key.
	Attributes []string `json:"attributes,omitzero" api:"required"`
	// The maximum number of documents to return for each value of the limit key.
	Limit int64 `json:"limit" api:"required"`
	paramObj
}

func (r LimitPerParam) MarshalJSON() (data []byte, err error) {
	type shadow LimitPerParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *LimitPerParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Metadata about a namespace: its schema, size, timestamps, index status, and
// configuration.
type NamespaceMetadata struct {
	// The approximate number of logical bytes in the namespace.
	ApproxLogicalBytes int64 `json:"approx_logical_bytes" api:"required"`
	// The approximate number of rows in the namespace.
	ApproxRowCount int64 `json:"approx_row_count" api:"required"`
	// The timestamp when the namespace was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The encryption configuration for a namespace.
	Encryption Encryption `json:"encryption" api:"required"`
	// The state of the namespace's index.
	Index NamespaceMetadataIndex `json:"index" api:"required"`
	// The schema of the namespace.
	Schema map[string]AttributeSchemaConfig `json:"schema" api:"required"`
	// The timestamp of the last write or schema change to the namespace, whichever is
	// later.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The timestamp of the last write to the namespace.
	LastWriteAt time.Time `json:"last_write_at" format:"date-time"`
	// Configuration for namespace pinning, along with the current status of the pinned
	// namespace.
	Pinning NamespaceMetadataPinning `json:"pinning"`
	// Whether document and schema writes are rejected. Omitted when `false`.
	ReadOnly bool `json:"read_only"`
	// Configuration for namespace sharding, which partitions a namespace's documents
	// across multiple internal shards to scale indexing and query throughput beyond a
	// single machine. Sharding can only be configured on a namespace's inaugural
	// write, and cannot be added to or changed on an existing namespace.
	Sharding ShardingConfig `json:"sharding"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ApproxLogicalBytes respjson.Field
		ApproxRowCount     respjson.Field
		CreatedAt          respjson.Field
		Encryption         respjson.Field
		Index              respjson.Field
		Schema             respjson.Field
		UpdatedAt          respjson.Field
		LastWriteAt        respjson.Field
		Pinning            respjson.Field
		ReadOnly           respjson.Field
		Sharding           respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NamespaceMetadata) RawJSON() string { return r.JSON.raw }
func (r *NamespaceMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// NamespaceMetadataIndex contains all possible properties and values from
// [NamespaceMetadataIndexIndexUpToDate], [NamespaceMetadataIndexIndexUpdating].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type NamespaceMetadataIndex struct {
	Status string `json:"status"`
	// This field is from variant [NamespaceMetadataIndexIndexUpdating].
	UnindexedBytes int64 `json:"unindexed_bytes"`
	// This field is from variant [NamespaceMetadataIndexIndexUpdating].
	UnindexedRows int64 `json:"unindexed_rows"`
	JSON          struct {
		Status         respjson.Field
		UnindexedBytes respjson.Field
		UnindexedRows  respjson.Field
		raw            string
	} `json:"-"`
}

func (u NamespaceMetadataIndex) AsIndexUpToDate() (v NamespaceMetadataIndexIndexUpToDate) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NamespaceMetadataIndex) AsIndexUpdating() (v NamespaceMetadataIndexIndexUpdating) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u NamespaceMetadataIndex) RawJSON() string { return u.JSON.raw }

func (r *NamespaceMetadataIndex) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Every document in the namespace is indexed.
type NamespaceMetadataIndexIndexUpToDate struct {
	Status constant.UpToDate `json:"status" default:"up-to-date"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NamespaceMetadataIndexIndexUpToDate) RawJSON() string { return r.JSON.raw }
func (r *NamespaceMetadataIndexIndexUpToDate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Some documents are in the write-ahead log and haven't been indexed yet.
type NamespaceMetadataIndexIndexUpdating struct {
	Status constant.Updating `json:"status" default:"updating"`
	// The number of bytes in the namespace that are in the write-ahead log but have
	// not yet been indexed.
	UnindexedBytes int64 `json:"unindexed_bytes" api:"required"`
	// The number of rows in the write-ahead log that have not yet been indexed.
	UnindexedRows int64 `json:"unindexed_rows" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status         respjson.Field
		UnindexedBytes respjson.Field
		UnindexedRows  respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NamespaceMetadataIndexIndexUpdating) RawJSON() string { return r.JSON.raw }
func (r *NamespaceMetadataIndexIndexUpdating) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for namespace pinning, along with the current status of the pinned
// namespace.
type NamespaceMetadataPinning struct {
	// Operational status for a pinned namespace.
	Status NamespaceMetadataPinningStatus `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	PinningConfig
}

// Returns the unmodified JSON received from the API
func (r NamespaceMetadataPinning) RawJSON() string { return r.JSON.raw }
func (r *NamespaceMetadataPinning) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Operational status for a pinned namespace.
type NamespaceMetadataPinningStatus struct {
	// The number of replicas that are warm and serving traffic.
	ReadyReplicas int64 `json:"ready_replicas" api:"required"`
	// The number of running replicas for the namespace. Replicas are billed once
	// running, even before they finish warming their caches and become ready to serve
	// traffic. This count is updated independently and may briefly disagree with the
	// other status fields.
	Replicas int64 `json:"replicas" api:"required"`
	// The timestamp of the latest pinning status snapshot.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Aggregate utilization for the pinned namespace, reported as a value between 0.0
	// and 1.0.
	Utilization float64 `json:"utilization" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ReadyReplicas respjson.Field
		Replicas      respjson.Field
		UpdatedAt     respjson.Field
		Utilization   respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NamespaceMetadataPinningStatus) RawJSON() string { return r.JSON.raw }
func (r *NamespaceMetadataPinningStatus) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request to update namespace metadata configuration.
type NamespaceMetadataPatchParam struct {
	// Set to `true` to reject document and schema writes, or `false` to allow them.
	// Writes already in progress may still commit. Metadata updates remain available.
	ReadOnly param.Opt[bool] `json:"read_only,omitzero"`
	// Configuration for namespace pinning.
	//
	// - Missing field: no change to pinning configuration
	// - `null` or `false`: explicitly remove pinning
	// - `true`: enable pinning with default configuration
	// - Object: set pinning configuration
	Pinning PinningConfigParam `json:"pinning,omitzero"`
	paramObj
}

func (r NamespaceMetadataPatchParam) MarshalJSON() (data []byte, err error) {
	type shadow NamespaceMetadataPatchParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NamespaceMetadataPatchParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current status of an asynchronous operation in a namespace.
type Operation struct {
	// The token to use when polling the operation.
	Token string `json:"token" api:"required"`
	// The time at which the operation started.
	StartTime time.Time `json:"start_time" api:"required" format:"date-time"`
	// The last recorded status. Finished operations may have succeeded or failed.
	//
	// Any of "running", "finished".
	Status OperationStatus `json:"status" api:"required"`
	// The kind of operation, such as copy_from_namespace or recall.
	Type string `json:"type" api:"required"`
	// The time at which the operation finished. Only present for finished operations.
	FinishTime time.Time `json:"finish_time" format:"date-time"`
	// A freeform description of the operation's progress. Only running operations may
	// include this field, and its format may change.
	Progress string `json:"progress"`
	// An estimate of the percentage of work completed, from 0 to 100. Only some
	// running operations report this field. Check `status` to determine whether the
	// operation has finished.
	ProgressPercent float64 `json:"progress_percent"`
	// The result of the operation. Only included when polling a finished operation by
	// token.
	Result OperationResult `json:"result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Token           respjson.Field
		StartTime       respjson.Field
		Status          respjson.Field
		Type            respjson.Field
		FinishTime      respjson.Field
		Progress        respjson.Field
		ProgressPercent respjson.Field
		Result          respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Operation) RawJSON() string { return r.JSON.raw }
func (r *Operation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The last recorded status. Finished operations may have succeeded or failed.
type OperationStatus string

const (
	OperationStatusRunning  OperationStatus = "running"
	OperationStatusFinished OperationStatus = "finished"
)

// The error of an asynchronous operation that failed.
type OperationError struct {
	// The response to an unsuccessful request.
	Detail OperationErrorDetail `json:"detail" api:"required"`
	// The HTTP status code of the operation's error.
	StatusCode int64 `json:"status_code" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Detail      respjson.Field
		StatusCode  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OperationError) RawJSON() string { return r.JSON.raw }
func (r *OperationError) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The response to an unsuccessful request.
type OperationErrorDetail struct {
	// The error message.
	Error string `json:"error" api:"required"`
	// The status of the request.
	Status constant.Error `json:"status" default:"error"`
	// A link to the docs page that explains the error. Only present on some errors.
	HelpURL string `json:"help_url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Error       respjson.Field
		Status      respjson.Field
		HelpURL     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OperationErrorDetail) RawJSON() string { return r.JSON.raw }
func (r *OperationErrorDetail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OperationResult contains all possible properties and values from
// [OperationResultSuccess], [OperationResultError].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type OperationResult struct {
	// This field is from variant [OperationResultSuccess].
	Success any `json:"success"`
	// This field is from variant [OperationResultError].
	Error OperationError `json:"error"`
	JSON  struct {
		Success respjson.Field
		Error   respjson.Field
		raw     string
	} `json:"-"`
}

func (u OperationResult) AsSuccess() (v OperationResultSuccess) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OperationResult) AsError() (v OperationResultError) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u OperationResult) RawJSON() string { return u.JSON.raw }

func (r *OperationResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The operation succeeded.
type OperationResultSuccess struct {
	// The response body for the operation. Its shape depends on the operation type.
	Success any `json:"success" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Success     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OperationResultSuccess) RawJSON() string { return r.JSON.raw }
func (r *OperationResultSuccess) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The operation failed.
type OperationResultError struct {
	// The error of an asynchronous operation that failed.
	Error OperationError `json:"error" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Error       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OperationResultError) RawJSON() string { return r.JSON.raw }
func (r *OperationResultError) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for namespace pinning.
type PinningConfig struct {
	// The number of read replicas to provision. Defaults to 1 if not specified.
	Replicas int64 `json:"replicas"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Replicas    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PinningConfig) RawJSON() string { return r.JSON.raw }
func (r *PinningConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this PinningConfig to a PinningConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// PinningConfigParam.Overrides()
func (r PinningConfig) ToParam() PinningConfigParam {
	return param.Override[PinningConfigParam](json.RawMessage(r.RawJSON()))
}

// Configuration for namespace pinning.
type PinningConfigParam struct {
	// The number of read replicas to provision. Defaults to 1 if not specified.
	Replicas param.Opt[int64] `json:"replicas,omitzero"`
	paramObj
}

func (r PinningConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow PinningConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PinningConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The billing information for a query.
type QueryBilling struct {
	// The number of billable logical bytes queried from the namespace.
	BillableLogicalBytesQueried int64 `json:"billable_logical_bytes_queried" api:"required"`
	// The number of billable logical bytes returned from the query.
	BillableLogicalBytesReturned int64 `json:"billable_logical_bytes_returned" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BillableLogicalBytesQueried  respjson.Field
		BillableLogicalBytesReturned respjson.Field
		ExtraFields                  map[string]respjson.Field
		raw                          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r QueryBilling) RawJSON() string { return r.JSON.raw }
func (r *QueryBilling) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The performance information for a query.
type QueryPerformance struct {
	// The approximate number of documents in the namespace.
	ApproxNamespaceSize int64 `json:"approx_namespace_size" api:"required"`
	// The ratio of cache hits to total cache lookups.
	CacheHitRatio float64 `json:"cache_hit_ratio" api:"required"`
	// A qualitative description of the cache hit ratio (`hot`, `warm`, or `cold`).
	CacheTemperature string `json:"cache_temperature" api:"required"`
	// The number of unindexed documents processed by the query.
	ExhaustiveSearchCount int64 `json:"exhaustive_search_count" api:"required"`
	// Request time measured on the server, excluding time spent waiting due to the
	// namespace concurrency limit.
	QueryExecutionMs int64 `json:"query_execution_ms" api:"required"`
	// Request time measured on the server, including time spent waiting for other
	// queries to complete if the namespace was at its concurrency limit.
	ServerTotalMs int64 `json:"server_total_ms" api:"required"`
	// Time spent embedding text, in milliseconds. Only set when using a native
	// embedding model.
	EmbeddingMs int64 `json:"embedding_ms"`
	// The number of tokens embedded. Only set when using a native embedding model.
	EmbeddingTokens int64 `json:"embedding_tokens"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ApproxNamespaceSize   respjson.Field
		CacheHitRatio         respjson.Field
		CacheTemperature      respjson.Field
		ExhaustiveSearchCount respjson.Field
		QueryExecutionMs      respjson.Field
		ServerTotalMs         respjson.Field
		EmbeddingMs           respjson.Field
		EmbeddingTokens       respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r QueryPerformance) RawJSON() string { return r.JSON.raw }
func (r *QueryPerformance) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Limits the total number of reranked documents returned.
//
// The property Total is required.
type RerankLimitParam struct {
	// Limits the total number of documents returned after reranking.
	Total int64 `json:"total" api:"required"`
	paramObj
}

func (r RerankLimitParam) MarshalJSON() (data []byte, err error) {
	type shadow RerankLimitParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RerankLimitParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Rerank retrieved candidates with a model.
//
// The properties Attribute, Model, Query are required.
type RerankModelParams struct {
	// The string attribute to score. Must be included in `include_attributes` in every
	// query.
	Attribute string `json:"attribute" api:"required"`
	// Which reranking model to use.
	Model string `json:"model" api:"required"`
	// The query text to score each document against.
	Query string `json:"query" api:"required"`
	paramObj
}

func (r RerankModelParams) MarshalJSON() (data []byte, err error) {
	type shadow RerankModelParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RerankModelParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A single document, in a row-based format.
type Row struct {
	// An identifier for a document.
	ID ID `json:"id" api:"required" format:"uuid"`
	// A vector embedding associated with a document.
	Vector      Vector         `json:"vector"`
	ExtraFields map[string]any `json:"" api:"extrafields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Vector      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Row) RawJSON() string { return r.JSON.raw }
func (r *Row) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this Row to a RowParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// RowParam.Overrides()
func (r Row) ToParam() RowParam {
	return param.Override[RowParam](json.RawMessage(r.RawJSON()))
}

// A single document, in a row-based format.
//
// The property ID is required.
type RowParam struct {
	// An identifier for a document.
	ID IDParam `json:"id,omitzero" api:"required" format:"uuid"`
	// A vector embedding associated with a document.
	Vector      VectorParam    `json:"vector,omitzero"`
	ExtraFields map[string]any `json:"-"`
	paramObj
}

func (r RowParam) MarshalJSON() (data []byte, err error) {
	type shadow RowParam
	return param.MarshalWithExtras(r, (*shadow)(&r), r.ExtraFields)
}
func (r *RowParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration options for reciprocal rank fusion (RRF).
type RrfParams struct {
	// RRF rank constant (`k`). Must be greater than zero. Defaults to `60`.
	RankConstant param.Opt[int64] `json:"rank_constant,omitzero"`
	// A positive weight for each subquery, in the same order as `queries`. The number
	// of weights must match the number of subqueries. When omitted, every subquery has
	// a weight of `1`.
	Weights []float64 `json:"weights,omitzero"`
	paramObj
}

func (r RrfParams) MarshalJSON() (data []byte, err error) {
	type shadow RrfParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RrfParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Additional parameters for the Saturate operator.
type SaturateParams struct {
	// An exponent that helps further control the shape of the Saturate function.
	Exponent param.Opt[float64] `json:"exponent,omitzero"`
	// The midpoint of the Saturate operator.
	Midpoint any `json:"midpoint,omitzero"`
	paramObj
}

func (r SaturateParams) MarshalJSON() (data []byte, err error) {
	type shadow SaturateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SaturateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration for namespace sharding, which partitions a namespace's documents
// across multiple internal shards to scale indexing and query throughput beyond a
// single machine. Sharding can only be configured on a namespace's inaugural
// write, and cannot be added to or changed on an existing namespace.
type ShardingConfig struct {
	// The number of shards to partition the namespace into.
	NumShards int64 `json:"num_shards" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		NumShards   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ShardingConfig) RawJSON() string { return r.JSON.raw }
func (r *ShardingConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this ShardingConfig to a ShardingConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// ShardingConfigParam.Overrides()
func (r ShardingConfig) ToParam() ShardingConfigParam {
	return param.Override[ShardingConfigParam](json.RawMessage(r.RawJSON()))
}

// Configuration for namespace sharding, which partitions a namespace's documents
// across multiple internal shards to scale indexing and query throughput beyond a
// single machine. Sharding can only be configured on a namespace's inaugural
// write, and cannot be added to or changed on an existing namespace.
//
// The property NumShards is required.
type ShardingConfigParam struct {
	// The number of shards to partition the namespace into.
	NumShards int64 `json:"num_shards" api:"required"`
	paramObj
}

func (r ShardingConfigParam) MarshalJSON() (data []byte, err error) {
	type shadow ShardingConfigParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ShardingConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A function used to calculate sparse vector similarity.
type SparseDistanceMetric string

const (
	SparseDistanceMetricDotProduct SparseDistanceMetric = "dot_product"
)

// The tokenizer to use for full-text search on an attribute. Defaults to `word_v4`
// for new namespaces.
type Tokenizer string

const (
	TokenizerPreTokenizedArray Tokenizer = "pre_tokenized_array"
	TokenizerWordV0            Tokenizer = "word_v0"
	TokenizerWordV1            Tokenizer = "word_v1"
	TokenizerWordV2            Tokenizer = "word_v2"
	TokenizerWordV3            Tokenizer = "word_v3"
	TokenizerWordV4            Tokenizer = "word_v4"
	TokenizerWhitespace        Tokenizer = "whitespace"
	TokenizerSmartcn           Tokenizer = "smartcn"
	TokenizerKuromoji          Tokenizer = "kuromoji"
	TokenizerNori              Tokenizer = "nori"
)

// Vector contains all possible properties and values from [[]float64], [string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: FloatArray String]
type Vector struct {
	// This field will be present if the value is a [[]float64] instead of an object.
	FloatArray []float64 `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	String string `json:",inline"`
	JSON   struct {
		FloatArray respjson.Field
		String     respjson.Field
		raw        string
	} `json:"-"`
}

func (u Vector) AsFloatArray() (v []float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u Vector) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u Vector) RawJSON() string { return u.JSON.raw }

func (r *Vector) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this Vector to a VectorParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// VectorParam.Overrides()
func (r Vector) ToParam() VectorParam {
	return param.Override[VectorParam](json.RawMessage(r.RawJSON()))
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type VectorParam struct {
	FloatArray []float64         `json:",omitzero,inline"`
	String     param.Opt[string] `json:",omitzero,inline"`
	paramUnion
}

func (u VectorParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.FloatArray, u.String)
}
func (u *VectorParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *VectorParam) asAny() any {
	if !param.IsOmitted(u.FloatArray) {
		return &u.FloatArray
	} else if !param.IsOmitted(u.String) {
		return &u.String.Value
	}
	return nil
}

// The encoding to use for vectors in the response. Defaults to `float`.
type VectorEncoding string

const (
	VectorEncodingFloat  VectorEncoding = "float"
	VectorEncodingBase64 VectorEncoding = "base64"
)

// The billing information for a write request.
type WriteBilling struct {
	// The number of billable logical bytes written to the namespace.
	BillableLogicalBytesWritten int64 `json:"billable_logical_bytes_written" api:"required"`
	// The billing information for a query.
	Query QueryBilling `json:"query"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BillableLogicalBytesWritten respjson.Field
		Query                       respjson.Field
		ExtraFields                 map[string]respjson.Field
		raw                         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WriteBilling) RawJSON() string { return r.JSON.raw }
func (r *WriteBilling) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The performance information for a write request.
type WritePerformance struct {
	// Request time measured on the server, in milliseconds.
	ServerTotalMs int64 `json:"server_total_ms" api:"required"`
	// Time spent embedding text, in milliseconds. Only set when using a native
	// embedding model.
	EmbeddingMs int64 `json:"embedding_ms"`
	// The number of tokens embedded. Only set when using a native embedding model.
	EmbeddingTokens int64 `json:"embedding_tokens"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ServerTotalMs   respjson.Field
		EmbeddingMs     respjson.Field
		EmbeddingTokens respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WritePerformance) RawJSON() string { return r.JSON.raw }
func (r *WritePerformance) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The copy succeeded, with the result of its write.
type WriteResult struct {
	// The billing information for a write request.
	Billing WriteBilling `json:"billing" api:"required"`
	// A message describing the result of the write request.
	Message string `json:"message" api:"required"`
	// The number of rows affected by the write request.
	RowsAffected int64 `json:"rows_affected" api:"required"`
	// The status of the request.
	Status constant.Ok `json:"status" default:"OK"`
	// The IDs of documents that were deleted. Only included when `return_affected_ids`
	// is true and at least one document was deleted.
	DeletedIDs []ID `json:"deleted_ids" format:"uuid"`
	// The IDs of documents that were patched. Only included when `return_affected_ids`
	// is true and at least one document was patched.
	PatchedIDs []ID `json:"patched_ids" format:"uuid"`
	// The performance information for a write request.
	Performance WritePerformance `json:"performance"`
	// The number of rows deleted by the write request.
	RowsDeleted int64 `json:"rows_deleted"`
	// The number of rows patched by the write request.
	RowsPatched int64 `json:"rows_patched"`
	// Whether more documents match the filter for partial operations.
	RowsRemaining bool `json:"rows_remaining"`
	// The number of rows upserted by the write request.
	RowsUpserted int64 `json:"rows_upserted"`
	// The IDs of documents that were upserted. Only included when
	// `return_affected_ids` is true and at least one document was upserted.
	UpsertedIDs []ID `json:"upserted_ids" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Billing       respjson.Field
		Message       respjson.Field
		RowsAffected  respjson.Field
		Status        respjson.Field
		DeletedIDs    respjson.Field
		PatchedIDs    respjson.Field
		Performance   respjson.Field
		RowsDeleted   respjson.Field
		RowsPatched   respjson.Field
		RowsRemaining respjson.Field
		RowsUpserted  respjson.Field
		UpsertedIDs   respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WriteResult) RawJSON() string { return r.JSON.raw }
func (r *WriteResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The response to a successful write request.
type NamespaceBranchFromResponse struct {
	// The billing information for a write request.
	Billing WriteBilling `json:"billing" api:"required"`
	// A message describing the result of the write request.
	Message string `json:"message" api:"required"`
	// The number of rows affected by the write request.
	RowsAffected int64 `json:"rows_affected" api:"required"`
	// The status of the request.
	Status constant.Ok `json:"status" default:"OK"`
	// The IDs of documents that were deleted. Only included when `return_affected_ids`
	// is true and at least one document was deleted.
	DeletedIDs []ID `json:"deleted_ids" format:"uuid"`
	// The IDs of documents that were patched. Only included when `return_affected_ids`
	// is true and at least one document was patched.
	PatchedIDs []ID `json:"patched_ids" format:"uuid"`
	// The performance information for a write request.
	Performance WritePerformance `json:"performance"`
	// The number of rows deleted by the write request.
	RowsDeleted int64 `json:"rows_deleted"`
	// The number of rows patched by the write request.
	RowsPatched int64 `json:"rows_patched"`
	// Whether more documents match the filter for partial operations.
	RowsRemaining bool `json:"rows_remaining"`
	// The number of rows upserted by the write request.
	RowsUpserted int64 `json:"rows_upserted"`
	// The IDs of documents that were upserted. Only included when
	// `return_affected_ids` is true and at least one document was upserted.
	UpsertedIDs []ID `json:"upserted_ids" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Billing       respjson.Field
		Message       respjson.Field
		RowsAffected  respjson.Field
		Status        respjson.Field
		DeletedIDs    respjson.Field
		PatchedIDs    respjson.Field
		Performance   respjson.Field
		RowsDeleted   respjson.Field
		RowsPatched   respjson.Field
		RowsRemaining respjson.Field
		RowsUpserted  respjson.Field
		UpsertedIDs   respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NamespaceBranchFromResponse) RawJSON() string { return r.JSON.raw }
func (r *NamespaceBranchFromResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The response to a successful write request.
type NamespaceCopyFromResponse struct {
	// The billing information for a write request.
	Billing WriteBilling `json:"billing" api:"required"`
	// A message describing the result of the write request.
	Message string `json:"message" api:"required"`
	// The number of rows affected by the write request.
	RowsAffected int64 `json:"rows_affected" api:"required"`
	// The status of the request.
	Status constant.Ok `json:"status" default:"OK"`
	// The IDs of documents that were deleted. Only included when `return_affected_ids`
	// is true and at least one document was deleted.
	DeletedIDs []ID `json:"deleted_ids" format:"uuid"`
	// The IDs of documents that were patched. Only included when `return_affected_ids`
	// is true and at least one document was patched.
	PatchedIDs []ID `json:"patched_ids" format:"uuid"`
	// The performance information for a write request.
	Performance WritePerformance `json:"performance"`
	// The number of rows deleted by the write request.
	RowsDeleted int64 `json:"rows_deleted"`
	// The number of rows patched by the write request.
	RowsPatched int64 `json:"rows_patched"`
	// Whether more documents match the filter for partial operations.
	RowsRemaining bool `json:"rows_remaining"`
	// The number of rows upserted by the write request.
	RowsUpserted int64 `json:"rows_upserted"`
	// The IDs of documents that were upserted. Only included when
	// `return_affected_ids` is true and at least one document was upserted.
	UpsertedIDs []ID `json:"upserted_ids" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Billing       respjson.Field
		Message       respjson.Field
		RowsAffected  respjson.Field
		Status        respjson.Field
		DeletedIDs    respjson.Field
		PatchedIDs    respjson.Field
		Performance   respjson.Field
		RowsDeleted   respjson.Field
		RowsPatched   respjson.Field
		RowsRemaining respjson.Field
		RowsUpserted  respjson.Field
		UpsertedIDs   respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NamespaceCopyFromResponse) RawJSON() string { return r.JSON.raw }
func (r *NamespaceCopyFromResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The response to a successful namespace deletion request.
type NamespaceDeleteAllResponse struct {
	// The status of the request.
	Status constant.Ok `json:"status" default:"OK"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NamespaceDeleteAllResponse) RawJSON() string { return r.JSON.raw }
func (r *NamespaceDeleteAllResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The response to a successful query explain.
type NamespaceExplainQueryResponse struct {
	// The textual representation of the query plan.
	PlanText string `json:"plan_text"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PlanText    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NamespaceExplainQueryResponse) RawJSON() string { return r.JSON.raw }
func (r *NamespaceExplainQueryResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The response to a successful cache warm request.
type NamespaceHintCacheWarmResponse struct {
	// The status of the request.
	Status constant.Accepted `json:"status" default:"ACCEPTED"`
	// A message describing the result of the request.
	Message string `json:"message"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Message     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NamespaceHintCacheWarmResponse) RawJSON() string { return r.JSON.raw }
func (r *NamespaceHintCacheWarmResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The result of a multi-query.
type NamespaceMultiQueryResponse struct {
	// The billing information for a query.
	Billing QueryBilling `json:"billing" api:"required"`
	// The performance information for a query.
	Performance QueryPerformance `json:"performance" api:"required"`
	// The results of each subquery, in the same order as `queries`. With `rerank_by`,
	// a single result combining the subqueries' rows.
	Results []NamespaceMultiQueryResponseResult `json:"results" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Billing     respjson.Field
		Performance respjson.Field
		Results     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NamespaceMultiQueryResponse) RawJSON() string { return r.JSON.raw }
func (r *NamespaceMultiQueryResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The result of a query, or of one subquery of a multi-query. With `aggregate_by`,
// `aggregations` maps each aggregation's label to its value. With `group_by` as
// well, `aggregation_groups` holds one object per group instead, with its group
// key and the value of each aggregation.
type NamespaceMultiQueryResponseResult struct {
	// One object per group, sorted by group key. Only present when both `aggregate_by`
	// and `group_by` are set.
	AggregationGroups []AggregationGroup `json:"aggregation_groups"`
	// Maps the label of each aggregation in `aggregate_by` to its computed value. Only
	// present when `aggregate_by` is set without `group_by`.
	Aggregations map[string]any `json:"aggregations"`
	// The documents that matched the query, ordered by `rank_by`. Only present when
	// `rank_by` is set.
	Rows []Row `json:"rows"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AggregationGroups respjson.Field
		Aggregations      respjson.Field
		Rows              respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NamespaceMultiQueryResponseResult) RawJSON() string { return r.JSON.raw }
func (r *NamespaceMultiQueryResponseResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The result of a query. With `aggregate_by`, `aggregations` maps each
// aggregation's label to its value. With `group_by` as well, `aggregation_groups`
// holds one object per group instead, with its group key and the value of each
// aggregation.
type NamespaceQueryResponse struct {
	// The billing information for a query.
	Billing QueryBilling `json:"billing" api:"required"`
	// The performance information for a query.
	Performance QueryPerformance `json:"performance" api:"required"`
	// One object per group, sorted by group key. Only present when both `aggregate_by`
	// and `group_by` are set.
	AggregationGroups []AggregationGroup `json:"aggregation_groups"`
	// Maps the label of each aggregation in `aggregate_by` to its computed value. Only
	// present when `aggregate_by` is set without `group_by`.
	Aggregations map[string]any `json:"aggregations"`
	// The documents that matched the query, ordered by `rank_by`. Only present when
	// `rank_by` is set.
	Rows []Row `json:"rows"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Billing           respjson.Field
		Performance       respjson.Field
		AggregationGroups respjson.Field
		Aggregations      respjson.Field
		Rows              respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NamespaceQueryResponse) RawJSON() string { return r.JSON.raw }
func (r *NamespaceQueryResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The response to a successful recall evaluation.
type NamespaceRecallResponse struct {
	// The average number of documents retrieved by the approximate nearest neighbor
	// searches.
	AvgAnnCount float64 `json:"avg_ann_count" api:"required"`
	// The average number of documents retrieved by the exhaustive searches.
	AvgExhaustiveCount float64 `json:"avg_exhaustive_count" api:"required"`
	// The average recall of the queries.
	AvgRecall float64 `json:"avg_recall" api:"required"`
	// Ground truth data including query vectors and true nearest neighbors. Only
	// included when include_ground_truth is true.
	GroundTruth []NamespaceRecallResponseGroundTruth `json:"ground_truth"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AvgAnnCount        respjson.Field
		AvgExhaustiveCount respjson.Field
		AvgRecall          respjson.Field
		GroundTruth        respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NamespaceRecallResponse) RawJSON() string { return r.JSON.raw }
func (r *NamespaceRecallResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One of the searches the evaluation ran: its query vector, sampled at random from
// the namespace's vectors unless `rank_by` is set, and the query's true nearest
// neighbors, found by exhaustive search. Recall compares these neighbors to the
// results of the approximate nearest neighbor (ANN) search.
type NamespaceRecallResponseGroundTruth struct {
	// The true nearest neighbors with their distances and vectors.
	NearestNeighbors []Row `json:"nearest_neighbors" api:"required"`
	// The query vector used for this search.
	QueryVector []float64 `json:"query_vector" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		NearestNeighbors respjson.Field
		QueryVector      respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NamespaceRecallResponseGroundTruth) RawJSON() string { return r.JSON.raw }
func (r *NamespaceRecallResponseGroundTruth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NamespaceSchemaResponse map[string]AttributeSchemaConfig

// The response to a successful request to start a copy.
type NamespaceStartCopyFromResponse struct {
	// The token identifying the copy operation.
	Token string `json:"token" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Token       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NamespaceStartCopyFromResponse) RawJSON() string { return r.JSON.raw }
func (r *NamespaceStartCopyFromResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NamespaceUpdateSchemaResponse map[string]AttributeSchemaConfig

// The response to a successful write request.
type NamespaceWriteResponse struct {
	// The billing information for a write request.
	Billing WriteBilling `json:"billing" api:"required"`
	// A message describing the result of the write request.
	Message string `json:"message" api:"required"`
	// The number of rows affected by the write request.
	RowsAffected int64 `json:"rows_affected" api:"required"`
	// The status of the request.
	Status constant.Ok `json:"status" default:"OK"`
	// The IDs of documents that were deleted. Only included when `return_affected_ids`
	// is true and at least one document was deleted.
	DeletedIDs []ID `json:"deleted_ids" format:"uuid"`
	// The IDs of documents that were patched. Only included when `return_affected_ids`
	// is true and at least one document was patched.
	PatchedIDs []ID `json:"patched_ids" format:"uuid"`
	// The performance information for a write request.
	Performance WritePerformance `json:"performance"`
	// The number of rows deleted by the write request.
	RowsDeleted int64 `json:"rows_deleted"`
	// The number of rows patched by the write request.
	RowsPatched int64 `json:"rows_patched"`
	// Whether more documents match the filter for partial operations.
	RowsRemaining bool `json:"rows_remaining"`
	// The number of rows upserted by the write request.
	RowsUpserted int64 `json:"rows_upserted"`
	// The IDs of documents that were upserted. Only included when
	// `return_affected_ids` is true and at least one document was upserted.
	UpsertedIDs []ID `json:"upserted_ids" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Billing       respjson.Field
		Message       respjson.Field
		RowsAffected  respjson.Field
		Status        respjson.Field
		DeletedIDs    respjson.Field
		PatchedIDs    respjson.Field
		Performance   respjson.Field
		RowsDeleted   respjson.Field
		RowsPatched   respjson.Field
		RowsRemaining respjson.Field
		RowsUpserted  respjson.Field
		UpsertedIDs   respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NamespaceWriteResponse) RawJSON() string { return r.JSON.raw }
func (r *NamespaceWriteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NamespaceBranchFromParams struct {
	Namespace param.Opt[string] `path:"namespace,omitzero" api:"required" json:"-"`
	// The namespace to create an instant, copy-on-write clone of.
	SourceNamespace string `json:"source_namespace" api:"required"`
	paramObj
}

func (r NamespaceBranchFromParams) MarshalJSON() (data []byte, err error) {
	type shadow NamespaceBranchFromParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NamespaceBranchFromParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NamespaceCopyFromParams struct {
	Namespace param.Opt[string] `path:"namespace,omitzero" api:"required" json:"-"`
	// The namespace to copy documents from.
	SourceNamespace string `json:"source_namespace" api:"required"`
	// (Optional) An API key for the organization containing the source namespace. Omit
	// to copy from the same organization.
	SourceAPIKey param.Opt[string] `json:"source_api_key,omitzero"`
	// (Optional) The region of the source namespace, e.g. `aws-us-east-1`. Omit to
	// copy from the same region.
	SourceRegion param.Opt[string] `json:"source_region,omitzero"`
	// (Optional) The encryption configuration for the destination namespace.
	DestEncryption EncryptionParam `json:"dest_encryption,omitzero"`
	paramObj
}

func (r NamespaceCopyFromParams) MarshalJSON() (data []byte, err error) {
	type shadow NamespaceCopyFromParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NamespaceCopyFromParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NamespaceDeleteAllParams struct {
	Namespace param.Opt[string] `path:"namespace,omitzero" api:"required" json:"-"`
	paramObj
}

type NamespaceExplainQueryParams struct {
	Namespace param.Opt[string] `path:"namespace,omitzero" api:"required" json:"-"`
	// Number of documents to skip before returning results. Supported only in v2
	// queries with an explicit `rank_by` and `top_k` or `limit`.
	Offset param.Opt[int64] `json:"offset,omitzero"`
	// Alias for `limit.total`. The number of results to return.
	TopK param.Opt[int64] `json:"top_k,omitzero"`
	// Aggregations to compute over all documents in the namespace that match the
	// filters.
	AggregateBy map[string]any `json:"aggregate_by,omitzero"`
	// Computes additional values on documents returned by a query. Each key is the
	// name of the computed attribute; each value is an expression describing how to
	// compute it.
	ComputeAttributes map[string]any `json:"compute_attributes,omitzero"`
	// The consistency level for a query.
	Consistency NamespaceExplainQueryParamsConsistency `json:"consistency,omitzero"`
	// A function used to calculate vector similarity.
	//
	// Any of "cosine_distance", "euclidean_squared".
	DistanceMetric DistanceMetric `json:"distance_metric,omitzero"`
	// List of attribute names to exclude from the response. All other attributes will
	// be included in the response.
	ExcludeAttributes []string `json:"exclude_attributes,omitzero"`
	// Exact filters for attributes to refine search results for. Think of it as a SQL
	// WHERE clause.
	Filters any `json:"filters,omitzero"`
	// Groups documents by the specified attributes (the "group key") before computing
	// aggregates. Aggregates are computed separately for each group.
	GroupBy []any `json:"group_by,omitzero"`
	// Whether to include attributes in the response.
	IncludeAttributes IncludeAttributesParam `json:"include_attributes,omitzero"`
	// Limits the documents returned. Either a total, or an object that can also limit
	// how many documents share the same attribute values. With a model `rerank_by`,
	// sets how many candidates to retrieve before reranking.
	Limit LimitParam `json:"limit,omitzero"`
	// How to rank the documents in the namespace.
	RankBy any `json:"rank_by,omitzero"`
	// The encoding to use for vectors in the response. Defaults to `float`.
	//
	// Any of "float", "base64".
	VectorEncoding VectorEncoding `json:"vector_encoding,omitzero"`
	paramObj
}

func (r NamespaceExplainQueryParams) MarshalJSON() (data []byte, err error) {
	type shadow NamespaceExplainQueryParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NamespaceExplainQueryParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type NamespaceExplainQueryParamsConsistency struct {
	Strong   *NamespaceExplainQueryParamsConsistencyStrong   `json:",omitzero,inline"`
	Eventual *NamespaceExplainQueryParamsConsistencyEventual `json:",omitzero,inline"`
	paramUnion
}

func (u NamespaceExplainQueryParamsConsistency) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.Strong, u.Eventual)
}
func (u *NamespaceExplainQueryParamsConsistency) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *NamespaceExplainQueryParamsConsistency) asAny() any {
	if !param.IsOmitted(u.Strong) {
		return u.Strong
	} else if !param.IsOmitted(u.Eventual) {
		return u.Eventual
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u NamespaceExplainQueryParamsConsistency) GetMaxStalenessSeconds() *int64 {
	if vt := u.Eventual; vt != nil && vt.MaxStalenessSeconds.Valid() {
		return &vt.MaxStalenessSeconds.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u NamespaceExplainQueryParamsConsistency) GetLevel() *string {
	if vt := u.Strong; vt != nil {
		return (*string)(&vt.Level)
	} else if vt := u.Eventual; vt != nil {
		return (*string)(&vt.Level)
	}
	return nil
}

func init() {
	apijson.RegisterUnion[NamespaceExplainQueryParamsConsistency](
		"level",
		apijson.Discriminator[NamespaceExplainQueryParamsConsistencyStrong]("strong"),
		apijson.Discriminator[NamespaceExplainQueryParamsConsistencyEventual]("eventual"),
	)
}

func NewNamespaceExplainQueryParamsConsistencyStrong() NamespaceExplainQueryParamsConsistencyStrong {
	return NamespaceExplainQueryParamsConsistencyStrong{
		Level: "strong",
	}
}

// Strong consistency. Requires a round-trip to object storage to fetch the latest
// writes.
//
// This struct has a constant value, construct it with
// [NewNamespaceExplainQueryParamsConsistencyStrong].
type NamespaceExplainQueryParamsConsistencyStrong struct {
	Level constant.Strong `json:"level" default:"strong"`
	paramObj
}

func (r NamespaceExplainQueryParamsConsistencyStrong) MarshalJSON() (data []byte, err error) {
	type shadow NamespaceExplainQueryParamsConsistencyStrong
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NamespaceExplainQueryParamsConsistencyStrong) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Eventual consistency. Does not require a round-trip to object storage, but may
// not see the latest writes.
//
// The property Level is required.
type NamespaceExplainQueryParamsConsistencyEventual struct {
	// How long the query may reuse the node's cached view of the namespace before
	// refreshing it from object storage. Defaults to 60.
	MaxStalenessSeconds param.Opt[int64] `json:"max_staleness_seconds,omitzero"`
	// This field can be elided, and will marshal its zero value as "eventual".
	Level constant.Eventual `json:"level" default:"eventual"`
	paramObj
}

func (r NamespaceExplainQueryParamsConsistencyEventual) MarshalJSON() (data []byte, err error) {
	type shadow NamespaceExplainQueryParamsConsistencyEventual
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NamespaceExplainQueryParamsConsistencyEventual) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NamespaceHintCacheWarmParams struct {
	Namespace param.Opt[string] `path:"namespace,omitzero" api:"required" json:"-"`
	paramObj
}

type NamespaceMetadataParams struct {
	Namespace param.Opt[string] `path:"namespace,omitzero" api:"required" json:"-"`
	paramObj
}

type NamespaceMultiQueryParams struct {
	Namespace param.Opt[string] `path:"namespace,omitzero" api:"required" json:"-"`
	// The queries to run. Each query has the same parameters as a single query.
	Queries []NamespaceMultiQueryParamsQuery `json:"queries,omitzero" api:"required"`
	// Number of reranked documents to skip before returning results. Requires
	// `rerank_by` and `limit`.
	Offset param.Opt[int64] `json:"offset,omitzero"`
	// The consistency level for a query.
	Consistency NamespaceMultiQueryParamsConsistency `json:"consistency,omitzero"`
	// Limits the total number of reranked documents returned.
	Limit RerankLimitParam `json:"limit,omitzero"`
	// How to combine the rows returned by each sub-query into a single ranked list.
	RerankBy any `json:"rerank_by,omitzero"`
	// The encoding to use for vectors in the response. Defaults to `float`.
	//
	// Any of "float", "base64".
	VectorEncoding VectorEncoding `json:"vector_encoding,omitzero"`
	paramObj
}

func (r NamespaceMultiQueryParams) MarshalJSON() (data []byte, err error) {
	type shadow NamespaceMultiQueryParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NamespaceMultiQueryParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Query, filter, full-text search and vector search documents.
type NamespaceMultiQueryParamsQuery struct {
	// Number of documents to skip before returning results. Supported only in v2
	// queries with an explicit `rank_by` and `top_k` or `limit`.
	Offset param.Opt[int64] `json:"offset,omitzero"`
	// Alias for `limit.total`. The number of results to return.
	TopK param.Opt[int64] `json:"top_k,omitzero"`
	// Aggregations to compute over all documents in the namespace that match the
	// filters.
	AggregateBy map[string]any `json:"aggregate_by,omitzero"`
	// Computes additional values on documents returned by a query. Each key is the
	// name of the computed attribute; each value is an expression describing how to
	// compute it.
	ComputeAttributes map[string]any `json:"compute_attributes,omitzero"`
	// A function used to calculate vector similarity.
	//
	// Any of "cosine_distance", "euclidean_squared".
	DistanceMetric DistanceMetric `json:"distance_metric,omitzero"`
	// List of attribute names to exclude from the response. All other attributes will
	// be included in the response.
	ExcludeAttributes []string `json:"exclude_attributes,omitzero"`
	// Exact filters for attributes to refine search results for. Think of it as a SQL
	// WHERE clause.
	Filters any `json:"filters,omitzero"`
	// Groups documents by the specified attributes (the "group key") before computing
	// aggregates. Aggregates are computed separately for each group.
	GroupBy []any `json:"group_by,omitzero"`
	// Whether to include attributes in the response.
	IncludeAttributes IncludeAttributesParam `json:"include_attributes,omitzero"`
	// Limits the documents returned. Either a total, or an object that can also limit
	// how many documents share the same attribute values. With a model `rerank_by`,
	// sets how many candidates to retrieve before reranking.
	Limit LimitParam `json:"limit,omitzero"`
	// How to rank the documents in the namespace.
	RankBy any `json:"rank_by,omitzero"`
	paramObj
}

func (r NamespaceMultiQueryParamsQuery) MarshalJSON() (data []byte, err error) {
	type shadow NamespaceMultiQueryParamsQuery
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NamespaceMultiQueryParamsQuery) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type NamespaceMultiQueryParamsConsistency struct {
	Strong   *NamespaceMultiQueryParamsConsistencyStrong   `json:",omitzero,inline"`
	Eventual *NamespaceMultiQueryParamsConsistencyEventual `json:",omitzero,inline"`
	paramUnion
}

func (u NamespaceMultiQueryParamsConsistency) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.Strong, u.Eventual)
}
func (u *NamespaceMultiQueryParamsConsistency) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *NamespaceMultiQueryParamsConsistency) asAny() any {
	if !param.IsOmitted(u.Strong) {
		return u.Strong
	} else if !param.IsOmitted(u.Eventual) {
		return u.Eventual
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u NamespaceMultiQueryParamsConsistency) GetMaxStalenessSeconds() *int64 {
	if vt := u.Eventual; vt != nil && vt.MaxStalenessSeconds.Valid() {
		return &vt.MaxStalenessSeconds.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u NamespaceMultiQueryParamsConsistency) GetLevel() *string {
	if vt := u.Strong; vt != nil {
		return (*string)(&vt.Level)
	} else if vt := u.Eventual; vt != nil {
		return (*string)(&vt.Level)
	}
	return nil
}

func init() {
	apijson.RegisterUnion[NamespaceMultiQueryParamsConsistency](
		"level",
		apijson.Discriminator[NamespaceMultiQueryParamsConsistencyStrong]("strong"),
		apijson.Discriminator[NamespaceMultiQueryParamsConsistencyEventual]("eventual"),
	)
}

func NewNamespaceMultiQueryParamsConsistencyStrong() NamespaceMultiQueryParamsConsistencyStrong {
	return NamespaceMultiQueryParamsConsistencyStrong{
		Level: "strong",
	}
}

// Strong consistency. Requires a round-trip to object storage to fetch the latest
// writes.
//
// This struct has a constant value, construct it with
// [NewNamespaceMultiQueryParamsConsistencyStrong].
type NamespaceMultiQueryParamsConsistencyStrong struct {
	Level constant.Strong `json:"level" default:"strong"`
	paramObj
}

func (r NamespaceMultiQueryParamsConsistencyStrong) MarshalJSON() (data []byte, err error) {
	type shadow NamespaceMultiQueryParamsConsistencyStrong
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NamespaceMultiQueryParamsConsistencyStrong) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Eventual consistency. Does not require a round-trip to object storage, but may
// not see the latest writes.
//
// The property Level is required.
type NamespaceMultiQueryParamsConsistencyEventual struct {
	// How long the query may reuse the node's cached view of the namespace before
	// refreshing it from object storage. Defaults to 60.
	MaxStalenessSeconds param.Opt[int64] `json:"max_staleness_seconds,omitzero"`
	// This field can be elided, and will marshal its zero value as "eventual".
	Level constant.Eventual `json:"level" default:"eventual"`
	paramObj
}

func (r NamespaceMultiQueryParamsConsistencyEventual) MarshalJSON() (data []byte, err error) {
	type shadow NamespaceMultiQueryParamsConsistencyEventual
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NamespaceMultiQueryParamsConsistencyEventual) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NamespaceOperationParams struct {
	Namespace param.Opt[string] `path:"namespace,omitzero" api:"required" json:"-"`
	paramObj
}

type NamespaceOperationsParams struct {
	Namespace param.Opt[string] `path:"namespace,omitzero" api:"required" json:"-"`
	// Pass next_cursor from the previous response to retrieve the next page.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// The maximum number of operations to return per page.
	PageSize param.Opt[int64] `query:"page_size,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [NamespaceOperationsParams]'s query parameters as
// `url.Values`.
func (r NamespaceOperationsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type NamespacePollCopyFromParams struct {
	Namespace param.Opt[string] `path:"namespace,omitzero" api:"required" json:"-"`
	paramObj
}

type NamespaceQueryParams struct {
	Namespace param.Opt[string] `path:"namespace,omitzero" api:"required" json:"-"`
	// Number of documents to skip before returning results. Supported only in v2
	// queries with an explicit `rank_by` and `top_k` or `limit`.
	Offset param.Opt[int64] `json:"offset,omitzero"`
	// Alias for `limit.total`. The number of results to return.
	TopK param.Opt[int64] `json:"top_k,omitzero"`
	// Aggregations to compute over all documents in the namespace that match the
	// filters.
	AggregateBy map[string]any `json:"aggregate_by,omitzero"`
	// Computes additional values on documents returned by a query. Each key is the
	// name of the computed attribute; each value is an expression describing how to
	// compute it.
	ComputeAttributes map[string]any `json:"compute_attributes,omitzero"`
	// The consistency level for a query.
	Consistency NamespaceQueryParamsConsistency `json:"consistency,omitzero"`
	// A function used to calculate vector similarity.
	//
	// Any of "cosine_distance", "euclidean_squared".
	DistanceMetric DistanceMetric `json:"distance_metric,omitzero"`
	// List of attribute names to exclude from the response. All other attributes will
	// be included in the response.
	ExcludeAttributes []string `json:"exclude_attributes,omitzero"`
	// Exact filters for attributes to refine search results for. Think of it as a SQL
	// WHERE clause.
	Filters any `json:"filters,omitzero"`
	// Groups documents by the specified attributes (the "group key") before computing
	// aggregates. Aggregates are computed separately for each group.
	GroupBy []any `json:"group_by,omitzero"`
	// Whether to include attributes in the response.
	IncludeAttributes IncludeAttributesParam `json:"include_attributes,omitzero"`
	// Limits the documents returned. Either a total, or an object that can also limit
	// how many documents share the same attribute values. With a model `rerank_by`,
	// sets how many candidates to retrieve before reranking.
	Limit LimitParam `json:"limit,omitzero"`
	// How to rank the documents in the namespace.
	RankBy any `json:"rank_by,omitzero"`
	// Rerank retrieved candidates with a model.
	RerankBy RerankModelParams `json:"rerank_by,omitzero"`
	// The encoding to use for vectors in the response. Defaults to `float`.
	//
	// Any of "float", "base64".
	VectorEncoding VectorEncoding `json:"vector_encoding,omitzero"`
	paramObj
}

func (r NamespaceQueryParams) MarshalJSON() (data []byte, err error) {
	type shadow NamespaceQueryParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NamespaceQueryParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type NamespaceQueryParamsConsistency struct {
	Strong   *NamespaceQueryParamsConsistencyStrong   `json:",omitzero,inline"`
	Eventual *NamespaceQueryParamsConsistencyEventual `json:",omitzero,inline"`
	paramUnion
}

func (u NamespaceQueryParamsConsistency) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.Strong, u.Eventual)
}
func (u *NamespaceQueryParamsConsistency) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *NamespaceQueryParamsConsistency) asAny() any {
	if !param.IsOmitted(u.Strong) {
		return u.Strong
	} else if !param.IsOmitted(u.Eventual) {
		return u.Eventual
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u NamespaceQueryParamsConsistency) GetMaxStalenessSeconds() *int64 {
	if vt := u.Eventual; vt != nil && vt.MaxStalenessSeconds.Valid() {
		return &vt.MaxStalenessSeconds.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u NamespaceQueryParamsConsistency) GetLevel() *string {
	if vt := u.Strong; vt != nil {
		return (*string)(&vt.Level)
	} else if vt := u.Eventual; vt != nil {
		return (*string)(&vt.Level)
	}
	return nil
}

func init() {
	apijson.RegisterUnion[NamespaceQueryParamsConsistency](
		"level",
		apijson.Discriminator[NamespaceQueryParamsConsistencyStrong]("strong"),
		apijson.Discriminator[NamespaceQueryParamsConsistencyEventual]("eventual"),
	)
}

func NewNamespaceQueryParamsConsistencyStrong() NamespaceQueryParamsConsistencyStrong {
	return NamespaceQueryParamsConsistencyStrong{
		Level: "strong",
	}
}

// Strong consistency. Requires a round-trip to object storage to fetch the latest
// writes.
//
// This struct has a constant value, construct it with
// [NewNamespaceQueryParamsConsistencyStrong].
type NamespaceQueryParamsConsistencyStrong struct {
	Level constant.Strong `json:"level" default:"strong"`
	paramObj
}

func (r NamespaceQueryParamsConsistencyStrong) MarshalJSON() (data []byte, err error) {
	type shadow NamespaceQueryParamsConsistencyStrong
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NamespaceQueryParamsConsistencyStrong) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Eventual consistency. Does not require a round-trip to object storage, but may
// not see the latest writes.
//
// The property Level is required.
type NamespaceQueryParamsConsistencyEventual struct {
	// How long the query may reuse the node's cached view of the namespace before
	// refreshing it from object storage. Defaults to 60.
	MaxStalenessSeconds param.Opt[int64] `json:"max_staleness_seconds,omitzero"`
	// This field can be elided, and will marshal its zero value as "eventual".
	Level constant.Eventual `json:"level" default:"eventual"`
	paramObj
}

func (r NamespaceQueryParamsConsistencyEventual) MarshalJSON() (data []byte, err error) {
	type shadow NamespaceQueryParamsConsistencyEventual
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NamespaceQueryParamsConsistencyEventual) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NamespaceRecallParams struct {
	Namespace param.Opt[string] `path:"namespace,omitzero" api:"required" json:"-"`
	// Include ground truth data (query vectors and true nearest neighbors) in the
	// response.
	IncludeGroundTruth param.Opt[bool] `json:"include_ground_truth,omitzero"`
	// The number of searches to run. Defaults to 25 when `rank_by` is omitted. When
	// `rank_by` is set, omit `num` or set it to 1.
	Num param.Opt[int64] `json:"num,omitzero"`
	// Search for `top_k` nearest neighbors.
	TopK param.Opt[int64] `json:"top_k,omitzero"`
	// Filter by attributes. Same syntax as the query endpoint.
	Filters any `json:"filters,omitzero"`
	// The ranking function to evaluate recall for. If provided, `num` must be either
	// null or 1.
	RankBy any `json:"rank_by,omitzero"`
	paramObj
}

func (r NamespaceRecallParams) MarshalJSON() (data []byte, err error) {
	type shadow NamespaceRecallParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NamespaceRecallParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NamespaceSchemaParams struct {
	Namespace param.Opt[string] `path:"namespace,omitzero" api:"required" json:"-"`
	paramObj
}

type NamespaceStartCopyFromParams struct {
	Namespace param.Opt[string] `path:"namespace,omitzero" api:"required" json:"-"`
	// The namespace to copy documents from.
	SourceNamespace string `json:"source_namespace" api:"required"`
	// (Optional) An API key for the organization containing the source namespace. Omit
	// to copy from the same organization.
	SourceAPIKey param.Opt[string] `json:"source_api_key,omitzero"`
	// (Optional) The region of the source namespace, e.g. `aws-us-east-1`. Omit to
	// copy from the same region.
	SourceRegion param.Opt[string] `json:"source_region,omitzero"`
	// (Optional) The encryption configuration for the destination namespace.
	DestEncryption EncryptionParam `json:"dest_encryption,omitzero"`
	paramObj
}

func (r NamespaceStartCopyFromParams) MarshalJSON() (data []byte, err error) {
	type shadow NamespaceStartCopyFromParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NamespaceStartCopyFromParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NamespaceUpdateMetadataParams struct {
	Namespace param.Opt[string] `path:"namespace,omitzero" api:"required" json:"-"`
	// Request to update namespace metadata configuration.
	NamespaceMetadataPatch NamespaceMetadataPatchParam
	paramObj
}

func (r NamespaceUpdateMetadataParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.NamespaceMetadataPatch)
}
func (r *NamespaceUpdateMetadataParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NamespaceUpdateSchemaParams struct {
	Namespace param.Opt[string] `path:"namespace,omitzero" api:"required" json:"-"`
	// The desired schema for the namespace.
	Schema map[string]AttributeSchemaParam
	paramObj
}

func (r NamespaceUpdateSchemaParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Schema)
}
func (r *NamespaceUpdateSchemaParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NamespaceWriteParams struct {
	Namespace param.Opt[string] `path:"namespace,omitzero" api:"required" json:"-"`
	// If `true`, ensures the namespace is created, even if the request writes no
	// documents. Creating an empty namespace requires the `id` type to be declared in
	// `schema`. If `false`, a namespace is never created, and a 404 is returned if it
	// does not exist. If omitted, a namespace is created by the first request that
	// writes documents.
	CreateNamespace param.Opt[bool] `json:"create_namespace,omitzero"`
	// If `true`, a `delete_by_filter` that matches more than the maximum number of
	// documents (see https://turbopuffer.com/docs/limits) deletes up to that maximum,
	// and sets `rows_remaining` in the response if more documents may match. Repeat
	// the request to delete the rest. If `false`, such a request fails and deletes
	// nothing.
	DeleteByFilterAllowPartial param.Opt[bool] `json:"delete_by_filter_allow_partial,omitzero"`
	// Disables write throttling (HTTP 429 responses) when a namespace's unindexed data
	// exceeds its limit, such as during initial data loading or bulk updates. While
	// over the limit, strongly consistent queries fail, so use eventual consistency
	// instead, which searches only part of the unindexed data.
	DisableBackpressure param.Opt[bool] `json:"disable_backpressure,omitzero"`
	// If `true`, a `patch_by_filter` that matches more than the maximum number of
	// documents (see https://turbopuffer.com/docs/limits) patches up to that maximum,
	// and sets `rows_remaining` in the response if more documents may match. Repeat
	// the request to patch the rest. If `false`, such a request fails and patches
	// nothing.
	PatchByFilterAllowPartial param.Opt[bool] `json:"patch_by_filter_allow_partial,omitzero"`
	// If true, return the IDs of affected rows (deleted, patched, upserted) in the
	// response. For filtered and conditional writes, only IDs for writes that
	// succeeded will be included.
	ReturnAffectedIDs param.Opt[bool] `json:"return_affected_ids,omitzero"`
	// Creates an instant, copy-on-write clone of another namespace. The destination
	// namespace must be empty. After branching, writes to either namespace don't
	// affect the other.
	BranchFromNamespace BranchFromNamespaceParams `json:"branch_from_namespace,omitzero"`
	// Copies all documents from another namespace into this one. The destination
	// namespace must be empty. Either the name of a namespace in the same organization
	// and region, or a configuration object to copy from another organization or
	// region.
	CopyFromNamespace CopyFromNamespaceParams `json:"copy_from_namespace,omitzero"`
	// Deletes every document that matches this filter. Uses the same syntax as
	// `filters` in a query. Applied before any other write operations in the same
	// request. `delete_condition` doesn't apply to it.
	DeleteByFilter any `json:"delete_by_filter,omitzero"`
	// A condition evaluated against the current value of each document targeted by a
	// delete write. Only documents that pass the condition are deleted.
	DeleteCondition any `json:"delete_condition,omitzero"`
	// The IDs of documents to delete.
	Deletes []IDParam `json:"deletes,omitzero" format:"uuid"`
	// A function used to calculate vector similarity.
	//
	// Any of "cosine_distance", "euclidean_squared".
	DistanceMetric DistanceMetric `json:"distance_metric,omitzero"`
	// The encryption configuration for a namespace.
	Encryption EncryptionParam `json:"encryption,omitzero"`
	// Sets the attributes in `patch` on every document that matches `filters`. Applied
	// after `delete_by_filter` but before any other write operations in the same
	// request.
	PatchByFilter NamespaceWriteParamsPatchByFilter `json:"patch_by_filter,omitzero"`
	// Documents to patch, in a columnar format. Like `upsert_columns`, but only the
	// specified attributes are written. Patches to IDs that don't exist are ignored.
	// Vector attributes and embedding sources can't be patched.
	PatchColumns ColumnsParam `json:"patch_columns,omitzero"`
	// A condition evaluated against the current value of each document targeted by a
	// patch write. Only documents that pass the condition are patched.
	PatchCondition any `json:"patch_condition,omitzero"`
	// Documents to patch, in a row-based format. Like `upsert_rows`, but only the
	// specified attributes are written. Patches to IDs that don't exist are ignored.
	// Vector attributes and embedding sources can't be patched.
	PatchRows []RowParam `json:"patch_rows,omitzero"`
	// The schema of the attributes attached to the documents.
	Schema map[string]AttributeSchemaParam `json:"schema,omitzero"`
	// Configuration for namespace sharding, which partitions a namespace's documents
	// across multiple internal shards to scale indexing and query throughput beyond a
	// single machine. Sharding can only be configured on a namespace's inaugural
	// write, and cannot be added to or changed on an existing namespace.
	Sharding ShardingConfigParam `json:"sharding,omitzero"`
	// Documents to upsert, in a columnar format. Existing documents with matching IDs
	// are overwritten entirely. Use `patch_columns` to update only specific
	// attributes.
	UpsertColumns ColumnsParam `json:"upsert_columns,omitzero"`
	// A condition evaluated against the current value of each document targeted by an
	// upsert write. Only documents that pass the condition are upserted.
	UpsertCondition any `json:"upsert_condition,omitzero"`
	// Documents to upsert, in a row-based format. Each row has an `id` and any number
	// of other attributes. Existing documents with matching IDs are overwritten
	// entirely. Use `patch_rows` to update only specific attributes. If the namespace
	// has vector attributes, every document must include all of them.
	UpsertRows []RowParam `json:"upsert_rows,omitzero"`
	paramObj
}

func (r NamespaceWriteParams) MarshalJSON() (data []byte, err error) {
	type shadow NamespaceWriteParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NamespaceWriteParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sets the attributes in `patch` on every document that matches `filters`. Applied
// after `delete_by_filter` but before any other write operations in the same
// request.
//
// The properties Filters, Patch are required.
type NamespaceWriteParamsPatchByFilter struct {
	// Filter by attributes. Same syntax as the query endpoint.
	Filters any `json:"filters,omitzero" api:"required"`
	// The attributes to set on each matching document, mapped to their new values.
	// Vector attributes and embedding sources can't be patched.
	Patch map[string]any `json:"patch,omitzero" api:"required"`
	paramObj
}

func (r NamespaceWriteParamsPatchByFilter) MarshalJSON() (data []byte, err error) {
	type shadow NamespaceWriteParamsPatchByFilter
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NamespaceWriteParamsPatchByFilter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
