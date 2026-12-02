// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package resource_tagging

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
	"github.com/tidwall/gjson"
)

// ZoneTagService contains methods and other services that help with interacting
// with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewZoneTagService] method instead.
type ZoneTagService struct {
	Options []option.RequestOption
}

// NewZoneTagService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewZoneTagService(opts ...option.RequestOption) (r *ZoneTagService) {
	r = &ZoneTagService{}
	r.Options = opts
	return
}

// Creates or updates tags for a specific zone-level resource. Replaces all
// existing tags for the resource.
func (r *ZoneTagService) Update(ctx context.Context, params ZoneTagUpdateParams, opts ...option.RequestOption) (res *ZoneTagUpdateResponse, err error) {
	var env ZoneTagUpdateResponseEnvelope
	if params.IfMatch.Present {
		opts = append(opts, option.WithHeader("If-Match", fmt.Sprintf("%v", params.IfMatch)))
	}
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID.Value == "" {
		err = errors.New("missing required zone_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/tags", params.ZoneID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Removes all tags from a specific zone-level resource.
func (r *ZoneTagService) Delete(ctx context.Context, params ZoneTagDeleteParams, opts ...option.RequestOption) (err error) {
	if params.IfMatch.Present {
		opts = append(opts, option.WithHeader("If-Match", fmt.Sprintf("%v", params.IfMatch)))
	}
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if params.ZoneID.Value == "" {
		err = errors.New("missing required zone_id parameter")
		return err
	}
	path := fmt.Sprintf("zones/%s/tags", params.ZoneID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, params, nil, opts...)
	return err
}

// Retrieves tags for a specific zone-level resource.
func (r *ZoneTagService) Get(ctx context.Context, params ZoneTagGetParams, opts ...option.RequestOption) (res *ZoneTagGetResponse, err error) {
	var env ZoneTagGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.ZoneID.Value == "" {
		err = errors.New("missing required zone_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("zones/%s/tags", params.ZoneID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Response for access_application resources
type ZoneTagUpdateResponse struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// This field can have the runtime type of [map[string]string].
	Tags interface{}               `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseType `json:"type" api:"required"`
	// Access application ID is required only for access_application_policy resources
	AccessApplicationID string `json:"access_application_id" format:"uuid"`
	// This field can have the runtime type of
	// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorkerNavigation].
	Navigation interface{} `json:"navigation"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time `json:"tags_updated_at" format:"date-time"`
	// Worker ID is required only for worker_version resources
	WorkerID string `json:"worker_id"`
	// Zone ID is required only for zone-level resources
	ZoneID string                    `json:"zone_id"`
	JSON   zoneTagUpdateResponseJSON `json:"-"`
	union  ZoneTagUpdateResponseUnion
}

// zoneTagUpdateResponseJSON contains the JSON metadata for the struct
// [ZoneTagUpdateResponse]
type zoneTagUpdateResponseJSON struct {
	ID                  apijson.Field
	Etag                apijson.Field
	Name                apijson.Field
	Tags                apijson.Field
	Type                apijson.Field
	AccessApplicationID apijson.Field
	Navigation          apijson.Field
	TagsUpdatedAt       apijson.Field
	WorkerID            apijson.Field
	ZoneID              apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r zoneTagUpdateResponseJSON) RawJSON() string {
	return r.raw
}

func (r *ZoneTagUpdateResponse) UnmarshalJSON(data []byte) (err error) {
	*r = ZoneTagUpdateResponse{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [ZoneTagUpdateResponseUnion] interface which you can cast to
// the specific types for more type safety.
//
// Possible runtime types of the union are
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplication],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicy],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessGroup],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessServiceToken],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccount],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountRuleset],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAIGateway],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchInstance],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchNamespace],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingPolicy],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingWebhook],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAPIGatewayOperation],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAppLibraryApplication],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCloudflaredTunnel],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomCertificate],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomHostname],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSDeployment],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicy],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicySet],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSWorkload],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectD1Database],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDevice],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDNSRecord],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDurableObjectNamespace],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayList],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayRule],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectHealthcheck],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectImage],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectInfrastructureTarget],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectKVNamespace],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancer],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitor],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerPool],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectManagedClientCertificate],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorker],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectPagesProject],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectQueue],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectR2Bucket],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectResourceShare],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamLiveInput],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamVideo],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectVectorizeIndex],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorker],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerRoute],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerVersion],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZone],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneRuleset].
func (r ZoneTagUpdateResponse) AsUnion() ZoneTagUpdateResponseUnion {
	return r.union
}

// Response for access_application resources
//
// Union satisfied by
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplication],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicy],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessGroup],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessServiceToken],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccount],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountRuleset],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAIGateway],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchInstance],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchNamespace],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingPolicy],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingWebhook],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAPIGatewayOperation],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAppLibraryApplication],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCloudflaredTunnel],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomCertificate],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomHostname],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSDeployment],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicy],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicySet],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSWorkload],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectD1Database],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDevice],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDNSRecord],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDurableObjectNamespace],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayList],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayRule],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectHealthcheck],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectImage],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectInfrastructureTarget],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectKVNamespace],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancer],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitor],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerPool],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectManagedClientCertificate],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorker],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectPagesProject],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectQueue],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectR2Bucket],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectResourceShare],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamLiveInput],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamVideo],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectVectorizeIndex],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorker],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerRoute],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerVersion],
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZone] or
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneRuleset].
type ZoneTagUpdateResponseUnion interface {
	implementsZoneTagUpdateResponse()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*ZoneTagUpdateResponseUnion)(nil)).Elem(),
		"type",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplication{}),
			DiscriminatorValue: "access_application",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicy{}),
			DiscriminatorValue: "access_application_policy",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessGroup{}),
			DiscriminatorValue: "access_group",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessServiceToken{}),
			DiscriminatorValue: "access_service_token",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccount{}),
			DiscriminatorValue: "account",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountRuleset{}),
			DiscriminatorValue: "account_ruleset",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAIGateway{}),
			DiscriminatorValue: "ai_gateway",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchInstance{}),
			DiscriminatorValue: "ai_search_instance",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchNamespace{}),
			DiscriminatorValue: "ai_search_namespace",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingPolicy{}),
			DiscriminatorValue: "alerting_policy",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingWebhook{}),
			DiscriminatorValue: "alerting_webhook",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAPIGatewayOperation{}),
			DiscriminatorValue: "api_gateway_operation",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAppLibraryApplication{}),
			DiscriminatorValue: "app_library_application",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCloudflaredTunnel{}),
			DiscriminatorValue: "cloudflared_tunnel",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomCertificate{}),
			DiscriminatorValue: "custom_certificate",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomHostname{}),
			DiscriminatorValue: "custom_hostname",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSDeployment{}),
			DiscriminatorValue: "cws_deployment",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicy{}),
			DiscriminatorValue: "cws_policy",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicySet{}),
			DiscriminatorValue: "cws_policy_set",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSWorkload{}),
			DiscriminatorValue: "cws_workload",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectD1Database{}),
			DiscriminatorValue: "d1_database",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDevice{}),
			DiscriminatorValue: "device",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDNSRecord{}),
			DiscriminatorValue: "dns_record",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDurableObjectNamespace{}),
			DiscriminatorValue: "durable_object_namespace",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayList{}),
			DiscriminatorValue: "gateway_list",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayRule{}),
			DiscriminatorValue: "gateway_rule",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectHealthcheck{}),
			DiscriminatorValue: "healthcheck",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectImage{}),
			DiscriminatorValue: "image",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectInfrastructureTarget{}),
			DiscriminatorValue: "infrastructure_target",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectKVNamespace{}),
			DiscriminatorValue: "kv_namespace",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancer{}),
			DiscriminatorValue: "load_balancer",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitor{}),
			DiscriminatorValue: "load_balancer_monitor",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerPool{}),
			DiscriminatorValue: "load_balancer_pool",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectManagedClientCertificate{}),
			DiscriminatorValue: "managed_client_certificate",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorker{}),
			DiscriminatorValue: "namespace_worker",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectPagesProject{}),
			DiscriminatorValue: "pages_project",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectQueue{}),
			DiscriminatorValue: "queue",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectR2Bucket{}),
			DiscriminatorValue: "r2_bucket",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectResourceShare{}),
			DiscriminatorValue: "resource_share",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamLiveInput{}),
			DiscriminatorValue: "stream_live_input",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamVideo{}),
			DiscriminatorValue: "stream_video",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectVectorizeIndex{}),
			DiscriminatorValue: "vectorize_index",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorker{}),
			DiscriminatorValue: "worker",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerRoute{}),
			DiscriminatorValue: "worker_route",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerVersion{}),
			DiscriminatorValue: "worker_version",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZone{}),
			DiscriminatorValue: "zone",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneRuleset{}),
			DiscriminatorValue: "zone_ruleset",
		},
	)
}

// Response for access_application resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplication struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                             `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                     `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplication]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplication) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplication) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationTypeAccessApplication ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationType = "access_application"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationTypeAccessApplication:
		return true
	}
	return false
}

