// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package hyperdrive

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
	"github.com/cloudflare/cloudflare-go/v7/shared"
)

// MTLSService contains methods and other services that help with interacting with
// the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewMTLSService] method instead.
type MTLSService struct {
	Options []option.RequestOption
}

// NewMTLSService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewMTLSService(opts ...option.RequestOption) (r *MTLSService) {
	r = &MTLSService{}
	r.Options = opts
	return
}

// Enables or disables an uploaded mTLS client or CA certificate for use by
// Hyperdrive. Enabling a certificate starts deploying it to the Cloudflare network
// so Hyperdrive configurations can reference it. A certificate cannot be disabled
// while a Hyperdrive configuration still references it; remove it from those
// configurations first. Requires Account SSL and Certificates Read in addition to
// Hyperdrive Write.
func (r *MTLSService) Bind(ctx context.Context, params MTLSBindParams, opts ...option.RequestOption) (res *MTLSBindResponse, err error) {
	var env MTLSBindResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/hyperdrive/mtls/bind", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type MTLSBindResponse struct {
	// Defines the ID of the certificate.
	ID string `json:"id" api:"required"`
	// Defines the deployment status of the certificate for Hyperdrive.
	BindingStatus MTLSBindResponseBindingStatus `json:"binding_status" api:"required"`
	// Defines the ID of the certificate.
	MTLSCertificateID string               `json:"mtls_certificate_id" api:"required"`
	JSON              mtlsBindResponseJSON `json:"-"`
}

// mtlsBindResponseJSON contains the JSON metadata for the struct
// [MTLSBindResponse]
type mtlsBindResponseJSON struct {
	ID                apijson.Field
	BindingStatus     apijson.Field
	MTLSCertificateID apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *MTLSBindResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r mtlsBindResponseJSON) RawJSON() string {
	return r.raw
}

// Defines the deployment status of the certificate for Hyperdrive.
type MTLSBindResponseBindingStatus string

const (
	MTLSBindResponseBindingStatusActive            MTLSBindResponseBindingStatus = "active"
	MTLSBindResponseBindingStatusInactive          MTLSBindResponseBindingStatus = "inactive"
	MTLSBindResponseBindingStatusPendingDeployment MTLSBindResponseBindingStatus = "pending_deployment"
	MTLSBindResponseBindingStatusPendingDeletion   MTLSBindResponseBindingStatus = "pending_deletion"
	MTLSBindResponseBindingStatusDeleted           MTLSBindResponseBindingStatus = "deleted"
)

func (r MTLSBindResponseBindingStatus) IsKnown() bool {
	switch r {
	case MTLSBindResponseBindingStatusActive, MTLSBindResponseBindingStatusInactive, MTLSBindResponseBindingStatusPendingDeployment, MTLSBindResponseBindingStatusPendingDeletion, MTLSBindResponseBindingStatusDeleted:
		return true
	}
	return false
}

type MTLSBindParams struct {
	// Define configurations using a unique string identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Set to true to enable the certificate for Hyperdrive, or false to disable it.
	Enabled param.Field[bool] `json:"enabled" api:"required"`
	// Specifies the ID of the uploaded mTLS client or CA certificate.
	MTLSCertificateID param.Field[string] `json:"mtls_certificate_id" api:"required" format:"uuid"`
}

func (r MTLSBindParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type MTLSBindResponseEnvelope struct {
	Errors   []shared.ResponseInfo `json:"errors" api:"required"`
	Messages []shared.ResponseInfo `json:"messages" api:"required"`
	Result   MTLSBindResponse      `json:"result" api:"required"`
	// Return the status of the API call success.
	Success MTLSBindResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    mtlsBindResponseEnvelopeJSON    `json:"-"`
}

// mtlsBindResponseEnvelopeJSON contains the JSON metadata for the struct
// [MTLSBindResponseEnvelope]
type mtlsBindResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *MTLSBindResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r mtlsBindResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Return the status of the API call success.
type MTLSBindResponseEnvelopeSuccess bool

const (
	MTLSBindResponseEnvelopeSuccessTrue MTLSBindResponseEnvelopeSuccess = true
)

func (r MTLSBindResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case MTLSBindResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
