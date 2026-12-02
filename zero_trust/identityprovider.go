// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"time"

	"github.com/cloudflare/cloudflare-go/v7/internal/apijson"
	"github.com/cloudflare/cloudflare-go/v7/internal/apiquery"
	"github.com/cloudflare/cloudflare-go/v7/internal/param"
	"github.com/cloudflare/cloudflare-go/v7/internal/requestconfig"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/cloudflare/cloudflare-go/v7/packages/pagination"
	"github.com/tidwall/gjson"
)

// IdentityProviderService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIdentityProviderService] method instead.
type IdentityProviderService struct {
	Options         []option.RequestOption
	SCIM            *IdentityProviderSCIMService
	SAMLCertificate *IdentityProviderSAMLCertificateService
}

// NewIdentityProviderService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewIdentityProviderService(opts ...option.RequestOption) (r *IdentityProviderService) {
	r = &IdentityProviderService{}
	r.Options = opts
	r.SCIM = NewIdentityProviderSCIMService(opts...)
	r.SAMLCertificate = NewIdentityProviderSAMLCertificateService(opts...)
	return
}

// Adds a new identity provider to Access.
func (r *IdentityProviderService) New(ctx context.Context, params IdentityProviderNewParams, opts ...option.RequestOption) (res *IdentityProvider, err error) {
	var env IdentityProviderNewResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	var accountOrZone string
	var accountOrZoneID param.Field[string]
	if params.AccountID.Value != "" && params.ZoneID.Value != "" {
		err = errors.New("account ID and zone ID are mutually exclusive")
		return
	}
	if params.AccountID.Value == "" && params.ZoneID.Value == "" {
		err = errors.New("either account ID or zone ID must be provided")
		return
	}
	if params.AccountID.Value != "" {
		accountOrZone = "accounts"
		accountOrZoneID = params.AccountID
	}
	if params.ZoneID.Value != "" {
		accountOrZone = "zones"
		accountOrZoneID = params.ZoneID
	}
	path := fmt.Sprintf("%s/%s/access/identity_providers", accountOrZone, accountOrZoneID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Updates a configured identity provider.
func (r *IdentityProviderService) Update(ctx context.Context, identityProviderID string, params IdentityProviderUpdateParams, opts ...option.RequestOption) (res *IdentityProvider, err error) {
	var env IdentityProviderUpdateResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	var accountOrZone string
	var accountOrZoneID param.Field[string]
	if params.AccountID.Value != "" && params.ZoneID.Value != "" {
		err = errors.New("account ID and zone ID are mutually exclusive")
		return
	}
	if params.AccountID.Value == "" && params.ZoneID.Value == "" {
		err = errors.New("either account ID or zone ID must be provided")
		return
	}
	if params.AccountID.Value != "" {
		accountOrZone = "accounts"
		accountOrZoneID = params.AccountID
	}
	if params.ZoneID.Value != "" {
		accountOrZone = "zones"
		accountOrZoneID = params.ZoneID
	}
	if identityProviderID == "" {
		err = errors.New("missing required identity_provider_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("%s/%s/access/identity_providers/%s", accountOrZone, accountOrZoneID, identityProviderID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Lists all configured identity providers.
func (r *IdentityProviderService) List(ctx context.Context, params IdentityProviderListParams, opts ...option.RequestOption) (res *pagination.V4PagePaginationArray[IdentityProviderListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	var accountOrZone string
	var accountOrZoneID param.Field[string]
	if params.AccountID.Value != "" && params.ZoneID.Value != "" {
		err = errors.New("account ID and zone ID are mutually exclusive")
		return
	}
	if params.AccountID.Value == "" && params.ZoneID.Value == "" {
		err = errors.New("either account ID or zone ID must be provided")
		return
	}
	if params.AccountID.Value != "" {
		accountOrZone = "accounts"
		accountOrZoneID = params.AccountID
	}
	if params.ZoneID.Value != "" {
		accountOrZone = "zones"
		accountOrZoneID = params.ZoneID
	}
	path := fmt.Sprintf("%s/%s/access/identity_providers", accountOrZone, accountOrZoneID)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, params, &res, opts...)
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

// Lists all configured identity providers.
func (r *IdentityProviderService) ListAutoPaging(ctx context.Context, params IdentityProviderListParams, opts ...option.RequestOption) *pagination.V4PagePaginationArrayAutoPager[IdentityProviderListResponse] {
	return pagination.NewV4PagePaginationArrayAutoPager(r.List(ctx, params, opts...))
}

// Deletes an identity provider from Access.
func (r *IdentityProviderService) Delete(ctx context.Context, identityProviderID string, body IdentityProviderDeleteParams, opts ...option.RequestOption) (res *IdentityProviderDeleteResponse, err error) {
	var env IdentityProviderDeleteResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	var accountOrZone string
	var accountOrZoneID param.Field[string]
	if body.AccountID.Value != "" && body.ZoneID.Value != "" {
		err = errors.New("account ID and zone ID are mutually exclusive")
		return
	}
	if body.AccountID.Value == "" && body.ZoneID.Value == "" {
		err = errors.New("either account ID or zone ID must be provided")
		return
	}
	if body.AccountID.Value != "" {
		accountOrZone = "accounts"
		accountOrZoneID = body.AccountID
	}
	if body.ZoneID.Value != "" {
		accountOrZone = "zones"
		accountOrZoneID = body.ZoneID
	}
	if identityProviderID == "" {
		err = errors.New("missing required identity_provider_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("%s/%s/access/identity_providers/%s", accountOrZone, accountOrZoneID, identityProviderID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Fetches a configured identity provider.
func (r *IdentityProviderService) Get(ctx context.Context, identityProviderID string, query IdentityProviderGetParams, opts ...option.RequestOption) (res *IdentityProvider, err error) {
	var env IdentityProviderGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	var accountOrZone string
	var accountOrZoneID param.Field[string]
	if query.AccountID.Value != "" && query.ZoneID.Value != "" {
		err = errors.New("account ID and zone ID are mutually exclusive")
		return
	}
	if query.AccountID.Value == "" && query.ZoneID.Value == "" {
		err = errors.New("either account ID or zone ID must be provided")
		return
	}
	if query.AccountID.Value != "" {
		accountOrZone = "accounts"
		accountOrZoneID = query.AccountID
	}
	if query.ZoneID.Value != "" {
		accountOrZone = "zones"
		accountOrZoneID = query.ZoneID
	}
	if identityProviderID == "" {
		err = errors.New("missing required identity_provider_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("%s/%s/access/identity_providers/%s", accountOrZone, accountOrZoneID, identityProviderID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type AzureAD struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config AzureADConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet AzureADSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig `json:"scim_config"`
	JSON       azureADJSON                `json:"-"`
}

// azureADJSON contains the JSON metadata for the struct [AzureAD]
type azureADJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *AzureAD) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r azureADJSON) RawJSON() string {
	return r.raw
}

func (r AzureAD) implementsIdentityProvider() {}

func (r AzureAD) implementsIdentityProviderListResponse() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type AzureADConfig struct {
	// Custom claims
	Claims []string `json:"claims"`
	// Your OAuth Client ID
	ClientID string `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret string `json:"client_secret"`
	// Should Cloudflare try to load authentication contexts from your account
	ConditionalAccessEnabled bool `json:"conditional_access_enabled"`
	// Your Azure directory uuid
	DirectoryID string `json:"directory_id"`
	// The claim name for email in the id_token response.
	EmailClaimName string `json:"email_claim_name"`
	// Indicates the type of user interaction that is required. prompt=login forces the
	// user to enter their credentials on that request, negating single-sign on.
	// prompt=none is the opposite. It ensures that the user isn't presented with any
	// interactive prompt. If the request can't be completed silently by using
	// single-sign on, the Microsoft identity platform returns an interaction_required
	// error. prompt=select_account interrupts single sign-on providing account
	// selection experience listing all the accounts either in session or any
	// remembered account or an option to choose to use a different account altogether.
	Prompt AzureADConfigPrompt `json:"prompt"`
	// Should Cloudflare try to load groups from your account
	SupportGroups bool              `json:"support_groups"`
	JSON          azureADConfigJSON `json:"-"`
}

// azureADConfigJSON contains the JSON metadata for the struct [AzureADConfig]
type azureADConfigJSON struct {
	Claims                   apijson.Field
	ClientID                 apijson.Field
	ClientSecret             apijson.Field
	ConditionalAccessEnabled apijson.Field
	DirectoryID              apijson.Field
	EmailClaimName           apijson.Field
	Prompt                   apijson.Field
	SupportGroups            apijson.Field
	raw                      string
	ExtraFields              map[string]apijson.Field
}

func (r *AzureADConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r azureADConfigJSON) RawJSON() string {
	return r.raw
}

// Indicates the type of user interaction that is required. prompt=login forces the
// user to enter their credentials on that request, negating single-sign on.
// prompt=none is the opposite. It ensures that the user isn't presented with any
// interactive prompt. If the request can't be completed silently by using
// single-sign on, the Microsoft identity platform returns an interaction_required
// error. prompt=select_account interrupts single sign-on providing account
// selection experience listing all the accounts either in session or any
// remembered account or an option to choose to use a different account altogether.
type AzureADConfigPrompt string

const (
	AzureADConfigPromptLogin         AzureADConfigPrompt = "login"
	AzureADConfigPromptSelectAccount AzureADConfigPrompt = "select_account"
	AzureADConfigPromptNone          AzureADConfigPrompt = "none"
)

func (r AzureADConfigPrompt) IsKnown() bool {
	switch r {
	case AzureADConfigPromptLogin, AzureADConfigPromptSelectAccount, AzureADConfigPromptNone:
		return true
	}
	return false
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type AzureADSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate AzureADSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                   `json:"previous_certificate" api:"nullable"`
	JSON                azureAdsamlCertificateSetJSON `json:"-"`
}

// azureAdsamlCertificateSetJSON contains the JSON metadata for the struct
// [AzureADSAMLCertificateSet]
type azureAdsamlCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *AzureADSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r azureAdsamlCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type AzureADSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                          `json:"uid" api:"required" format:"uuid"`
	JSON azureAdsamlCertificateSetCurrentCertificateJSON `json:"-"`
}

// azureAdsamlCertificateSetCurrentCertificateJSON contains the JSON metadata for
// the struct [AzureADSAMLCertificateSetCurrentCertificate]
type azureAdsamlCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *AzureADSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r azureAdsamlCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type AzureADParam struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config param.Field[AzureADConfigParam] `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name param.Field[string] `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type param.Field[IdentityProviderType] `json:"type" api:"required"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID param.Field[string] `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig param.Field[IdentityProviderSCIMConfigParam] `json:"scim_config"`
}

func (r AzureADParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r AzureADParam) implementsIdentityProviderUnionParam() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type AzureADConfigParam struct {
	// Custom claims
	Claims param.Field[[]string] `json:"claims"`
	// Your OAuth Client ID
	ClientID param.Field[string] `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret param.Field[string] `json:"client_secret"`
	// Should Cloudflare try to load authentication contexts from your account
	ConditionalAccessEnabled param.Field[bool] `json:"conditional_access_enabled"`
	// Your Azure directory uuid
	DirectoryID param.Field[string] `json:"directory_id"`
	// The claim name for email in the id_token response.
	EmailClaimName param.Field[string] `json:"email_claim_name"`
	// Indicates the type of user interaction that is required. prompt=login forces the
	// user to enter their credentials on that request, negating single-sign on.
	// prompt=none is the opposite. It ensures that the user isn't presented with any
	// interactive prompt. If the request can't be completed silently by using
	// single-sign on, the Microsoft identity platform returns an interaction_required
	// error. prompt=select_account interrupts single sign-on providing account
	// selection experience listing all the accounts either in session or any
	// remembered account or an option to choose to use a different account altogether.
	Prompt param.Field[AzureADConfigPrompt] `json:"prompt"`
	// Should Cloudflare try to load groups from your account
	SupportGroups param.Field[bool] `json:"support_groups"`
}

func (r AzureADConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type AzureADSAMLCertificateSetParam struct {
	// Unique identifier for the certificate set
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate param.Field[AzureADSAMLCertificateSetCurrentCertificateParam] `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate param.Field[interface{}] `json:"previous_certificate"`
}

func (r AzureADSAMLCertificateSetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The currently active certificate used for encrypting SAML assertions
type AzureADSAMLCertificateSetCurrentCertificateParam struct {
	// Indicates whether this is the currently active certificate
	IsCurrent param.Field[bool] `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter param.Field[time.Time] `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate param.Field[string] `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
}

func (r AzureADSAMLCertificateSetCurrentCertificateParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type GenericOAuthConfig struct {
	// Your OAuth Client ID
	ClientID string `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret string                 `json:"client_secret"`
	JSON         genericOAuthConfigJSON `json:"-"`
}

// genericOAuthConfigJSON contains the JSON metadata for the struct
// [GenericOAuthConfig]
type genericOAuthConfigJSON struct {
	ClientID     apijson.Field
	ClientSecret apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *GenericOAuthConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r genericOAuthConfigJSON) RawJSON() string {
	return r.raw
}

type GenericOAuthConfigParam struct {
	// Your OAuth Client ID
	ClientID param.Field[string] `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret param.Field[string] `json:"client_secret"`
}

func (r GenericOAuthConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type IdentityProvider struct {
	// This field can have the runtime type of [AzureADConfig],
	// [IdentityProviderAccessCentrifyConfig], [GenericOAuthConfig],
	// [IdentityProviderAccessGoogleConfig], [IdentityProviderAccessGoogleAppsConfig],
	// [IdentityProviderAccessOIDCConfig], [IdentityProviderAccessDuoConfig],
	// [IdentityProviderAccessOktaConfig], [IdentityProviderAccessOneloginConfig],
	// [IdentityProviderAccessPingoneConfig], [IdentityProviderAccessSAMLConfig],
	// [IdentityProviderAccessOnetimepinConfig],
	// [IdentityProviderAccessCloudflareConfig],
	// [IdentityProviderAccessPasskeysConfig].
	Config interface{} `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// This field can have the runtime type of [AzureADSAMLCertificateSet],
	// [IdentityProviderAccessCentrifySAMLCertificateSet],
	// [IdentityProviderAccessFacebookSAMLCertificateSet],
	// [IdentityProviderAccessGitHubSAMLCertificateSet],
	// [IdentityProviderAccessGoogleSAMLCertificateSet],
	// [IdentityProviderAccessGoogleAppsSAMLCertificateSet],
	// [IdentityProviderAccessLinkedinSAMLCertificateSet],
	// [IdentityProviderAccessOIDCSAMLCertificateSet],
	// [IdentityProviderAccessDuoSAMLCertificateSet],
	// [IdentityProviderAccessOktaSAMLCertificateSet],
	// [IdentityProviderAccessOneloginSAMLCertificateSet],
	// [IdentityProviderAccessPingoneSAMLCertificateSet],
	// [IdentityProviderAccessSAMLSAMLCertificateSet],
	// [IdentityProviderAccessYandexSAMLCertificateSet],
	// [IdentityProviderAccessOnetimepinSAMLCertificateSet],
	// [IdentityProviderAccessCloudflareSAMLCertificateSet],
	// [IdentityProviderAccessPasskeysSAMLCertificateSet].
	SAMLCertificateSet interface{} `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig `json:"scim_config"`
	JSON       identityProviderJSON       `json:"-"`
	union      IdentityProviderUnion
}

// identityProviderJSON contains the JSON metadata for the struct
// [IdentityProvider]
type identityProviderJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r identityProviderJSON) RawJSON() string {
	return r.raw
}

func (r *IdentityProvider) UnmarshalJSON(data []byte) (err error) {
	*r = IdentityProvider{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [IdentityProviderUnion] interface which you can cast to the
// specific types for more type safety.
//
// Possible runtime types of the union are [AzureAD],
// [IdentityProviderAccessCentrify], [IdentityProviderAccessFacebook],
// [IdentityProviderAccessGitHub], [IdentityProviderAccessGoogle],
// [IdentityProviderAccessGoogleApps], [IdentityProviderAccessLinkedin],
// [IdentityProviderAccessOIDC], [IdentityProviderAccessDuo],
// [IdentityProviderAccessOkta], [IdentityProviderAccessOnelogin],
// [IdentityProviderAccessPingone], [IdentityProviderAccessSAML],
// [IdentityProviderAccessYandex], [IdentityProviderAccessOnetimepin],
// [IdentityProviderAccessCloudflare], [IdentityProviderAccessPasskeys].
func (r IdentityProvider) AsUnion() IdentityProviderUnion {
	return r.union
}

// Union satisfied by [AzureAD], [IdentityProviderAccessCentrify],
// [IdentityProviderAccessFacebook], [IdentityProviderAccessGitHub],
// [IdentityProviderAccessGoogle], [IdentityProviderAccessGoogleApps],
// [IdentityProviderAccessLinkedin], [IdentityProviderAccessOIDC],
// [IdentityProviderAccessDuo], [IdentityProviderAccessOkta],
// [IdentityProviderAccessOnelogin], [IdentityProviderAccessPingone],
// [IdentityProviderAccessSAML], [IdentityProviderAccessYandex],
// [IdentityProviderAccessOnetimepin], [IdentityProviderAccessCloudflare] or
// [IdentityProviderAccessPasskeys].
type IdentityProviderUnion interface {
	implementsIdentityProvider()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*IdentityProviderUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(AzureAD{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderAccessCentrify{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderAccessFacebook{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderAccessGitHub{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderAccessGoogle{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderAccessGoogleApps{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderAccessLinkedin{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderAccessOIDC{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderAccessDuo{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderAccessOkta{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderAccessOnelogin{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderAccessPingone{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderAccessSAML{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderAccessYandex{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderAccessOnetimepin{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderAccessCloudflare{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderAccessPasskeys{}),
		},
	)
}

type IdentityProviderAccessCentrify struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderAccessCentrifyConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderAccessCentrifySAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig         `json:"scim_config"`
	JSON       identityProviderAccessCentrifyJSON `json:"-"`
}

// identityProviderAccessCentrifyJSON contains the JSON metadata for the struct
// [IdentityProviderAccessCentrify]
type identityProviderAccessCentrifyJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderAccessCentrify) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessCentrifyJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderAccessCentrify) implementsIdentityProvider() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessCentrifyConfig struct {
	// Your centrify account url
	CentrifyAccount string `json:"centrify_account"`
	// Your centrify app id
	CentrifyAppID string `json:"centrify_app_id"`
	// Custom claims
	Claims []string `json:"claims"`
	// Your OAuth Client ID
	ClientID string `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret string `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName string                                   `json:"email_claim_name"`
	JSON           identityProviderAccessCentrifyConfigJSON `json:"-"`
}

// identityProviderAccessCentrifyConfigJSON contains the JSON metadata for the
// struct [IdentityProviderAccessCentrifyConfig]
type identityProviderAccessCentrifyConfigJSON struct {
	CentrifyAccount apijson.Field
	CentrifyAppID   apijson.Field
	Claims          apijson.Field
	ClientID        apijson.Field
	ClientSecret    apijson.Field
	EmailClaimName  apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *IdentityProviderAccessCentrifyConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessCentrifyConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessCentrifySAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderAccessCentrifySAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                          `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderAccessCentrifySAMLCertificateSetJSON `json:"-"`
}

// identityProviderAccessCentrifySAMLCertificateSetJSON contains the JSON metadata
// for the struct [IdentityProviderAccessCentrifySAMLCertificateSet]
type identityProviderAccessCentrifySAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderAccessCentrifySAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessCentrifySAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessCentrifySAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                 `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderAccessCentrifySAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderAccessCentrifySAMLCertificateSetCurrentCertificateJSON contains
// the JSON metadata for the struct
// [IdentityProviderAccessCentrifySAMLCertificateSetCurrentCertificate]
type identityProviderAccessCentrifySAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderAccessCentrifySAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessCentrifySAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderAccessFacebook struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config GenericOAuthConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderAccessFacebookSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig         `json:"scim_config"`
	JSON       identityProviderAccessFacebookJSON `json:"-"`
}

// identityProviderAccessFacebookJSON contains the JSON metadata for the struct
// [IdentityProviderAccessFacebook]
type identityProviderAccessFacebookJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderAccessFacebook) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessFacebookJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderAccessFacebook) implementsIdentityProvider() {}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessFacebookSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderAccessFacebookSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                          `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderAccessFacebookSAMLCertificateSetJSON `json:"-"`
}

// identityProviderAccessFacebookSAMLCertificateSetJSON contains the JSON metadata
// for the struct [IdentityProviderAccessFacebookSAMLCertificateSet]
type identityProviderAccessFacebookSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderAccessFacebookSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessFacebookSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessFacebookSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                 `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderAccessFacebookSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderAccessFacebookSAMLCertificateSetCurrentCertificateJSON contains
// the JSON metadata for the struct
// [IdentityProviderAccessFacebookSAMLCertificateSetCurrentCertificate]
type identityProviderAccessFacebookSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderAccessFacebookSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessFacebookSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderAccessGitHub struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config GenericOAuthConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderAccessGitHubSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig       `json:"scim_config"`
	JSON       identityProviderAccessGitHubJSON `json:"-"`
}

// identityProviderAccessGitHubJSON contains the JSON metadata for the struct
// [IdentityProviderAccessGitHub]
type identityProviderAccessGitHubJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderAccessGitHub) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessGitHubJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderAccessGitHub) implementsIdentityProvider() {}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessGitHubSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderAccessGitHubSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                        `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderAccessGitHubSAMLCertificateSetJSON `json:"-"`
}

// identityProviderAccessGitHubSAMLCertificateSetJSON contains the JSON metadata
// for the struct [IdentityProviderAccessGitHubSAMLCertificateSet]
type identityProviderAccessGitHubSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderAccessGitHubSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessGitHubSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessGitHubSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                               `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderAccessGitHubSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderAccessGitHubSAMLCertificateSetCurrentCertificateJSON contains
// the JSON metadata for the struct
// [IdentityProviderAccessGitHubSAMLCertificateSetCurrentCertificate]
type identityProviderAccessGitHubSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderAccessGitHubSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessGitHubSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderAccessGoogle struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderAccessGoogleConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderAccessGoogleSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig       `json:"scim_config"`
	JSON       identityProviderAccessGoogleJSON `json:"-"`
}

// identityProviderAccessGoogleJSON contains the JSON metadata for the struct
// [IdentityProviderAccessGoogle]
type identityProviderAccessGoogleJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderAccessGoogle) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessGoogleJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderAccessGoogle) implementsIdentityProvider() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessGoogleConfig struct {
	// Custom claims
	Claims []string `json:"claims"`
	// Your OAuth Client ID
	ClientID string `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret string `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName string                                 `json:"email_claim_name"`
	JSON           identityProviderAccessGoogleConfigJSON `json:"-"`
}

// identityProviderAccessGoogleConfigJSON contains the JSON metadata for the struct
// [IdentityProviderAccessGoogleConfig]
type identityProviderAccessGoogleConfigJSON struct {
	Claims         apijson.Field
	ClientID       apijson.Field
	ClientSecret   apijson.Field
	EmailClaimName apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *IdentityProviderAccessGoogleConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessGoogleConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessGoogleSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderAccessGoogleSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                        `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderAccessGoogleSAMLCertificateSetJSON `json:"-"`
}

// identityProviderAccessGoogleSAMLCertificateSetJSON contains the JSON metadata
// for the struct [IdentityProviderAccessGoogleSAMLCertificateSet]
type identityProviderAccessGoogleSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderAccessGoogleSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessGoogleSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessGoogleSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                               `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderAccessGoogleSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderAccessGoogleSAMLCertificateSetCurrentCertificateJSON contains
// the JSON metadata for the struct
// [IdentityProviderAccessGoogleSAMLCertificateSetCurrentCertificate]
type identityProviderAccessGoogleSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderAccessGoogleSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessGoogleSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderAccessGoogleApps struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderAccessGoogleAppsConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderAccessGoogleAppsSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig           `json:"scim_config"`
	JSON       identityProviderAccessGoogleAppsJSON `json:"-"`
}

// identityProviderAccessGoogleAppsJSON contains the JSON metadata for the struct
// [IdentityProviderAccessGoogleApps]
type identityProviderAccessGoogleAppsJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderAccessGoogleApps) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessGoogleAppsJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderAccessGoogleApps) implementsIdentityProvider() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessGoogleAppsConfig struct {
	// Your companies TLD
	AppsDomain string `json:"apps_domain"`
	// Custom claims
	Claims []string `json:"claims"`
	// Your OAuth Client ID
	ClientID string `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret string `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName string `json:"email_claim_name"`
	// Configures the prompt behavior for Google authentication.
	Prompt IdentityProviderAccessGoogleAppsConfigPrompt `json:"prompt"`
	// Whether to use a previously authenticated Access email as a Google login hint
	// when exactly one email matches the Workspace domain.
	UseLoginHint bool                                       `json:"use_login_hint"`
	JSON         identityProviderAccessGoogleAppsConfigJSON `json:"-"`
}

// identityProviderAccessGoogleAppsConfigJSON contains the JSON metadata for the
// struct [IdentityProviderAccessGoogleAppsConfig]
type identityProviderAccessGoogleAppsConfigJSON struct {
	AppsDomain     apijson.Field
	Claims         apijson.Field
	ClientID       apijson.Field
	ClientSecret   apijson.Field
	EmailClaimName apijson.Field
	Prompt         apijson.Field
	UseLoginHint   apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *IdentityProviderAccessGoogleAppsConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessGoogleAppsConfigJSON) RawJSON() string {
	return r.raw
}

// Configures the prompt behavior for Google authentication.
type IdentityProviderAccessGoogleAppsConfigPrompt string

const (
	IdentityProviderAccessGoogleAppsConfigPromptNone          IdentityProviderAccessGoogleAppsConfigPrompt = "none"
	IdentityProviderAccessGoogleAppsConfigPromptConsent       IdentityProviderAccessGoogleAppsConfigPrompt = "consent"
	IdentityProviderAccessGoogleAppsConfigPromptSelectAccount IdentityProviderAccessGoogleAppsConfigPrompt = "select_account"
)

func (r IdentityProviderAccessGoogleAppsConfigPrompt) IsKnown() bool {
	switch r {
	case IdentityProviderAccessGoogleAppsConfigPromptNone, IdentityProviderAccessGoogleAppsConfigPromptConsent, IdentityProviderAccessGoogleAppsConfigPromptSelectAccount:
		return true
	}
	return false
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessGoogleAppsSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderAccessGoogleAppsSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                            `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderAccessGoogleAppsSAMLCertificateSetJSON `json:"-"`
}

// identityProviderAccessGoogleAppsSAMLCertificateSetJSON contains the JSON
// metadata for the struct [IdentityProviderAccessGoogleAppsSAMLCertificateSet]
type identityProviderAccessGoogleAppsSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderAccessGoogleAppsSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessGoogleAppsSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessGoogleAppsSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                   `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderAccessGoogleAppsSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderAccessGoogleAppsSAMLCertificateSetCurrentCertificateJSON
// contains the JSON metadata for the struct
// [IdentityProviderAccessGoogleAppsSAMLCertificateSetCurrentCertificate]
type identityProviderAccessGoogleAppsSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderAccessGoogleAppsSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessGoogleAppsSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderAccessLinkedin struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config GenericOAuthConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderAccessLinkedinSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig         `json:"scim_config"`
	JSON       identityProviderAccessLinkedinJSON `json:"-"`
}

// identityProviderAccessLinkedinJSON contains the JSON metadata for the struct
// [IdentityProviderAccessLinkedin]
type identityProviderAccessLinkedinJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderAccessLinkedin) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessLinkedinJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderAccessLinkedin) implementsIdentityProvider() {}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessLinkedinSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderAccessLinkedinSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                          `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderAccessLinkedinSAMLCertificateSetJSON `json:"-"`
}

// identityProviderAccessLinkedinSAMLCertificateSetJSON contains the JSON metadata
// for the struct [IdentityProviderAccessLinkedinSAMLCertificateSet]
type identityProviderAccessLinkedinSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderAccessLinkedinSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessLinkedinSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessLinkedinSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                 `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderAccessLinkedinSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderAccessLinkedinSAMLCertificateSetCurrentCertificateJSON contains
// the JSON metadata for the struct
// [IdentityProviderAccessLinkedinSAMLCertificateSetCurrentCertificate]
type identityProviderAccessLinkedinSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderAccessLinkedinSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessLinkedinSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderAccessOIDC struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderAccessOIDCConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderAccessOIDCSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig     `json:"scim_config"`
	JSON       identityProviderAccessOIDCJSON `json:"-"`
}

// identityProviderAccessOIDCJSON contains the JSON metadata for the struct
// [IdentityProviderAccessOIDC]
type identityProviderAccessOIDCJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderAccessOIDC) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessOIDCJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderAccessOIDC) implementsIdentityProvider() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessOIDCConfig struct {
	// The authorization_endpoint URL of your IdP
	AuthURL string `json:"auth_url"`
	// The jwks_uri endpoint of your IdP to allow the IdP keys to sign the tokens
	CERTsURL string `json:"certs_url"`
	// Custom claims
	Claims []string `json:"claims"`
	// Your OAuth Client ID
	ClientID string `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret string `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName string `json:"email_claim_name"`
	// Enable Proof Key for Code Exchange (PKCE)
	PKCEEnabled bool `json:"pkce_enabled"`
	// OAuth scopes
	Scopes []string `json:"scopes"`
	// The token_endpoint URL of your IdP. Updates that change its origin (scheme,
	// host, or port) require client_secret in the request. Path-only changes do not
	// require client_secret.
	TokenURL string                               `json:"token_url"`
	JSON     identityProviderAccessOIDCConfigJSON `json:"-"`
}

// identityProviderAccessOIDCConfigJSON contains the JSON metadata for the struct
// [IdentityProviderAccessOIDCConfig]
type identityProviderAccessOIDCConfigJSON struct {
	AuthURL        apijson.Field
	CERTsURL       apijson.Field
	Claims         apijson.Field
	ClientID       apijson.Field
	ClientSecret   apijson.Field
	EmailClaimName apijson.Field
	PKCEEnabled    apijson.Field
	Scopes         apijson.Field
	TokenURL       apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *IdentityProviderAccessOIDCConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessOIDCConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessOIDCSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderAccessOIDCSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                      `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderAccessOidcsamlCertificateSetJSON `json:"-"`
}

// identityProviderAccessOidcsamlCertificateSetJSON contains the JSON metadata for
// the struct [IdentityProviderAccessOIDCSAMLCertificateSet]
type identityProviderAccessOidcsamlCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderAccessOIDCSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessOidcsamlCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessOIDCSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                             `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderAccessOidcsamlCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderAccessOidcsamlCertificateSetCurrentCertificateJSON contains the
// JSON metadata for the struct
// [IdentityProviderAccessOIDCSAMLCertificateSetCurrentCertificate]
type identityProviderAccessOidcsamlCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderAccessOIDCSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessOidcsamlCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderAccessDuo struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderAccessDuoConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderAccessDuoSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig    `json:"scim_config"`
	JSON       identityProviderAccessDuoJSON `json:"-"`
}

// identityProviderAccessDuoJSON contains the JSON metadata for the struct
// [IdentityProviderAccessDuo]
type identityProviderAccessDuoJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderAccessDuo) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessDuoJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderAccessDuo) implementsIdentityProvider() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessDuoConfig struct {
	// The client ID from the Duo Generic OIDC Relying Party metadata.
	ClientID string `json:"client_id"`
	// The client secret from the Duo Generic OIDC Relying Party metadata.
	ClientSecret string `json:"client_secret"`
	// The issuer URL from the Duo Generic OIDC Relying Party metadata.
	IssuerURL string                              `json:"issuer_url" format:"uri"`
	JSON      identityProviderAccessDuoConfigJSON `json:"-"`
}

// identityProviderAccessDuoConfigJSON contains the JSON metadata for the struct
// [IdentityProviderAccessDuoConfig]
type identityProviderAccessDuoConfigJSON struct {
	ClientID     apijson.Field
	ClientSecret apijson.Field
	IssuerURL    apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *IdentityProviderAccessDuoConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessDuoConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessDuoSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderAccessDuoSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                     `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderAccessDuoSAMLCertificateSetJSON `json:"-"`
}

// identityProviderAccessDuoSAMLCertificateSetJSON contains the JSON metadata for
// the struct [IdentityProviderAccessDuoSAMLCertificateSet]
type identityProviderAccessDuoSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderAccessDuoSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessDuoSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessDuoSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                            `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderAccessDuoSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderAccessDuoSAMLCertificateSetCurrentCertificateJSON contains the
// JSON metadata for the struct
// [IdentityProviderAccessDuoSAMLCertificateSetCurrentCertificate]
type identityProviderAccessDuoSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderAccessDuoSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessDuoSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderAccessOkta struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderAccessOktaConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderAccessOktaSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig     `json:"scim_config"`
	JSON       identityProviderAccessOktaJSON `json:"-"`
}

// identityProviderAccessOktaJSON contains the JSON metadata for the struct
// [IdentityProviderAccessOkta]
type identityProviderAccessOktaJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderAccessOkta) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessOktaJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderAccessOkta) implementsIdentityProvider() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessOktaConfig struct {
	// Your okta authorization server id
	AuthorizationServerID string `json:"authorization_server_id"`
	// Custom claims
	Claims []string `json:"claims"`
	// Your OAuth Client ID
	ClientID string `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret string `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName string `json:"email_claim_name"`
	// Your okta account url
	OktaAccount string                               `json:"okta_account"`
	JSON        identityProviderAccessOktaConfigJSON `json:"-"`
}

// identityProviderAccessOktaConfigJSON contains the JSON metadata for the struct
// [IdentityProviderAccessOktaConfig]
type identityProviderAccessOktaConfigJSON struct {
	AuthorizationServerID apijson.Field
	Claims                apijson.Field
	ClientID              apijson.Field
	ClientSecret          apijson.Field
	EmailClaimName        apijson.Field
	OktaAccount           apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *IdentityProviderAccessOktaConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessOktaConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessOktaSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderAccessOktaSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                      `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderAccessOktaSAMLCertificateSetJSON `json:"-"`
}

// identityProviderAccessOktaSAMLCertificateSetJSON contains the JSON metadata for
// the struct [IdentityProviderAccessOktaSAMLCertificateSet]
type identityProviderAccessOktaSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderAccessOktaSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessOktaSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessOktaSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                             `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderAccessOktaSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderAccessOktaSAMLCertificateSetCurrentCertificateJSON contains the
// JSON metadata for the struct
// [IdentityProviderAccessOktaSAMLCertificateSetCurrentCertificate]
type identityProviderAccessOktaSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderAccessOktaSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessOktaSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderAccessOnelogin struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderAccessOneloginConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderAccessOneloginSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig         `json:"scim_config"`
	JSON       identityProviderAccessOneloginJSON `json:"-"`
}

// identityProviderAccessOneloginJSON contains the JSON metadata for the struct
// [IdentityProviderAccessOnelogin]
type identityProviderAccessOneloginJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderAccessOnelogin) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessOneloginJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderAccessOnelogin) implementsIdentityProvider() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessOneloginConfig struct {
	// Custom claims
	Claims []string `json:"claims"`
	// Your OAuth Client ID
	ClientID string `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret string `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName string `json:"email_claim_name"`
	// Your OneLogin account url
	OneloginAccount string                                   `json:"onelogin_account"`
	JSON            identityProviderAccessOneloginConfigJSON `json:"-"`
}

// identityProviderAccessOneloginConfigJSON contains the JSON metadata for the
// struct [IdentityProviderAccessOneloginConfig]
type identityProviderAccessOneloginConfigJSON struct {
	Claims          apijson.Field
	ClientID        apijson.Field
	ClientSecret    apijson.Field
	EmailClaimName  apijson.Field
	OneloginAccount apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *IdentityProviderAccessOneloginConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessOneloginConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessOneloginSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderAccessOneloginSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                          `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderAccessOneloginSAMLCertificateSetJSON `json:"-"`
}

// identityProviderAccessOneloginSAMLCertificateSetJSON contains the JSON metadata
// for the struct [IdentityProviderAccessOneloginSAMLCertificateSet]
type identityProviderAccessOneloginSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderAccessOneloginSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessOneloginSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessOneloginSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                 `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderAccessOneloginSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderAccessOneloginSAMLCertificateSetCurrentCertificateJSON contains
// the JSON metadata for the struct
// [IdentityProviderAccessOneloginSAMLCertificateSetCurrentCertificate]
type identityProviderAccessOneloginSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderAccessOneloginSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessOneloginSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderAccessPingone struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderAccessPingoneConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderAccessPingoneSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig        `json:"scim_config"`
	JSON       identityProviderAccessPingoneJSON `json:"-"`
}

// identityProviderAccessPingoneJSON contains the JSON metadata for the struct
// [IdentityProviderAccessPingone]
type identityProviderAccessPingoneJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderAccessPingone) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessPingoneJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderAccessPingone) implementsIdentityProvider() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessPingoneConfig struct {
	// Custom claims
	Claims []string `json:"claims"`
	// Your OAuth Client ID
	ClientID string `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret string `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName string `json:"email_claim_name"`
	// Your PingOne environment identifier
	PingEnvID string                                  `json:"ping_env_id"`
	JSON      identityProviderAccessPingoneConfigJSON `json:"-"`
}

// identityProviderAccessPingoneConfigJSON contains the JSON metadata for the
// struct [IdentityProviderAccessPingoneConfig]
type identityProviderAccessPingoneConfigJSON struct {
	Claims         apijson.Field
	ClientID       apijson.Field
	ClientSecret   apijson.Field
	EmailClaimName apijson.Field
	PingEnvID      apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *IdentityProviderAccessPingoneConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessPingoneConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessPingoneSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderAccessPingoneSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                         `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderAccessPingoneSAMLCertificateSetJSON `json:"-"`
}

// identityProviderAccessPingoneSAMLCertificateSetJSON contains the JSON metadata
// for the struct [IdentityProviderAccessPingoneSAMLCertificateSet]
type identityProviderAccessPingoneSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderAccessPingoneSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessPingoneSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessPingoneSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderAccessPingoneSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderAccessPingoneSAMLCertificateSetCurrentCertificateJSON contains
// the JSON metadata for the struct
// [IdentityProviderAccessPingoneSAMLCertificateSetCurrentCertificate]
type identityProviderAccessPingoneSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderAccessPingoneSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessPingoneSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderAccessSAML struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderAccessSAMLConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderAccessSAMLSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig     `json:"scim_config"`
	JSON       identityProviderAccessSAMLJSON `json:"-"`
}

// identityProviderAccessSAMLJSON contains the JSON metadata for the struct
// [IdentityProviderAccessSAML]
type identityProviderAccessSAMLJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderAccessSAML) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessSAMLJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderAccessSAML) implementsIdentityProvider() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessSAMLConfig struct {
	// A list of SAML attribute names that will be added to your signed JWT token and
	// can be used in SAML policy rules.
	Attributes []string `json:"attributes"`
	// The attribute name for email in the SAML response.
	EmailAttributeName string `json:"email_attribute_name"`
	// Enable SAML assertion encryption. When enabled, the Identity Provider will
	// encrypt SAML assertions using the certificate from the assigned certificate set.
	//
	// To enable encryption:
	//
	// 1. Create a certificate set via POST to
	//    `/identity_providers/{id}/saml_certificate`
	// 2. Set this field to `true` and include `saml_certificate_set_id` in the PUT
	//    request
	// 3. Configure the public certificate in your external Identity Provider
	//
	// Note: Requires `saml_certificate_set_id` to be set when `true`.
	EnableEncryption bool `json:"enable_encryption"`
	// Asks the IdP to reauthenticate the user for each SAML authentication request.
	ForceAuthn bool `json:"force_authn"`
	// Add a list of attribute names that will be returned in the response header from
	// the Access callback.
	HeaderAttributes []IdentityProviderAccessSAMLConfigHeaderAttribute `json:"header_attributes"`
	// X509 certificate to verify the signature in the SAML authentication response.
	// Mutually exclusive with `metadata_url`.
	IdPPublicCERTs []string `json:"idp_public_certs"`
	// IdP Entity ID or Issuer URL
	IssuerURL string `json:"issuer_url"`
	// The maximum URL length the IdP accepts for the SSO redirect URL. When the
	// constructed SSO URL would exceed this length, the RelayState is stored
	// server-side and a short nonce is passed to the IdP instead. Set this if your IdP
	// enforces a URL length limit.
	MaxSSOURLLength int64 `json:"max_sso_url_length"`
	// HTTPS URL of the IdP's SAML metadata document from which Access reads the
	// signing certificates used to verify SAML authentication responses. Mutually
	// exclusive with `idp_public_certs`.
	MetadataURL string `json:"metadata_url" format:"uri"`
	// Sign the SAML authentication request with Access credentials. To verify the
	// signature, use the public key from the Access certs endpoints.
	SignRequest bool `json:"sign_request"`
	// URL to send the SAML authentication requests to
	SSOTargetURL string                               `json:"sso_target_url"`
	JSON         identityProviderAccessSAMLConfigJSON `json:"-"`
}

// identityProviderAccessSAMLConfigJSON contains the JSON metadata for the struct
// [IdentityProviderAccessSAMLConfig]
type identityProviderAccessSAMLConfigJSON struct {
	Attributes         apijson.Field
	EmailAttributeName apijson.Field
	EnableEncryption   apijson.Field
	ForceAuthn         apijson.Field
	HeaderAttributes   apijson.Field
	IdPPublicCERTs     apijson.Field
	IssuerURL          apijson.Field
	MaxSSOURLLength    apijson.Field
	MetadataURL        apijson.Field
	SignRequest        apijson.Field
	SSOTargetURL       apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *IdentityProviderAccessSAMLConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessSAMLConfigJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderAccessSAMLConfigHeaderAttribute struct {
	// attribute name from the IDP
	AttributeName string `json:"attribute_name"`
	// header that will be added on the request to the origin
	HeaderName string                                              `json:"header_name"`
	JSON       identityProviderAccessSAMLConfigHeaderAttributeJSON `json:"-"`
}

// identityProviderAccessSAMLConfigHeaderAttributeJSON contains the JSON metadata
// for the struct [IdentityProviderAccessSAMLConfigHeaderAttribute]
type identityProviderAccessSAMLConfigHeaderAttributeJSON struct {
	AttributeName apijson.Field
	HeaderName    apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *IdentityProviderAccessSAMLConfigHeaderAttribute) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessSAMLConfigHeaderAttributeJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessSAMLSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderAccessSAMLSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                      `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderAccessSamlsamlCertificateSetJSON `json:"-"`
}

// identityProviderAccessSamlsamlCertificateSetJSON contains the JSON metadata for
// the struct [IdentityProviderAccessSAMLSAMLCertificateSet]
type identityProviderAccessSamlsamlCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderAccessSAMLSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessSamlsamlCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessSAMLSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                             `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderAccessSamlsamlCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderAccessSamlsamlCertificateSetCurrentCertificateJSON contains the
// JSON metadata for the struct
// [IdentityProviderAccessSAMLSAMLCertificateSetCurrentCertificate]
type identityProviderAccessSamlsamlCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderAccessSAMLSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessSamlsamlCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderAccessYandex struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config GenericOAuthConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderAccessYandexSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig       `json:"scim_config"`
	JSON       identityProviderAccessYandexJSON `json:"-"`
}

// identityProviderAccessYandexJSON contains the JSON metadata for the struct
// [IdentityProviderAccessYandex]
type identityProviderAccessYandexJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderAccessYandex) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessYandexJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderAccessYandex) implementsIdentityProvider() {}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessYandexSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderAccessYandexSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                        `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderAccessYandexSAMLCertificateSetJSON `json:"-"`
}

