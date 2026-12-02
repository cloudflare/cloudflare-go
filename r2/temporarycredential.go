// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package r2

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

// TemporaryCredentialService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewTemporaryCredentialService] method instead.
type TemporaryCredentialService struct {
	Options []option.RequestOption
}

// NewTemporaryCredentialService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewTemporaryCredentialService(opts ...option.RequestOption) (r *TemporaryCredentialService) {
	r = &TemporaryCredentialService{}
	r.Options = opts
	return
}

// Creates temporary access credentials on a bucket that can be optionally scoped
// to prefixes or objects. The credentials grant either a permission level or an
// explicit list of S3 actions.
func (r *TemporaryCredentialService) New(ctx context.Context, params TemporaryCredentialNewParams, opts ...option.RequestOption) (res *TemporaryCredentialNewResponse, err error) {
	var env TemporaryCredentialNewResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/r2/temp-access-credentials", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type TemporaryCredentialParam struct {
	// Name of the R2 bucket.
	Bucket param.Field[string] `json:"bucket" api:"required"`
	// Access key ID of the parent R2 API token. The temporary credentials cannot
	// exceed this token's permissions.
	ParentAccessKeyID param.Field[string] `json:"parentAccessKeyId" api:"required"`
	// Lifetime of the temporary credentials in seconds, up to 604800 seconds (7 days).
	TTLSeconds param.Field[float64] `json:"ttlSeconds" api:"required"`
	// S3 actions allowed on the credentials; requests for any other action are denied.
	// For example, `["GetObject", "HeadObject"]` allows reading objects without
	// listing them. Exactly one of `permission` or `actions` must be provided. The
	// parent token must have Object Read & Write permission if any action writes, and
	// Object Read otherwise.
	Actions param.Field[[]TemporaryCredentialAction] `json:"actions"`
	// Optional object paths to scope the credentials to.
	Objects param.Field[[]string] `json:"objects"`
	// Permissions allowed on the credentials. Exactly one of `permission` or `actions`
	// must be provided.
	Permission param.Field[TemporaryCredentialPermission] `json:"permission"`
	// Optional prefix paths to scope the credentials to.
	Prefixes param.Field[[]string] `json:"prefixes"`
}

