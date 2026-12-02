// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package containers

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

// ContainerService contains methods and other services that help with interacting
// with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewContainerService] method instead.
type ContainerService struct {
	Options      []option.RequestOption
	Applications *ApplicationService
	Images       *ImageService
	Registries   *RegistryService
}

// NewContainerService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewContainerService(opts ...option.RequestOption) (r *ContainerService) {
	r = &ContainerService{}
	r.Options = opts
	r.Applications = NewApplicationService(opts...)
	r.Images = NewImageService(opts...)
	r.Registries = NewRegistryService(opts...)
	return
}

// Get current live resource usage and maximum limits for your account. Usage
// includes active and assigned instances.
func (r *ContainerService) Usage(ctx context.Context, query ContainerUsageParams, opts ...option.RequestOption) (res *ContainerUsageResponse, err error) {
	var env ContainerUsageResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/containers/usage", query.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Current live usage, maximum limits, and utilization percentages for your
// account. Usage includes active and assigned instances and is a current snapshot,
// not a historical or billable metric.
type ContainerUsageResponse struct {
	// Lists account limits for the resources reported in usage.
	Maximum ContainerUsageResponseMaximum `json:"maximum" api:"required"`
	// Lists current resource consumption for active and assigned instances.
	Usage ContainerUsageResponseUsage `json:"usage" api:"required"`
	// Live resource utilization percentages. A value of 100 represents full
	// utilization. Values can exceed 100 when usage exceeds quota. The API omits
	// fields whose corresponding maximum is zero.
	Utilization ContainerUsageResponseUtilization `json:"utilization" api:"required"`
	JSON        containerUsageResponseJSON        `json:"-"`
}

// containerUsageResponseJSON contains the JSON metadata for the struct
// [ContainerUsageResponse]
type containerUsageResponseJSON struct {
	Maximum     apijson.Field
	Usage       apijson.Field
	Utilization apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ContainerUsageResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r containerUsageResponseJSON) RawJSON() string {
	return r.raw
}

// Lists account limits for the resources reported in usage.
type ContainerUsageResponseMaximum struct {
	// Maximum disk in MB for the account.
	DiskMB int64 `json:"disk_mb" api:"required"`
	// Maximum memory in MiB for the account.
	MemoryMib int64 `json:"memory_mib" api:"required"`
	// Maximum vCPU for the account.
	Vcpus float64                           `json:"vcpus" api:"required"`
	JSON  containerUsageResponseMaximumJSON `json:"-"`
}

// containerUsageResponseMaximumJSON contains the JSON metadata for the struct
// [ContainerUsageResponseMaximum]
type containerUsageResponseMaximumJSON struct {
	DiskMB      apijson.Field
	MemoryMib   apijson.Field
	Vcpus       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ContainerUsageResponseMaximum) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r containerUsageResponseMaximumJSON) RawJSON() string {
	return r.raw
}

// Lists current resource consumption for active and assigned instances.
type ContainerUsageResponseUsage struct {
	DiskMB    int64                           `json:"disk_mb" api:"required"`
	Instances int64                           `json:"instances" api:"required"`
	MemoryMib int64                           `json:"memory_mib" api:"required"`
	Vcpus     float64                         `json:"vcpus" api:"required"`
	JSON      containerUsageResponseUsageJSON `json:"-"`
}

// containerUsageResponseUsageJSON contains the JSON metadata for the struct
// [ContainerUsageResponseUsage]
type containerUsageResponseUsageJSON struct {
	DiskMB      apijson.Field
	Instances   apijson.Field
	MemoryMib   apijson.Field
	Vcpus       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ContainerUsageResponseUsage) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r containerUsageResponseUsageJSON) RawJSON() string {
	return r.raw
}

// Live resource utilization percentages. A value of 100 represents full
// utilization. Values can exceed 100 when usage exceeds quota. The API omits
// fields whose corresponding maximum is zero.
type ContainerUsageResponseUtilization struct {
	// Live disk usage as a percentage of maximum disk.
	DiskMB float64 `json:"disk_mb"`
	// Live memory usage as a percentage of maximum memory.
	MemoryMib float64 `json:"memory_mib"`
	// Live vCPU usage as a percentage of maximum vCPU.
	Vcpus float64                               `json:"vcpus"`
	JSON  containerUsageResponseUtilizationJSON `json:"-"`
}

// containerUsageResponseUtilizationJSON contains the JSON metadata for the struct
// [ContainerUsageResponseUtilization]
type containerUsageResponseUtilizationJSON struct {
	DiskMB      apijson.Field
	MemoryMib   apijson.Field
	Vcpus       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ContainerUsageResponseUtilization) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r containerUsageResponseUtilizationJSON) RawJSON() string {
	return r.raw
}

type ContainerUsageParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type ContainerUsageResponseEnvelope struct {
	Errors   []ContainerUsageResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []ContainerUsageResponseEnvelopeMessages `json:"messages" api:"required"`
	// Current live usage, maximum limits, and utilization percentages for your
	// account. Usage includes active and assigned instances and is a current snapshot,
	// not a historical or billable metric.
	Result ContainerUsageResponse `json:"result" api:"required"`
	// Whether the API call was successful.
	Success bool                               `json:"success" api:"required"`
	JSON    containerUsageResponseEnvelopeJSON `json:"-"`
}

// containerUsageResponseEnvelopeJSON contains the JSON metadata for the struct
// [ContainerUsageResponseEnvelope]
type containerUsageResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ContainerUsageResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r containerUsageResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type ContainerUsageResponseEnvelopeErrors struct {
	Code             int64                                      `json:"code" api:"required"`
	Message          string                                     `json:"message" api:"required"`
	DocumentationURL string                                     `json:"documentation_url"`
	Source           ContainerUsageResponseEnvelopeErrorsSource `json:"source"`
	JSON             containerUsageResponseEnvelopeErrorsJSON   `json:"-"`
}

// containerUsageResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [ContainerUsageResponseEnvelopeErrors]
type containerUsageResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *ContainerUsageResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r containerUsageResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type ContainerUsageResponseEnvelopeErrorsSource struct {
	Pointer string                                         `json:"pointer"`
	JSON    containerUsageResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// containerUsageResponseEnvelopeErrorsSourceJSON contains the JSON metadata for
// the struct [ContainerUsageResponseEnvelopeErrorsSource]
type containerUsageResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ContainerUsageResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r containerUsageResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type ContainerUsageResponseEnvelopeMessages struct {
	Code             int64                                        `json:"code" api:"required"`
	Message          string                                       `json:"message" api:"required"`
	DocumentationURL string                                       `json:"documentation_url"`
	Source           ContainerUsageResponseEnvelopeMessagesSource `json:"source"`
	JSON             containerUsageResponseEnvelopeMessagesJSON   `json:"-"`
}

// containerUsageResponseEnvelopeMessagesJSON contains the JSON metadata for the
// struct [ContainerUsageResponseEnvelopeMessages]
type containerUsageResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *ContainerUsageResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r containerUsageResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type ContainerUsageResponseEnvelopeMessagesSource struct {
	Pointer string                                           `json:"pointer"`
	JSON    containerUsageResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// containerUsageResponseEnvelopeMessagesSourceJSON contains the JSON metadata for
// the struct [ContainerUsageResponseEnvelopeMessagesSource]
type containerUsageResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ContainerUsageResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r containerUsageResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}