// identityProviderAccessYandexSAMLCertificateSetJSON contains the JSON metadata
// for the struct [IdentityProviderAccessYandexSAMLCertificateSet]
type identityProviderAccessYandexSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderAccessYandexSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessYandexSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessYandexSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                               `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderAccessYandexSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderAccessYandexSAMLCertificateSetCurrentCertificateJSON contains
// the JSON metadata for the struct
// [IdentityProviderAccessYandexSAMLCertificateSetCurrentCertificate]
type identityProviderAccessYandexSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderAccessYandexSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessYandexSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderAccessOnetimepin struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderAccessOnetimepinConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderAccessOnetimepinSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig           `json:"scim_config"`
	JSON       identityProviderAccessOnetimepinJSON `json:"-"`
}

// identityProviderAccessOnetimepinJSON contains the JSON metadata for the struct
// [IdentityProviderAccessOnetimepin]
type identityProviderAccessOnetimepinJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderAccessOnetimepin) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessOnetimepinJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderAccessOnetimepin) implementsIdentityProvider() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessOnetimepinConfig struct {
	RedirectURL string                                     `json:"redirect_url"`
	JSON        identityProviderAccessOnetimepinConfigJSON `json:"-"`
}

// identityProviderAccessOnetimepinConfigJSON contains the JSON metadata for the
// struct [IdentityProviderAccessOnetimepinConfig]
type identityProviderAccessOnetimepinConfigJSON struct {
	RedirectURL apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *IdentityProviderAccessOnetimepinConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessOnetimepinConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessOnetimepinSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderAccessOnetimepinSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                            `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderAccessOnetimepinSAMLCertificateSetJSON `json:"-"`
}

