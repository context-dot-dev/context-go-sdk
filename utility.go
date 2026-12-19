// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package contextdev

import (
	"context"
	"net/http"
	"slices"

	"github.com/context-dot-dev/context-go-sdk/v2/internal/apijson"
	"github.com/context-dot-dev/context-go-sdk/v2/internal/requestconfig"
	"github.com/context-dot-dev/context-go-sdk/v2/option"
	"github.com/context-dot-dev/context-go-sdk/v2/packages/param"
	"github.com/context-dot-dev/context-go-sdk/v2/packages/respjson"
)

// Warm up brand data before you need it, so lookups return faster.
//
// UtilityService contains methods and other services that help with interacting
// with the context.dev API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewUtilityService] method instead.
type UtilityService struct {
	options []option.RequestOption
}

// NewUtilityService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewUtilityService(opts ...option.RequestOption) (r UtilityService) {
	r = UtilityService{}
	r.options = opts
	return
}

// Warm up a brand before you need it. Send a domain or work email, and the next
// lookup returns faster.
func (r *UtilityService) Prefetch(ctx context.Context, body UtilityPrefetchParams, opts ...option.RequestOption) (res *UtilityPrefetchResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "utility/prefetch"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type UtilityPrefetchResponse struct {
	// Unique ID of this request, also in `X-Request-Id`. Include it when contacting
	// support.
	RequestID string `json:"request_id" api:"required" format:"uuid"`
	// Domain queued for prefetching.
	Domain string `json:"domain"`
	// Credits this request used and your remaining balance.
	KeyMetadata UtilityPrefetchResponseKeyMetadata `json:"key_metadata"`
	// Human-readable confirmation.
	Message string `json:"message"`
	// Always `ok` on success.
	Status string `json:"status"`
	// Data type that was queued, from the request.
	//
	// Any of "brand", "styleguide".
	Type UtilityPrefetchResponseType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RequestID   respjson.Field
		Domain      respjson.Field
		KeyMetadata respjson.Field
		Message     respjson.Field
		Status      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UtilityPrefetchResponse) RawJSON() string { return r.JSON.raw }
func (r *UtilityPrefetchResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Credits this request used and your remaining balance.
type UtilityPrefetchResponseKeyMetadata struct {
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
func (r UtilityPrefetchResponseKeyMetadata) RawJSON() string { return r.JSON.raw }
func (r *UtilityPrefetchResponseKeyMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Data type that was queued, from the request.
type UtilityPrefetchResponseType string

const (
	UtilityPrefetchResponseTypeBrand      UtilityPrefetchResponseType = "brand"
	UtilityPrefetchResponseTypeStyleguide UtilityPrefetchResponseType = "styleguide"
)

type UtilityPrefetchParams struct {
	// Domain or work email to prefetch. Provide exactly one.
	Identifier UtilityPrefetchParamsIdentifierUnion `json:"identifier,omitzero" api:"required"`
	// What to prefetch. `brand` covers everything `POST /brand` returns; `styleguide`
	// covers only the styleguide.
	//
	// Any of "brand", "styleguide".
	Type UtilityPrefetchParamsType `json:"type,omitzero" api:"required"`
	// IDs of access policies to apply. A URL must pass all of them. Access policies
	// must be enabled for your organization.
	Policies []string `json:"policies,omitzero"`
	// Labels for this request. Filter usage and logs by them in the dashboard or with
	// `GET /org/logs`.
	Tags []string `json:"tags,omitzero"`
	// Time limit for the request. It fails with 408 when time runs out.
	TimeoutOpts UtilityPrefetchParamsTimeoutOpts `json:"timeoutOpts,omitzero"`
	paramObj
}

func (r UtilityPrefetchParams) MarshalJSON() (data []byte, err error) {
	type shadow UtilityPrefetchParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *UtilityPrefetchParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type UtilityPrefetchParamsIdentifierUnion struct {
	OfByDomain *UtilityPrefetchParamsIdentifierByDomain `json:",omitzero,inline"`
	OfByEmail  *UtilityPrefetchParamsIdentifierByEmail  `json:",omitzero,inline"`
	paramUnion
}

func (u UtilityPrefetchParamsIdentifierUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfByDomain, u.OfByEmail)
}
func (u *UtilityPrefetchParamsIdentifierUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Prefetch by domain.
//
// The property Domain is required.
type UtilityPrefetchParamsIdentifierByDomain struct {
	// Domain to prefetch, such as `stripe.com`.
	Domain string `json:"domain" api:"required"`
	paramObj
}

func (r UtilityPrefetchParamsIdentifierByDomain) MarshalJSON() (data []byte, err error) {
	type shadow UtilityPrefetchParamsIdentifierByDomain
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *UtilityPrefetchParamsIdentifierByDomain) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Prefetch by work email. Context.dev uses the email's domain.
//
// The property Email is required.
type UtilityPrefetchParamsIdentifierByEmail struct {
	// Work email whose domain to prefetch. Free and disposable email providers
	// return 422.
	Email string `json:"email" api:"required" format:"email"`
	paramObj
}

func (r UtilityPrefetchParamsIdentifierByEmail) MarshalJSON() (data []byte, err error) {
	type shadow UtilityPrefetchParamsIdentifierByEmail
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *UtilityPrefetchParamsIdentifierByEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What to prefetch. `brand` covers everything `POST /brand` returns; `styleguide`
// covers only the styleguide.
type UtilityPrefetchParamsType string

const (
	UtilityPrefetchParamsTypeBrand      UtilityPrefetchParamsType = "brand"
	UtilityPrefetchParamsTypeStyleguide UtilityPrefetchParamsType = "styleguide"
)

// Time limit for the request. It fails with 408 when time runs out.
//
// The property Milliseconds is required.
type UtilityPrefetchParamsTimeoutOpts struct {
	// Time limit in milliseconds.
	Milliseconds int64 `json:"milliseconds" api:"required"`
	// Only `fail` is supported: the request returns 408 at the deadline.
	//
	// Any of "fail".
	Behavior string `json:"behavior,omitzero"`
	paramObj
}

func (r UtilityPrefetchParamsTimeoutOpts) MarshalJSON() (data []byte, err error) {
	type shadow UtilityPrefetchParamsTimeoutOpts
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *UtilityPrefetchParamsTimeoutOpts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[UtilityPrefetchParamsTimeoutOpts](
		"behavior", "fail",
	)
}
