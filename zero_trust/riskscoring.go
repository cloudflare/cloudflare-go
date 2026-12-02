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

// RiskScoringService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewRiskScoringService] method instead.
type RiskScoringService struct {
	Options      []option.RequestOption
	Behaviours   *RiskScoringBehaviourService
	Summary      *RiskScoringSummaryService
	Integrations *RiskScoringIntegrationService
}

// NewRiskScoringService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewRiskScoringService(opts ...option.RequestOption) (r *RiskScoringService) {
	r = &RiskScoringService{}
	r.Options = opts
	r.Behaviours = NewRiskScoringBehaviourService(opts...)
	r.Summary = NewRiskScoringSummaryService(opts...)
	r.Integrations = NewRiskScoringIntegrationService(opts...)
	return
}

// Gets the risk level, the last reset time, and the risk events of one user. The
// server reads risk events from at most 180 days before the current time, and
// after the last reset of the user. Returns 404 when the request reaches a server
// outside of the configured region of the account.
func (r *RiskScoringService) Get(ctx context.Context, userID string, params RiskScoringGetParams, opts ...option.RequestOption) (res *RiskScoringGetResponse, err error) {
	var env RiskScoringGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if userID == "" {
		err = errors.New("missing required user_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/zt_risk_scoring/%s", params.AccountID, userID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Resets the risk score of one user. Risk events before the reset do not count
// toward the score of the user.
func (r *RiskScoringService) Reset(ctx context.Context, userID string, body RiskScoringResetParams, opts ...option.RequestOption) (res *RiskScoringResetResponse, err error) {
	var env RiskScoringResetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if body.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if userID == "" {
		err = errors.New("missing required user_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/zt_risk_scoring/%s/reset", body.AccountID, userID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Risk level, last reset time, and risk events of one user.
type RiskScoringGetResponse struct {
	// Email address of the user.
	Email string `json:"email" api:"required"`
	// Risk events of the user on this page.
	Events []RiskScoringGetResponseEvent `json:"events" api:"required"`
	// Time of the last risk score reset of the user. The value is null when the score
	// was never reset.
	LastResetTime time.Time `json:"last_reset_time" api:"required,nullable" format:"date-time"`
	// Name of the user.
	Name string `json:"name" api:"required"`
	// Risk level of a behavior or an event.
	RiskLevel RiskScoringGetResponseRiskLevel `json:"risk_level"`
	JSON      riskScoringGetResponseJSON      `json:"-"`
}

// riskScoringGetResponseJSON contains the JSON metadata for the struct
// [RiskScoringGetResponse]
type riskScoringGetResponseJSON struct {
	Email         apijson.Field
	Events        apijson.Field
	LastResetTime apijson.Field
	Name          apijson.Field
	RiskLevel     apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *RiskScoringGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringGetResponseJSON) RawJSON() string {
	return r.raw
}

// One risk event of a user.
type RiskScoringGetResponseEvent struct {
	// ID of the behavior that caused the event.
	ID string `json:"id" api:"required"`
	// Name of the behavior that caused the event.
	Name string `json:"name" api:"required"`
	// Risk score points of a behavior.
	Points int64 `json:"points" api:"required"`
	// Risk level of a behavior or an event.
	RiskLevel RiskScoringGetResponseEventsRiskLevel `json:"risk_level" api:"required"`
	// Time of the event.
	Timestamp time.Time `json:"timestamp" api:"required" format:"date-time"`
	// Details of the event. The fields depend on the behavior. The server omits the
	// field when the details are not valid JSON.
	EventDetails map[string]interface{}          `json:"event_details"`
	JSON         riskScoringGetResponseEventJSON `json:"-"`
}

// riskScoringGetResponseEventJSON contains the JSON metadata for the struct
// [RiskScoringGetResponseEvent]
type riskScoringGetResponseEventJSON struct {
	ID           apijson.Field
	Name         apijson.Field
	Points       apijson.Field
	RiskLevel    apijson.Field
	Timestamp    apijson.Field
	EventDetails apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *RiskScoringGetResponseEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringGetResponseEventJSON) RawJSON() string {
	return r.raw
}

// Risk level of a behavior or an event.
type RiskScoringGetResponseEventsRiskLevel string

const (
	RiskScoringGetResponseEventsRiskLevelInfo   RiskScoringGetResponseEventsRiskLevel = "info"
	RiskScoringGetResponseEventsRiskLevelLow    RiskScoringGetResponseEventsRiskLevel = "low"
	RiskScoringGetResponseEventsRiskLevelMedium RiskScoringGetResponseEventsRiskLevel = "medium"
	RiskScoringGetResponseEventsRiskLevelHigh   RiskScoringGetResponseEventsRiskLevel = "high"
)

func (r RiskScoringGetResponseEventsRiskLevel) IsKnown() bool {
	switch r {
	case RiskScoringGetResponseEventsRiskLevelInfo, RiskScoringGetResponseEventsRiskLevelLow, RiskScoringGetResponseEventsRiskLevelMedium, RiskScoringGetResponseEventsRiskLevelHigh:
		return true
	}
	return false
}

// Risk level of a behavior or an event.
type RiskScoringGetResponseRiskLevel string

const (
	RiskScoringGetResponseRiskLevelInfo   RiskScoringGetResponseRiskLevel = "info"
	RiskScoringGetResponseRiskLevelLow    RiskScoringGetResponseRiskLevel = "low"
	RiskScoringGetResponseRiskLevelMedium RiskScoringGetResponseRiskLevel = "medium"
	RiskScoringGetResponseRiskLevelHigh   RiskScoringGetResponseRiskLevel = "high"
)

func (r RiskScoringGetResponseRiskLevel) IsKnown() bool {
	switch r {
	case RiskScoringGetResponseRiskLevelInfo, RiskScoringGetResponseRiskLevelLow, RiskScoringGetResponseRiskLevelMedium, RiskScoringGetResponseRiskLevelHigh:
		return true
	}
	return false
}

type RiskScoringResetResponse = interface{}

type RiskScoringGetParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Sort direction.
	Direction param.Field[RiskScoringGetParamsDirection] `query:"direction"`
	// Field to sort the events by.
	OrderBy param.Field[RiskScoringGetParamsOrderBy] `query:"order_by"`
	// Page number, starting at 1.
	Page param.Field[int64] `query:"page"`
	// Number of results per page. The server uses 100 for a larger value.
	PerPage param.Field[int64] `query:"per_page"`
	// IANA time zone name. The server validates the value. The value does not change
	// the response.
	TimeZone  param.Field[string]                        `query:"time_zone"`
	Timestamp param.Field[RiskScoringGetParamsTimestamp] `query:"timestamp"`
}

// URLQuery serializes [RiskScoringGetParams]'s query parameters as `url.Values`.
func (r RiskScoringGetParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// Sort direction.
type RiskScoringGetParamsDirection string

const (
	RiskScoringGetParamsDirectionAsc  RiskScoringGetParamsDirection = "asc"
	RiskScoringGetParamsDirectionDesc RiskScoringGetParamsDirection = "desc"
)

func (r RiskScoringGetParamsDirection) IsKnown() bool {
	switch r {
	case RiskScoringGetParamsDirectionAsc, RiskScoringGetParamsDirectionDesc:
		return true
	}
	return false
}

// Field to sort the events by.
type RiskScoringGetParamsOrderBy string

const (
	RiskScoringGetParamsOrderByTimestamp RiskScoringGetParamsOrderBy = "timestamp"
	RiskScoringGetParamsOrderByRiskLevel RiskScoringGetParamsOrderBy = "risk_level"
)

func (r RiskScoringGetParamsOrderBy) IsKnown() bool {
	switch r {
	case RiskScoringGetParamsOrderByTimestamp, RiskScoringGetParamsOrderByRiskLevel:
		return true
	}
	return false
}

type RiskScoringGetParamsTimestamp struct {
	// Time range as <start_seconds>:<end_seconds> in Unix epoch seconds. The start
	// must be before the end.
	Between param.Field[string] `query:"between"`
}

// URLQuery serializes [RiskScoringGetParamsTimestamp]'s query parameters as
// `url.Values`.
func (r RiskScoringGetParamsTimestamp) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type RiskScoringGetResponseEnvelope struct {
	Errors   []RiskScoringGetResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []RiskScoringGetResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success RiskScoringGetResponseEnvelopeSuccess `json:"success" api:"required"`
	// Risk level, last reset time, and risk events of one user.
	Result RiskScoringGetResponse `json:"result"`
	// Pagination information. The server always returns every field.
	ResultInfo RiskScoringGetResponseEnvelopeResultInfo `json:"result_info"`
	JSON       riskScoringGetResponseEnvelopeJSON       `json:"-"`
}

// riskScoringGetResponseEnvelopeJSON contains the JSON metadata for the struct
// [RiskScoringGetResponseEnvelope]
type riskScoringGetResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	ResultInfo  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RiskScoringGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type RiskScoringGetResponseEnvelopeErrors struct {
	Code             int64                                      `json:"code" api:"required"`
	Message          string                                     `json:"message" api:"required"`
	DocumentationURL string                                     `json:"documentation_url"`
	Source           RiskScoringGetResponseEnvelopeErrorsSource `json:"source"`
	JSON             riskScoringGetResponseEnvelopeErrorsJSON   `json:"-"`
}

// riskScoringGetResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [RiskScoringGetResponseEnvelopeErrors]
type riskScoringGetResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *RiskScoringGetResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringGetResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type RiskScoringGetResponseEnvelopeErrorsSource struct {
	Pointer string                                         `json:"pointer"`
	JSON    riskScoringGetResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// riskScoringGetResponseEnvelopeErrorsSourceJSON contains the JSON metadata for
// the struct [RiskScoringGetResponseEnvelopeErrorsSource]
type riskScoringGetResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RiskScoringGetResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringGetResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type RiskScoringGetResponseEnvelopeMessages struct {
	Code             int64                                        `json:"code" api:"required"`
	Message          string                                       `json:"message" api:"required"`
	DocumentationURL string                                       `json:"documentation_url"`
	Source           RiskScoringGetResponseEnvelopeMessagesSource `json:"source"`
	JSON             riskScoringGetResponseEnvelopeMessagesJSON   `json:"-"`
}

// riskScoringGetResponseEnvelopeMessagesJSON contains the JSON metadata for the
// struct [RiskScoringGetResponseEnvelopeMessages]
type riskScoringGetResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *RiskScoringGetResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringGetResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type RiskScoringGetResponseEnvelopeMessagesSource struct {
	Pointer string                                           `json:"pointer"`
	JSON    riskScoringGetResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// riskScoringGetResponseEnvelopeMessagesSourceJSON contains the JSON metadata for
// the struct [RiskScoringGetResponseEnvelopeMessagesSource]
type riskScoringGetResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RiskScoringGetResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringGetResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type RiskScoringGetResponseEnvelopeSuccess bool

const (
	RiskScoringGetResponseEnvelopeSuccessTrue RiskScoringGetResponseEnvelopeSuccess = true
)

func (r RiskScoringGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case RiskScoringGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

// Pagination information. The server always returns every field.
type RiskScoringGetResponseEnvelopeResultInfo struct {
	// Number of results on this page.
	Count int64 `json:"count" api:"required"`
	// Current page within the paginated list of results.
	Page int64 `json:"page" api:"required"`
	// Number of results per page.
	PerPage int64 `json:"per_page" api:"required"`
	// Total number of results that match the request.
	TotalCount int64                                        `json:"total_count" api:"required"`
	JSON       riskScoringGetResponseEnvelopeResultInfoJSON `json:"-"`
}

// riskScoringGetResponseEnvelopeResultInfoJSON contains the JSON metadata for the
// struct [RiskScoringGetResponseEnvelopeResultInfo]
type riskScoringGetResponseEnvelopeResultInfoJSON struct {
	Count       apijson.Field
	Page        apijson.Field
	PerPage     apijson.Field
	TotalCount  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RiskScoringGetResponseEnvelopeResultInfo) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringGetResponseEnvelopeResultInfoJSON) RawJSON() string {
	return r.raw
}

type RiskScoringResetParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type RiskScoringResetResponseEnvelope struct {
	Errors   []RiskScoringResetResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []RiskScoringResetResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success RiskScoringResetResponseEnvelopeSuccess `json:"success" api:"required"`
	// Empty result.
	Result RiskScoringResetResponse             `json:"result" api:"nullable"`
	JSON   riskScoringResetResponseEnvelopeJSON `json:"-"`
}

// riskScoringResetResponseEnvelopeJSON contains the JSON metadata for the struct
// [RiskScoringResetResponseEnvelope]
type riskScoringResetResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RiskScoringResetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringResetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type RiskScoringResetResponseEnvelopeErrors struct {
	Code             int64                                        `json:"code" api:"required"`
	Message          string                                       `json:"message" api:"required"`
	DocumentationURL string                                       `json:"documentation_url"`
	Source           RiskScoringResetResponseEnvelopeErrorsSource `json:"source"`
	JSON             riskScoringResetResponseEnvelopeErrorsJSON   `json:"-"`
}

// riskScoringResetResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [RiskScoringResetResponseEnvelopeErrors]
type riskScoringResetResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *RiskScoringResetResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringResetResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type RiskScoringResetResponseEnvelopeErrorsSource struct {
	Pointer string                                           `json:"pointer"`
	JSON    riskScoringResetResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// riskScoringResetResponseEnvelopeErrorsSourceJSON contains the JSON metadata for
// the struct [RiskScoringResetResponseEnvelopeErrorsSource]
type riskScoringResetResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RiskScoringResetResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringResetResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type RiskScoringResetResponseEnvelopeMessages struct {
	Code             int64                                          `json:"code" api:"required"`
	Message          string                                         `json:"message" api:"required"`
	DocumentationURL string                                         `json:"documentation_url"`
	Source           RiskScoringResetResponseEnvelopeMessagesSource `json:"source"`
	JSON             riskScoringResetResponseEnvelopeMessagesJSON   `json:"-"`
}

// riskScoringResetResponseEnvelopeMessagesJSON contains the JSON metadata for the
// struct [RiskScoringResetResponseEnvelopeMessages]
type riskScoringResetResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *RiskScoringResetResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringResetResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type RiskScoringResetResponseEnvelopeMessagesSource struct {
	Pointer string                                             `json:"pointer"`
	JSON    riskScoringResetResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// riskScoringResetResponseEnvelopeMessagesSourceJSON contains the JSON metadata
// for the struct [RiskScoringResetResponseEnvelopeMessagesSource]
type riskScoringResetResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *RiskScoringResetResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r riskScoringResetResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type RiskScoringResetResponseEnvelopeSuccess bool

const (
	RiskScoringResetResponseEnvelopeSuccessTrue RiskScoringResetResponseEnvelopeSuccess = true
)

func (r RiskScoringResetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case RiskScoringResetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
