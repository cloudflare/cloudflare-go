// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/cloudflare/cloudflare-go/v7/internal/apijson"
	"github.com/cloudflare/cloudflare-go/v7/internal/param"
	"github.com/cloudflare/cloudflare-go/v7/internal/requestconfig"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/cloudflare/cloudflare-go/v7/packages/pagination"
)

// RegionService contains methods and other services that help with interacting
// with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewRegionService] method instead.
type RegionService struct {
	Options []option.RequestOption
}

// NewRegionService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewRegionService(opts ...option.RequestOption) (r *RegionService) {
	r = &RegionService{}
	r.Options = opts
	return
}

// Selects the region that the account uses for Cloudflare One. The region must be
// one of the account's available regions. Selecting the active region again has no
// effect.
func (r *RegionService) Update(ctx context.Context, params RegionUpdateParams, opts ...option.RequestOption) (res *ActiveAccountRegion, err error) {
	var env RegionUpdateResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithBaseURL("https://api.cloudflare.com/client/v4/")}, opts...)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/zerotrust/region", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Lists the regions that the account can select for Cloudflare One. Returns an
// empty list if no regions are available to the account.
func (r *RegionService) List(ctx context.Context, query RegionListParams, opts ...option.RequestOption) (res *pagination.SinglePage[AccountRegion], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	opts = append([]option.RequestOption{option.WithBaseURL("https://api.cloudflare.com/client/v4/")}, opts...)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/zerotrust/regions", query.AccountID)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, nil, &res, opts...)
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

// Lists the regions that the account can select for Cloudflare One. Returns an
// empty list if no regions are available to the account.
func (r *RegionService) ListAutoPaging(ctx context.Context, query RegionListParams, opts ...option.RequestOption) *pagination.SinglePageAutoPager[AccountRegion] {
	return pagination.NewSinglePageAutoPager(r.List(ctx, query, opts...))
}

// Clears the account's active region. This operation is idempotent. Clearing an
// account without an active region returns success with a `null` `region_key`.
func (r *RegionService) Delete(ctx context.Context, body RegionDeleteParams, opts ...option.RequestOption) (res *ActiveAccountRegion, err error) {
	var env RegionDeleteResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithBaseURL("https://api.cloudflare.com/client/v4/")}, opts...)
	if body.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/zerotrust/region", body.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Gets the region that the account is using for Cloudflare One. `region_key` is
// `null` if the account has not selected a region.
func (r *RegionService) Get(ctx context.Context, query RegionGetParams, opts ...option.RequestOption) (res *ActiveAccountRegion, err error) {
	var env RegionGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithBaseURL("https://api.cloudflare.com/client/v4/")}, opts...)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/zerotrust/region", query.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type AccountRegion struct {
	// The key of a Data Localization Suite region.
	RegionKey string            `json:"region_key" api:"required"`
	JSON      accountRegionJSON `json:"-"`
}

// accountRegionJSON contains the JSON metadata for the struct [AccountRegion]
type accountRegionJSON struct {
	RegionKey   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountRegion) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountRegionJSON) RawJSON() string {
	return r.raw
}

type ActiveAccountRegion struct {
	// The key of the account's active Data Localization Suite region, or `null` if the
	// account has not selected a region.
	RegionKey string                  `json:"region_key" api:"required,nullable"`
	JSON      activeAccountRegionJSON `json:"-"`
}

// activeAccountRegionJSON contains the JSON metadata for the struct
// [ActiveAccountRegion]
type activeAccountRegionJSON struct {
	RegionKey   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ActiveAccountRegion) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r activeAccountRegionJSON) RawJSON() string {
	return r.raw
}

type RegionUpdateParams struct {
	// Cloudflare account ID
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// The key of a Data Localization Suite region.
	RegionKey param.Field[string] `json:"region_key" api:"required"`
}

