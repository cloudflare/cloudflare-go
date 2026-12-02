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
	"github.com/cloudflare/cloudflare-go/v7/packages/pagination"
)

// CasbIntegrationService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewCasbIntegrationService] method instead.
type CasbIntegrationService struct {
	Options []option.RequestOption
}

// NewCasbIntegrationService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewCasbIntegrationService(opts ...option.RequestOption) (r *CasbIntegrationService) {
	r = &CasbIntegrationService{}
	r.Options = opts
	return
}

// Creates a new integration for the specified application. For other auth methods,
// use `GET /v2/applications/{application_id}/credential-guide` to see the required
// credential structure and example payloads for each vendor.
func (r *CasbIntegrationService) New(ctx context.Context, params CasbIntegrationNewParams, opts ...option.RequestOption) (res *CasbIntegrationNewResponse, err error) {
	var env CasbIntegrationNewResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/one/integrations", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Updates an integration's name, permissions, DLP profiles, use cases,
// credentials, or GitLab resources.
func (r *CasbIntegrationService) Update(ctx context.Context, id string, params CasbIntegrationUpdateParams, opts ...option.RequestOption) (res *CasbIntegrationUpdateResponse, err error) {
	var env CasbIntegrationUpdateResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/one/integrations/%s", params.AccountID, id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Returns a paginated list of integrations for the account.
func (r *CasbIntegrationService) List(ctx context.Context, params CasbIntegrationListParams, opts ...option.RequestOption) (res *pagination.SinglePage[CasbIntegrationListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/one/integrations", params.AccountID)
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

// Returns a paginated list of integrations for the account.
func (r *CasbIntegrationService) ListAutoPaging(ctx context.Context, params CasbIntegrationListParams, opts ...option.RequestOption) *pagination.SinglePageAutoPager[CasbIntegrationListResponse] {
	return pagination.NewSinglePageAutoPager(r.List(ctx, params, opts...))
}

// Delete an integration by soft-deleting it.
func (r *CasbIntegrationService) Delete(ctx context.Context, id string, body CasbIntegrationDeleteParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if body.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("accounts/%s/one/integrations/%s", body.AccountID, id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Returns full integration details including use cases and permissions.
func (r *CasbIntegrationService) Get(ctx context.Context, id string, query CasbIntegrationGetParams, opts ...option.RequestOption) (res *CasbIntegrationGetResponse, err error) {
	var env CasbIntegrationGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/one/integrations/%s", query.AccountID, id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Pauses an integration, stopping all crawlers.
func (r *CasbIntegrationService) Pause(ctx context.Context, id string, body CasbIntegrationPauseParams, opts ...option.RequestOption) (res *CasbIntegrationPauseResponse, err error) {
	var env CasbIntegrationPauseResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if body.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/one/integrations/%s/pause", body.AccountID, id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Resumes a paused integration, restarting crawlers.
func (r *CasbIntegrationService) Resume(ctx context.Context, id string, body CasbIntegrationResumeParams, opts ...option.RequestOption) (res *CasbIntegrationResumeResponse, err error) {
	var env CasbIntegrationResumeResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if body.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/one/integrations/%s/resume", body.AccountID, id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// The requested item.
type CasbIntegrationNewResponse struct {
	// Integration ID.
	ID          string            `json:"id" api:"required" format:"uuid"`
	Application map[string]string `json:"application" api:"required"`
	// The integration's authentication method.
	AuthMethod map[string]string `json:"auth_method" api:"required,nullable"`
	// Authorization link for the integration.
	AuthorizationLink CasbIntegrationNewResponseAuthorizationLink `json:"authorization_link" api:"required,nullable"`
	// Vendor-specific integration configuration.
	Config CasbIntegrationNewResponseConfig `json:"config" api:"required"`
	// When the integration was created.
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// Credentials expiry time.
	CredentialsExpiry time.Time `json:"credentials_expiry" api:"required" format:"date-time"`
	// DLP Profiles enabled for the integration.
	DLPProfiles []string `json:"dlp_profiles" api:"required" format:"uuid"`
	// Health details with remediation hints.
	HealthDetails []map[string]interface{} `json:"health_details" api:"required"`
	// Whether the user paused the integration.
	IsPaused bool `json:"is_paused" api:"required"`
	// Last time the integration was hydrated.
	LastHydrated time.Time `json:"last_hydrated" api:"required" format:"date-time"`
	// Name of the integration.
	Name string `json:"name" api:"required"`
	// Integration status.
	Status string `json:"status" api:"required"`
	// When the integration was last updated.
	Updated time.Time `json:"updated" api:"required" format:"date-time"`
	// Use cases enabled for the integration.
	UseCases []map[string]interface{}       `json:"use_cases" api:"required"`
	JSON     casbIntegrationNewResponseJSON `json:"-"`
}

// casbIntegrationNewResponseJSON contains the JSON metadata for the struct
// [CasbIntegrationNewResponse]
type casbIntegrationNewResponseJSON struct {
	ID                apijson.Field
	Application       apijson.Field
	AuthMethod        apijson.Field
	AuthorizationLink apijson.Field
	Config            apijson.Field
	Created           apijson.Field
	CredentialsExpiry apijson.Field
	DLPProfiles       apijson.Field
	HealthDetails     apijson.Field
	IsPaused          apijson.Field
	LastHydrated      apijson.Field
	Name              apijson.Field
	Status            apijson.Field
	Updated           apijson.Field
	UseCases          apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *CasbIntegrationNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationNewResponseJSON) RawJSON() string {
	return r.raw
}

// Authorization link for the integration.
type CasbIntegrationNewResponseAuthorizationLink struct {
	Components map[string]interface{}                          `json:"components" api:"required,nullable"`
	Link       string                                          `json:"link" api:"required,nullable"`
	JSON       casbIntegrationNewResponseAuthorizationLinkJSON `json:"-"`
}

// casbIntegrationNewResponseAuthorizationLinkJSON contains the JSON metadata for
// the struct [CasbIntegrationNewResponseAuthorizationLink]
type casbIntegrationNewResponseAuthorizationLinkJSON struct {
	Components  apijson.Field
	Link        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationNewResponseAuthorizationLink) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationNewResponseAuthorizationLinkJSON) RawJSON() string {
	return r.raw
}

// Vendor-specific integration configuration.
type CasbIntegrationNewResponseConfig struct {
	// GitLab-specific configuration. Present only for GitLab integrations.
	Gitlab CasbIntegrationNewResponseConfigGitlab `json:"gitlab"`
	JSON   casbIntegrationNewResponseConfigJSON   `json:"-"`
}

// casbIntegrationNewResponseConfigJSON contains the JSON metadata for the struct
// [CasbIntegrationNewResponseConfig]
type casbIntegrationNewResponseConfigJSON struct {
	Gitlab      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationNewResponseConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationNewResponseConfigJSON) RawJSON() string {
	return r.raw
}

// GitLab-specific configuration. Present only for GitLab integrations.
type CasbIntegrationNewResponseConfigGitlab struct {
	// Selected top-level GitLab groups.
	Groups []CasbIntegrationNewResponseConfigGitlabGroup `json:"groups" api:"required"`
	// Selected GitLab projects.
	Projects []CasbIntegrationNewResponseConfigGitlabProject `json:"projects" api:"required"`
	JSON     casbIntegrationNewResponseConfigGitlabJSON      `json:"-"`
}

// casbIntegrationNewResponseConfigGitlabJSON contains the JSON metadata for the
// struct [CasbIntegrationNewResponseConfigGitlab]
type casbIntegrationNewResponseConfigGitlabJSON struct {
	Groups      apijson.Field
	Projects    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationNewResponseConfigGitlab) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationNewResponseConfigGitlabJSON) RawJSON() string {
	return r.raw
}

type CasbIntegrationNewResponseConfigGitlabGroup struct {
	// GitLab resource ID as a string-encoded positive integer.
	ID string `json:"id" api:"required"`
	// Human-readable GitLab resource name.
	DisplayName string `json:"display_name" api:"required"`
	// Full GitLab resource path.
	Path string                                          `json:"path" api:"required"`
	JSON casbIntegrationNewResponseConfigGitlabGroupJSON `json:"-"`
}

// casbIntegrationNewResponseConfigGitlabGroupJSON contains the JSON metadata for
// the struct [CasbIntegrationNewResponseConfigGitlabGroup]
type casbIntegrationNewResponseConfigGitlabGroupJSON struct {
	ID          apijson.Field
	DisplayName apijson.Field
	Path        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationNewResponseConfigGitlabGroup) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationNewResponseConfigGitlabGroupJSON) RawJSON() string {
	return r.raw
}

type CasbIntegrationNewResponseConfigGitlabProject struct {
	// GitLab resource ID as a string-encoded positive integer.
	ID string `json:"id" api:"required"`
	// Human-readable GitLab resource name.
	DisplayName string `json:"display_name" api:"required"`
	// Full GitLab resource path.
	Path string                                            `json:"path" api:"required"`
	JSON casbIntegrationNewResponseConfigGitlabProjectJSON `json:"-"`
}

// casbIntegrationNewResponseConfigGitlabProjectJSON contains the JSON metadata for
// the struct [CasbIntegrationNewResponseConfigGitlabProject]
type casbIntegrationNewResponseConfigGitlabProjectJSON struct {
	ID          apijson.Field
	DisplayName apijson.Field
	Path        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationNewResponseConfigGitlabProject) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationNewResponseConfigGitlabProjectJSON) RawJSON() string {
	return r.raw
}

// The requested item.
type CasbIntegrationUpdateResponse struct {
	// Integration ID.
	ID          string            `json:"id" api:"required" format:"uuid"`
	Application map[string]string `json:"application" api:"required"`
	// The integration's authentication method.
	AuthMethod map[string]string `json:"auth_method" api:"required,nullable"`
	// Authorization link for the integration.
	AuthorizationLink CasbIntegrationUpdateResponseAuthorizationLink `json:"authorization_link" api:"required,nullable"`
	// Vendor-specific integration configuration.
	Config CasbIntegrationUpdateResponseConfig `json:"config" api:"required"`
	// When the integration was created.
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// Credentials expiry time.
	CredentialsExpiry time.Time `json:"credentials_expiry" api:"required" format:"date-time"`
	// DLP Profiles enabled for the integration.
	DLPProfiles []string `json:"dlp_profiles" api:"required" format:"uuid"`
	// Health details with remediation hints.
	HealthDetails []map[string]interface{} `json:"health_details" api:"required"`
	// Whether the user paused the integration.
	IsPaused bool `json:"is_paused" api:"required"`
	// Last time the integration was hydrated.
	LastHydrated time.Time `json:"last_hydrated" api:"required" format:"date-time"`
	// Name of the integration.
	Name string `json:"name" api:"required"`
	// Integration status.
	Status string `json:"status" api:"required"`
	// When the integration was last updated.
	Updated time.Time `json:"updated" api:"required" format:"date-time"`
	// Use cases enabled for the integration.
	UseCases []map[string]interface{}          `json:"use_cases" api:"required"`
	JSON     casbIntegrationUpdateResponseJSON `json:"-"`
}

// casbIntegrationUpdateResponseJSON contains the JSON metadata for the struct
// [CasbIntegrationUpdateResponse]
type casbIntegrationUpdateResponseJSON struct {
	ID                apijson.Field
	Application       apijson.Field
	AuthMethod        apijson.Field
	AuthorizationLink apijson.Field
	Config            apijson.Field
	Created           apijson.Field
	CredentialsExpiry apijson.Field
	DLPProfiles       apijson.Field
	HealthDetails     apijson.Field
	IsPaused          apijson.Field
	LastHydrated      apijson.Field
	Name              apijson.Field
	Status            apijson.Field
	Updated           apijson.Field
	UseCases          apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *CasbIntegrationUpdateResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationUpdateResponseJSON) RawJSON() string {
	return r.raw
}

// Authorization link for the integration.
type CasbIntegrationUpdateResponseAuthorizationLink struct {
	Components map[string]interface{}                             `json:"components" api:"required,nullable"`
	Link       string                                             `json:"link" api:"required,nullable"`
	JSON       casbIntegrationUpdateResponseAuthorizationLinkJSON `json:"-"`
}

// casbIntegrationUpdateResponseAuthorizationLinkJSON contains the JSON metadata
// for the struct [CasbIntegrationUpdateResponseAuthorizationLink]
type casbIntegrationUpdateResponseAuthorizationLinkJSON struct {
	Components  apijson.Field
	Link        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationUpdateResponseAuthorizationLink) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationUpdateResponseAuthorizationLinkJSON) RawJSON() string {
	return r.raw
}

// Vendor-specific integration configuration.
type CasbIntegrationUpdateResponseConfig struct {
	// GitLab-specific configuration. Present only for GitLab integrations.
	Gitlab CasbIntegrationUpdateResponseConfigGitlab `json:"gitlab"`
	JSON   casbIntegrationUpdateResponseConfigJSON   `json:"-"`
}

// casbIntegrationUpdateResponseConfigJSON contains the JSON metadata for the
// struct [CasbIntegrationUpdateResponseConfig]
type casbIntegrationUpdateResponseConfigJSON struct {
	Gitlab      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationUpdateResponseConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationUpdateResponseConfigJSON) RawJSON() string {
	return r.raw
}

// GitLab-specific configuration. Present only for GitLab integrations.
type CasbIntegrationUpdateResponseConfigGitlab struct {
	// Selected top-level GitLab groups.
	Groups []CasbIntegrationUpdateResponseConfigGitlabGroup `json:"groups" api:"required"`
	// Selected GitLab projects.
	Projects []CasbIntegrationUpdateResponseConfigGitlabProject `json:"projects" api:"required"`
	JSON     casbIntegrationUpdateResponseConfigGitlabJSON      `json:"-"`
}

// casbIntegrationUpdateResponseConfigGitlabJSON contains the JSON metadata for the
// struct [CasbIntegrationUpdateResponseConfigGitlab]
type casbIntegrationUpdateResponseConfigGitlabJSON struct {
	Groups      apijson.Field
	Projects    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationUpdateResponseConfigGitlab) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationUpdateResponseConfigGitlabJSON) RawJSON() string {
	return r.raw
}

type CasbIntegrationUpdateResponseConfigGitlabGroup struct {
	// GitLab resource ID as a string-encoded positive integer.
	ID string `json:"id" api:"required"`
	// Human-readable GitLab resource name.
	DisplayName string `json:"display_name" api:"required"`
	// Full GitLab resource path.
	Path string                                             `json:"path" api:"required"`
	JSON casbIntegrationUpdateResponseConfigGitlabGroupJSON `json:"-"`
}

// casbIntegrationUpdateResponseConfigGitlabGroupJSON contains the JSON metadata
// for the struct [CasbIntegrationUpdateResponseConfigGitlabGroup]
type casbIntegrationUpdateResponseConfigGitlabGroupJSON struct {
	ID          apijson.Field
	DisplayName apijson.Field
	Path        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationUpdateResponseConfigGitlabGroup) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationUpdateResponseConfigGitlabGroupJSON) RawJSON() string {
	return r.raw
}

type CasbIntegrationUpdateResponseConfigGitlabProject struct {
	// GitLab resource ID as a string-encoded positive integer.
	ID string `json:"id" api:"required"`
	// Human-readable GitLab resource name.
	DisplayName string `json:"display_name" api:"required"`
	// Full GitLab resource path.
	Path string                                               `json:"path" api:"required"`
	JSON casbIntegrationUpdateResponseConfigGitlabProjectJSON `json:"-"`
}

// casbIntegrationUpdateResponseConfigGitlabProjectJSON contains the JSON metadata
// for the struct [CasbIntegrationUpdateResponseConfigGitlabProject]
type casbIntegrationUpdateResponseConfigGitlabProjectJSON struct {
	ID          apijson.Field
	DisplayName apijson.Field
	Path        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationUpdateResponseConfigGitlabProject) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationUpdateResponseConfigGitlabProjectJSON) RawJSON() string {
	return r.raw
}

// Serializer for v2 integration list responses.
type CasbIntegrationListResponse struct {
	// Integration ID.
	ID          string            `json:"id" api:"required" format:"uuid"`
	Application map[string]string `json:"application" api:"required"`
	// The integration's authentication method.
	AuthMethod CasbIntegrationListResponseAuthMethod `json:"auth_method" api:"required,nullable"`
	// Vendor-specific integration configuration.
	Config CasbIntegrationListResponseConfig `json:"config" api:"required"`
	// When the integration was created.
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// Whether the user paused the integration.
	IsPaused bool `json:"is_paused" api:"required"`
	// Name of the integration.
	Name string `json:"name" api:"required"`
	// Integration status.
	Status string `json:"status" api:"required"`
	// When the integration was last updated.
	Updated time.Time `json:"updated" api:"required" format:"date-time"`
	// Use cases enabled for the integration.
	UseCases []string                        `json:"use_cases" api:"required"`
	JSON     casbIntegrationListResponseJSON `json:"-"`
}

// casbIntegrationListResponseJSON contains the JSON metadata for the struct
// [CasbIntegrationListResponse]
type casbIntegrationListResponseJSON struct {
	ID          apijson.Field
	Application apijson.Field
	AuthMethod  apijson.Field
	Config      apijson.Field
	Created     apijson.Field
	IsPaused    apijson.Field
	Name        apijson.Field
	Status      apijson.Field
	Updated     apijson.Field
	UseCases    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationListResponseJSON) RawJSON() string {
	return r.raw
}

// The integration's authentication method.
type CasbIntegrationListResponseAuthMethod struct {
	ID          string                                    `json:"id" api:"required"`
	DisplayName string                                    `json:"display_name" api:"required"`
	JSON        casbIntegrationListResponseAuthMethodJSON `json:"-"`
}

// casbIntegrationListResponseAuthMethodJSON contains the JSON metadata for the
// struct [CasbIntegrationListResponseAuthMethod]
type casbIntegrationListResponseAuthMethodJSON struct {
	ID          apijson.Field
	DisplayName apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationListResponseAuthMethod) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationListResponseAuthMethodJSON) RawJSON() string {
	return r.raw
}

