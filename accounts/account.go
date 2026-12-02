// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package accounts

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
	"github.com/cloudflare/cloudflare-go/v7/packages/pagination"
)

// AccountService contains methods and other services that help with interacting
// with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAccountService] method instead.
type AccountService struct {
	Options              []option.RequestOption
	AccountOrganizations *AccountOrganizationService
	AccountProfile       *AccountProfileService
	Members              *MemberService
	// Deprecated: Use the
	// [github.com/cloudflare/cloudflare-go/v7/iam.PermissionGroupService] instead
	Roles          *RoleService
	Subscriptions  *SubscriptionService
	Tokens         *TokenService
	Logs           *LogService
	Entitlements   *EntitlementService
	SpeedSettings  *SpeedSettingService
	PaymentMethods *PaymentMethodService
	PayInvoice     *PayInvoiceService
	PayBadDebt     *PayBadDebtService
	Receipts       *ReceiptService
	Invoices       *InvoiceService
	ClientSecret   *ClientSecretService
}

// NewAccountService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewAccountService(opts ...option.RequestOption) (r *AccountService) {
	r = &AccountService{}
	r.Options = opts
	r.AccountOrganizations = NewAccountOrganizationService(opts...)
	r.AccountProfile = NewAccountProfileService(opts...)
	r.Members = NewMemberService(opts...)
	r.Roles = NewRoleService(opts...)
	r.Subscriptions = NewSubscriptionService(opts...)
	r.Tokens = NewTokenService(opts...)
	r.Logs = NewLogService(opts...)
	r.Entitlements = NewEntitlementService(opts...)
	r.SpeedSettings = NewSpeedSettingService(opts...)
	r.PaymentMethods = NewPaymentMethodService(opts...)
	r.PayInvoice = NewPayInvoiceService(opts...)
	r.PayBadDebt = NewPayBadDebtService(opts...)
	r.Receipts = NewReceiptService(opts...)
	r.Invoices = NewInvoiceService(opts...)
	r.ClientSecret = NewClientSecretService(opts...)
	return
}

