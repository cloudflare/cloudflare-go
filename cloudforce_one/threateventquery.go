// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloudforce_one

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
)

// ThreatEventQueryService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewThreatEventQueryService] method instead.
type ThreatEventQueryService struct {
	Options []option.RequestOption
}

// NewThreatEventQueryService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewThreatEventQueryService(opts ...option.RequestOption) (r *ThreatEventQueryService) {
	r = &ThreatEventQueryService{}
	r.Options = opts
	return
}

// Saves an event query under a unique `name`. `query_json` holds the query
// parameters as a JSON string.
func (r *ThreatEventQueryService) New(ctx context.Context, params ThreatEventQueryNewParams, opts ...option.RequestOption) (res *ThreatEventQueryNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/cloudforce-one/events/queries/create", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Lists the account's saved event queries.
func (r *ThreatEventQueryService) List(ctx context.Context, query ThreatEventQueryListParams, opts ...option.RequestOption) (res *[]ThreatEventQueryListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/cloudforce-one/events/queries", query.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Deletes a saved event query by its ID.
func (r *ThreatEventQueryService) Delete(ctx context.Context, queryID int64, body ThreatEventQueryDeleteParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if body.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return err
	}
	path := fmt.Sprintf("accounts/%s/cloudforce-one/events/queries/%v", body.AccountID, queryID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Updates the given fields of a saved event query.
func (r *ThreatEventQueryService) Edit(ctx context.Context, queryID int64, params ThreatEventQueryEditParams, opts ...option.RequestOption) (res *ThreatEventQueryEditResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/cloudforce-one/events/queries/%v", params.AccountID, queryID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Returns a saved event query by its ID.
func (r *ThreatEventQueryService) Get(ctx context.Context, queryID int64, query ThreatEventQueryGetParams, opts ...option.RequestOption) (res *ThreatEventQueryGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/cloudforce-one/events/queries/%v", query.AccountID, queryID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type ThreatEventQueryNewResponse struct {
	// Unique identifier for the saved query
	ID int64 `json:"id" api:"required"`
	// Account ID
	AccountID int64 `json:"account_id" api:"required"`
	// Send an hourly notification when new events match this saved view. Receive it by
	// adding the view to a Threat Events saved query notification policy.
	AlertEnabled bool `json:"alert_enabled" api:"required"`
	// Deprecated: saved-query alerting and rules were removed. Always false.
	//
	// Deprecated: deprecated
	AlertRollupEnabled bool `json:"alert_rollup_enabled" api:"required"`
	// Creation timestamp
	CreatedAt string `json:"created_at" api:"required"`
	// Name of the saved query
	Name string `json:"name" api:"required"`
	// JSON string containing the query parameters
	QueryJson string `json:"query_json" api:"required"`
	// Deprecated: saved-query alerting and rules were removed. Always false.
	//
	// Deprecated: deprecated
	RuleEnabled bool `json:"rule_enabled" api:"required"`
	// Last update timestamp
	UpdatedAt string `json:"updated_at" api:"required"`
	// Email of the user who created the query
	UserEmail string `json:"user_email" api:"required"`
	// Deprecated: saved-query alerting and rules were removed. Always null.
	//
	// Deprecated: deprecated
	CustomThreatFeedID int64 `json:"custom_threat_feed_id" api:"nullable"`
	// Deprecated: saved-query alerting and rules were removed. Always null.
	//
	// Deprecated: deprecated
	RuleListID string `json:"rule_list_id"`
	// Deprecated: saved-query alerting and rules were removed. Always null.
	//
	// Deprecated: deprecated
	RuleScope string                          `json:"rule_scope"`
	JSON      threatEventQueryNewResponseJSON `json:"-"`
}

// threatEventQueryNewResponseJSON contains the JSON metadata for the struct
// [ThreatEventQueryNewResponse]
type threatEventQueryNewResponseJSON struct {
	ID                 apijson.Field
	AccountID          apijson.Field
	AlertEnabled       apijson.Field
	AlertRollupEnabled apijson.Field
	CreatedAt          apijson.Field
	Name               apijson.Field
	QueryJson          apijson.Field
	RuleEnabled        apijson.Field
	UpdatedAt          apijson.Field
	UserEmail          apijson.Field
	CustomThreatFeedID apijson.Field
	RuleListID         apijson.Field
	RuleScope          apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *ThreatEventQueryNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatEventQueryNewResponseJSON) RawJSON() string {
	return r.raw
}

type ThreatEventQueryListResponse struct {
	// Unique identifier for the saved query
	ID int64 `json:"id" api:"required"`
	// Account ID
	AccountID int64 `json:"account_id" api:"required"`
	// Send an hourly notification when new events match this saved view. Receive it by
	// adding the view to a Threat Events saved query notification policy.
	AlertEnabled bool `json:"alert_enabled" api:"required"`
	// Deprecated: saved-query alerting and rules were removed. Always false.
	//
	// Deprecated: deprecated
	AlertRollupEnabled bool `json:"alert_rollup_enabled" api:"required"`
	// Creation timestamp
	CreatedAt string `json:"created_at" api:"required"`
	// Name of the saved query
	Name string `json:"name" api:"required"`
	// JSON string containing the query parameters
	QueryJson string `json:"query_json" api:"required"`
	// Deprecated: saved-query alerting and rules were removed. Always false.
	//
	// Deprecated: deprecated
	RuleEnabled bool `json:"rule_enabled" api:"required"`
	// Last update timestamp
	UpdatedAt string `json:"updated_at" api:"required"`
	// Email of the user who created the query
	UserEmail string `json:"user_email" api:"required"`
	// Deprecated: saved-query alerting and rules were removed. Always null.
	//
	// Deprecated: deprecated
	CustomThreatFeedID int64 `json:"custom_threat_feed_id" api:"nullable"`
	// Deprecated: saved-query alerting and rules were removed. Always null.
	//
	// Deprecated: deprecated
	RuleListID string `json:"rule_list_id"`
	// Deprecated: saved-query alerting and rules were removed. Always null.
	//
	// Deprecated: deprecated
	RuleScope string                           `json:"rule_scope"`
	JSON      threatEventQueryListResponseJSON `json:"-"`
}

// threatEventQueryListResponseJSON contains the JSON metadata for the struct
// [ThreatEventQueryListResponse]
type threatEventQueryListResponseJSON struct {
	ID                 apijson.Field
	AccountID          apijson.Field
	AlertEnabled       apijson.Field
	AlertRollupEnabled apijson.Field
	CreatedAt          apijson.Field
	Name               apijson.Field
	QueryJson          apijson.Field
	RuleEnabled        apijson.Field
	UpdatedAt          apijson.Field
	UserEmail          apijson.Field
	CustomThreatFeedID apijson.Field
	RuleListID         apijson.Field
	RuleScope          apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *ThreatEventQueryListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatEventQueryListResponseJSON) RawJSON() string {
	return r.raw
}

type ThreatEventQueryEditResponse struct {
	// Unique identifier for the saved query
	ID int64 `json:"id" api:"required"`
	// Account ID
	AccountID int64 `json:"account_id" api:"required"`
	// Send an hourly notification when new events match this saved view. Receive it by
	// adding the view to a Threat Events saved query notification policy.
	AlertEnabled bool `json:"alert_enabled" api:"required"`
	// Deprecated: saved-query alerting and rules were removed. Always false.
	//
	// Deprecated: deprecated
	AlertRollupEnabled bool `json:"alert_rollup_enabled" api:"required"`
	// Creation timestamp
	CreatedAt string `json:"created_at" api:"required"`
	// Name of the saved query
	Name string `json:"name" api:"required"`
	// JSON string containing the query parameters
	QueryJson string `json:"query_json" api:"required"`
	// Deprecated: saved-query alerting and rules were removed. Always false.
	//
	// Deprecated: deprecated
	RuleEnabled bool `json:"rule_enabled" api:"required"`
	// Last update timestamp
	UpdatedAt string `json:"updated_at" api:"required"`
	// Email of the user who created the query
	UserEmail string `json:"user_email" api:"required"`
	// Deprecated: saved-query alerting and rules were removed. Always null.
	//
	// Deprecated: deprecated
	CustomThreatFeedID int64 `json:"custom_threat_feed_id" api:"nullable"`
	// Deprecated: saved-query alerting and rules were removed. Always null.
	//
	// Deprecated: deprecated
	RuleListID string `json:"rule_list_id"`
	// Deprecated: saved-query alerting and rules were removed. Always null.
	//
	// Deprecated: deprecated
	RuleScope string                           `json:"rule_scope"`
	JSON      threatEventQueryEditResponseJSON `json:"-"`
}

// threatEventQueryEditResponseJSON contains the JSON metadata for the struct
// [ThreatEventQueryEditResponse]
type threatEventQueryEditResponseJSON struct {
	ID                 apijson.Field
	AccountID          apijson.Field
	AlertEnabled       apijson.Field
	AlertRollupEnabled apijson.Field
	CreatedAt          apijson.Field
	Name               apijson.Field
	QueryJson          apijson.Field
	RuleEnabled        apijson.Field
	UpdatedAt          apijson.Field
	UserEmail          apijson.Field
	CustomThreatFeedID apijson.Field
	RuleListID         apijson.Field
	RuleScope          apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *ThreatEventQueryEditResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatEventQueryEditResponseJSON) RawJSON() string {
	return r.raw
}

type ThreatEventQueryGetResponse struct {
	// Unique identifier for the saved query
	ID int64 `json:"id" api:"required"`
	// Account ID
	AccountID int64 `json:"account_id" api:"required"`
	// Send an hourly notification when new events match this saved view. Receive it by
	// adding the view to a Threat Events saved query notification policy.
	AlertEnabled bool `json:"alert_enabled" api:"required"`
	// Deprecated: saved-query alerting and rules were removed. Always false.
	//
	// Deprecated: deprecated
	AlertRollupEnabled bool `json:"alert_rollup_enabled" api:"required"`
	// Creation timestamp
	CreatedAt string `json:"created_at" api:"required"`
	// Name of the saved query
	Name string `json:"name" api:"required"`
	// JSON string containing the query parameters
	QueryJson string `json:"query_json" api:"required"`
	// Deprecated: saved-query alerting and rules were removed. Always false.
	//
	// Deprecated: deprecated
	RuleEnabled bool `json:"rule_enabled" api:"required"`
	// Last update timestamp
	UpdatedAt string `json:"updated_at" api:"required"`
	// Email of the user who created the query
	UserEmail string `json:"user_email" api:"required"`
	// Deprecated: saved-query alerting and rules were removed. Always null.
	//
	// Deprecated: deprecated
	CustomThreatFeedID int64 `json:"custom_threat_feed_id" api:"nullable"`
	// Deprecated: saved-query alerting and rules were removed. Always null.
	//
	// Deprecated: deprecated
	RuleListID string `json:"rule_list_id"`
	// Deprecated: saved-query alerting and rules were removed. Always null.
	//
	// Deprecated: deprecated
	RuleScope string                          `json:"rule_scope"`
	JSON      threatEventQueryGetResponseJSON `json:"-"`
}

// threatEventQueryGetResponseJSON contains the JSON metadata for the struct
// [ThreatEventQueryGetResponse]
type threatEventQueryGetResponseJSON struct {
	ID                 apijson.Field
	AccountID          apijson.Field
	AlertEnabled       apijson.Field
	AlertRollupEnabled apijson.Field
	CreatedAt          apijson.Field
	Name               apijson.Field
	QueryJson          apijson.Field
	RuleEnabled        apijson.Field
	UpdatedAt          apijson.Field
	UserEmail          apijson.Field
	CustomThreatFeedID apijson.Field
	RuleListID         apijson.Field
	RuleScope          apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *ThreatEventQueryGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatEventQueryGetResponseJSON) RawJSON() string {
	return r.raw
}

type ThreatEventQueryNewParams struct {
	// Account ID.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Unique name for the saved query
	Name param.Field[string] `json:"name" api:"required"`
	// JSON string containing the query parameters
	QueryJson param.Field[string] `json:"query_json" api:"required"`
	// Send an hourly notification when new events match this saved view. Receive it by
	// adding the view to a Threat Events saved query notification policy.
	AlertEnabled param.Field[bool] `json:"alert_enabled"`
	// Deprecated and ignored: saved-query alerting and rules were removed.
	AlertRollupEnabled param.Field[bool] `json:"alert_rollup_enabled"`
	// Deprecated and ignored: saved-query alerting and rules were removed.
	RuleEnabled param.Field[bool] `json:"rule_enabled"`
	// Deprecated and ignored: saved-query alerting and rules were removed.
	RuleScope param.Field[string] `json:"rule_scope"`
}

func (r ThreatEventQueryNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ThreatEventQueryListParams struct {
	// Account ID.
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type ThreatEventQueryDeleteParams struct {
	// Account ID.
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type ThreatEventQueryEditParams struct {
	// Account ID.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Send an hourly notification when new events match this saved view. Receive it by
	// adding the view to a Threat Events saved query notification policy.
	AlertEnabled param.Field[bool] `json:"alert_enabled"`
	// Deprecated and ignored: saved-query alerting and rules were removed.
	AlertRollupEnabled param.Field[bool] `json:"alert_rollup_enabled"`
	// Unique name for the saved query
	Name param.Field[string] `json:"name"`
	// JSON string containing the query parameters
	QueryJson param.Field[string] `json:"query_json"`
	// Deprecated and ignored: saved-query alerting and rules were removed.
	RuleEnabled param.Field[bool] `json:"rule_enabled"`
	// Deprecated and ignored: saved-query alerting and rules were removed.
	RuleScope param.Field[string] `json:"rule_scope"`
}

func (r ThreatEventQueryEditParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ThreatEventQueryGetParams struct {
	// Account ID.
	AccountID param.Field[string] `path:"account_id" api:"required"`
}