// Vendor-specific integration configuration.
type CasbIntegrationListResponseConfig struct {
	// GitLab-specific configuration. Present only for GitLab integrations.
	Gitlab CasbIntegrationListResponseConfigGitlab `json:"gitlab"`
	JSON   casbIntegrationListResponseConfigJSON   `json:"-"`
}

// casbIntegrationListResponseConfigJSON contains the JSON metadata for the struct
// [CasbIntegrationListResponseConfig]
type casbIntegrationListResponseConfigJSON struct {
	Gitlab      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationListResponseConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationListResponseConfigJSON) RawJSON() string {
	return r.raw
}

// GitLab-specific configuration. Present only for GitLab integrations.
type CasbIntegrationListResponseConfigGitlab struct {
	// Selected top-level GitLab groups.
	Groups []CasbIntegrationListResponseConfigGitlabGroup `json:"groups" api:"required"`
	// Selected GitLab projects.
	Projects []CasbIntegrationListResponseConfigGitlabProject `json:"projects" api:"required"`
	JSON     casbIntegrationListResponseConfigGitlabJSON      `json:"-"`
}

// casbIntegrationListResponseConfigGitlabJSON contains the JSON metadata for the
// struct [CasbIntegrationListResponseConfigGitlab]
type casbIntegrationListResponseConfigGitlabJSON struct {
	Groups      apijson.Field
	Projects    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationListResponseConfigGitlab) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationListResponseConfigGitlabJSON) RawJSON() string {
	return r.raw
}