// Response for access_application_policy resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicy struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// Access application ID is required only for access_application_policy resources
	AccessApplicationID string `json:"access_application_id" api:"required" format:"uuid"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                                   `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                           `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicy]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyJSON struct {
	ID                  apijson.Field
	AccessApplicationID apijson.Field
	Etag                apijson.Field
	Name                apijson.Field
	Tags                apijson.Field
	Type                apijson.Field
	ZoneID              apijson.Field
	TagsUpdatedAt       apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicy) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicy) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyTypeAccessApplicationPolicy ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyType = "access_application_policy"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyTypeAccessApplicationPolicy:
		return true
	}
	return false
}

// Response for access_group resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessGroup struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                       `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessGroupType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                               `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessGroupJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessGroupJSON contains
// the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessGroup]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessGroupJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessGroup) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessGroupJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessGroup) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessGroupType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessGroupTypeAccessGroup ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessGroupType = "access_group"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessGroupType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessGroupTypeAccessGroup:
		return true
	}
	return false
}

// Response for access_service_token resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessServiceToken struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                              `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessServiceTokenType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                      `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessServiceTokenJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessServiceTokenJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessServiceToken]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessServiceTokenJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessServiceToken) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessServiceTokenJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessServiceToken) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessServiceTokenType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessServiceTokenTypeAccessServiceToken ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessServiceTokenType = "access_service_token"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessServiceTokenType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccessServiceTokenTypeAccessServiceToken:
		return true
	}
	return false
}

// Response for account resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccount struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                   `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                           `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountJSON contains the
// JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccount]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccount) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccount) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountTypeAccount ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountType = "account"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountTypeAccount:
		return true
	}
	return false
}

// Response for account_ruleset resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountRuleset struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                          `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountRulesetType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                  `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountRulesetJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountRulesetJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountRuleset]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountRulesetJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountRuleset) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountRulesetJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountRuleset) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountRulesetType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountRulesetTypeAccountRuleset ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountRulesetType = "account_ruleset"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountRulesetType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAccountRulesetTypeAccountRuleset:
		return true
	}
	return false
}

// Response for ai_gateway resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAIGateway struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                     `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAIGatewayType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                             `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAIGatewayJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAIGatewayJSON contains
// the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAIGateway]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAIGatewayJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAIGateway) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAIGatewayJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAIGateway) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAIGatewayType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAIGatewayTypeAIGateway ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAIGatewayType = "ai_gateway"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAIGatewayType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAIGatewayTypeAIGateway:
		return true
	}
	return false
}

// Response for ai_search_instance resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchInstance struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                            `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchInstanceType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                    `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchInstanceJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchInstanceJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchInstance]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchInstanceJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchInstance) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchInstanceJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchInstance) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchInstanceType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchInstanceTypeAISearchInstance ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchInstanceType = "ai_search_instance"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchInstanceType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchInstanceTypeAISearchInstance:
		return true
	}
	return false
}

// Response for ai_search_namespace resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchNamespace struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                             `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchNamespaceType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                     `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchNamespaceJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchNamespaceJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchNamespace]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchNamespaceJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchNamespace) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchNamespaceJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchNamespace) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchNamespaceType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchNamespaceTypeAISearchNamespace ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchNamespaceType = "ai_search_namespace"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchNamespaceType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAISearchNamespaceTypeAISearchNamespace:
		return true
	}
	return false
}

// Response for alerting_policy resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingPolicy struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                          `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingPolicyType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                  `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingPolicyJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingPolicyJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingPolicy]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingPolicyJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingPolicy) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingPolicyJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingPolicy) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingPolicyType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingPolicyTypeAlertingPolicy ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingPolicyType = "alerting_policy"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingPolicyType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingPolicyTypeAlertingPolicy:
		return true
	}
	return false
}

// Response for alerting_webhook resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingWebhook struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                           `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingWebhookType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                   `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingWebhookJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingWebhookJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingWebhook]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingWebhookJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingWebhook) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingWebhookJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingWebhook) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingWebhookType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingWebhookTypeAlertingWebhook ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingWebhookType = "alerting_webhook"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingWebhookType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAlertingWebhookTypeAlertingWebhook:
		return true
	}
	return false
}

// Response for api_gateway_operation resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAPIGatewayOperation struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                               `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                       `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAPIGatewayOperation]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAPIGatewayOperation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAPIGatewayOperation) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationTypeAPIGatewayOperation ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationType = "api_gateway_operation"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationTypeAPIGatewayOperation:
		return true
	}
	return false
}

// Response for app_library_application resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAppLibraryApplication struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                                 `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                         `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAppLibraryApplication]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAppLibraryApplication) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAppLibraryApplication) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationTypeAppLibraryApplication ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationType = "app_library_application"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationTypeAppLibraryApplication:
		return true
	}
	return false
}

// Response for cloudflared_tunnel resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCloudflaredTunnel struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                             `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                     `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCloudflaredTunnel]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCloudflaredTunnel) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCloudflaredTunnel) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelTypeCloudflaredTunnel ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelType = "cloudflared_tunnel"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelTypeCloudflaredTunnel:
		return true
	}
	return false
}

// Response for custom_certificate resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomCertificate struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                             `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomCertificateType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                     `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomCertificateJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomCertificateJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomCertificate]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomCertificateJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomCertificateJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomCertificate) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomCertificateType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomCertificateTypeCustomCertificate ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomCertificateType = "custom_certificate"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomCertificateType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomCertificateTypeCustomCertificate:
		return true
	}
	return false
}

// Response for custom_hostname resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomHostname struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                          `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomHostnameType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                  `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomHostnameJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomHostnameJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomHostname]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomHostnameJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomHostname) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomHostnameJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomHostname) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomHostnameType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomHostnameTypeCustomHostname ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomHostnameType = "custom_hostname"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomHostnameType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCustomHostnameTypeCustomHostname:
		return true
	}
	return false
}

// Response for cws_deployment resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSDeployment struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                         `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSDeploymentType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                 `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSDeploymentJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSDeploymentJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSDeployment]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSDeploymentJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSDeployment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSDeploymentJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSDeployment) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSDeploymentType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSDeploymentTypeCWSDeployment ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSDeploymentType = "cws_deployment"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSDeploymentType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSDeploymentTypeCWSDeployment:
		return true
	}
	return false
}

// Response for cws_policy resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicy struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                     `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicyType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                             `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicyJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicyJSON contains
// the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicy]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicyJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicy) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicyJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicy) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicyType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicyTypeCWSPolicy ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicyType = "cws_policy"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicyType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicyTypeCWSPolicy:
		return true
	}
	return false
}

// Response for cws_policy_set resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicySet struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                        `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicySetType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicySetJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicySetJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicySet]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicySetJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicySet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicySetJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicySet) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicySetType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicySetTypeCWSPolicySet ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicySetType = "cws_policy_set"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicySetType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSPolicySetTypeCWSPolicySet:
		return true
	}
	return false
}

// Response for cws_workload resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSWorkload struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                       `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSWorkloadType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                               `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSWorkloadJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSWorkloadJSON contains
// the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSWorkload]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSWorkloadJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSWorkload) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSWorkloadJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSWorkload) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSWorkloadType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSWorkloadTypeCWSWorkload ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSWorkloadType = "cws_workload"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSWorkloadType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectCWSWorkloadTypeCWSWorkload:
		return true
	}
	return false
}

// Response for d1_database resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectD1Database struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                      `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectD1DatabaseType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                              `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectD1DatabaseJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectD1DatabaseJSON contains
// the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectD1Database]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectD1DatabaseJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectD1Database) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectD1DatabaseJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectD1Database) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectD1DatabaseType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectD1DatabaseTypeD1Database ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectD1DatabaseType = "d1_database"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectD1DatabaseType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectD1DatabaseTypeD1Database:
		return true
	}
	return false
}

// Response for device resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDevice struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                  `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDeviceType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                          `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectDeviceJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectDeviceJSON contains the
// JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDevice]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectDeviceJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDevice) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectDeviceJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDevice) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDeviceType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDeviceTypeDevice ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDeviceType = "device"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDeviceType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDeviceTypeDevice:
		return true
	}
	return false
}

// Response for dns_record resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDNSRecord struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                     `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDNSRecordType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                             `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectDNSRecordJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectDNSRecordJSON contains
// the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDNSRecord]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectDNSRecordJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDNSRecord) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectDNSRecordJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDNSRecord) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDNSRecordType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDNSRecordTypeDNSRecord ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDNSRecordType = "dns_record"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDNSRecordType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDNSRecordTypeDNSRecord:
		return true
	}
	return false
}

// Response for durable_object_namespace resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDurableObjectNamespace struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                                  `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                          `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDurableObjectNamespace]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDurableObjectNamespace) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDurableObjectNamespace) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceTypeDurableObjectNamespace ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceType = "durable_object_namespace"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceTypeDurableObjectNamespace:
		return true
	}
	return false
}

// Response for gateway_list resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayList struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                       `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayListType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                               `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayListJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayListJSON contains
// the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayList]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayListJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayList) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayListJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayList) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayListType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayListTypeGatewayList ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayListType = "gateway_list"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayListType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayListTypeGatewayList:
		return true
	}
	return false
}

// Response for gateway_rule resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayRule struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                       `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayRuleType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                               `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayRuleJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayRuleJSON contains
// the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayRule]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayRuleJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayRule) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayRuleJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayRule) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayRuleType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayRuleTypeGatewayRule ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayRuleType = "gateway_rule"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayRuleType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectGatewayRuleTypeGatewayRule:
		return true
	}
	return false
}

// Response for healthcheck resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectHealthcheck struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                       `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectHealthcheckType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                               `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectHealthcheckJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectHealthcheckJSON contains
// the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectHealthcheck]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectHealthcheckJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectHealthcheck) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectHealthcheckJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectHealthcheck) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectHealthcheckType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectHealthcheckTypeHealthcheck ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectHealthcheckType = "healthcheck"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectHealthcheckType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectHealthcheckTypeHealthcheck:
		return true
	}
	return false
}

// Response for image resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectImage struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                 `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectImageType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                         `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectImageJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectImageJSON contains the
// JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectImage]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectImageJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectImage) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectImageJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectImage) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectImageType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectImageTypeImage ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectImageType = "image"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectImageType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectImageTypeImage:
		return true
	}
	return false
}

// Response for infrastructure_target resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectInfrastructureTarget struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                                `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectInfrastructureTargetType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                        `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectInfrastructureTargetJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectInfrastructureTargetJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectInfrastructureTarget]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectInfrastructureTargetJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectInfrastructureTarget) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectInfrastructureTargetJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectInfrastructureTarget) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectInfrastructureTargetType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectInfrastructureTargetTypeInfrastructureTarget ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectInfrastructureTargetType = "infrastructure_target"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectInfrastructureTargetType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectInfrastructureTargetTypeInfrastructureTarget:
		return true
	}
	return false
}

// Response for kv_namespace resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectKVNamespace struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                       `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectKVNamespaceType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                               `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectKVNamespaceJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectKVNamespaceJSON contains
// the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectKVNamespace]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectKVNamespaceJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectKVNamespace) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectKVNamespaceJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectKVNamespace) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectKVNamespaceType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectKVNamespaceTypeKVNamespace ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectKVNamespaceType = "kv_namespace"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectKVNamespaceType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectKVNamespaceTypeKVNamespace:
		return true
	}
	return false
}

// Response for load_balancer resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancer struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                        `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancer]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancer) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancer) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerTypeLoadBalancer ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerType = "load_balancer"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerTypeLoadBalancer:
		return true
	}
	return false
}

// Response for load_balancer_monitor resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitor struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                               `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                       `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitor]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitor) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitor) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorTypeLoadBalancerMonitor ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorType = "load_balancer_monitor"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorTypeLoadBalancerMonitor:
		return true
	}
	return false
}

// Response for load_balancer_pool resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerPool struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                            `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                    `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerPool]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerPool) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerPool) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolTypeLoadBalancerPool ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolType = "load_balancer_pool"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolTypeLoadBalancerPool:
		return true
	}
	return false
}

// Response for managed_client_certificate resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectManagedClientCertificate struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                                    `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectManagedClientCertificateType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                            `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectManagedClientCertificateJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectManagedClientCertificateJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectManagedClientCertificate]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectManagedClientCertificateJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectManagedClientCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectManagedClientCertificateJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectManagedClientCertificate) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectManagedClientCertificateType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectManagedClientCertificateTypeManagedClientCertificate ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectManagedClientCertificateType = "managed_client_certificate"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectManagedClientCertificateType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectManagedClientCertificateTypeManagedClientCertificate:
		return true
	}
	return false
}

// Response for namespace_worker resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorker struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                           `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorkerType `json:"type" api:"required"`
	// Read-only routing metadata resolved from EWC using the account and immutable
	// namespace Worker ID. Returned only by tagged-resource lists requested with
	// include_navigation=true. Omitted when lookup is unavailable or the child has
	// been deleted. Never supplied on tag writes or stored as extra_data.
	Navigation ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorkerNavigation `json:"navigation"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                   `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorkerJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorkerJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorker]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorkerJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	Navigation    apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorker) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorkerJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorker) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorkerType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorkerTypeNamespaceWorker ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorkerType = "namespace_worker"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorkerType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorkerTypeNamespaceWorker:
		return true
	}
	return false
}

// Read-only routing metadata resolved from EWC using the account and immutable
// namespace Worker ID. Returned only by tagged-resource lists requested with
// include_navigation=true. Omitted when lookup is unavailable or the child has
// been deleted. Never supplied on tag writes or stored as extra_data.
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorkerNavigation struct {
	NamespaceID   string                                                                                `json:"namespace_id" api:"required"`
	NamespaceName string                                                                                `json:"namespace_name" api:"required"`
	ScriptName    string                                                                                `json:"script_name" api:"required"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorkerNavigationJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorkerNavigationJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorkerNavigation]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorkerNavigationJSON struct {
	NamespaceID   apijson.Field
	NamespaceName apijson.Field
	ScriptName    apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorkerNavigation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectNamespaceWorkerNavigationJSON) RawJSON() string {
	return r.raw
}

// Response for pages_project resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectPagesProject struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                        `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectPagesProjectType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectPagesProjectJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectPagesProjectJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectPagesProject]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectPagesProjectJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectPagesProject) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectPagesProjectJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectPagesProject) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectPagesProjectType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectPagesProjectTypePagesProject ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectPagesProjectType = "pages_project"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectPagesProjectType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectPagesProjectTypePagesProject:
		return true
	}
	return false
}

