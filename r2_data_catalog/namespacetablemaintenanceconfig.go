// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package r2_data_catalog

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

// NamespaceTableMaintenanceConfigService contains methods and other services that
// help with interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewNamespaceTableMaintenanceConfigService] method instead.
type NamespaceTableMaintenanceConfigService struct {
	Options []option.RequestOption
}

// NewNamespaceTableMaintenanceConfigService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewNamespaceTableMaintenanceConfigService(opts ...option.RequestOption) (r *NamespaceTableMaintenanceConfigService) {
	r = &NamespaceTableMaintenanceConfigService{}
	r.Options = opts
	return
}

// Update the maintenance configuration for a specific table. This allows you to
// enable or disable compaction and adjust target file sizes for optimization.
//
// Deprecated: Use
// `POST /accounts/{account_id}/basin-catalog/{bucket_name}/namespaces/{namespace}/tables/{table_name}/maintenance-configs`
// instead.
func (r *NamespaceTableMaintenanceConfigService) Update(ctx context.Context, bucketName string, namespace string, tableName string, params NamespaceTableMaintenanceConfigUpdateParams, opts ...option.RequestOption) (res *NamespaceTableMaintenanceConfigUpdateResponse, err error) {
	var env NamespaceTableMaintenanceConfigUpdateResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if bucketName == "" {
		err = errors.New("missing required bucket_name parameter")
		return nil, err
	}
	if namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if tableName == "" {
		err = errors.New("missing required table_name parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/r2-catalog/%s/namespaces/%s/tables/%s/maintenance-configs", params.AccountID, bucketName, namespace, tableName)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Retrieve the maintenance configuration for a specific table, including
// compaction settings.
//
// Deprecated: Use
// `GET /accounts/{account_id}/basin-catalog/{bucket_name}/namespaces/{namespace}/tables/{table_name}/maintenance-configs`
// instead.
func (r *NamespaceTableMaintenanceConfigService) Get(ctx context.Context, bucketName string, namespace string, tableName string, query NamespaceTableMaintenanceConfigGetParams, opts ...option.RequestOption) (res *NamespaceTableMaintenanceConfigGetResponse, err error) {
	var env NamespaceTableMaintenanceConfigGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if bucketName == "" {
		err = errors.New("missing required bucket_name parameter")
		return nil, err
	}
	if namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if tableName == "" {
		err = errors.New("missing required table_name parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/r2-catalog/%s/namespaces/%s/tables/%s/maintenance-configs", query.AccountID, bucketName, namespace, tableName)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Configures maintenance for the table.
type NamespaceTableMaintenanceConfigUpdateResponse struct {
	// Configures compaction settings for table optimization.
	Compaction NamespaceTableMaintenanceConfigUpdateResponseCompaction `json:"compaction"`
	// Scheduling interval between normal table maintenance runs.
	Interval           string                                                          `json:"interval"`
	SnapshotExpiration NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpiration `json:"snapshot_expiration"`
	JSON               namespaceTableMaintenanceConfigUpdateResponseJSON               `json:"-"`
}

// namespaceTableMaintenanceConfigUpdateResponseJSON contains the JSON metadata for
// the struct [NamespaceTableMaintenanceConfigUpdateResponse]
type namespaceTableMaintenanceConfigUpdateResponseJSON struct {
	Compaction         apijson.Field
	Interval           apijson.Field
	SnapshotExpiration apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *NamespaceTableMaintenanceConfigUpdateResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r namespaceTableMaintenanceConfigUpdateResponseJSON) RawJSON() string {
	return r.raw
}

// Configures compaction settings for table optimization.
type NamespaceTableMaintenanceConfigUpdateResponseCompaction struct {
	// Specifies the state of maintenance operations.
	State NamespaceTableMaintenanceConfigUpdateResponseCompactionState `json:"state" api:"required"`
	// Sets the target file size for compaction in megabytes. Defaults to "128".
	TargetSizeMB NamespaceTableMaintenanceConfigUpdateResponseCompactionTargetSizeMB `json:"target_size_mb" api:"required"`
	// Earliest time when the scheduler can claim this operation. Null when disabled.
	NextEligibleAt time.Time `json:"next_eligible_at" api:"nullable" format:"date-time"`
	// Why the operation is not eligible to run before next_eligible_at. Returned by
	// the per-table GET only, and absent from the update response.
	// `held_after_user_error` means a customer-caused failure holds the lease until it
	// expires.
	NextEligibleReason NamespaceTableMaintenanceConfigUpdateResponseCompactionNextEligibleReason `json:"next_eligible_reason"`
	JSON               namespaceTableMaintenanceConfigUpdateResponseCompactionJSON               `json:"-"`
}

// namespaceTableMaintenanceConfigUpdateResponseCompactionJSON contains the JSON
// metadata for the struct
// [NamespaceTableMaintenanceConfigUpdateResponseCompaction]
type namespaceTableMaintenanceConfigUpdateResponseCompactionJSON struct {
	State              apijson.Field
	TargetSizeMB       apijson.Field
	NextEligibleAt     apijson.Field
	NextEligibleReason apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *NamespaceTableMaintenanceConfigUpdateResponseCompaction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r namespaceTableMaintenanceConfigUpdateResponseCompactionJSON) RawJSON() string {
	return r.raw
}

// Specifies the state of maintenance operations.
type NamespaceTableMaintenanceConfigUpdateResponseCompactionState string

const (
	NamespaceTableMaintenanceConfigUpdateResponseCompactionStateEnabled  NamespaceTableMaintenanceConfigUpdateResponseCompactionState = "enabled"
	NamespaceTableMaintenanceConfigUpdateResponseCompactionStateDisabled NamespaceTableMaintenanceConfigUpdateResponseCompactionState = "disabled"
)

func (r NamespaceTableMaintenanceConfigUpdateResponseCompactionState) IsKnown() bool {
	switch r {
	case NamespaceTableMaintenanceConfigUpdateResponseCompactionStateEnabled, NamespaceTableMaintenanceConfigUpdateResponseCompactionStateDisabled:
		return true
	}
	return false
}

// Sets the target file size for compaction in megabytes. Defaults to "128".
type NamespaceTableMaintenanceConfigUpdateResponseCompactionTargetSizeMB string

const (
	NamespaceTableMaintenanceConfigUpdateResponseCompactionTargetSizeMB64  NamespaceTableMaintenanceConfigUpdateResponseCompactionTargetSizeMB = "64"
	NamespaceTableMaintenanceConfigUpdateResponseCompactionTargetSizeMB128 NamespaceTableMaintenanceConfigUpdateResponseCompactionTargetSizeMB = "128"
	NamespaceTableMaintenanceConfigUpdateResponseCompactionTargetSizeMB256 NamespaceTableMaintenanceConfigUpdateResponseCompactionTargetSizeMB = "256"
	NamespaceTableMaintenanceConfigUpdateResponseCompactionTargetSizeMB512 NamespaceTableMaintenanceConfigUpdateResponseCompactionTargetSizeMB = "512"
)

func (r NamespaceTableMaintenanceConfigUpdateResponseCompactionTargetSizeMB) IsKnown() bool {
	switch r {
	case NamespaceTableMaintenanceConfigUpdateResponseCompactionTargetSizeMB64, NamespaceTableMaintenanceConfigUpdateResponseCompactionTargetSizeMB128, NamespaceTableMaintenanceConfigUpdateResponseCompactionTargetSizeMB256, NamespaceTableMaintenanceConfigUpdateResponseCompactionTargetSizeMB512:
		return true
	}
	return false
}

// Why the operation is not eligible to run before next_eligible_at. Returned by
// the per-table GET only, and absent from the update response.
// `held_after_user_error` means a customer-caused failure holds the lease until it
// expires.
type NamespaceTableMaintenanceConfigUpdateResponseCompactionNextEligibleReason string

const (
	NamespaceTableMaintenanceConfigUpdateResponseCompactionNextEligibleReasonDisabled           NamespaceTableMaintenanceConfigUpdateResponseCompactionNextEligibleReason = "disabled"
	NamespaceTableMaintenanceConfigUpdateResponseCompactionNextEligibleReasonHeldAfterUserError NamespaceTableMaintenanceConfigUpdateResponseCompactionNextEligibleReason = "held_after_user_error"
	NamespaceTableMaintenanceConfigUpdateResponseCompactionNextEligibleReasonRunning            NamespaceTableMaintenanceConfigUpdateResponseCompactionNextEligibleReason = "running"
	NamespaceTableMaintenanceConfigUpdateResponseCompactionNextEligibleReasonNoCredential       NamespaceTableMaintenanceConfigUpdateResponseCompactionNextEligibleReason = "no_credential"
	NamespaceTableMaintenanceConfigUpdateResponseCompactionNextEligibleReasonScheduled          NamespaceTableMaintenanceConfigUpdateResponseCompactionNextEligibleReason = "scheduled"
)

func (r NamespaceTableMaintenanceConfigUpdateResponseCompactionNextEligibleReason) IsKnown() bool {
	switch r {
	case NamespaceTableMaintenanceConfigUpdateResponseCompactionNextEligibleReasonDisabled, NamespaceTableMaintenanceConfigUpdateResponseCompactionNextEligibleReasonHeldAfterUserError, NamespaceTableMaintenanceConfigUpdateResponseCompactionNextEligibleReasonRunning, NamespaceTableMaintenanceConfigUpdateResponseCompactionNextEligibleReasonNoCredential, NamespaceTableMaintenanceConfigUpdateResponseCompactionNextEligibleReasonScheduled:
		return true
	}
	return false
}

type NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpiration struct {
	// Specifies the maximum age for snapshots.
	MaxSnapshotAge string `json:"max_snapshot_age" api:"required"`
	// Specifies the minimum number of snapshots to retain. Defaults to 100.
	MinSnapshotsToKeep int64 `json:"min_snapshots_to_keep" api:"required"`
	// Specifies the state of maintenance operations.
	State NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationState `json:"state" api:"required"`
	// Earliest time when the scheduler can claim this operation. Null when disabled.
	NextEligibleAt time.Time `json:"next_eligible_at" api:"nullable" format:"date-time"`
	// Why the operation is not eligible to run before next_eligible_at. Returned by
	// the per-table GET only, and absent from the update response.
	// `held_after_user_error` means a customer-caused failure holds the lease until it
	// expires.
	NextEligibleReason NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationNextEligibleReason `json:"next_eligible_reason"`
	JSON               namespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationJSON               `json:"-"`
}

// namespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationJSON contains the
// JSON metadata for the struct
// [NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpiration]
type namespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationJSON struct {
	MaxSnapshotAge     apijson.Field
	MinSnapshotsToKeep apijson.Field
	State              apijson.Field
	NextEligibleAt     apijson.Field
	NextEligibleReason apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpiration) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r namespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationJSON) RawJSON() string {
	return r.raw
}

// Specifies the state of maintenance operations.
type NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationState string

const (
	NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationStateEnabled  NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationState = "enabled"
	NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationStateDisabled NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationState = "disabled"
)

func (r NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationState) IsKnown() bool {
	switch r {
	case NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationStateEnabled, NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationStateDisabled:
		return true
	}
	return false
}

// Why the operation is not eligible to run before next_eligible_at. Returned by
// the per-table GET only, and absent from the update response.
// `held_after_user_error` means a customer-caused failure holds the lease until it
// expires.
type NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationNextEligibleReason string

const (
	NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationNextEligibleReasonDisabled           NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationNextEligibleReason = "disabled"
	NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationNextEligibleReasonHeldAfterUserError NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationNextEligibleReason = "held_after_user_error"
	NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationNextEligibleReasonRunning            NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationNextEligibleReason = "running"
	NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationNextEligibleReasonNoCredential       NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationNextEligibleReason = "no_credential"
	NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationNextEligibleReasonScheduled          NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationNextEligibleReason = "scheduled"
)

func (r NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationNextEligibleReason) IsKnown() bool {
	switch r {
	case NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationNextEligibleReasonDisabled, NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationNextEligibleReasonHeldAfterUserError, NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationNextEligibleReasonRunning, NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationNextEligibleReasonNoCredential, NamespaceTableMaintenanceConfigUpdateResponseSnapshotExpirationNextEligibleReasonScheduled:
		return true
	}
	return false
}

// Contains table maintenance configuration.
type NamespaceTableMaintenanceConfigGetResponse struct {
	// Configures maintenance for the table.
	MaintenanceConfig NamespaceTableMaintenanceConfigGetResponseMaintenanceConfig `json:"maintenance_config" api:"required"`
	JSON              namespaceTableMaintenanceConfigGetResponseJSON              `json:"-"`
}

// namespaceTableMaintenanceConfigGetResponseJSON contains the JSON metadata for
// the struct [NamespaceTableMaintenanceConfigGetResponse]
type namespaceTableMaintenanceConfigGetResponseJSON struct {
	MaintenanceConfig apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *NamespaceTableMaintenanceConfigGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r namespaceTableMaintenanceConfigGetResponseJSON) RawJSON() string {
	return r.raw
}

// Configures maintenance for the table.
type NamespaceTableMaintenanceConfigGetResponseMaintenanceConfig struct {
	// Configures compaction settings for table optimization.
	Compaction NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompaction `json:"compaction"`
	// Scheduling interval between normal table maintenance runs.
	Interval           string                                                                        `json:"interval"`
	SnapshotExpiration NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpiration `json:"snapshot_expiration"`
	JSON               namespaceTableMaintenanceConfigGetResponseMaintenanceConfigJSON               `json:"-"`
}

// namespaceTableMaintenanceConfigGetResponseMaintenanceConfigJSON contains the
// JSON metadata for the struct
// [NamespaceTableMaintenanceConfigGetResponseMaintenanceConfig]
type namespaceTableMaintenanceConfigGetResponseMaintenanceConfigJSON struct {
	Compaction         apijson.Field
	Interval           apijson.Field
	SnapshotExpiration apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *NamespaceTableMaintenanceConfigGetResponseMaintenanceConfig) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r namespaceTableMaintenanceConfigGetResponseMaintenanceConfigJSON) RawJSON() string {
	return r.raw
}

// Configures compaction settings for table optimization.
type NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompaction struct {
	// Specifies the state of maintenance operations.
	State NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionState `json:"state" api:"required"`
	// Sets the target file size for compaction in megabytes. Defaults to "128".
	TargetSizeMB NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionTargetSizeMB `json:"target_size_mb" api:"required"`
	// Earliest time when the scheduler can claim this operation. Null when disabled.
	NextEligibleAt time.Time `json:"next_eligible_at" api:"nullable" format:"date-time"`
	// Why the operation is not eligible to run before next_eligible_at. Returned by
	// the per-table GET only, and absent from the update response.
	// `held_after_user_error` means a customer-caused failure holds the lease until it
	// expires.
	NextEligibleReason NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionNextEligibleReason `json:"next_eligible_reason"`
	JSON               namespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionJSON               `json:"-"`
}

// namespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionJSON
// contains the JSON metadata for the struct
// [NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompaction]
type namespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionJSON struct {
	State              apijson.Field
	TargetSizeMB       apijson.Field
	NextEligibleAt     apijson.Field
	NextEligibleReason apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompaction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r namespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionJSON) RawJSON() string {
	return r.raw
}

// Specifies the state of maintenance operations.
type NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionState string

const (
	NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionStateEnabled  NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionState = "enabled"
	NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionStateDisabled NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionState = "disabled"
)

func (r NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionState) IsKnown() bool {
	switch r {
	case NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionStateEnabled, NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionStateDisabled:
		return true
	}
	return false
}

// Sets the target file size for compaction in megabytes. Defaults to "128".
type NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionTargetSizeMB string

const (
	NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionTargetSizeMB64  NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionTargetSizeMB = "64"
	NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionTargetSizeMB128 NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionTargetSizeMB = "128"
	NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionTargetSizeMB256 NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionTargetSizeMB = "256"
	NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionTargetSizeMB512 NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionTargetSizeMB = "512"
)

func (r NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionTargetSizeMB) IsKnown() bool {
	switch r {
	case NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionTargetSizeMB64, NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionTargetSizeMB128, NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionTargetSizeMB256, NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionTargetSizeMB512:
		return true
	}
	return false
}

// Why the operation is not eligible to run before next_eligible_at. Returned by
// the per-table GET only, and absent from the update response.
// `held_after_user_error` means a customer-caused failure holds the lease until it
// expires.
type NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionNextEligibleReason string

const (
	NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionNextEligibleReasonDisabled           NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionNextEligibleReason = "disabled"
	NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionNextEligibleReasonHeldAfterUserError NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionNextEligibleReason = "held_after_user_error"
	NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionNextEligibleReasonRunning            NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionNextEligibleReason = "running"
	NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionNextEligibleReasonNoCredential       NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionNextEligibleReason = "no_credential"
	NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionNextEligibleReasonScheduled          NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionNextEligibleReason = "scheduled"
)

func (r NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionNextEligibleReason) IsKnown() bool {
	switch r {
	case NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionNextEligibleReasonDisabled, NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionNextEligibleReasonHeldAfterUserError, NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionNextEligibleReasonRunning, NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionNextEligibleReasonNoCredential, NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigCompactionNextEligibleReasonScheduled:
		return true
	}
	return false
}

type NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpiration struct {
	// Specifies the maximum age for snapshots.
	MaxSnapshotAge string `json:"max_snapshot_age" api:"required"`
	// Specifies the minimum number of snapshots to retain. Defaults to 100.
	MinSnapshotsToKeep int64 `json:"min_snapshots_to_keep" api:"required"`
	// Specifies the state of maintenance operations.
	State NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationState `json:"state" api:"required"`
	// Earliest time when the scheduler can claim this operation. Null when disabled.
	NextEligibleAt time.Time `json:"next_eligible_at" api:"nullable" format:"date-time"`
	// Why the operation is not eligible to run before next_eligible_at. Returned by
	// the per-table GET only, and absent from the update response.
	// `held_after_user_error` means a customer-caused failure holds the lease until it
	// expires.
	NextEligibleReason NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationNextEligibleReason `json:"next_eligible_reason"`
	JSON               namespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationJSON               `json:"-"`
}

// namespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationJSON
// contains the JSON metadata for the struct
// [NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpiration]
type namespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationJSON struct {
	MaxSnapshotAge     apijson.Field
	MinSnapshotsToKeep apijson.Field
	State              apijson.Field
	NextEligibleAt     apijson.Field
	NextEligibleReason apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpiration) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r namespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationJSON) RawJSON() string {
	return r.raw
}

// Specifies the state of maintenance operations.
type NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationState string

const (
	NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationStateEnabled  NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationState = "enabled"
	NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationStateDisabled NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationState = "disabled"
)

func (r NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationState) IsKnown() bool {
	switch r {
	case NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationStateEnabled, NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationStateDisabled:
		return true
	}
	return false
}

// Why the operation is not eligible to run before next_eligible_at. Returned by
// the per-table GET only, and absent from the update response.
// `held_after_user_error` means a customer-caused failure holds the lease until it
// expires.
type NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationNextEligibleReason string

const (
	NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationNextEligibleReasonDisabled           NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationNextEligibleReason = "disabled"
	NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationNextEligibleReasonHeldAfterUserError NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationNextEligibleReason = "held_after_user_error"
	NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationNextEligibleReasonRunning            NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationNextEligibleReason = "running"
	NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationNextEligibleReasonNoCredential       NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationNextEligibleReason = "no_credential"
	NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationNextEligibleReasonScheduled          NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationNextEligibleReason = "scheduled"
)

func (r NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationNextEligibleReason) IsKnown() bool {
	switch r {
	case NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationNextEligibleReasonDisabled, NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationNextEligibleReasonHeldAfterUserError, NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationNextEligibleReasonRunning, NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationNextEligibleReasonNoCredential, NamespaceTableMaintenanceConfigGetResponseMaintenanceConfigSnapshotExpirationNextEligibleReasonScheduled:
		return true
	}
	return false
}

type NamespaceTableMaintenanceConfigUpdateParams struct {
	// Use this to identify the account.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Updates table compaction configuration; all fields are optional.
	Compaction param.Field[NamespaceTableMaintenanceConfigUpdateParamsCompaction] `json:"compaction"`
	// Updates snapshot expiration configuration (all fields optional).
	SnapshotExpiration param.Field[NamespaceTableMaintenanceConfigUpdateParamsSnapshotExpiration] `json:"snapshot_expiration"`
}

func (r NamespaceTableMaintenanceConfigUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Updates table compaction configuration; all fields are optional.
type NamespaceTableMaintenanceConfigUpdateParamsCompaction struct {
	// Specifies the state of maintenance operations.
	State param.Field[NamespaceTableMaintenanceConfigUpdateParamsCompactionState] `json:"state"`
	// Sets the target file size for compaction in megabytes. Defaults to "128".
	TargetSizeMB param.Field[NamespaceTableMaintenanceConfigUpdateParamsCompactionTargetSizeMB] `json:"target_size_mb"`
}

func (r NamespaceTableMaintenanceConfigUpdateParamsCompaction) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Specifies the state of maintenance operations.
type NamespaceTableMaintenanceConfigUpdateParamsCompactionState string

const (
	NamespaceTableMaintenanceConfigUpdateParamsCompactionStateEnabled  NamespaceTableMaintenanceConfigUpdateParamsCompactionState = "enabled"
	NamespaceTableMaintenanceConfigUpdateParamsCompactionStateDisabled NamespaceTableMaintenanceConfigUpdateParamsCompactionState = "disabled"
)

func (r NamespaceTableMaintenanceConfigUpdateParamsCompactionState) IsKnown() bool {
	switch r {
	case NamespaceTableMaintenanceConfigUpdateParamsCompactionStateEnabled, NamespaceTableMaintenanceConfigUpdateParamsCompactionStateDisabled:
		return true
	}
	return false
}

// Sets the target file size for compaction in megabytes. Defaults to "128".
type NamespaceTableMaintenanceConfigUpdateParamsCompactionTargetSizeMB string

const (
	NamespaceTableMaintenanceConfigUpdateParamsCompactionTargetSizeMB64  NamespaceTableMaintenanceConfigUpdateParamsCompactionTargetSizeMB = "64"
	NamespaceTableMaintenanceConfigUpdateParamsCompactionTargetSizeMB128 NamespaceTableMaintenanceConfigUpdateParamsCompactionTargetSizeMB = "128"
	NamespaceTableMaintenanceConfigUpdateParamsCompactionTargetSizeMB256 NamespaceTableMaintenanceConfigUpdateParamsCompactionTargetSizeMB = "256"
	NamespaceTableMaintenanceConfigUpdateParamsCompactionTargetSizeMB512 NamespaceTableMaintenanceConfigUpdateParamsCompactionTargetSizeMB = "512"
)

func (r NamespaceTableMaintenanceConfigUpdateParamsCompactionTargetSizeMB) IsKnown() bool {
	switch r {
	case NamespaceTableMaintenanceConfigUpdateParamsCompactionTargetSizeMB64, NamespaceTableMaintenanceConfigUpdateParamsCompactionTargetSizeMB128, NamespaceTableMaintenanceConfigUpdateParamsCompactionTargetSizeMB256, NamespaceTableMaintenanceConfigUpdateParamsCompactionTargetSizeMB512:
		return true
	}
	return false
}

// Updates snapshot expiration configuration (all fields optional).
type NamespaceTableMaintenanceConfigUpdateParamsSnapshotExpiration struct {
	// Updates the maximum age for snapshots optionally.
	MaxSnapshotAge param.Field[string] `json:"max_snapshot_age"`
	// Updates the minimum number of snapshots to retain optionally.
	MinSnapshotsToKeep param.Field[int64] `json:"min_snapshots_to_keep"`
	// Specifies the state of maintenance operations.
	State param.Field[NamespaceTableMaintenanceConfigUpdateParamsSnapshotExpirationState] `json:"state"`
}

func (r NamespaceTableMaintenanceConfigUpdateParamsSnapshotExpiration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Specifies the state of maintenance operations.
type NamespaceTableMaintenanceConfigUpdateParamsSnapshotExpirationState string

const (
	NamespaceTableMaintenanceConfigUpdateParamsSnapshotExpirationStateEnabled  NamespaceTableMaintenanceConfigUpdateParamsSnapshotExpirationState = "enabled"
	NamespaceTableMaintenanceConfigUpdateParamsSnapshotExpirationStateDisabled NamespaceTableMaintenanceConfigUpdateParamsSnapshotExpirationState = "disabled"
)

func (r NamespaceTableMaintenanceConfigUpdateParamsSnapshotExpirationState) IsKnown() bool {
	switch r {
	case NamespaceTableMaintenanceConfigUpdateParamsSnapshotExpirationStateEnabled, NamespaceTableMaintenanceConfigUpdateParamsSnapshotExpirationStateDisabled:
		return true
	}
	return false
}

type NamespaceTableMaintenanceConfigUpdateResponseEnvelope struct {
	// Contains errors if the API call was unsuccessful.
	Errors []NamespaceTableMaintenanceConfigUpdateResponseEnvelopeErrors `json:"errors" api:"required"`
	// Contains informational messages.
	Messages []NamespaceTableMaintenanceConfigUpdateResponseEnvelopeMessages `json:"messages" api:"required"`
	// Indicates whether the API call was successful.
	Success bool `json:"success" api:"required"`
	// Configures maintenance for the table.
	Result NamespaceTableMaintenanceConfigUpdateResponse             `json:"result"`
	JSON   namespaceTableMaintenanceConfigUpdateResponseEnvelopeJSON `json:"-"`
}

// namespaceTableMaintenanceConfigUpdateResponseEnvelopeJSON contains the JSON
// metadata for the struct [NamespaceTableMaintenanceConfigUpdateResponseEnvelope]
type namespaceTableMaintenanceConfigUpdateResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *NamespaceTableMaintenanceConfigUpdateResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r namespaceTableMaintenanceConfigUpdateResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type NamespaceTableMaintenanceConfigUpdateResponseEnvelopeErrors struct {
	// Specifies the error code.
	Code int64 `json:"code" api:"required"`
	// Describes the error.
	Message string                                                          `json:"message" api:"required"`
	JSON    namespaceTableMaintenanceConfigUpdateResponseEnvelopeErrorsJSON `json:"-"`
}

// namespaceTableMaintenanceConfigUpdateResponseEnvelopeErrorsJSON contains the
// JSON metadata for the struct
// [NamespaceTableMaintenanceConfigUpdateResponseEnvelopeErrors]
type namespaceTableMaintenanceConfigUpdateResponseEnvelopeErrorsJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *NamespaceTableMaintenanceConfigUpdateResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r namespaceTableMaintenanceConfigUpdateResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type NamespaceTableMaintenanceConfigUpdateResponseEnvelopeMessages struct {
	// Specifies the message code.
	Code int64 `json:"code" api:"required"`
	// Contains the message text.
	Message string                                                            `json:"message" api:"required"`
	JSON    namespaceTableMaintenanceConfigUpdateResponseEnvelopeMessagesJSON `json:"-"`
}

// namespaceTableMaintenanceConfigUpdateResponseEnvelopeMessagesJSON contains the
// JSON metadata for the struct
// [NamespaceTableMaintenanceConfigUpdateResponseEnvelopeMessages]
type namespaceTableMaintenanceConfigUpdateResponseEnvelopeMessagesJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *NamespaceTableMaintenanceConfigUpdateResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r namespaceTableMaintenanceConfigUpdateResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type NamespaceTableMaintenanceConfigGetParams struct {
	// Use this to identify the account.
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type NamespaceTableMaintenanceConfigGetResponseEnvelope struct {
	// Contains errors if the API call was unsuccessful.
	Errors []NamespaceTableMaintenanceConfigGetResponseEnvelopeErrors `json:"errors" api:"required"`
	// Contains informational messages.
	Messages []NamespaceTableMaintenanceConfigGetResponseEnvelopeMessages `json:"messages" api:"required"`
	// Indicates whether the API call was successful.
	Success bool `json:"success" api:"required"`
	// Contains table maintenance configuration.
	Result NamespaceTableMaintenanceConfigGetResponse             `json:"result"`
	JSON   namespaceTableMaintenanceConfigGetResponseEnvelopeJSON `json:"-"`
}

// namespaceTableMaintenanceConfigGetResponseEnvelopeJSON contains the JSON
// metadata for the struct [NamespaceTableMaintenanceConfigGetResponseEnvelope]
type namespaceTableMaintenanceConfigGetResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *NamespaceTableMaintenanceConfigGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r namespaceTableMaintenanceConfigGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type NamespaceTableMaintenanceConfigGetResponseEnvelopeErrors struct {
	// Specifies the error code.
	Code int64 `json:"code" api:"required"`
	// Describes the error.
	Message string                                                       `json:"message" api:"required"`
	JSON    namespaceTableMaintenanceConfigGetResponseEnvelopeErrorsJSON `json:"-"`
}

// namespaceTableMaintenanceConfigGetResponseEnvelopeErrorsJSON contains the JSON
// metadata for the struct
// [NamespaceTableMaintenanceConfigGetResponseEnvelopeErrors]
type namespaceTableMaintenanceConfigGetResponseEnvelopeErrorsJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *NamespaceTableMaintenanceConfigGetResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r namespaceTableMaintenanceConfigGetResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type NamespaceTableMaintenanceConfigGetResponseEnvelopeMessages struct {
	// Specifies the message code.
	Code int64 `json:"code" api:"required"`
	// Contains the message text.
	Message string                                                         `json:"message" api:"required"`
	JSON    namespaceTableMaintenanceConfigGetResponseEnvelopeMessagesJSON `json:"-"`
}

// namespaceTableMaintenanceConfigGetResponseEnvelopeMessagesJSON contains the JSON
// metadata for the struct
// [NamespaceTableMaintenanceConfigGetResponseEnvelopeMessages]
type namespaceTableMaintenanceConfigGetResponseEnvelopeMessagesJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *NamespaceTableMaintenanceConfigGetResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r namespaceTableMaintenanceConfigGetResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}