type CasbIntegrationListResponseConfigGitlabGroup struct {
	// GitLab resource ID as a string-encoded positive integer.
	ID string `json:"id" api:"required"`
	// Human-readable GitLab resource name.
	DisplayName string `json:"display_name" api:"required"`
	// Full GitLab resource path.
	Path string                                           `json:"path" api:"required"`
	JSON casbIntegrationListResponseConfigGitlabGroupJSON `json:"-"`
}

// casbIntegrationListResponseConfigGitlabGroupJSON contains the JSON metadata for
// the struct [CasbIntegrationListResponseConfigGitlabGroup]
type casbIntegrationListResponseConfigGitlabGroupJSON struct {
	ID          apijson.Field
	DisplayName apijson.Field
	Path        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationListResponseConfigGitlabGroup) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationListResponseConfigGitlabGroupJSON) RawJSON() string {
	return r.raw
}

type CasbIntegrationListResponseConfigGitlabProject struct {
	// GitLab resource ID as a string-encoded positive integer.
	ID string `json:"id" api:"required"`
	// Human-readable GitLab resource name.
	DisplayName string `json:"display_name" api:"required"`
	// Full GitLab resource path.
	Path string                                             `json:"path" api:"required"`
	JSON casbIntegrationListResponseConfigGitlabProjectJSON `json:"-"`
}

// casbIntegrationListResponseConfigGitlabProjectJSON contains the JSON metadata
// for the struct [CasbIntegrationListResponseConfigGitlabProject]
type casbIntegrationListResponseConfigGitlabProjectJSON struct {
	ID          apijson.Field
	DisplayName apijson.Field
	Path        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationListResponseConfigGitlabProject) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationListResponseConfigGitlabProjectJSON) RawJSON() string {
	return r.raw
}