// Response for queue resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectQueue struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                 `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectQueueType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                         `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectQueueJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectQueueJSON contains the
// JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectQueue]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectQueueJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectQueue) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectQueueJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectQueue) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectQueueType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectQueueTypeQueue ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectQueueType = "queue"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectQueueType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectQueueTypeQueue:
		return true
	}
	return false
}

// Response for r2_bucket resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectR2Bucket struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                    `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectR2BucketType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                            `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectR2BucketJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectR2BucketJSON contains
// the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectR2Bucket]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectR2BucketJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectR2Bucket) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectR2BucketJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectR2Bucket) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectR2BucketType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectR2BucketTypeR2Bucket ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectR2BucketType = "r2_bucket"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectR2BucketType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectR2BucketTypeR2Bucket:
		return true
	}
	return false
}

// Response for resource_share resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectResourceShare struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                         `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectResourceShareType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                 `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectResourceShareJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectResourceShareJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectResourceShare]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectResourceShareJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectResourceShare) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectResourceShareJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectResourceShare) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectResourceShareType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectResourceShareTypeResourceShare ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectResourceShareType = "resource_share"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectResourceShareType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectResourceShareTypeResourceShare:
		return true
	}
	return false
}

// Response for stream_live_input resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamLiveInput struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                           `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamLiveInputType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                   `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamLiveInputJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamLiveInputJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamLiveInput]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamLiveInputJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamLiveInput) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamLiveInputJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamLiveInput) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamLiveInputType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamLiveInputTypeStreamLiveInput ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamLiveInputType = "stream_live_input"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamLiveInputType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamLiveInputTypeStreamLiveInput:
		return true
	}
	return false
}

// Response for stream_video resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamVideo struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                       `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamVideoType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                               `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamVideoJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamVideoJSON contains
// the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamVideo]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamVideoJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamVideo) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamVideoJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamVideo) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamVideoType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamVideoTypeStreamVideo ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamVideoType = "stream_video"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamVideoType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectStreamVideoTypeStreamVideo:
		return true
	}
	return false
}

// Response for vectorize_index resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectVectorizeIndex struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                          `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectVectorizeIndexType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                  `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectVectorizeIndexJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectVectorizeIndexJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectVectorizeIndex]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectVectorizeIndexJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectVectorizeIndex) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectVectorizeIndexJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectVectorizeIndex) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectVectorizeIndexType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectVectorizeIndexTypeVectorizeIndex ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectVectorizeIndexType = "vectorize_index"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectVectorizeIndexType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectVectorizeIndexTypeVectorizeIndex:
		return true
	}
	return false
}

// Response for worker resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorker struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                  `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                          `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerJSON contains the
// JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorker]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorker) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorker) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerTypeWorker ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerType = "worker"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerTypeWorker:
		return true
	}
	return false
}

// Response for worker_route resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerRoute struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                       `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerRouteType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                               `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerRouteJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerRouteJSON contains
// the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerRoute]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerRouteJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerRoute) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerRouteJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerRoute) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerRouteType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerRouteTypeWorkerRoute ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerRouteType = "worker_route"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerRouteType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerRouteTypeWorkerRoute:
		return true
	}
	return false
}

// Response for worker_version resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerVersion struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                         `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerVersionType `json:"type" api:"required"`
	// Worker ID is required only for worker_version resources
	WorkerID string `json:"worker_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                 `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerVersionJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerVersionJSON
// contains the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerVersion]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerVersionJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	WorkerID      apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerVersion) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerVersionJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerVersion) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerVersionType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerVersionTypeWorkerVersion ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerVersionType = "worker_version"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerVersionType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectWorkerVersionTypeWorkerVersion:
		return true
	}
	return false
}

// Response for zone resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZone struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                        `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneJSON contains the
// JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZone]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZone) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZone) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneTypeZone ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneType = "zone"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneTypeZone:
		return true
	}
	return false
}

// Response for zone_ruleset resources
type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneRuleset struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                       `json:"tags" api:"required"`
	Type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneRulesetType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                               `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneRulesetJSON `json:"-"`
}

// zoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneRulesetJSON contains
// the JSON metadata for the struct
// [ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneRuleset]
type zoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneRulesetJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneRuleset) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneRulesetJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneRuleset) implementsZoneTagUpdateResponse() {
}

type ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneRulesetType string

const (
	ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneRulesetTypeZoneRuleset ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneRulesetType = "zone_ruleset"
)

func (r ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneRulesetType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseResourceTaggingTaggedResourceObjectZoneRulesetTypeZoneRuleset:
		return true
	}
	return false
}

type ZoneTagUpdateResponseType string

const (
	ZoneTagUpdateResponseTypeAccessApplication        ZoneTagUpdateResponseType = "access_application"
	ZoneTagUpdateResponseTypeAccessApplicationPolicy  ZoneTagUpdateResponseType = "access_application_policy"
	ZoneTagUpdateResponseTypeAccessGroup              ZoneTagUpdateResponseType = "access_group"
	ZoneTagUpdateResponseTypeAccessServiceToken       ZoneTagUpdateResponseType = "access_service_token"
	ZoneTagUpdateResponseTypeAccount                  ZoneTagUpdateResponseType = "account"
	ZoneTagUpdateResponseTypeAccountRuleset           ZoneTagUpdateResponseType = "account_ruleset"
	ZoneTagUpdateResponseTypeAIGateway                ZoneTagUpdateResponseType = "ai_gateway"
	ZoneTagUpdateResponseTypeAISearchInstance         ZoneTagUpdateResponseType = "ai_search_instance"
	ZoneTagUpdateResponseTypeAISearchNamespace        ZoneTagUpdateResponseType = "ai_search_namespace"
	ZoneTagUpdateResponseTypeAlertingPolicy           ZoneTagUpdateResponseType = "alerting_policy"
	ZoneTagUpdateResponseTypeAlertingWebhook          ZoneTagUpdateResponseType = "alerting_webhook"
	ZoneTagUpdateResponseTypeAPIGatewayOperation      ZoneTagUpdateResponseType = "api_gateway_operation"
	ZoneTagUpdateResponseTypeAppLibraryApplication    ZoneTagUpdateResponseType = "app_library_application"
	ZoneTagUpdateResponseTypeCloudflaredTunnel        ZoneTagUpdateResponseType = "cloudflared_tunnel"
	ZoneTagUpdateResponseTypeCustomCertificate        ZoneTagUpdateResponseType = "custom_certificate"
	ZoneTagUpdateResponseTypeCustomHostname           ZoneTagUpdateResponseType = "custom_hostname"
	ZoneTagUpdateResponseTypeCWSDeployment            ZoneTagUpdateResponseType = "cws_deployment"
	ZoneTagUpdateResponseTypeCWSPolicy                ZoneTagUpdateResponseType = "cws_policy"
	ZoneTagUpdateResponseTypeCWSPolicySet             ZoneTagUpdateResponseType = "cws_policy_set"
	ZoneTagUpdateResponseTypeCWSWorkload              ZoneTagUpdateResponseType = "cws_workload"
	ZoneTagUpdateResponseTypeD1Database               ZoneTagUpdateResponseType = "d1_database"
	ZoneTagUpdateResponseTypeDevice                   ZoneTagUpdateResponseType = "device"
	ZoneTagUpdateResponseTypeDNSRecord                ZoneTagUpdateResponseType = "dns_record"
	ZoneTagUpdateResponseTypeDurableObjectNamespace   ZoneTagUpdateResponseType = "durable_object_namespace"
	ZoneTagUpdateResponseTypeGatewayList              ZoneTagUpdateResponseType = "gateway_list"
	ZoneTagUpdateResponseTypeGatewayRule              ZoneTagUpdateResponseType = "gateway_rule"
	ZoneTagUpdateResponseTypeHealthcheck              ZoneTagUpdateResponseType = "healthcheck"
	ZoneTagUpdateResponseTypeImage                    ZoneTagUpdateResponseType = "image"
	ZoneTagUpdateResponseTypeInfrastructureTarget     ZoneTagUpdateResponseType = "infrastructure_target"
	ZoneTagUpdateResponseTypeKVNamespace              ZoneTagUpdateResponseType = "kv_namespace"
	ZoneTagUpdateResponseTypeLoadBalancer             ZoneTagUpdateResponseType = "load_balancer"
	ZoneTagUpdateResponseTypeLoadBalancerMonitor      ZoneTagUpdateResponseType = "load_balancer_monitor"
	ZoneTagUpdateResponseTypeLoadBalancerPool         ZoneTagUpdateResponseType = "load_balancer_pool"
	ZoneTagUpdateResponseTypeManagedClientCertificate ZoneTagUpdateResponseType = "managed_client_certificate"
	ZoneTagUpdateResponseTypeNamespaceWorker          ZoneTagUpdateResponseType = "namespace_worker"
	ZoneTagUpdateResponseTypePagesProject             ZoneTagUpdateResponseType = "pages_project"
	ZoneTagUpdateResponseTypeQueue                    ZoneTagUpdateResponseType = "queue"
	ZoneTagUpdateResponseTypeR2Bucket                 ZoneTagUpdateResponseType = "r2_bucket"
	ZoneTagUpdateResponseTypeResourceShare            ZoneTagUpdateResponseType = "resource_share"
	ZoneTagUpdateResponseTypeStreamLiveInput          ZoneTagUpdateResponseType = "stream_live_input"
	ZoneTagUpdateResponseTypeStreamVideo              ZoneTagUpdateResponseType = "stream_video"
	ZoneTagUpdateResponseTypeVectorizeIndex           ZoneTagUpdateResponseType = "vectorize_index"
	ZoneTagUpdateResponseTypeWorker                   ZoneTagUpdateResponseType = "worker"
	ZoneTagUpdateResponseTypeWorkerRoute              ZoneTagUpdateResponseType = "worker_route"
	ZoneTagUpdateResponseTypeWorkerVersion            ZoneTagUpdateResponseType = "worker_version"
	ZoneTagUpdateResponseTypeZone                     ZoneTagUpdateResponseType = "zone"
	ZoneTagUpdateResponseTypeZoneRuleset              ZoneTagUpdateResponseType = "zone_ruleset"
)

func (r ZoneTagUpdateResponseType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseTypeAccessApplication, ZoneTagUpdateResponseTypeAccessApplicationPolicy, ZoneTagUpdateResponseTypeAccessGroup, ZoneTagUpdateResponseTypeAccessServiceToken, ZoneTagUpdateResponseTypeAccount, ZoneTagUpdateResponseTypeAccountRuleset, ZoneTagUpdateResponseTypeAIGateway, ZoneTagUpdateResponseTypeAISearchInstance, ZoneTagUpdateResponseTypeAISearchNamespace, ZoneTagUpdateResponseTypeAlertingPolicy, ZoneTagUpdateResponseTypeAlertingWebhook, ZoneTagUpdateResponseTypeAPIGatewayOperation, ZoneTagUpdateResponseTypeAppLibraryApplication, ZoneTagUpdateResponseTypeCloudflaredTunnel, ZoneTagUpdateResponseTypeCustomCertificate, ZoneTagUpdateResponseTypeCustomHostname, ZoneTagUpdateResponseTypeCWSDeployment, ZoneTagUpdateResponseTypeCWSPolicy, ZoneTagUpdateResponseTypeCWSPolicySet, ZoneTagUpdateResponseTypeCWSWorkload, ZoneTagUpdateResponseTypeD1Database, ZoneTagUpdateResponseTypeDevice, ZoneTagUpdateResponseTypeDNSRecord, ZoneTagUpdateResponseTypeDurableObjectNamespace, ZoneTagUpdateResponseTypeGatewayList, ZoneTagUpdateResponseTypeGatewayRule, ZoneTagUpdateResponseTypeHealthcheck, ZoneTagUpdateResponseTypeImage, ZoneTagUpdateResponseTypeInfrastructureTarget, ZoneTagUpdateResponseTypeKVNamespace, ZoneTagUpdateResponseTypeLoadBalancer, ZoneTagUpdateResponseTypeLoadBalancerMonitor, ZoneTagUpdateResponseTypeLoadBalancerPool, ZoneTagUpdateResponseTypeManagedClientCertificate, ZoneTagUpdateResponseTypeNamespaceWorker, ZoneTagUpdateResponseTypePagesProject, ZoneTagUpdateResponseTypeQueue, ZoneTagUpdateResponseTypeR2Bucket, ZoneTagUpdateResponseTypeResourceShare, ZoneTagUpdateResponseTypeStreamLiveInput, ZoneTagUpdateResponseTypeStreamVideo, ZoneTagUpdateResponseTypeVectorizeIndex, ZoneTagUpdateResponseTypeWorker, ZoneTagUpdateResponseTypeWorkerRoute, ZoneTagUpdateResponseTypeWorkerVersion, ZoneTagUpdateResponseTypeZone, ZoneTagUpdateResponseTypeZoneRuleset:
		return true
	}
	return false
}

// Response for access_application resources
type ZoneTagGetResponse struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// This field can have the runtime type of [map[string]string].
	Tags interface{}            `json:"tags" api:"required"`
	Type ZoneTagGetResponseType `json:"type" api:"required"`
	// Access application ID is required only for access_application_policy resources
	AccessApplicationID string `json:"access_application_id" format:"uuid"`
	// This field can have the runtime type of
	// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorkerNavigation].
	Navigation interface{} `json:"navigation"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time `json:"tags_updated_at" format:"date-time"`
	// Worker ID is required only for worker_version resources
	WorkerID string `json:"worker_id"`
	// Zone ID is required only for zone-level resources
	ZoneID string                 `json:"zone_id"`
	JSON   zoneTagGetResponseJSON `json:"-"`
	union  ZoneTagGetResponseUnion
}

