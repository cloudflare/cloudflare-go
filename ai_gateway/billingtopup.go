// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package ai_gateway

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/cloudflare/cloudflare-go/v7/internal/apijson"
	"github.com/cloudflare/cloudflare-go/v7/internal/param"
	"github.com/cloudflare/cloudflare-go/v7/internal/requestconfig"
	"github.com/cloudflare/cloudflare-go/v7/option"
)

// BillingTopupService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBillingTopupService] method instead.
type BillingTopupService struct {
	Options []option.RequestOption
	Config  *BillingTopupConfigService
}

// NewBillingTopupService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewBillingTopupService(opts ...option.RequestOption) (r *BillingTopupService) {
	r = &BillingTopupService{}
	r.Options = opts
	r.Config = NewBillingTopupConfigService(opts...)
	return
}

// Create a credit top-up for the given account, charged to the account's default
// payment method. Requires a dashboard session; API token, OAuth, and service
// credentials receive 403.
func (r *BillingTopupService) New(ctx context.Context, params BillingTopupNewParams, opts ...option.RequestOption) (res *BillingTopupNewResponse, err error) {
	var env BillingTopupNewResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/ai-gateway/billing/topup", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Deprecated: use GET /topup/eligibility, which reads the account's payment
// methods itself. This endpoint keeps working while that one answers 409 for the
// account. Reports whether the account can make a manual top-up, given the payment
// methods in the request body. Advisory only: every top-up checks again.
//
// Deprecated: deprecated
func (r *BillingTopupService) Eligibility(ctx context.Context, params BillingTopupEligibilityParams, opts ...option.RequestOption) (res *BillingTopupEligibilityResponse, err error) {
	var env BillingTopupEligibilityResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/ai-gateway/billing/topup/eligibility", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Reports whether the account can top up: its payment methods and whether each can
// pay for a top-up, whether a manual top-up is available and its limits, and the
// auto top-up state. Advisory only: every top-up checks again. Answers 409 while
// this endpoint isn't available for the account yet.
func (r *BillingTopupService) GetEligibility(ctx context.Context, query BillingTopupGetEligibilityParams, opts ...option.RequestOption) (res *BillingTopupGetEligibilityResponse, err error) {
	var env BillingTopupGetEligibilityResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/ai-gateway/billing/topup/eligibility", query.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Deprecated: use `manual_topup.limits` from GET /topup/eligibility. Retrieve the
// minimum and maximum allowed top-up amounts (in cents) for this account.
//
// Deprecated: deprecated
func (r *BillingTopupService) Limits(ctx context.Context, query BillingTopupLimitsParams, opts ...option.RequestOption) (res *BillingTopupLimitsResponse, err error) {
	var env BillingTopupLimitsResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/ai-gateway/billing/topup/limits", query.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Get the payment processing status of a top-up by its top-up identifier.
func (r *BillingTopupService) Status(ctx context.Context, params BillingTopupStatusParams, opts ...option.RequestOption) (res *BillingTopupStatusResponse, err error) {
	var env BillingTopupStatusResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/ai-gateway/billing/topup/status", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type BillingTopupNewResponse struct {
	// Client secret used to complete payment authentication.
	ClientSecret string `json:"client_secret" api:"required,nullable"`
	// Whether the user was already onboarded.
	Onboarding bool `json:"onboarding" api:"required"`
	// Top-up payment identifier.
	PaymentIntentID string `json:"payment_intent_id" api:"required"`
	// Card brand (visa, mastercard, etc.).
	Brand string `json:"brand"`
	// Last 4 digits of card.
	Last4 string                      `json:"last4"`
	JSON  billingTopupNewResponseJSON `json:"-"`
}

// billingTopupNewResponseJSON contains the JSON metadata for the struct
// [BillingTopupNewResponse]
type billingTopupNewResponseJSON struct {
	ClientSecret    apijson.Field
	Onboarding      apijson.Field
	PaymentIntentID apijson.Field
	Brand           apijson.Field
	Last4           apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *BillingTopupNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupNewResponseJSON) RawJSON() string {
	return r.raw
}

type BillingTopupEligibilityResponse struct {
	// Account-level payment-method state derived from the provided list.
	AccountPaymentMethodState BillingTopupEligibilityResponseAccountPaymentMethodState `json:"account_payment_method_state" api:"required"`
	// AI Gateway billing profile resolution outcome.
	AigCustomerState BillingTopupEligibilityResponseAigCustomerState `json:"aig_customer_state" api:"required"`
	// Whether AI Gateway billing has a default payment method.
	AigDefaultPaymentMethodState BillingTopupEligibilityResponseAigDefaultPaymentMethodState `json:"aig_default_payment_method_state" api:"required"`
	// Card to reference in the UI, e.g. "use card ending 1234".
	DisplayPaymentMethod BillingTopupEligibilityResponseDisplayPaymentMethod `json:"display_payment_method" api:"required,nullable"`
	// True only when reason === ELIGIBLE.
	Eligible bool `json:"eligible" api:"required"`
	// Canonical eligibility outcome for display and support triage.
	Reason BillingTopupEligibilityResponseReason `json:"reason" api:"required"`
	// Machine-readable next step.
	RecommendedAction BillingTopupEligibilityResponseRecommendedAction `json:"recommended_action" api:"required"`
	// Whether the customer can resolve this themselves (vs contact support).
	Recoverable bool                                `json:"recoverable" api:"required"`
	JSON        billingTopupEligibilityResponseJSON `json:"-"`
}

// billingTopupEligibilityResponseJSON contains the JSON metadata for the struct
// [BillingTopupEligibilityResponse]
type billingTopupEligibilityResponseJSON struct {
	AccountPaymentMethodState    apijson.Field
	AigCustomerState             apijson.Field
	AigDefaultPaymentMethodState apijson.Field
	DisplayPaymentMethod         apijson.Field
	Eligible                     apijson.Field
	Reason                       apijson.Field
	RecommendedAction            apijson.Field
	Recoverable                  apijson.Field
	raw                          string
	ExtraFields                  map[string]apijson.Field
}

func (r *BillingTopupEligibilityResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupEligibilityResponseJSON) RawJSON() string {
	return r.raw
}

// Account-level payment-method state derived from the provided list.
type BillingTopupEligibilityResponseAccountPaymentMethodState string

const (
	BillingTopupEligibilityResponseAccountPaymentMethodStateNone             BillingTopupEligibilityResponseAccountPaymentMethodState = "NONE"
	BillingTopupEligibilityResponseAccountPaymentMethodStateUnsupportedOnly  BillingTopupEligibilityResponseAccountPaymentMethodState = "UNSUPPORTED_ONLY"
	BillingTopupEligibilityResponseAccountPaymentMethodStateSupportedPresent BillingTopupEligibilityResponseAccountPaymentMethodState = "SUPPORTED_PRESENT"
	BillingTopupEligibilityResponseAccountPaymentMethodStateUnknown          BillingTopupEligibilityResponseAccountPaymentMethodState = "UNKNOWN"
)

func (r BillingTopupEligibilityResponseAccountPaymentMethodState) IsKnown() bool {
	switch r {
	case BillingTopupEligibilityResponseAccountPaymentMethodStateNone, BillingTopupEligibilityResponseAccountPaymentMethodStateUnsupportedOnly, BillingTopupEligibilityResponseAccountPaymentMethodStateSupportedPresent, BillingTopupEligibilityResponseAccountPaymentMethodStateUnknown:
		return true
	}
	return false
}

// AI Gateway billing profile resolution outcome.
type BillingTopupEligibilityResponseAigCustomerState string

const (
	BillingTopupEligibilityResponseAigCustomerStateResolved         BillingTopupEligibilityResponseAigCustomerState = "RESOLVED"
	BillingTopupEligibilityResponseAigCustomerStateResolutionFailed BillingTopupEligibilityResponseAigCustomerState = "RESOLUTION_FAILED"
)

func (r BillingTopupEligibilityResponseAigCustomerState) IsKnown() bool {
	switch r {
	case BillingTopupEligibilityResponseAigCustomerStateResolved, BillingTopupEligibilityResponseAigCustomerStateResolutionFailed:
		return true
	}
	return false
}

// Whether AI Gateway billing has a default payment method.
type BillingTopupEligibilityResponseAigDefaultPaymentMethodState string

const (
	BillingTopupEligibilityResponseAigDefaultPaymentMethodStatePresent BillingTopupEligibilityResponseAigDefaultPaymentMethodState = "PRESENT"
	BillingTopupEligibilityResponseAigDefaultPaymentMethodStateMissing BillingTopupEligibilityResponseAigDefaultPaymentMethodState = "MISSING"
)

func (r BillingTopupEligibilityResponseAigDefaultPaymentMethodState) IsKnown() bool {
	switch r {
	case BillingTopupEligibilityResponseAigDefaultPaymentMethodStatePresent, BillingTopupEligibilityResponseAigDefaultPaymentMethodStateMissing:
		return true
	}
	return false
}

// Card to reference in the UI, e.g. "use card ending 1234".
type BillingTopupEligibilityResponseDisplayPaymentMethod struct {
	// Last 4 digits of the card.
	Last4 string `json:"last4" api:"required"`
	// Card brand, when known.
	Brand string                                                  `json:"brand"`
	JSON  billingTopupEligibilityResponseDisplayPaymentMethodJSON `json:"-"`
}

// billingTopupEligibilityResponseDisplayPaymentMethodJSON contains the JSON
// metadata for the struct [BillingTopupEligibilityResponseDisplayPaymentMethod]
type billingTopupEligibilityResponseDisplayPaymentMethodJSON struct {
	Last4       apijson.Field
	Brand       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupEligibilityResponseDisplayPaymentMethod) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupEligibilityResponseDisplayPaymentMethodJSON) RawJSON() string {
	return r.raw
}

// Canonical eligibility outcome for display and support triage.
type BillingTopupEligibilityResponseReason string

const (
	BillingTopupEligibilityResponseReasonEligible                           BillingTopupEligibilityResponseReason = "ELIGIBLE"
	BillingTopupEligibilityResponseReasonNoAccountPaymentMethod             BillingTopupEligibilityResponseReason = "NO_ACCOUNT_PAYMENT_METHOD"
	BillingTopupEligibilityResponseReasonUnsupportedAccountPaymentMethod    BillingTopupEligibilityResponseReason = "UNSUPPORTED_ACCOUNT_PAYMENT_METHOD"
	BillingTopupEligibilityResponseReasonAccountPaymentMethodNotDefault     BillingTopupEligibilityResponseReason = "ACCOUNT_PAYMENT_METHOD_NOT_DEFAULT"
	BillingTopupEligibilityResponseReasonAccountPaymentMethodNotLinkedToAig BillingTopupEligibilityResponseReason = "ACCOUNT_PAYMENT_METHOD_NOT_LINKED_TO_AIG"
	BillingTopupEligibilityResponseReasonContractBillingNotSelfServe        BillingTopupEligibilityResponseReason = "CONTRACT_BILLING_NOT_SELF_SERVE"
	BillingTopupEligibilityResponseReasonAigCustomerResolutionFailed        BillingTopupEligibilityResponseReason = "AIG_CUSTOMER_RESOLUTION_FAILED"
	BillingTopupEligibilityResponseReasonPending3DSAuthentication           BillingTopupEligibilityResponseReason = "PENDING_3DS_AUTHENTICATION"
	BillingTopupEligibilityResponseReasonPaymentAuthenticationFailed        BillingTopupEligibilityResponseReason = "PAYMENT_AUTHENTICATION_FAILED"
)

func (r BillingTopupEligibilityResponseReason) IsKnown() bool {
	switch r {
	case BillingTopupEligibilityResponseReasonEligible, BillingTopupEligibilityResponseReasonNoAccountPaymentMethod, BillingTopupEligibilityResponseReasonUnsupportedAccountPaymentMethod, BillingTopupEligibilityResponseReasonAccountPaymentMethodNotDefault, BillingTopupEligibilityResponseReasonAccountPaymentMethodNotLinkedToAig, BillingTopupEligibilityResponseReasonContractBillingNotSelfServe, BillingTopupEligibilityResponseReasonAigCustomerResolutionFailed, BillingTopupEligibilityResponseReasonPending3DSAuthentication, BillingTopupEligibilityResponseReasonPaymentAuthenticationFailed:
		return true
	}
	return false
}

// Machine-readable next step.
type BillingTopupEligibilityResponseRecommendedAction string

const (
	BillingTopupEligibilityResponseRecommendedActionNone                      BillingTopupEligibilityResponseRecommendedAction = "NONE"
	BillingTopupEligibilityResponseRecommendedActionAddSupportedPaymentMethod BillingTopupEligibilityResponseRecommendedAction = "ADD_SUPPORTED_PAYMENT_METHOD"
	BillingTopupEligibilityResponseRecommendedActionUseExistingCard           BillingTopupEligibilityResponseRecommendedAction = "USE_EXISTING_CARD"
	BillingTopupEligibilityResponseRecommendedActionSetCardAsDefault          BillingTopupEligibilityResponseRecommendedAction = "SET_CARD_AS_DEFAULT"
	BillingTopupEligibilityResponseRecommendedActionContactSupport            BillingTopupEligibilityResponseRecommendedAction = "CONTACT_SUPPORT"
	BillingTopupEligibilityResponseRecommendedActionResumeAuthentication      BillingTopupEligibilityResponseRecommendedAction = "RESUME_AUTHENTICATION"
	BillingTopupEligibilityResponseRecommendedActionRetry                     BillingTopupEligibilityResponseRecommendedAction = "RETRY"
)

func (r BillingTopupEligibilityResponseRecommendedAction) IsKnown() bool {
	switch r {
	case BillingTopupEligibilityResponseRecommendedActionNone, BillingTopupEligibilityResponseRecommendedActionAddSupportedPaymentMethod, BillingTopupEligibilityResponseRecommendedActionUseExistingCard, BillingTopupEligibilityResponseRecommendedActionSetCardAsDefault, BillingTopupEligibilityResponseRecommendedActionContactSupport, BillingTopupEligibilityResponseRecommendedActionResumeAuthentication, BillingTopupEligibilityResponseRecommendedActionRetry:
		return true
	}
	return false
}

type BillingTopupGetEligibilityResponse struct {
	// Auto top-up state.
	AutoTopup BillingTopupGetEligibilityResponseAutoTopup `json:"auto_topup" api:"required"`
	// Response contract version. Always `2`.
	ContractVersion BillingTopupGetEligibilityResponseContractVersion `json:"contract_version" api:"required"`
	// When eligibility was evaluated, as an ISO 8601 timestamp.
	EvaluatedAt time.Time `json:"evaluated_at" api:"required" format:"date-time"`
	// Manual top-up availability.
	ManualTopup BillingTopupGetEligibilityResponseManualTopup `json:"manual_topup" api:"required"`
	// The account's payment methods, and whether each can pay for a top-up.
	PaymentMethods []BillingTopupGetEligibilityResponsePaymentMethod `json:"payment_methods" api:"required"`
	// What prevents a manual top-up, or `NONE`. `CONTRACT_BILLING`: the account is
	// billed by contract. `ACCOUNT_RESTRICTED`: the account is restricted.
	// `ELIGIBILITY_UNAVAILABLE`: eligibility could not be determined.
	// `NO_ELIGIBLE_PAYMENT_METHOD`: no payment method can pay for a top-up.
	// `DAILY_LIMIT_REACHED`: the account reached its daily top-up limit.
	Reason BillingTopupGetEligibilityResponseReason `json:"reason" api:"required"`
	// `ready` when a manual top-up is available, `blocked` when `reason` prevents one,
	// or `unavailable` when eligibility could not be determined and the request can be
	// retried.
	Status BillingTopupGetEligibilityResponseStatus `json:"status" api:"required"`
	JSON   billingTopupGetEligibilityResponseJSON   `json:"-"`
}

// billingTopupGetEligibilityResponseJSON contains the JSON metadata for the struct
// [BillingTopupGetEligibilityResponse]
type billingTopupGetEligibilityResponseJSON struct {
	AutoTopup       apijson.Field
	ContractVersion apijson.Field
	EvaluatedAt     apijson.Field
	ManualTopup     apijson.Field
	PaymentMethods  apijson.Field
	Reason          apijson.Field
	Status          apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *BillingTopupGetEligibilityResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupGetEligibilityResponseJSON) RawJSON() string {
	return r.raw
}

// Auto top-up state.
type BillingTopupGetEligibilityResponseAutoTopup struct {
	// Whether auto top-up can be set up or changed now.
	CanConfigure bool `json:"can_configure" api:"required"`
	// Configured threshold and amount. Null unless `state` is `active` or
	// `needs_confirmation`.
	Config BillingTopupGetEligibilityResponseAutoTopupConfig `json:"config" api:"required,nullable"`
	// Allowed auto top-up values.
	Limits BillingTopupGetEligibilityResponseAutoTopupLimits `json:"limits" api:"required"`
	// Payment method auto top-up charges or, once stopped, the one it stopped on. Null
	// when there is none to name.
	PaymentMethodID string `json:"payment_method_id" api:"required,nullable"`
	// `first_topup_required`: auto top-up can be set up after the first manual top-up.
	// `not_configured`: auto top-up is off. `active`: auto top-up is on.
	// `needs_confirmation`: auto top-up is on, but its card has to be confirmed or
	// replaced. `stopped`: auto top-up was turned off; `stopped_reason` says why, when
	// known.
	State BillingTopupGetEligibilityResponseAutoTopupState `json:"state" api:"required"`
	// Why auto top-up stopped. Present only when `state` is `stopped` and the reason
	// is known.
	StoppedReason BillingTopupGetEligibilityResponseAutoTopupStoppedReason `json:"stopped_reason"`
	JSON          billingTopupGetEligibilityResponseAutoTopupJSON          `json:"-"`
}

// billingTopupGetEligibilityResponseAutoTopupJSON contains the JSON metadata for
// the struct [BillingTopupGetEligibilityResponseAutoTopup]
type billingTopupGetEligibilityResponseAutoTopupJSON struct {
	CanConfigure    apijson.Field
	Config          apijson.Field
	Limits          apijson.Field
	PaymentMethodID apijson.Field
	State           apijson.Field
	StoppedReason   apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *BillingTopupGetEligibilityResponseAutoTopup) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupGetEligibilityResponseAutoTopupJSON) RawJSON() string {
	return r.raw
}

// Configured threshold and amount. Null unless `state` is `active` or
// `needs_confirmation`.
type BillingTopupGetEligibilityResponseAutoTopupConfig struct {
	// Amount in cents that each auto top-up adds.
	AmountCents int64 `json:"amount_cents" api:"required"`
	// Balance threshold in cents that triggers an auto top-up.
	ThresholdCents int64                                                 `json:"threshold_cents" api:"required"`
	JSON           billingTopupGetEligibilityResponseAutoTopupConfigJSON `json:"-"`
}

// billingTopupGetEligibilityResponseAutoTopupConfigJSON contains the JSON metadata
// for the struct [BillingTopupGetEligibilityResponseAutoTopupConfig]
type billingTopupGetEligibilityResponseAutoTopupConfigJSON struct {
	AmountCents    apijson.Field
	ThresholdCents apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *BillingTopupGetEligibilityResponseAutoTopupConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupGetEligibilityResponseAutoTopupConfigJSON) RawJSON() string {
	return r.raw
}

// Allowed auto top-up values.
type BillingTopupGetEligibilityResponseAutoTopupLimits struct {
	// Maximum auto top-up amount in cents.
	AmountMaxCents int64 `json:"amount_max_cents" api:"required"`
	// Minimum auto top-up amount in cents.
	AmountMinCents int64 `json:"amount_min_cents" api:"required"`
	// Minimum threshold in cents.
	ThresholdMinCents int64                                                 `json:"threshold_min_cents" api:"required"`
	JSON              billingTopupGetEligibilityResponseAutoTopupLimitsJSON `json:"-"`
}

// billingTopupGetEligibilityResponseAutoTopupLimitsJSON contains the JSON metadata
// for the struct [BillingTopupGetEligibilityResponseAutoTopupLimits]
type billingTopupGetEligibilityResponseAutoTopupLimitsJSON struct {
	AmountMaxCents    apijson.Field
	AmountMinCents    apijson.Field
	ThresholdMinCents apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *BillingTopupGetEligibilityResponseAutoTopupLimits) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupGetEligibilityResponseAutoTopupLimitsJSON) RawJSON() string {
	return r.raw
}

// `first_topup_required`: auto top-up can be set up after the first manual top-up.
// `not_configured`: auto top-up is off. `active`: auto top-up is on.
// `needs_confirmation`: auto top-up is on, but its card has to be confirmed or
// replaced. `stopped`: auto top-up was turned off; `stopped_reason` says why, when
// known.
type BillingTopupGetEligibilityResponseAutoTopupState string

const (
	BillingTopupGetEligibilityResponseAutoTopupStateFirstTopupRequired BillingTopupGetEligibilityResponseAutoTopupState = "first_topup_required"
	BillingTopupGetEligibilityResponseAutoTopupStateNotConfigured      BillingTopupGetEligibilityResponseAutoTopupState = "not_configured"
	BillingTopupGetEligibilityResponseAutoTopupStateActive             BillingTopupGetEligibilityResponseAutoTopupState = "active"
	BillingTopupGetEligibilityResponseAutoTopupStateNeedsConfirmation  BillingTopupGetEligibilityResponseAutoTopupState = "needs_confirmation"
	BillingTopupGetEligibilityResponseAutoTopupStateStopped            BillingTopupGetEligibilityResponseAutoTopupState = "stopped"
)

func (r BillingTopupGetEligibilityResponseAutoTopupState) IsKnown() bool {
	switch r {
	case BillingTopupGetEligibilityResponseAutoTopupStateFirstTopupRequired, BillingTopupGetEligibilityResponseAutoTopupStateNotConfigured, BillingTopupGetEligibilityResponseAutoTopupStateActive, BillingTopupGetEligibilityResponseAutoTopupStateNeedsConfirmation, BillingTopupGetEligibilityResponseAutoTopupStateStopped:
		return true
	}
	return false
}

// Why auto top-up stopped. Present only when `state` is `stopped` and the reason
// is known.
type BillingTopupGetEligibilityResponseAutoTopupStoppedReason string

const (
	BillingTopupGetEligibilityResponseAutoTopupStoppedReasonPaymentMethodRemoved      BillingTopupGetEligibilityResponseAutoTopupStoppedReason = "payment_method_removed"
	BillingTopupGetEligibilityResponseAutoTopupStoppedReasonPaymentMethodChanged      BillingTopupGetEligibilityResponseAutoTopupStoppedReason = "payment_method_changed"
	BillingTopupGetEligibilityResponseAutoTopupStoppedReasonExpiredCard               BillingTopupGetEligibilityResponseAutoTopupStoppedReason = "expired_card"
	BillingTopupGetEligibilityResponseAutoTopupStoppedReasonPaymentMethodNotSupported BillingTopupGetEligibilityResponseAutoTopupStoppedReason = "payment_method_not_supported"
	BillingTopupGetEligibilityResponseAutoTopupStoppedReasonPrepaidCardNotSupported   BillingTopupGetEligibilityResponseAutoTopupStoppedReason = "prepaid_card_not_supported"
	BillingTopupGetEligibilityResponseAutoTopupStoppedReasonPaymentDeclined           BillingTopupGetEligibilityResponseAutoTopupStoppedReason = "payment_declined"
	BillingTopupGetEligibilityResponseAutoTopupStoppedReasonAmountOutOfRange          BillingTopupGetEligibilityResponseAutoTopupStoppedReason = "amount_out_of_range"
)

func (r BillingTopupGetEligibilityResponseAutoTopupStoppedReason) IsKnown() bool {
	switch r {
	case BillingTopupGetEligibilityResponseAutoTopupStoppedReasonPaymentMethodRemoved, BillingTopupGetEligibilityResponseAutoTopupStoppedReasonPaymentMethodChanged, BillingTopupGetEligibilityResponseAutoTopupStoppedReasonExpiredCard, BillingTopupGetEligibilityResponseAutoTopupStoppedReasonPaymentMethodNotSupported, BillingTopupGetEligibilityResponseAutoTopupStoppedReasonPrepaidCardNotSupported, BillingTopupGetEligibilityResponseAutoTopupStoppedReasonPaymentDeclined, BillingTopupGetEligibilityResponseAutoTopupStoppedReasonAmountOutOfRange:
		return true
	}
	return false
}

// Response contract version. Always `2`.
type BillingTopupGetEligibilityResponseContractVersion float64

const (
	BillingTopupGetEligibilityResponseContractVersion2 BillingTopupGetEligibilityResponseContractVersion = 2
)

func (r BillingTopupGetEligibilityResponseContractVersion) IsKnown() bool {
	switch r {
	case BillingTopupGetEligibilityResponseContractVersion2:
		return true
	}
	return false
}

// Manual top-up availability.
type BillingTopupGetEligibilityResponseManualTopup struct {
	// Whether a manual top-up can be made now. True only when `status` is `ready`.
	Available bool `json:"available" api:"required"`
	// Payment method to preselect: the default when it can pay, otherwise the first
	// that can. Null when none can.
	DefaultPaymentMethodID string `json:"default_payment_method_id" api:"required,nullable"`
	// Allowed manual top-up amounts.
	Limits BillingTopupGetEligibilityResponseManualTopupLimits `json:"limits" api:"required"`
	JSON   billingTopupGetEligibilityResponseManualTopupJSON   `json:"-"`
}

// billingTopupGetEligibilityResponseManualTopupJSON contains the JSON metadata for
// the struct [BillingTopupGetEligibilityResponseManualTopup]
type billingTopupGetEligibilityResponseManualTopupJSON struct {
	Available              apijson.Field
	DefaultPaymentMethodID apijson.Field
	Limits                 apijson.Field
	raw                    string
	ExtraFields            map[string]apijson.Field
}

func (r *BillingTopupGetEligibilityResponseManualTopup) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupGetEligibilityResponseManualTopupJSON) RawJSON() string {
	return r.raw
}