// The requested item.
type CasbIntegrationGetResponse struct {
	// Integration ID.
	ID          string            `json:"id" api:"required" format:"uuid"`
	Application map[string]string `json:"application" api:"required"`
	// The integration's authentication method.
	AuthMethod map[string]string `json:"auth_method" api:"required,nullable"`
	// Authorization link for the integration.
	AuthorizationLink CasbIntegrationGetResponseAuthorizationLink `json:"authorization_link" api:"required,nullable"`
	// Vendor-specific integration configuration.
	Config CasbIntegrationGetResponseConfig `json:"config" api:"required"`
	// When the integration was created.
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// Credentials expiry time.
	CredentialsExpiry time.Time `json:"credentials_expiry" api:"required" format:"date-time"`
	// DLP Profiles enabled for the integration.
	DLPProfiles []string `json:"dlp_profiles" api:"required" format:"uuid"`
	// Health details with remediation hints.
	HealthDetails []map[string]interface{} `json:"health_details" api:"required"`
	// Whether the user paused the integration.
	IsPaused bool `json:"is_paused" api:"required"`
	// Last time the integration was hydrated.
	LastHydrated time.Time `json:"last_hydrated" api:"required" format:"date-time"`
	// Name of the integration.
	Name string `json:"name" api:"required"`
	// Integration status.
	Status string `json:"status" api:"required"`
	// When the integration was last updated.
	Updated time.Time `json:"updated" api:"required" format:"date-time"`
	// Use cases enabled for the integration.
	UseCases []map[string]interface{}       `json:"use_cases" api:"required"`
	JSON     casbIntegrationGetResponseJSON `json:"-"`
}

// casbIntegrationGetResponseJSON contains the JSON metadata for the struct
// [CasbIntegrationGetResponse]
type casbIntegrationGetResponseJSON struct {
	ID                apijson.Field
	Application       apijson.Field
	AuthMethod        apijson.Field
	AuthorizationLink apijson.Field
	Config            apijson.Field
	Created           apijson.Field
	CredentialsExpiry apijson.Field
	DLPProfiles       apijson.Field
	HealthDetails     apijson.Field
	IsPaused          apijson.Field
	LastHydrated      apijson.Field
	Name              apijson.Field
	Status            apijson.Field
	Updated           apijson.Field
	UseCases          apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *CasbIntegrationGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationGetResponseJSON) RawJSON() string {
	return r.raw
}

// Authorization link for the integration.
type CasbIntegrationGetResponseAuthorizationLink struct {
	Components map[string]interface{}                          `json:"components" api:"required,nullable"`
	Link       string                                          `json:"link" api:"required,nullable"`
	JSON       casbIntegrationGetResponseAuthorizationLinkJSON `json:"-"`
}

// casbIntegrationGetResponseAuthorizationLinkJSON contains the JSON metadata for
// the struct [CasbIntegrationGetResponseAuthorizationLink]
type casbIntegrationGetResponseAuthorizationLinkJSON struct {
	Components  apijson.Field
	Link        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationGetResponseAuthorizationLink) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationGetResponseAuthorizationLinkJSON) RawJSON() string {
	return r.raw
}

// Vendor-specific integration configuration.
type CasbIntegrationGetResponseConfig struct {
	// GitLab-specific configuration. Present only for GitLab integrations.
	Gitlab CasbIntegrationGetResponseConfigGitlab `json:"gitlab"`
	JSON   casbIntegrationGetResponseConfigJSON   `json:"-"`
}

// casbIntegrationGetResponseConfigJSON contains the JSON metadata for the struct
// [CasbIntegrationGetResponseConfig]
type casbIntegrationGetResponseConfigJSON struct {
	Gitlab      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationGetResponseConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationGetResponseConfigJSON) RawJSON() string {
	return r.raw
}

// GitLab-specific configuration. Present only for GitLab integrations.
type CasbIntegrationGetResponseConfigGitlab struct {
	// Selected top-level GitLab groups.
	Groups []CasbIntegrationGetResponseConfigGitlabGroup `json:"groups" api:"required"`
	// Selected GitLab projects.
	Projects []CasbIntegrationGetResponseConfigGitlabProject `json:"projects" api:"required"`
	JSON     casbIntegrationGetResponseConfigGitlabJSON      `json:"-"`
}

// casbIntegrationGetResponseConfigGitlabJSON contains the JSON metadata for the
// struct [CasbIntegrationGetResponseConfigGitlab]
type casbIntegrationGetResponseConfigGitlabJSON struct {
	Groups      apijson.Field
	Projects    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationGetResponseConfigGitlab) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationGetResponseConfigGitlabJSON) RawJSON() string {
	return r.raw
}

type CasbIntegrationGetResponseConfigGitlabGroup struct {
	// GitLab resource ID as a string-encoded positive integer.
	ID string `json:"id" api:"required"`
	// Human-readable GitLab resource name.
	DisplayName string `json:"display_name" api:"required"`
	// Full GitLab resource path.
	Path string                                          `json:"path" api:"required"`
	JSON casbIntegrationGetResponseConfigGitlabGroupJSON `json:"-"`
}

// casbIntegrationGetResponseConfigGitlabGroupJSON contains the JSON metadata for
// the struct [CasbIntegrationGetResponseConfigGitlabGroup]
type casbIntegrationGetResponseConfigGitlabGroupJSON struct {
	ID          apijson.Field
	DisplayName apijson.Field
	Path        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationGetResponseConfigGitlabGroup) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationGetResponseConfigGitlabGroupJSON) RawJSON() string {
	return r.raw
}

type CasbIntegrationGetResponseConfigGitlabProject struct {
	// GitLab resource ID as a string-encoded positive integer.
	ID string `json:"id" api:"required"`
	// Human-readable GitLab resource name.
	DisplayName string `json:"display_name" api:"required"`
	// Full GitLab resource path.
	Path string                                            `json:"path" api:"required"`
	JSON casbIntegrationGetResponseConfigGitlabProjectJSON `json:"-"`
}

// casbIntegrationGetResponseConfigGitlabProjectJSON contains the JSON metadata for
// the struct [CasbIntegrationGetResponseConfigGitlabProject]
type casbIntegrationGetResponseConfigGitlabProjectJSON struct {
	ID          apijson.Field
	DisplayName apijson.Field
	Path        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationGetResponseConfigGitlabProject) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationGetResponseConfigGitlabProjectJSON) RawJSON() string {
	return r.raw
}