// Create an Account. To create the Account within an Organization, provide
// `unit.id` and omit `standalone`. To create a standalone Free Account, provide
// `standalone: true` and omit `unit`. Providing both fields is invalid. If you
// omit both fields, Cloudflare can determine the destination only when the User is
// an administrator of exactly one Organization. Cloudflare creates the Account in
// that Organization; otherwise, the request returns an error. Account names are
// limited to 65 UTF-8 bytes.
func (r *AccountService) New(ctx context.Context, params AccountNewParams, opts ...option.RequestOption) (res *Account, err error) {
	var env AccountNewResponseEnvelope
	if params.IdempotencyKey.Present {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "accounts"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Update an existing account. Account names are limited to 65 UTF-8 bytes.
func (r *AccountService) Update(ctx context.Context, params AccountUpdateParams, opts ...option.RequestOption) (res *Account, err error) {
	var env AccountUpdateResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// List all accounts you have ownership or verified access to.
func (r *AccountService) List(ctx context.Context, query AccountListParams, opts ...option.RequestOption) (res *pagination.V4PagePaginationArray[Account], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "accounts"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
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

// List all accounts you have ownership or verified access to.
func (r *AccountService) ListAutoPaging(ctx context.Context, query AccountListParams, opts ...option.RequestOption) *pagination.V4PagePaginationArrayAutoPager[Account] {
	return pagination.NewV4PagePaginationArrayAutoPager(r.List(ctx, query, opts...))
}

// Delete a specific account (only available for tenant admins at this time). This
// is a permanent operation that will delete any zones or other resources under the
// account
func (r *AccountService) Delete(ctx context.Context, body AccountDeleteParams, opts ...option.RequestOption) (res *AccountDeleteResponse, err error) {
	var env AccountDeleteResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if body.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s", body.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Get information about a specific account that you are a member of.
func (r *AccountService) Get(ctx context.Context, query AccountGetParams, opts ...option.RequestOption) (res *Account, err error) {
	var env AccountGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s", query.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type Account struct {
	// Identifier
	ID string `json:"id" api:"required"`
	// Account name. When creating or updating an account, the name is limited to 65
	// UTF-8 bytes.
	Name string      `json:"name" api:"required"`
	Type AccountType `json:"type" api:"required"`
	// Timestamp for the creation of the account
	CreatedOn time.Time `json:"created_on" format:"date-time"`
	// Legacy account flags.
	LegacyFlags AccountLegacyFlags `json:"legacy_flags"`
	// Parent container details
	ManagedBy AccountManagedBy `json:"managed_by"`
	// Account settings
	Settings AccountSettings `json:"settings"`
	JSON     accountJSON     `json:"-"`
}

// accountJSON contains the JSON metadata for the struct [Account]
type accountJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	CreatedOn   apijson.Field
	LegacyFlags apijson.Field
	ManagedBy   apijson.Field
	Settings    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *Account) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountJSON) RawJSON() string {
	return r.raw
}

type AccountType string

const (
	AccountTypeStandard   AccountType = "standard"
	AccountTypeEnterprise AccountType = "enterprise"
)

func (r AccountType) IsKnown() bool {
	switch r {
	case AccountTypeStandard, AccountTypeEnterprise:
		return true
	}
	return false
}

// Legacy account flags.
type AccountLegacyFlags struct {
	// Enterprise zone quota for standard and enterprise accounts. Accounts without a
	// quota have a maximum of 0.
	EnterpriseZoneQuota AccountLegacyFlagsEnterpriseZoneQuota `json:"enterprise_zone_quota"`
	JSON                accountLegacyFlagsJSON                `json:"-"`
}

// accountLegacyFlagsJSON contains the JSON metadata for the struct
// [AccountLegacyFlags]
type accountLegacyFlagsJSON struct {
	EnterpriseZoneQuota apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *AccountLegacyFlags) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountLegacyFlagsJSON) RawJSON() string {
	return r.raw
}

// Enterprise zone quota for standard and enterprise accounts. Accounts without a
// quota have a maximum of 0.
type AccountLegacyFlagsEnterpriseZoneQuota struct {
	// Number of additional Enterprise zones available. Returns 0 if the quota is not
	// allocated or is exhausted.
	Available int64 `json:"available"`
	// Current number of Enterprise zones.
	Current int64 `json:"current"`
	// Maximum number of Enterprise zones allowed.
	Maximum int64                                     `json:"maximum"`
	JSON    accountLegacyFlagsEnterpriseZoneQuotaJSON `json:"-"`
}

// accountLegacyFlagsEnterpriseZoneQuotaJSON contains the JSON metadata for the
// struct [AccountLegacyFlagsEnterpriseZoneQuota]
type accountLegacyFlagsEnterpriseZoneQuotaJSON struct {
	Available   apijson.Field
	Current     apijson.Field
	Maximum     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountLegacyFlagsEnterpriseZoneQuota) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountLegacyFlagsEnterpriseZoneQuotaJSON) RawJSON() string {
	return r.raw
}

// Parent container details
type AccountManagedBy struct {
	// ID of the parent Organization, if one exists
	ParentOrgID string `json:"parent_org_id"`
	// Name of the parent Organization, if one exists
	ParentOrgName string `json:"parent_org_name"`
	// ID of the root Organization, if one exists
	RootOrgID string `json:"root_org_id"`
	// Indicates whether the parent Organization hierarchy should be displayed
	ShouldDisplayParentOrgs bool                 `json:"should_display_parent_orgs"`
	JSON                    accountManagedByJSON `json:"-"`
}

// accountManagedByJSON contains the JSON metadata for the struct
// [AccountManagedBy]
type accountManagedByJSON struct {
	ParentOrgID             apijson.Field
	ParentOrgName           apijson.Field
	RootOrgID               apijson.Field
	ShouldDisplayParentOrgs apijson.Field
	raw                     string
	ExtraFields             map[string]apijson.Field
}

func (r *AccountManagedBy) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountManagedByJSON) RawJSON() string {
	return r.raw
}

// Account settings
type AccountSettings struct {
	// Sets an abuse contact email to notify for abuse reports.
	AbuseContactEmail string `json:"abuse_contact_email"`
	// Indicates whether membership in this account requires that Two-Factor
	// Authentication is enabled
	EnforceTwofactor bool                `json:"enforce_twofactor"`
	JSON             accountSettingsJSON `json:"-"`
}