// Allowed manual top-up amounts.
type BillingTopupGetEligibilityResponseManualTopupLimits struct {
	// Currency of the amounts. Always `USD`.
	Currency BillingTopupGetEligibilityResponseManualTopupLimitsCurrency `json:"currency" api:"required"`
	// Maximum top-up amount in cents.
	MaxCents int64 `json:"max_cents" api:"required"`
	// Minimum top-up amount in cents.
	MinCents int64                                                   `json:"min_cents" api:"required"`
	JSON     billingTopupGetEligibilityResponseManualTopupLimitsJSON `json:"-"`
}

// billingTopupGetEligibilityResponseManualTopupLimitsJSON contains the JSON
// metadata for the struct [BillingTopupGetEligibilityResponseManualTopupLimits]
type billingTopupGetEligibilityResponseManualTopupLimitsJSON struct {
	Currency    apijson.Field
	MaxCents    apijson.Field
	MinCents    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupGetEligibilityResponseManualTopupLimits) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupGetEligibilityResponseManualTopupLimitsJSON) RawJSON() string {
	return r.raw
}

// Currency of the amounts. Always `USD`.
type BillingTopupGetEligibilityResponseManualTopupLimitsCurrency string

const (
	BillingTopupGetEligibilityResponseManualTopupLimitsCurrencyUsd BillingTopupGetEligibilityResponseManualTopupLimitsCurrency = "USD"
)