// The requested item.
type CasbIntegrationPauseResponse struct {
	// Integration ID.
	ID          string            `json:"id" api:"required" format:"uuid"`
	Application map[string]string `json:"application" api:"required"`
	// The integration's authentication method.
	AuthMethod map[string]string `json:"auth_method" api:"required,nullable"`
	// Authorization link for the integration.
	AuthorizationLink CasbIntegrationPauseResponseAuthorizationLink `json:"authorization_link" api:"required,nullable"`
	// Vendor-specific integration configuration.
	Config CasbIntegrationPauseResponseConfig `json:"config" api:"required"`
	// When the integration was created.
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// Credentials expiry time.
	CredentialsExpiry time.Time `json:"credentials_expiry" api:"required" format:"date-time"`
	// DLP Profiles enabled for the integration.
	DLPProfiles []string `json:"dlp_profiles" api:"required" format:"uuid"`
	// Health details with remediation hints.
	HealthDetails []map[string]interface{} `json:"health_details" api:"required"`
	// Whether the user paused the integration.
	IsPaused bool `json:"is_paused" api:"required"`
	// Last time the integration was hydrated.
	LastHydrated time.Time `json:"last_hydrated" api:"required" format:"date-time"`
	// Name of the integration.
	Name string `json:"name" api:"required"`
	// Integration status.
	Status string `json:"status" api:"required"`
	// When the integration was last updated.
	Updated time.Time `json:"updated" api:"required" format:"date-time"`
	// Use cases enabled for the integration.
	UseCases []map[string]interface{}         `json:"use_cases" api:"required"`
	JSON     casbIntegrationPauseResponseJSON `json:"-"`
}

// casbIntegrationPauseResponseJSON contains the JSON metadata for the struct
// [CasbIntegrationPauseResponse]
type casbIntegrationPauseResponseJSON struct {
	ID                apijson.Field
	Application       apijson.Field
	AuthMethod        apijson.Field
	AuthorizationLink apijson.Field
	Config            apijson.Field
	Created           apijson.Field
	CredentialsExpiry apijson.Field
	DLPProfiles       apijson.Field
	HealthDetails     apijson.Field
	IsPaused          apijson.Field
	LastHydrated      apijson.Field
	Name              apijson.Field
	Status            apijson.Field
	Updated           apijson.Field
	UseCases          apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *CasbIntegrationPauseResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationPauseResponseJSON) RawJSON() string {
	return r.raw
}

// Authorization link for the integration.
type CasbIntegrationPauseResponseAuthorizationLink struct {
	Components map[string]interface{}                            `json:"components" api:"required,nullable"`
	Link       string                                            `json:"link" api:"required,nullable"`
	JSON       casbIntegrationPauseResponseAuthorizationLinkJSON `json:"-"`
}

// casbIntegrationPauseResponseAuthorizationLinkJSON contains the JSON metadata for
// the struct [CasbIntegrationPauseResponseAuthorizationLink]
type casbIntegrationPauseResponseAuthorizationLinkJSON struct {
	Components  apijson.Field
	Link        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationPauseResponseAuthorizationLink) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationPauseResponseAuthorizationLinkJSON) RawJSON() string {
	return r.raw
}

// Vendor-specific integration configuration.
type CasbIntegrationPauseResponseConfig struct {
	// GitLab-specific configuration. Present only for GitLab integrations.
	Gitlab CasbIntegrationPauseResponseConfigGitlab `json:"gitlab"`
	JSON   casbIntegrationPauseResponseConfigJSON   `json:"-"`
}

// casbIntegrationPauseResponseConfigJSON contains the JSON metadata for the struct
// [CasbIntegrationPauseResponseConfig]
type casbIntegrationPauseResponseConfigJSON struct {
	Gitlab      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationPauseResponseConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationPauseResponseConfigJSON) RawJSON() string {
	return r.raw
}

// GitLab-specific configuration. Present only for GitLab integrations.
type CasbIntegrationPauseResponseConfigGitlab struct {
	// Selected top-level GitLab groups.
	Groups []CasbIntegrationPauseResponseConfigGitlabGroup `json:"groups" api:"required"`
	// Selected GitLab projects.
	Projects []CasbIntegrationPauseResponseConfigGitlabProject `json:"projects" api:"required"`
	JSON     casbIntegrationPauseResponseConfigGitlabJSON      `json:"-"`
}

// casbIntegrationPauseResponseConfigGitlabJSON contains the JSON metadata for the
// struct [CasbIntegrationPauseResponseConfigGitlab]
type casbIntegrationPauseResponseConfigGitlabJSON struct {
	Groups      apijson.Field
	Projects    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationPauseResponseConfigGitlab) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationPauseResponseConfigGitlabJSON) RawJSON() string {
	return r.raw
}

type CasbIntegrationPauseResponseConfigGitlabGroup struct {
	// GitLab resource ID as a string-encoded positive integer.
	ID string `json:"id" api:"required"`
	// Human-readable GitLab resource name.
	DisplayName string `json:"display_name" api:"required"`
	// Full GitLab resource path.
	Path string                                            `json:"path" api:"required"`
	JSON casbIntegrationPauseResponseConfigGitlabGroupJSON `json:"-"`
}

// casbIntegrationPauseResponseConfigGitlabGroupJSON contains the JSON metadata for
// the struct [CasbIntegrationPauseResponseConfigGitlabGroup]
type casbIntegrationPauseResponseConfigGitlabGroupJSON struct {
	ID          apijson.Field
	DisplayName apijson.Field
	Path        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationPauseResponseConfigGitlabGroup) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationPauseResponseConfigGitlabGroupJSON) RawJSON() string {
	return r.raw
}

type CasbIntegrationPauseResponseConfigGitlabProject struct {
	// GitLab resource ID as a string-encoded positive integer.
	ID string `json:"id" api:"required"`
	// Human-readable GitLab resource name.
	DisplayName string `json:"display_name" api:"required"`
	// Full GitLab resource path.
	Path string                                              `json:"path" api:"required"`
	JSON casbIntegrationPauseResponseConfigGitlabProjectJSON `json:"-"`
}

// casbIntegrationPauseResponseConfigGitlabProjectJSON contains the JSON metadata
// for the struct [CasbIntegrationPauseResponseConfigGitlabProject]
type casbIntegrationPauseResponseConfigGitlabProjectJSON struct {
	ID          apijson.Field
	DisplayName apijson.Field
	Path        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationPauseResponseConfigGitlabProject) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationPauseResponseConfigGitlabProjectJSON) RawJSON() string {
	return r.raw
}

// The requested item.
type CasbIntegrationResumeResponse struct {
	// Integration ID.
	ID          string            `json:"id" api:"required" format:"uuid"`
	Application map[string]string `json:"application" api:"required"`
	// The integration's authentication method.
	AuthMethod map[string]string `json:"auth_method" api:"required,nullable"`
	// Authorization link for the integration.
	AuthorizationLink CasbIntegrationResumeResponseAuthorizationLink `json:"authorization_link" api:"required,nullable"`
	// Vendor-specific integration configuration.
	Config CasbIntegrationResumeResponseConfig `json:"config" api:"required"`
	// When the integration was created.
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// Credentials expiry time.
	CredentialsExpiry time.Time `json:"credentials_expiry" api:"required" format:"date-time"`
	// DLP Profiles enabled for the integration.
	DLPProfiles []string `json:"dlp_profiles" api:"required" format:"uuid"`
	// Health details with remediation hints.
	HealthDetails []map[string]interface{} `json:"health_details" api:"required"`
	// Whether the user paused the integration.
	IsPaused bool `json:"is_paused" api:"required"`
	// Last time the integration was hydrated.
	LastHydrated time.Time `json:"last_hydrated" api:"required" format:"date-time"`
	// Name of the integration.
	Name string `json:"name" api:"required"`
	// Integration status.
	Status string `json:"status" api:"required"`
	// When the integration was last updated.
	Updated time.Time `json:"updated" api:"required" format:"date-time"`
	// Use cases enabled for the integration.
	UseCases []map[string]interface{}          `json:"use_cases" api:"required"`
	JSON     casbIntegrationResumeResponseJSON `json:"-"`
}

