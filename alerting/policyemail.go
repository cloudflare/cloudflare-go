// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package alerting

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/cloudflare/cloudflare-go/v7/internal/apijson"
	"github.com/cloudflare/cloudflare-go/v7/internal/apiquery"
	"github.com/cloudflare/cloudflare-go/v7/internal/param"
	"github.com/cloudflare/cloudflare-go/v7/internal/requestconfig"
	"github.com/cloudflare/cloudflare-go/v7/option"
)

// PolicyEmailService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewPolicyEmailService] method instead.
type PolicyEmailService struct {
	Options []option.RequestOption
}

// NewPolicyEmailService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewPolicyEmailService(opts ...option.RequestOption) (r *PolicyEmailService) {
	r = &PolicyEmailService{}
	r.Options = opts
	return
}

// Shows details for unsubscribing an email address from a notification policy.
func (r *PolicyEmailService) Details(ctx context.Context, policyID string, params PolicyEmailDetailsParams, opts ...option.RequestOption) (res *PolicyEmailDetailsResponse, err error) {
	var env PolicyEmailDetailsResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if policyID == "" {
		err = errors.New("missing required policy_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/alerting/v3/policies/%s/email/unsubscribe", params.AccountID, policyID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Unsubscribes an email address from a notification policy.
func (r *PolicyEmailService) Unsubscribe(ctx context.Context, policyID string, params PolicyEmailUnsubscribeParams, opts ...option.RequestOption) (res *PolicyEmailUnsubscribeResponse, err error) {
	var env PolicyEmailUnsubscribeResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if policyID == "" {
		err = errors.New("missing required policy_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/alerting/v3/policies/%s/email/unsubscribe", params.AccountID, policyID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Response body for the GET show-unsubscribe-details endpoint. All fields are
// populated.
type PolicyEmailDetailsResponse struct {
	// The unique identifier of a notification policy
	ID    string `json:"id"`
	Token string `json:"token"`
	// The account id
	AccountID string `json:"account_id"`
	Email     string `json:"email" format:"email"`
	// Name of the policy.
	Name string                         `json:"name"`
	JSON policyEmailDetailsResponseJSON `json:"-"`
}

// policyEmailDetailsResponseJSON contains the JSON metadata for the struct
// [PolicyEmailDetailsResponse]
type policyEmailDetailsResponseJSON struct {
	ID          apijson.Field
	Token       apijson.Field
	AccountID   apijson.Field
	Email       apijson.Field
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyEmailDetailsResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyEmailDetailsResponseJSON) RawJSON() string {
	return r.raw
}

// Response body for the POST unsubscribe endpoint. name and token are not
// returned.
type PolicyEmailUnsubscribeResponse struct {
	// The unique identifier of a notification policy
	ID string `json:"id"`
	// The account id
	AccountID string                             `json:"account_id"`
	Email     string                             `json:"email" format:"email"`
	JSON      policyEmailUnsubscribeResponseJSON `json:"-"`
}

// policyEmailUnsubscribeResponseJSON contains the JSON metadata for the struct
// [PolicyEmailUnsubscribeResponse]
type policyEmailUnsubscribeResponseJSON struct {
	ID          apijson.Field
	AccountID   apijson.Field
	Email       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyEmailUnsubscribeResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyEmailUnsubscribeResponseJSON) RawJSON() string {
	return r.raw
}

type PolicyEmailDetailsParams struct {
	// The account id
	AccountID param.Field[string] `path:"account_id" api:"required"`
	Token     param.Field[string] `query:"token" api:"required"`
	Email     param.Field[string] `query:"email" api:"required" format:"email"`
}

// URLQuery serializes [PolicyEmailDetailsParams]'s query parameters as
// `url.Values`.
func (r PolicyEmailDetailsParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type PolicyEmailDetailsResponseEnvelope struct {
	Errors   []PolicyEmailDetailsResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []PolicyEmailDetailsResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful
	Success PolicyEmailDetailsResponseEnvelopeSuccess `json:"success" api:"required"`
	// Response body for the GET show-unsubscribe-details endpoint. All fields are
	// populated.
	Result PolicyEmailDetailsResponse             `json:"result"`
	JSON   policyEmailDetailsResponseEnvelopeJSON `json:"-"`
}

// policyEmailDetailsResponseEnvelopeJSON contains the JSON metadata for the struct
// [PolicyEmailDetailsResponseEnvelope]
type policyEmailDetailsResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyEmailDetailsResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyEmailDetailsResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type PolicyEmailDetailsResponseEnvelopeErrors struct {
	Message string                                       `json:"message" api:"required"`
	Code    int64                                        `json:"code"`
	JSON    policyEmailDetailsResponseEnvelopeErrorsJSON `json:"-"`
}

// policyEmailDetailsResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [PolicyEmailDetailsResponseEnvelopeErrors]
type policyEmailDetailsResponseEnvelopeErrorsJSON struct {
	Message     apijson.Field
	Code        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyEmailDetailsResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyEmailDetailsResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type PolicyEmailDetailsResponseEnvelopeMessages struct {
	Message string                                         `json:"message" api:"required"`
	Code    int64                                          `json:"code"`
	JSON    policyEmailDetailsResponseEnvelopeMessagesJSON `json:"-"`
}

// policyEmailDetailsResponseEnvelopeMessagesJSON contains the JSON metadata for
// the struct [PolicyEmailDetailsResponseEnvelopeMessages]
type policyEmailDetailsResponseEnvelopeMessagesJSON struct {
	Message     apijson.Field
	Code        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyEmailDetailsResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyEmailDetailsResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful
type PolicyEmailDetailsResponseEnvelopeSuccess bool

const (
	PolicyEmailDetailsResponseEnvelopeSuccessTrue PolicyEmailDetailsResponseEnvelopeSuccess = true
)

func (r PolicyEmailDetailsResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case PolicyEmailDetailsResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type PolicyEmailUnsubscribeParams struct {
	// The account id
	AccountID param.Field[string] `path:"account_id" api:"required"`
	Token     param.Field[string] `query:"token" api:"required"`
	Email     param.Field[string] `query:"email" api:"required" format:"email"`
}

// URLQuery serializes [PolicyEmailUnsubscribeParams]'s query parameters as
// `url.Values`.
func (r PolicyEmailUnsubscribeParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type PolicyEmailUnsubscribeResponseEnvelope struct {
	Errors   []PolicyEmailUnsubscribeResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []PolicyEmailUnsubscribeResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful
	Success PolicyEmailUnsubscribeResponseEnvelopeSuccess `json:"success" api:"required"`
	// Response body for the POST unsubscribe endpoint. name and token are not
	// returned.
	Result PolicyEmailUnsubscribeResponse             `json:"result"`
	JSON   policyEmailUnsubscribeResponseEnvelopeJSON `json:"-"`
}

// policyEmailUnsubscribeResponseEnvelopeJSON contains the JSON metadata for the
// struct [PolicyEmailUnsubscribeResponseEnvelope]
type policyEmailUnsubscribeResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyEmailUnsubscribeResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyEmailUnsubscribeResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type PolicyEmailUnsubscribeResponseEnvelopeErrors struct {
	Message string                                           `json:"message" api:"required"`
	Code    int64                                            `json:"code"`
	JSON    policyEmailUnsubscribeResponseEnvelopeErrorsJSON `json:"-"`
}

// policyEmailUnsubscribeResponseEnvelopeErrorsJSON contains the JSON metadata for
// the struct [PolicyEmailUnsubscribeResponseEnvelopeErrors]
type policyEmailUnsubscribeResponseEnvelopeErrorsJSON struct {
	Message     apijson.Field
	Code        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyEmailUnsubscribeResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyEmailUnsubscribeResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type PolicyEmailUnsubscribeResponseEnvelopeMessages struct {
	Message string                                             `json:"message" api:"required"`
	Code    int64                                              `json:"code"`
	JSON    policyEmailUnsubscribeResponseEnvelopeMessagesJSON `json:"-"`
}

// policyEmailUnsubscribeResponseEnvelopeMessagesJSON contains the JSON metadata
// for the struct [PolicyEmailUnsubscribeResponseEnvelopeMessages]
type policyEmailUnsubscribeResponseEnvelopeMessagesJSON struct {
	Message     apijson.Field
	Code        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PolicyEmailUnsubscribeResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r policyEmailUnsubscribeResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful
type PolicyEmailUnsubscribeResponseEnvelopeSuccess bool

const (
	PolicyEmailUnsubscribeResponseEnvelopeSuccessTrue PolicyEmailUnsubscribeResponseEnvelopeSuccess = true
)

func (r PolicyEmailUnsubscribeResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case PolicyEmailUnsubscribeResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