func (r BillingTopupGetEligibilityResponseManualTopupLimitsCurrency) IsKnown() bool {
	switch r {
	case BillingTopupGetEligibilityResponseManualTopupLimitsCurrencyUsd:
		return true
	}
	return false
}

type BillingTopupGetEligibilityResponsePaymentMethod struct {
	// Payment method identifier.
	ID string `json:"id" api:"required"`
	// Whether this is the account's default payment method.
	IsDefault bool `json:"is_default" api:"required"`
	// Payment method type. A card saved in a wallet has the wallet type and its card
	// details. `link` is a card saved with Link, which has card details, or a Link
	// payment that no card funds, which has none.
	Type BillingTopupGetEligibilityResponsePaymentMethodsType `json:"type" api:"required"`
	// Whether this payment method can pay for a top-up.
	Usable bool `json:"usable" api:"required"`
	// Card brand. Present for cards, including cards saved in a wallet.
	Brand string `json:"brand"`
	// Expiration month, 1 to 12. Present for cards, including cards saved in a wallet.
	ExpMonth int64 `json:"exp_month"`
	// Four-digit expiration year. Present for cards, including cards saved in a
	// wallet.
	ExpYear int64 `json:"exp_year"`
	// Last 4 digits. Present for cards, including cards saved in a wallet.
	Last4 string `json:"last4"`
	// Why this payment method can't pay for a top-up. Present only when `usable` is
	// false.
	UnusableReason BillingTopupGetEligibilityResponsePaymentMethodsUnusableReason `json:"unusable_reason"`
	JSON           billingTopupGetEligibilityResponsePaymentMethodJSON            `json:"-"`
}

