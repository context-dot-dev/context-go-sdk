// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package contextdev

import (
	"context"
	"net/http"
	"net/url"
	"slices"

	"github.com/context-dot-dev/context-go-sdk/v2/internal/apijson"
	"github.com/context-dot-dev/context-go-sdk/v2/internal/apiquery"
	"github.com/context-dot-dev/context-go-sdk/v2/internal/requestconfig"
	"github.com/context-dot-dev/context-go-sdk/v2/option"
	"github.com/context-dot-dev/context-go-sdk/v2/packages/param"
	"github.com/context-dot-dev/context-go-sdk/v2/packages/respjson"
)

// Turn websites into structured data, competitor lists, and font files.
//
// IndustryService contains methods and other services that help with interacting
// with the context.dev API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIndustryService] method instead.
type IndustryService struct {
	options []option.RequestOption
}

// NewIndustryService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewIndustryService(opts ...option.RequestOption) (r IndustryService) {
	r = IndustryService{}
	r.options = opts
	return
}

// Turn a company's domain or name into NAICS industry codes, with a confidence
// level for each.
//
// Deprecated: deprecated
func (r *IndustryService) GetNaics(ctx context.Context, query IndustryGetNaicsParams, opts ...option.RequestOption) (res *IndustryGetNaicsResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "web/naics"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Turn a company's domain or name into SIC industry codes, with a confidence level
// for each. Choose the original 1987 codes or the latest SEC list.
//
// Deprecated: deprecated
func (r *IndustryService) GetSic(ctx context.Context, query IndustryGetSicParams, opts ...option.RequestOption) (res *IndustryGetSicResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "web/sic"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type IndustryGetNaicsResponse struct {
	// Unique ID of this request, also in `X-Request-Id`. Include it when contacting
	// support.
	RequestID string `json:"request_id" api:"required" format:"uuid"`
	// NAICS codes for the company.
	Codes []IndustryGetNaicsResponseCode `json:"codes"`
	// Domain of the company.
	Domain string `json:"domain"`
	// Credits this request used and your remaining balance.
	KeyMetadata IndustryGetNaicsResponseKeyMetadata `json:"key_metadata"`
	// `true` when time ran out, so only the results that finished are included.
	Partial bool `json:"partial"`
	// Always `ok` on success.
	Status string `json:"status"`
	// Always `naics`.
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RequestID   respjson.Field
		Codes       respjson.Field
		Domain      respjson.Field
		KeyMetadata respjson.Field
		Partial     respjson.Field
		Status      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IndustryGetNaicsResponse) RawJSON() string { return r.JSON.raw }
func (r *IndustryGetNaicsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IndustryGetNaicsResponseCode struct {
	// NAICS code.
	Code string `json:"code" api:"required"`
	// How well this code fits the company.
	//
	// Any of "high", "medium", "low".
	Confidence string `json:"confidence" api:"required"`
	// Title of the NAICS code.
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Confidence  respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IndustryGetNaicsResponseCode) RawJSON() string { return r.JSON.raw }
func (r *IndustryGetNaicsResponseCode) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Credits this request used and your remaining balance.
type IndustryGetNaicsResponseKeyMetadata struct {
	// Credits charged for this request.
	CreditsConsumed int64 `json:"credits_consumed" api:"required"`
	// Credits your organization has left after this request.
	CreditsRemaining int64 `json:"credits_remaining" api:"required"`
	// True when this request ran above the normal concurrency limit at 2× the usual
	// credit cost.
	Burst bool `json:"burst"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreditsConsumed  respjson.Field
		CreditsRemaining respjson.Field
		Burst            respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IndustryGetNaicsResponseKeyMetadata) RawJSON() string { return r.JSON.raw }
func (r *IndustryGetNaicsResponseKeyMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IndustryGetSicResponse struct {
	// Unique ID of this request, also in `X-Request-Id`. Include it when contacting
	// support.
	RequestID string `json:"request_id" api:"required" format:"uuid"`
	// SIC list used for this result.
	//
	// Any of "original_sic", "latest_sec".
	Classification IndustryGetSicResponseClassification `json:"classification"`
	// SIC codes for the company.
	Codes []IndustryGetSicResponseCode `json:"codes"`
	// Domain of the company.
	Domain string `json:"domain"`
	// Credits this request used and your remaining balance.
	KeyMetadata IndustryGetSicResponseKeyMetadata `json:"key_metadata"`
	// `true` when time ran out, so only the results that finished are included.
	Partial bool `json:"partial"`
	// Always `ok` on success.
	Status string `json:"status"`
	// Always `sic`.
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RequestID      respjson.Field
		Classification respjson.Field
		Codes          respjson.Field
		Domain         respjson.Field
		KeyMetadata    respjson.Field
		Partial        respjson.Field
		Status         respjson.Field
		Type           respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IndustryGetSicResponse) RawJSON() string { return r.JSON.raw }
func (r *IndustryGetSicResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SIC list used for this result.
type IndustryGetSicResponseClassification string

const (
	IndustryGetSicResponseClassificationOriginalSic IndustryGetSicResponseClassification = "original_sic"
	IndustryGetSicResponseClassificationLatestSec   IndustryGetSicResponseClassification = "latest_sec"
)

type IndustryGetSicResponseCode struct {
	// Four-digit SIC code.
	Code string `json:"code" api:"required"`
	// How well this code fits the company.
	//
	// Any of "high", "medium", "low".
	Confidence string `json:"confidence" api:"required"`
	// Title of the SIC code.
	Name string `json:"name" api:"required"`
	// Two-digit major group, from the first two digits of the code. Only with
	// `original_sic`.
	MajorGroup string `json:"majorGroup"`
	// Name of the major group. Only with `original_sic`.
	MajorGroupName string `json:"majorGroupName"`
	// SEC office that reviews filings under this code. Only with `latest_sec`.
	Office string `json:"office"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code           respjson.Field
		Confidence     respjson.Field
		Name           respjson.Field
		MajorGroup     respjson.Field
		MajorGroupName respjson.Field
		Office         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IndustryGetSicResponseCode) RawJSON() string { return r.JSON.raw }
func (r *IndustryGetSicResponseCode) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Credits this request used and your remaining balance.
type IndustryGetSicResponseKeyMetadata struct {
	// Credits charged for this request.
	CreditsConsumed int64 `json:"credits_consumed" api:"required"`
	// Credits your organization has left after this request.
	CreditsRemaining int64 `json:"credits_remaining" api:"required"`
	// True when this request ran above the normal concurrency limit at 2× the usual
	// credit cost.
	Burst bool `json:"burst"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreditsConsumed  respjson.Field
		CreditsRemaining respjson.Field
		Burst            respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IndustryGetSicResponseKeyMetadata) RawJSON() string { return r.JSON.raw }
func (r *IndustryGetSicResponseKeyMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IndustryGetNaicsParams struct {
	// Domain or name of the company to classify.
	Input string `query:"input" api:"required" json:"-"`
	// Maximum number of codes to return, from 1 to 10. Defaults to 5.
	MaxResults param.Opt[int64] `query:"maxResults,omitzero" json:"-"`
	// Minimum number of codes to return. Defaults to 1.
	MinResults param.Opt[int64] `query:"minResults,omitzero" json:"-"`
	// Comma-separated labels, such as `production,team-alpha`. Filter usage and logs
	// by them.
	Tags []string `query:"tags,omitzero" json:"-"`
	// How long to wait, and what to return when time runs out.
	TimeoutOpts IndustryGetNaicsParamsTimeoutOpts `query:"timeoutOpts,omitzero" json:"-"`
	// `enabled` turns on zero data retention. Returns 403 `ZDR_NOT_ENABLED` unless
	// your organization has ZDR.
	//
	// Any of "enabled", "disabled".
	Zdr IndustryGetNaicsParamsZdr `query:"zdr,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [IndustryGetNaicsParams]'s query parameters as `url.Values`.
func (r IndustryGetNaicsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// How long to wait, and what to return when time runs out.
//
// The property Milliseconds is required.
type IndustryGetNaicsParamsTimeoutOpts struct {
	// Time limit in milliseconds.
	Milliseconds int64 `query:"milliseconds" api:"required" json:"-"`
	// `fail` returns 408 at the deadline. `return-partial` returns whatever finished
	// in time.
	//
	// Any of "fail", "return-partial".
	Behavior string `query:"behavior,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [IndustryGetNaicsParamsTimeoutOpts]'s query parameters as
// `url.Values`.
func (r IndustryGetNaicsParamsTimeoutOpts) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// `enabled` turns on zero data retention. Returns 403 `ZDR_NOT_ENABLED` unless
// your organization has ZDR.
type IndustryGetNaicsParamsZdr string

const (
	IndustryGetNaicsParamsZdrEnabled  IndustryGetNaicsParamsZdr = "enabled"
	IndustryGetNaicsParamsZdrDisabled IndustryGetNaicsParamsZdr = "disabled"
)

type IndustryGetSicParams struct {
	// Domain or name of the company to classify.
	Input string `query:"input" api:"required" json:"-"`
	// Maximum number of codes to return, from 1 to 10. Defaults to 5.
	MaxResults param.Opt[int64] `query:"maxResults,omitzero" json:"-"`
	// Minimum number of codes to return. Defaults to 1.
	MinResults param.Opt[int64] `query:"minResults,omitzero" json:"-"`
	// Comma-separated labels, such as `production,team-alpha`. Filter usage and logs
	// by them.
	Tags []string `query:"tags,omitzero" json:"-"`
	// How long to wait, and what to return when time runs out.
	TimeoutOpts IndustryGetSicParamsTimeoutOpts `query:"timeoutOpts,omitzero" json:"-"`
	// SIC list to use: `original_sic` (1987) or `latest_sec` (the current SEC list).
	//
	// Any of "original_sic", "latest_sec".
	Type IndustryGetSicParamsType `query:"type,omitzero" json:"-"`
	// `enabled` turns on zero data retention. Returns 403 `ZDR_NOT_ENABLED` unless
	// your organization has ZDR.
	//
	// Any of "enabled", "disabled".
	Zdr IndustryGetSicParamsZdr `query:"zdr,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [IndustryGetSicParams]'s query parameters as `url.Values`.
func (r IndustryGetSicParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// How long to wait, and what to return when time runs out.
//
// The property Milliseconds is required.
type IndustryGetSicParamsTimeoutOpts struct {
	// Time limit in milliseconds.
	Milliseconds int64 `query:"milliseconds" api:"required" json:"-"`
	// `fail` returns 408 at the deadline. `return-partial` returns whatever finished
	// in time.
	//
	// Any of "fail", "return-partial".
	Behavior string `query:"behavior,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [IndustryGetSicParamsTimeoutOpts]'s query parameters as
// `url.Values`.
func (r IndustryGetSicParamsTimeoutOpts) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// SIC list to use: `original_sic` (1987) or `latest_sec` (the current SEC list).
type IndustryGetSicParamsType string

const (
	IndustryGetSicParamsTypeOriginalSic IndustryGetSicParamsType = "original_sic"
	IndustryGetSicParamsTypeLatestSec   IndustryGetSicParamsType = "latest_sec"
)

// `enabled` turns on zero data retention. Returns 403 `ZDR_NOT_ENABLED` unless
// your organization has ZDR.
type IndustryGetSicParamsZdr string

const (
	IndustryGetSicParamsZdrEnabled  IndustryGetSicParamsZdr = "enabled"
	IndustryGetSicParamsZdrDisabled IndustryGetSicParamsZdr = "disabled"
)