// identityProviderAccessOnetimepinSAMLCertificateSetJSON contains the JSON
// metadata for the struct [IdentityProviderAccessOnetimepinSAMLCertificateSet]
type identityProviderAccessOnetimepinSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderAccessOnetimepinSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessOnetimepinSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessOnetimepinSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                   `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderAccessOnetimepinSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderAccessOnetimepinSAMLCertificateSetCurrentCertificateJSON
// contains the JSON metadata for the struct
// [IdentityProviderAccessOnetimepinSAMLCertificateSetCurrentCertificate]
type identityProviderAccessOnetimepinSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderAccessOnetimepinSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessOnetimepinSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderAccessCloudflare struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderAccessCloudflareConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderAccessCloudflareSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig           `json:"scim_config"`
	JSON       identityProviderAccessCloudflareJSON `json:"-"`
}

// identityProviderAccessCloudflareJSON contains the JSON metadata for the struct
// [IdentityProviderAccessCloudflare]
type identityProviderAccessCloudflareJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderAccessCloudflare) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessCloudflareJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderAccessCloudflare) implementsIdentityProvider() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessCloudflareConfig struct {
	RedirectURL string `json:"redirect_url"`
	// When enabled, only users who are members of your Cloudflare account can
	// authenticate through this identity provider. When disabled, any user with a
	// Cloudflare account can authenticate, subject to your Access policies.
	RestrictToAccountMembers bool                                       `json:"restrict_to_account_members"`
	JSON                     identityProviderAccessCloudflareConfigJSON `json:"-"`
}

// identityProviderAccessCloudflareConfigJSON contains the JSON metadata for the
// struct [IdentityProviderAccessCloudflareConfig]
type identityProviderAccessCloudflareConfigJSON struct {
	RedirectURL              apijson.Field
	RestrictToAccountMembers apijson.Field
	raw                      string
	ExtraFields              map[string]apijson.Field
}

func (r *IdentityProviderAccessCloudflareConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessCloudflareConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessCloudflareSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderAccessCloudflareSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                            `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderAccessCloudflareSAMLCertificateSetJSON `json:"-"`
}

// identityProviderAccessCloudflareSAMLCertificateSetJSON contains the JSON
// metadata for the struct [IdentityProviderAccessCloudflareSAMLCertificateSet]
type identityProviderAccessCloudflareSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderAccessCloudflareSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessCloudflareSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessCloudflareSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                   `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderAccessCloudflareSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderAccessCloudflareSAMLCertificateSetCurrentCertificateJSON
// contains the JSON metadata for the struct
// [IdentityProviderAccessCloudflareSAMLCertificateSetCurrentCertificate]
type identityProviderAccessCloudflareSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderAccessCloudflareSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessCloudflareSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderAccessPasskeys struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderAccessPasskeysConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderAccessPasskeysSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig         `json:"scim_config"`
	JSON       identityProviderAccessPasskeysJSON `json:"-"`
}

// identityProviderAccessPasskeysJSON contains the JSON metadata for the struct
// [IdentityProviderAccessPasskeys]
type identityProviderAccessPasskeysJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderAccessPasskeys) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessPasskeysJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderAccessPasskeys) implementsIdentityProvider() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessPasskeysConfig struct {
	// When enabled, the Access login page automatically prompts the user to
	// authenticate with a passkey.
	LoginPageAutoPrompt bool                                     `json:"login_page_auto_prompt"`
	RedirectURL         string                                   `json:"redirect_url"`
	JSON                identityProviderAccessPasskeysConfigJSON `json:"-"`
}

// identityProviderAccessPasskeysConfigJSON contains the JSON metadata for the
// struct [IdentityProviderAccessPasskeysConfig]
type identityProviderAccessPasskeysConfigJSON struct {
	LoginPageAutoPrompt apijson.Field
	RedirectURL         apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderAccessPasskeysConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessPasskeysConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessPasskeysSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderAccessPasskeysSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                          `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderAccessPasskeysSAMLCertificateSetJSON `json:"-"`
}

// identityProviderAccessPasskeysSAMLCertificateSetJSON contains the JSON metadata
// for the struct [IdentityProviderAccessPasskeysSAMLCertificateSet]
type identityProviderAccessPasskeysSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderAccessPasskeysSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessPasskeysSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessPasskeysSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                 `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderAccessPasskeysSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderAccessPasskeysSAMLCertificateSetCurrentCertificateJSON contains
// the JSON metadata for the struct
// [IdentityProviderAccessPasskeysSAMLCertificateSetCurrentCertificate]
type identityProviderAccessPasskeysSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderAccessPasskeysSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderAccessPasskeysSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderParam struct {
	Config param.Field[interface{}] `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name param.Field[string] `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type               param.Field[IdentityProviderType] `json:"type" api:"required"`
	SAMLCertificateSet param.Field[interface{}]          `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID param.Field[string] `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig param.Field[IdentityProviderSCIMConfigParam] `json:"scim_config"`
}

func (r IdentityProviderParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r IdentityProviderParam) implementsIdentityProviderUnionParam() {}

// Satisfied by [zero_trust.AzureADParam],
// [zero_trust.IdentityProviderAccessCentrifyParam],
// [zero_trust.IdentityProviderAccessFacebookParam],
// [zero_trust.IdentityProviderAccessGitHubParam],
// [zero_trust.IdentityProviderAccessGoogleParam],
// [zero_trust.IdentityProviderAccessGoogleAppsParam],
// [zero_trust.IdentityProviderAccessLinkedinParam],
// [zero_trust.IdentityProviderAccessOIDCParam],
// [zero_trust.IdentityProviderAccessDuoParam],
// [zero_trust.IdentityProviderAccessOktaParam],
// [zero_trust.IdentityProviderAccessOneloginParam],
// [zero_trust.IdentityProviderAccessPingoneParam],
// [zero_trust.IdentityProviderAccessSAMLParam],
// [zero_trust.IdentityProviderAccessYandexParam],
// [zero_trust.IdentityProviderAccessOnetimepinParam],
// [zero_trust.IdentityProviderAccessCloudflareParam],
// [zero_trust.IdentityProviderAccessPasskeysParam], [IdentityProviderParam].
type IdentityProviderUnionParam interface {
	implementsIdentityProviderUnionParam()
}

type IdentityProviderAccessCentrifyParam struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config param.Field[IdentityProviderAccessCentrifyConfigParam] `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name param.Field[string] `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type param.Field[IdentityProviderType] `json:"type" api:"required"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID param.Field[string] `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig param.Field[IdentityProviderSCIMConfigParam] `json:"scim_config"`
}

func (r IdentityProviderAccessCentrifyParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r IdentityProviderAccessCentrifyParam) implementsIdentityProviderUnionParam() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessCentrifyConfigParam struct {
	// Your centrify account url
	CentrifyAccount param.Field[string] `json:"centrify_account"`
	// Your centrify app id
	CentrifyAppID param.Field[string] `json:"centrify_app_id"`
	// Custom claims
	Claims param.Field[[]string] `json:"claims"`
	// Your OAuth Client ID
	ClientID param.Field[string] `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret param.Field[string] `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName param.Field[string] `json:"email_claim_name"`
}

func (r IdentityProviderAccessCentrifyConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessCentrifySAMLCertificateSetParam struct {
	// Unique identifier for the certificate set
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate param.Field[IdentityProviderAccessCentrifySAMLCertificateSetCurrentCertificateParam] `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate param.Field[interface{}] `json:"previous_certificate"`
}