// casbIntegrationResumeResponseJSON contains the JSON metadata for the struct
// [CasbIntegrationResumeResponse]
type casbIntegrationResumeResponseJSON struct {
	ID                apijson.Field
	Application       apijson.Field
	AuthMethod        apijson.Field
	AuthorizationLink apijson.Field
	Config            apijson.Field
	Created           apijson.Field
	CredentialsExpiry apijson.Field
	DLPProfiles       apijson.Field
	HealthDetails     apijson.Field
	IsPaused          apijson.Field
	LastHydrated      apijson.Field
	Name              apijson.Field
	Status            apijson.Field
	Updated           apijson.Field
	UseCases          apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *CasbIntegrationResumeResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationResumeResponseJSON) RawJSON() string {
	return r.raw
}

// Authorization link for the integration.
type CasbIntegrationResumeResponseAuthorizationLink struct {
	Components map[string]interface{}                             `json:"components" api:"required,nullable"`
	Link       string                                             `json:"link" api:"required,nullable"`
	JSON       casbIntegrationResumeResponseAuthorizationLinkJSON `json:"-"`
}

// casbIntegrationResumeResponseAuthorizationLinkJSON contains the JSON metadata
// for the struct [CasbIntegrationResumeResponseAuthorizationLink]
type casbIntegrationResumeResponseAuthorizationLinkJSON struct {
	Components  apijson.Field
	Link        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationResumeResponseAuthorizationLink) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationResumeResponseAuthorizationLinkJSON) RawJSON() string {
	return r.raw
}

// Vendor-specific integration configuration.
type CasbIntegrationResumeResponseConfig struct {
	// GitLab-specific configuration. Present only for GitLab integrations.
	Gitlab CasbIntegrationResumeResponseConfigGitlab `json:"gitlab"`
	JSON   casbIntegrationResumeResponseConfigJSON   `json:"-"`
}

// casbIntegrationResumeResponseConfigJSON contains the JSON metadata for the
// struct [CasbIntegrationResumeResponseConfig]
type casbIntegrationResumeResponseConfigJSON struct {
	Gitlab      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationResumeResponseConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationResumeResponseConfigJSON) RawJSON() string {
	return r.raw
}

// GitLab-specific configuration. Present only for GitLab integrations.
type CasbIntegrationResumeResponseConfigGitlab struct {
	// Selected top-level GitLab groups.
	Groups []CasbIntegrationResumeResponseConfigGitlabGroup `json:"groups" api:"required"`
	// Selected GitLab projects.
	Projects []CasbIntegrationResumeResponseConfigGitlabProject `json:"projects" api:"required"`
	JSON     casbIntegrationResumeResponseConfigGitlabJSON      `json:"-"`
}

// casbIntegrationResumeResponseConfigGitlabJSON contains the JSON metadata for the
// struct [CasbIntegrationResumeResponseConfigGitlab]
type casbIntegrationResumeResponseConfigGitlabJSON struct {
	Groups      apijson.Field
	Projects    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationResumeResponseConfigGitlab) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationResumeResponseConfigGitlabJSON) RawJSON() string {
	return r.raw
}

type CasbIntegrationResumeResponseConfigGitlabGroup struct {
	// GitLab resource ID as a string-encoded positive integer.
	ID string `json:"id" api:"required"`
	// Human-readable GitLab resource name.
	DisplayName string `json:"display_name" api:"required"`
	// Full GitLab resource path.
	Path string                                             `json:"path" api:"required"`
	JSON casbIntegrationResumeResponseConfigGitlabGroupJSON `json:"-"`
}

// casbIntegrationResumeResponseConfigGitlabGroupJSON contains the JSON metadata
// for the struct [CasbIntegrationResumeResponseConfigGitlabGroup]
type casbIntegrationResumeResponseConfigGitlabGroupJSON struct {
	ID          apijson.Field
	DisplayName apijson.Field
	Path        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationResumeResponseConfigGitlabGroup) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationResumeResponseConfigGitlabGroupJSON) RawJSON() string {
	return r.raw
}

type CasbIntegrationResumeResponseConfigGitlabProject struct {
	// GitLab resource ID as a string-encoded positive integer.
	ID string `json:"id" api:"required"`
	// Human-readable GitLab resource name.
	DisplayName string `json:"display_name" api:"required"`
	// Full GitLab resource path.
	Path string                                               `json:"path" api:"required"`
	JSON casbIntegrationResumeResponseConfigGitlabProjectJSON `json:"-"`
}

// casbIntegrationResumeResponseConfigGitlabProjectJSON contains the JSON metadata
// for the struct [CasbIntegrationResumeResponseConfigGitlabProject]
type casbIntegrationResumeResponseConfigGitlabProjectJSON struct {
	ID          apijson.Field
	DisplayName apijson.Field
	Path        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationResumeResponseConfigGitlabProject) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationResumeResponseConfigGitlabProjectJSON) RawJSON() string {
	return r.raw
}

type CasbIntegrationNewParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Vendor/application slug (e.g., GOOGLE_WORKSPACE).
	//
	// - `ANTHROPIC` - ANTHROPIC
	// - `AWS` - AWS
	// - `BITBUCKET` - BITBUCKET
	// - `BOX` - BOX
	// - `CONFLUENCE` - CONFLUENCE
	// - `DROPBOX` - DROPBOX
	// - `GITHUB` - GITHUB
	// - `GOOGLE_CLOUD_PLATFORM` - GOOGLE_CLOUD_PLATFORM
	// - `GOOGLE_WORKSPACE` - GOOGLE_WORKSPACE
	// - `JIRA` - JIRA
	// - `MICROSOFT_INTERNAL` - MICROSOFT_INTERNAL
	// - `OPENAI` - OPENAI
	// - `SALESFORCE` - SALESFORCE
	// - `SERVICENOW` - SERVICENOW
	// - `SLACK` - SLACK
	// - `ZOOM` - ZOOM
	Application param.Field[CasbIntegrationNewParamsApplication] `json:"application" api:"required"`
	// Credentials for the integration.
	Credentials param.Field[map[string]interface{}] `json:"credentials" api:"required"`
	// Name of the integration.
	Name param.Field[string] `json:"name" api:"required"`
	// List of use case or feature slugs to enroll. At least one use case (casb, ces)
	// is required; auto_remediation may be added alongside casb (e.g., ['casb', 'ces',
	// 'auto_remediation']).
	UseCases param.Field[[]CasbIntegrationNewParamsUseCase] `json:"use_cases" api:"required"`
	// Authentication method slug (uses default if omitted).
	AuthMethod param.Field[string] `json:"auth_method"`
	// List of DLP profile IDs to associate.
	DLPProfiles param.Field[[]string] `json:"dlp_profiles" format:"uuid"`
	// List of permission scopes (uses policy defaults if empty).
	Permissions param.Field[[]string] `json:"permissions"`
}