func (r RegionUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type RegionUpdateResponseEnvelope struct {
	Errors   []RegionUpdateResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []RegionUpdateResponseEnvelopeMessages `json:"messages" api:"required"`
	Result   ActiveAccountRegion                    `json:"result" api:"required"`
	// Whether the API call was successful
	Success RegionUpdateResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    regionUpdateResponseEnvelopeJSON    `json:"-"`
}

// regionUpdateResponseEnvelopeJSON contains the JSON metadata for the struct
// [RegionUpdateResponseEnvelope]
type regionUpdateResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RegionUpdateResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r regionUpdateResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type RegionUpdateResponseEnvelopeErrors struct {
	Code    int64  `json:"code" api:"required"`
	Message string `json:"message" api:"required"`
	// Optional error-specific context.
	Context map[string]interface{}                 `json:"context"`
	JSON    regionUpdateResponseEnvelopeErrorsJSON `json:"-"`
}

// regionUpdateResponseEnvelopeErrorsJSON contains the JSON metadata for the struct
// [RegionUpdateResponseEnvelopeErrors]
type regionUpdateResponseEnvelopeErrorsJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	Context     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RegionUpdateResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r regionUpdateResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type RegionUpdateResponseEnvelopeMessages struct {
	Code    int64  `json:"code" api:"required"`
	Message string `json:"message" api:"required"`
	// Optional error-specific context.
	Context map[string]interface{}                   `json:"context"`
	JSON    regionUpdateResponseEnvelopeMessagesJSON `json:"-"`
}

// regionUpdateResponseEnvelopeMessagesJSON contains the JSON metadata for the
// struct [RegionUpdateResponseEnvelopeMessages]
type regionUpdateResponseEnvelopeMessagesJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	Context     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RegionUpdateResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r regionUpdateResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful
type RegionUpdateResponseEnvelopeSuccess bool

const (
	RegionUpdateResponseEnvelopeSuccessTrue RegionUpdateResponseEnvelopeSuccess = true
)

func (r RegionUpdateResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case RegionUpdateResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type RegionListParams struct {
	// Cloudflare account ID
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type RegionDeleteParams struct {
	// Cloudflare account ID
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type RegionDeleteResponseEnvelope struct {
	Errors   []RegionDeleteResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []RegionDeleteResponseEnvelopeMessages `json:"messages" api:"required"`
	Result   ActiveAccountRegion                    `json:"result" api:"required"`
	// Whether the API call was successful
	Success RegionDeleteResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    regionDeleteResponseEnvelopeJSON    `json:"-"`
}

// regionDeleteResponseEnvelopeJSON contains the JSON metadata for the struct
// [RegionDeleteResponseEnvelope]
type regionDeleteResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RegionDeleteResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r regionDeleteResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type RegionDeleteResponseEnvelopeErrors struct {
	Code    int64  `json:"code" api:"required"`
	Message string `json:"message" api:"required"`
	// Optional error-specific context.
	Context map[string]interface{}                 `json:"context"`
	JSON    regionDeleteResponseEnvelopeErrorsJSON `json:"-"`
}

// regionDeleteResponseEnvelopeErrorsJSON contains the JSON metadata for the struct
// [RegionDeleteResponseEnvelopeErrors]
type regionDeleteResponseEnvelopeErrorsJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	Context     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RegionDeleteResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r regionDeleteResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type RegionDeleteResponseEnvelopeMessages struct {
	Code    int64  `json:"code" api:"required"`
	Message string `json:"message" api:"required"`
	// Optional error-specific context.
	Context map[string]interface{}                   `json:"context"`
	JSON    regionDeleteResponseEnvelopeMessagesJSON `json:"-"`
}

// regionDeleteResponseEnvelopeMessagesJSON contains the JSON metadata for the
// struct [RegionDeleteResponseEnvelopeMessages]
type regionDeleteResponseEnvelopeMessagesJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	Context     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RegionDeleteResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r regionDeleteResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful
type RegionDeleteResponseEnvelopeSuccess bool

const (
	RegionDeleteResponseEnvelopeSuccessTrue RegionDeleteResponseEnvelopeSuccess = true
)

func (r RegionDeleteResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case RegionDeleteResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type RegionGetParams struct {
	// Cloudflare account ID
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type RegionGetResponseEnvelope struct {
	Errors   []RegionGetResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []RegionGetResponseEnvelopeMessages `json:"messages" api:"required"`
	Result   ActiveAccountRegion                 `json:"result" api:"required"`
	// Whether the API call was successful
	Success RegionGetResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    regionGetResponseEnvelopeJSON    `json:"-"`
}

// regionGetResponseEnvelopeJSON contains the JSON metadata for the struct
// [RegionGetResponseEnvelope]
type regionGetResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RegionGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r regionGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type RegionGetResponseEnvelopeErrors struct {
	Code    int64  `json:"code" api:"required"`
	Message string `json:"message" api:"required"`
	// Optional error-specific context.
	Context map[string]interface{}              `json:"context"`
	JSON    regionGetResponseEnvelopeErrorsJSON `json:"-"`
}

// regionGetResponseEnvelopeErrorsJSON contains the JSON metadata for the struct
// [RegionGetResponseEnvelopeErrors]
type regionGetResponseEnvelopeErrorsJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	Context     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RegionGetResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r regionGetResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type RegionGetResponseEnvelopeMessages struct {
	Code    int64  `json:"code" api:"required"`
	Message string `json:"message" api:"required"`
	// Optional error-specific context.
	Context map[string]interface{}                `json:"context"`
	JSON    regionGetResponseEnvelopeMessagesJSON `json:"-"`
}

// regionGetResponseEnvelopeMessagesJSON contains the JSON metadata for the struct
// [RegionGetResponseEnvelopeMessages]
type regionGetResponseEnvelopeMessagesJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	Context     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RegionGetResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r regionGetResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful
type RegionGetResponseEnvelopeSuccess bool

const (
	RegionGetResponseEnvelopeSuccessTrue RegionGetResponseEnvelopeSuccess = true
)

func (r RegionGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case RegionGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
