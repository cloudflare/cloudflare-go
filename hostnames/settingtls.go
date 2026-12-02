// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package hostnames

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

// SettingTLSService contains methods and other services that help with interacting
// with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSettingTLSService] method instead.
type SettingTLSService struct {
	Options []option.RequestOption
}

// NewSettingTLSService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewSettingTLSService(opts ...option.RequestOption) (r *SettingTLSService) {
	r = &SettingTLSService{}
	r.Options = opts
	return
}

// Update the tls setting value for the hostname.
func (r *SettingTLSService) Update(ctx context.Context, settingID SettingTLSUpdateParamsSettingID, hostname string, params SettingTLSUpdateParams, opts ...option.RequestOption) (res *Setting, err error) {
	var env SettingTLSUpdateResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID.Value == "" {
		err = errors.New("missing required zone_id parameter")
		return nil, err
	}
	if hostname == "" {
		err = errors.New("missing required hostname parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/hostnames/settings/%v/%s", params.ZoneID, settingID, hostname)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// List the requested TLS setting for the hostnames under this zone.
func (r *SettingTLSService) List(ctx context.Context, settingID SettingTLSListParamsSettingID, params SettingTLSListParams, opts ...option.RequestOption) (res *pagination.V4PagePaginationArray[SettingTLSListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if params.ZoneID.Value == "" {
		err = errors.New("missing required zone_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/hostnames/settings/%v", params.ZoneID, settingID)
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

// List the requested TLS setting for the hostnames under this zone.
func (r *SettingTLSService) ListAutoPaging(ctx context.Context, settingID SettingTLSListParamsSettingID, params SettingTLSListParams, opts ...option.RequestOption) *pagination.V4PagePaginationArrayAutoPager[SettingTLSListResponse] {
	return pagination.NewV4PagePaginationArrayAutoPager(r.List(ctx, settingID, params, opts...))
}

// Delete the tls setting value for the hostname.
func (r *SettingTLSService) Delete(ctx context.Context, settingID SettingTLSDeleteParamsSettingID, hostname string, body SettingTLSDeleteParams, opts ...option.RequestOption) (res *SettingTLSDeleteResponse, err error) {
	var env SettingTLSDeleteResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if body.ZoneID.Value == "" {
		err = errors.New("missing required zone_id parameter")
		return nil, err
	}
	if hostname == "" {
		err = errors.New("missing required hostname parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/hostnames/settings/%v/%s", body.ZoneID, settingID, hostname)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Get the requested TLS setting for the hostname.
func (r *SettingTLSService) Get(ctx context.Context, settingID SettingTLSGetParamsSettingID, hostname string, query SettingTLSGetParams, opts ...option.RequestOption) (res *Setting, err error) {
	var env SettingTLSGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.ZoneID.Value == "" {
		err = errors.New("missing required zone_id parameter")
		return nil, err
	}
	if hostname == "" {
		err = errors.New("missing required hostname parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/hostnames/settings/%v/%s", query.ZoneID, settingID, hostname)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type Setting struct {
	// This is the time the tls setting was originally created for this hostname.
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// The hostname for which the tls settings are set.
	Hostname string `json:"hostname"`
	// Deployment status for the given tls setting.
	Status string `json:"status"`
	// This is the time the tls setting was updated.
	UpdatedAt time.Time `json:"updated_at" format:"date-time"`
	// The TLS setting value. The type depends on the `setting_id` used in the request
	// path:
	//
	// - `ciphers`: an array of allowed cipher suite strings in BoringSSL format (e.g.,
	//   `["ECDHE-RSA-AES128-GCM-SHA256", "AES128-GCM-SHA256"]`).
	// - `min_tls_version`: a string indicating the minimum TLS version — one of
	//   `"1.0"`, `"1.1"`, `"1.2"`, or `"1.3"` (e.g., `"1.2"`).
	// - `http2`: a string indicating whether HTTP/2 is enabled — `"on"` or `"off"`
	//   (e.g., `"on"`).
	Value SettingValueUnion `json:"value"`
	JSON  settingJSON       `json:"-"`
}

// settingJSON contains the JSON metadata for the struct [Setting]
type settingJSON struct {
	CreatedAt   apijson.Field
	Hostname    apijson.Field
	Status      apijson.Field
	UpdatedAt   apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *Setting) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r settingJSON) RawJSON() string {
	return r.raw
}

// The TLS setting value. The type depends on the `setting_id` used in the request
// path:
//
//   - `ciphers`: an array of allowed cipher suite strings in BoringSSL format (e.g.,
//     `["ECDHE-RSA-AES128-GCM-SHA256", "AES128-GCM-SHA256"]`).
//   - `min_tls_version`: a string indicating the minimum TLS version — one of
//     `"1.0"`, `"1.1"`, `"1.2"`, or `"1.3"` (e.g., `"1.2"`).
//   - `http2`: a string indicating whether HTTP/2 is enabled — `"on"` or `"off"`
//     (e.g., `"on"`).
//
// Union satisfied by [SettingValueString] or [SettingValueArray].
type SettingValueUnion interface {
	implementsSettingValueUnion()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*SettingValueUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(SettingValueString("")),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(SettingValueArray{}),
		},
	)
}

type SettingValueString string

const (
	SettingValueString1_0 SettingValueString = "1.0"
	SettingValueString1_1 SettingValueString = "1.1"
	SettingValueString1_2 SettingValueString = "1.2"
	SettingValueString1_3 SettingValueString = "1.3"
	SettingValueStringOn  SettingValueString = "on"
	SettingValueStringOff SettingValueString = "off"
)

func (r SettingValueString) IsKnown() bool {
	switch r {
	case SettingValueString1_0, SettingValueString1_1, SettingValueString1_2, SettingValueString1_3, SettingValueStringOn, SettingValueStringOff:
		return true
	}
	return false
}

func (r SettingValueString) implementsSettingValueUnion() {}

func (r SettingValueString) implementsSettingValueUnionParam() {}

type SettingValueArray []string

func (r SettingValueArray) implementsSettingValueUnion() {}

// The TLS setting value. The type depends on the `setting_id` used in the request
// path:
//
//   - `ciphers`: an array of allowed cipher suite strings in BoringSSL format (e.g.,
//     `["ECDHE-RSA-AES128-GCM-SHA256", "AES128-GCM-SHA256"]`).
//   - `min_tls_version`: a string indicating the minimum TLS version — one of
//     `"1.0"`, `"1.1"`, `"1.2"`, or `"1.3"` (e.g., `"1.2"`).
//   - `http2`: a string indicating whether HTTP/2 is enabled — `"on"` or `"off"`
//     (e.g., `"on"`).
//
// Satisfied by [hostnames.SettingValueString], [hostnames.SettingValueArrayParam].
type SettingValueUnionParam interface {
	implementsSettingValueUnionParam()
}

type SettingValueArrayParam []string

func (r SettingValueArrayParam) implementsSettingValueUnionParam() {}

type SettingTLSListResponse struct {
	// This is the time the tls setting was originally created for this hostname.
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// The hostname for which the tls settings are set.
	Hostname string `json:"hostname"`
	// Deployment status for the given tls setting.
	Status string `json:"status"`
	// This is the time the tls setting was updated.
	UpdatedAt time.Time `json:"updated_at" format:"date-time"`
	// The TLS setting value. The type depends on the `setting_id` used in the request
	// path:
	//
	// - `ciphers`: an array of allowed cipher suite strings in BoringSSL format (e.g.,
	//   `["ECDHE-RSA-AES128-GCM-SHA256", "AES128-GCM-SHA256"]`).
	// - `min_tls_version`: a string indicating the minimum TLS version — one of
	//   `"1.0"`, `"1.1"`, `"1.2"`, or `"1.3"` (e.g., `"1.2"`).
	// - `http2`: a string indicating whether HTTP/2 is enabled — `"on"` or `"off"`
	//   (e.g., `"on"`).
	Value SettingValueUnion          `json:"value"`
	JSON  settingTLSListResponseJSON `json:"-"`
}

// settingTLSListResponseJSON contains the JSON metadata for the struct
// [SettingTLSListResponse]
type settingTLSListResponseJSON struct {
	CreatedAt   apijson.Field
	Hostname    apijson.Field
	Status      apijson.Field
	UpdatedAt   apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SettingTLSListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r settingTLSListResponseJSON) RawJSON() string {
	return r.raw
}

type SettingTLSDeleteResponse struct {
	// This is the time the tls setting was originally created for this hostname.
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// The hostname for which the tls settings are set.
	Hostname string `json:"hostname"`
	// Deployment status for the given tls setting.
	Status string `json:"status"`
	// This is the time the tls setting was updated.
	UpdatedAt time.Time `json:"updated_at" format:"date-time"`
	// The TLS setting value. The type depends on the `setting_id` used in the request
	// path:
	//
	// - `ciphers`: an array of allowed cipher suite strings in BoringSSL format (e.g.,
	//   `["ECDHE-RSA-AES128-GCM-SHA256", "AES128-GCM-SHA256"]`).
	// - `min_tls_version`: a string indicating the minimum TLS version — one of
	//   `"1.0"`, `"1.1"`, `"1.2"`, or `"1.3"` (e.g., `"1.2"`).
	// - `http2`: a string indicating whether HTTP/2 is enabled — `"on"` or `"off"`
	//   (e.g., `"on"`).
	Value SettingValueUnion            `json:"value"`
	JSON  settingTLSDeleteResponseJSON `json:"-"`
}

// settingTLSDeleteResponseJSON contains the JSON metadata for the struct
// [SettingTLSDeleteResponse]
type settingTLSDeleteResponseJSON struct {
	CreatedAt   apijson.Field
	Hostname    apijson.Field
	Status      apijson.Field
	UpdatedAt   apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SettingTLSDeleteResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r settingTLSDeleteResponseJSON) RawJSON() string {
	return r.raw
}

type SettingTLSUpdateParams struct {
	// Identifier.
	ZoneID param.Field[string] `path:"zone_id" api:"required"`
	// The TLS setting value. The type depends on the `setting_id` used in the request
	// path:
	//
	// - `ciphers`: an array of allowed cipher suite strings in BoringSSL format (e.g.,
	//   `["ECDHE-RSA-AES128-GCM-SHA256", "AES128-GCM-SHA256"]`).
	// - `min_tls_version`: a string indicating the minimum TLS version — one of
	//   `"1.0"`, `"1.1"`, `"1.2"`, or `"1.3"` (e.g., `"1.2"`).
	// - `http2`: a string indicating whether HTTP/2 is enabled — `"on"` or `"off"`
	//   (e.g., `"on"`).
	Value param.Field[SettingValueUnionParam] `json:"value" api:"required"`
}

func (r SettingTLSUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The TLS Setting name. The value type depends on the setting:
//
//   - `ciphers`: value is an array of cipher suite strings (e.g.,
//     `["ECDHE-RSA-AES128-GCM-SHA256", "AES128-GCM-SHA256"]`).
//   - `min_tls_version`: value is a TLS version string (`"1.0"`, `"1.1"`, `"1.2"`,
//     or `"1.3"`).
//   - `http2`: value is `"on"` or `"off"`.
type SettingTLSUpdateParamsSettingID string

const (
	SettingTLSUpdateParamsSettingIDCiphers       SettingTLSUpdateParamsSettingID = "ciphers"
	SettingTLSUpdateParamsSettingIDMinTLSVersion SettingTLSUpdateParamsSettingID = "min_tls_version"
	SettingTLSUpdateParamsSettingIDHTTP2         SettingTLSUpdateParamsSettingID = "http2"
)

func (r SettingTLSUpdateParamsSettingID) IsKnown() bool {
	switch r {
	case SettingTLSUpdateParamsSettingIDCiphers, SettingTLSUpdateParamsSettingIDMinTLSVersion, SettingTLSUpdateParamsSettingIDHTTP2:
		return true
	}
	return false
}

type SettingTLSUpdateResponseEnvelope struct {
	Errors   []SettingTLSUpdateResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []SettingTLSUpdateResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success SettingTLSUpdateResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  Setting                                 `json:"result"`
	JSON    settingTLSUpdateResponseEnvelopeJSON    `json:"-"`
}

// settingTLSUpdateResponseEnvelopeJSON contains the JSON metadata for the struct
// [SettingTLSUpdateResponseEnvelope]
type settingTLSUpdateResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SettingTLSUpdateResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r settingTLSUpdateResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type SettingTLSUpdateResponseEnvelopeErrors struct {
	Code             int64                                        `json:"code" api:"required"`
	Message          string                                       `json:"message" api:"required"`
	DocumentationURL string                                       `json:"documentation_url"`
	Source           SettingTLSUpdateResponseEnvelopeErrorsSource `json:"source"`
	JSON             settingTLSUpdateResponseEnvelopeErrorsJSON   `json:"-"`
}

// settingTLSUpdateResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [SettingTLSUpdateResponseEnvelopeErrors]
type settingTLSUpdateResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *SettingTLSUpdateResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r settingTLSUpdateResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type SettingTLSUpdateResponseEnvelopeErrorsSource struct {
	Pointer string                                           `json:"pointer"`
	JSON    settingTLSUpdateResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// settingTLSUpdateResponseEnvelopeErrorsSourceJSON contains the JSON metadata for
// the struct [SettingTLSUpdateResponseEnvelopeErrorsSource]
type settingTLSUpdateResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SettingTLSUpdateResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r settingTLSUpdateResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type SettingTLSUpdateResponseEnvelopeMessages struct {
	Code             int64                                          `json:"code" api:"required"`
	Message          string                                         `json:"message" api:"required"`
	DocumentationURL string                                         `json:"documentation_url"`
	Source           SettingTLSUpdateResponseEnvelopeMessagesSource `json:"source"`
	JSON             settingTLSUpdateResponseEnvelopeMessagesJSON   `json:"-"`
}

// settingTLSUpdateResponseEnvelopeMessagesJSON contains the JSON metadata for the
// struct [SettingTLSUpdateResponseEnvelopeMessages]
type settingTLSUpdateResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *SettingTLSUpdateResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r settingTLSUpdateResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type SettingTLSUpdateResponseEnvelopeMessagesSource struct {
	Pointer string                                             `json:"pointer"`
	JSON    settingTLSUpdateResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// settingTLSUpdateResponseEnvelopeMessagesSourceJSON contains the JSON metadata
// for the struct [SettingTLSUpdateResponseEnvelopeMessagesSource]
type settingTLSUpdateResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SettingTLSUpdateResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r settingTLSUpdateResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type SettingTLSUpdateResponseEnvelopeSuccess bool

const (
	SettingTLSUpdateResponseEnvelopeSuccessTrue SettingTLSUpdateResponseEnvelopeSuccess = true
)

func (r SettingTLSUpdateResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case SettingTLSUpdateResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type SettingTLSListParams struct {
	// Identifier.
	ZoneID param.Field[string] `path:"zone_id" api:"required"`
	// Alias for per_page. Defaults to 50 when neither per_page nor limit is provided.
	// Takes precedence over per_page. Values above 1000 are capped at 1000.
	Limit param.Field[int64] `query:"limit"`
	// Number of results to skip. Defaults to 0. Takes precedence over page, including
	// when offset is 0.
	Offset param.Field[int64] `query:"offset"`
	// Page number, starting at 1. Defaults to 1. Ignored when offset is provided.
	Page param.Field[int64] `query:"page"`
	// Number of results per page. Defaults to 50 when neither per_page nor limit is
	// provided. Ignored when limit is provided. Values above 1000 are capped at 1000.
	PerPage param.Field[int64] `query:"per_page"`
}

// URLQuery serializes [SettingTLSListParams]'s query parameters as `url.Values`.
func (r SettingTLSListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// The TLS Setting name. The value type depends on the setting:
//
//   - `ciphers`: value is an array of cipher suite strings (e.g.,
//     `["ECDHE-RSA-AES128-GCM-SHA256", "AES128-GCM-SHA256"]`).
//   - `min_tls_version`: value is a TLS version string (`"1.0"`, `"1.1"`, `"1.2"`,
//     or `"1.3"`).
//   - `http2`: value is `"on"` or `"off"`.
type SettingTLSListParamsSettingID string

const (
	SettingTLSListParamsSettingIDCiphers       SettingTLSListParamsSettingID = "ciphers"
	SettingTLSListParamsSettingIDMinTLSVersion SettingTLSListParamsSettingID = "min_tls_version"
	SettingTLSListParamsSettingIDHTTP2         SettingTLSListParamsSettingID = "http2"
)

func (r SettingTLSListParamsSettingID) IsKnown() bool {
	switch r {
	case SettingTLSListParamsSettingIDCiphers, SettingTLSListParamsSettingIDMinTLSVersion, SettingTLSListParamsSettingIDHTTP2:
		return true
	}
	return false
}

type SettingTLSDeleteParams struct {
	// Identifier.
	ZoneID param.Field[string] `path:"zone_id" api:"required"`
}

// The TLS Setting name. The value type depends on the setting:
//
//   - `ciphers`: value is an array of cipher suite strings (e.g.,
//     `["ECDHE-RSA-AES128-GCM-SHA256", "AES128-GCM-SHA256"]`).
//   - `min_tls_version`: value is a TLS version string (`"1.0"`, `"1.1"`, `"1.2"`,
//     or `"1.3"`).
//   - `http2`: value is `"on"` or `"off"`.
type SettingTLSDeleteParamsSettingID string

const (
	SettingTLSDeleteParamsSettingIDCiphers       SettingTLSDeleteParamsSettingID = "ciphers"
	SettingTLSDeleteParamsSettingIDMinTLSVersion SettingTLSDeleteParamsSettingID = "min_tls_version"
	SettingTLSDeleteParamsSettingIDHTTP2         SettingTLSDeleteParamsSettingID = "http2"
)

func (r SettingTLSDeleteParamsSettingID) IsKnown() bool {
	switch r {
	case SettingTLSDeleteParamsSettingIDCiphers, SettingTLSDeleteParamsSettingIDMinTLSVersion, SettingTLSDeleteParamsSettingIDHTTP2:
		return true
	}
	return false
}

type SettingTLSDeleteResponseEnvelope struct {
	Errors   []SettingTLSDeleteResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []SettingTLSDeleteResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success SettingTLSDeleteResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  SettingTLSDeleteResponse                `json:"result"`
	JSON    settingTLSDeleteResponseEnvelopeJSON    `json:"-"`
}

// settingTLSDeleteResponseEnvelopeJSON contains the JSON metadata for the struct
// [SettingTLSDeleteResponseEnvelope]
type settingTLSDeleteResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SettingTLSDeleteResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r settingTLSDeleteResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type SettingTLSDeleteResponseEnvelopeErrors struct {
	Code             int64                                        `json:"code" api:"required"`
	Message          string                                       `json:"message" api:"required"`
	DocumentationURL string                                       `json:"documentation_url"`
	Source           SettingTLSDeleteResponseEnvelopeErrorsSource `json:"source"`
	JSON             settingTLSDeleteResponseEnvelopeErrorsJSON   `json:"-"`
}

// settingTLSDeleteResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [SettingTLSDeleteResponseEnvelopeErrors]
type settingTLSDeleteResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *SettingTLSDeleteResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r settingTLSDeleteResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type SettingTLSDeleteResponseEnvelopeErrorsSource struct {
	Pointer string                                           `json:"pointer"`
	JSON    settingTLSDeleteResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// settingTLSDeleteResponseEnvelopeErrorsSourceJSON contains the JSON metadata for
// the struct [SettingTLSDeleteResponseEnvelopeErrorsSource]
type settingTLSDeleteResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SettingTLSDeleteResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r settingTLSDeleteResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type SettingTLSDeleteResponseEnvelopeMessages struct {
	Code             int64                                          `json:"code" api:"required"`
	Message          string                                         `json:"message" api:"required"`
	DocumentationURL string                                         `json:"documentation_url"`
	Source           SettingTLSDeleteResponseEnvelopeMessagesSource `json:"source"`
	JSON             settingTLSDeleteResponseEnvelopeMessagesJSON   `json:"-"`
}

// settingTLSDeleteResponseEnvelopeMessagesJSON contains the JSON metadata for the
// struct [SettingTLSDeleteResponseEnvelopeMessages]
type settingTLSDeleteResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *SettingTLSDeleteResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r settingTLSDeleteResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type SettingTLSDeleteResponseEnvelopeMessagesSource struct {
	Pointer string                                             `json:"pointer"`
	JSON    settingTLSDeleteResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// settingTLSDeleteResponseEnvelopeMessagesSourceJSON contains the JSON metadata
// for the struct [SettingTLSDeleteResponseEnvelopeMessagesSource]
type settingTLSDeleteResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SettingTLSDeleteResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r settingTLSDeleteResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type SettingTLSDeleteResponseEnvelopeSuccess bool

const (
	SettingTLSDeleteResponseEnvelopeSuccessTrue SettingTLSDeleteResponseEnvelopeSuccess = true
)

func (r SettingTLSDeleteResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case SettingTLSDeleteResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type SettingTLSGetParams struct {
	// Identifier.
	ZoneID param.Field[string] `path:"zone_id" api:"required"`
}

// The TLS Setting name. The value type depends on the setting:
//
//   - `ciphers`: value is an array of cipher suite strings (e.g.,
//     `["ECDHE-RSA-AES128-GCM-SHA256", "AES128-GCM-SHA256"]`).
//   - `min_tls_version`: value is a TLS version string (`"1.0"`, `"1.1"`, `"1.2"`,
//     or `"1.3"`).
//   - `http2`: value is `"on"` or `"off"`.
type SettingTLSGetParamsSettingID string

const (
	SettingTLSGetParamsSettingIDCiphers       SettingTLSGetParamsSettingID = "ciphers"
	SettingTLSGetParamsSettingIDMinTLSVersion SettingTLSGetParamsSettingID = "min_tls_version"
	SettingTLSGetParamsSettingIDHTTP2         SettingTLSGetParamsSettingID = "http2"
)

func (r SettingTLSGetParamsSettingID) IsKnown() bool {
	switch r {
	case SettingTLSGetParamsSettingIDCiphers, SettingTLSGetParamsSettingIDMinTLSVersion, SettingTLSGetParamsSettingIDHTTP2:
		return true
	}
	return false
}

type SettingTLSGetResponseEnvelope struct {
	Errors   []SettingTLSGetResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []SettingTLSGetResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success SettingTLSGetResponseEnvelopeSuccess `json:"success" api:"required"`
	Result  Setting                              `json:"result"`
	JSON    settingTLSGetResponseEnvelopeJSON    `json:"-"`
}

// settingTLSGetResponseEnvelopeJSON contains the JSON metadata for the struct
// [SettingTLSGetResponseEnvelope]
type settingTLSGetResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SettingTLSGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r settingTLSGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type SettingTLSGetResponseEnvelopeErrors struct {
	Code             int64                                     `json:"code" api:"required"`
	Message          string                                    `json:"message" api:"required"`
	DocumentationURL string                                    `json:"documentation_url"`
	Source           SettingTLSGetResponseEnvelopeErrorsSource `json:"source"`
	JSON             settingTLSGetResponseEnvelopeErrorsJSON   `json:"-"`
}

// settingTLSGetResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [SettingTLSGetResponseEnvelopeErrors]
type settingTLSGetResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *SettingTLSGetResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r settingTLSGetResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type SettingTLSGetResponseEnvelopeErrorsSource struct {
	Pointer string                                        `json:"pointer"`
	JSON    settingTLSGetResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// settingTLSGetResponseEnvelopeErrorsSourceJSON contains the JSON metadata for the
// struct [SettingTLSGetResponseEnvelopeErrorsSource]
type settingTLSGetResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SettingTLSGetResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r settingTLSGetResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type SettingTLSGetResponseEnvelopeMessages struct {
	Code             int64                                       `json:"code" api:"required"`
	Message          string                                      `json:"message" api:"required"`
	DocumentationURL string                                      `json:"documentation_url"`
	Source           SettingTLSGetResponseEnvelopeMessagesSource `json:"source"`
	JSON             settingTLSGetResponseEnvelopeMessagesJSON   `json:"-"`
}

// settingTLSGetResponseEnvelopeMessagesJSON contains the JSON metadata for the
// struct [SettingTLSGetResponseEnvelopeMessages]
type settingTLSGetResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *SettingTLSGetResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r settingTLSGetResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type SettingTLSGetResponseEnvelopeMessagesSource struct {
	Pointer string                                          `json:"pointer"`
	JSON    settingTLSGetResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// settingTLSGetResponseEnvelopeMessagesSourceJSON contains the JSON metadata for
// the struct [SettingTLSGetResponseEnvelopeMessagesSource]
type settingTLSGetResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SettingTLSGetResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r settingTLSGetResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type SettingTLSGetResponseEnvelopeSuccess bool

const (
	SettingTLSGetResponseEnvelopeSuccessTrue SettingTLSGetResponseEnvelopeSuccess = true
)

func (r SettingTLSGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case SettingTLSGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