// billingTopupGetEligibilityResponsePaymentMethodJSON contains the JSON metadata
// for the struct [BillingTopupGetEligibilityResponsePaymentMethod]
type billingTopupGetEligibilityResponsePaymentMethodJSON struct {
	ID             apijson.Field
	IsDefault      apijson.Field
	Type           apijson.Field
	Usable         apijson.Field
	Brand          apijson.Field
	ExpMonth       apijson.Field
	ExpYear        apijson.Field
	Last4          apijson.Field
	UnusableReason apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *BillingTopupGetEligibilityResponsePaymentMethod) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupGetEligibilityResponsePaymentMethodJSON) RawJSON() string {
	return r.raw
}

// Payment method type. A card saved in a wallet has the wallet type and its card
// details. `link` is a card saved with Link, which has card details, or a Link
// payment that no card funds, which has none.
type BillingTopupGetEligibilityResponsePaymentMethodsType string

const (
	BillingTopupGetEligibilityResponsePaymentMethodsTypeCard      BillingTopupGetEligibilityResponsePaymentMethodsType = "card"
	BillingTopupGetEligibilityResponsePaymentMethodsTypeApplePay  BillingTopupGetEligibilityResponsePaymentMethodsType = "apple_pay"
	BillingTopupGetEligibilityResponsePaymentMethodsTypeGooglePay BillingTopupGetEligibilityResponsePaymentMethodsType = "google_pay"
	BillingTopupGetEligibilityResponsePaymentMethodsTypeLink      BillingTopupGetEligibilityResponsePaymentMethodsType = "link"
	BillingTopupGetEligibilityResponsePaymentMethodsTypePaypal    BillingTopupGetEligibilityResponsePaymentMethodsType = "paypal"
	BillingTopupGetEligibilityResponsePaymentMethodsTypeOther     BillingTopupGetEligibilityResponsePaymentMethodsType = "other"
)