// zoneTagGetResponseJSON contains the JSON metadata for the struct
// [ZoneTagGetResponse]
type zoneTagGetResponseJSON struct {
	ID                  apijson.Field
	Etag                apijson.Field
	Name                apijson.Field
	Tags                apijson.Field
	Type                apijson.Field
	AccessApplicationID apijson.Field
	Navigation          apijson.Field
	TagsUpdatedAt       apijson.Field
	WorkerID            apijson.Field
	ZoneID              apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r zoneTagGetResponseJSON) RawJSON() string {
	return r.raw
}

func (r *ZoneTagGetResponse) UnmarshalJSON(data []byte) (err error) {
	*r = ZoneTagGetResponse{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [ZoneTagGetResponseUnion] interface which you can cast to the
// specific types for more type safety.
//
// Possible runtime types of the union are
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplication],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicy],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessGroup],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessServiceToken],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccount],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccountRuleset],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAIGateway],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchInstance],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchNamespace],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingPolicy],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingWebhook],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAPIGatewayOperation],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAppLibraryApplication],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCloudflaredTunnel],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomCertificate],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomHostname],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSDeployment],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicy],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicySet],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSWorkload],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectD1Database],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectDevice],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectDNSRecord],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectDurableObjectNamespace],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayList],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayRule],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectHealthcheck],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectImage],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectInfrastructureTarget],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectKVNamespace],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancer],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitor],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerPool],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectManagedClientCertificate],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorker],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectPagesProject],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectQueue],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectR2Bucket],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectResourceShare],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamLiveInput],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamVideo],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectVectorizeIndex],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorker],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerRoute],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerVersion],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectZone],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectZoneRuleset].
func (r ZoneTagGetResponse) AsUnion() ZoneTagGetResponseUnion {
	return r.union
}

// Response for access_application resources
//
// Union satisfied by
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplication],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicy],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessGroup],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessServiceToken],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccount],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccountRuleset],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAIGateway],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchInstance],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchNamespace],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingPolicy],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingWebhook],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAPIGatewayOperation],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAppLibraryApplication],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCloudflaredTunnel],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomCertificate],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomHostname],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSDeployment],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicy],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicySet],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSWorkload],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectD1Database],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectDevice],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectDNSRecord],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectDurableObjectNamespace],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayList],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayRule],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectHealthcheck],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectImage],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectInfrastructureTarget],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectKVNamespace],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancer],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitor],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerPool],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectManagedClientCertificate],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorker],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectPagesProject],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectQueue],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectR2Bucket],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectResourceShare],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamLiveInput],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamVideo],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectVectorizeIndex],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorker],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerRoute],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerVersion],
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectZone] or
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectZoneRuleset].
type ZoneTagGetResponseUnion interface {
	implementsZoneTagGetResponse()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*ZoneTagGetResponseUnion)(nil)).Elem(),
		"type",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplication{}),
			DiscriminatorValue: "access_application",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicy{}),
			DiscriminatorValue: "access_application_policy",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessGroup{}),
			DiscriminatorValue: "access_group",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessServiceToken{}),
			DiscriminatorValue: "access_service_token",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccount{}),
			DiscriminatorValue: "account",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccountRuleset{}),
			DiscriminatorValue: "account_ruleset",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectAIGateway{}),
			DiscriminatorValue: "ai_gateway",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchInstance{}),
			DiscriminatorValue: "ai_search_instance",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchNamespace{}),
			DiscriminatorValue: "ai_search_namespace",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingPolicy{}),
			DiscriminatorValue: "alerting_policy",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingWebhook{}),
			DiscriminatorValue: "alerting_webhook",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectAPIGatewayOperation{}),
			DiscriminatorValue: "api_gateway_operation",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectAppLibraryApplication{}),
			DiscriminatorValue: "app_library_application",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectCloudflaredTunnel{}),
			DiscriminatorValue: "cloudflared_tunnel",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomCertificate{}),
			DiscriminatorValue: "custom_certificate",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomHostname{}),
			DiscriminatorValue: "custom_hostname",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSDeployment{}),
			DiscriminatorValue: "cws_deployment",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicy{}),
			DiscriminatorValue: "cws_policy",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicySet{}),
			DiscriminatorValue: "cws_policy_set",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSWorkload{}),
			DiscriminatorValue: "cws_workload",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectD1Database{}),
			DiscriminatorValue: "d1_database",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectDevice{}),
			DiscriminatorValue: "device",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectDNSRecord{}),
			DiscriminatorValue: "dns_record",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectDurableObjectNamespace{}),
			DiscriminatorValue: "durable_object_namespace",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayList{}),
			DiscriminatorValue: "gateway_list",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayRule{}),
			DiscriminatorValue: "gateway_rule",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectHealthcheck{}),
			DiscriminatorValue: "healthcheck",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectImage{}),
			DiscriminatorValue: "image",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectInfrastructureTarget{}),
			DiscriminatorValue: "infrastructure_target",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectKVNamespace{}),
			DiscriminatorValue: "kv_namespace",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancer{}),
			DiscriminatorValue: "load_balancer",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitor{}),
			DiscriminatorValue: "load_balancer_monitor",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerPool{}),
			DiscriminatorValue: "load_balancer_pool",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectManagedClientCertificate{}),
			DiscriminatorValue: "managed_client_certificate",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorker{}),
			DiscriminatorValue: "namespace_worker",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectPagesProject{}),
			DiscriminatorValue: "pages_project",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectQueue{}),
			DiscriminatorValue: "queue",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectR2Bucket{}),
			DiscriminatorValue: "r2_bucket",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectResourceShare{}),
			DiscriminatorValue: "resource_share",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamLiveInput{}),
			DiscriminatorValue: "stream_live_input",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamVideo{}),
			DiscriminatorValue: "stream_video",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectVectorizeIndex{}),
			DiscriminatorValue: "vectorize_index",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorker{}),
			DiscriminatorValue: "worker",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerRoute{}),
			DiscriminatorValue: "worker_route",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerVersion{}),
			DiscriminatorValue: "worker_version",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectZone{}),
			DiscriminatorValue: "zone",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ZoneTagGetResponseResourceTaggingTaggedResourceObjectZoneRuleset{}),
			DiscriminatorValue: "zone_ruleset",
		},
	)
}

// Response for access_application resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplication struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                          `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                  `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationJSON
// contains the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplication]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplication) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplication) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationTypeAccessApplication ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationType = "access_application"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationTypeAccessApplication:
		return true
	}
	return false
}

// Response for access_application_policy resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicy struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// Access application ID is required only for access_application_policy resources
	AccessApplicationID string `json:"access_application_id" api:"required" format:"uuid"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                                `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                        `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyJSON
// contains the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicy]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyJSON struct {
	ID                  apijson.Field
	AccessApplicationID apijson.Field
	Etag                apijson.Field
	Name                apijson.Field
	Tags                apijson.Field
	Type                apijson.Field
	ZoneID              apijson.Field
	TagsUpdatedAt       apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicy) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicy) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyTypeAccessApplicationPolicy ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyType = "access_application_policy"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessApplicationPolicyTypeAccessApplicationPolicy:
		return true
	}
	return false
}

// Response for access_group resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessGroup struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                    `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessGroupType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                            `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectAccessGroupJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectAccessGroupJSON contains
// the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessGroup]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectAccessGroupJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessGroup) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectAccessGroupJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessGroup) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessGroupType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessGroupTypeAccessGroup ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessGroupType = "access_group"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessGroupType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessGroupTypeAccessGroup:
		return true
	}
	return false
}

// Response for access_service_token resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessServiceToken struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                           `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessServiceTokenType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                   `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectAccessServiceTokenJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectAccessServiceTokenJSON
// contains the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessServiceToken]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectAccessServiceTokenJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessServiceToken) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectAccessServiceTokenJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessServiceToken) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessServiceTokenType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessServiceTokenTypeAccessServiceToken ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessServiceTokenType = "access_service_token"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessServiceTokenType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccessServiceTokenTypeAccessServiceToken:
		return true
	}
	return false
}

// Response for account resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccount struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccountType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                        `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectAccountJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectAccountJSON contains the
// JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccount]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectAccountJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccount) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectAccountJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccount) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccountType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccountTypeAccount ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccountType = "account"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccountType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccountTypeAccount:
		return true
	}
	return false
}

// Response for account_ruleset resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccountRuleset struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                       `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccountRulesetType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                               `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectAccountRulesetJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectAccountRulesetJSON contains
// the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccountRuleset]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectAccountRulesetJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccountRuleset) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectAccountRulesetJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccountRuleset) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccountRulesetType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccountRulesetTypeAccountRuleset ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccountRulesetType = "account_ruleset"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccountRulesetType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectAccountRulesetTypeAccountRuleset:
		return true
	}
	return false
}

// Response for ai_gateway resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAIGateway struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                  `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAIGatewayType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                          `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectAIGatewayJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectAIGatewayJSON contains the
// JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAIGateway]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectAIGatewayJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectAIGateway) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectAIGatewayJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAIGateway) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAIGatewayType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectAIGatewayTypeAIGateway ZoneTagGetResponseResourceTaggingTaggedResourceObjectAIGatewayType = "ai_gateway"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAIGatewayType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectAIGatewayTypeAIGateway:
		return true
	}
	return false
}

// Response for ai_search_instance resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchInstance struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                         `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchInstanceType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                 `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchInstanceJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchInstanceJSON
// contains the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchInstance]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchInstanceJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchInstance) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchInstanceJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchInstance) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchInstanceType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchInstanceTypeAISearchInstance ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchInstanceType = "ai_search_instance"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchInstanceType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchInstanceTypeAISearchInstance:
		return true
	}
	return false
}

