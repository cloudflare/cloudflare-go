// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package custom_pages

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

// PreviewTokenService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewPreviewTokenService] method instead.
type PreviewTokenService struct {
	Options []option.RequestOption
}

// NewPreviewTokenService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewPreviewTokenService(opts ...option.RequestOption) (r *PreviewTokenService) {
	r = &PreviewTokenService{}
	r.Options = opts
	return
}

// Creates a signed JWT for previewing an account or zone-level custom page before
// it is published.
func (r *PreviewTokenService) New(ctx context.Context, params PreviewTokenNewParams, opts ...option.RequestOption) (res *PreviewTokenNewResponse, err error) {
	var env PreviewTokenNewResponseEnvelope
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
	path := fmt.Sprintf("%s/%s/custom_pages/preview_tokens", accountOrZone, accountOrZoneID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type PreviewTokenNewResponse struct {
	// A signed JWT token used to authenticate the preview request.
	CepJWT string                      `json:"cep_jwt" api:"required"`
	JSON   previewTokenNewResponseJSON `json:"-"`
}

// previewTokenNewResponseJSON contains the JSON metadata for the struct
// [PreviewTokenNewResponse]
type previewTokenNewResponseJSON struct {
	CepJWT      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PreviewTokenNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r previewTokenNewResponseJSON) RawJSON() string {
	return r.raw
}

type PreviewTokenNewParams struct {
	// The preview action type. Required for request parsing but not used in token
	// generation. Typically set to "preview".
	Act param.Field[string] `json:"act" api:"required"`
	// The target custom page type to preview (e.g. "block:waf"). Encoded as the
	// "endpoint" claim in the resulting JWT.
	Target param.Field[string] `json:"target" api:"required"`
	// The URL of the custom page content to preview. Encoded as the "zone" claim in
	// the resulting JWT.
	URL param.Field[string] `json:"url" api:"required" format:"uri"`
	// The Account ID to use for this endpoint. Mutually exclusive with the Zone ID.
	AccountID param.Field[string] `path:"account_id"`
	// The Zone ID to use for this endpoint. Mutually exclusive with the Account ID.
	ZoneID param.Field[string] `path:"zone_id"`
}

func (r PreviewTokenNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type PreviewTokenNewResponseEnvelope struct {
	Errors   []PreviewTokenNewResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []PreviewTokenNewResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success PreviewTokenNewResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  PreviewTokenNewResponse                `json:"result"`
	JSON    previewTokenNewResponseEnvelopeJSON    `json:"-"`
}

// previewTokenNewResponseEnvelopeJSON contains the JSON metadata for the struct
// [PreviewTokenNewResponseEnvelope]
type previewTokenNewResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PreviewTokenNewResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r previewTokenNewResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type PreviewTokenNewResponseEnvelopeErrors struct {
	Code             int64                                       `json:"code" api:"required"`
	Message          string                                      `json:"message" api:"required"`
	DocumentationURL string                                      `json:"documentation_url"`
	Source           PreviewTokenNewResponseEnvelopeErrorsSource `json:"source"`
	JSON             previewTokenNewResponseEnvelopeErrorsJSON   `json:"-"`
}

// previewTokenNewResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [PreviewTokenNewResponseEnvelopeErrors]
type previewTokenNewResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *PreviewTokenNewResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r previewTokenNewResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type PreviewTokenNewResponseEnvelopeErrorsSource struct {
	Pointer string                                          `json:"pointer"`
	JSON    previewTokenNewResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// previewTokenNewResponseEnvelopeErrorsSourceJSON contains the JSON metadata for
// the struct [PreviewTokenNewResponseEnvelopeErrorsSource]
type previewTokenNewResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PreviewTokenNewResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r previewTokenNewResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type PreviewTokenNewResponseEnvelopeMessages struct {
	Code             int64                                         `json:"code" api:"required"`
	Message          string                                        `json:"message" api:"required"`
	DocumentationURL string                                        `json:"documentation_url"`
	Source           PreviewTokenNewResponseEnvelopeMessagesSource `json:"source"`
	JSON             previewTokenNewResponseEnvelopeMessagesJSON   `json:"-"`
}

// previewTokenNewResponseEnvelopeMessagesJSON contains the JSON metadata for the
// struct [PreviewTokenNewResponseEnvelopeMessages]
type previewTokenNewResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *PreviewTokenNewResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r previewTokenNewResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type PreviewTokenNewResponseEnvelopeMessagesSource struct {
	Pointer string                                            `json:"pointer"`
	JSON    previewTokenNewResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// previewTokenNewResponseEnvelopeMessagesSourceJSON contains the JSON metadata for
// the struct [PreviewTokenNewResponseEnvelopeMessagesSource]
type previewTokenNewResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PreviewTokenNewResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r previewTokenNewResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type PreviewTokenNewResponseEnvelopeSuccess bool

const (
	PreviewTokenNewResponseEnvelopeSuccessTrue PreviewTokenNewResponseEnvelopeSuccess = true
)

func (r PreviewTokenNewResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case PreviewTokenNewResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
