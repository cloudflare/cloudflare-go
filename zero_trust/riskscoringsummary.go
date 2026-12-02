// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/cloudflare/cloudflare-go/v7/internal/apijson"
	"github.com/cloudflare/cloudflare-go/v7/internal/apiquery"
	"github.com/cloudflare/cloudflare-go/v7/internal/param"
	"github.com/cloudflare/cloudflare-go/v7/internal/requestconfig"
	"github.com/cloudflare/cloudflare-go/v7/option"
)

// RiskScoringSummaryService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewRiskScoringSummaryService] method instead.
type RiskScoringSummaryService struct {
	Options []option.RequestOption
}

// NewRiskScoringSummaryService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewRiskScoringSummaryService(opts ...option.RequestOption) (r *RiskScoringSummaryService) {
	r = &RiskScoringSummaryService{}
	r.Options = opts
	return
}

// Gets the users in an account that have risk events, with the highest risk level,
// the event count, and the time of the last event for each user. The server reads
// risk events from at most 180 days before the current time, and after the last
// reset of each user. Returns 404 when the request reaches a server outside of the
// configured region of the account.
func (r *RiskScoringSummaryService) Get(ctx context.Context, params RiskScoringSummaryGetParams, opts ...option.RequestOption) (res *RiskScoringSummaryGetResponse, err error) {
	var env RiskScoringSummaryGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/zt_risk_scoring/summary", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Risk summary of the users in an account.
type RiskScoringSummaryGetResponse struct {
	// Users on this page, with their risk summary.
	Users []RiskScoringSummaryGetResponseUser `json:"users" api:"required"`
	JSON  riskScoringSummaryGetResponseJSON   `json:"-"`
}

// riskScoringSummaryGetResponseJSON contains the JSON metadata for the struct
// [RiskScoringSummaryGetResponse]
type riskScoringSummaryGetResponseJSON struct {
	Users       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RiskScoringSummaryGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringSummaryGetResponseJSON) RawJSON() string {
	return r.raw
}

// Risk summary of one user.
type RiskScoringSummaryGetResponseUser struct {
	// Email address of the user.
	Email string `json:"email" api:"required"`
	// Number of risk events of the user.
	EventCount int64 `json:"event_count" api:"required"`
	// Time of the most recent risk event of the user.
	LastEvent time.Time `json:"last_event" api:"required" format:"date-time"`
	// Highest risk level. The value is unset when no event maps to a configured
	// behavior.
	MaxRiskLevel RiskScoringSummaryGetResponseUsersMaxRiskLevel `json:"max_risk_level" api:"required"`
	// Name of the user.
	Name string `json:"name" api:"required"`
	// User ID (UUID v4).
	UserID string                                `json:"user_id" api:"required" format:"uuid"`
	JSON   riskScoringSummaryGetResponseUserJSON `json:"-"`
}

// riskScoringSummaryGetResponseUserJSON contains the JSON metadata for the struct
// [RiskScoringSummaryGetResponseUser]
type riskScoringSummaryGetResponseUserJSON struct {
	Email        apijson.Field
	EventCount   apijson.Field
	LastEvent    apijson.Field
	MaxRiskLevel apijson.Field
	Name         apijson.Field
	UserID       apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *RiskScoringSummaryGetResponseUser) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringSummaryGetResponseUserJSON) RawJSON() string {
	return r.raw
}

// Highest risk level. The value is unset when no event maps to a configured
// behavior.
type RiskScoringSummaryGetResponseUsersMaxRiskLevel string

const (
	RiskScoringSummaryGetResponseUsersMaxRiskLevelUnset  RiskScoringSummaryGetResponseUsersMaxRiskLevel = "unset"
	RiskScoringSummaryGetResponseUsersMaxRiskLevelInfo   RiskScoringSummaryGetResponseUsersMaxRiskLevel = "info"
	RiskScoringSummaryGetResponseUsersMaxRiskLevelLow    RiskScoringSummaryGetResponseUsersMaxRiskLevel = "low"
	RiskScoringSummaryGetResponseUsersMaxRiskLevelMedium RiskScoringSummaryGetResponseUsersMaxRiskLevel = "medium"
	RiskScoringSummaryGetResponseUsersMaxRiskLevelHigh   RiskScoringSummaryGetResponseUsersMaxRiskLevel = "high"
)

func (r RiskScoringSummaryGetResponseUsersMaxRiskLevel) IsKnown() bool {
	switch r {
	case RiskScoringSummaryGetResponseUsersMaxRiskLevelUnset, RiskScoringSummaryGetResponseUsersMaxRiskLevelInfo, RiskScoringSummaryGetResponseUsersMaxRiskLevelLow, RiskScoringSummaryGetResponseUsersMaxRiskLevelMedium, RiskScoringSummaryGetResponseUsersMaxRiskLevelHigh:
		return true
	}
	return false
}

type RiskScoringSummaryGetParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Sort direction.
	Direction param.Field[RiskScoringSummaryGetParamsDirection] `query:"direction"`
	// Field to sort the users by.
	OrderBy param.Field[RiskScoringSummaryGetParamsOrderBy] `query:"order_by"`
	// Page number, starting at 1.
	Page param.Field[int64] `query:"page"`
	// Number of results per page. The server uses 100 for a larger value.
	PerPage param.Field[int64] `query:"per_page"`
}

