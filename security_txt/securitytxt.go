// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package security_txt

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

// Security.txt configuration for a zone, including vulnerability reporting
// contacts, disclosure policies, and other information published at
// `/.well-known/security.txt` when enabled.
//
// SecurityTXTService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSecurityTXTService] method instead.
type SecurityTXTService struct {
	Options []option.RequestOption
}

// NewSecurityTXTService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewSecurityTXTService(opts ...option.RequestOption) (r *SecurityTXTService) {
	r = &SecurityTXTService{}
	r.Options = opts
	return
}

// Updates the security.txt file configuration for a zone, which provides security
// researchers with vulnerability reporting information.
func (r *SecurityTXTService) Update(ctx context.Context, params SecurityTXTUpdateParams, opts ...option.RequestOption) (res *SecurityTXTUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID.Value == "" {
		err = errors.New("missing required zone_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/security-center/securitytxt", params.ZoneID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Removes the security.txt file configuration for a zone. The
// /.well-known/security.txt endpoint will no longer be served.
func (r *SecurityTXTService) Delete(ctx context.Context, body SecurityTXTDeleteParams, opts ...option.RequestOption) (res *SecurityTXTDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if body.ZoneID.Value == "" {
		err = errors.New("missing required zone_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/security-center/securitytxt", body.ZoneID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Retrieves the current security.txt file configuration for a zone, used for
// security vulnerability reporting.
func (r *SecurityTXTService) Get(ctx context.Context, query SecurityTXTGetParams, opts ...option.RequestOption) (res *SecurityTXTGetResponse, err error) {
	var env SecurityTXTGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.ZoneID.Value == "" {
		err = errors.New("missing required zone_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/security-center/securitytxt", query.ZoneID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type SecurityTXTUpdateResponse struct {
	Errors   []SecurityTXTUpdateResponseError   `json:"errors" api:"required"`
	Messages []SecurityTXTUpdateResponseMessage `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success SecurityTXTUpdateResponseSuccess `json:"success" api:"required"`
	JSON    securityTXTUpdateResponseJSON    `json:"-"`
}

// securityTXTUpdateResponseJSON contains the JSON metadata for the struct
// [SecurityTXTUpdateResponse]
type securityTXTUpdateResponseJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SecurityTXTUpdateResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r securityTXTUpdateResponseJSON) RawJSON() string {
	return r.raw
}

type SecurityTXTUpdateResponseError struct {
	Code             int64                                 `json:"code" api:"required"`
	Message          string                                `json:"message" api:"required"`
	DocumentationURL string                                `json:"documentation_url"`
	Source           SecurityTXTUpdateResponseErrorsSource `json:"source"`
	JSON             securityTXTUpdateResponseErrorJSON    `json:"-"`
}

// securityTXTUpdateResponseErrorJSON contains the JSON metadata for the struct
// [SecurityTXTUpdateResponseError]
type securityTXTUpdateResponseErrorJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *SecurityTXTUpdateResponseError) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r securityTXTUpdateResponseErrorJSON) RawJSON() string {
	return r.raw
}

type SecurityTXTUpdateResponseErrorsSource struct {
	Pointer string                                    `json:"pointer"`
	JSON    securityTXTUpdateResponseErrorsSourceJSON `json:"-"`
}

// securityTXTUpdateResponseErrorsSourceJSON contains the JSON metadata for the
// struct [SecurityTXTUpdateResponseErrorsSource]
type securityTXTUpdateResponseErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SecurityTXTUpdateResponseErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r securityTXTUpdateResponseErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type SecurityTXTUpdateResponseMessage struct {
	Code             int64                                   `json:"code" api:"required"`
	Message          string                                  `json:"message" api:"required"`
	DocumentationURL string                                  `json:"documentation_url"`
	Source           SecurityTXTUpdateResponseMessagesSource `json:"source"`
	JSON             securityTXTUpdateResponseMessageJSON    `json:"-"`
}

// securityTXTUpdateResponseMessageJSON contains the JSON metadata for the struct
// [SecurityTXTUpdateResponseMessage]
type securityTXTUpdateResponseMessageJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *SecurityTXTUpdateResponseMessage) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r securityTXTUpdateResponseMessageJSON) RawJSON() string {
	return r.raw
}

type SecurityTXTUpdateResponseMessagesSource struct {
	Pointer string                                      `json:"pointer"`
	JSON    securityTXTUpdateResponseMessagesSourceJSON `json:"-"`
}

// securityTXTUpdateResponseMessagesSourceJSON contains the JSON metadata for the
// struct [SecurityTXTUpdateResponseMessagesSource]
type securityTXTUpdateResponseMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SecurityTXTUpdateResponseMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r securityTXTUpdateResponseMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type SecurityTXTUpdateResponseSuccess bool

const (
	SecurityTXTUpdateResponseSuccessTrue SecurityTXTUpdateResponseSuccess = true
)

func (r SecurityTXTUpdateResponseSuccess) IsKnown() bool {
	switch r {
	case SecurityTXTUpdateResponseSuccessTrue:
		return true
	}
	return false
}

type SecurityTXTDeleteResponse struct {
	Errors   []SecurityTXTDeleteResponseError   `json:"errors" api:"required"`
	Messages []SecurityTXTDeleteResponseMessage `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success SecurityTXTDeleteResponseSuccess `json:"success" api:"required"`
	JSON    securityTXTDeleteResponseJSON    `json:"-"`
}

// securityTXTDeleteResponseJSON contains the JSON metadata for the struct
// [SecurityTXTDeleteResponse]
type securityTXTDeleteResponseJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SecurityTXTDeleteResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r securityTXTDeleteResponseJSON) RawJSON() string {
	return r.raw
}

type SecurityTXTDeleteResponseError struct {
	Code             int64                                 `json:"code" api:"required"`
	Message          string                                `json:"message" api:"required"`
	DocumentationURL string                                `json:"documentation_url"`
	Source           SecurityTXTDeleteResponseErrorsSource `json:"source"`
	JSON             securityTXTDeleteResponseErrorJSON    `json:"-"`
}

// securityTXTDeleteResponseErrorJSON contains the JSON metadata for the struct
// [SecurityTXTDeleteResponseError]
type securityTXTDeleteResponseErrorJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *SecurityTXTDeleteResponseError) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r securityTXTDeleteResponseErrorJSON) RawJSON() string {
	return r.raw
}

type SecurityTXTDeleteResponseErrorsSource struct {
	Pointer string                                    `json:"pointer"`
	JSON    securityTXTDeleteResponseErrorsSourceJSON `json:"-"`
}

// securityTXTDeleteResponseErrorsSourceJSON contains the JSON metadata for the
// struct [SecurityTXTDeleteResponseErrorsSource]
type securityTXTDeleteResponseErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SecurityTXTDeleteResponseErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r securityTXTDeleteResponseErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type SecurityTXTDeleteResponseMessage struct {
	Code             int64                                   `json:"code" api:"required"`
	Message          string                                  `json:"message" api:"required"`
	DocumentationURL string                                  `json:"documentation_url"`
	Source           SecurityTXTDeleteResponseMessagesSource `json:"source"`
	JSON             securityTXTDeleteResponseMessageJSON    `json:"-"`
}

// securityTXTDeleteResponseMessageJSON contains the JSON metadata for the struct
// [SecurityTXTDeleteResponseMessage]
type securityTXTDeleteResponseMessageJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *SecurityTXTDeleteResponseMessage) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r securityTXTDeleteResponseMessageJSON) RawJSON() string {
	return r.raw
}

type SecurityTXTDeleteResponseMessagesSource struct {
	Pointer string                                      `json:"pointer"`
	JSON    securityTXTDeleteResponseMessagesSourceJSON `json:"-"`
}

// securityTXTDeleteResponseMessagesSourceJSON contains the JSON metadata for the
// struct [SecurityTXTDeleteResponseMessagesSource]
type securityTXTDeleteResponseMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SecurityTXTDeleteResponseMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r securityTXTDeleteResponseMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type SecurityTXTDeleteResponseSuccess bool

const (
	SecurityTXTDeleteResponseSuccessTrue SecurityTXTDeleteResponseSuccess = true
)

func (r SecurityTXTDeleteResponseSuccess) IsKnown() bool {
	switch r {
	case SecurityTXTDeleteResponseSuccessTrue:
		return true
	}
	return false
}

// Configuration of the zone security.txt file
type SecurityTXTGetResponse struct {
	// Methods that researchers should use for reporting vulnerabilities. Can be a URI
	// for an email address, phone number, or URL.
	Contact []string `json:"contact" api:"required" format:"uri"`
	// RFC3339-formatted date and time string indicating the time that, after which,
	// the contents of the security.txt file should be considered stale. It is
	// recommended that this value is less than a year into the future.
	Expires time.Time `json:"expires" api:"required" format:"date-time"`
	// Link(s) to a page where security researchers are recognised for their reports.
	Acknowledgments []string `json:"acknowledgments" format:"uri"`
	// Canonical URI where the security.txt file is located.
	Canonical []string `json:"canonical" format:"uri"`
	// Whether or not to serve the security.txt file in this zone. If false,
	// security.txt requests will pass through to the origin server.
	Enabled bool `json:"enabled"`
	// URI(s) pointing to a location where an encryption key that researchers should
	// use for encrypted communications can be retrieved. The key itself must not
	// appear in this field.
	Encryption []string `json:"encryption" format:"uri"`
	// Link(s) to any security-related job positions.
	Hiring []string `json:"hiring" format:"uri"`
	// Link(s) to where a vulnerability disclosure policy is located.
	Policy []string `json:"policy" format:"uri"`
	// Comma-separated list of natural languages that are preferred when submitting
	// security reports. Language codes should be as defined in RFC5646.
	PreferredLanguages string                     `json:"preferred_languages"`
	JSON               securityTXTGetResponseJSON `json:"-"`
}

// securityTXTGetResponseJSON contains the JSON metadata for the struct
// [SecurityTXTGetResponse]
type securityTXTGetResponseJSON struct {
	Contact            apijson.Field
	Expires            apijson.Field
	Acknowledgments    apijson.Field
	Canonical          apijson.Field
	Enabled            apijson.Field
	Encryption         apijson.Field
	Hiring             apijson.Field
	Policy             apijson.Field
	PreferredLanguages apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *SecurityTXTGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r securityTXTGetResponseJSON) RawJSON() string {
	return r.raw
}

type SecurityTXTUpdateParams struct {
	// Identifier.
	ZoneID param.Field[string] `path:"zone_id" api:"required"`
	// Methods that researchers should use for reporting vulnerabilities. Can be a URI
	// for an email address, phone number, or URL.
	Contact param.Field[[]string] `json:"contact" api:"required" format:"uri"`
	// RFC3339-formatted date and time string indicating the time that, after which,
	// the contents of the security.txt file should be considered stale. It is
	// recommended that this value is less than a year into the future.
	Expires param.Field[time.Time] `json:"expires" api:"required" format:"date-time"`
	// Link(s) to a page where security researchers are recognised for their reports.
	Acknowledgments param.Field[[]string] `json:"acknowledgments" format:"uri"`
	// Canonical URI where the security.txt file is located.
	Canonical param.Field[[]string] `json:"canonical" format:"uri"`
	// Whether or not to serve the security.txt file in this zone. If false,
	// security.txt requests will pass through to the origin server.
	Enabled param.Field[bool] `json:"enabled"`
	// URI(s) pointing to a location where an encryption key that researchers should
	// use for encrypted communications can be retrieved. The key itself must not
	// appear in this field.
	Encryption param.Field[[]string] `json:"encryption" format:"uri"`
	// Link(s) to any security-related job positions.
	Hiring param.Field[[]string] `json:"hiring" format:"uri"`
	// Link(s) to where a vulnerability disclosure policy is located.
	Policy param.Field[[]string] `json:"policy" format:"uri"`
	// Comma-separated list of natural languages that are preferred when submitting
	// security reports. Language codes should be as defined in RFC5646.
	PreferredLanguages param.Field[string] `json:"preferred_languages"`
}

func (r SecurityTXTUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type SecurityTXTDeleteParams struct {
	// Identifier.
	ZoneID param.Field[string] `path:"zone_id" api:"required"`
}

type SecurityTXTGetParams struct {
	// Identifier.
	ZoneID param.Field[string] `path:"zone_id" api:"required"`
}

type SecurityTXTGetResponseEnvelope struct {
	Errors   []SecurityTXTGetResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []SecurityTXTGetResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success SecurityTXTGetResponseEnvelopeSuccess `json:"success" api:"required"`
	// Configuration of the zone security.txt file
	Result SecurityTXTGetResponse             `json:"result"`
	JSON   securityTXTGetResponseEnvelopeJSON `json:"-"`
}

// securityTXTGetResponseEnvelopeJSON contains the JSON metadata for the struct
// [SecurityTXTGetResponseEnvelope]
type securityTXTGetResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SecurityTXTGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r securityTXTGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type SecurityTXTGetResponseEnvelopeErrors struct {
	Code             int64                                      `json:"code" api:"required"`
	Message          string                                     `json:"message" api:"required"`
	DocumentationURL string                                     `json:"documentation_url"`
	Source           SecurityTXTGetResponseEnvelopeErrorsSource `json:"source"`
	JSON             securityTXTGetResponseEnvelopeErrorsJSON   `json:"-"`
}

// securityTXTGetResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [SecurityTXTGetResponseEnvelopeErrors]
type securityTXTGetResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *SecurityTXTGetResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r securityTXTGetResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type SecurityTXTGetResponseEnvelopeErrorsSource struct {
	Pointer string                                         `json:"pointer"`
	JSON    securityTXTGetResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// securityTXTGetResponseEnvelopeErrorsSourceJSON contains the JSON metadata for
// the struct [SecurityTXTGetResponseEnvelopeErrorsSource]
type securityTXTGetResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SecurityTXTGetResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r securityTXTGetResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type SecurityTXTGetResponseEnvelopeMessages struct {
	Code             int64                                        `json:"code" api:"required"`
	Message          string                                       `json:"message" api:"required"`
	DocumentationURL string                                       `json:"documentation_url"`
	Source           SecurityTXTGetResponseEnvelopeMessagesSource `json:"source"`
	JSON             securityTXTGetResponseEnvelopeMessagesJSON   `json:"-"`
}

// securityTXTGetResponseEnvelopeMessagesJSON contains the JSON metadata for the
// struct [SecurityTXTGetResponseEnvelopeMessages]
type securityTXTGetResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *SecurityTXTGetResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r securityTXTGetResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type SecurityTXTGetResponseEnvelopeMessagesSource struct {
	Pointer string                                           `json:"pointer"`
	JSON    securityTXTGetResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// securityTXTGetResponseEnvelopeMessagesSourceJSON contains the JSON metadata for
// the struct [SecurityTXTGetResponseEnvelopeMessagesSource]
type securityTXTGetResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SecurityTXTGetResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r securityTXTGetResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type SecurityTXTGetResponseEnvelopeSuccess bool

const (
	SecurityTXTGetResponseEnvelopeSuccessTrue SecurityTXTGetResponseEnvelopeSuccess = true
)

func (r SecurityTXTGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case SecurityTXTGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