func (r IdentityProviderAccessCentrifySAMLCertificateSetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessCentrifySAMLCertificateSetCurrentCertificateParam struct {
	// Indicates whether this is the currently active certificate
	IsCurrent param.Field[bool] `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter param.Field[time.Time] `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate param.Field[string] `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
}

func (r IdentityProviderAccessCentrifySAMLCertificateSetCurrentCertificateParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type IdentityProviderAccessFacebookParam struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config param.Field[GenericOAuthConfigParam] `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name param.Field[string] `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type param.Field[IdentityProviderType] `json:"type" api:"required"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID param.Field[string] `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig param.Field[IdentityProviderSCIMConfigParam] `json:"scim_config"`
}

func (r IdentityProviderAccessFacebookParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r IdentityProviderAccessFacebookParam) implementsIdentityProviderUnionParam() {}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessFacebookSAMLCertificateSetParam struct {
	// Unique identifier for the certificate set
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate param.Field[IdentityProviderAccessFacebookSAMLCertificateSetCurrentCertificateParam] `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate param.Field[interface{}] `json:"previous_certificate"`
}

func (r IdentityProviderAccessFacebookSAMLCertificateSetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessFacebookSAMLCertificateSetCurrentCertificateParam struct {
	// Indicates whether this is the currently active certificate
	IsCurrent param.Field[bool] `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter param.Field[time.Time] `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate param.Field[string] `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
}

func (r IdentityProviderAccessFacebookSAMLCertificateSetCurrentCertificateParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type IdentityProviderAccessGitHubParam struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config param.Field[GenericOAuthConfigParam] `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name param.Field[string] `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type param.Field[IdentityProviderType] `json:"type" api:"required"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID param.Field[string] `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig param.Field[IdentityProviderSCIMConfigParam] `json:"scim_config"`
}

func (r IdentityProviderAccessGitHubParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r IdentityProviderAccessGitHubParam) implementsIdentityProviderUnionParam() {}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessGitHubSAMLCertificateSetParam struct {
	// Unique identifier for the certificate set
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate param.Field[IdentityProviderAccessGitHubSAMLCertificateSetCurrentCertificateParam] `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate param.Field[interface{}] `json:"previous_certificate"`
}

func (r IdentityProviderAccessGitHubSAMLCertificateSetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessGitHubSAMLCertificateSetCurrentCertificateParam struct {
	// Indicates whether this is the currently active certificate
	IsCurrent param.Field[bool] `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter param.Field[time.Time] `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate param.Field[string] `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
}

func (r IdentityProviderAccessGitHubSAMLCertificateSetCurrentCertificateParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type IdentityProviderAccessGoogleParam struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config param.Field[IdentityProviderAccessGoogleConfigParam] `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name param.Field[string] `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type param.Field[IdentityProviderType] `json:"type" api:"required"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID param.Field[string] `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig param.Field[IdentityProviderSCIMConfigParam] `json:"scim_config"`
}

func (r IdentityProviderAccessGoogleParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r IdentityProviderAccessGoogleParam) implementsIdentityProviderUnionParam() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessGoogleConfigParam struct {
	// Custom claims
	Claims param.Field[[]string] `json:"claims"`
	// Your OAuth Client ID
	ClientID param.Field[string] `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret param.Field[string] `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName param.Field[string] `json:"email_claim_name"`
}

func (r IdentityProviderAccessGoogleConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessGoogleSAMLCertificateSetParam struct {
	// Unique identifier for the certificate set
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate param.Field[IdentityProviderAccessGoogleSAMLCertificateSetCurrentCertificateParam] `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate param.Field[interface{}] `json:"previous_certificate"`
}

func (r IdentityProviderAccessGoogleSAMLCertificateSetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessGoogleSAMLCertificateSetCurrentCertificateParam struct {
	// Indicates whether this is the currently active certificate
	IsCurrent param.Field[bool] `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter param.Field[time.Time] `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate param.Field[string] `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
}

func (r IdentityProviderAccessGoogleSAMLCertificateSetCurrentCertificateParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type IdentityProviderAccessGoogleAppsParam struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config param.Field[IdentityProviderAccessGoogleAppsConfigParam] `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name param.Field[string] `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type param.Field[IdentityProviderType] `json:"type" api:"required"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID param.Field[string] `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig param.Field[IdentityProviderSCIMConfigParam] `json:"scim_config"`
}

func (r IdentityProviderAccessGoogleAppsParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r IdentityProviderAccessGoogleAppsParam) implementsIdentityProviderUnionParam() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessGoogleAppsConfigParam struct {
	// Your companies TLD
	AppsDomain param.Field[string] `json:"apps_domain"`
	// Custom claims
	Claims param.Field[[]string] `json:"claims"`
	// Your OAuth Client ID
	ClientID param.Field[string] `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret param.Field[string] `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName param.Field[string] `json:"email_claim_name"`
	// Configures the prompt behavior for Google authentication.
	Prompt param.Field[IdentityProviderAccessGoogleAppsConfigPrompt] `json:"prompt"`
	// Whether to use a previously authenticated Access email as a Google login hint
	// when exactly one email matches the Workspace domain.
	UseLoginHint param.Field[bool] `json:"use_login_hint"`
}

func (r IdentityProviderAccessGoogleAppsConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessGoogleAppsSAMLCertificateSetParam struct {
	// Unique identifier for the certificate set
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate param.Field[IdentityProviderAccessGoogleAppsSAMLCertificateSetCurrentCertificateParam] `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate param.Field[interface{}] `json:"previous_certificate"`
}

func (r IdentityProviderAccessGoogleAppsSAMLCertificateSetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessGoogleAppsSAMLCertificateSetCurrentCertificateParam struct {
	// Indicates whether this is the currently active certificate
	IsCurrent param.Field[bool] `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter param.Field[time.Time] `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate param.Field[string] `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
}

func (r IdentityProviderAccessGoogleAppsSAMLCertificateSetCurrentCertificateParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type IdentityProviderAccessLinkedinParam struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config param.Field[GenericOAuthConfigParam] `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name param.Field[string] `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type param.Field[IdentityProviderType] `json:"type" api:"required"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID param.Field[string] `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig param.Field[IdentityProviderSCIMConfigParam] `json:"scim_config"`
}

func (r IdentityProviderAccessLinkedinParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r IdentityProviderAccessLinkedinParam) implementsIdentityProviderUnionParam() {}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessLinkedinSAMLCertificateSetParam struct {
	// Unique identifier for the certificate set
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate param.Field[IdentityProviderAccessLinkedinSAMLCertificateSetCurrentCertificateParam] `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate param.Field[interface{}] `json:"previous_certificate"`
}

func (r IdentityProviderAccessLinkedinSAMLCertificateSetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessLinkedinSAMLCertificateSetCurrentCertificateParam struct {
	// Indicates whether this is the currently active certificate
	IsCurrent param.Field[bool] `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter param.Field[time.Time] `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate param.Field[string] `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
}

func (r IdentityProviderAccessLinkedinSAMLCertificateSetCurrentCertificateParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type IdentityProviderAccessOIDCParam struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config param.Field[IdentityProviderAccessOIDCConfigParam] `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name param.Field[string] `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type param.Field[IdentityProviderType] `json:"type" api:"required"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID param.Field[string] `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig param.Field[IdentityProviderSCIMConfigParam] `json:"scim_config"`
}

func (r IdentityProviderAccessOIDCParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r IdentityProviderAccessOIDCParam) implementsIdentityProviderUnionParam() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessOIDCConfigParam struct {
	// The authorization_endpoint URL of your IdP
	AuthURL param.Field[string] `json:"auth_url"`
	// The jwks_uri endpoint of your IdP to allow the IdP keys to sign the tokens
	CERTsURL param.Field[string] `json:"certs_url"`
	// Custom claims
	Claims param.Field[[]string] `json:"claims"`
	// Your OAuth Client ID
	ClientID param.Field[string] `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret param.Field[string] `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName param.Field[string] `json:"email_claim_name"`
	// Enable Proof Key for Code Exchange (PKCE)
	PKCEEnabled param.Field[bool] `json:"pkce_enabled"`
	// OAuth scopes
	Scopes param.Field[[]string] `json:"scopes"`
	// The token_endpoint URL of your IdP. Updates that change its origin (scheme,
	// host, or port) require client_secret in the request. Path-only changes do not
	// require client_secret.
	TokenURL param.Field[string] `json:"token_url"`
}

func (r IdentityProviderAccessOIDCConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessOIDCSAMLCertificateSetParam struct {
	// Unique identifier for the certificate set
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate param.Field[IdentityProviderAccessOIDCSAMLCertificateSetCurrentCertificateParam] `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate param.Field[interface{}] `json:"previous_certificate"`
}

func (r IdentityProviderAccessOIDCSAMLCertificateSetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessOIDCSAMLCertificateSetCurrentCertificateParam struct {
	// Indicates whether this is the currently active certificate
	IsCurrent param.Field[bool] `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter param.Field[time.Time] `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate param.Field[string] `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
}

func (r IdentityProviderAccessOIDCSAMLCertificateSetCurrentCertificateParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type IdentityProviderAccessDuoParam struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config param.Field[IdentityProviderAccessDuoConfigParam] `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name param.Field[string] `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type param.Field[IdentityProviderType] `json:"type" api:"required"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID param.Field[string] `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig param.Field[IdentityProviderSCIMConfigParam] `json:"scim_config"`
}

func (r IdentityProviderAccessDuoParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r IdentityProviderAccessDuoParam) implementsIdentityProviderUnionParam() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessDuoConfigParam struct {
	// The client ID from the Duo Generic OIDC Relying Party metadata.
	ClientID param.Field[string] `json:"client_id"`
	// The client secret from the Duo Generic OIDC Relying Party metadata.
	ClientSecret param.Field[string] `json:"client_secret"`
	// The issuer URL from the Duo Generic OIDC Relying Party metadata.
	IssuerURL param.Field[string] `json:"issuer_url" format:"uri"`
}

func (r IdentityProviderAccessDuoConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessDuoSAMLCertificateSetParam struct {
	// Unique identifier for the certificate set
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate param.Field[IdentityProviderAccessDuoSAMLCertificateSetCurrentCertificateParam] `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate param.Field[interface{}] `json:"previous_certificate"`
}

func (r IdentityProviderAccessDuoSAMLCertificateSetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessDuoSAMLCertificateSetCurrentCertificateParam struct {
	// Indicates whether this is the currently active certificate
	IsCurrent param.Field[bool] `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter param.Field[time.Time] `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate param.Field[string] `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
}

func (r IdentityProviderAccessDuoSAMLCertificateSetCurrentCertificateParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type IdentityProviderAccessOktaParam struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config param.Field[IdentityProviderAccessOktaConfigParam] `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name param.Field[string] `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type param.Field[IdentityProviderType] `json:"type" api:"required"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID param.Field[string] `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig param.Field[IdentityProviderSCIMConfigParam] `json:"scim_config"`
}

func (r IdentityProviderAccessOktaParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r IdentityProviderAccessOktaParam) implementsIdentityProviderUnionParam() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessOktaConfigParam struct {
	// Your okta authorization server id
	AuthorizationServerID param.Field[string] `json:"authorization_server_id"`
	// Custom claims
	Claims param.Field[[]string] `json:"claims"`
	// Your OAuth Client ID
	ClientID param.Field[string] `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret param.Field[string] `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName param.Field[string] `json:"email_claim_name"`
	// Your okta account url
	OktaAccount param.Field[string] `json:"okta_account"`
}

func (r IdentityProviderAccessOktaConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessOktaSAMLCertificateSetParam struct {
	// Unique identifier for the certificate set
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate param.Field[IdentityProviderAccessOktaSAMLCertificateSetCurrentCertificateParam] `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate param.Field[interface{}] `json:"previous_certificate"`
}

func (r IdentityProviderAccessOktaSAMLCertificateSetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessOktaSAMLCertificateSetCurrentCertificateParam struct {
	// Indicates whether this is the currently active certificate
	IsCurrent param.Field[bool] `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter param.Field[time.Time] `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate param.Field[string] `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
}

func (r IdentityProviderAccessOktaSAMLCertificateSetCurrentCertificateParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type IdentityProviderAccessOneloginParam struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config param.Field[IdentityProviderAccessOneloginConfigParam] `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name param.Field[string] `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type param.Field[IdentityProviderType] `json:"type" api:"required"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID param.Field[string] `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig param.Field[IdentityProviderSCIMConfigParam] `json:"scim_config"`
}

func (r IdentityProviderAccessOneloginParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r IdentityProviderAccessOneloginParam) implementsIdentityProviderUnionParam() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessOneloginConfigParam struct {
	// Custom claims
	Claims param.Field[[]string] `json:"claims"`
	// Your OAuth Client ID
	ClientID param.Field[string] `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret param.Field[string] `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName param.Field[string] `json:"email_claim_name"`
	// Your OneLogin account url
	OneloginAccount param.Field[string] `json:"onelogin_account"`
}

func (r IdentityProviderAccessOneloginConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessOneloginSAMLCertificateSetParam struct {
	// Unique identifier for the certificate set
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate param.Field[IdentityProviderAccessOneloginSAMLCertificateSetCurrentCertificateParam] `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate param.Field[interface{}] `json:"previous_certificate"`
}

func (r IdentityProviderAccessOneloginSAMLCertificateSetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessOneloginSAMLCertificateSetCurrentCertificateParam struct {
	// Indicates whether this is the currently active certificate
	IsCurrent param.Field[bool] `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter param.Field[time.Time] `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate param.Field[string] `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
}

func (r IdentityProviderAccessOneloginSAMLCertificateSetCurrentCertificateParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type IdentityProviderAccessPingoneParam struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config param.Field[IdentityProviderAccessPingoneConfigParam] `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name param.Field[string] `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type param.Field[IdentityProviderType] `json:"type" api:"required"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID param.Field[string] `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig param.Field[IdentityProviderSCIMConfigParam] `json:"scim_config"`
}

func (r IdentityProviderAccessPingoneParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r IdentityProviderAccessPingoneParam) implementsIdentityProviderUnionParam() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessPingoneConfigParam struct {
	// Custom claims
	Claims param.Field[[]string] `json:"claims"`
	// Your OAuth Client ID
	ClientID param.Field[string] `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret param.Field[string] `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName param.Field[string] `json:"email_claim_name"`
	// Your PingOne environment identifier
	PingEnvID param.Field[string] `json:"ping_env_id"`
}

func (r IdentityProviderAccessPingoneConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessPingoneSAMLCertificateSetParam struct {
	// Unique identifier for the certificate set
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate param.Field[IdentityProviderAccessPingoneSAMLCertificateSetCurrentCertificateParam] `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate param.Field[interface{}] `json:"previous_certificate"`
}

func (r IdentityProviderAccessPingoneSAMLCertificateSetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessPingoneSAMLCertificateSetCurrentCertificateParam struct {
	// Indicates whether this is the currently active certificate
	IsCurrent param.Field[bool] `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter param.Field[time.Time] `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate param.Field[string] `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
}

func (r IdentityProviderAccessPingoneSAMLCertificateSetCurrentCertificateParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type IdentityProviderAccessSAMLParam struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config param.Field[IdentityProviderAccessSAMLConfigParam] `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name param.Field[string] `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type param.Field[IdentityProviderType] `json:"type" api:"required"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID param.Field[string] `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig param.Field[IdentityProviderSCIMConfigParam] `json:"scim_config"`
}

func (r IdentityProviderAccessSAMLParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r IdentityProviderAccessSAMLParam) implementsIdentityProviderUnionParam() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessSAMLConfigParam struct {
	// A list of SAML attribute names that will be added to your signed JWT token and
	// can be used in SAML policy rules.
	Attributes param.Field[[]string] `json:"attributes"`
	// The attribute name for email in the SAML response.
	EmailAttributeName param.Field[string] `json:"email_attribute_name"`
	// Enable SAML assertion encryption. When enabled, the Identity Provider will
	// encrypt SAML assertions using the certificate from the assigned certificate set.
	//
	// To enable encryption:
	//
	// 1. Create a certificate set via POST to
	//    `/identity_providers/{id}/saml_certificate`
	// 2. Set this field to `true` and include `saml_certificate_set_id` in the PUT
	//    request
	// 3. Configure the public certificate in your external Identity Provider
	//
	// Note: Requires `saml_certificate_set_id` to be set when `true`.
	EnableEncryption param.Field[bool] `json:"enable_encryption"`
	// Asks the IdP to reauthenticate the user for each SAML authentication request.
	ForceAuthn param.Field[bool] `json:"force_authn"`
	// Add a list of attribute names that will be returned in the response header from
	// the Access callback.
	HeaderAttributes param.Field[[]IdentityProviderAccessSAMLConfigHeaderAttributeParam] `json:"header_attributes"`
	// X509 certificate to verify the signature in the SAML authentication response.
	// Mutually exclusive with `metadata_url`.
	IdPPublicCERTs param.Field[[]string] `json:"idp_public_certs"`
	// IdP Entity ID or Issuer URL
	IssuerURL param.Field[string] `json:"issuer_url"`
	// The maximum URL length the IdP accepts for the SSO redirect URL. When the
	// constructed SSO URL would exceed this length, the RelayState is stored
	// server-side and a short nonce is passed to the IdP instead. Set this if your IdP
	// enforces a URL length limit.
	MaxSSOURLLength param.Field[int64] `json:"max_sso_url_length"`
	// HTTPS URL of the IdP's SAML metadata document from which Access reads the
	// signing certificates used to verify SAML authentication responses. Mutually
	// exclusive with `idp_public_certs`.
	MetadataURL param.Field[string] `json:"metadata_url" format:"uri"`
	// Sign the SAML authentication request with Access credentials. To verify the
	// signature, use the public key from the Access certs endpoints.
	SignRequest param.Field[bool] `json:"sign_request"`
	// URL to send the SAML authentication requests to
	SSOTargetURL param.Field[string] `json:"sso_target_url"`
}

func (r IdentityProviderAccessSAMLConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type IdentityProviderAccessSAMLConfigHeaderAttributeParam struct {
	// attribute name from the IDP
	AttributeName param.Field[string] `json:"attribute_name"`
	// header that will be added on the request to the origin
	HeaderName param.Field[string] `json:"header_name"`
}

func (r IdentityProviderAccessSAMLConfigHeaderAttributeParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessSAMLSAMLCertificateSetParam struct {
	// Unique identifier for the certificate set
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate param.Field[IdentityProviderAccessSAMLSAMLCertificateSetCurrentCertificateParam] `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate param.Field[interface{}] `json:"previous_certificate"`
}

func (r IdentityProviderAccessSAMLSAMLCertificateSetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessSAMLSAMLCertificateSetCurrentCertificateParam struct {
	// Indicates whether this is the currently active certificate
	IsCurrent param.Field[bool] `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter param.Field[time.Time] `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate param.Field[string] `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
}

func (r IdentityProviderAccessSAMLSAMLCertificateSetCurrentCertificateParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type IdentityProviderAccessYandexParam struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config param.Field[GenericOAuthConfigParam] `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name param.Field[string] `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type param.Field[IdentityProviderType] `json:"type" api:"required"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID param.Field[string] `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig param.Field[IdentityProviderSCIMConfigParam] `json:"scim_config"`
}

func (r IdentityProviderAccessYandexParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r IdentityProviderAccessYandexParam) implementsIdentityProviderUnionParam() {}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessYandexSAMLCertificateSetParam struct {
	// Unique identifier for the certificate set
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate param.Field[IdentityProviderAccessYandexSAMLCertificateSetCurrentCertificateParam] `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate param.Field[interface{}] `json:"previous_certificate"`
}

func (r IdentityProviderAccessYandexSAMLCertificateSetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessYandexSAMLCertificateSetCurrentCertificateParam struct {
	// Indicates whether this is the currently active certificate
	IsCurrent param.Field[bool] `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter param.Field[time.Time] `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate param.Field[string] `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
}

func (r IdentityProviderAccessYandexSAMLCertificateSetCurrentCertificateParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type IdentityProviderAccessOnetimepinParam struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config param.Field[IdentityProviderAccessOnetimepinConfigParam] `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name param.Field[string] `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type param.Field[IdentityProviderType] `json:"type" api:"required"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID param.Field[string] `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig param.Field[IdentityProviderSCIMConfigParam] `json:"scim_config"`
}

func (r IdentityProviderAccessOnetimepinParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r IdentityProviderAccessOnetimepinParam) implementsIdentityProviderUnionParam() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessOnetimepinConfigParam struct {
}

func (r IdentityProviderAccessOnetimepinConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessOnetimepinSAMLCertificateSetParam struct {
	// Unique identifier for the certificate set
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate param.Field[IdentityProviderAccessOnetimepinSAMLCertificateSetCurrentCertificateParam] `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate param.Field[interface{}] `json:"previous_certificate"`
}

func (r IdentityProviderAccessOnetimepinSAMLCertificateSetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessOnetimepinSAMLCertificateSetCurrentCertificateParam struct {
	// Indicates whether this is the currently active certificate
	IsCurrent param.Field[bool] `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter param.Field[time.Time] `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate param.Field[string] `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
}

func (r IdentityProviderAccessOnetimepinSAMLCertificateSetCurrentCertificateParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type IdentityProviderAccessCloudflareParam struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config param.Field[IdentityProviderAccessCloudflareConfigParam] `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name param.Field[string] `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type param.Field[IdentityProviderType] `json:"type" api:"required"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID param.Field[string] `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig param.Field[IdentityProviderSCIMConfigParam] `json:"scim_config"`
}

func (r IdentityProviderAccessCloudflareParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r IdentityProviderAccessCloudflareParam) implementsIdentityProviderUnionParam() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessCloudflareConfigParam struct {
	// When enabled, only users who are members of your Cloudflare account can
	// authenticate through this identity provider. When disabled, any user with a
	// Cloudflare account can authenticate, subject to your Access policies.
	RestrictToAccountMembers param.Field[bool] `json:"restrict_to_account_members"`
}

func (r IdentityProviderAccessCloudflareConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessCloudflareSAMLCertificateSetParam struct {
	// Unique identifier for the certificate set
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate param.Field[IdentityProviderAccessCloudflareSAMLCertificateSetCurrentCertificateParam] `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate param.Field[interface{}] `json:"previous_certificate"`
}

func (r IdentityProviderAccessCloudflareSAMLCertificateSetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessCloudflareSAMLCertificateSetCurrentCertificateParam struct {
	// Indicates whether this is the currently active certificate
	IsCurrent param.Field[bool] `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter param.Field[time.Time] `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate param.Field[string] `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
}

func (r IdentityProviderAccessCloudflareSAMLCertificateSetCurrentCertificateParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type IdentityProviderAccessPasskeysParam struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config param.Field[IdentityProviderAccessPasskeysConfigParam] `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name param.Field[string] `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type param.Field[IdentityProviderType] `json:"type" api:"required"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID param.Field[string] `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig param.Field[IdentityProviderSCIMConfigParam] `json:"scim_config"`
}

func (r IdentityProviderAccessPasskeysParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r IdentityProviderAccessPasskeysParam) implementsIdentityProviderUnionParam() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderAccessPasskeysConfigParam struct {
	// When enabled, the Access login page automatically prompts the user to
	// authenticate with a passkey.
	LoginPageAutoPrompt param.Field[bool] `json:"login_page_auto_prompt"`
}

func (r IdentityProviderAccessPasskeysConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderAccessPasskeysSAMLCertificateSetParam struct {
	// Unique identifier for the certificate set
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate param.Field[IdentityProviderAccessPasskeysSAMLCertificateSetCurrentCertificateParam] `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate param.Field[interface{}] `json:"previous_certificate"`
}

func (r IdentityProviderAccessPasskeysSAMLCertificateSetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderAccessPasskeysSAMLCertificateSetCurrentCertificateParam struct {
	// Indicates whether this is the currently active certificate
	IsCurrent param.Field[bool] `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter param.Field[time.Time] `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate param.Field[string] `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID param.Field[string] `json:"uid" api:"required" format:"uuid"`
}

func (r IdentityProviderAccessPasskeysSAMLCertificateSetCurrentCertificateParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The configuration settings for enabling a System for Cross-Domain Identity
// Management (SCIM) with the identity provider.
type IdentityProviderSCIMConfig struct {
	// A flag to enable or disable SCIM for the identity provider.
	Enabled bool `json:"enabled"`
	// Indicates how a SCIM event updates a user identity used for policy evaluation.
	// Use "automatic" to automatically update a user's identity and augment it with
	// fields from the SCIM user resource. Use "reauth" to force re-authentication on
	// group membership updates, user identity update will only occur after successful
	// re-authentication. With "reauth" identities will not contain fields from the
	// SCIM user resource. With "no_action" identities will not be changed by SCIM
	// updates in any way and users will not be prompted to reauthenticate.
	IdentityUpdateBehavior IdentityProviderSCIMConfigIdentityUpdateBehavior `json:"identity_update_behavior"`
	// The base URL of Cloudflare's SCIM V2.0 API endpoint.
	SCIMBaseURL string `json:"scim_base_url"`
	// A flag to remove a user's seat in Zero Trust when they have been deprovisioned
	// in the Identity Provider. This cannot be enabled unless user_deprovision is also
	// enabled.
	SeatDeprovision bool `json:"seat_deprovision"`
	// A read-only token generated when the SCIM integration is enabled for the first
	// time. It is redacted on subsequent requests. If you lose this you will need to
	// refresh it at /access/identity_providers/:idpID/refresh_scim_secret.
	Secret string `json:"secret"`
	// A flag to enable revoking a user's session in Access and Gateway when they have
	// been deprovisioned in the Identity Provider.
	UserDeprovision bool                           `json:"user_deprovision"`
	JSON            identityProviderSCIMConfigJSON `json:"-"`
}

// identityProviderSCIMConfigJSON contains the JSON metadata for the struct
// [IdentityProviderSCIMConfig]
type identityProviderSCIMConfigJSON struct {
	Enabled                apijson.Field
	IdentityUpdateBehavior apijson.Field
	SCIMBaseURL            apijson.Field
	SeatDeprovision        apijson.Field
	Secret                 apijson.Field
	UserDeprovision        apijson.Field
	raw                    string
	ExtraFields            map[string]apijson.Field
}

func (r *IdentityProviderSCIMConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderSCIMConfigJSON) RawJSON() string {
	return r.raw
}

// Indicates how a SCIM event updates a user identity used for policy evaluation.
// Use "automatic" to automatically update a user's identity and augment it with
// fields from the SCIM user resource. Use "reauth" to force re-authentication on
// group membership updates, user identity update will only occur after successful
// re-authentication. With "reauth" identities will not contain fields from the
// SCIM user resource. With "no_action" identities will not be changed by SCIM
// updates in any way and users will not be prompted to reauthenticate.
type IdentityProviderSCIMConfigIdentityUpdateBehavior string

const (
	IdentityProviderSCIMConfigIdentityUpdateBehaviorAutomatic IdentityProviderSCIMConfigIdentityUpdateBehavior = "automatic"
	IdentityProviderSCIMConfigIdentityUpdateBehaviorReauth    IdentityProviderSCIMConfigIdentityUpdateBehavior = "reauth"
	IdentityProviderSCIMConfigIdentityUpdateBehaviorNoAction  IdentityProviderSCIMConfigIdentityUpdateBehavior = "no_action"
)

func (r IdentityProviderSCIMConfigIdentityUpdateBehavior) IsKnown() bool {
	switch r {
	case IdentityProviderSCIMConfigIdentityUpdateBehaviorAutomatic, IdentityProviderSCIMConfigIdentityUpdateBehaviorReauth, IdentityProviderSCIMConfigIdentityUpdateBehaviorNoAction:
		return true
	}
	return false
}

// The configuration settings for enabling a System for Cross-Domain Identity
// Management (SCIM) with the identity provider.
type IdentityProviderSCIMConfigParam struct {
	// A flag to enable or disable SCIM for the identity provider.
	Enabled param.Field[bool] `json:"enabled"`
	// Indicates how a SCIM event updates a user identity used for policy evaluation.
	// Use "automatic" to automatically update a user's identity and augment it with
	// fields from the SCIM user resource. Use "reauth" to force re-authentication on
	// group membership updates, user identity update will only occur after successful
	// re-authentication. With "reauth" identities will not contain fields from the
	// SCIM user resource. With "no_action" identities will not be changed by SCIM
	// updates in any way and users will not be prompted to reauthenticate.
	IdentityUpdateBehavior param.Field[IdentityProviderSCIMConfigIdentityUpdateBehavior] `json:"identity_update_behavior"`
	// A flag to remove a user's seat in Zero Trust when they have been deprovisioned
	// in the Identity Provider. This cannot be enabled unless user_deprovision is also
	// enabled.
	SeatDeprovision param.Field[bool] `json:"seat_deprovision"`
	// A flag to enable revoking a user's session in Access and Gateway when they have
	// been deprovisioned in the Identity Provider.
	UserDeprovision param.Field[bool] `json:"user_deprovision"`
}

func (r IdentityProviderSCIMConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The type of identity provider. To determine the value for a specific provider,
// refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderType string

const (
	IdentityProviderTypeOnetimepin IdentityProviderType = "onetimepin"
	IdentityProviderTypeAzureAD    IdentityProviderType = "azureAD"
	IdentityProviderTypeSAML       IdentityProviderType = "saml"
	IdentityProviderTypeCentrify   IdentityProviderType = "centrify"
	IdentityProviderTypeFacebook   IdentityProviderType = "facebook"
	IdentityProviderTypeGitHub     IdentityProviderType = "github"
	IdentityProviderTypeGoogleApps IdentityProviderType = "google-apps"
	IdentityProviderTypeGoogle     IdentityProviderType = "google"
	IdentityProviderTypeLinkedin   IdentityProviderType = "linkedin"
	IdentityProviderTypeOIDC       IdentityProviderType = "oidc"
	IdentityProviderTypeDuo        IdentityProviderType = "duo"
	IdentityProviderTypeOkta       IdentityProviderType = "okta"
	IdentityProviderTypeOnelogin   IdentityProviderType = "onelogin"
	IdentityProviderTypePingone    IdentityProviderType = "pingone"
	IdentityProviderTypeYandex     IdentityProviderType = "yandex"
	IdentityProviderTypeCloudflare IdentityProviderType = "cloudflare"
	IdentityProviderTypePasskeys   IdentityProviderType = "passkeys"
)

func (r IdentityProviderType) IsKnown() bool {
	switch r {
	case IdentityProviderTypeOnetimepin, IdentityProviderTypeAzureAD, IdentityProviderTypeSAML, IdentityProviderTypeCentrify, IdentityProviderTypeFacebook, IdentityProviderTypeGitHub, IdentityProviderTypeGoogleApps, IdentityProviderTypeGoogle, IdentityProviderTypeLinkedin, IdentityProviderTypeOIDC, IdentityProviderTypeDuo, IdentityProviderTypeOkta, IdentityProviderTypeOnelogin, IdentityProviderTypePingone, IdentityProviderTypeYandex, IdentityProviderTypeCloudflare, IdentityProviderTypePasskeys:
		return true
	}
	return false
}

type IdentityProviderListResponse struct {
	// This field can have the runtime type of [AzureADConfig],
	// [IdentityProviderListResponseAccessCentrifyConfig], [GenericOAuthConfig],
	// [IdentityProviderListResponseAccessGoogleConfig],
	// [IdentityProviderListResponseAccessGoogleAppsConfig],
	// [IdentityProviderListResponseAccessOIDCConfig],
	// [IdentityProviderListResponseAccessDuoConfig],
	// [IdentityProviderListResponseAccessOktaConfig],
	// [IdentityProviderListResponseAccessOneloginConfig],
	// [IdentityProviderListResponseAccessPingoneConfig],
	// [IdentityProviderListResponseAccessSAMLConfig],
	// [IdentityProviderListResponseAccessOnetimepinConfig],
	// [IdentityProviderListResponseAccessCloudflareConfig],
	// [IdentityProviderListResponseAccessPasskeysConfig].
	Config interface{} `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// This field can have the runtime type of [AzureADSAMLCertificateSet],
	// [IdentityProviderListResponseAccessCentrifySAMLCertificateSet],
	// [IdentityProviderListResponseAccessFacebookSAMLCertificateSet],
	// [IdentityProviderListResponseAccessGitHubSAMLCertificateSet],
	// [IdentityProviderListResponseAccessGoogleSAMLCertificateSet],
	// [IdentityProviderListResponseAccessGoogleAppsSAMLCertificateSet],
	// [IdentityProviderListResponseAccessLinkedinSAMLCertificateSet],
	// [IdentityProviderListResponseAccessOIDCSAMLCertificateSet],
	// [IdentityProviderListResponseAccessDuoSAMLCertificateSet],
	// [IdentityProviderListResponseAccessOktaSAMLCertificateSet],
	// [IdentityProviderListResponseAccessOneloginSAMLCertificateSet],
	// [IdentityProviderListResponseAccessPingoneSAMLCertificateSet],
	// [IdentityProviderListResponseAccessSAMLSAMLCertificateSet],
	// [IdentityProviderListResponseAccessYandexSAMLCertificateSet],
	// [IdentityProviderListResponseAccessOnetimepinSAMLCertificateSet],
	// [IdentityProviderListResponseAccessCloudflareSAMLCertificateSet],
	// [IdentityProviderListResponseAccessPasskeysSAMLCertificateSet].
	SAMLCertificateSet interface{} `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig       `json:"scim_config"`
	JSON       identityProviderListResponseJSON `json:"-"`
	union      IdentityProviderListResponseUnion
}

// identityProviderListResponseJSON contains the JSON metadata for the struct
// [IdentityProviderListResponse]
type identityProviderListResponseJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r identityProviderListResponseJSON) RawJSON() string {
	return r.raw
}

func (r *IdentityProviderListResponse) UnmarshalJSON(data []byte) (err error) {
	*r = IdentityProviderListResponse{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [IdentityProviderListResponseUnion] interface which you can
// cast to the specific types for more type safety.
//
// Possible runtime types of the union are [AzureAD],
// [IdentityProviderListResponseAccessCentrify],
// [IdentityProviderListResponseAccessFacebook],
// [IdentityProviderListResponseAccessGitHub],
// [IdentityProviderListResponseAccessGoogle],
// [IdentityProviderListResponseAccessGoogleApps],
// [IdentityProviderListResponseAccessLinkedin],
// [IdentityProviderListResponseAccessOIDC],
// [IdentityProviderListResponseAccessDuo],
// [IdentityProviderListResponseAccessOkta],
// [IdentityProviderListResponseAccessOnelogin],
// [IdentityProviderListResponseAccessPingone],
// [IdentityProviderListResponseAccessSAML],
// [IdentityProviderListResponseAccessYandex],
// [IdentityProviderListResponseAccessOnetimepin],
// [IdentityProviderListResponseAccessCloudflare],
// [IdentityProviderListResponseAccessPasskeys].
func (r IdentityProviderListResponse) AsUnion() IdentityProviderListResponseUnion {
	return r.union
}

// Union satisfied by [AzureAD], [IdentityProviderListResponseAccessCentrify],
// [IdentityProviderListResponseAccessFacebook],
// [IdentityProviderListResponseAccessGitHub],
// [IdentityProviderListResponseAccessGoogle],
// [IdentityProviderListResponseAccessGoogleApps],
// [IdentityProviderListResponseAccessLinkedin],
// [IdentityProviderListResponseAccessOIDC],
// [IdentityProviderListResponseAccessDuo],
// [IdentityProviderListResponseAccessOkta],
// [IdentityProviderListResponseAccessOnelogin],
// [IdentityProviderListResponseAccessPingone],
// [IdentityProviderListResponseAccessSAML],
// [IdentityProviderListResponseAccessYandex],
// [IdentityProviderListResponseAccessOnetimepin],
// [IdentityProviderListResponseAccessCloudflare] or
// [IdentityProviderListResponseAccessPasskeys].
type IdentityProviderListResponseUnion interface {
	implementsIdentityProviderListResponse()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*IdentityProviderListResponseUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(AzureAD{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderListResponseAccessCentrify{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderListResponseAccessFacebook{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderListResponseAccessGitHub{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderListResponseAccessGoogle{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderListResponseAccessGoogleApps{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderListResponseAccessLinkedin{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderListResponseAccessOIDC{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderListResponseAccessDuo{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderListResponseAccessOkta{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderListResponseAccessOnelogin{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderListResponseAccessPingone{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderListResponseAccessSAML{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderListResponseAccessYandex{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderListResponseAccessOnetimepin{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderListResponseAccessCloudflare{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IdentityProviderListResponseAccessPasskeys{}),
		},
	)
}

type IdentityProviderListResponseAccessCentrify struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderListResponseAccessCentrifyConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderListResponseAccessCentrifySAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig                     `json:"scim_config"`
	JSON       identityProviderListResponseAccessCentrifyJSON `json:"-"`
}

// identityProviderListResponseAccessCentrifyJSON contains the JSON metadata for
// the struct [IdentityProviderListResponseAccessCentrify]
type identityProviderListResponseAccessCentrifyJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessCentrify) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessCentrifyJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderListResponseAccessCentrify) implementsIdentityProviderListResponse() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderListResponseAccessCentrifyConfig struct {
	// Your centrify account url
	CentrifyAccount string `json:"centrify_account"`
	// Your centrify app id
	CentrifyAppID string `json:"centrify_app_id"`
	// Custom claims
	Claims []string `json:"claims"`
	// Your OAuth Client ID
	ClientID string `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret string `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName string                                               `json:"email_claim_name"`
	JSON           identityProviderListResponseAccessCentrifyConfigJSON `json:"-"`
}

// identityProviderListResponseAccessCentrifyConfigJSON contains the JSON metadata
// for the struct [IdentityProviderListResponseAccessCentrifyConfig]
type identityProviderListResponseAccessCentrifyConfigJSON struct {
	CentrifyAccount apijson.Field
	CentrifyAppID   apijson.Field
	Claims          apijson.Field
	ClientID        apijson.Field
	ClientSecret    apijson.Field
	EmailClaimName  apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessCentrifyConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessCentrifyConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderListResponseAccessCentrifySAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderListResponseAccessCentrifySAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                                      `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderListResponseAccessCentrifySAMLCertificateSetJSON `json:"-"`
}

// identityProviderListResponseAccessCentrifySAMLCertificateSetJSON contains the
// JSON metadata for the struct
// [IdentityProviderListResponseAccessCentrifySAMLCertificateSet]
type identityProviderListResponseAccessCentrifySAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessCentrifySAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessCentrifySAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderListResponseAccessCentrifySAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                             `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderListResponseAccessCentrifySAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderListResponseAccessCentrifySAMLCertificateSetCurrentCertificateJSON
// contains the JSON metadata for the struct
// [IdentityProviderListResponseAccessCentrifySAMLCertificateSetCurrentCertificate]
type identityProviderListResponseAccessCentrifySAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessCentrifySAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessCentrifySAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderListResponseAccessFacebook struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config GenericOAuthConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderListResponseAccessFacebookSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig                     `json:"scim_config"`
	JSON       identityProviderListResponseAccessFacebookJSON `json:"-"`
}

// identityProviderListResponseAccessFacebookJSON contains the JSON metadata for
// the struct [IdentityProviderListResponseAccessFacebook]
type identityProviderListResponseAccessFacebookJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessFacebook) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessFacebookJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderListResponseAccessFacebook) implementsIdentityProviderListResponse() {}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderListResponseAccessFacebookSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderListResponseAccessFacebookSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                                      `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderListResponseAccessFacebookSAMLCertificateSetJSON `json:"-"`
}

// identityProviderListResponseAccessFacebookSAMLCertificateSetJSON contains the
// JSON metadata for the struct
// [IdentityProviderListResponseAccessFacebookSAMLCertificateSet]
type identityProviderListResponseAccessFacebookSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessFacebookSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessFacebookSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderListResponseAccessFacebookSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                             `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderListResponseAccessFacebookSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderListResponseAccessFacebookSAMLCertificateSetCurrentCertificateJSON
// contains the JSON metadata for the struct
// [IdentityProviderListResponseAccessFacebookSAMLCertificateSetCurrentCertificate]
type identityProviderListResponseAccessFacebookSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessFacebookSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessFacebookSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderListResponseAccessGitHub struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config GenericOAuthConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderListResponseAccessGitHubSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig                   `json:"scim_config"`
	JSON       identityProviderListResponseAccessGitHubJSON `json:"-"`
}

// identityProviderListResponseAccessGitHubJSON contains the JSON metadata for the
// struct [IdentityProviderListResponseAccessGitHub]
type identityProviderListResponseAccessGitHubJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessGitHub) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessGitHubJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderListResponseAccessGitHub) implementsIdentityProviderListResponse() {}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderListResponseAccessGitHubSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderListResponseAccessGitHubSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                                    `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderListResponseAccessGitHubSAMLCertificateSetJSON `json:"-"`
}

// identityProviderListResponseAccessGitHubSAMLCertificateSetJSON contains the JSON
// metadata for the struct
// [IdentityProviderListResponseAccessGitHubSAMLCertificateSet]
type identityProviderListResponseAccessGitHubSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessGitHubSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessGitHubSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderListResponseAccessGitHubSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                           `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderListResponseAccessGitHubSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderListResponseAccessGitHubSAMLCertificateSetCurrentCertificateJSON
// contains the JSON metadata for the struct
// [IdentityProviderListResponseAccessGitHubSAMLCertificateSetCurrentCertificate]
type identityProviderListResponseAccessGitHubSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessGitHubSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessGitHubSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderListResponseAccessGoogle struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderListResponseAccessGoogleConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderListResponseAccessGoogleSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig                   `json:"scim_config"`
	JSON       identityProviderListResponseAccessGoogleJSON `json:"-"`
}

// identityProviderListResponseAccessGoogleJSON contains the JSON metadata for the
// struct [IdentityProviderListResponseAccessGoogle]
type identityProviderListResponseAccessGoogleJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessGoogle) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessGoogleJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderListResponseAccessGoogle) implementsIdentityProviderListResponse() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderListResponseAccessGoogleConfig struct {
	// Custom claims
	Claims []string `json:"claims"`
	// Your OAuth Client ID
	ClientID string `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret string `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName string                                             `json:"email_claim_name"`
	JSON           identityProviderListResponseAccessGoogleConfigJSON `json:"-"`
}

// identityProviderListResponseAccessGoogleConfigJSON contains the JSON metadata
// for the struct [IdentityProviderListResponseAccessGoogleConfig]
type identityProviderListResponseAccessGoogleConfigJSON struct {
	Claims         apijson.Field
	ClientID       apijson.Field
	ClientSecret   apijson.Field
	EmailClaimName apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessGoogleConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessGoogleConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderListResponseAccessGoogleSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderListResponseAccessGoogleSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                                    `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderListResponseAccessGoogleSAMLCertificateSetJSON `json:"-"`
}

// identityProviderListResponseAccessGoogleSAMLCertificateSetJSON contains the JSON
// metadata for the struct
// [IdentityProviderListResponseAccessGoogleSAMLCertificateSet]
type identityProviderListResponseAccessGoogleSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessGoogleSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessGoogleSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderListResponseAccessGoogleSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                           `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderListResponseAccessGoogleSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderListResponseAccessGoogleSAMLCertificateSetCurrentCertificateJSON
// contains the JSON metadata for the struct
// [IdentityProviderListResponseAccessGoogleSAMLCertificateSetCurrentCertificate]
type identityProviderListResponseAccessGoogleSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessGoogleSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessGoogleSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderListResponseAccessGoogleApps struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderListResponseAccessGoogleAppsConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderListResponseAccessGoogleAppsSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig                       `json:"scim_config"`
	JSON       identityProviderListResponseAccessGoogleAppsJSON `json:"-"`
}

// identityProviderListResponseAccessGoogleAppsJSON contains the JSON metadata for
// the struct [IdentityProviderListResponseAccessGoogleApps]
type identityProviderListResponseAccessGoogleAppsJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessGoogleApps) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessGoogleAppsJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderListResponseAccessGoogleApps) implementsIdentityProviderListResponse() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderListResponseAccessGoogleAppsConfig struct {
	// Your companies TLD
	AppsDomain string `json:"apps_domain"`
	// Custom claims
	Claims []string `json:"claims"`
	// Your OAuth Client ID
	ClientID string `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret string `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName string `json:"email_claim_name"`
	// Configures the prompt behavior for Google authentication.
	Prompt IdentityProviderListResponseAccessGoogleAppsConfigPrompt `json:"prompt"`
	// Whether to use a previously authenticated Access email as a Google login hint
	// when exactly one email matches the Workspace domain.
	UseLoginHint bool                                                   `json:"use_login_hint"`
	JSON         identityProviderListResponseAccessGoogleAppsConfigJSON `json:"-"`
}

// identityProviderListResponseAccessGoogleAppsConfigJSON contains the JSON
// metadata for the struct [IdentityProviderListResponseAccessGoogleAppsConfig]
type identityProviderListResponseAccessGoogleAppsConfigJSON struct {
	AppsDomain     apijson.Field
	Claims         apijson.Field
	ClientID       apijson.Field
	ClientSecret   apijson.Field
	EmailClaimName apijson.Field
	Prompt         apijson.Field
	UseLoginHint   apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessGoogleAppsConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessGoogleAppsConfigJSON) RawJSON() string {
	return r.raw
}

// Configures the prompt behavior for Google authentication.
type IdentityProviderListResponseAccessGoogleAppsConfigPrompt string

const (
	IdentityProviderListResponseAccessGoogleAppsConfigPromptNone          IdentityProviderListResponseAccessGoogleAppsConfigPrompt = "none"
	IdentityProviderListResponseAccessGoogleAppsConfigPromptConsent       IdentityProviderListResponseAccessGoogleAppsConfigPrompt = "consent"
	IdentityProviderListResponseAccessGoogleAppsConfigPromptSelectAccount IdentityProviderListResponseAccessGoogleAppsConfigPrompt = "select_account"
)

func (r IdentityProviderListResponseAccessGoogleAppsConfigPrompt) IsKnown() bool {
	switch r {
	case IdentityProviderListResponseAccessGoogleAppsConfigPromptNone, IdentityProviderListResponseAccessGoogleAppsConfigPromptConsent, IdentityProviderListResponseAccessGoogleAppsConfigPromptSelectAccount:
		return true
	}
	return false
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderListResponseAccessGoogleAppsSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderListResponseAccessGoogleAppsSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                                        `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderListResponseAccessGoogleAppsSAMLCertificateSetJSON `json:"-"`
}

// identityProviderListResponseAccessGoogleAppsSAMLCertificateSetJSON contains the
// JSON metadata for the struct
// [IdentityProviderListResponseAccessGoogleAppsSAMLCertificateSet]
type identityProviderListResponseAccessGoogleAppsSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessGoogleAppsSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessGoogleAppsSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderListResponseAccessGoogleAppsSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                               `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderListResponseAccessGoogleAppsSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderListResponseAccessGoogleAppsSAMLCertificateSetCurrentCertificateJSON
// contains the JSON metadata for the struct
// [IdentityProviderListResponseAccessGoogleAppsSAMLCertificateSetCurrentCertificate]
type identityProviderListResponseAccessGoogleAppsSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessGoogleAppsSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessGoogleAppsSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderListResponseAccessLinkedin struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config GenericOAuthConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderListResponseAccessLinkedinSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig                     `json:"scim_config"`
	JSON       identityProviderListResponseAccessLinkedinJSON `json:"-"`
}

// identityProviderListResponseAccessLinkedinJSON contains the JSON metadata for
// the struct [IdentityProviderListResponseAccessLinkedin]
type identityProviderListResponseAccessLinkedinJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessLinkedin) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessLinkedinJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderListResponseAccessLinkedin) implementsIdentityProviderListResponse() {}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderListResponseAccessLinkedinSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderListResponseAccessLinkedinSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                                      `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderListResponseAccessLinkedinSAMLCertificateSetJSON `json:"-"`
}

// identityProviderListResponseAccessLinkedinSAMLCertificateSetJSON contains the
// JSON metadata for the struct
// [IdentityProviderListResponseAccessLinkedinSAMLCertificateSet]
type identityProviderListResponseAccessLinkedinSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessLinkedinSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessLinkedinSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderListResponseAccessLinkedinSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                             `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderListResponseAccessLinkedinSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderListResponseAccessLinkedinSAMLCertificateSetCurrentCertificateJSON
// contains the JSON metadata for the struct
// [IdentityProviderListResponseAccessLinkedinSAMLCertificateSetCurrentCertificate]
type identityProviderListResponseAccessLinkedinSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessLinkedinSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessLinkedinSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderListResponseAccessOIDC struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderListResponseAccessOIDCConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderListResponseAccessOIDCSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig                 `json:"scim_config"`
	JSON       identityProviderListResponseAccessOIDCJSON `json:"-"`
}

// identityProviderListResponseAccessOIDCJSON contains the JSON metadata for the
// struct [IdentityProviderListResponseAccessOIDC]
type identityProviderListResponseAccessOIDCJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessOIDC) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessOIDCJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderListResponseAccessOIDC) implementsIdentityProviderListResponse() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderListResponseAccessOIDCConfig struct {
	// The authorization_endpoint URL of your IdP
	AuthURL string `json:"auth_url"`
	// The jwks_uri endpoint of your IdP to allow the IdP keys to sign the tokens
	CERTsURL string `json:"certs_url"`
	// Custom claims
	Claims []string `json:"claims"`
	// Your OAuth Client ID
	ClientID string `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret string `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName string `json:"email_claim_name"`
	// Enable Proof Key for Code Exchange (PKCE)
	PKCEEnabled bool `json:"pkce_enabled"`
	// OAuth scopes
	Scopes []string `json:"scopes"`
	// The token_endpoint URL of your IdP. Updates that change its origin (scheme,
	// host, or port) require client_secret in the request. Path-only changes do not
	// require client_secret.
	TokenURL string                                           `json:"token_url"`
	JSON     identityProviderListResponseAccessOIDCConfigJSON `json:"-"`
}

// identityProviderListResponseAccessOIDCConfigJSON contains the JSON metadata for
// the struct [IdentityProviderListResponseAccessOIDCConfig]
type identityProviderListResponseAccessOIDCConfigJSON struct {
	AuthURL        apijson.Field
	CERTsURL       apijson.Field
	Claims         apijson.Field
	ClientID       apijson.Field
	ClientSecret   apijson.Field
	EmailClaimName apijson.Field
	PKCEEnabled    apijson.Field
	Scopes         apijson.Field
	TokenURL       apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessOIDCConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessOIDCConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderListResponseAccessOIDCSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderListResponseAccessOIDCSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                                  `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderListResponseAccessOidcsamlCertificateSetJSON `json:"-"`
}

// identityProviderListResponseAccessOidcsamlCertificateSetJSON contains the JSON
// metadata for the struct
// [IdentityProviderListResponseAccessOIDCSAMLCertificateSet]
type identityProviderListResponseAccessOidcsamlCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessOIDCSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessOidcsamlCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderListResponseAccessOIDCSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                         `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderListResponseAccessOidcsamlCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderListResponseAccessOidcsamlCertificateSetCurrentCertificateJSON
// contains the JSON metadata for the struct
// [IdentityProviderListResponseAccessOIDCSAMLCertificateSetCurrentCertificate]
type identityProviderListResponseAccessOidcsamlCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessOIDCSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessOidcsamlCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderListResponseAccessDuo struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderListResponseAccessDuoConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderListResponseAccessDuoSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig                `json:"scim_config"`
	JSON       identityProviderListResponseAccessDuoJSON `json:"-"`
}

// identityProviderListResponseAccessDuoJSON contains the JSON metadata for the
// struct [IdentityProviderListResponseAccessDuo]
type identityProviderListResponseAccessDuoJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessDuo) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessDuoJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderListResponseAccessDuo) implementsIdentityProviderListResponse() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderListResponseAccessDuoConfig struct {
	// The client ID from the Duo Generic OIDC Relying Party metadata.
	ClientID string `json:"client_id"`
	// The client secret from the Duo Generic OIDC Relying Party metadata.
	ClientSecret string `json:"client_secret"`
	// The issuer URL from the Duo Generic OIDC Relying Party metadata.
	IssuerURL string                                          `json:"issuer_url" format:"uri"`
	JSON      identityProviderListResponseAccessDuoConfigJSON `json:"-"`
}

// identityProviderListResponseAccessDuoConfigJSON contains the JSON metadata for
// the struct [IdentityProviderListResponseAccessDuoConfig]
type identityProviderListResponseAccessDuoConfigJSON struct {
	ClientID     apijson.Field
	ClientSecret apijson.Field
	IssuerURL    apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessDuoConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessDuoConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderListResponseAccessDuoSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderListResponseAccessDuoSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                                 `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderListResponseAccessDuoSAMLCertificateSetJSON `json:"-"`
}

// identityProviderListResponseAccessDuoSAMLCertificateSetJSON contains the JSON
// metadata for the struct
// [IdentityProviderListResponseAccessDuoSAMLCertificateSet]
type identityProviderListResponseAccessDuoSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessDuoSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessDuoSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderListResponseAccessDuoSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                        `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderListResponseAccessDuoSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderListResponseAccessDuoSAMLCertificateSetCurrentCertificateJSON
// contains the JSON metadata for the struct
// [IdentityProviderListResponseAccessDuoSAMLCertificateSetCurrentCertificate]
type identityProviderListResponseAccessDuoSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessDuoSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessDuoSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderListResponseAccessOkta struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderListResponseAccessOktaConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderListResponseAccessOktaSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig                 `json:"scim_config"`
	JSON       identityProviderListResponseAccessOktaJSON `json:"-"`
}

// identityProviderListResponseAccessOktaJSON contains the JSON metadata for the
// struct [IdentityProviderListResponseAccessOkta]
type identityProviderListResponseAccessOktaJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessOkta) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessOktaJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderListResponseAccessOkta) implementsIdentityProviderListResponse() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderListResponseAccessOktaConfig struct {
	// Your okta authorization server id
	AuthorizationServerID string `json:"authorization_server_id"`
	// Custom claims
	Claims []string `json:"claims"`
	// Your OAuth Client ID
	ClientID string `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret string `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName string `json:"email_claim_name"`
	// Your okta account url
	OktaAccount string                                           `json:"okta_account"`
	JSON        identityProviderListResponseAccessOktaConfigJSON `json:"-"`
}

// identityProviderListResponseAccessOktaConfigJSON contains the JSON metadata for
// the struct [IdentityProviderListResponseAccessOktaConfig]
type identityProviderListResponseAccessOktaConfigJSON struct {
	AuthorizationServerID apijson.Field
	Claims                apijson.Field
	ClientID              apijson.Field
	ClientSecret          apijson.Field
	EmailClaimName        apijson.Field
	OktaAccount           apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessOktaConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessOktaConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderListResponseAccessOktaSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderListResponseAccessOktaSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                                  `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderListResponseAccessOktaSAMLCertificateSetJSON `json:"-"`
}

// identityProviderListResponseAccessOktaSAMLCertificateSetJSON contains the JSON
// metadata for the struct
// [IdentityProviderListResponseAccessOktaSAMLCertificateSet]
type identityProviderListResponseAccessOktaSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessOktaSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessOktaSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderListResponseAccessOktaSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                         `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderListResponseAccessOktaSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderListResponseAccessOktaSAMLCertificateSetCurrentCertificateJSON
// contains the JSON metadata for the struct
// [IdentityProviderListResponseAccessOktaSAMLCertificateSetCurrentCertificate]
type identityProviderListResponseAccessOktaSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessOktaSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessOktaSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderListResponseAccessOnelogin struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderListResponseAccessOneloginConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderListResponseAccessOneloginSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig                     `json:"scim_config"`
	JSON       identityProviderListResponseAccessOneloginJSON `json:"-"`
}

// identityProviderListResponseAccessOneloginJSON contains the JSON metadata for
// the struct [IdentityProviderListResponseAccessOnelogin]
type identityProviderListResponseAccessOneloginJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessOnelogin) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessOneloginJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderListResponseAccessOnelogin) implementsIdentityProviderListResponse() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderListResponseAccessOneloginConfig struct {
	// Custom claims
	Claims []string `json:"claims"`
	// Your OAuth Client ID
	ClientID string `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret string `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName string `json:"email_claim_name"`
	// Your OneLogin account url
	OneloginAccount string                                               `json:"onelogin_account"`
	JSON            identityProviderListResponseAccessOneloginConfigJSON `json:"-"`
}

// identityProviderListResponseAccessOneloginConfigJSON contains the JSON metadata
// for the struct [IdentityProviderListResponseAccessOneloginConfig]
type identityProviderListResponseAccessOneloginConfigJSON struct {
	Claims          apijson.Field
	ClientID        apijson.Field
	ClientSecret    apijson.Field
	EmailClaimName  apijson.Field
	OneloginAccount apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessOneloginConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessOneloginConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderListResponseAccessOneloginSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderListResponseAccessOneloginSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                                      `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderListResponseAccessOneloginSAMLCertificateSetJSON `json:"-"`
}

// identityProviderListResponseAccessOneloginSAMLCertificateSetJSON contains the
// JSON metadata for the struct
// [IdentityProviderListResponseAccessOneloginSAMLCertificateSet]
type identityProviderListResponseAccessOneloginSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessOneloginSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessOneloginSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderListResponseAccessOneloginSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                             `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderListResponseAccessOneloginSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderListResponseAccessOneloginSAMLCertificateSetCurrentCertificateJSON
// contains the JSON metadata for the struct
// [IdentityProviderListResponseAccessOneloginSAMLCertificateSetCurrentCertificate]
type identityProviderListResponseAccessOneloginSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessOneloginSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessOneloginSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderListResponseAccessPingone struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderListResponseAccessPingoneConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderListResponseAccessPingoneSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig                    `json:"scim_config"`
	JSON       identityProviderListResponseAccessPingoneJSON `json:"-"`
}

// identityProviderListResponseAccessPingoneJSON contains the JSON metadata for the
// struct [IdentityProviderListResponseAccessPingone]
type identityProviderListResponseAccessPingoneJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessPingone) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessPingoneJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderListResponseAccessPingone) implementsIdentityProviderListResponse() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderListResponseAccessPingoneConfig struct {
	// Custom claims
	Claims []string `json:"claims"`
	// Your OAuth Client ID
	ClientID string `json:"client_id"`
	// Your OAuth Client Secret
	ClientSecret string `json:"client_secret"`
	// The claim name for email in the id_token response.
	EmailClaimName string `json:"email_claim_name"`
	// Your PingOne environment identifier
	PingEnvID string                                              `json:"ping_env_id"`
	JSON      identityProviderListResponseAccessPingoneConfigJSON `json:"-"`
}

// identityProviderListResponseAccessPingoneConfigJSON contains the JSON metadata
// for the struct [IdentityProviderListResponseAccessPingoneConfig]
type identityProviderListResponseAccessPingoneConfigJSON struct {
	Claims         apijson.Field
	ClientID       apijson.Field
	ClientSecret   apijson.Field
	EmailClaimName apijson.Field
	PingEnvID      apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessPingoneConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessPingoneConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderListResponseAccessPingoneSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderListResponseAccessPingoneSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                                     `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderListResponseAccessPingoneSAMLCertificateSetJSON `json:"-"`
}

// identityProviderListResponseAccessPingoneSAMLCertificateSetJSON contains the
// JSON metadata for the struct
// [IdentityProviderListResponseAccessPingoneSAMLCertificateSet]
type identityProviderListResponseAccessPingoneSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessPingoneSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessPingoneSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderListResponseAccessPingoneSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                            `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderListResponseAccessPingoneSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderListResponseAccessPingoneSAMLCertificateSetCurrentCertificateJSON
// contains the JSON metadata for the struct
// [IdentityProviderListResponseAccessPingoneSAMLCertificateSetCurrentCertificate]
type identityProviderListResponseAccessPingoneSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessPingoneSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessPingoneSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderListResponseAccessSAML struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderListResponseAccessSAMLConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderListResponseAccessSAMLSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig                 `json:"scim_config"`
	JSON       identityProviderListResponseAccessSAMLJSON `json:"-"`
}

// identityProviderListResponseAccessSAMLJSON contains the JSON metadata for the
// struct [IdentityProviderListResponseAccessSAML]
type identityProviderListResponseAccessSAMLJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessSAML) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessSAMLJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderListResponseAccessSAML) implementsIdentityProviderListResponse() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderListResponseAccessSAMLConfig struct {
	// A list of SAML attribute names that will be added to your signed JWT token and
	// can be used in SAML policy rules.
	Attributes []string `json:"attributes"`
	// The attribute name for email in the SAML response.
	EmailAttributeName string `json:"email_attribute_name"`
	// Enable SAML assertion encryption. When enabled, the Identity Provider will
	// encrypt SAML assertions using the certificate from the assigned certificate set.
	//
	// To enable encryption:
	//
	// 1. Create a certificate set via POST to
	//    `/identity_providers/{id}/saml_certificate`
	// 2. Set this field to `true` and include `saml_certificate_set_id` in the PUT
	//    request
	// 3. Configure the public certificate in your external Identity Provider
	//
	// Note: Requires `saml_certificate_set_id` to be set when `true`.
	EnableEncryption bool `json:"enable_encryption"`
	// Asks the IdP to reauthenticate the user for each SAML authentication request.
	ForceAuthn bool `json:"force_authn"`
	// Add a list of attribute names that will be returned in the response header from
	// the Access callback.
	HeaderAttributes []IdentityProviderListResponseAccessSAMLConfigHeaderAttribute `json:"header_attributes"`
	// X509 certificate to verify the signature in the SAML authentication response.
	// Mutually exclusive with `metadata_url`.
	IdPPublicCERTs []string `json:"idp_public_certs"`
	// IdP Entity ID or Issuer URL
	IssuerURL string `json:"issuer_url"`
	// The maximum URL length the IdP accepts for the SSO redirect URL. When the
	// constructed SSO URL would exceed this length, the RelayState is stored
	// server-side and a short nonce is passed to the IdP instead. Set this if your IdP
	// enforces a URL length limit.
	MaxSSOURLLength int64 `json:"max_sso_url_length"`
	// HTTPS URL of the IdP's SAML metadata document from which Access reads the
	// signing certificates used to verify SAML authentication responses. Mutually
	// exclusive with `idp_public_certs`.
	MetadataURL string `json:"metadata_url" format:"uri"`
	// Sign the SAML authentication request with Access credentials. To verify the
	// signature, use the public key from the Access certs endpoints.
	SignRequest bool `json:"sign_request"`
	// URL to send the SAML authentication requests to
	SSOTargetURL string                                           `json:"sso_target_url"`
	JSON         identityProviderListResponseAccessSAMLConfigJSON `json:"-"`
}

// identityProviderListResponseAccessSAMLConfigJSON contains the JSON metadata for
// the struct [IdentityProviderListResponseAccessSAMLConfig]
type identityProviderListResponseAccessSAMLConfigJSON struct {
	Attributes         apijson.Field
	EmailAttributeName apijson.Field
	EnableEncryption   apijson.Field
	ForceAuthn         apijson.Field
	HeaderAttributes   apijson.Field
	IdPPublicCERTs     apijson.Field
	IssuerURL          apijson.Field
	MaxSSOURLLength    apijson.Field
	MetadataURL        apijson.Field
	SignRequest        apijson.Field
	SSOTargetURL       apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessSAMLConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessSAMLConfigJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderListResponseAccessSAMLConfigHeaderAttribute struct {
	// attribute name from the IDP
	AttributeName string `json:"attribute_name"`
	// header that will be added on the request to the origin
	HeaderName string                                                          `json:"header_name"`
	JSON       identityProviderListResponseAccessSAMLConfigHeaderAttributeJSON `json:"-"`
}

// identityProviderListResponseAccessSAMLConfigHeaderAttributeJSON contains the
// JSON metadata for the struct
// [IdentityProviderListResponseAccessSAMLConfigHeaderAttribute]
type identityProviderListResponseAccessSAMLConfigHeaderAttributeJSON struct {
	AttributeName apijson.Field
	HeaderName    apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessSAMLConfigHeaderAttribute) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessSAMLConfigHeaderAttributeJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderListResponseAccessSAMLSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderListResponseAccessSAMLSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                                  `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderListResponseAccessSamlsamlCertificateSetJSON `json:"-"`
}

// identityProviderListResponseAccessSamlsamlCertificateSetJSON contains the JSON
// metadata for the struct
// [IdentityProviderListResponseAccessSAMLSAMLCertificateSet]
type identityProviderListResponseAccessSamlsamlCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessSAMLSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessSamlsamlCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderListResponseAccessSAMLSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                         `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderListResponseAccessSamlsamlCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderListResponseAccessSamlsamlCertificateSetCurrentCertificateJSON
// contains the JSON metadata for the struct
// [IdentityProviderListResponseAccessSAMLSAMLCertificateSetCurrentCertificate]
type identityProviderListResponseAccessSamlsamlCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessSAMLSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessSamlsamlCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderListResponseAccessYandex struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config GenericOAuthConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderListResponseAccessYandexSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig                   `json:"scim_config"`
	JSON       identityProviderListResponseAccessYandexJSON `json:"-"`
}

// identityProviderListResponseAccessYandexJSON contains the JSON metadata for the
// struct [IdentityProviderListResponseAccessYandex]
type identityProviderListResponseAccessYandexJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessYandex) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessYandexJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderListResponseAccessYandex) implementsIdentityProviderListResponse() {}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderListResponseAccessYandexSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderListResponseAccessYandexSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                                    `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderListResponseAccessYandexSAMLCertificateSetJSON `json:"-"`
}

// identityProviderListResponseAccessYandexSAMLCertificateSetJSON contains the JSON
// metadata for the struct
// [IdentityProviderListResponseAccessYandexSAMLCertificateSet]
type identityProviderListResponseAccessYandexSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessYandexSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessYandexSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderListResponseAccessYandexSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                           `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderListResponseAccessYandexSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderListResponseAccessYandexSAMLCertificateSetCurrentCertificateJSON
// contains the JSON metadata for the struct
// [IdentityProviderListResponseAccessYandexSAMLCertificateSetCurrentCertificate]
type identityProviderListResponseAccessYandexSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessYandexSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessYandexSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderListResponseAccessOnetimepin struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderListResponseAccessOnetimepinConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderListResponseAccessOnetimepinSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig                       `json:"scim_config"`
	JSON       identityProviderListResponseAccessOnetimepinJSON `json:"-"`
}

// identityProviderListResponseAccessOnetimepinJSON contains the JSON metadata for
// the struct [IdentityProviderListResponseAccessOnetimepin]
type identityProviderListResponseAccessOnetimepinJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessOnetimepin) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessOnetimepinJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderListResponseAccessOnetimepin) implementsIdentityProviderListResponse() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderListResponseAccessOnetimepinConfig struct {
	RedirectURL string                                                 `json:"redirect_url"`
	JSON        identityProviderListResponseAccessOnetimepinConfigJSON `json:"-"`
}

// identityProviderListResponseAccessOnetimepinConfigJSON contains the JSON
// metadata for the struct [IdentityProviderListResponseAccessOnetimepinConfig]
type identityProviderListResponseAccessOnetimepinConfigJSON struct {
	RedirectURL apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessOnetimepinConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessOnetimepinConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderListResponseAccessOnetimepinSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderListResponseAccessOnetimepinSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                                        `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderListResponseAccessOnetimepinSAMLCertificateSetJSON `json:"-"`
}

// identityProviderListResponseAccessOnetimepinSAMLCertificateSetJSON contains the
// JSON metadata for the struct
// [IdentityProviderListResponseAccessOnetimepinSAMLCertificateSet]
type identityProviderListResponseAccessOnetimepinSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessOnetimepinSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessOnetimepinSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderListResponseAccessOnetimepinSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                               `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderListResponseAccessOnetimepinSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderListResponseAccessOnetimepinSAMLCertificateSetCurrentCertificateJSON
// contains the JSON metadata for the struct
// [IdentityProviderListResponseAccessOnetimepinSAMLCertificateSetCurrentCertificate]
type identityProviderListResponseAccessOnetimepinSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessOnetimepinSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessOnetimepinSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderListResponseAccessCloudflare struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderListResponseAccessCloudflareConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderListResponseAccessCloudflareSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig                       `json:"scim_config"`
	JSON       identityProviderListResponseAccessCloudflareJSON `json:"-"`
}

// identityProviderListResponseAccessCloudflareJSON contains the JSON metadata for
// the struct [IdentityProviderListResponseAccessCloudflare]
type identityProviderListResponseAccessCloudflareJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessCloudflare) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessCloudflareJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderListResponseAccessCloudflare) implementsIdentityProviderListResponse() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderListResponseAccessCloudflareConfig struct {
	RedirectURL string `json:"redirect_url"`
	// When enabled, only users who are members of your Cloudflare account can
	// authenticate through this identity provider. When disabled, any user with a
	// Cloudflare account can authenticate, subject to your Access policies.
	RestrictToAccountMembers bool                                                   `json:"restrict_to_account_members"`
	JSON                     identityProviderListResponseAccessCloudflareConfigJSON `json:"-"`
}

// identityProviderListResponseAccessCloudflareConfigJSON contains the JSON
// metadata for the struct [IdentityProviderListResponseAccessCloudflareConfig]
type identityProviderListResponseAccessCloudflareConfigJSON struct {
	RedirectURL              apijson.Field
	RestrictToAccountMembers apijson.Field
	raw                      string
	ExtraFields              map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessCloudflareConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessCloudflareConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderListResponseAccessCloudflareSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderListResponseAccessCloudflareSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                                        `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderListResponseAccessCloudflareSAMLCertificateSetJSON `json:"-"`
}

// identityProviderListResponseAccessCloudflareSAMLCertificateSetJSON contains the
// JSON metadata for the struct
// [IdentityProviderListResponseAccessCloudflareSAMLCertificateSet]
type identityProviderListResponseAccessCloudflareSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessCloudflareSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessCloudflareSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderListResponseAccessCloudflareSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                               `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderListResponseAccessCloudflareSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderListResponseAccessCloudflareSAMLCertificateSetCurrentCertificateJSON
// contains the JSON metadata for the struct
// [IdentityProviderListResponseAccessCloudflareSAMLCertificateSetCurrentCertificate]
type identityProviderListResponseAccessCloudflareSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessCloudflareSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessCloudflareSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderListResponseAccessPasskeys struct {
	// The configuration parameters for the identity provider. To view the required
	// parameters for a specific provider, refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Config IdentityProviderListResponseAccessPasskeysConfig `json:"config" api:"required"`
	// The name of the identity provider, shown to users on the login page.
	Name string `json:"name" api:"required"`
	// The type of identity provider. To determine the value for a specific provider,
	// refer to our
	// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
	Type IdentityProviderType `json:"type" api:"required"`
	// UUID.
	ID string `json:"id"`
	// Indicates that the identity provider is immutable and cannot be updated or
	// deleted via the API.
	ReadOnly bool `json:"read_only"`
	// The SAML encryption certificate set details, including current and previous
	// certificates. Only present for SAML identity providers with a certificate set
	// assigned.
	SAMLCertificateSet IdentityProviderListResponseAccessPasskeysSAMLCertificateSet `json:"saml_certificate_set"`
	// The UID of the SAML encryption certificate set assigned to this Identity
	// Provider. Only present for SAML identity providers with encryption configured.
	// Create a certificate set via POST to
	// `/identity_providers/{id}/saml_certificate`.
	SAMLCertificateSetID string `json:"saml_certificate_set_id" format:"uuid"`
	// The configuration settings for enabling a System for Cross-Domain Identity
	// Management (SCIM) with the identity provider.
	SCIMConfig IdentityProviderSCIMConfig                     `json:"scim_config"`
	JSON       identityProviderListResponseAccessPasskeysJSON `json:"-"`
}

// identityProviderListResponseAccessPasskeysJSON contains the JSON metadata for
// the struct [IdentityProviderListResponseAccessPasskeys]
type identityProviderListResponseAccessPasskeysJSON struct {
	Config               apijson.Field
	Name                 apijson.Field
	Type                 apijson.Field
	ID                   apijson.Field
	ReadOnly             apijson.Field
	SAMLCertificateSet   apijson.Field
	SAMLCertificateSetID apijson.Field
	SCIMConfig           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessPasskeys) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessPasskeysJSON) RawJSON() string {
	return r.raw
}

func (r IdentityProviderListResponseAccessPasskeys) implementsIdentityProviderListResponse() {}

// The configuration parameters for the identity provider. To view the required
// parameters for a specific provider, refer to our
// [developer documentation](https://developers.cloudflare.com/cloudflare-one/identity/idp-integration/).
type IdentityProviderListResponseAccessPasskeysConfig struct {
	// When enabled, the Access login page automatically prompts the user to
	// authenticate with a passkey.
	LoginPageAutoPrompt bool                                                 `json:"login_page_auto_prompt"`
	RedirectURL         string                                               `json:"redirect_url"`
	JSON                identityProviderListResponseAccessPasskeysConfigJSON `json:"-"`
}

// identityProviderListResponseAccessPasskeysConfigJSON contains the JSON metadata
// for the struct [IdentityProviderListResponseAccessPasskeysConfig]
type identityProviderListResponseAccessPasskeysConfigJSON struct {
	LoginPageAutoPrompt apijson.Field
	RedirectURL         apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessPasskeysConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessPasskeysConfigJSON) RawJSON() string {
	return r.raw
}

// The SAML encryption certificate set details, including current and previous
// certificates. Only present for SAML identity providers with a certificate set
// assigned.
type IdentityProviderListResponseAccessPasskeysSAMLCertificateSet struct {
	// Timestamp when the certificate set was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the certificate set
	UID string `json:"uid" api:"required" format:"uuid"`
	// Timestamp when the certificate set was last updated (e.g., during rotation)
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The currently active certificate used for encrypting SAML assertions
	CurrentCertificate IdentityProviderListResponseAccessPasskeysSAMLCertificateSetCurrentCertificate `json:"current_certificate"`
	// The previous certificate, maintained during rotation to ensure continuity. Null
	// if no rotation has occurred. Mirrors the structure of `saml_certificate`.
	PreviousCertificate interface{}                                                      `json:"previous_certificate" api:"nullable"`
	JSON                identityProviderListResponseAccessPasskeysSAMLCertificateSetJSON `json:"-"`
}

// identityProviderListResponseAccessPasskeysSAMLCertificateSetJSON contains the
// JSON metadata for the struct
// [IdentityProviderListResponseAccessPasskeysSAMLCertificateSet]
type identityProviderListResponseAccessPasskeysSAMLCertificateSetJSON struct {
	CreatedAt           apijson.Field
	UID                 apijson.Field
	UpdatedAt           apijson.Field
	CurrentCertificate  apijson.Field
	PreviousCertificate apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessPasskeysSAMLCertificateSet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessPasskeysSAMLCertificateSetJSON) RawJSON() string {
	return r.raw
}

// The currently active certificate used for encrypting SAML assertions
type IdentityProviderListResponseAccessPasskeysSAMLCertificateSetCurrentCertificate struct {
	// Indicates whether this is the currently active certificate
	IsCurrent bool `json:"is_current" api:"required"`
	// Certificate expiration date. Certificates are automatically rotated 30 days
	// before expiration.
	NotAfter time.Time `json:"not_after" api:"required" format:"date-time"`
	// PEM-encoded X.509 certificate containing the public key. Configure this
	// certificate in your external SAML Identity Provider to enable encryption.
	PublicCertificate string `json:"public_certificate" api:"required"`
	// Unique identifier for the certificate
	UID  string                                                                             `json:"uid" api:"required" format:"uuid"`
	JSON identityProviderListResponseAccessPasskeysSAMLCertificateSetCurrentCertificateJSON `json:"-"`
}

// identityProviderListResponseAccessPasskeysSAMLCertificateSetCurrentCertificateJSON
// contains the JSON metadata for the struct
// [IdentityProviderListResponseAccessPasskeysSAMLCertificateSetCurrentCertificate]
type identityProviderListResponseAccessPasskeysSAMLCertificateSetCurrentCertificateJSON struct {
	IsCurrent         apijson.Field
	NotAfter          apijson.Field
	PublicCertificate apijson.Field
	UID               apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *IdentityProviderListResponseAccessPasskeysSAMLCertificateSetCurrentCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderListResponseAccessPasskeysSAMLCertificateSetCurrentCertificateJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderDeleteResponse struct {
	// UUID.
	ID   string                             `json:"id"`
	JSON identityProviderDeleteResponseJSON `json:"-"`
}

// identityProviderDeleteResponseJSON contains the JSON metadata for the struct
// [IdentityProviderDeleteResponse]
type identityProviderDeleteResponseJSON struct {
	ID          apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *IdentityProviderDeleteResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderDeleteResponseJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderNewParams struct {
	IdentityProvider IdentityProviderUnionParam `json:"identity_provider" api:"required"`
	// The Account ID to use for this endpoint. Mutually exclusive with the Zone ID.
	AccountID param.Field[string] `path:"account_id"`
	// The Zone ID to use for this endpoint. Mutually exclusive with the Account ID.
	ZoneID param.Field[string] `path:"zone_id"`
}

func (r IdentityProviderNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r.IdentityProvider)
}

type IdentityProviderNewResponseEnvelope struct {
	Errors   []IdentityProviderNewResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []IdentityProviderNewResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success IdentityProviderNewResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  IdentityProvider                           `json:"result"`
	JSON    identityProviderNewResponseEnvelopeJSON    `json:"-"`
}

// identityProviderNewResponseEnvelopeJSON contains the JSON metadata for the
// struct [IdentityProviderNewResponseEnvelope]
type identityProviderNewResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *IdentityProviderNewResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderNewResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderNewResponseEnvelopeErrors struct {
	Code             int64                                           `json:"code" api:"required"`
	Message          string                                          `json:"message" api:"required"`
	DocumentationURL string                                          `json:"documentation_url"`
	Source           IdentityProviderNewResponseEnvelopeErrorsSource `json:"source"`
	JSON             identityProviderNewResponseEnvelopeErrorsJSON   `json:"-"`
}

// identityProviderNewResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [IdentityProviderNewResponseEnvelopeErrors]
type identityProviderNewResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *IdentityProviderNewResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderNewResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderNewResponseEnvelopeErrorsSource struct {
	Pointer string                                              `json:"pointer"`
	JSON    identityProviderNewResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// identityProviderNewResponseEnvelopeErrorsSourceJSON contains the JSON metadata
// for the struct [IdentityProviderNewResponseEnvelopeErrorsSource]
type identityProviderNewResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *IdentityProviderNewResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderNewResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderNewResponseEnvelopeMessages struct {
	Code             int64                                             `json:"code" api:"required"`
	Message          string                                            `json:"message" api:"required"`
	DocumentationURL string                                            `json:"documentation_url"`
	Source           IdentityProviderNewResponseEnvelopeMessagesSource `json:"source"`
	JSON             identityProviderNewResponseEnvelopeMessagesJSON   `json:"-"`
}

// identityProviderNewResponseEnvelopeMessagesJSON contains the JSON metadata for
// the struct [IdentityProviderNewResponseEnvelopeMessages]
type identityProviderNewResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *IdentityProviderNewResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderNewResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderNewResponseEnvelopeMessagesSource struct {
	Pointer string                                                `json:"pointer"`
	JSON    identityProviderNewResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// identityProviderNewResponseEnvelopeMessagesSourceJSON contains the JSON metadata
// for the struct [IdentityProviderNewResponseEnvelopeMessagesSource]
type identityProviderNewResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *IdentityProviderNewResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderNewResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type IdentityProviderNewResponseEnvelopeSuccess bool

const (
	IdentityProviderNewResponseEnvelopeSuccessTrue IdentityProviderNewResponseEnvelopeSuccess = true
)

func (r IdentityProviderNewResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case IdentityProviderNewResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type IdentityProviderUpdateParams struct {
	IdentityProvider IdentityProviderUnionParam `json:"identity_provider" api:"required"`
	// The Account ID to use for this endpoint. Mutually exclusive with the Zone ID.
	AccountID param.Field[string] `path:"account_id"`
	// The Zone ID to use for this endpoint. Mutually exclusive with the Account ID.
	ZoneID param.Field[string] `path:"zone_id"`
}

func (r IdentityProviderUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r.IdentityProvider)
}

type IdentityProviderUpdateResponseEnvelope struct {
	Errors   []IdentityProviderUpdateResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []IdentityProviderUpdateResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success IdentityProviderUpdateResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  IdentityProvider                              `json:"result"`
	JSON    identityProviderUpdateResponseEnvelopeJSON    `json:"-"`
}

// identityProviderUpdateResponseEnvelopeJSON contains the JSON metadata for the
// struct [IdentityProviderUpdateResponseEnvelope]
type identityProviderUpdateResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *IdentityProviderUpdateResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderUpdateResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderUpdateResponseEnvelopeErrors struct {
	Code             int64                                              `json:"code" api:"required"`
	Message          string                                             `json:"message" api:"required"`
	DocumentationURL string                                             `json:"documentation_url"`
	Source           IdentityProviderUpdateResponseEnvelopeErrorsSource `json:"source"`
	JSON             identityProviderUpdateResponseEnvelopeErrorsJSON   `json:"-"`
}

// identityProviderUpdateResponseEnvelopeErrorsJSON contains the JSON metadata for
// the struct [IdentityProviderUpdateResponseEnvelopeErrors]
type identityProviderUpdateResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *IdentityProviderUpdateResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderUpdateResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderUpdateResponseEnvelopeErrorsSource struct {
	Pointer string                                                 `json:"pointer"`
	JSON    identityProviderUpdateResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// identityProviderUpdateResponseEnvelopeErrorsSourceJSON contains the JSON
// metadata for the struct [IdentityProviderUpdateResponseEnvelopeErrorsSource]
type identityProviderUpdateResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *IdentityProviderUpdateResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderUpdateResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderUpdateResponseEnvelopeMessages struct {
	Code             int64                                                `json:"code" api:"required"`
	Message          string                                               `json:"message" api:"required"`
	DocumentationURL string                                               `json:"documentation_url"`
	Source           IdentityProviderUpdateResponseEnvelopeMessagesSource `json:"source"`
	JSON             identityProviderUpdateResponseEnvelopeMessagesJSON   `json:"-"`
}

// identityProviderUpdateResponseEnvelopeMessagesJSON contains the JSON metadata
// for the struct [IdentityProviderUpdateResponseEnvelopeMessages]
type identityProviderUpdateResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *IdentityProviderUpdateResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderUpdateResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderUpdateResponseEnvelopeMessagesSource struct {
	Pointer string                                                   `json:"pointer"`
	JSON    identityProviderUpdateResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// identityProviderUpdateResponseEnvelopeMessagesSourceJSON contains the JSON
// metadata for the struct [IdentityProviderUpdateResponseEnvelopeMessagesSource]
type identityProviderUpdateResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *IdentityProviderUpdateResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderUpdateResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type IdentityProviderUpdateResponseEnvelopeSuccess bool

const (
	IdentityProviderUpdateResponseEnvelopeSuccessTrue IdentityProviderUpdateResponseEnvelopeSuccess = true
)

func (r IdentityProviderUpdateResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case IdentityProviderUpdateResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type IdentityProviderListParams struct {
	// The Account ID to use for this endpoint. Mutually exclusive with the Zone ID.
	AccountID param.Field[string] `path:"account_id"`
	// The Zone ID to use for this endpoint. Mutually exclusive with the Account ID.
	ZoneID param.Field[string] `path:"zone_id"`
	// Page number of results.
	Page param.Field[int64] `query:"page"`
	// Number of results per page.
	PerPage param.Field[int64] `query:"per_page"`
	// Indicates to Access to only retrieve identity providers that have the System for
	// Cross-Domain Identity Management (SCIM) enabled.
	SCIMEnabled param.Field[string] `query:"scim_enabled"`
}

// URLQuery serializes [IdentityProviderListParams]'s query parameters as
// `url.Values`.
func (r IdentityProviderListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type IdentityProviderDeleteParams struct {
	// The Account ID to use for this endpoint. Mutually exclusive with the Zone ID.
	AccountID param.Field[string] `path:"account_id"`
	// The Zone ID to use for this endpoint. Mutually exclusive with the Account ID.
	ZoneID param.Field[string] `path:"zone_id"`
}

type IdentityProviderDeleteResponseEnvelope struct {
	Errors   []IdentityProviderDeleteResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []IdentityProviderDeleteResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success IdentityProviderDeleteResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  IdentityProviderDeleteResponse                `json:"result"`
	JSON    identityProviderDeleteResponseEnvelopeJSON    `json:"-"`
}

// identityProviderDeleteResponseEnvelopeJSON contains the JSON metadata for the
// struct [IdentityProviderDeleteResponseEnvelope]
type identityProviderDeleteResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *IdentityProviderDeleteResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderDeleteResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderDeleteResponseEnvelopeErrors struct {
	Code             int64                                              `json:"code" api:"required"`
	Message          string                                             `json:"message" api:"required"`
	DocumentationURL string                                             `json:"documentation_url"`
	Source           IdentityProviderDeleteResponseEnvelopeErrorsSource `json:"source"`
	JSON             identityProviderDeleteResponseEnvelopeErrorsJSON   `json:"-"`
}

// identityProviderDeleteResponseEnvelopeErrorsJSON contains the JSON metadata for
// the struct [IdentityProviderDeleteResponseEnvelopeErrors]
type identityProviderDeleteResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *IdentityProviderDeleteResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderDeleteResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderDeleteResponseEnvelopeErrorsSource struct {
	Pointer string                                                 `json:"pointer"`
	JSON    identityProviderDeleteResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// identityProviderDeleteResponseEnvelopeErrorsSourceJSON contains the JSON
// metadata for the struct [IdentityProviderDeleteResponseEnvelopeErrorsSource]
type identityProviderDeleteResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *IdentityProviderDeleteResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderDeleteResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderDeleteResponseEnvelopeMessages struct {
	Code             int64                                                `json:"code" api:"required"`
	Message          string                                               `json:"message" api:"required"`
	DocumentationURL string                                               `json:"documentation_url"`
	Source           IdentityProviderDeleteResponseEnvelopeMessagesSource `json:"source"`
	JSON             identityProviderDeleteResponseEnvelopeMessagesJSON   `json:"-"`
}

// identityProviderDeleteResponseEnvelopeMessagesJSON contains the JSON metadata
// for the struct [IdentityProviderDeleteResponseEnvelopeMessages]
type identityProviderDeleteResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *IdentityProviderDeleteResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderDeleteResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderDeleteResponseEnvelopeMessagesSource struct {
	Pointer string                                                   `json:"pointer"`
	JSON    identityProviderDeleteResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// identityProviderDeleteResponseEnvelopeMessagesSourceJSON contains the JSON
// metadata for the struct [IdentityProviderDeleteResponseEnvelopeMessagesSource]
type identityProviderDeleteResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *IdentityProviderDeleteResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderDeleteResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type IdentityProviderDeleteResponseEnvelopeSuccess bool

const (
	IdentityProviderDeleteResponseEnvelopeSuccessTrue IdentityProviderDeleteResponseEnvelopeSuccess = true
)

func (r IdentityProviderDeleteResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case IdentityProviderDeleteResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type IdentityProviderGetParams struct {
	// The Account ID to use for this endpoint. Mutually exclusive with the Zone ID.
	AccountID param.Field[string] `path:"account_id"`
	// The Zone ID to use for this endpoint. Mutually exclusive with the Account ID.
	ZoneID param.Field[string] `path:"zone_id"`
}

type IdentityProviderGetResponseEnvelope struct {
	Errors   []IdentityProviderGetResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []IdentityProviderGetResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success IdentityProviderGetResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  IdentityProvider                           `json:"result"`
	JSON    identityProviderGetResponseEnvelopeJSON    `json:"-"`
}

// identityProviderGetResponseEnvelopeJSON contains the JSON metadata for the
// struct [IdentityProviderGetResponseEnvelope]
type identityProviderGetResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *IdentityProviderGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderGetResponseEnvelopeErrors struct {
	Code             int64                                           `json:"code" api:"required"`
	Message          string                                          `json:"message" api:"required"`
	DocumentationURL string                                          `json:"documentation_url"`
	Source           IdentityProviderGetResponseEnvelopeErrorsSource `json:"source"`
	JSON             identityProviderGetResponseEnvelopeErrorsJSON   `json:"-"`
}

// identityProviderGetResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [IdentityProviderGetResponseEnvelopeErrors]
type identityProviderGetResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *IdentityProviderGetResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderGetResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderGetResponseEnvelopeErrorsSource struct {
	Pointer string                                              `json:"pointer"`
	JSON    identityProviderGetResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// identityProviderGetResponseEnvelopeErrorsSourceJSON contains the JSON metadata
// for the struct [IdentityProviderGetResponseEnvelopeErrorsSource]
type identityProviderGetResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *IdentityProviderGetResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderGetResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderGetResponseEnvelopeMessages struct {
	Code             int64                                             `json:"code" api:"required"`
	Message          string                                            `json:"message" api:"required"`
	DocumentationURL string                                            `json:"documentation_url"`
	Source           IdentityProviderGetResponseEnvelopeMessagesSource `json:"source"`
	JSON             identityProviderGetResponseEnvelopeMessagesJSON   `json:"-"`
}

// identityProviderGetResponseEnvelopeMessagesJSON contains the JSON metadata for
// the struct [IdentityProviderGetResponseEnvelopeMessages]
type identityProviderGetResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *IdentityProviderGetResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderGetResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type IdentityProviderGetResponseEnvelopeMessagesSource struct {
	Pointer string                                                `json:"pointer"`
	JSON    identityProviderGetResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// identityProviderGetResponseEnvelopeMessagesSourceJSON contains the JSON metadata
// for the struct [IdentityProviderGetResponseEnvelopeMessagesSource]
type identityProviderGetResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *IdentityProviderGetResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r identityProviderGetResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type IdentityProviderGetResponseEnvelopeSuccess bool

const (
	IdentityProviderGetResponseEnvelopeSuccessTrue IdentityProviderGetResponseEnvelopeSuccess = true
)

func (r IdentityProviderGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case IdentityProviderGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