// URLQuery serializes [RiskScoringSummaryGetParams]'s query parameters as
// `url.Values`.
func (r RiskScoringSummaryGetParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// Sort direction.
type RiskScoringSummaryGetParamsDirection string

const (
	RiskScoringSummaryGetParamsDirectionAsc  RiskScoringSummaryGetParamsDirection = "asc"
	RiskScoringSummaryGetParamsDirectionDesc RiskScoringSummaryGetParamsDirection = "desc"
)

func (r RiskScoringSummaryGetParamsDirection) IsKnown() bool {
	switch r {
	case RiskScoringSummaryGetParamsDirectionAsc, RiskScoringSummaryGetParamsDirectionDesc:
		return true
	}
	return false
}

// Field to sort the users by.
type RiskScoringSummaryGetParamsOrderBy string

const (
	RiskScoringSummaryGetParamsOrderByLastEvent    RiskScoringSummaryGetParamsOrderBy = "last_event"
	RiskScoringSummaryGetParamsOrderByEventCount   RiskScoringSummaryGetParamsOrderBy = "event_count"
	RiskScoringSummaryGetParamsOrderByMaxRiskLevel RiskScoringSummaryGetParamsOrderBy = "max_risk_level"
)

func (r RiskScoringSummaryGetParamsOrderBy) IsKnown() bool {
	switch r {
	case RiskScoringSummaryGetParamsOrderByLastEvent, RiskScoringSummaryGetParamsOrderByEventCount, RiskScoringSummaryGetParamsOrderByMaxRiskLevel:
		return true
	}
	return false
}

type RiskScoringSummaryGetResponseEnvelope struct {
	Errors   []RiskScoringSummaryGetResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []RiskScoringSummaryGetResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success RiskScoringSummaryGetResponseEnvelopeSuccess `json:"success" api:"required"`
	// Risk summary of the users in an account.
	Result RiskScoringSummaryGetResponse `json:"result"`
	// Pagination information. The server always returns every field.
	ResultInfo RiskScoringSummaryGetResponseEnvelopeResultInfo `json:"result_info"`
	JSON       riskScoringSummaryGetResponseEnvelopeJSON       `json:"-"`
}

// riskScoringSummaryGetResponseEnvelopeJSON contains the JSON metadata for the
// struct [RiskScoringSummaryGetResponseEnvelope]
type riskScoringSummaryGetResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	ResultInfo  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RiskScoringSummaryGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringSummaryGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type RiskScoringSummaryGetResponseEnvelopeErrors struct {
	Code             int64                                             `json:"code" api:"required"`
	Message          string                                            `json:"message" api:"required"`
	DocumentationURL string                                            `json:"documentation_url"`
	Source           RiskScoringSummaryGetResponseEnvelopeErrorsSource `json:"source"`
	JSON             riskScoringSummaryGetResponseEnvelopeErrorsJSON   `json:"-"`
}

// riskScoringSummaryGetResponseEnvelopeErrorsJSON contains the JSON metadata for
// the struct [RiskScoringSummaryGetResponseEnvelopeErrors]
type riskScoringSummaryGetResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *RiskScoringSummaryGetResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringSummaryGetResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type RiskScoringSummaryGetResponseEnvelopeErrorsSource struct {
	Pointer string                                                `json:"pointer"`
	JSON    riskScoringSummaryGetResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// riskScoringSummaryGetResponseEnvelopeErrorsSourceJSON contains the JSON metadata
// for the struct [RiskScoringSummaryGetResponseEnvelopeErrorsSource]
type riskScoringSummaryGetResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RiskScoringSummaryGetResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringSummaryGetResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type RiskScoringSummaryGetResponseEnvelopeMessages struct {
	Code             int64                                               `json:"code" api:"required"`
	Message          string                                              `json:"message" api:"required"`
	DocumentationURL string                                              `json:"documentation_url"`
	Source           RiskScoringSummaryGetResponseEnvelopeMessagesSource `json:"source"`
	JSON             riskScoringSummaryGetResponseEnvelopeMessagesJSON   `json:"-"`
}

// riskScoringSummaryGetResponseEnvelopeMessagesJSON contains the JSON metadata for
// the struct [RiskScoringSummaryGetResponseEnvelopeMessages]
type riskScoringSummaryGetResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *RiskScoringSummaryGetResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringSummaryGetResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type RiskScoringSummaryGetResponseEnvelopeMessagesSource struct {
	Pointer string                                                  `json:"pointer"`
	JSON    riskScoringSummaryGetResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// riskScoringSummaryGetResponseEnvelopeMessagesSourceJSON contains the JSON
// metadata for the struct [RiskScoringSummaryGetResponseEnvelopeMessagesSource]
type riskScoringSummaryGetResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RiskScoringSummaryGetResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringSummaryGetResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type RiskScoringSummaryGetResponseEnvelopeSuccess bool

const (
	RiskScoringSummaryGetResponseEnvelopeSuccessTrue RiskScoringSummaryGetResponseEnvelopeSuccess = true
)

func (r RiskScoringSummaryGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case RiskScoringSummaryGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

// Pagination information. The server always returns every field.
type RiskScoringSummaryGetResponseEnvelopeResultInfo struct {
	// Number of results on this page.
	Count int64 `json:"count" api:"required"`
	// Current page within the paginated list of results.
	Page int64 `json:"page" api:"required"`
	// Number of results per page.
	PerPage int64 `json:"per_page" api:"required"`
	// Total number of results that match the request.
	TotalCount int64                                               `json:"total_count" api:"required"`
	JSON       riskScoringSummaryGetResponseEnvelopeResultInfoJSON `json:"-"`
}

// riskScoringSummaryGetResponseEnvelopeResultInfoJSON contains the JSON metadata
// for the struct [RiskScoringSummaryGetResponseEnvelopeResultInfo]
type riskScoringSummaryGetResponseEnvelopeResultInfoJSON struct {
	Count       apijson.Field
	Page        apijson.Field
	PerPage     apijson.Field
	TotalCount  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RiskScoringSummaryGetResponseEnvelopeResultInfo) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringSummaryGetResponseEnvelopeResultInfoJSON) RawJSON() string {
	return r.raw
}