func (r BillingTopupGetEligibilityResponsePaymentMethodsType) IsKnown() bool {
	switch r {
	case BillingTopupGetEligibilityResponsePaymentMethodsTypeCard, BillingTopupGetEligibilityResponsePaymentMethodsTypeApplePay, BillingTopupGetEligibilityResponsePaymentMethodsTypeGooglePay, BillingTopupGetEligibilityResponsePaymentMethodsTypeLink, BillingTopupGetEligibilityResponsePaymentMethodsTypePaypal, BillingTopupGetEligibilityResponsePaymentMethodsTypeOther:
		return true
	}
	return false
}

// Why this payment method can't pay for a top-up. Present only when `usable` is
// false.
type BillingTopupGetEligibilityResponsePaymentMethodsUnusableReason string

const (
	BillingTopupGetEligibilityResponsePaymentMethodsUnusableReasonPaymentMethodNotSupported BillingTopupGetEligibilityResponsePaymentMethodsUnusableReason = "payment_method_not_supported"
	BillingTopupGetEligibilityResponsePaymentMethodsUnusableReasonExpiredCard               BillingTopupGetEligibilityResponsePaymentMethodsUnusableReason = "expired_card"
	BillingTopupGetEligibilityResponsePaymentMethodsUnusableReasonPrepaidCardNotSupported   BillingTopupGetEligibilityResponsePaymentMethodsUnusableReason = "prepaid_card_not_supported"
	BillingTopupGetEligibilityResponsePaymentMethodsUnusableReasonCardNot3DSCapable         BillingTopupGetEligibilityResponsePaymentMethodsUnusableReason = "card_not_3ds_capable"
)

func (r BillingTopupGetEligibilityResponsePaymentMethodsUnusableReason) IsKnown() bool {
	switch r {
	case BillingTopupGetEligibilityResponsePaymentMethodsUnusableReasonPaymentMethodNotSupported, BillingTopupGetEligibilityResponsePaymentMethodsUnusableReasonExpiredCard, BillingTopupGetEligibilityResponsePaymentMethodsUnusableReasonPrepaidCardNotSupported, BillingTopupGetEligibilityResponsePaymentMethodsUnusableReasonCardNot3DSCapable:
		return true
	}
	return false
}

// What prevents a manual top-up, or `NONE`. `CONTRACT_BILLING`: the account is
// billed by contract. `ACCOUNT_RESTRICTED`: the account is restricted.
// `ELIGIBILITY_UNAVAILABLE`: eligibility could not be determined.
// `NO_ELIGIBLE_PAYMENT_METHOD`: no payment method can pay for a top-up.
// `DAILY_LIMIT_REACHED`: the account reached its daily top-up limit.
type BillingTopupGetEligibilityResponseReason string

const (
	BillingTopupGetEligibilityResponseReasonNone                    BillingTopupGetEligibilityResponseReason = "NONE"
	BillingTopupGetEligibilityResponseReasonContractBilling         BillingTopupGetEligibilityResponseReason = "CONTRACT_BILLING"
	BillingTopupGetEligibilityResponseReasonAccountRestricted       BillingTopupGetEligibilityResponseReason = "ACCOUNT_RESTRICTED"
	BillingTopupGetEligibilityResponseReasonEligibilityUnavailable  BillingTopupGetEligibilityResponseReason = "ELIGIBILITY_UNAVAILABLE"
	BillingTopupGetEligibilityResponseReasonNoEligiblePaymentMethod BillingTopupGetEligibilityResponseReason = "NO_ELIGIBLE_PAYMENT_METHOD"
	BillingTopupGetEligibilityResponseReasonDailyLimitReached       BillingTopupGetEligibilityResponseReason = "DAILY_LIMIT_REACHED"
)