// accountSettingsJSON contains the JSON metadata for the struct [AccountSettings]
type accountSettingsJSON struct {
	AbuseContactEmail apijson.Field
	EnforceTwofactor  apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *AccountSettings) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountSettingsJSON) RawJSON() string {
	return r.raw
}

type AccountParam struct {
	// Identifier
	ID param.Field[string] `json:"id" api:"required"`
	// Account name. When creating or updating an account, the name is limited to 65
	// UTF-8 bytes.
	Name param.Field[string] `json:"name" api:"required"`
	// Parent container details
	ManagedBy param.Field[AccountManagedByParam] `json:"managed_by"`
	// Account settings
	Settings param.Field[AccountSettingsParam] `json:"settings"`
}

func (r AccountParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Legacy account flags.
type AccountLegacyFlagsParam struct {
	// Enterprise zone quota for standard and enterprise accounts. Accounts without a
	// quota have a maximum of 0.
	EnterpriseZoneQuota param.Field[AccountLegacyFlagsEnterpriseZoneQuotaParam] `json:"enterprise_zone_quota"`
}

func (r AccountLegacyFlagsParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Enterprise zone quota for standard and enterprise accounts. Accounts without a
// quota have a maximum of 0.
type AccountLegacyFlagsEnterpriseZoneQuotaParam struct {
	// Number of additional Enterprise zones available. Returns 0 if the quota is not
	// allocated or is exhausted.
	Available param.Field[int64] `json:"available"`
	// Current number of Enterprise zones.
	Current param.Field[int64] `json:"current"`
	// Maximum number of Enterprise zones allowed.
	Maximum param.Field[int64] `json:"maximum"`
}

func (r AccountLegacyFlagsEnterpriseZoneQuotaParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Parent container details
type AccountManagedByParam struct {
}

func (r AccountManagedByParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Account settings
type AccountSettingsParam struct {
	// Sets an abuse contact email to notify for abuse reports.
	AbuseContactEmail param.Field[string] `json:"abuse_contact_email"`
	// Indicates whether membership in this account requires that Two-Factor
	// Authentication is enabled
	EnforceTwofactor param.Field[bool] `json:"enforce_twofactor"`
}

func (r AccountSettingsParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type AccountDeleteResponse struct {
	// Identifier
	ID   string                    `json:"id" api:"required"`
	JSON accountDeleteResponseJSON `json:"-"`
}

// accountDeleteResponseJSON contains the JSON metadata for the struct
// [AccountDeleteResponse]
type accountDeleteResponseJSON struct {
	ID          apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountDeleteResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountDeleteResponseJSON) RawJSON() string {
	return r.raw
}

type AccountNewParams struct {
	// Account name, limited to 65 UTF-8 bytes.
	Name param.Field[string] `json:"name" api:"required"`
	// Set to `true` and omit `unit` to create a standalone Free Account. If provided,
	// this field must be `true`.
	Standalone param.Field[AccountNewParamsStandalone] `json:"standalone"`
	// the type of account being created. For self-serve customers, use standard. for
	// enterprise customers, use enterprise.
	Type param.Field[AccountNewParamsType] `json:"type"`
	// Information related to the tenant unit. Provide its ID and omit `standalone` to
	// create the Account within an Organization. See
	// https://developers.cloudflare.com/tenant/how-to/manage-accounts/.
	Unit           param.Field[AccountNewParamsUnit] `json:"unit"`
	IdempotencyKey param.Field[string]               `header:"Idempotency-Key"`
}

func (r AccountNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Set to `true` and omit `unit` to create a standalone Free Account. If provided,
// this field must be `true`.
type AccountNewParamsStandalone bool

const (
	AccountNewParamsStandaloneTrue AccountNewParamsStandalone = true
)

func (r AccountNewParamsStandalone) IsKnown() bool {
	switch r {
	case AccountNewParamsStandaloneTrue:
		return true
	}
	return false
}

// the type of account being created. For self-serve customers, use standard. for
// enterprise customers, use enterprise.
type AccountNewParamsType string

const (
	AccountNewParamsTypeStandard   AccountNewParamsType = "standard"
	AccountNewParamsTypeEnterprise AccountNewParamsType = "enterprise"
)

func (r AccountNewParamsType) IsKnown() bool {
	switch r {
	case AccountNewParamsTypeStandard, AccountNewParamsTypeEnterprise:
		return true
	}
	return false
}

// Information related to the tenant unit. Provide its ID and omit `standalone` to
// create the Account within an Organization. See
// https://developers.cloudflare.com/tenant/how-to/manage-accounts/.
type AccountNewParamsUnit struct {
	// Tenant unit ID
	ID param.Field[string] `json:"id"`
}

func (r AccountNewParamsUnit) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type AccountNewResponseEnvelope struct {
	Errors   []AccountNewResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []AccountNewResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success AccountNewResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  Account                           `json:"result"`
	JSON    accountNewResponseEnvelopeJSON    `json:"-"`
}

// accountNewResponseEnvelopeJSON contains the JSON metadata for the struct
// [AccountNewResponseEnvelope]
type accountNewResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountNewResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountNewResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type AccountNewResponseEnvelopeErrors struct {
	Code             int64                                  `json:"code" api:"required"`
	Message          string                                 `json:"message" api:"required"`
	DocumentationURL string                                 `json:"documentation_url"`
	Source           AccountNewResponseEnvelopeErrorsSource `json:"source"`
	JSON             accountNewResponseEnvelopeErrorsJSON   `json:"-"`
}

// accountNewResponseEnvelopeErrorsJSON contains the JSON metadata for the struct
// [AccountNewResponseEnvelopeErrors]
type accountNewResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *AccountNewResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountNewResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type AccountNewResponseEnvelopeErrorsSource struct {
	Pointer string                                     `json:"pointer"`
	JSON    accountNewResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// accountNewResponseEnvelopeErrorsSourceJSON contains the JSON metadata for the
// struct [AccountNewResponseEnvelopeErrorsSource]
type accountNewResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountNewResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountNewResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type AccountNewResponseEnvelopeMessages struct {
	Code             int64                                    `json:"code" api:"required"`
	Message          string                                   `json:"message" api:"required"`
	DocumentationURL string                                   `json:"documentation_url"`
	Source           AccountNewResponseEnvelopeMessagesSource `json:"source"`
	JSON             accountNewResponseEnvelopeMessagesJSON   `json:"-"`
}

// accountNewResponseEnvelopeMessagesJSON contains the JSON metadata for the struct
// [AccountNewResponseEnvelopeMessages]
type accountNewResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *AccountNewResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountNewResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type AccountNewResponseEnvelopeMessagesSource struct {
	Pointer string                                       `json:"pointer"`
	JSON    accountNewResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// accountNewResponseEnvelopeMessagesSourceJSON contains the JSON metadata for the
// struct [AccountNewResponseEnvelopeMessagesSource]
type accountNewResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountNewResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountNewResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type AccountNewResponseEnvelopeSuccess bool

const (
	AccountNewResponseEnvelopeSuccessTrue AccountNewResponseEnvelopeSuccess = true
)

func (r AccountNewResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case AccountNewResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type AccountUpdateParams struct {
	// Account identifier tag.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	Account   AccountParam        `json:"account" api:"required"`
}

func (r AccountUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r.Account)
}

type AccountUpdateResponseEnvelope struct {
	Errors   []AccountUpdateResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []AccountUpdateResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success AccountUpdateResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  Account                              `json:"result"`
	JSON    accountUpdateResponseEnvelopeJSON    `json:"-"`
}

// accountUpdateResponseEnvelopeJSON contains the JSON metadata for the struct
// [AccountUpdateResponseEnvelope]
type accountUpdateResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountUpdateResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountUpdateResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type AccountUpdateResponseEnvelopeErrors struct {
	Code             int64                                     `json:"code" api:"required"`
	Message          string                                    `json:"message" api:"required"`
	DocumentationURL string                                    `json:"documentation_url"`
	Source           AccountUpdateResponseEnvelopeErrorsSource `json:"source"`
	JSON             accountUpdateResponseEnvelopeErrorsJSON   `json:"-"`
}

// accountUpdateResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [AccountUpdateResponseEnvelopeErrors]
type accountUpdateResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *AccountUpdateResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountUpdateResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type AccountUpdateResponseEnvelopeErrorsSource struct {
	Pointer string                                        `json:"pointer"`
	JSON    accountUpdateResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// accountUpdateResponseEnvelopeErrorsSourceJSON contains the JSON metadata for the
// struct [AccountUpdateResponseEnvelopeErrorsSource]
type accountUpdateResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountUpdateResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountUpdateResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type AccountUpdateResponseEnvelopeMessages struct {
	Code             int64                                       `json:"code" api:"required"`
	Message          string                                      `json:"message" api:"required"`
	DocumentationURL string                                      `json:"documentation_url"`
	Source           AccountUpdateResponseEnvelopeMessagesSource `json:"source"`
	JSON             accountUpdateResponseEnvelopeMessagesJSON   `json:"-"`
}

// accountUpdateResponseEnvelopeMessagesJSON contains the JSON metadata for the
// struct [AccountUpdateResponseEnvelopeMessages]
type accountUpdateResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *AccountUpdateResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountUpdateResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type AccountUpdateResponseEnvelopeMessagesSource struct {
	Pointer string                                          `json:"pointer"`
	JSON    accountUpdateResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// accountUpdateResponseEnvelopeMessagesSourceJSON contains the JSON metadata for
// the struct [AccountUpdateResponseEnvelopeMessagesSource]
type accountUpdateResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountUpdateResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountUpdateResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type AccountUpdateResponseEnvelopeSuccess bool

const (
	AccountUpdateResponseEnvelopeSuccessTrue AccountUpdateResponseEnvelopeSuccess = true
)

func (r AccountUpdateResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case AccountUpdateResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type AccountListParams struct {
	// Direction to order results.
	Direction param.Field[AccountListParamsDirection] `query:"direction"`
	// Name of the account.
	Name param.Field[string] `query:"name"`
	// Page number of paginated results.
	Page param.Field[float64] `query:"page"`
	// Maximum number of results per page.
	PerPage param.Field[float64] `query:"per_page"`
}

// URLQuery serializes [AccountListParams]'s query parameters as `url.Values`.
func (r AccountListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// Direction to order results.
type AccountListParamsDirection string

const (
	AccountListParamsDirectionAsc  AccountListParamsDirection = "asc"
	AccountListParamsDirectionDesc AccountListParamsDirection = "desc"
)

func (r AccountListParamsDirection) IsKnown() bool {
	switch r {
	case AccountListParamsDirectionAsc, AccountListParamsDirectionDesc:
		return true
	}
	return false
}

type AccountDeleteParams struct {
	// The account ID of the account to be deleted
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type AccountDeleteResponseEnvelope struct {
	Errors   []AccountDeleteResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []AccountDeleteResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success AccountDeleteResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  AccountDeleteResponse                `json:"result" api:"nullable"`
	JSON    accountDeleteResponseEnvelopeJSON    `json:"-"`
}

// accountDeleteResponseEnvelopeJSON contains the JSON metadata for the struct
// [AccountDeleteResponseEnvelope]
type accountDeleteResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountDeleteResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountDeleteResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type AccountDeleteResponseEnvelopeErrors struct {
	Code             int64                                     `json:"code" api:"required"`
	Message          string                                    `json:"message" api:"required"`
	DocumentationURL string                                    `json:"documentation_url"`
	Source           AccountDeleteResponseEnvelopeErrorsSource `json:"source"`
	JSON             accountDeleteResponseEnvelopeErrorsJSON   `json:"-"`
}

// accountDeleteResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [AccountDeleteResponseEnvelopeErrors]
type accountDeleteResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *AccountDeleteResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountDeleteResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type AccountDeleteResponseEnvelopeErrorsSource struct {
	Pointer string                                        `json:"pointer"`
	JSON    accountDeleteResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// accountDeleteResponseEnvelopeErrorsSourceJSON contains the JSON metadata for the
// struct [AccountDeleteResponseEnvelopeErrorsSource]
type accountDeleteResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountDeleteResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountDeleteResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type AccountDeleteResponseEnvelopeMessages struct {
	Code             int64                                       `json:"code" api:"required"`
	Message          string                                      `json:"message" api:"required"`
	DocumentationURL string                                      `json:"documentation_url"`
	Source           AccountDeleteResponseEnvelopeMessagesSource `json:"source"`
	JSON             accountDeleteResponseEnvelopeMessagesJSON   `json:"-"`
}

// accountDeleteResponseEnvelopeMessagesJSON contains the JSON metadata for the
// struct [AccountDeleteResponseEnvelopeMessages]
type accountDeleteResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *AccountDeleteResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountDeleteResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type AccountDeleteResponseEnvelopeMessagesSource struct {
	Pointer string                                          `json:"pointer"`
	JSON    accountDeleteResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// accountDeleteResponseEnvelopeMessagesSourceJSON contains the JSON metadata for
// the struct [AccountDeleteResponseEnvelopeMessagesSource]
type accountDeleteResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountDeleteResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountDeleteResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type AccountDeleteResponseEnvelopeSuccess bool

const (
	AccountDeleteResponseEnvelopeSuccessTrue AccountDeleteResponseEnvelopeSuccess = true
)

func (r AccountDeleteResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case AccountDeleteResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type AccountGetParams struct {
	// Account identifier tag.
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type AccountGetResponseEnvelope struct {
	Errors   []AccountGetResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []AccountGetResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success AccountGetResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  Account                           `json:"result"`
	JSON    accountGetResponseEnvelopeJSON    `json:"-"`
}

// accountGetResponseEnvelopeJSON contains the JSON metadata for the struct
// [AccountGetResponseEnvelope]
type accountGetResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type AccountGetResponseEnvelopeErrors struct {
	Code             int64                                  `json:"code" api:"required"`
	Message          string                                 `json:"message" api:"required"`
	DocumentationURL string                                 `json:"documentation_url"`
	Source           AccountGetResponseEnvelopeErrorsSource `json:"source"`
	JSON             accountGetResponseEnvelopeErrorsJSON   `json:"-"`
}

// accountGetResponseEnvelopeErrorsJSON contains the JSON metadata for the struct
// [AccountGetResponseEnvelopeErrors]
type accountGetResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *AccountGetResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountGetResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type AccountGetResponseEnvelopeErrorsSource struct {
	Pointer string                                     `json:"pointer"`
	JSON    accountGetResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// accountGetResponseEnvelopeErrorsSourceJSON contains the JSON metadata for the
// struct [AccountGetResponseEnvelopeErrorsSource]
type accountGetResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountGetResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountGetResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type AccountGetResponseEnvelopeMessages struct {
	Code             int64                                    `json:"code" api:"required"`
	Message          string                                   `json:"message" api:"required"`
	DocumentationURL string                                   `json:"documentation_url"`
	Source           AccountGetResponseEnvelopeMessagesSource `json:"source"`
	JSON             accountGetResponseEnvelopeMessagesJSON   `json:"-"`
}

// accountGetResponseEnvelopeMessagesJSON contains the JSON metadata for the struct
// [AccountGetResponseEnvelopeMessages]
type accountGetResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *AccountGetResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountGetResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type AccountGetResponseEnvelopeMessagesSource struct {
	Pointer string                                       `json:"pointer"`
	JSON    accountGetResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// accountGetResponseEnvelopeMessagesSourceJSON contains the JSON metadata for the
// struct [AccountGetResponseEnvelopeMessagesSource]
type accountGetResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountGetResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountGetResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type AccountGetResponseEnvelopeSuccess bool

const (
	AccountGetResponseEnvelopeSuccessTrue AccountGetResponseEnvelopeSuccess = true
)

func (r AccountGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case AccountGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
