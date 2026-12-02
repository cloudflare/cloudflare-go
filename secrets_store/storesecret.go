// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package secrets_store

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

// StoreSecretService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewStoreSecretService] method instead.
type StoreSecretService struct {
	Options []option.RequestOption
}

// NewStoreSecretService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewStoreSecretService(opts ...option.RequestOption) (r *StoreSecretService) {
	r = &StoreSecretService{}
	r.Options = opts
	return
}

// Creates a secret in the account.
func (r *StoreSecretService) New(ctx context.Context, storeID string, params StoreSecretNewParams, opts ...option.RequestOption) (res *pagination.SinglePage[StoreSecretNewResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if storeID == "" {
		err = errors.New("missing required store_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/secrets_store/stores/%s/secrets", params.AccountID, storeID)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, path, params, &res, opts...)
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

// Creates a secret in the account.
func (r *StoreSecretService) NewAutoPaging(ctx context.Context, storeID string, params StoreSecretNewParams, opts ...option.RequestOption) *pagination.SinglePageAutoPager[StoreSecretNewResponse] {
	return pagination.NewSinglePageAutoPager(r.New(ctx, storeID, params, opts...))
}

// Lists all store secrets.
func (r *StoreSecretService) List(ctx context.Context, storeID string, params StoreSecretListParams, opts ...option.RequestOption) (res *pagination.V4PagePaginationArray[StoreSecretListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if storeID == "" {
		err = errors.New("missing required store_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/secrets_store/stores/%s/secrets", params.AccountID, storeID)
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

// Lists all store secrets.
func (r *StoreSecretService) ListAutoPaging(ctx context.Context, storeID string, params StoreSecretListParams, opts ...option.RequestOption) *pagination.V4PagePaginationArrayAutoPager[StoreSecretListResponse] {
	return pagination.NewV4PagePaginationArrayAutoPager(r.List(ctx, storeID, params, opts...))
}

// Deletes a single secret.
func (r *StoreSecretService) Delete(ctx context.Context, storeID string, secretID string, body StoreSecretDeleteParams, opts ...option.RequestOption) (res *StoreSecretDeleteResponse, err error) {
	var env StoreSecretDeleteResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if body.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if storeID == "" {
		err = errors.New("missing required store_id parameter")
		return nil, err
	}
	if secretID == "" {
		err = errors.New("missing required secret_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/secrets_store/stores/%s/secrets/%s", body.AccountID, storeID, secretID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Deletes one or more secrets.
func (r *StoreSecretService) BulkDelete(ctx context.Context, storeID string, body StoreSecretBulkDeleteParams, opts ...option.RequestOption) (res *StoreSecretBulkDeleteResponse, err error) {
	var env StoreSecretBulkDeleteResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if body.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if storeID == "" {
		err = errors.New("missing required store_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/secrets_store/stores/%s/secrets", body.AccountID, storeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Creates a duplicate of the secret, keeping the value.
func (r *StoreSecretService) Duplicate(ctx context.Context, storeID string, secretID string, params StoreSecretDuplicateParams, opts ...option.RequestOption) (res *StoreSecretDuplicateResponse, err error) {
	var env StoreSecretDuplicateResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if storeID == "" {
		err = errors.New("missing required store_id parameter")
		return nil, err
	}
	if secretID == "" {
		err = errors.New("missing required secret_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/secrets_store/stores/%s/secrets/%s/duplicate", params.AccountID, storeID, secretID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Updates a single secret.
func (r *StoreSecretService) Edit(ctx context.Context, storeID string, secretID string, params StoreSecretEditParams, opts ...option.RequestOption) (res *StoreSecretEditResponse, err error) {
	var env StoreSecretEditResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if storeID == "" {
		err = errors.New("missing required store_id parameter")
		return nil, err
	}
	if secretID == "" {
		err = errors.New("missing required secret_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/secrets_store/stores/%s/secrets/%s", params.AccountID, storeID, secretID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Returns details of a single secret.
func (r *StoreSecretService) Get(ctx context.Context, storeID string, secretID string, query StoreSecretGetParams, opts ...option.RequestOption) (res *StoreSecretGetResponse, err error) {
	var env StoreSecretGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if storeID == "" {
		err = errors.New("missing required store_id parameter")
		return nil, err
	}
	if secretID == "" {
		err = errors.New("missing required secret_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/secrets_store/stores/%s/secrets/%s", query.AccountID, storeID, secretID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type StoreSecretNewResponse struct {
	// Secret identifier tag.
	ID string `json:"id" api:"required"`
	// When the secret was created.
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// When the secret was modified.
	Modified time.Time `json:"modified" api:"required" format:"date-time"`
	// The name of the secret.
	Name   string                       `json:"name" api:"required"`
	Status StoreSecretNewResponseStatus `json:"status" api:"required"`
	// Store Identifier.
	StoreID string `json:"store_id" api:"required"`
	// Freeform text describing the secret.
	Comment string `json:"comment"`
	// The list of services that can use this secret, or null when the secret inherits
	// its store's scopes. Set it to null in a patch to inherit again. An empty list
	// lets no service use the secret.
	Scopes []StoreSecretNewResponseScope `json:"scopes" api:"nullable"`
	JSON   storeSecretNewResponseJSON    `json:"-"`
}

// storeSecretNewResponseJSON contains the JSON metadata for the struct
// [StoreSecretNewResponse]
type storeSecretNewResponseJSON struct {
	ID          apijson.Field
	Created     apijson.Field
	Modified    apijson.Field
	Name        apijson.Field
	Status      apijson.Field
	StoreID     apijson.Field
	Comment     apijson.Field
	Scopes      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretNewResponseJSON) RawJSON() string {
	return r.raw
}

type StoreSecretNewResponseStatus string

const (
	StoreSecretNewResponseStatusPending StoreSecretNewResponseStatus = "pending"
	StoreSecretNewResponseStatusActive  StoreSecretNewResponseStatus = "active"
	StoreSecretNewResponseStatusDeleted StoreSecretNewResponseStatus = "deleted"
)

func (r StoreSecretNewResponseStatus) IsKnown() bool {
	switch r {
	case StoreSecretNewResponseStatusPending, StoreSecretNewResponseStatusActive, StoreSecretNewResponseStatusDeleted:
		return true
	}
	return false
}

type StoreSecretNewResponseScope string

const (
	StoreSecretNewResponseScopeWorkers    StoreSecretNewResponseScope = "workers"
	StoreSecretNewResponseScopeAIGateway  StoreSecretNewResponseScope = "ai_gateway"
	StoreSecretNewResponseScopeDEX        StoreSecretNewResponseScope = "dex"
	StoreSecretNewResponseScopeAccess     StoreSecretNewResponseScope = "access"
	StoreSecretNewResponseScopeContainers StoreSecretNewResponseScope = "containers"
	StoreSecretNewResponseScopeWebsearch  StoreSecretNewResponseScope = "websearch"
	StoreSecretNewResponseScopeAgents     StoreSecretNewResponseScope = "agents"
)

func (r StoreSecretNewResponseScope) IsKnown() bool {
	switch r {
	case StoreSecretNewResponseScopeWorkers, StoreSecretNewResponseScopeAIGateway, StoreSecretNewResponseScopeDEX, StoreSecretNewResponseScopeAccess, StoreSecretNewResponseScopeContainers, StoreSecretNewResponseScopeWebsearch, StoreSecretNewResponseScopeAgents:
		return true
	}
	return false
}

type StoreSecretListResponse struct {
	// Secret identifier tag.
	ID string `json:"id" api:"required"`
	// When the secret was created.
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// When the secret was modified.
	Modified time.Time `json:"modified" api:"required" format:"date-time"`
	// The name of the secret.
	Name   string                        `json:"name" api:"required"`
	Status StoreSecretListResponseStatus `json:"status" api:"required"`
	// Store Identifier.
	StoreID string `json:"store_id" api:"required"`
	// Freeform text describing the secret.
	Comment string `json:"comment"`
	// The list of services that can use this secret, or null when the secret inherits
	// its store's scopes. Set it to null in a patch to inherit again. An empty list
	// lets no service use the secret.
	Scopes []StoreSecretListResponseScope `json:"scopes" api:"nullable"`
	JSON   storeSecretListResponseJSON    `json:"-"`
}

// storeSecretListResponseJSON contains the JSON metadata for the struct
// [StoreSecretListResponse]
type storeSecretListResponseJSON struct {
	ID          apijson.Field
	Created     apijson.Field
	Modified    apijson.Field
	Name        apijson.Field
	Status      apijson.Field
	StoreID     apijson.Field
	Comment     apijson.Field
	Scopes      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretListResponseJSON) RawJSON() string {
	return r.raw
}

type StoreSecretListResponseStatus string

const (
	StoreSecretListResponseStatusPending StoreSecretListResponseStatus = "pending"
	StoreSecretListResponseStatusActive  StoreSecretListResponseStatus = "active"
	StoreSecretListResponseStatusDeleted StoreSecretListResponseStatus = "deleted"
)

func (r StoreSecretListResponseStatus) IsKnown() bool {
	switch r {
	case StoreSecretListResponseStatusPending, StoreSecretListResponseStatusActive, StoreSecretListResponseStatusDeleted:
		return true
	}
	return false
}

type StoreSecretListResponseScope string

const (
	StoreSecretListResponseScopeWorkers    StoreSecretListResponseScope = "workers"
	StoreSecretListResponseScopeAIGateway  StoreSecretListResponseScope = "ai_gateway"
	StoreSecretListResponseScopeDEX        StoreSecretListResponseScope = "dex"
	StoreSecretListResponseScopeAccess     StoreSecretListResponseScope = "access"
	StoreSecretListResponseScopeContainers StoreSecretListResponseScope = "containers"
	StoreSecretListResponseScopeWebsearch  StoreSecretListResponseScope = "websearch"
	StoreSecretListResponseScopeAgents     StoreSecretListResponseScope = "agents"
)

func (r StoreSecretListResponseScope) IsKnown() bool {
	switch r {
	case StoreSecretListResponseScopeWorkers, StoreSecretListResponseScopeAIGateway, StoreSecretListResponseScopeDEX, StoreSecretListResponseScopeAccess, StoreSecretListResponseScopeContainers, StoreSecretListResponseScopeWebsearch, StoreSecretListResponseScopeAgents:
		return true
	}
	return false
}

type StoreSecretDeleteResponse = interface{}

type StoreSecretBulkDeleteResponse = interface{}

type StoreSecretDuplicateResponse struct {
	// Secret identifier tag.
	ID string `json:"id" api:"required"`
	// When the secret was created.
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// When the secret was modified.
	Modified time.Time `json:"modified" api:"required" format:"date-time"`
	// The name of the secret.
	Name   string                             `json:"name" api:"required"`
	Status StoreSecretDuplicateResponseStatus `json:"status" api:"required"`
	// Store Identifier.
	StoreID string `json:"store_id" api:"required"`
	// Freeform text describing the secret.
	Comment string `json:"comment"`
	// The list of services that can use this secret, or null when the secret inherits
	// its store's scopes. Set it to null in a patch to inherit again. An empty list
	// lets no service use the secret.
	Scopes []StoreSecretDuplicateResponseScope `json:"scopes" api:"nullable"`
	JSON   storeSecretDuplicateResponseJSON    `json:"-"`
}

// storeSecretDuplicateResponseJSON contains the JSON metadata for the struct
// [StoreSecretDuplicateResponse]
type storeSecretDuplicateResponseJSON struct {
	ID          apijson.Field
	Created     apijson.Field
	Modified    apijson.Field
	Name        apijson.Field
	Status      apijson.Field
	StoreID     apijson.Field
	Comment     apijson.Field
	Scopes      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretDuplicateResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretDuplicateResponseJSON) RawJSON() string {
	return r.raw
}

type StoreSecretDuplicateResponseStatus string

const (
	StoreSecretDuplicateResponseStatusPending StoreSecretDuplicateResponseStatus = "pending"
	StoreSecretDuplicateResponseStatusActive  StoreSecretDuplicateResponseStatus = "active"
	StoreSecretDuplicateResponseStatusDeleted StoreSecretDuplicateResponseStatus = "deleted"
)

func (r StoreSecretDuplicateResponseStatus) IsKnown() bool {
	switch r {
	case StoreSecretDuplicateResponseStatusPending, StoreSecretDuplicateResponseStatusActive, StoreSecretDuplicateResponseStatusDeleted:
		return true
	}
	return false
}

type StoreSecretDuplicateResponseScope string

const (
	StoreSecretDuplicateResponseScopeWorkers    StoreSecretDuplicateResponseScope = "workers"
	StoreSecretDuplicateResponseScopeAIGateway  StoreSecretDuplicateResponseScope = "ai_gateway"
	StoreSecretDuplicateResponseScopeDEX        StoreSecretDuplicateResponseScope = "dex"
	StoreSecretDuplicateResponseScopeAccess     StoreSecretDuplicateResponseScope = "access"
	StoreSecretDuplicateResponseScopeContainers StoreSecretDuplicateResponseScope = "containers"
	StoreSecretDuplicateResponseScopeWebsearch  StoreSecretDuplicateResponseScope = "websearch"
	StoreSecretDuplicateResponseScopeAgents     StoreSecretDuplicateResponseScope = "agents"
)

func (r StoreSecretDuplicateResponseScope) IsKnown() bool {
	switch r {
	case StoreSecretDuplicateResponseScopeWorkers, StoreSecretDuplicateResponseScopeAIGateway, StoreSecretDuplicateResponseScopeDEX, StoreSecretDuplicateResponseScopeAccess, StoreSecretDuplicateResponseScopeContainers, StoreSecretDuplicateResponseScopeWebsearch, StoreSecretDuplicateResponseScopeAgents:
		return true
	}
	return false
}

type StoreSecretEditResponse struct {
	// Secret identifier tag.
	ID string `json:"id" api:"required"`
	// When the secret was created.
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// When the secret was modified.
	Modified time.Time `json:"modified" api:"required" format:"date-time"`
	// The name of the secret.
	Name   string                        `json:"name" api:"required"`
	Status StoreSecretEditResponseStatus `json:"status" api:"required"`
	// Store Identifier.
	StoreID string `json:"store_id" api:"required"`
	// Freeform text describing the secret.
	Comment string `json:"comment"`
	// The list of services that can use this secret, or null when the secret inherits
	// its store's scopes. Set it to null in a patch to inherit again. An empty list
	// lets no service use the secret.
	Scopes []StoreSecretEditResponseScope `json:"scopes" api:"nullable"`
	JSON   storeSecretEditResponseJSON    `json:"-"`
}

// storeSecretEditResponseJSON contains the JSON metadata for the struct
// [StoreSecretEditResponse]
type storeSecretEditResponseJSON struct {
	ID          apijson.Field
	Created     apijson.Field
	Modified    apijson.Field
	Name        apijson.Field
	Status      apijson.Field
	StoreID     apijson.Field
	Comment     apijson.Field
	Scopes      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretEditResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretEditResponseJSON) RawJSON() string {
	return r.raw
}

type StoreSecretEditResponseStatus string

const (
	StoreSecretEditResponseStatusPending StoreSecretEditResponseStatus = "pending"
	StoreSecretEditResponseStatusActive  StoreSecretEditResponseStatus = "active"
	StoreSecretEditResponseStatusDeleted StoreSecretEditResponseStatus = "deleted"
)

func (r StoreSecretEditResponseStatus) IsKnown() bool {
	switch r {
	case StoreSecretEditResponseStatusPending, StoreSecretEditResponseStatusActive, StoreSecretEditResponseStatusDeleted:
		return true
	}
	return false
}

type StoreSecretEditResponseScope string

const (
	StoreSecretEditResponseScopeWorkers    StoreSecretEditResponseScope = "workers"
	StoreSecretEditResponseScopeAIGateway  StoreSecretEditResponseScope = "ai_gateway"
	StoreSecretEditResponseScopeDEX        StoreSecretEditResponseScope = "dex"
	StoreSecretEditResponseScopeAccess     StoreSecretEditResponseScope = "access"
	StoreSecretEditResponseScopeContainers StoreSecretEditResponseScope = "containers"
	StoreSecretEditResponseScopeWebsearch  StoreSecretEditResponseScope = "websearch"
	StoreSecretEditResponseScopeAgents     StoreSecretEditResponseScope = "agents"
)

func (r StoreSecretEditResponseScope) IsKnown() bool {
	switch r {
	case StoreSecretEditResponseScopeWorkers, StoreSecretEditResponseScopeAIGateway, StoreSecretEditResponseScopeDEX, StoreSecretEditResponseScopeAccess, StoreSecretEditResponseScopeContainers, StoreSecretEditResponseScopeWebsearch, StoreSecretEditResponseScopeAgents:
		return true
	}
	return false
}

type StoreSecretGetResponse struct {
	// Secret identifier tag.
	ID string `json:"id" api:"required"`
	// When the secret was created.
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// When the secret was modified.
	Modified time.Time `json:"modified" api:"required" format:"date-time"`
	// The name of the secret.
	Name   string                       `json:"name" api:"required"`
	Status StoreSecretGetResponseStatus `json:"status" api:"required"`
	// Store Identifier.
	StoreID string `json:"store_id" api:"required"`
	// Freeform text describing the secret.
	Comment string `json:"comment"`
	// The list of services that can use this secret, or null when the secret inherits
	// its store's scopes. Set it to null in a patch to inherit again. An empty list
	// lets no service use the secret.
	Scopes []StoreSecretGetResponseScope `json:"scopes" api:"nullable"`
	JSON   storeSecretGetResponseJSON    `json:"-"`
}

// storeSecretGetResponseJSON contains the JSON metadata for the struct
// [StoreSecretGetResponse]
type storeSecretGetResponseJSON struct {
	ID          apijson.Field
	Created     apijson.Field
	Modified    apijson.Field
	Name        apijson.Field
	Status      apijson.Field
	StoreID     apijson.Field
	Comment     apijson.Field
	Scopes      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretGetResponseJSON) RawJSON() string {
	return r.raw
}

type StoreSecretGetResponseStatus string

const (
	StoreSecretGetResponseStatusPending StoreSecretGetResponseStatus = "pending"
	StoreSecretGetResponseStatusActive  StoreSecretGetResponseStatus = "active"
	StoreSecretGetResponseStatusDeleted StoreSecretGetResponseStatus = "deleted"
)

func (r StoreSecretGetResponseStatus) IsKnown() bool {
	switch r {
	case StoreSecretGetResponseStatusPending, StoreSecretGetResponseStatusActive, StoreSecretGetResponseStatusDeleted:
		return true
	}
	return false
}

type StoreSecretGetResponseScope string

const (
	StoreSecretGetResponseScopeWorkers    StoreSecretGetResponseScope = "workers"
	StoreSecretGetResponseScopeAIGateway  StoreSecretGetResponseScope = "ai_gateway"
	StoreSecretGetResponseScopeDEX        StoreSecretGetResponseScope = "dex"
	StoreSecretGetResponseScopeAccess     StoreSecretGetResponseScope = "access"
	StoreSecretGetResponseScopeContainers StoreSecretGetResponseScope = "containers"
	StoreSecretGetResponseScopeWebsearch  StoreSecretGetResponseScope = "websearch"
	StoreSecretGetResponseScopeAgents     StoreSecretGetResponseScope = "agents"
)

func (r StoreSecretGetResponseScope) IsKnown() bool {
	switch r {
	case StoreSecretGetResponseScopeWorkers, StoreSecretGetResponseScopeAIGateway, StoreSecretGetResponseScopeDEX, StoreSecretGetResponseScopeAccess, StoreSecretGetResponseScopeContainers, StoreSecretGetResponseScopeWebsearch, StoreSecretGetResponseScopeAgents:
		return true
	}
	return false
}

type StoreSecretNewParams struct {
	AccountID param.Field[string]        `path:"account_id" api:"required"`
	Body      []StoreSecretNewParamsBody `json:"body" api:"required"`
}

func (r StoreSecretNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r.Body)
}

type StoreSecretNewParamsBody struct {
	// The name of the secret.
	Name param.Field[string] `json:"name" api:"required"`
	// The value of the secret. Maximum 64 KiB (65,536 bytes). Note that this is 'write
	// only' - the API never returns this value; it exists only to create or modify
	// secrets.
	Value param.Field[string] `json:"value" api:"required"`
	// Freeform text describing the secret.
	Comment param.Field[string] `json:"comment"`
	// The list of services that can use this secret. Omit it on create or duplicate to
	// inherit the store's scopes. An empty list lets no service use the secret.
	Scopes param.Field[[]StoreSecretNewParamsBodyScope] `json:"scopes"`
}

func (r StoreSecretNewParamsBody) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type StoreSecretNewParamsBodyScope string

const (
	StoreSecretNewParamsBodyScopeWorkers    StoreSecretNewParamsBodyScope = "workers"
	StoreSecretNewParamsBodyScopeAIGateway  StoreSecretNewParamsBodyScope = "ai_gateway"
	StoreSecretNewParamsBodyScopeDEX        StoreSecretNewParamsBodyScope = "dex"
	StoreSecretNewParamsBodyScopeAccess     StoreSecretNewParamsBodyScope = "access"
	StoreSecretNewParamsBodyScopeContainers StoreSecretNewParamsBodyScope = "containers"
	StoreSecretNewParamsBodyScopeWebsearch  StoreSecretNewParamsBodyScope = "websearch"
	StoreSecretNewParamsBodyScopeAgents     StoreSecretNewParamsBodyScope = "agents"
)

func (r StoreSecretNewParamsBodyScope) IsKnown() bool {
	switch r {
	case StoreSecretNewParamsBodyScopeWorkers, StoreSecretNewParamsBodyScopeAIGateway, StoreSecretNewParamsBodyScopeDEX, StoreSecretNewParamsBodyScopeAccess, StoreSecretNewParamsBodyScopeContainers, StoreSecretNewParamsBodyScopeWebsearch, StoreSecretNewParamsBodyScopeAgents:
		return true
	}
	return false
}

type StoreSecretListParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Direction to sort objects.
	Direction param.Field[StoreSecretListParamsDirection] `query:"direction"`
	// Order secrets by values in the given field.
	Order param.Field[StoreSecretListParamsOrder] `query:"order"`
	// Page number.
	Page param.Field[int64] `query:"page"`
	// Number of objects to return per page.
	PerPage param.Field[int64] `query:"per_page"`
	// Only secrets with the given scopes will be returned.
	Scopes param.Field[[]StoreSecretListParamsScope] `query:"scopes"`
	// Search secrets using a filter string, filtering across name and comment.
	Search param.Field[string] `query:"search"`
}

// URLQuery serializes [StoreSecretListParams]'s query parameters as `url.Values`.
func (r StoreSecretListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// Direction to sort objects.
type StoreSecretListParamsDirection string

const (
	StoreSecretListParamsDirectionAsc  StoreSecretListParamsDirection = "asc"
	StoreSecretListParamsDirectionDesc StoreSecretListParamsDirection = "desc"
)

func (r StoreSecretListParamsDirection) IsKnown() bool {
	switch r {
	case StoreSecretListParamsDirectionAsc, StoreSecretListParamsDirectionDesc:
		return true
	}
	return false
}

// Order secrets by values in the given field.
type StoreSecretListParamsOrder string

const (
	StoreSecretListParamsOrderName     StoreSecretListParamsOrder = "name"
	StoreSecretListParamsOrderComment  StoreSecretListParamsOrder = "comment"
	StoreSecretListParamsOrderCreated  StoreSecretListParamsOrder = "created"
	StoreSecretListParamsOrderModified StoreSecretListParamsOrder = "modified"
	StoreSecretListParamsOrderStatus   StoreSecretListParamsOrder = "status"
)

func (r StoreSecretListParamsOrder) IsKnown() bool {
	switch r {
	case StoreSecretListParamsOrderName, StoreSecretListParamsOrderComment, StoreSecretListParamsOrderCreated, StoreSecretListParamsOrderModified, StoreSecretListParamsOrderStatus:
		return true
	}
	return false
}

type StoreSecretListParamsScope string

const (
	StoreSecretListParamsScopeWorkers    StoreSecretListParamsScope = "workers"
	StoreSecretListParamsScopeAIGateway  StoreSecretListParamsScope = "ai_gateway"
	StoreSecretListParamsScopeDEX        StoreSecretListParamsScope = "dex"
	StoreSecretListParamsScopeAccess     StoreSecretListParamsScope = "access"
	StoreSecretListParamsScopeContainers StoreSecretListParamsScope = "containers"
	StoreSecretListParamsScopeWebsearch  StoreSecretListParamsScope = "websearch"
	StoreSecretListParamsScopeAgents     StoreSecretListParamsScope = "agents"
)

func (r StoreSecretListParamsScope) IsKnown() bool {
	switch r {
	case StoreSecretListParamsScopeWorkers, StoreSecretListParamsScopeAIGateway, StoreSecretListParamsScopeDEX, StoreSecretListParamsScopeAccess, StoreSecretListParamsScopeContainers, StoreSecretListParamsScopeWebsearch, StoreSecretListParamsScopeAgents:
		return true
	}
	return false
}

type StoreSecretDeleteParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type StoreSecretDeleteResponseEnvelope struct {
	Errors   []StoreSecretDeleteResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []StoreSecretDeleteResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success StoreSecretDeleteResponseEnvelopeSuccess `json:"success" api:"required"`
	// Result is null for delete operations.
	Result StoreSecretDeleteResponse             `json:"result" api:"nullable"`
	JSON   storeSecretDeleteResponseEnvelopeJSON `json:"-"`
}

// storeSecretDeleteResponseEnvelopeJSON contains the JSON metadata for the struct
// [StoreSecretDeleteResponseEnvelope]
type storeSecretDeleteResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretDeleteResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretDeleteResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type StoreSecretDeleteResponseEnvelopeErrors struct {
	Code             int64                                         `json:"code" api:"required"`
	Message          string                                        `json:"message" api:"required"`
	DocumentationURL string                                        `json:"documentation_url"`
	Source           StoreSecretDeleteResponseEnvelopeErrorsSource `json:"source"`
	JSON             storeSecretDeleteResponseEnvelopeErrorsJSON   `json:"-"`
}

// storeSecretDeleteResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [StoreSecretDeleteResponseEnvelopeErrors]
type storeSecretDeleteResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *StoreSecretDeleteResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretDeleteResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type StoreSecretDeleteResponseEnvelopeErrorsSource struct {
	Pointer string                                            `json:"pointer"`
	JSON    storeSecretDeleteResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// storeSecretDeleteResponseEnvelopeErrorsSourceJSON contains the JSON metadata for
// the struct [StoreSecretDeleteResponseEnvelopeErrorsSource]
type storeSecretDeleteResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretDeleteResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretDeleteResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type StoreSecretDeleteResponseEnvelopeMessages struct {
	Code             int64                                           `json:"code" api:"required"`
	Message          string                                          `json:"message" api:"required"`
	DocumentationURL string                                          `json:"documentation_url"`
	Source           StoreSecretDeleteResponseEnvelopeMessagesSource `json:"source"`
	JSON             storeSecretDeleteResponseEnvelopeMessagesJSON   `json:"-"`
}

// storeSecretDeleteResponseEnvelopeMessagesJSON contains the JSON metadata for the
// struct [StoreSecretDeleteResponseEnvelopeMessages]
type storeSecretDeleteResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *StoreSecretDeleteResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretDeleteResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type StoreSecretDeleteResponseEnvelopeMessagesSource struct {
	Pointer string                                              `json:"pointer"`
	JSON    storeSecretDeleteResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// storeSecretDeleteResponseEnvelopeMessagesSourceJSON contains the JSON metadata
// for the struct [StoreSecretDeleteResponseEnvelopeMessagesSource]
type storeSecretDeleteResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretDeleteResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretDeleteResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type StoreSecretDeleteResponseEnvelopeSuccess bool

const (
	StoreSecretDeleteResponseEnvelopeSuccessTrue StoreSecretDeleteResponseEnvelopeSuccess = true
)

func (r StoreSecretDeleteResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case StoreSecretDeleteResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type StoreSecretBulkDeleteParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type StoreSecretBulkDeleteResponseEnvelope struct {
	Errors   []StoreSecretBulkDeleteResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []StoreSecretBulkDeleteResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success StoreSecretBulkDeleteResponseEnvelopeSuccess `json:"success" api:"required"`
	// Result is null for delete operations.
	Result StoreSecretBulkDeleteResponse             `json:"result" api:"nullable"`
	JSON   storeSecretBulkDeleteResponseEnvelopeJSON `json:"-"`
}

// storeSecretBulkDeleteResponseEnvelopeJSON contains the JSON metadata for the
// struct [StoreSecretBulkDeleteResponseEnvelope]
type storeSecretBulkDeleteResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretBulkDeleteResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretBulkDeleteResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type StoreSecretBulkDeleteResponseEnvelopeErrors struct {
	Code             int64                                             `json:"code" api:"required"`
	Message          string                                            `json:"message" api:"required"`
	DocumentationURL string                                            `json:"documentation_url"`
	Source           StoreSecretBulkDeleteResponseEnvelopeErrorsSource `json:"source"`
	JSON             storeSecretBulkDeleteResponseEnvelopeErrorsJSON   `json:"-"`
}

// storeSecretBulkDeleteResponseEnvelopeErrorsJSON contains the JSON metadata for
// the struct [StoreSecretBulkDeleteResponseEnvelopeErrors]
type storeSecretBulkDeleteResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *StoreSecretBulkDeleteResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretBulkDeleteResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type StoreSecretBulkDeleteResponseEnvelopeErrorsSource struct {
	Pointer string                                                `json:"pointer"`
	JSON    storeSecretBulkDeleteResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// storeSecretBulkDeleteResponseEnvelopeErrorsSourceJSON contains the JSON metadata
// for the struct [StoreSecretBulkDeleteResponseEnvelopeErrorsSource]
type storeSecretBulkDeleteResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretBulkDeleteResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretBulkDeleteResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type StoreSecretBulkDeleteResponseEnvelopeMessages struct {
	Code             int64                                               `json:"code" api:"required"`
	Message          string                                              `json:"message" api:"required"`
	DocumentationURL string                                              `json:"documentation_url"`
	Source           StoreSecretBulkDeleteResponseEnvelopeMessagesSource `json:"source"`
	JSON             storeSecretBulkDeleteResponseEnvelopeMessagesJSON   `json:"-"`
}

// storeSecretBulkDeleteResponseEnvelopeMessagesJSON contains the JSON metadata for
// the struct [StoreSecretBulkDeleteResponseEnvelopeMessages]
type storeSecretBulkDeleteResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *StoreSecretBulkDeleteResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretBulkDeleteResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type StoreSecretBulkDeleteResponseEnvelopeMessagesSource struct {
	Pointer string                                                  `json:"pointer"`
	JSON    storeSecretBulkDeleteResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// storeSecretBulkDeleteResponseEnvelopeMessagesSourceJSON contains the JSON
// metadata for the struct [StoreSecretBulkDeleteResponseEnvelopeMessagesSource]
type storeSecretBulkDeleteResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretBulkDeleteResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretBulkDeleteResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type StoreSecretBulkDeleteResponseEnvelopeSuccess bool

const (
	StoreSecretBulkDeleteResponseEnvelopeSuccessTrue StoreSecretBulkDeleteResponseEnvelopeSuccess = true
)

func (r StoreSecretBulkDeleteResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case StoreSecretBulkDeleteResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type StoreSecretDuplicateParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// The name of the secret.
	Name param.Field[string] `json:"name" api:"required"`
	// Freeform text describing the secret.
	Comment param.Field[string] `json:"comment"`
	// The list of services that can use this secret. Omit it on create or duplicate to
	// inherit the store's scopes. An empty list lets no service use the secret.
	Scopes param.Field[[]StoreSecretDuplicateParamsScope] `json:"scopes"`
}

func (r StoreSecretDuplicateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type StoreSecretDuplicateParamsScope string

const (
	StoreSecretDuplicateParamsScopeWorkers    StoreSecretDuplicateParamsScope = "workers"
	StoreSecretDuplicateParamsScopeAIGateway  StoreSecretDuplicateParamsScope = "ai_gateway"
	StoreSecretDuplicateParamsScopeDEX        StoreSecretDuplicateParamsScope = "dex"
	StoreSecretDuplicateParamsScopeAccess     StoreSecretDuplicateParamsScope = "access"
	StoreSecretDuplicateParamsScopeContainers StoreSecretDuplicateParamsScope = "containers"
	StoreSecretDuplicateParamsScopeWebsearch  StoreSecretDuplicateParamsScope = "websearch"
	StoreSecretDuplicateParamsScopeAgents     StoreSecretDuplicateParamsScope = "agents"
)

func (r StoreSecretDuplicateParamsScope) IsKnown() bool {
	switch r {
	case StoreSecretDuplicateParamsScopeWorkers, StoreSecretDuplicateParamsScopeAIGateway, StoreSecretDuplicateParamsScopeDEX, StoreSecretDuplicateParamsScopeAccess, StoreSecretDuplicateParamsScopeContainers, StoreSecretDuplicateParamsScopeWebsearch, StoreSecretDuplicateParamsScopeAgents:
		return true
	}
	return false
}

type StoreSecretDuplicateResponseEnvelope struct {
	Errors   []StoreSecretDuplicateResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []StoreSecretDuplicateResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success StoreSecretDuplicateResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  StoreSecretDuplicateResponse                `json:"result"`
	JSON    storeSecretDuplicateResponseEnvelopeJSON    `json:"-"`
}

// storeSecretDuplicateResponseEnvelopeJSON contains the JSON metadata for the
// struct [StoreSecretDuplicateResponseEnvelope]
type storeSecretDuplicateResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretDuplicateResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretDuplicateResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type StoreSecretDuplicateResponseEnvelopeErrors struct {
	Code             int64                                            `json:"code" api:"required"`
	Message          string                                           `json:"message" api:"required"`
	DocumentationURL string                                           `json:"documentation_url"`
	Source           StoreSecretDuplicateResponseEnvelopeErrorsSource `json:"source"`
	JSON             storeSecretDuplicateResponseEnvelopeErrorsJSON   `json:"-"`
}

// storeSecretDuplicateResponseEnvelopeErrorsJSON contains the JSON metadata for
// the struct [StoreSecretDuplicateResponseEnvelopeErrors]
type storeSecretDuplicateResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *StoreSecretDuplicateResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretDuplicateResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type StoreSecretDuplicateResponseEnvelopeErrorsSource struct {
	Pointer string                                               `json:"pointer"`
	JSON    storeSecretDuplicateResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// storeSecretDuplicateResponseEnvelopeErrorsSourceJSON contains the JSON metadata
// for the struct [StoreSecretDuplicateResponseEnvelopeErrorsSource]
type storeSecretDuplicateResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretDuplicateResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretDuplicateResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type StoreSecretDuplicateResponseEnvelopeMessages struct {
	Code             int64                                              `json:"code" api:"required"`
	Message          string                                             `json:"message" api:"required"`
	DocumentationURL string                                             `json:"documentation_url"`
	Source           StoreSecretDuplicateResponseEnvelopeMessagesSource `json:"source"`
	JSON             storeSecretDuplicateResponseEnvelopeMessagesJSON   `json:"-"`
}

// storeSecretDuplicateResponseEnvelopeMessagesJSON contains the JSON metadata for
// the struct [StoreSecretDuplicateResponseEnvelopeMessages]
type storeSecretDuplicateResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *StoreSecretDuplicateResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretDuplicateResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type StoreSecretDuplicateResponseEnvelopeMessagesSource struct {
	Pointer string                                                 `json:"pointer"`
	JSON    storeSecretDuplicateResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// storeSecretDuplicateResponseEnvelopeMessagesSourceJSON contains the JSON
// metadata for the struct [StoreSecretDuplicateResponseEnvelopeMessagesSource]
type storeSecretDuplicateResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretDuplicateResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretDuplicateResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type StoreSecretDuplicateResponseEnvelopeSuccess bool

const (
	StoreSecretDuplicateResponseEnvelopeSuccessTrue StoreSecretDuplicateResponseEnvelopeSuccess = true
)

func (r StoreSecretDuplicateResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case StoreSecretDuplicateResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type StoreSecretEditParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Freeform text describing the secret.
	Comment param.Field[string] `json:"comment"`
	// The list of services that can use this secret, or null when the secret inherits
	// its store's scopes. Set it to null in a patch to inherit again. An empty list
	// lets no service use the secret.
	Scopes param.Field[[]StoreSecretEditParamsScope] `json:"scopes"`
	// The value of the secret. Maximum 64 KiB (65,536 bytes). Note that this is 'write
	// only' - the API never returns this value; it exists only to create or modify
	// secrets.
	Value param.Field[string] `json:"value"`
}

func (r StoreSecretEditParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type StoreSecretEditParamsScope string

const (
	StoreSecretEditParamsScopeWorkers    StoreSecretEditParamsScope = "workers"
	StoreSecretEditParamsScopeAIGateway  StoreSecretEditParamsScope = "ai_gateway"
	StoreSecretEditParamsScopeDEX        StoreSecretEditParamsScope = "dex"
	StoreSecretEditParamsScopeAccess     StoreSecretEditParamsScope = "access"
	StoreSecretEditParamsScopeContainers StoreSecretEditParamsScope = "containers"
	StoreSecretEditParamsScopeWebsearch  StoreSecretEditParamsScope = "websearch"
	StoreSecretEditParamsScopeAgents     StoreSecretEditParamsScope = "agents"
)

func (r StoreSecretEditParamsScope) IsKnown() bool {
	switch r {
	case StoreSecretEditParamsScopeWorkers, StoreSecretEditParamsScopeAIGateway, StoreSecretEditParamsScopeDEX, StoreSecretEditParamsScopeAccess, StoreSecretEditParamsScopeContainers, StoreSecretEditParamsScopeWebsearch, StoreSecretEditParamsScopeAgents:
		return true
	}
	return false
}

type StoreSecretEditResponseEnvelope struct {
	Errors   []StoreSecretEditResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []StoreSecretEditResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success StoreSecretEditResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  StoreSecretEditResponse                `json:"result"`
	JSON    storeSecretEditResponseEnvelopeJSON    `json:"-"`
}

// storeSecretEditResponseEnvelopeJSON contains the JSON metadata for the struct
// [StoreSecretEditResponseEnvelope]
type storeSecretEditResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretEditResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretEditResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type StoreSecretEditResponseEnvelopeErrors struct {
	Code             int64                                       `json:"code" api:"required"`
	Message          string                                      `json:"message" api:"required"`
	DocumentationURL string                                      `json:"documentation_url"`
	Source           StoreSecretEditResponseEnvelopeErrorsSource `json:"source"`
	JSON             storeSecretEditResponseEnvelopeErrorsJSON   `json:"-"`
}

// storeSecretEditResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [StoreSecretEditResponseEnvelopeErrors]
type storeSecretEditResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *StoreSecretEditResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretEditResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type StoreSecretEditResponseEnvelopeErrorsSource struct {
	Pointer string                                          `json:"pointer"`
	JSON    storeSecretEditResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// storeSecretEditResponseEnvelopeErrorsSourceJSON contains the JSON metadata for
// the struct [StoreSecretEditResponseEnvelopeErrorsSource]
type storeSecretEditResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretEditResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretEditResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type StoreSecretEditResponseEnvelopeMessages struct {
	Code             int64                                         `json:"code" api:"required"`
	Message          string                                        `json:"message" api:"required"`
	DocumentationURL string                                        `json:"documentation_url"`
	Source           StoreSecretEditResponseEnvelopeMessagesSource `json:"source"`
	JSON             storeSecretEditResponseEnvelopeMessagesJSON   `json:"-"`
}

// storeSecretEditResponseEnvelopeMessagesJSON contains the JSON metadata for the
// struct [StoreSecretEditResponseEnvelopeMessages]
type storeSecretEditResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *StoreSecretEditResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretEditResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type StoreSecretEditResponseEnvelopeMessagesSource struct {
	Pointer string                                            `json:"pointer"`
	JSON    storeSecretEditResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// storeSecretEditResponseEnvelopeMessagesSourceJSON contains the JSON metadata for
// the struct [StoreSecretEditResponseEnvelopeMessagesSource]
type storeSecretEditResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretEditResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretEditResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type StoreSecretEditResponseEnvelopeSuccess bool

const (
	StoreSecretEditResponseEnvelopeSuccessTrue StoreSecretEditResponseEnvelopeSuccess = true
)

func (r StoreSecretEditResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case StoreSecretEditResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type StoreSecretGetParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type StoreSecretGetResponseEnvelope struct {
	Errors   []StoreSecretGetResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []StoreSecretGetResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success StoreSecretGetResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  StoreSecretGetResponse                `json:"result"`
	JSON    storeSecretGetResponseEnvelopeJSON    `json:"-"`
}

// storeSecretGetResponseEnvelopeJSON contains the JSON metadata for the struct
// [StoreSecretGetResponseEnvelope]
type storeSecretGetResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type StoreSecretGetResponseEnvelopeErrors struct {
	Code             int64                                      `json:"code" api:"required"`
	Message          string                                     `json:"message" api:"required"`
	DocumentationURL string                                     `json:"documentation_url"`
	Source           StoreSecretGetResponseEnvelopeErrorsSource `json:"source"`
	JSON             storeSecretGetResponseEnvelopeErrorsJSON   `json:"-"`
}

// storeSecretGetResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [StoreSecretGetResponseEnvelopeErrors]
type storeSecretGetResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *StoreSecretGetResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretGetResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type StoreSecretGetResponseEnvelopeErrorsSource struct {
	Pointer string                                         `json:"pointer"`
	JSON    storeSecretGetResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// storeSecretGetResponseEnvelopeErrorsSourceJSON contains the JSON metadata for
// the struct [StoreSecretGetResponseEnvelopeErrorsSource]
type storeSecretGetResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretGetResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretGetResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type StoreSecretGetResponseEnvelopeMessages struct {
	Code             int64                                        `json:"code" api:"required"`
	Message          string                                       `json:"message" api:"required"`
	DocumentationURL string                                       `json:"documentation_url"`
	Source           StoreSecretGetResponseEnvelopeMessagesSource `json:"source"`
	JSON             storeSecretGetResponseEnvelopeMessagesJSON   `json:"-"`
}

// storeSecretGetResponseEnvelopeMessagesJSON contains the JSON metadata for the
// struct [StoreSecretGetResponseEnvelopeMessages]
type storeSecretGetResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *StoreSecretGetResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretGetResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type StoreSecretGetResponseEnvelopeMessagesSource struct {
	Pointer string                                           `json:"pointer"`
	JSON    storeSecretGetResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// storeSecretGetResponseEnvelopeMessagesSourceJSON contains the JSON metadata for
// the struct [StoreSecretGetResponseEnvelopeMessagesSource]
type storeSecretGetResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StoreSecretGetResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r storeSecretGetResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type StoreSecretGetResponseEnvelopeSuccess bool

const (
	StoreSecretGetResponseEnvelopeSuccessTrue StoreSecretGetResponseEnvelopeSuccess = true
)

func (r StoreSecretGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case StoreSecretGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