func (r CasbIntegrationNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Vendor/application slug (e.g., GOOGLE_WORKSPACE).
//
// - `ANTHROPIC` - ANTHROPIC
// - `AWS` - AWS
// - `BITBUCKET` - BITBUCKET
// - `BOX` - BOX
// - `CONFLUENCE` - CONFLUENCE
// - `DROPBOX` - DROPBOX
// - `GITHUB` - GITHUB
// - `GOOGLE_CLOUD_PLATFORM` - GOOGLE_CLOUD_PLATFORM
// - `GOOGLE_WORKSPACE` - GOOGLE_WORKSPACE
// - `JIRA` - JIRA
// - `MICROSOFT_INTERNAL` - MICROSOFT_INTERNAL
// - `OPENAI` - OPENAI
// - `SALESFORCE` - SALESFORCE
// - `SERVICENOW` - SERVICENOW
// - `SLACK` - SLACK
// - `ZOOM` - ZOOM
type CasbIntegrationNewParamsApplication string

const (
	CasbIntegrationNewParamsApplicationAnthropic           CasbIntegrationNewParamsApplication = "ANTHROPIC"
	CasbIntegrationNewParamsApplicationAws                 CasbIntegrationNewParamsApplication = "AWS"
	CasbIntegrationNewParamsApplicationBitbucket           CasbIntegrationNewParamsApplication = "BITBUCKET"
	CasbIntegrationNewParamsApplicationBox                 CasbIntegrationNewParamsApplication = "BOX"
	CasbIntegrationNewParamsApplicationConfluence          CasbIntegrationNewParamsApplication = "CONFLUENCE"
	CasbIntegrationNewParamsApplicationDropbox             CasbIntegrationNewParamsApplication = "DROPBOX"
	CasbIntegrationNewParamsApplicationGitHub              CasbIntegrationNewParamsApplication = "GITHUB"
	CasbIntegrationNewParamsApplicationGoogleCloudPlatform CasbIntegrationNewParamsApplication = "GOOGLE_CLOUD_PLATFORM"
	CasbIntegrationNewParamsApplicationGoogleWorkspace     CasbIntegrationNewParamsApplication = "GOOGLE_WORKSPACE"
	CasbIntegrationNewParamsApplicationJira                CasbIntegrationNewParamsApplication = "JIRA"
	CasbIntegrationNewParamsApplicationMicrosoftInternal   CasbIntegrationNewParamsApplication = "MICROSOFT_INTERNAL"
	CasbIntegrationNewParamsApplicationOpenAI              CasbIntegrationNewParamsApplication = "OPENAI"
	CasbIntegrationNewParamsApplicationSalesforce          CasbIntegrationNewParamsApplication = "SALESFORCE"
	CasbIntegrationNewParamsApplicationServicenow          CasbIntegrationNewParamsApplication = "SERVICENOW"
	CasbIntegrationNewParamsApplicationSlack               CasbIntegrationNewParamsApplication = "SLACK"
	CasbIntegrationNewParamsApplicationZoom                CasbIntegrationNewParamsApplication = "ZOOM"
)

func (r CasbIntegrationNewParamsApplication) IsKnown() bool {
	switch r {
	case CasbIntegrationNewParamsApplicationAnthropic, CasbIntegrationNewParamsApplicationAws, CasbIntegrationNewParamsApplicationBitbucket, CasbIntegrationNewParamsApplicationBox, CasbIntegrationNewParamsApplicationConfluence, CasbIntegrationNewParamsApplicationDropbox, CasbIntegrationNewParamsApplicationGitHub, CasbIntegrationNewParamsApplicationGoogleCloudPlatform, CasbIntegrationNewParamsApplicationGoogleWorkspace, CasbIntegrationNewParamsApplicationJira, CasbIntegrationNewParamsApplicationMicrosoftInternal, CasbIntegrationNewParamsApplicationOpenAI, CasbIntegrationNewParamsApplicationSalesforce, CasbIntegrationNewParamsApplicationServicenow, CasbIntegrationNewParamsApplicationSlack, CasbIntegrationNewParamsApplicationZoom:
		return true
	}
	return false
}

// - `casb` - casb
// - `ces` - ces
// - `auto_remediation` - auto_remediation
type CasbIntegrationNewParamsUseCase string

const (
	CasbIntegrationNewParamsUseCaseCasb            CasbIntegrationNewParamsUseCase = "casb"
	CasbIntegrationNewParamsUseCaseCes             CasbIntegrationNewParamsUseCase = "ces"
	CasbIntegrationNewParamsUseCaseAutoRemediation CasbIntegrationNewParamsUseCase = "auto_remediation"
)

func (r CasbIntegrationNewParamsUseCase) IsKnown() bool {
	switch r {
	case CasbIntegrationNewParamsUseCaseCasb, CasbIntegrationNewParamsUseCaseCes, CasbIntegrationNewParamsUseCaseAutoRemediation:
		return true
	}
	return false
}

type CasbIntegrationNewResponseEnvelope struct {
	// The requested item.
	Result CasbIntegrationNewResponse `json:"result" api:"required"`
	// Whether the request succeeded.
	Success bool `json:"success" api:"required"`
	// List of errors.
	Errors []map[string]interface{} `json:"errors"`
	// List of messages.
	Messages []string                               `json:"messages"`
	JSON     casbIntegrationNewResponseEnvelopeJSON `json:"-"`
}

// casbIntegrationNewResponseEnvelopeJSON contains the JSON metadata for the struct
// [CasbIntegrationNewResponseEnvelope]
type casbIntegrationNewResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	Errors      apijson.Field
	Messages    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationNewResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationNewResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type CasbIntegrationUpdateParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Vendor-specific integration configuration.
	Config param.Field[CasbIntegrationUpdateParamsConfig] `json:"config"`
	// Partial credential fields to merge with existing.
	Credentials param.Field[map[string]interface{}] `json:"credentials"`
	// List of DLP profile IDs to associate with the integration.
	DLPProfiles param.Field[[]string] `json:"dlp_profiles" format:"uuid"`
	// Name of the integration.
	Name param.Field[string] `json:"name"`
	// List of permission scopes granted to the integration.
	Permissions param.Field[[]string] `json:"permissions"`
	// List of use case or feature slugs to enroll (e.g., ['casb', 'ces',
	// 'auto_remediation']).
	UseCases param.Field[[]CasbIntegrationUpdateParamsUseCase] `json:"use_cases"`
}