func (r BillingTopupGetEligibilityResponseReason) IsKnown() bool {
	switch r {
	case BillingTopupGetEligibilityResponseReasonNone, BillingTopupGetEligibilityResponseReasonContractBilling, BillingTopupGetEligibilityResponseReasonAccountRestricted, BillingTopupGetEligibilityResponseReasonEligibilityUnavailable, BillingTopupGetEligibilityResponseReasonNoEligiblePaymentMethod, BillingTopupGetEligibilityResponseReasonDailyLimitReached:
		return true
	}
	return false
}

// `ready` when a manual top-up is available, `blocked` when `reason` prevents one,
// or `unavailable` when eligibility could not be determined and the request can be
// retried.
type BillingTopupGetEligibilityResponseStatus string

const (
	BillingTopupGetEligibilityResponseStatusReady       BillingTopupGetEligibilityResponseStatus = "ready"
	BillingTopupGetEligibilityResponseStatusBlocked     BillingTopupGetEligibilityResponseStatus = "blocked"
	BillingTopupGetEligibilityResponseStatusUnavailable BillingTopupGetEligibilityResponseStatus = "unavailable"
)

func (r BillingTopupGetEligibilityResponseStatus) IsKnown() bool {
	switch r {
	case BillingTopupGetEligibilityResponseStatusReady, BillingTopupGetEligibilityResponseStatusBlocked, BillingTopupGetEligibilityResponseStatusUnavailable:
		return true
	}
	return false
}

type BillingTopupLimitsResponse struct {
	// ISO 4217 currency code.
	Currency string `json:"currency" api:"required"`
	// Maximum allowed top-up amount in cents.
	MaxCents int64 `json:"max_cents" api:"required"`
	// Minimum allowed top-up amount in cents.
	MinCents int64                          `json:"min_cents" api:"required"`
	JSON     billingTopupLimitsResponseJSON `json:"-"`
}

// billingTopupLimitsResponseJSON contains the JSON metadata for the struct
// [BillingTopupLimitsResponse]
type billingTopupLimitsResponseJSON struct {
	Currency    apijson.Field
	MaxCents    apijson.Field
	MinCents    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupLimitsResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupLimitsResponseJSON) RawJSON() string {
	return r.raw
}

type BillingTopupStatusResponse struct {
	// Top-up identifier from the request.
	PaymentIntentID string `json:"payment_intent_id" api:"required"`
	// `completed` once the top-up payment is processed and its credits are added to
	// the balance, `pending` until then.
	Status BillingTopupStatusResponseStatus `json:"status" api:"required"`
	JSON   billingTopupStatusResponseJSON   `json:"-"`
}

// billingTopupStatusResponseJSON contains the JSON metadata for the struct
// [BillingTopupStatusResponse]
type billingTopupStatusResponseJSON struct {
	PaymentIntentID apijson.Field
	Status          apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *BillingTopupStatusResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupStatusResponseJSON) RawJSON() string {
	return r.raw
}

// `completed` once the top-up payment is processed and its credits are added to
// the balance, `pending` until then.
type BillingTopupStatusResponseStatus string

const (
	BillingTopupStatusResponseStatusCompleted BillingTopupStatusResponseStatus = "completed"
	BillingTopupStatusResponseStatusPending   BillingTopupStatusResponseStatus = "pending"
)

func (r BillingTopupStatusResponseStatus) IsKnown() bool {
	switch r {
	case BillingTopupStatusResponseStatusCompleted, BillingTopupStatusResponseStatusPending:
		return true
	}
	return false
}

type BillingTopupNewParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Top-up amount in cents (min 1000).
	Amount param.Field[int64] `json:"amount" api:"required"`
	// Payment method to charge instead of the customer's default payment method.
	PaymentMethodID param.Field[string] `json:"payment_method_id"`
}

func (r BillingTopupNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type BillingTopupNewResponseEnvelope struct {
	Errors     []BillingTopupNewResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages   []BillingTopupNewResponseEnvelopeMessages `json:"messages" api:"required"`
	Result     BillingTopupNewResponse                   `json:"result" api:"required"`
	Success    BillingTopupNewResponseEnvelopeSuccess    `json:"success" api:"required"`
	ResultInfo BillingTopupNewResponseEnvelopeResultInfo `json:"result_info"`
	JSON       billingTopupNewResponseEnvelopeJSON       `json:"-"`
}

// billingTopupNewResponseEnvelopeJSON contains the JSON metadata for the struct
// [BillingTopupNewResponseEnvelope]
type billingTopupNewResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	ResultInfo  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupNewResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupNewResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type BillingTopupNewResponseEnvelopeErrors struct {
	Code    float64                                   `json:"code" api:"required"`
	Message string                                    `json:"message" api:"required"`
	JSON    billingTopupNewResponseEnvelopeErrorsJSON `json:"-"`
}

// billingTopupNewResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [BillingTopupNewResponseEnvelopeErrors]
type billingTopupNewResponseEnvelopeErrorsJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupNewResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupNewResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type BillingTopupNewResponseEnvelopeMessages struct {
	Code    float64                                     `json:"code" api:"required"`
	Message string                                      `json:"message" api:"required"`
	JSON    billingTopupNewResponseEnvelopeMessagesJSON `json:"-"`
}

// billingTopupNewResponseEnvelopeMessagesJSON contains the JSON metadata for the
// struct [BillingTopupNewResponseEnvelopeMessages]
type billingTopupNewResponseEnvelopeMessagesJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupNewResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupNewResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type BillingTopupNewResponseEnvelopeSuccess bool

const (
	BillingTopupNewResponseEnvelopeSuccessTrue BillingTopupNewResponseEnvelopeSuccess = true
)

func (r BillingTopupNewResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case BillingTopupNewResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type BillingTopupNewResponseEnvelopeResultInfo struct {
	HasMore    bool                                          `json:"has_more" api:"required"`
	Page       float64                                       `json:"page" api:"required"`
	PerPage    float64                                       `json:"per_page" api:"required"`
	TotalCount float64                                       `json:"total_count" api:"required"`
	JSON       billingTopupNewResponseEnvelopeResultInfoJSON `json:"-"`
}

// billingTopupNewResponseEnvelopeResultInfoJSON contains the JSON metadata for the
// struct [BillingTopupNewResponseEnvelopeResultInfo]
type billingTopupNewResponseEnvelopeResultInfoJSON struct {
	HasMore     apijson.Field
	Page        apijson.Field
	PerPage     apijson.Field
	TotalCount  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupNewResponseEnvelopeResultInfo) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupNewResponseEnvelopeResultInfoJSON) RawJSON() string {
	return r.raw
}

type BillingTopupEligibilityParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Not accepted: any value answers 400. Read the current eligibility with GET
	// /topup/eligibility.
	ContractVersion param.Field[int64] `json:"contract_version"`
	// The account's payment methods. Omit it, or send an empty list, when there are
	// none.
	PaymentMethods param.Field[[]BillingTopupEligibilityParamsPaymentMethod] `json:"payment_methods"`
}