// Response for ai_search_namespace resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchNamespace struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                          `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchNamespaceType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                  `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchNamespaceJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchNamespaceJSON
// contains the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchNamespace]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchNamespaceJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchNamespace) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchNamespaceJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchNamespace) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchNamespaceType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchNamespaceTypeAISearchNamespace ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchNamespaceType = "ai_search_namespace"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchNamespaceType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectAISearchNamespaceTypeAISearchNamespace:
		return true
	}
	return false
}

// Response for alerting_policy resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingPolicy struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                       `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingPolicyType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                               `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingPolicyJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingPolicyJSON contains
// the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingPolicy]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingPolicyJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingPolicy) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingPolicyJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingPolicy) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingPolicyType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingPolicyTypeAlertingPolicy ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingPolicyType = "alerting_policy"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingPolicyType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingPolicyTypeAlertingPolicy:
		return true
	}
	return false
}

// Response for alerting_webhook resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingWebhook struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                        `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingWebhookType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingWebhookJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingWebhookJSON
// contains the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingWebhook]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingWebhookJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingWebhook) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingWebhookJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingWebhook) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingWebhookType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingWebhookTypeAlertingWebhook ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingWebhookType = "alerting_webhook"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingWebhookType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectAlertingWebhookTypeAlertingWebhook:
		return true
	}
	return false
}

// Response for api_gateway_operation resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAPIGatewayOperation struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                            `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                    `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationJSON
// contains the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAPIGatewayOperation]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectAPIGatewayOperation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAPIGatewayOperation) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationTypeAPIGatewayOperation ZoneTagGetResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationType = "api_gateway_operation"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectAPIGatewayOperationTypeAPIGatewayOperation:
		return true
	}
	return false
}

// Response for app_library_application resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAppLibraryApplication struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                              `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                      `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationJSON
// contains the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectAppLibraryApplication]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectAppLibraryApplication) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAppLibraryApplication) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationTypeAppLibraryApplication ZoneTagGetResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationType = "app_library_application"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectAppLibraryApplicationTypeAppLibraryApplication:
		return true
	}
	return false
}

// Response for cloudflared_tunnel resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCloudflaredTunnel struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                          `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                  `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelJSON
// contains the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCloudflaredTunnel]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectCloudflaredTunnel) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectCloudflaredTunnel) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelTypeCloudflaredTunnel ZoneTagGetResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelType = "cloudflared_tunnel"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectCloudflaredTunnelTypeCloudflaredTunnel:
		return true
	}
	return false
}

// Response for custom_certificate resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomCertificate struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                          `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomCertificateType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                  `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectCustomCertificateJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectCustomCertificateJSON
// contains the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomCertificate]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectCustomCertificateJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectCustomCertificateJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomCertificate) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomCertificateType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomCertificateTypeCustomCertificate ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomCertificateType = "custom_certificate"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomCertificateType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomCertificateTypeCustomCertificate:
		return true
	}
	return false
}

// Response for custom_hostname resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomHostname struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                       `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomHostnameType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                               `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectCustomHostnameJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectCustomHostnameJSON contains
// the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomHostname]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectCustomHostnameJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomHostname) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectCustomHostnameJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomHostname) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomHostnameType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomHostnameTypeCustomHostname ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomHostnameType = "custom_hostname"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomHostnameType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectCustomHostnameTypeCustomHostname:
		return true
	}
	return false
}

// Response for cws_deployment resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSDeployment struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                      `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSDeploymentType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                              `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectCWSDeploymentJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectCWSDeploymentJSON contains
// the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSDeployment]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectCWSDeploymentJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSDeployment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectCWSDeploymentJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSDeployment) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSDeploymentType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSDeploymentTypeCWSDeployment ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSDeploymentType = "cws_deployment"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSDeploymentType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSDeploymentTypeCWSDeployment:
		return true
	}
	return false
}

// Response for cws_policy resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicy struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                  `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicyType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                          `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicyJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicyJSON contains the
// JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicy]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicyJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicy) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicyJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicy) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicyType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicyTypeCWSPolicy ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicyType = "cws_policy"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicyType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicyTypeCWSPolicy:
		return true
	}
	return false
}

// Response for cws_policy_set resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicySet struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                     `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicySetType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                             `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicySetJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicySetJSON contains
// the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicySet]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicySetJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicySet) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicySetJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicySet) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicySetType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicySetTypeCWSPolicySet ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicySetType = "cws_policy_set"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicySetType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSPolicySetTypeCWSPolicySet:
		return true
	}
	return false
}

// Response for cws_workload resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSWorkload struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                    `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSWorkloadType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                            `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectCWSWorkloadJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectCWSWorkloadJSON contains
// the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSWorkload]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectCWSWorkloadJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSWorkload) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectCWSWorkloadJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSWorkload) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSWorkloadType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSWorkloadTypeCWSWorkload ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSWorkloadType = "cws_workload"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSWorkloadType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectCWSWorkloadTypeCWSWorkload:
		return true
	}
	return false
}

// Response for d1_database resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectD1Database struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                   `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectD1DatabaseType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                           `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectD1DatabaseJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectD1DatabaseJSON contains the
// JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectD1Database]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectD1DatabaseJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectD1Database) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectD1DatabaseJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectD1Database) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectD1DatabaseType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectD1DatabaseTypeD1Database ZoneTagGetResponseResourceTaggingTaggedResourceObjectD1DatabaseType = "d1_database"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectD1DatabaseType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectD1DatabaseTypeD1Database:
		return true
	}
	return false
}

// Response for device resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectDevice struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                               `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectDeviceType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                       `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectDeviceJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectDeviceJSON contains the
// JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectDevice]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectDeviceJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectDevice) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectDeviceJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectDevice) implementsZoneTagGetResponse() {}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectDeviceType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectDeviceTypeDevice ZoneTagGetResponseResourceTaggingTaggedResourceObjectDeviceType = "device"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectDeviceType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectDeviceTypeDevice:
		return true
	}
	return false
}

// Response for dns_record resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectDNSRecord struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                  `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectDNSRecordType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                          `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectDNSRecordJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectDNSRecordJSON contains the
// JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectDNSRecord]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectDNSRecordJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectDNSRecord) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectDNSRecordJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectDNSRecord) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectDNSRecordType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectDNSRecordTypeDNSRecord ZoneTagGetResponseResourceTaggingTaggedResourceObjectDNSRecordType = "dns_record"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectDNSRecordType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectDNSRecordTypeDNSRecord:
		return true
	}
	return false
}

// Response for durable_object_namespace resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectDurableObjectNamespace struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                               `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                       `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceJSON
// contains the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectDurableObjectNamespace]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectDurableObjectNamespace) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectDurableObjectNamespace) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceTypeDurableObjectNamespace ZoneTagGetResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceType = "durable_object_namespace"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectDurableObjectNamespaceTypeDurableObjectNamespace:
		return true
	}
	return false
}

// Response for gateway_list resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayList struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                    `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayListType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                            `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayListJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayListJSON contains
// the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayList]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayListJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayList) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayListJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayList) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayListType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayListTypeGatewayList ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayListType = "gateway_list"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayListType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayListTypeGatewayList:
		return true
	}
	return false
}

// Response for gateway_rule resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayRule struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                    `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayRuleType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                            `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayRuleJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayRuleJSON contains
// the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayRule]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayRuleJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayRule) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayRuleJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayRule) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayRuleType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayRuleTypeGatewayRule ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayRuleType = "gateway_rule"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayRuleType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectGatewayRuleTypeGatewayRule:
		return true
	}
	return false
}

// Response for healthcheck resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectHealthcheck struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                    `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectHealthcheckType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                            `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectHealthcheckJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectHealthcheckJSON contains
// the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectHealthcheck]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectHealthcheckJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectHealthcheck) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectHealthcheckJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectHealthcheck) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectHealthcheckType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectHealthcheckTypeHealthcheck ZoneTagGetResponseResourceTaggingTaggedResourceObjectHealthcheckType = "healthcheck"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectHealthcheckType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectHealthcheckTypeHealthcheck:
		return true
	}
	return false
}

// Response for image resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectImage struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                              `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectImageType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                      `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectImageJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectImageJSON contains the JSON
// metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectImage]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectImageJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectImage) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectImageJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectImage) implementsZoneTagGetResponse() {}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectImageType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectImageTypeImage ZoneTagGetResponseResourceTaggingTaggedResourceObjectImageType = "image"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectImageType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectImageTypeImage:
		return true
	}
	return false
}

// Response for infrastructure_target resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectInfrastructureTarget struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                             `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectInfrastructureTargetType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                     `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectInfrastructureTargetJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectInfrastructureTargetJSON
// contains the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectInfrastructureTarget]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectInfrastructureTargetJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectInfrastructureTarget) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectInfrastructureTargetJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectInfrastructureTarget) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectInfrastructureTargetType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectInfrastructureTargetTypeInfrastructureTarget ZoneTagGetResponseResourceTaggingTaggedResourceObjectInfrastructureTargetType = "infrastructure_target"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectInfrastructureTargetType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectInfrastructureTargetTypeInfrastructureTarget:
		return true
	}
	return false
}

// Response for kv_namespace resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectKVNamespace struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                    `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectKVNamespaceType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                            `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectKVNamespaceJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectKVNamespaceJSON contains
// the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectKVNamespace]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectKVNamespaceJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectKVNamespace) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectKVNamespaceJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectKVNamespace) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectKVNamespaceType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectKVNamespaceTypeKVNamespace ZoneTagGetResponseResourceTaggingTaggedResourceObjectKVNamespaceType = "kv_namespace"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectKVNamespaceType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectKVNamespaceTypeKVNamespace:
		return true
	}
	return false
}

// Response for load_balancer resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancer struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                     `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                             `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerJSON contains
// the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancer]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancer) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancer) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerTypeLoadBalancer ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerType = "load_balancer"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerTypeLoadBalancer:
		return true
	}
	return false
}

// Response for load_balancer_monitor resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitor struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                            `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                    `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorJSON
// contains the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitor]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitor) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitor) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorTypeLoadBalancerMonitor ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorType = "load_balancer_monitor"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerMonitorTypeLoadBalancerMonitor:
		return true
	}
	return false
}

// Response for load_balancer_pool resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerPool struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                         `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                 `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolJSON
// contains the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerPool]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerPool) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerPool) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolTypeLoadBalancerPool ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolType = "load_balancer_pool"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectLoadBalancerPoolTypeLoadBalancerPool:
		return true
	}
	return false
}

// Response for managed_client_certificate resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectManagedClientCertificate struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                                 `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectManagedClientCertificateType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                         `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectManagedClientCertificateJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectManagedClientCertificateJSON
// contains the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectManagedClientCertificate]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectManagedClientCertificateJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectManagedClientCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectManagedClientCertificateJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectManagedClientCertificate) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectManagedClientCertificateType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectManagedClientCertificateTypeManagedClientCertificate ZoneTagGetResponseResourceTaggingTaggedResourceObjectManagedClientCertificateType = "managed_client_certificate"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectManagedClientCertificateType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectManagedClientCertificateTypeManagedClientCertificate:
		return true
	}
	return false
}