func (r TemporaryCredentialParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type TemporaryCredentialAction string

const (
	TemporaryCredentialActionHeadBucket              TemporaryCredentialAction = "HeadBucket"
	TemporaryCredentialActionHeadObject              TemporaryCredentialAction = "HeadObject"
	TemporaryCredentialActionGetObject               TemporaryCredentialAction = "GetObject"
	TemporaryCredentialActionGetBucketLocation       TemporaryCredentialAction = "GetBucketLocation"
	TemporaryCredentialActionListObjectsV1           TemporaryCredentialAction = "ListObjectsV1"
	TemporaryCredentialActionListObjectsV2           TemporaryCredentialAction = "ListObjectsV2"
	TemporaryCredentialActionListMultipartUploads    TemporaryCredentialAction = "ListMultipartUploads"
	TemporaryCredentialActionListParts               TemporaryCredentialAction = "ListParts"
	TemporaryCredentialActionPutObject               TemporaryCredentialAction = "PutObject"
	TemporaryCredentialActionDeleteObject            TemporaryCredentialAction = "DeleteObject"
	TemporaryCredentialActionDeleteObjects           TemporaryCredentialAction = "DeleteObjects"
	TemporaryCredentialActionDeleteObjectsByPrefix   TemporaryCredentialAction = "DeleteObjectsByPrefix"
	TemporaryCredentialActionCopyObject              TemporaryCredentialAction = "CopyObject"
	TemporaryCredentialActionCreateMultipartUpload   TemporaryCredentialAction = "CreateMultipartUpload"
	TemporaryCredentialActionUploadPart              TemporaryCredentialAction = "UploadPart"
	TemporaryCredentialActionUploadPartCopy          TemporaryCredentialAction = "UploadPartCopy"
	TemporaryCredentialActionAbortMultipartUpload    TemporaryCredentialAction = "AbortMultipartUpload"
	TemporaryCredentialActionCompleteMultipartUpload TemporaryCredentialAction = "CompleteMultipartUpload"
)

func (r TemporaryCredentialAction) IsKnown() bool {
	switch r {
	case TemporaryCredentialActionHeadBucket, TemporaryCredentialActionHeadObject, TemporaryCredentialActionGetObject, TemporaryCredentialActionGetBucketLocation, TemporaryCredentialActionListObjectsV1, TemporaryCredentialActionListObjectsV2, TemporaryCredentialActionListMultipartUploads, TemporaryCredentialActionListParts, TemporaryCredentialActionPutObject, TemporaryCredentialActionDeleteObject, TemporaryCredentialActionDeleteObjects, TemporaryCredentialActionDeleteObjectsByPrefix, TemporaryCredentialActionCopyObject, TemporaryCredentialActionCreateMultipartUpload, TemporaryCredentialActionUploadPart, TemporaryCredentialActionUploadPartCopy, TemporaryCredentialActionAbortMultipartUpload, TemporaryCredentialActionCompleteMultipartUpload:
		return true
	}
	return false
}

// Permissions allowed on the credentials. Exactly one of `permission` or `actions`
// must be provided.
type TemporaryCredentialPermission string

const (
	TemporaryCredentialPermissionAdminReadWrite  TemporaryCredentialPermission = "admin-read-write"
	TemporaryCredentialPermissionAdminReadOnly   TemporaryCredentialPermission = "admin-read-only"
	TemporaryCredentialPermissionObjectReadWrite TemporaryCredentialPermission = "object-read-write"
	TemporaryCredentialPermissionObjectReadOnly  TemporaryCredentialPermission = "object-read-only"
)

func (r TemporaryCredentialPermission) IsKnown() bool {
	switch r {
	case TemporaryCredentialPermissionAdminReadWrite, TemporaryCredentialPermissionAdminReadOnly, TemporaryCredentialPermissionObjectReadWrite, TemporaryCredentialPermissionObjectReadOnly:
		return true
	}
	return false
}

type TemporaryCredentialNewResponse struct {
	// ID for new access key.
	AccessKeyID string `json:"accessKeyId"`
	// Secret access key.
	SecretAccessKey string `json:"secretAccessKey"`
	// Security token.
	SessionToken string                             `json:"sessionToken"`
	JSON         temporaryCredentialNewResponseJSON `json:"-"`
}

// temporaryCredentialNewResponseJSON contains the JSON metadata for the struct
// [TemporaryCredentialNewResponse]
type temporaryCredentialNewResponseJSON struct {
	AccessKeyID     apijson.Field
	SecretAccessKey apijson.Field
	SessionToken    apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *TemporaryCredentialNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r temporaryCredentialNewResponseJSON) RawJSON() string {
	return r.raw
}

type TemporaryCredentialNewParams struct {
	// Cloudflare account ID that owns the R2 resource.
	AccountID           param.Field[string]      `path:"account_id" api:"required"`
	TemporaryCredential TemporaryCredentialParam `json:"temporary_credential" api:"required"`
}

func (r TemporaryCredentialNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r.TemporaryCredential)
}

type TemporaryCredentialNewResponseEnvelope struct {
	Errors   []shared.ResponseInfo          `json:"errors" api:"required"`
	Messages []string                       `json:"messages" api:"required"`
	Result   TemporaryCredentialNewResponse `json:"result" api:"required"`
	// Whether the API call was successful.
	Success TemporaryCredentialNewResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    temporaryCredentialNewResponseEnvelopeJSON    `json:"-"`
}

// temporaryCredentialNewResponseEnvelopeJSON contains the JSON metadata for the
// struct [TemporaryCredentialNewResponseEnvelope]
type temporaryCredentialNewResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TemporaryCredentialNewResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r temporaryCredentialNewResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type TemporaryCredentialNewResponseEnvelopeSuccess bool

const (
	TemporaryCredentialNewResponseEnvelopeSuccessTrue TemporaryCredentialNewResponseEnvelopeSuccess = true
)

func (r TemporaryCredentialNewResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case TemporaryCredentialNewResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