func (r BillingTopupEligibilityParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type BillingTopupEligibilityParamsPaymentMethod struct {
	// Whether this is the account default payment method.
	Default param.Field[bool] `json:"default"`
	// Last 4 digits, for display copy only.
	LastFour param.Field[string] `json:"last_four"`
	// Payment-method type. Absent or unrecognized is treated as non-card (does not
	// error). Known values: PAYPAL, CREDIT_CARD, APPLE_PAY, GOOGLE_PAY,
	// ACH_DIRECT_DEBIT, SEPA_DEBIT, CASHAPP, LINK, CRYPTO.
	Type param.Field[string] `json:"type"`
}

func (r BillingTopupEligibilityParamsPaymentMethod) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type BillingTopupEligibilityResponseEnvelope struct {
	Errors     []BillingTopupEligibilityResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages   []BillingTopupEligibilityResponseEnvelopeMessages `json:"messages" api:"required"`
	Result     BillingTopupEligibilityResponse                   `json:"result" api:"required"`
	Success    BillingTopupEligibilityResponseEnvelopeSuccess    `json:"success" api:"required"`
	ResultInfo BillingTopupEligibilityResponseEnvelopeResultInfo `json:"result_info"`
	JSON       billingTopupEligibilityResponseEnvelopeJSON       `json:"-"`
}

// billingTopupEligibilityResponseEnvelopeJSON contains the JSON metadata for the
// struct [BillingTopupEligibilityResponseEnvelope]
type billingTopupEligibilityResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	ResultInfo  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupEligibilityResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupEligibilityResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type BillingTopupEligibilityResponseEnvelopeErrors struct {
	Code    float64                                           `json:"code" api:"required"`
	Message string                                            `json:"message" api:"required"`
	JSON    billingTopupEligibilityResponseEnvelopeErrorsJSON `json:"-"`
}

// billingTopupEligibilityResponseEnvelopeErrorsJSON contains the JSON metadata for
// the struct [BillingTopupEligibilityResponseEnvelopeErrors]
type billingTopupEligibilityResponseEnvelopeErrorsJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupEligibilityResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupEligibilityResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type BillingTopupEligibilityResponseEnvelopeMessages struct {
	Code    float64                                             `json:"code" api:"required"`
	Message string                                              `json:"message" api:"required"`
	JSON    billingTopupEligibilityResponseEnvelopeMessagesJSON `json:"-"`
}

// billingTopupEligibilityResponseEnvelopeMessagesJSON contains the JSON metadata
// for the struct [BillingTopupEligibilityResponseEnvelopeMessages]
type billingTopupEligibilityResponseEnvelopeMessagesJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupEligibilityResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupEligibilityResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type BillingTopupEligibilityResponseEnvelopeSuccess bool

const (
	BillingTopupEligibilityResponseEnvelopeSuccessTrue BillingTopupEligibilityResponseEnvelopeSuccess = true
)

func (r BillingTopupEligibilityResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case BillingTopupEligibilityResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type BillingTopupEligibilityResponseEnvelopeResultInfo struct {
	HasMore    bool                                                  `json:"has_more" api:"required"`
	Page       float64                                               `json:"page" api:"required"`
	PerPage    float64                                               `json:"per_page" api:"required"`
	TotalCount float64                                               `json:"total_count" api:"required"`
	JSON       billingTopupEligibilityResponseEnvelopeResultInfoJSON `json:"-"`
}

// billingTopupEligibilityResponseEnvelopeResultInfoJSON contains the JSON metadata
// for the struct [BillingTopupEligibilityResponseEnvelopeResultInfo]
type billingTopupEligibilityResponseEnvelopeResultInfoJSON struct {
	HasMore     apijson.Field
	Page        apijson.Field
	PerPage     apijson.Field
	TotalCount  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupEligibilityResponseEnvelopeResultInfo) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupEligibilityResponseEnvelopeResultInfoJSON) RawJSON() string {
	return r.raw
}

type BillingTopupGetEligibilityParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type BillingTopupGetEligibilityResponseEnvelope struct {
	Errors     []BillingTopupGetEligibilityResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages   []BillingTopupGetEligibilityResponseEnvelopeMessages `json:"messages" api:"required"`
	Result     BillingTopupGetEligibilityResponse                   `json:"result" api:"required"`
	Success    BillingTopupGetEligibilityResponseEnvelopeSuccess    `json:"success" api:"required"`
	ResultInfo BillingTopupGetEligibilityResponseEnvelopeResultInfo `json:"result_info"`
	JSON       billingTopupGetEligibilityResponseEnvelopeJSON       `json:"-"`
}

// billingTopupGetEligibilityResponseEnvelopeJSON contains the JSON metadata for
// the struct [BillingTopupGetEligibilityResponseEnvelope]
type billingTopupGetEligibilityResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	ResultInfo  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupGetEligibilityResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupGetEligibilityResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type BillingTopupGetEligibilityResponseEnvelopeErrors struct {
	Code    float64                                              `json:"code" api:"required"`
	Message string                                               `json:"message" api:"required"`
	JSON    billingTopupGetEligibilityResponseEnvelopeErrorsJSON `json:"-"`
}

// billingTopupGetEligibilityResponseEnvelopeErrorsJSON contains the JSON metadata
// for the struct [BillingTopupGetEligibilityResponseEnvelopeErrors]
type billingTopupGetEligibilityResponseEnvelopeErrorsJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupGetEligibilityResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupGetEligibilityResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type BillingTopupGetEligibilityResponseEnvelopeMessages struct {
	Code    float64                                                `json:"code" api:"required"`
	Message string                                                 `json:"message" api:"required"`
	JSON    billingTopupGetEligibilityResponseEnvelopeMessagesJSON `json:"-"`
}

// billingTopupGetEligibilityResponseEnvelopeMessagesJSON contains the JSON
// metadata for the struct [BillingTopupGetEligibilityResponseEnvelopeMessages]
type billingTopupGetEligibilityResponseEnvelopeMessagesJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupGetEligibilityResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupGetEligibilityResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type BillingTopupGetEligibilityResponseEnvelopeSuccess bool

const (
	BillingTopupGetEligibilityResponseEnvelopeSuccessTrue BillingTopupGetEligibilityResponseEnvelopeSuccess = true
)

func (r BillingTopupGetEligibilityResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case BillingTopupGetEligibilityResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type BillingTopupGetEligibilityResponseEnvelopeResultInfo struct {
	HasMore    bool                                                     `json:"has_more" api:"required"`
	Page       float64                                                  `json:"page" api:"required"`
	PerPage    float64                                                  `json:"per_page" api:"required"`
	TotalCount float64                                                  `json:"total_count" api:"required"`
	JSON       billingTopupGetEligibilityResponseEnvelopeResultInfoJSON `json:"-"`
}

// billingTopupGetEligibilityResponseEnvelopeResultInfoJSON contains the JSON
// metadata for the struct [BillingTopupGetEligibilityResponseEnvelopeResultInfo]
type billingTopupGetEligibilityResponseEnvelopeResultInfoJSON struct {
	HasMore     apijson.Field
	Page        apijson.Field
	PerPage     apijson.Field
	TotalCount  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupGetEligibilityResponseEnvelopeResultInfo) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupGetEligibilityResponseEnvelopeResultInfoJSON) RawJSON() string {
	return r.raw
}

type BillingTopupLimitsParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type BillingTopupLimitsResponseEnvelope struct {
	Errors     []BillingTopupLimitsResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages   []BillingTopupLimitsResponseEnvelopeMessages `json:"messages" api:"required"`
	Result     BillingTopupLimitsResponse                   `json:"result" api:"required"`
	Success    BillingTopupLimitsResponseEnvelopeSuccess    `json:"success" api:"required"`
	ResultInfo BillingTopupLimitsResponseEnvelopeResultInfo `json:"result_info"`
	JSON       billingTopupLimitsResponseEnvelopeJSON       `json:"-"`
}

// billingTopupLimitsResponseEnvelopeJSON contains the JSON metadata for the struct
// [BillingTopupLimitsResponseEnvelope]
type billingTopupLimitsResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	ResultInfo  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupLimitsResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupLimitsResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type BillingTopupLimitsResponseEnvelopeErrors struct {
	Code    float64                                      `json:"code" api:"required"`
	Message string                                       `json:"message" api:"required"`
	JSON    billingTopupLimitsResponseEnvelopeErrorsJSON `json:"-"`
}

// billingTopupLimitsResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [BillingTopupLimitsResponseEnvelopeErrors]
type billingTopupLimitsResponseEnvelopeErrorsJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupLimitsResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupLimitsResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type BillingTopupLimitsResponseEnvelopeMessages struct {
	Code    float64                                        `json:"code" api:"required"`
	Message string                                         `json:"message" api:"required"`
	JSON    billingTopupLimitsResponseEnvelopeMessagesJSON `json:"-"`
}

// billingTopupLimitsResponseEnvelopeMessagesJSON contains the JSON metadata for
// the struct [BillingTopupLimitsResponseEnvelopeMessages]
type billingTopupLimitsResponseEnvelopeMessagesJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupLimitsResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupLimitsResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type BillingTopupLimitsResponseEnvelopeSuccess bool

const (
	BillingTopupLimitsResponseEnvelopeSuccessTrue BillingTopupLimitsResponseEnvelopeSuccess = true
)

func (r BillingTopupLimitsResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case BillingTopupLimitsResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type BillingTopupLimitsResponseEnvelopeResultInfo struct {
	HasMore    bool                                             `json:"has_more" api:"required"`
	Page       float64                                          `json:"page" api:"required"`
	PerPage    float64                                          `json:"per_page" api:"required"`
	TotalCount float64                                          `json:"total_count" api:"required"`
	JSON       billingTopupLimitsResponseEnvelopeResultInfoJSON `json:"-"`
}

// billingTopupLimitsResponseEnvelopeResultInfoJSON contains the JSON metadata for
// the struct [BillingTopupLimitsResponseEnvelopeResultInfo]
type billingTopupLimitsResponseEnvelopeResultInfoJSON struct {
	HasMore     apijson.Field
	Page        apijson.Field
	PerPage     apijson.Field
	TotalCount  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupLimitsResponseEnvelopeResultInfo) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupLimitsResponseEnvelopeResultInfoJSON) RawJSON() string {
	return r.raw
}

type BillingTopupStatusParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Top-up identifier to check status for.
	PaymentIntentID param.Field[string] `json:"payment_intent_id" api:"required"`
}