// Response for namespace_worker resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorker struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                        `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorkerType `json:"type" api:"required"`
	// Read-only routing metadata resolved from EWC using the account and immutable
	// namespace Worker ID. Returned only by tagged-resource lists requested with
	// include_navigation=true. Omitted when lookup is unavailable or the child has
	// been deleted. Never supplied on tag writes or stored as extra_data.
	Navigation ZoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorkerNavigation `json:"navigation"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorkerJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorkerJSON
// contains the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorker]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorkerJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	Navigation    apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorker) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorkerJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorker) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorkerType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorkerTypeNamespaceWorker ZoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorkerType = "namespace_worker"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorkerType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorkerTypeNamespaceWorker:
		return true
	}
	return false
}

// Read-only routing metadata resolved from EWC using the account and immutable
// namespace Worker ID. Returned only by tagged-resource lists requested with
// include_navigation=true. Omitted when lookup is unavailable or the child has
// been deleted. Never supplied on tag writes or stored as extra_data.
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorkerNavigation struct {
	NamespaceID   string                                                                             `json:"namespace_id" api:"required"`
	NamespaceName string                                                                             `json:"namespace_name" api:"required"`
	ScriptName    string                                                                             `json:"script_name" api:"required"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorkerNavigationJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorkerNavigationJSON
// contains the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorkerNavigation]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorkerNavigationJSON struct {
	NamespaceID   apijson.Field
	NamespaceName apijson.Field
	ScriptName    apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorkerNavigation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectNamespaceWorkerNavigationJSON) RawJSON() string {
	return r.raw
}

// Response for pages_project resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectPagesProject struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                     `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectPagesProjectType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                             `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectPagesProjectJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectPagesProjectJSON contains
// the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectPagesProject]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectPagesProjectJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectPagesProject) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectPagesProjectJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectPagesProject) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectPagesProjectType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectPagesProjectTypePagesProject ZoneTagGetResponseResourceTaggingTaggedResourceObjectPagesProjectType = "pages_project"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectPagesProjectType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectPagesProjectTypePagesProject:
		return true
	}
	return false
}

// Response for queue resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectQueue struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                              `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectQueueType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                      `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectQueueJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectQueueJSON contains the JSON
// metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectQueue]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectQueueJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectQueue) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectQueueJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectQueue) implementsZoneTagGetResponse() {}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectQueueType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectQueueTypeQueue ZoneTagGetResponseResourceTaggingTaggedResourceObjectQueueType = "queue"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectQueueType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectQueueTypeQueue:
		return true
	}
	return false
}

// Response for r2_bucket resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectR2Bucket struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                 `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectR2BucketType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                         `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectR2BucketJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectR2BucketJSON contains the
// JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectR2Bucket]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectR2BucketJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectR2Bucket) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectR2BucketJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectR2Bucket) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectR2BucketType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectR2BucketTypeR2Bucket ZoneTagGetResponseResourceTaggingTaggedResourceObjectR2BucketType = "r2_bucket"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectR2BucketType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectR2BucketTypeR2Bucket:
		return true
	}
	return false
}

// Response for resource_share resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectResourceShare struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                      `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectResourceShareType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                              `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectResourceShareJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectResourceShareJSON contains
// the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectResourceShare]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectResourceShareJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectResourceShare) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectResourceShareJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectResourceShare) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectResourceShareType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectResourceShareTypeResourceShare ZoneTagGetResponseResourceTaggingTaggedResourceObjectResourceShareType = "resource_share"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectResourceShareType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectResourceShareTypeResourceShare:
		return true
	}
	return false
}

// Response for stream_live_input resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamLiveInput struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                        `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamLiveInputType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                                `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectStreamLiveInputJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectStreamLiveInputJSON
// contains the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamLiveInput]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectStreamLiveInputJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamLiveInput) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectStreamLiveInputJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamLiveInput) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamLiveInputType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamLiveInputTypeStreamLiveInput ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamLiveInputType = "stream_live_input"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamLiveInputType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamLiveInputTypeStreamLiveInput:
		return true
	}
	return false
}

// Response for stream_video resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamVideo struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                    `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamVideoType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                            `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectStreamVideoJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectStreamVideoJSON contains
// the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamVideo]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectStreamVideoJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamVideo) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectStreamVideoJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamVideo) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamVideoType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamVideoTypeStreamVideo ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamVideoType = "stream_video"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamVideoType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectStreamVideoTypeStreamVideo:
		return true
	}
	return false
}

// Response for vectorize_index resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectVectorizeIndex struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                       `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectVectorizeIndexType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                               `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectVectorizeIndexJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectVectorizeIndexJSON contains
// the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectVectorizeIndex]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectVectorizeIndexJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectVectorizeIndex) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectVectorizeIndexJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectVectorizeIndex) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectVectorizeIndexType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectVectorizeIndexTypeVectorizeIndex ZoneTagGetResponseResourceTaggingTaggedResourceObjectVectorizeIndexType = "vectorize_index"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectVectorizeIndexType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectVectorizeIndexTypeVectorizeIndex:
		return true
	}
	return false
}

// Response for worker resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorker struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                               `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerType `json:"type" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                       `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerJSON contains the
// JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorker]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorker) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorker) implementsZoneTagGetResponse() {}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerTypeWorker ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerType = "worker"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerTypeWorker:
		return true
	}
	return false
}

// Response for worker_route resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerRoute struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                    `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerRouteType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                            `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerRouteJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerRouteJSON contains
// the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerRoute]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerRouteJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerRoute) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerRouteJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerRoute) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerRouteType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerRouteTypeWorkerRoute ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerRouteType = "worker_route"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerRouteType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerRouteTypeWorkerRoute:
		return true
	}
	return false
}

// Response for worker_version resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerVersion struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                      `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerVersionType `json:"type" api:"required"`
	// Worker ID is required only for worker_version resources
	WorkerID string `json:"worker_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                              `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerVersionJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerVersionJSON contains
// the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerVersion]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerVersionJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	WorkerID      apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerVersion) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerVersionJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerVersion) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerVersionType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerVersionTypeWorkerVersion ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerVersionType = "worker_version"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerVersionType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectWorkerVersionTypeWorkerVersion:
		return true
	}
	return false
}

// Response for zone resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectZone struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                             `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectZoneType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                     `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectZoneJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectZoneJSON contains the JSON
// metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectZone]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectZoneJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectZone) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectZoneJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectZone) implementsZoneTagGetResponse() {}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectZoneType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectZoneTypeZone ZoneTagGetResponseResourceTaggingTaggedResourceObjectZoneType = "zone"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectZoneType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectZoneTypeZone:
		return true
	}
	return false
}

