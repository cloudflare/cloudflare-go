// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package security_center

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

// Account-level Security Insights configuration for enabling or disabling
// scheduled security scans.
//
// StateService contains methods and other services that help with interacting with
// the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewStateService] method instead.
type StateService struct {
	Options []option.RequestOption
}

// NewStateService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewStateService(opts ...option.RequestOption) (r *StateService) {
	r = &StateService{}
	r.Options = opts
	return
}

// Updates account-level Security Center state. Currently supports enabling or
// disabling scans for the account. Returns the account's state after the update.
func (r *StateService) Update(ctx context.Context, params StateUpdateParams, opts ...option.RequestOption) (res *StateUpdateResponse, err error) {
	var env StateUpdateResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/security-center/state", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Returns account-level Security Center state: whether scans are enabled for the
// account and whether the account was recently reactivated from a dormant state.
func (r *StateService) Get(ctx context.Context, query StateGetParams, opts ...option.RequestOption) (res *StateGetResponse, err error) {
	var env StateGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/security-center/state", query.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type StateUpdateResponse struct {
	// Whether the account was recently reactivated from a dormant state (used to show
	// the reactivation banner).
	RecentDormantReactivation bool `json:"recent_dormant_reactivation" api:"required"`
	// Whether on-demand and scheduled scans are enabled for the account.
	ScansEnabled bool                    `json:"scans_enabled" api:"required"`
	JSON         stateUpdateResponseJSON `json:"-"`
}

// stateUpdateResponseJSON contains the JSON metadata for the struct
// [StateUpdateResponse]
type stateUpdateResponseJSON struct {
	RecentDormantReactivation apijson.Field
	ScansEnabled              apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *StateUpdateResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r stateUpdateResponseJSON) RawJSON() string {
	return r.raw
}

type StateGetResponse struct {
	// Whether the account was recently reactivated from a dormant state (used to show
	// the reactivation banner).
	RecentDormantReactivation bool `json:"recent_dormant_reactivation" api:"required"`
	// Whether on-demand and scheduled scans are enabled for the account.
	ScansEnabled bool                 `json:"scans_enabled" api:"required"`
	JSON         stateGetResponseJSON `json:"-"`
}

// stateGetResponseJSON contains the JSON metadata for the struct
// [StateGetResponse]
type stateGetResponseJSON struct {
	RecentDormantReactivation apijson.Field
	ScansEnabled              apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *StateGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r stateGetResponseJSON) RawJSON() string {
	return r.raw
}

type StateUpdateParams struct {
	// Identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Enable or disable scans for the account.
	ScansEnabled param.Field[bool] `json:"scans_enabled" api:"required"`
}

func (r StateUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type StateUpdateResponseEnvelope struct {
	Errors   []StateUpdateResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []StateUpdateResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success StateUpdateResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  StateUpdateResponse                `json:"result"`
	JSON    stateUpdateResponseEnvelopeJSON    `json:"-"`
}

// stateUpdateResponseEnvelopeJSON contains the JSON metadata for the struct
// [StateUpdateResponseEnvelope]
type stateUpdateResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StateUpdateResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r stateUpdateResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type StateUpdateResponseEnvelopeErrors struct {
	Code             int64                                   `json:"code" api:"required"`
	Message          string                                  `json:"message" api:"required"`
	DocumentationURL string                                  `json:"documentation_url"`
	Source           StateUpdateResponseEnvelopeErrorsSource `json:"source"`
	JSON             stateUpdateResponseEnvelopeErrorsJSON   `json:"-"`
}

// stateUpdateResponseEnvelopeErrorsJSON contains the JSON metadata for the struct
// [StateUpdateResponseEnvelopeErrors]
type stateUpdateResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *StateUpdateResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r stateUpdateResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type StateUpdateResponseEnvelopeErrorsSource struct {
	Pointer string                                      `json:"pointer"`
	JSON    stateUpdateResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// stateUpdateResponseEnvelopeErrorsSourceJSON contains the JSON metadata for the
// struct [StateUpdateResponseEnvelopeErrorsSource]
type stateUpdateResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StateUpdateResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r stateUpdateResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type StateUpdateResponseEnvelopeMessages struct {
	Code             int64                                     `json:"code" api:"required"`
	Message          string                                    `json:"message" api:"required"`
	DocumentationURL string                                    `json:"documentation_url"`
	Source           StateUpdateResponseEnvelopeMessagesSource `json:"source"`
	JSON             stateUpdateResponseEnvelopeMessagesJSON   `json:"-"`
}

// stateUpdateResponseEnvelopeMessagesJSON contains the JSON metadata for the
// struct [StateUpdateResponseEnvelopeMessages]
type stateUpdateResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *StateUpdateResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r stateUpdateResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type StateUpdateResponseEnvelopeMessagesSource struct {
	Pointer string                                        `json:"pointer"`
	JSON    stateUpdateResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// stateUpdateResponseEnvelopeMessagesSourceJSON contains the JSON metadata for the
// struct [StateUpdateResponseEnvelopeMessagesSource]
type stateUpdateResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StateUpdateResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r stateUpdateResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type StateUpdateResponseEnvelopeSuccess bool

const (
	StateUpdateResponseEnvelopeSuccessTrue StateUpdateResponseEnvelopeSuccess = true
)

func (r StateUpdateResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case StateUpdateResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type StateGetParams struct {
	// Identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type StateGetResponseEnvelope struct {
	Errors   []StateGetResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []StateGetResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success StateGetResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  StateGetResponse                `json:"result"`
	JSON    stateGetResponseEnvelopeJSON    `json:"-"`
}

// stateGetResponseEnvelopeJSON contains the JSON metadata for the struct
// [StateGetResponseEnvelope]
type stateGetResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StateGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r stateGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type StateGetResponseEnvelopeErrors struct {
	Code             int64                                `json:"code" api:"required"`
	Message          string                               `json:"message" api:"required"`
	DocumentationURL string                               `json:"documentation_url"`
	Source           StateGetResponseEnvelopeErrorsSource `json:"source"`
	JSON             stateGetResponseEnvelopeErrorsJSON   `json:"-"`
}

// stateGetResponseEnvelopeErrorsJSON contains the JSON metadata for the struct
// [StateGetResponseEnvelopeErrors]
type stateGetResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *StateGetResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r stateGetResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type StateGetResponseEnvelopeErrorsSource struct {
	Pointer string                                   `json:"pointer"`
	JSON    stateGetResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// stateGetResponseEnvelopeErrorsSourceJSON contains the JSON metadata for the
// struct [StateGetResponseEnvelopeErrorsSource]
type stateGetResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StateGetResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r stateGetResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type StateGetResponseEnvelopeMessages struct {
	Code             int64                                  `json:"code" api:"required"`
	Message          string                                 `json:"message" api:"required"`
	DocumentationURL string                                 `json:"documentation_url"`
	Source           StateGetResponseEnvelopeMessagesSource `json:"source"`
	JSON             stateGetResponseEnvelopeMessagesJSON   `json:"-"`
}

// stateGetResponseEnvelopeMessagesJSON contains the JSON metadata for the struct
// [StateGetResponseEnvelopeMessages]
type stateGetResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *StateGetResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r stateGetResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type StateGetResponseEnvelopeMessagesSource struct {
	Pointer string                                     `json:"pointer"`
	JSON    stateGetResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// stateGetResponseEnvelopeMessagesSourceJSON contains the JSON metadata for the
// struct [StateGetResponseEnvelopeMessagesSource]
type stateGetResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StateGetResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r stateGetResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type StateGetResponseEnvelopeSuccess bool

const (
	StateGetResponseEnvelopeSuccessTrue StateGetResponseEnvelopeSuccess = true
)

func (r StateGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case StateGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