func (r BillingTopupStatusParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type BillingTopupStatusResponseEnvelope struct {
	Errors     []BillingTopupStatusResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages   []BillingTopupStatusResponseEnvelopeMessages `json:"messages" api:"required"`
	Result     BillingTopupStatusResponse                   `json:"result" api:"required"`
	Success    BillingTopupStatusResponseEnvelopeSuccess    `json:"success" api:"required"`
	ResultInfo BillingTopupStatusResponseEnvelopeResultInfo `json:"result_info"`
	JSON       billingTopupStatusResponseEnvelopeJSON       `json:"-"`
}

// billingTopupStatusResponseEnvelopeJSON contains the JSON metadata for the struct
// [BillingTopupStatusResponseEnvelope]
type billingTopupStatusResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	ResultInfo  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupStatusResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupStatusResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type BillingTopupStatusResponseEnvelopeErrors struct {
	Code    float64                                      `json:"code" api:"required"`
	Message string                                       `json:"message" api:"required"`
	JSON    billingTopupStatusResponseEnvelopeErrorsJSON `json:"-"`
}

// billingTopupStatusResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [BillingTopupStatusResponseEnvelopeErrors]
type billingTopupStatusResponseEnvelopeErrorsJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupStatusResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupStatusResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type BillingTopupStatusResponseEnvelopeMessages struct {
	Code    float64                                        `json:"code" api:"required"`
	Message string                                         `json:"message" api:"required"`
	JSON    billingTopupStatusResponseEnvelopeMessagesJSON `json:"-"`
}

// billingTopupStatusResponseEnvelopeMessagesJSON contains the JSON metadata for
// the struct [BillingTopupStatusResponseEnvelopeMessages]
type billingTopupStatusResponseEnvelopeMessagesJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupStatusResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupStatusResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type BillingTopupStatusResponseEnvelopeSuccess bool

const (
	BillingTopupStatusResponseEnvelopeSuccessTrue BillingTopupStatusResponseEnvelopeSuccess = true
)

func (r BillingTopupStatusResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case BillingTopupStatusResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type BillingTopupStatusResponseEnvelopeResultInfo struct {
	HasMore    bool                                             `json:"has_more" api:"required"`
	Page       float64                                          `json:"page" api:"required"`
	PerPage    float64                                          `json:"per_page" api:"required"`
	TotalCount float64                                          `json:"total_count" api:"required"`
	JSON       billingTopupStatusResponseEnvelopeResultInfoJSON `json:"-"`
}

// billingTopupStatusResponseEnvelopeResultInfoJSON contains the JSON metadata for
// the struct [BillingTopupStatusResponseEnvelopeResultInfo]
type billingTopupStatusResponseEnvelopeResultInfoJSON struct {
	HasMore     apijson.Field
	Page        apijson.Field
	PerPage     apijson.Field
	TotalCount  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BillingTopupStatusResponseEnvelopeResultInfo) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billingTopupStatusResponseEnvelopeResultInfoJSON) RawJSON() string {
	return r.raw
}