// Response for zone_ruleset resources
type ZoneTagGetResponseResourceTaggingTaggedResourceObjectZoneRuleset struct {
	// Identifies the unique resource.
	ID string `json:"id" api:"required"`
	// ETag identifier for optimistic concurrency control. Formatted as "v1:<hash>"
	// where the hash is the base64url-encoded SHA-256 (truncated to 128 bits) of the
	// tags map canonicalized using RFC 8785 (JSON Canonicalization Scheme). Clients
	// should treat ETags as opaque strings and pass them back via the If-Match header
	// on write operations.
	Etag string `json:"etag" api:"required"`
	// Human-readable name of the resource.
	Name string `json:"name" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags map[string]string                                                    `json:"tags" api:"required"`
	Type ZoneTagGetResponseResourceTaggingTaggedResourceObjectZoneRulesetType `json:"type" api:"required"`
	// Zone ID is required only for zone-level resources
	ZoneID string `json:"zone_id" api:"required"`
	// Monotonic version of the resource's tags: the timestamp assigned when the tags
	// were last written. Returned by read endpoints, by 2PC prepare (the version that
	// will be assigned on commit, unless a concurrent write lands first, in which case
	// a newer version is assigned), and by 2PC commit (the authoritative committed
	// version). Omitted for untagged resources and delete commits: a deleted resource
	// has no current version, and deletions are ordered by event order rather than by
	// version.
	TagsUpdatedAt time.Time                                                            `json:"tags_updated_at" format:"date-time"`
	JSON          zoneTagGetResponseResourceTaggingTaggedResourceObjectZoneRulesetJSON `json:"-"`
}

// zoneTagGetResponseResourceTaggingTaggedResourceObjectZoneRulesetJSON contains
// the JSON metadata for the struct
// [ZoneTagGetResponseResourceTaggingTaggedResourceObjectZoneRuleset]
type zoneTagGetResponseResourceTaggingTaggedResourceObjectZoneRulesetJSON struct {
	ID            apijson.Field
	Etag          apijson.Field
	Name          apijson.Field
	Tags          apijson.Field
	Type          apijson.Field
	ZoneID        apijson.Field
	TagsUpdatedAt apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ZoneTagGetResponseResourceTaggingTaggedResourceObjectZoneRuleset) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseResourceTaggingTaggedResourceObjectZoneRulesetJSON) RawJSON() string {
	return r.raw
}

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectZoneRuleset) implementsZoneTagGetResponse() {
}

type ZoneTagGetResponseResourceTaggingTaggedResourceObjectZoneRulesetType string

const (
	ZoneTagGetResponseResourceTaggingTaggedResourceObjectZoneRulesetTypeZoneRuleset ZoneTagGetResponseResourceTaggingTaggedResourceObjectZoneRulesetType = "zone_ruleset"
)

func (r ZoneTagGetResponseResourceTaggingTaggedResourceObjectZoneRulesetType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseResourceTaggingTaggedResourceObjectZoneRulesetTypeZoneRuleset:
		return true
	}
	return false
}

type ZoneTagGetResponseType string

const (
	ZoneTagGetResponseTypeAccessApplication        ZoneTagGetResponseType = "access_application"
	ZoneTagGetResponseTypeAccessApplicationPolicy  ZoneTagGetResponseType = "access_application_policy"
	ZoneTagGetResponseTypeAccessGroup              ZoneTagGetResponseType = "access_group"
	ZoneTagGetResponseTypeAccessServiceToken       ZoneTagGetResponseType = "access_service_token"
	ZoneTagGetResponseTypeAccount                  ZoneTagGetResponseType = "account"
	ZoneTagGetResponseTypeAccountRuleset           ZoneTagGetResponseType = "account_ruleset"
	ZoneTagGetResponseTypeAIGateway                ZoneTagGetResponseType = "ai_gateway"
	ZoneTagGetResponseTypeAISearchInstance         ZoneTagGetResponseType = "ai_search_instance"
	ZoneTagGetResponseTypeAISearchNamespace        ZoneTagGetResponseType = "ai_search_namespace"
	ZoneTagGetResponseTypeAlertingPolicy           ZoneTagGetResponseType = "alerting_policy"
	ZoneTagGetResponseTypeAlertingWebhook          ZoneTagGetResponseType = "alerting_webhook"
	ZoneTagGetResponseTypeAPIGatewayOperation      ZoneTagGetResponseType = "api_gateway_operation"
	ZoneTagGetResponseTypeAppLibraryApplication    ZoneTagGetResponseType = "app_library_application"
	ZoneTagGetResponseTypeCloudflaredTunnel        ZoneTagGetResponseType = "cloudflared_tunnel"
	ZoneTagGetResponseTypeCustomCertificate        ZoneTagGetResponseType = "custom_certificate"
	ZoneTagGetResponseTypeCustomHostname           ZoneTagGetResponseType = "custom_hostname"
	ZoneTagGetResponseTypeCWSDeployment            ZoneTagGetResponseType = "cws_deployment"
	ZoneTagGetResponseTypeCWSPolicy                ZoneTagGetResponseType = "cws_policy"
	ZoneTagGetResponseTypeCWSPolicySet             ZoneTagGetResponseType = "cws_policy_set"
	ZoneTagGetResponseTypeCWSWorkload              ZoneTagGetResponseType = "cws_workload"
	ZoneTagGetResponseTypeD1Database               ZoneTagGetResponseType = "d1_database"
	ZoneTagGetResponseTypeDevice                   ZoneTagGetResponseType = "device"
	ZoneTagGetResponseTypeDNSRecord                ZoneTagGetResponseType = "dns_record"
	ZoneTagGetResponseTypeDurableObjectNamespace   ZoneTagGetResponseType = "durable_object_namespace"
	ZoneTagGetResponseTypeGatewayList              ZoneTagGetResponseType = "gateway_list"
	ZoneTagGetResponseTypeGatewayRule              ZoneTagGetResponseType = "gateway_rule"
	ZoneTagGetResponseTypeHealthcheck              ZoneTagGetResponseType = "healthcheck"
	ZoneTagGetResponseTypeImage                    ZoneTagGetResponseType = "image"
	ZoneTagGetResponseTypeInfrastructureTarget     ZoneTagGetResponseType = "infrastructure_target"
	ZoneTagGetResponseTypeKVNamespace              ZoneTagGetResponseType = "kv_namespace"
	ZoneTagGetResponseTypeLoadBalancer             ZoneTagGetResponseType = "load_balancer"
	ZoneTagGetResponseTypeLoadBalancerMonitor      ZoneTagGetResponseType = "load_balancer_monitor"
	ZoneTagGetResponseTypeLoadBalancerPool         ZoneTagGetResponseType = "load_balancer_pool"
	ZoneTagGetResponseTypeManagedClientCertificate ZoneTagGetResponseType = "managed_client_certificate"
	ZoneTagGetResponseTypeNamespaceWorker          ZoneTagGetResponseType = "namespace_worker"
	ZoneTagGetResponseTypePagesProject             ZoneTagGetResponseType = "pages_project"
	ZoneTagGetResponseTypeQueue                    ZoneTagGetResponseType = "queue"
	ZoneTagGetResponseTypeR2Bucket                 ZoneTagGetResponseType = "r2_bucket"
	ZoneTagGetResponseTypeResourceShare            ZoneTagGetResponseType = "resource_share"
	ZoneTagGetResponseTypeStreamLiveInput          ZoneTagGetResponseType = "stream_live_input"
	ZoneTagGetResponseTypeStreamVideo              ZoneTagGetResponseType = "stream_video"
	ZoneTagGetResponseTypeVectorizeIndex           ZoneTagGetResponseType = "vectorize_index"
	ZoneTagGetResponseTypeWorker                   ZoneTagGetResponseType = "worker"
	ZoneTagGetResponseTypeWorkerRoute              ZoneTagGetResponseType = "worker_route"
	ZoneTagGetResponseTypeWorkerVersion            ZoneTagGetResponseType = "worker_version"
	ZoneTagGetResponseTypeZone                     ZoneTagGetResponseType = "zone"
	ZoneTagGetResponseTypeZoneRuleset              ZoneTagGetResponseType = "zone_ruleset"
)

func (r ZoneTagGetResponseType) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseTypeAccessApplication, ZoneTagGetResponseTypeAccessApplicationPolicy, ZoneTagGetResponseTypeAccessGroup, ZoneTagGetResponseTypeAccessServiceToken, ZoneTagGetResponseTypeAccount, ZoneTagGetResponseTypeAccountRuleset, ZoneTagGetResponseTypeAIGateway, ZoneTagGetResponseTypeAISearchInstance, ZoneTagGetResponseTypeAISearchNamespace, ZoneTagGetResponseTypeAlertingPolicy, ZoneTagGetResponseTypeAlertingWebhook, ZoneTagGetResponseTypeAPIGatewayOperation, ZoneTagGetResponseTypeAppLibraryApplication, ZoneTagGetResponseTypeCloudflaredTunnel, ZoneTagGetResponseTypeCustomCertificate, ZoneTagGetResponseTypeCustomHostname, ZoneTagGetResponseTypeCWSDeployment, ZoneTagGetResponseTypeCWSPolicy, ZoneTagGetResponseTypeCWSPolicySet, ZoneTagGetResponseTypeCWSWorkload, ZoneTagGetResponseTypeD1Database, ZoneTagGetResponseTypeDevice, ZoneTagGetResponseTypeDNSRecord, ZoneTagGetResponseTypeDurableObjectNamespace, ZoneTagGetResponseTypeGatewayList, ZoneTagGetResponseTypeGatewayRule, ZoneTagGetResponseTypeHealthcheck, ZoneTagGetResponseTypeImage, ZoneTagGetResponseTypeInfrastructureTarget, ZoneTagGetResponseTypeKVNamespace, ZoneTagGetResponseTypeLoadBalancer, ZoneTagGetResponseTypeLoadBalancerMonitor, ZoneTagGetResponseTypeLoadBalancerPool, ZoneTagGetResponseTypeManagedClientCertificate, ZoneTagGetResponseTypeNamespaceWorker, ZoneTagGetResponseTypePagesProject, ZoneTagGetResponseTypeQueue, ZoneTagGetResponseTypeR2Bucket, ZoneTagGetResponseTypeResourceShare, ZoneTagGetResponseTypeStreamLiveInput, ZoneTagGetResponseTypeStreamVideo, ZoneTagGetResponseTypeVectorizeIndex, ZoneTagGetResponseTypeWorker, ZoneTagGetResponseTypeWorkerRoute, ZoneTagGetResponseTypeWorkerVersion, ZoneTagGetResponseTypeZone, ZoneTagGetResponseTypeZoneRuleset:
		return true
	}
	return false
}

type ZoneTagUpdateParams struct {
	// Zone ID is required only for zone-level resources
	ZoneID param.Field[string] `path:"zone_id" api:"required"`
	// Request body schema for setting tags on zone-level resources.
	Body    ZoneTagUpdateParamsBodyUnion `json:"body" api:"required"`
	IfMatch param.Field[string]          `header:"If-Match"`
}

func (r ZoneTagUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r.Body)
}

// Request body schema for setting tags on zone-level resources.
type ZoneTagUpdateParamsBody struct {
	// Identifies the unique resource.
	ResourceID param.Field[string] `json:"resource_id" api:"required"`
	// Enum for base zone-level resource types (those with no extra required fields).
	ResourceType param.Field[ZoneTagUpdateParamsBodyResourceType] `json:"resource_type" api:"required"`
	// Access application ID is required only for access_application_policy resources
	AccessApplicationID param.Field[string]      `json:"access_application_id" format:"uuid"`
	Tags                param.Field[interface{}] `json:"tags"`
}

func (r ZoneTagUpdateParamsBody) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r ZoneTagUpdateParamsBody) implementsZoneTagUpdateParamsBodyUnion() {}

// Request body schema for setting tags on zone-level resources.
//
// Satisfied by
// [resource_tagging.ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBase],
// [resource_tagging.ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelAccessApplicationPolicy],
// [ZoneTagUpdateParamsBody].
type ZoneTagUpdateParamsBodyUnion interface {
	implementsZoneTagUpdateParamsBodyUnion()
}

// Request body schema for deleting tags from zone-level resources. Zone ID comes
// from URL path.
type ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBase struct {
	// Identifies the unique resource.
	ResourceID param.Field[string] `json:"resource_id" api:"required"`
	// Enum for base zone-level resource types (those with no extra required fields).
	ResourceType param.Field[ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceType] `json:"resource_type" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags param.Field[map[string]string] `json:"tags"`
}

func (r ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBase) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBase) implementsZoneTagUpdateParamsBodyUnion() {
}

// Enum for base zone-level resource types (those with no extra required fields).
type ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceType string

const (
	ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeAPIGatewayOperation      ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceType = "api_gateway_operation"
	ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeCustomCertificate        ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceType = "custom_certificate"
	ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeCustomHostname           ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceType = "custom_hostname"
	ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeDNSRecord                ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceType = "dns_record"
	ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeHealthcheck              ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceType = "healthcheck"
	ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeLoadBalancer             ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceType = "load_balancer"
	ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeManagedClientCertificate ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceType = "managed_client_certificate"
	ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeWorkerRoute              ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceType = "worker_route"
	ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeZone                     ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceType = "zone"
	ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeZoneRuleset              ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceType = "zone_ruleset"
)

func (r ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeAPIGatewayOperation, ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeCustomCertificate, ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeCustomHostname, ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeDNSRecord, ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeHealthcheck, ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeLoadBalancer, ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeManagedClientCertificate, ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeWorkerRoute, ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeZone, ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelBaseResourceTypeZoneRuleset:
		return true
	}
	return false
}

// Request body schema for deleting tags from access_application_policy resources.
type ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelAccessApplicationPolicy struct {
	// Access application ID is required only for access_application_policy resources
	AccessApplicationID param.Field[string] `json:"access_application_id" api:"required" format:"uuid"`
	// Identifies the unique resource.
	ResourceID param.Field[string] `json:"resource_id" api:"required"`
	// Enum for access_application_policy resource type.
	ResourceType param.Field[ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelAccessApplicationPolicyResourceType] `json:"resource_type" api:"required"`
	// Contains key-value pairs of tags. Keys may contain at most 256 characters.
	// Values may contain at most 1024 characters and may be empty for key-only tags.
	Tags param.Field[map[string]string] `json:"tags"`
}

func (r ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelAccessApplicationPolicy) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelAccessApplicationPolicy) implementsZoneTagUpdateParamsBodyUnion() {
}

// Enum for access_application_policy resource type.
type ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelAccessApplicationPolicyResourceType string

const (
	ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelAccessApplicationPolicyResourceTypeAccessApplicationPolicy ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelAccessApplicationPolicyResourceType = "access_application_policy"
)

func (r ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelAccessApplicationPolicyResourceType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateParamsBodyResourceTaggingSetTagsRequestZoneLevelAccessApplicationPolicyResourceTypeAccessApplicationPolicy:
		return true
	}
	return false
}

// Enum for base zone-level resource types (those with no extra required fields).
type ZoneTagUpdateParamsBodyResourceType string

const (
	ZoneTagUpdateParamsBodyResourceTypeAPIGatewayOperation      ZoneTagUpdateParamsBodyResourceType = "api_gateway_operation"
	ZoneTagUpdateParamsBodyResourceTypeCustomCertificate        ZoneTagUpdateParamsBodyResourceType = "custom_certificate"
	ZoneTagUpdateParamsBodyResourceTypeCustomHostname           ZoneTagUpdateParamsBodyResourceType = "custom_hostname"
	ZoneTagUpdateParamsBodyResourceTypeDNSRecord                ZoneTagUpdateParamsBodyResourceType = "dns_record"
	ZoneTagUpdateParamsBodyResourceTypeHealthcheck              ZoneTagUpdateParamsBodyResourceType = "healthcheck"
	ZoneTagUpdateParamsBodyResourceTypeLoadBalancer             ZoneTagUpdateParamsBodyResourceType = "load_balancer"
	ZoneTagUpdateParamsBodyResourceTypeManagedClientCertificate ZoneTagUpdateParamsBodyResourceType = "managed_client_certificate"
	ZoneTagUpdateParamsBodyResourceTypeWorkerRoute              ZoneTagUpdateParamsBodyResourceType = "worker_route"
	ZoneTagUpdateParamsBodyResourceTypeZone                     ZoneTagUpdateParamsBodyResourceType = "zone"
	ZoneTagUpdateParamsBodyResourceTypeZoneRuleset              ZoneTagUpdateParamsBodyResourceType = "zone_ruleset"
	ZoneTagUpdateParamsBodyResourceTypeAccessApplicationPolicy  ZoneTagUpdateParamsBodyResourceType = "access_application_policy"
)

func (r ZoneTagUpdateParamsBodyResourceType) IsKnown() bool {
	switch r {
	case ZoneTagUpdateParamsBodyResourceTypeAPIGatewayOperation, ZoneTagUpdateParamsBodyResourceTypeCustomCertificate, ZoneTagUpdateParamsBodyResourceTypeCustomHostname, ZoneTagUpdateParamsBodyResourceTypeDNSRecord, ZoneTagUpdateParamsBodyResourceTypeHealthcheck, ZoneTagUpdateParamsBodyResourceTypeLoadBalancer, ZoneTagUpdateParamsBodyResourceTypeManagedClientCertificate, ZoneTagUpdateParamsBodyResourceTypeWorkerRoute, ZoneTagUpdateParamsBodyResourceTypeZone, ZoneTagUpdateParamsBodyResourceTypeZoneRuleset, ZoneTagUpdateParamsBodyResourceTypeAccessApplicationPolicy:
		return true
	}
	return false
}