func (r CasbIntegrationUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Vendor-specific integration configuration.
type CasbIntegrationUpdateParamsConfig struct {
	// GitLab-specific configuration. Accepted only for GitLab integrations.
	Gitlab param.Field[CasbIntegrationUpdateParamsConfigGitlab] `json:"gitlab"`
}

func (r CasbIntegrationUpdateParamsConfig) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// GitLab-specific configuration. Accepted only for GitLab integrations.
type CasbIntegrationUpdateParamsConfigGitlab struct {
	// Selected top-level GitLab group IDs as string-encoded positive integers.
	GroupIDs param.Field[[]string] `json:"group_ids"`
	// Selected GitLab project IDs as string-encoded positive integers.
	ProjectIDs param.Field[[]string] `json:"project_ids"`
}

func (r CasbIntegrationUpdateParamsConfigGitlab) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// - `casb` - casb
// - `ces` - ces
// - `auto_remediation` - auto_remediation
type CasbIntegrationUpdateParamsUseCase string

const (
	CasbIntegrationUpdateParamsUseCaseCasb            CasbIntegrationUpdateParamsUseCase = "casb"
	CasbIntegrationUpdateParamsUseCaseCes             CasbIntegrationUpdateParamsUseCase = "ces"
	CasbIntegrationUpdateParamsUseCaseAutoRemediation CasbIntegrationUpdateParamsUseCase = "auto_remediation"
)

func (r CasbIntegrationUpdateParamsUseCase) IsKnown() bool {
	switch r {
	case CasbIntegrationUpdateParamsUseCaseCasb, CasbIntegrationUpdateParamsUseCaseCes, CasbIntegrationUpdateParamsUseCaseAutoRemediation:
		return true
	}
	return false
}

type CasbIntegrationUpdateResponseEnvelope struct {
	// The requested item.
	Result CasbIntegrationUpdateResponse `json:"result" api:"required"`
	// Whether the request succeeded.
	Success bool `json:"success" api:"required"`
	// List of errors.
	Errors []map[string]interface{} `json:"errors"`
	// List of messages.
	Messages []string                                  `json:"messages"`
	JSON     casbIntegrationUpdateResponseEnvelopeJSON `json:"-"`
}

// casbIntegrationUpdateResponseEnvelopeJSON contains the JSON metadata for the
// struct [CasbIntegrationUpdateResponseEnvelope]
type casbIntegrationUpdateResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	Errors      apijson.Field
	Messages    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationUpdateResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationUpdateResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type CasbIntegrationListParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Filter by application/vendor (e.g., GOOGLE_WORKSPACE, MICROSOFT_INTERNAL).
	Application param.Field[string] `query:"application"`
	// Direction to order results.
	Direction param.Field[CasbIntegrationListParamsDirection] `query:"direction"`
	// Filter by DLP enabled status (true/false).
	DLPEnabled param.Field[bool] `query:"dlp_enabled"`
	// Field to order results by.
	Order param.Field[CasbIntegrationListParamsOrder] `query:"order"`
	// Page number within the paginated result set.
	Page param.Field[int64] `query:"page"`
	// Number of results per page.
	PageSize param.Field[int64] `query:"page_size"`
	// Search integrations by name or application.
	Search param.Field[string] `query:"search"`
	// Filter by integration status.
	Status param.Field[CasbIntegrationListParamsStatus] `query:"status"`
	// Filter by enabled use cases (e.g., casb, ces). Matches integrations enrolled in
	// any of the specified values. Can be specified multiple times.
	UseCases param.Field[string] `query:"use_cases"`
}

// URLQuery serializes [CasbIntegrationListParams]'s query parameters as
// `url.Values`.
func (r CasbIntegrationListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// Direction to order results.
type CasbIntegrationListParamsDirection string

const (
	CasbIntegrationListParamsDirectionAsc  CasbIntegrationListParamsDirection = "asc"
	CasbIntegrationListParamsDirectionDesc CasbIntegrationListParamsDirection = "desc"
)

func (r CasbIntegrationListParamsDirection) IsKnown() bool {
	switch r {
	case CasbIntegrationListParamsDirectionAsc, CasbIntegrationListParamsDirectionDesc:
		return true
	}
	return false
}

// Field to order results by.
type CasbIntegrationListParamsOrder string

const (
	CasbIntegrationListParamsOrderApplication CasbIntegrationListParamsOrder = "application"
	CasbIntegrationListParamsOrderCreated     CasbIntegrationListParamsOrder = "created"
	CasbIntegrationListParamsOrderName        CasbIntegrationListParamsOrder = "name"
	CasbIntegrationListParamsOrderStatus      CasbIntegrationListParamsOrder = "status"
)

func (r CasbIntegrationListParamsOrder) IsKnown() bool {
	switch r {
	case CasbIntegrationListParamsOrderApplication, CasbIntegrationListParamsOrderCreated, CasbIntegrationListParamsOrderName, CasbIntegrationListParamsOrderStatus:
		return true
	}
	return false
}

// Filter by integration status.
type CasbIntegrationListParamsStatus string

const (
	CasbIntegrationListParamsStatusHealthy      CasbIntegrationListParamsStatus = "Healthy"
	CasbIntegrationListParamsStatusInitializing CasbIntegrationListParamsStatus = "Initializing"
	CasbIntegrationListParamsStatusOffline      CasbIntegrationListParamsStatus = "Offline"
	CasbIntegrationListParamsStatusUnhealthy    CasbIntegrationListParamsStatus = "Unhealthy"
)

func (r CasbIntegrationListParamsStatus) IsKnown() bool {
	switch r {
	case CasbIntegrationListParamsStatusHealthy, CasbIntegrationListParamsStatusInitializing, CasbIntegrationListParamsStatusOffline, CasbIntegrationListParamsStatusUnhealthy:
		return true
	}
	return false
}

type CasbIntegrationDeleteParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type CasbIntegrationGetParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type CasbIntegrationGetResponseEnvelope struct {
	// The requested item.
	Result CasbIntegrationGetResponse `json:"result" api:"required"`
	// Whether the request succeeded.
	Success bool `json:"success" api:"required"`
	// List of errors.
	Errors []map[string]interface{} `json:"errors"`
	// List of messages.
	Messages []string                               `json:"messages"`
	JSON     casbIntegrationGetResponseEnvelopeJSON `json:"-"`
}

// casbIntegrationGetResponseEnvelopeJSON contains the JSON metadata for the struct
// [CasbIntegrationGetResponseEnvelope]
type casbIntegrationGetResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	Errors      apijson.Field
	Messages    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type CasbIntegrationPauseParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type CasbIntegrationPauseResponseEnvelope struct {
	// The requested item.
	Result CasbIntegrationPauseResponse `json:"result" api:"required"`
	// Whether the request succeeded.
	Success bool `json:"success" api:"required"`
	// List of errors.
	Errors []map[string]interface{} `json:"errors"`
	// List of messages.
	Messages []string                                 `json:"messages"`
	JSON     casbIntegrationPauseResponseEnvelopeJSON `json:"-"`
}

// casbIntegrationPauseResponseEnvelopeJSON contains the JSON metadata for the
// struct [CasbIntegrationPauseResponseEnvelope]
type casbIntegrationPauseResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	Errors      apijson.Field
	Messages    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationPauseResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationPauseResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type CasbIntegrationResumeParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type CasbIntegrationResumeResponseEnvelope struct {
	// The requested item.
	Result CasbIntegrationResumeResponse `json:"result" api:"required"`
	// Whether the request succeeded.
	Success bool `json:"success" api:"required"`
	// List of errors.
	Errors []map[string]interface{} `json:"errors"`
	// List of messages.
	Messages []string                                  `json:"messages"`
	JSON     casbIntegrationResumeResponseEnvelopeJSON `json:"-"`
}

// casbIntegrationResumeResponseEnvelopeJSON contains the JSON metadata for the
// struct [CasbIntegrationResumeResponseEnvelope]
type casbIntegrationResumeResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	Errors      apijson.Field
	Messages    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CasbIntegrationResumeResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r casbIntegrationResumeResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}
