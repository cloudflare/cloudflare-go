// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package firewall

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

// PayloadLoggingService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewPayloadLoggingService] method instead.
type PayloadLoggingService struct {
	Options []option.RequestOption
}

// NewPayloadLoggingService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewPayloadLoggingService(opts ...option.RequestOption) (r *PayloadLoggingService) {
	r = &PayloadLoggingService{}
	r.Options = opts
	return
}

// Creates or replaces the public key that payload logging uses to encrypt matched
// payloads for the account or zone. It applies to every zone in the account or
// zone that has no zone key. Requires a plan that includes payload logging
// (Enterprise); otherwise it returns 403.
func (r *PayloadLoggingService) Update(ctx context.Context, params PayloadLoggingUpdateParams, opts ...option.RequestOption) (res *PayloadLoggingKey, err error) {
	var env PayloadLoggingUpdateResponseEnvelope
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
	path := fmt.Sprintf("%s/%s/firewall/payload_logging/key", accountOrZone, accountOrZoneID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Deletes the payload logging public key of the account or zone.
func (r *PayloadLoggingService) Delete(ctx context.Context, body PayloadLoggingDeleteParams, opts ...option.RequestOption) (res *PayloadLoggingKey, err error) {
	var env PayloadLoggingDeleteResponseEnvelope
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
	path := fmt.Sprintf("%s/%s/firewall/payload_logging/key", accountOrZone, accountOrZoneID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Fetches the public key that payload logging uses to encrypt matched payloads for
// the account or zone.
func (r *PayloadLoggingService) Get(ctx context.Context, query PayloadLoggingGetParams, opts ...option.RequestOption) (res *PayloadLoggingKey, err error) {
	var env PayloadLoggingGetResponseEnvelope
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
	path := fmt.Sprintf("%s/%s/firewall/payload_logging/key", accountOrZone, accountOrZoneID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type PayloadLoggingKey struct {
	// Defines the X25519 public key, as standard base64 of exactly 32 bytes, that
	// encrypts matched payloads. Cloudflare stores only the public key; keep the
	// private key to decrypt logged payloads.
	PublicKey string                `json:"public_key" api:"required"`
	JSON      payloadLoggingKeyJSON `json:"-"`
}

// payloadLoggingKeyJSON contains the JSON metadata for the struct
// [PayloadLoggingKey]
type payloadLoggingKeyJSON struct {
	PublicKey   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PayloadLoggingKey) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r payloadLoggingKeyJSON) RawJSON() string {
	return r.raw
}

type PayloadLoggingKeyParam struct {
	// Defines the X25519 public key, as standard base64 of exactly 32 bytes, that
	// encrypts matched payloads. Cloudflare stores only the public key; keep the
	// private key to decrypt logged payloads.
	PublicKey param.Field[string] `json:"public_key" api:"required"`
}

func (r PayloadLoggingKeyParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type PayloadLoggingUpdateParams struct {
	PayloadLoggingKey PayloadLoggingKeyParam `json:"payload_logging_key" api:"required"`
	// The Account ID to use for this endpoint. Mutually exclusive with the Zone ID.
	AccountID param.Field[string] `path:"account_id"`
	// The Zone ID to use for this endpoint. Mutually exclusive with the Account ID.
	ZoneID param.Field[string] `path:"zone_id"`
}

func (r PayloadLoggingUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r.PayloadLoggingKey)
}

type PayloadLoggingUpdateResponseEnvelope struct {
	Errors   []shared.ResponseInfo `json:"errors" api:"required"`
	Messages []shared.ResponseInfo `json:"messages" api:"required"`
	Result   PayloadLoggingKey     `json:"result" api:"required"`
	// Defines whether the API call was successful.
	Success PayloadLoggingUpdateResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    payloadLoggingUpdateResponseEnvelopeJSON    `json:"-"`
}

// payloadLoggingUpdateResponseEnvelopeJSON contains the JSON metadata for the
// struct [PayloadLoggingUpdateResponseEnvelope]
type payloadLoggingUpdateResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PayloadLoggingUpdateResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r payloadLoggingUpdateResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Defines whether the API call was successful.
type PayloadLoggingUpdateResponseEnvelopeSuccess bool

const (
	PayloadLoggingUpdateResponseEnvelopeSuccessTrue PayloadLoggingUpdateResponseEnvelopeSuccess = true
)

func (r PayloadLoggingUpdateResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case PayloadLoggingUpdateResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type PayloadLoggingDeleteParams struct {
	// The Account ID to use for this endpoint. Mutually exclusive with the Zone ID.
	AccountID param.Field[string] `path:"account_id"`
	// The Zone ID to use for this endpoint. Mutually exclusive with the Account ID.
	ZoneID param.Field[string] `path:"zone_id"`
}

type PayloadLoggingDeleteResponseEnvelope struct {
	Errors   []shared.ResponseInfo `json:"errors" api:"required"`
	Messages []shared.ResponseInfo `json:"messages" api:"required"`
	Result   PayloadLoggingKey     `json:"result" api:"required"`
	// Defines whether the API call was successful.
	Success PayloadLoggingDeleteResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    payloadLoggingDeleteResponseEnvelopeJSON    `json:"-"`
}

// payloadLoggingDeleteResponseEnvelopeJSON contains the JSON metadata for the
// struct [PayloadLoggingDeleteResponseEnvelope]
type payloadLoggingDeleteResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PayloadLoggingDeleteResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r payloadLoggingDeleteResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Defines whether the API call was successful.
type PayloadLoggingDeleteResponseEnvelopeSuccess bool

const (
	PayloadLoggingDeleteResponseEnvelopeSuccessTrue PayloadLoggingDeleteResponseEnvelopeSuccess = true
)

func (r PayloadLoggingDeleteResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case PayloadLoggingDeleteResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type PayloadLoggingGetParams struct {
	// The Account ID to use for this endpoint. Mutually exclusive with the Zone ID.
	AccountID param.Field[string] `path:"account_id"`
	// The Zone ID to use for this endpoint. Mutually exclusive with the Account ID.
	ZoneID param.Field[string] `path:"zone_id"`
}

type PayloadLoggingGetResponseEnvelope struct {
	Errors   []shared.ResponseInfo `json:"errors" api:"required"`
	Messages []shared.ResponseInfo `json:"messages" api:"required"`
	Result   PayloadLoggingKey     `json:"result" api:"required"`
	// Defines whether the API call was successful.
	Success PayloadLoggingGetResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    payloadLoggingGetResponseEnvelopeJSON    `json:"-"`
}

// payloadLoggingGetResponseEnvelopeJSON contains the JSON metadata for the struct
// [PayloadLoggingGetResponseEnvelope]
type payloadLoggingGetResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PayloadLoggingGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r payloadLoggingGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Defines whether the API call was successful.
type PayloadLoggingGetResponseEnvelopeSuccess bool

const (
	PayloadLoggingGetResponseEnvelopeSuccessTrue PayloadLoggingGetResponseEnvelopeSuccess = true
)

func (r PayloadLoggingGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case PayloadLoggingGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