type ZoneTagUpdateResponseEnvelope struct {
	Errors   []ZoneTagUpdateResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []ZoneTagUpdateResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success ZoneTagUpdateResponseEnvelopeSuccess `json:"success" api:"required"`
	// Response for access_application resources
	Result ZoneTagUpdateResponse             `json:"result"`
	JSON   zoneTagUpdateResponseEnvelopeJSON `json:"-"`
}

// zoneTagUpdateResponseEnvelopeJSON contains the JSON metadata for the struct
// [ZoneTagUpdateResponseEnvelope]
type zoneTagUpdateResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type ZoneTagUpdateResponseEnvelopeErrors struct {
	Code             int64                                     `json:"code" api:"required"`
	Message          string                                    `json:"message" api:"required"`
	DocumentationURL string                                    `json:"documentation_url"`
	Source           ZoneTagUpdateResponseEnvelopeErrorsSource `json:"source"`
	JSON             zoneTagUpdateResponseEnvelopeErrorsJSON   `json:"-"`
}

// zoneTagUpdateResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [ZoneTagUpdateResponseEnvelopeErrors]
type zoneTagUpdateResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type ZoneTagUpdateResponseEnvelopeErrorsSource struct {
	Pointer string                                        `json:"pointer"`
	JSON    zoneTagUpdateResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// zoneTagUpdateResponseEnvelopeErrorsSourceJSON contains the JSON metadata for the
// struct [ZoneTagUpdateResponseEnvelopeErrorsSource]
type zoneTagUpdateResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type ZoneTagUpdateResponseEnvelopeMessages struct {
	Code             int64                                       `json:"code" api:"required"`
	Message          string                                      `json:"message" api:"required"`
	DocumentationURL string                                      `json:"documentation_url"`
	Source           ZoneTagUpdateResponseEnvelopeMessagesSource `json:"source"`
	JSON             zoneTagUpdateResponseEnvelopeMessagesJSON   `json:"-"`
}

// zoneTagUpdateResponseEnvelopeMessagesJSON contains the JSON metadata for the
// struct [ZoneTagUpdateResponseEnvelopeMessages]
type zoneTagUpdateResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type ZoneTagUpdateResponseEnvelopeMessagesSource struct {
	Pointer string                                          `json:"pointer"`
	JSON    zoneTagUpdateResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// zoneTagUpdateResponseEnvelopeMessagesSourceJSON contains the JSON metadata for
// the struct [ZoneTagUpdateResponseEnvelopeMessagesSource]
type zoneTagUpdateResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZoneTagUpdateResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagUpdateResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type ZoneTagUpdateResponseEnvelopeSuccess bool

const (
	ZoneTagUpdateResponseEnvelopeSuccessTrue ZoneTagUpdateResponseEnvelopeSuccess = true
)

func (r ZoneTagUpdateResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case ZoneTagUpdateResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type ZoneTagDeleteParams struct {
	// Zone ID is required only for zone-level resources
	ZoneID param.Field[string] `path:"zone_id" api:"required"`
	// The ID of the resource to remove tags from.
	ResourceID param.Field[string] `query:"resource_id" api:"required"`
	// The type of the resource.
	ResourceType param.Field[ZoneTagDeleteParamsResourceType] `query:"resource_type" api:"required"`
	// Access application ID identifier. Required for access_application_policy
	// resources.
	AccessApplicationID param.Field[string] `query:"access_application_id" format:"uuid"`
	IfMatch             param.Field[string] `header:"If-Match"`
}

// URLQuery serializes [ZoneTagDeleteParams]'s query parameters as `url.Values`.
func (r ZoneTagDeleteParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// The type of the resource.
type ZoneTagDeleteParamsResourceType string

const (
	ZoneTagDeleteParamsResourceTypeAccessApplicationPolicy  ZoneTagDeleteParamsResourceType = "access_application_policy"
	ZoneTagDeleteParamsResourceTypeAPIGatewayOperation      ZoneTagDeleteParamsResourceType = "api_gateway_operation"
	ZoneTagDeleteParamsResourceTypeCustomCertificate        ZoneTagDeleteParamsResourceType = "custom_certificate"
	ZoneTagDeleteParamsResourceTypeCustomHostname           ZoneTagDeleteParamsResourceType = "custom_hostname"
	ZoneTagDeleteParamsResourceTypeDNSRecord                ZoneTagDeleteParamsResourceType = "dns_record"
	ZoneTagDeleteParamsResourceTypeHealthcheck              ZoneTagDeleteParamsResourceType = "healthcheck"
	ZoneTagDeleteParamsResourceTypeLoadBalancer             ZoneTagDeleteParamsResourceType = "load_balancer"
	ZoneTagDeleteParamsResourceTypeManagedClientCertificate ZoneTagDeleteParamsResourceType = "managed_client_certificate"
	ZoneTagDeleteParamsResourceTypeWorkerRoute              ZoneTagDeleteParamsResourceType = "worker_route"
	ZoneTagDeleteParamsResourceTypeZone                     ZoneTagDeleteParamsResourceType = "zone"
	ZoneTagDeleteParamsResourceTypeZoneRuleset              ZoneTagDeleteParamsResourceType = "zone_ruleset"
)

func (r ZoneTagDeleteParamsResourceType) IsKnown() bool {
	switch r {
	case ZoneTagDeleteParamsResourceTypeAccessApplicationPolicy, ZoneTagDeleteParamsResourceTypeAPIGatewayOperation, ZoneTagDeleteParamsResourceTypeCustomCertificate, ZoneTagDeleteParamsResourceTypeCustomHostname, ZoneTagDeleteParamsResourceTypeDNSRecord, ZoneTagDeleteParamsResourceTypeHealthcheck, ZoneTagDeleteParamsResourceTypeLoadBalancer, ZoneTagDeleteParamsResourceTypeManagedClientCertificate, ZoneTagDeleteParamsResourceTypeWorkerRoute, ZoneTagDeleteParamsResourceTypeZone, ZoneTagDeleteParamsResourceTypeZoneRuleset:
		return true
	}
	return false
}

type ZoneTagGetParams struct {
	// Zone ID is required only for zone-level resources
	ZoneID param.Field[string] `path:"zone_id" api:"required"`
	// The ID of the resource to retrieve tags for.
	ResourceID param.Field[string] `query:"resource_id" api:"required"`
	// The type of the resource.
	ResourceType param.Field[ZoneTagGetParamsResourceType] `query:"resource_type" api:"required"`
	// Access application ID identifier. Required for access_application_policy
	// resources.
	AccessApplicationID param.Field[string] `query:"access_application_id" format:"uuid"`
}

// URLQuery serializes [ZoneTagGetParams]'s query parameters as `url.Values`.
func (r ZoneTagGetParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// The type of the resource.
type ZoneTagGetParamsResourceType string

const (
	ZoneTagGetParamsResourceTypeAccessApplicationPolicy  ZoneTagGetParamsResourceType = "access_application_policy"
	ZoneTagGetParamsResourceTypeAPIGatewayOperation      ZoneTagGetParamsResourceType = "api_gateway_operation"
	ZoneTagGetParamsResourceTypeCustomCertificate        ZoneTagGetParamsResourceType = "custom_certificate"
	ZoneTagGetParamsResourceTypeCustomHostname           ZoneTagGetParamsResourceType = "custom_hostname"
	ZoneTagGetParamsResourceTypeDNSRecord                ZoneTagGetParamsResourceType = "dns_record"
	ZoneTagGetParamsResourceTypeHealthcheck              ZoneTagGetParamsResourceType = "healthcheck"
	ZoneTagGetParamsResourceTypeLoadBalancer             ZoneTagGetParamsResourceType = "load_balancer"
	ZoneTagGetParamsResourceTypeManagedClientCertificate ZoneTagGetParamsResourceType = "managed_client_certificate"
	ZoneTagGetParamsResourceTypeWorkerRoute              ZoneTagGetParamsResourceType = "worker_route"
	ZoneTagGetParamsResourceTypeZone                     ZoneTagGetParamsResourceType = "zone"
	ZoneTagGetParamsResourceTypeZoneRuleset              ZoneTagGetParamsResourceType = "zone_ruleset"
)

func (r ZoneTagGetParamsResourceType) IsKnown() bool {
	switch r {
	case ZoneTagGetParamsResourceTypeAccessApplicationPolicy, ZoneTagGetParamsResourceTypeAPIGatewayOperation, ZoneTagGetParamsResourceTypeCustomCertificate, ZoneTagGetParamsResourceTypeCustomHostname, ZoneTagGetParamsResourceTypeDNSRecord, ZoneTagGetParamsResourceTypeHealthcheck, ZoneTagGetParamsResourceTypeLoadBalancer, ZoneTagGetParamsResourceTypeManagedClientCertificate, ZoneTagGetParamsResourceTypeWorkerRoute, ZoneTagGetParamsResourceTypeZone, ZoneTagGetParamsResourceTypeZoneRuleset:
		return true
	}
	return false
}

type ZoneTagGetResponseEnvelope struct {
	Errors   []ZoneTagGetResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []ZoneTagGetResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success ZoneTagGetResponseEnvelopeSuccess `json:"success" api:"required"`
	// Response for access_application resources
	Result ZoneTagGetResponse             `json:"result"`
	JSON   zoneTagGetResponseEnvelopeJSON `json:"-"`
}

// zoneTagGetResponseEnvelopeJSON contains the JSON metadata for the struct
// [ZoneTagGetResponseEnvelope]
type zoneTagGetResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZoneTagGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type ZoneTagGetResponseEnvelopeErrors struct {
	Code             int64                                  `json:"code" api:"required"`
	Message          string                                 `json:"message" api:"required"`
	DocumentationURL string                                 `json:"documentation_url"`
	Source           ZoneTagGetResponseEnvelopeErrorsSource `json:"source"`
	JSON             zoneTagGetResponseEnvelopeErrorsJSON   `json:"-"`
}

// zoneTagGetResponseEnvelopeErrorsJSON contains the JSON metadata for the struct
// [ZoneTagGetResponseEnvelopeErrors]
type zoneTagGetResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *ZoneTagGetResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type ZoneTagGetResponseEnvelopeErrorsSource struct {
	Pointer string                                     `json:"pointer"`
	JSON    zoneTagGetResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// zoneTagGetResponseEnvelopeErrorsSourceJSON contains the JSON metadata for the
// struct [ZoneTagGetResponseEnvelopeErrorsSource]
type zoneTagGetResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZoneTagGetResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type ZoneTagGetResponseEnvelopeMessages struct {
	Code             int64                                    `json:"code" api:"required"`
	Message          string                                   `json:"message" api:"required"`
	DocumentationURL string                                   `json:"documentation_url"`
	Source           ZoneTagGetResponseEnvelopeMessagesSource `json:"source"`
	JSON             zoneTagGetResponseEnvelopeMessagesJSON   `json:"-"`
}

// zoneTagGetResponseEnvelopeMessagesJSON contains the JSON metadata for the struct
// [ZoneTagGetResponseEnvelopeMessages]
type zoneTagGetResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *ZoneTagGetResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type ZoneTagGetResponseEnvelopeMessagesSource struct {
	Pointer string                                       `json:"pointer"`
	JSON    zoneTagGetResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// zoneTagGetResponseEnvelopeMessagesSourceJSON contains the JSON metadata for the
// struct [ZoneTagGetResponseEnvelopeMessagesSource]
type zoneTagGetResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ZoneTagGetResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r zoneTagGetResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type ZoneTagGetResponseEnvelopeSuccess bool

const (
	ZoneTagGetResponseEnvelopeSuccessTrue ZoneTagGetResponseEnvelopeSuccess = true
)

func (r ZoneTagGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case ZoneTagGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
