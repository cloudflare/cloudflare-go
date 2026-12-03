// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package workers_for_platforms

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"reflect"
	"slices"

	"github.com/cloudflare/cloudflare-go/v7/internal/apiform"
	"github.com/cloudflare/cloudflare-go/v7/internal/apijson"
	"github.com/cloudflare/cloudflare-go/v7/internal/param"
	"github.com/cloudflare/cloudflare-go/v7/internal/requestconfig"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/cloudflare/cloudflare-go/v7/workers"
	"github.com/tidwall/gjson"
)

// DispatchNamespaceScriptSettingService contains methods and other services that
// help with interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewDispatchNamespaceScriptSettingService] method instead.
type DispatchNamespaceScriptSettingService struct {
	Options []option.RequestOption
}

// NewDispatchNamespaceScriptSettingService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewDispatchNamespaceScriptSettingService(opts ...option.RequestOption) (r *DispatchNamespaceScriptSettingService) {
	r = &DispatchNamespaceScriptSettingService{}
	r.Options = opts
	return
}

// Patch metadata for a script uploaded to a Workers for Platforms dispatch
// namespace, such as bindings.
func (r *DispatchNamespaceScriptSettingService) Edit(ctx context.Context, dispatchNamespace string, scriptName string, params DispatchNamespaceScriptSettingEditParams, opts ...option.RequestOption) (res *DispatchNamespaceScriptSettingEditResponse, err error) {
	var env DispatchNamespaceScriptSettingEditResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if dispatchNamespace == "" {
		err = errors.New("missing required dispatch_namespace parameter")
		return nil, err
	}
	if scriptName == "" {
		err = errors.New("missing required script_name parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/workers/dispatch/namespaces/%s/scripts/%s/settings", params.AccountID, dispatchNamespace, scriptName)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Get settings for a script uploaded to a Workers for Platforms dispatch
// namespace.
func (r *DispatchNamespaceScriptSettingService) Get(ctx context.Context, dispatchNamespace string, scriptName string, query DispatchNamespaceScriptSettingGetParams, opts ...option.RequestOption) (res *DispatchNamespaceScriptSettingGetResponse, err error) {
	var env DispatchNamespaceScriptSettingGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if dispatchNamespace == "" {
		err = errors.New("missing required dispatch_namespace parameter")
		return nil, err
	}
	if scriptName == "" {
		err = errors.New("missing required script_name parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/workers/dispatch/namespaces/%s/scripts/%s/settings", query.AccountID, dispatchNamespace, scriptName)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Script and version settings for Workers for Platforms namespace scripts. Same as
// script-and-version-settings-item but without annotations, which are not
// supported for namespace scripts.
type DispatchNamespaceScriptSettingEditResponse struct {
	// List of bindings attached to a Worker. You can find more about bindings on our
	// docs:
	// https://developers.cloudflare.com/workers/configuration/multipart-upload-metadata/#bindings.
	Bindings []DispatchNamespaceScriptSettingEditResponseBinding `json:"bindings"`
	// Global CacheW configuration for the Worker. When caching is on, the platform
	// provisions a `cloudflare.app` zone for the Worker. A `type: worker` entry in the
	// `exports` map can override this value for a single entrypoint.
	CacheOptions DispatchNamespaceScriptSettingEditResponseCacheOptions `json:"cache_options"`
	// Date indicating targeted support in the Workers runtime. Backwards incompatible
	// fixes to the runtime following this date will not affect this Worker.
	CompatibilityDate string `json:"compatibility_date"`
	// Flags that enable or disable certain features in the Workers runtime. Used to
	// enable upcoming features or opt in or out of specific changes not included in a
	// `compatibility_date`.
	CompatibilityFlags []string `json:"compatibility_flags"`
	// Summary of the declarative exports reconciliation that ran on this upload.
	// Populated only when the uploaded metadata included an `exports` block. Durable
	// Object entries drive reconciliation; `type: worker` entries do not contribute to
	// this summary.
	ExportsReconciliation DispatchNamespaceScriptSettingEditResponseExportsReconciliation `json:"exports_reconciliation"`
	// Limits to apply for this Worker.
	Limits DispatchNamespaceScriptSettingEditResponseLimits `json:"limits"`
	// Whether Logpush is turned on for the Worker.
	Logpush bool `json:"logpush"`
	// Observability settings for the Worker.
	Observability DispatchNamespaceScriptSettingEditResponseObservability `json:"observability"`
	// Configuration for
	// [Smart Placement](https://developers.cloudflare.com/workers/configuration/smart-placement).
	// Specify mode='smart' for Smart Placement, or one of region/hostname/host.
	Placement DispatchNamespaceScriptSettingEditResponsePlacement `json:"placement"`
	// Tags associated with the Worker.
	Tags []string `json:"tags" api:"nullable"`
	// List of Workers that will consume logs from the attached Worker.
	TailConsumers []workers.ConsumerScript `json:"tail_consumers" api:"nullable"`
	// Usage model for the Worker invocations.
	UsageModel DispatchNamespaceScriptSettingEditResponseUsageModel `json:"usage_model"`
	JSON       dispatchNamespaceScriptSettingEditResponseJSON       `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseJSON contains the JSON metadata for
// the struct [DispatchNamespaceScriptSettingEditResponse]
type dispatchNamespaceScriptSettingEditResponseJSON struct {
	Bindings              apijson.Field
	CacheOptions          apijson.Field
	CompatibilityDate     apijson.Field
	CompatibilityFlags    apijson.Field
	ExportsReconciliation apijson.Field
	Limits                apijson.Field
	Logpush               apijson.Field
	Observability         apijson.Field
	Placement             apijson.Field
	Tags                  apijson.Field
	TailConsumers         apijson.Field
	UsageModel            apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseJSON) RawJSON() string {
	return r.raw
}

// A binding to allow the Worker to communicate with resources.
type DispatchNamespaceScriptSettingEditResponseBinding struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsType `json:"type" api:"required"`
	// Identifier of the D1 database to bind to.
	//
	// Deprecated: This property has been renamed to `database_id`.
	ID string `json:"id"`
	// This field can have the runtime type of [interface{}].
	Algorithm interface{} `json:"algorithm"`
	// This field can have the runtime type of [[]string].
	AllowedDestinationAddresses interface{} `json:"allowed_destination_addresses"`
	// This field can have the runtime type of [[]string].
	AllowedSenderAddresses interface{} `json:"allowed_sender_addresses"`
	// ID of the Flagship app to bind to for feature flag evaluation.
	AppID string `json:"app_id"`
	// R2 bucket to bind to.
	BucketName string `json:"bucket_name"`
	// Identifier of the certificate to bind to.
	CertificateID string `json:"certificate_id"`
	// The exported class name of the Durable Object.
	ClassName string `json:"class_name"`
	// Identifier of the D1 database to bind to.
	DatabaseID string `json:"database_id"`
	// The name of the dataset to bind to.
	Dataset string `json:"dataset"`
	// Destination address for the email.
	DestinationAddress string `json:"destination_address" format:"email"`
	// The dispatch namespace the Durable Object script belongs to.
	DispatchNamespace string `json:"dispatch_namespace"`
	// Entrypoint to invoke on the target Worker.
	Entrypoint string `json:"entrypoint"`
	// The environment of the script_name to bind to.
	Environment string `json:"environment"`
	// Data format of the key.
	// [Learn more](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/importKey#format).
	Format DispatchNamespaceScriptSettingEditResponseBindingsFormat `json:"format"`
	// Enables Gateway identity for the binding. Requires network_id to be
	// "cf1:network" and cannot be combined with tunnel_id or an explicit
	// "cf1:vnet:<UUID>" network_id.
	Identity DispatchNamespaceScriptSettingEditResponseBindingsIdentity `json:"identity"`
	// Name of the Vectorize index to bind to.
	IndexName string `json:"index_name"`
	// The user-chosen instance name. Must exist at deploy time. The worker can search,
	// chat, update, and manage items/jobs on this instance.
	InstanceName string `json:"instance_name"`
	// This field can have the runtime type of [interface{}].
	Json interface{} `json:"json"`
	// The
	// [jurisdiction](https://developers.cloudflare.com/r2/reference/data-location/#jurisdictional-restrictions)
	// of the R2 bucket.
	Jurisdiction DispatchNamespaceScriptSettingEditResponseBindingsJurisdiction `json:"jurisdiction"`
	// This field can have the runtime type of [interface{}].
	KeyJwk interface{} `json:"key_jwk"`
	// The namespace the instance belongs to. Defaults to "default" if omitted.
	// Customers who don't use namespaces can simply omit this field.
	Namespace string `json:"namespace"`
	// Namespace identifier tag.
	NamespaceID string `json:"namespace_id"`
	// Identifier of the network to bind to. Use "cf1:network" to select the account's
	// default virtual network at runtime, or "cf1:vnet:<UUID>" to select an explicit
	// virtual network in the Worker's account. Mutually exclusive with tunnel_id.
	NetworkID string `json:"network_id"`
	// The old name of the inherited binding. If set, the binding will be renamed from
	// `old_name` to `name` in the new version. If not set, the binding will keep the
	// same name between versions.
	OldName string `json:"old_name"`
	// This field can have the runtime type of
	// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutbound].
	Outbound interface{} `json:"outbound"`
	// The name of the file containing the data content. Only accepted for
	// `service worker syntax` Workers.
	Part string `json:"part"`
	// Name of the Pipeline to bind to.
	Pipeline string `json:"pipeline"`
	// Name of the Queue to bind to.
	QueueName string `json:"queue_name"`
	// The script where the Durable Object is defined, if it is external to this
	// Worker.
	ScriptName string `json:"script_name"`
	// Name of the secret in the store.
	SecretName string `json:"secret_name"`
	// Name of Worker to bind to.
	Service string `json:"service"`
	// Identifier of the VPC service to bind to.
	ServiceID string `json:"service_id"`
	// This field can have the runtime type of
	// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimitSimple].
	Simple interface{} `json:"simple"`
	// ID of the store containing the secret.
	StoreID string `json:"store_id"`
	// ID of a K2 stream owned by the account deploying the Worker.
	Stream string `json:"stream"`
	// The text value to use.
	Text string `json:"text"`
	// UUID of the Cloudflare Tunnel to bind to. Mutually exclusive with network_id.
	TunnelID string `json:"tunnel_id"`
	// This field can have the runtime type of
	// [[]DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsage].
	Usages interface{} `json:"usages"`
	// Identifier for the version to inherit the binding from. This can be a version
	// ID, or the literal "latest" to inherit from the most recently uploaded version,
	// which may not be the deployed version. Defaults to "latest". Only the Workers
	// API version endpoints under
	// `/accounts/{account_id}/workers/workers/{worker_id}/versions` accept a version
	// ID. Other endpoints, including script upload and script version upload, accept
	// only "latest" and reject a version ID with error 10057.
	VersionID string `json:"version_id"`
	// Name of the Workflow to bind to.
	WorkflowName string                                                `json:"workflow_name"`
	JSON         dispatchNamespaceScriptSettingEditResponseBindingJSON `json:"-"`
	union        DispatchNamespaceScriptSettingEditResponseBindingsUnion
}

// dispatchNamespaceScriptSettingEditResponseBindingJSON contains the JSON metadata
// for the struct [DispatchNamespaceScriptSettingEditResponseBinding]
type dispatchNamespaceScriptSettingEditResponseBindingJSON struct {
	Name                        apijson.Field
	Type                        apijson.Field
	ID                          apijson.Field
	Algorithm                   apijson.Field
	AllowedDestinationAddresses apijson.Field
	AllowedSenderAddresses      apijson.Field
	AppID                       apijson.Field
	BucketName                  apijson.Field
	CertificateID               apijson.Field
	ClassName                   apijson.Field
	DatabaseID                  apijson.Field
	Dataset                     apijson.Field
	DestinationAddress          apijson.Field
	DispatchNamespace           apijson.Field
	Entrypoint                  apijson.Field
	Environment                 apijson.Field
	Format                      apijson.Field
	Identity                    apijson.Field
	IndexName                   apijson.Field
	InstanceName                apijson.Field
	Json                        apijson.Field
	Jurisdiction                apijson.Field
	KeyJwk                      apijson.Field
	Namespace                   apijson.Field
	NamespaceID                 apijson.Field
	NetworkID                   apijson.Field
	OldName                     apijson.Field
	Outbound                    apijson.Field
	Part                        apijson.Field
	Pipeline                    apijson.Field
	QueueName                   apijson.Field
	ScriptName                  apijson.Field
	SecretName                  apijson.Field
	Service                     apijson.Field
	ServiceID                   apijson.Field
	Simple                      apijson.Field
	StoreID                     apijson.Field
	Stream                      apijson.Field
	Text                        apijson.Field
	TunnelID                    apijson.Field
	Usages                      apijson.Field
	VersionID                   apijson.Field
	WorkflowName                apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r dispatchNamespaceScriptSettingEditResponseBindingJSON) RawJSON() string {
	return r.raw
}

func (r *DispatchNamespaceScriptSettingEditResponseBinding) UnmarshalJSON(data []byte) (err error) {
	*r = DispatchNamespaceScriptSettingEditResponseBinding{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [DispatchNamespaceScriptSettingEditResponseBindingsUnion]
// interface which you can cast to the specific types for more type safety.
//
// Possible runtime types of the union are
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAI],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearch],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchNamespace],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMessaging],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAnalyticsEngine],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindArtifacts],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAssets],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindBrowser],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindD1],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDataBlob],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespace],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDurableObjectNamespace],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindHyperdrive],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindInherit],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindImages],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindJson],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindKVNamespace],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMedia],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMTLSCertificate],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPlainText],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPipelines],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindK2],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindQueue],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimit],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2Bucket],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretText],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSendEmail],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindService],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindTextBlob],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVectorize],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVersionMetadata],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretsStoreSecret],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindFlagship],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKey],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkflow],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWasmModule],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCService],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetwork],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkerLoader].
func (r DispatchNamespaceScriptSettingEditResponseBinding) AsUnion() DispatchNamespaceScriptSettingEditResponseBindingsUnion {
	return r.union
}

// A binding to allow the Worker to communicate with resources.
//
// Union satisfied by
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAI],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearch],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchNamespace],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMessaging],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAnalyticsEngine],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindArtifacts],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAssets],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindBrowser],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindD1],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDataBlob],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespace],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDurableObjectNamespace],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindHyperdrive],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindInherit],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindImages],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindJson],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindKVNamespace],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMedia],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMTLSCertificate],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPlainText],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPipelines],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindK2],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindQueue],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimit],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2Bucket],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretText],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSendEmail],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindService],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindTextBlob],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVectorize],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVersionMetadata],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretsStoreSecret],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindFlagship],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKey],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkflow],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWasmModule],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCService],
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetwork]
// or
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkerLoader].
type DispatchNamespaceScriptSettingEditResponseBindingsUnion interface {
	implementsDispatchNamespaceScriptSettingEditResponseBinding()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*DispatchNamespaceScriptSettingEditResponseBindingsUnion)(nil)).Elem(),
		"type",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAI{}),
			DiscriminatorValue: "ai",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearch{}),
			DiscriminatorValue: "ai_search",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchNamespace{}),
			DiscriminatorValue: "ai_search_namespace",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMessaging{}),
			DiscriminatorValue: "messaging",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAnalyticsEngine{}),
			DiscriminatorValue: "analytics_engine",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindArtifacts{}),
			DiscriminatorValue: "artifacts",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAssets{}),
			DiscriminatorValue: "assets",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindBrowser{}),
			DiscriminatorValue: "browser",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindD1{}),
			DiscriminatorValue: "d1",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDataBlob{}),
			DiscriminatorValue: "data_blob",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespace{}),
			DiscriminatorValue: "dispatch_namespace",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDurableObjectNamespace{}),
			DiscriminatorValue: "durable_object_namespace",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindHyperdrive{}),
			DiscriminatorValue: "hyperdrive",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindInherit{}),
			DiscriminatorValue: "inherit",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindImages{}),
			DiscriminatorValue: "images",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindJson{}),
			DiscriminatorValue: "json",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindKVNamespace{}),
			DiscriminatorValue: "kv_namespace",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMedia{}),
			DiscriminatorValue: "media",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMTLSCertificate{}),
			DiscriminatorValue: "mtls_certificate",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPlainText{}),
			DiscriminatorValue: "plain_text",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPipelines{}),
			DiscriminatorValue: "pipelines",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindK2{}),
			DiscriminatorValue: "k2",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindQueue{}),
			DiscriminatorValue: "queue",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimit{}),
			DiscriminatorValue: "ratelimit",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2Bucket{}),
			DiscriminatorValue: "r2_bucket",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretText{}),
			DiscriminatorValue: "secret_text",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSendEmail{}),
			DiscriminatorValue: "send_email",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindService{}),
			DiscriminatorValue: "service",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindTextBlob{}),
			DiscriminatorValue: "text_blob",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVectorize{}),
			DiscriminatorValue: "vectorize",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVersionMetadata{}),
			DiscriminatorValue: "version_metadata",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretsStoreSecret{}),
			DiscriminatorValue: "secrets_store_secret",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindFlagship{}),
			DiscriminatorValue: "flagship",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKey{}),
			DiscriminatorValue: "secret_key",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkflow{}),
			DiscriminatorValue: "workflow",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWasmModule{}),
			DiscriminatorValue: "wasm_module",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCService{}),
			DiscriminatorValue: "vpc_service",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetwork{}),
			DiscriminatorValue: "vpc_network",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkerLoader{}),
			DiscriminatorValue: "worker_loader",
		},
	)
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAI struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAIType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAIJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAIJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAI]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAIJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAI) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAIJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAI) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAIType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAITypeAI DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAIType = "ai"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAIType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAITypeAI:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearch struct {
	// The user-chosen instance name. Must exist at deploy time. The worker can search,
	// chat, update, and manage items/jobs on this instance.
	InstanceName string `json:"instance_name" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchType `json:"type" api:"required"`
	// The namespace the instance belongs to. Defaults to "default" if omitted.
	// Customers who don't use namespaces can simply omit this field.
	Namespace string                                                                           `json:"namespace"`
	JSON      dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearch]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchJSON struct {
	InstanceName apijson.Field
	Name         apijson.Field
	Type         apijson.Field
	Namespace    apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearch) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearch) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchTypeAISearch DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchType = "ai_search"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchTypeAISearch:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchNamespace struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The user-chosen namespace name. Must exist before deploy -- Wrangler handles
	// auto-creation on deploy failure (R2 bucket pattern). The "default" namespace is
	// auto-created by config-api for new accounts. Grants full access (CRUD + search +
	// chat) to all instances within the namespace.
	Namespace string `json:"namespace" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchNamespaceType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchNamespaceJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchNamespaceJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchNamespace]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchNamespaceJSON struct {
	Name        apijson.Field
	Namespace   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchNamespace) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchNamespaceJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchNamespace) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchNamespaceType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchNamespaceTypeAISearchNamespace DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchNamespaceType = "ai_search_namespace"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchNamespaceType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAISearchNamespaceTypeAISearchNamespace:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMessaging struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The Messaging namespace to bind to.
	Namespace string `json:"namespace" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMessagingType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMessagingJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMessagingJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMessaging]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMessagingJSON struct {
	Name        apijson.Field
	Namespace   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMessaging) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMessagingJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMessaging) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMessagingType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMessagingTypeMessaging DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMessagingType = "messaging"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMessagingType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMessagingTypeMessaging:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAnalyticsEngine struct {
	// The name of the dataset to bind to.
	Dataset string `json:"dataset" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAnalyticsEngineType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAnalyticsEngineJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAnalyticsEngineJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAnalyticsEngine]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAnalyticsEngineJSON struct {
	Dataset     apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAnalyticsEngine) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAnalyticsEngineJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAnalyticsEngine) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAnalyticsEngineType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAnalyticsEngineTypeAnalyticsEngine DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAnalyticsEngineType = "analytics_engine"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAnalyticsEngineType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAnalyticsEngineTypeAnalyticsEngine:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindArtifacts struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The Artifacts namespace exposed to the Worker in the Worker's account. Must be
	// 2-63 characters, start with an ASCII alphanumeric character, contain only ASCII
	// alphanumeric characters, dots, underscores, and hyphens, and must not end with a
	// hyphen. The namespace does not need to be created before binding it.
	Namespace string `json:"namespace" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindArtifactsType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindArtifactsJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindArtifactsJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindArtifacts]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindArtifactsJSON struct {
	Name        apijson.Field
	Namespace   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindArtifacts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindArtifactsJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindArtifacts) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindArtifactsType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindArtifactsTypeArtifacts DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindArtifactsType = "artifacts"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindArtifactsType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindArtifactsTypeArtifacts:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAssets struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAssetsType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAssetsJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAssetsJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAssets]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAssetsJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAssets) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAssetsJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAssets) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAssetsType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAssetsTypeAssets DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAssetsType = "assets"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAssetsType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindAssetsTypeAssets:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindBrowser struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindBrowserType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindBrowserJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindBrowserJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindBrowser]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindBrowserJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindBrowser) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindBrowserJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindBrowser) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindBrowserType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindBrowserTypeBrowser DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindBrowserType = "browser"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindBrowserType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindBrowserTypeBrowser:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindD1 struct {
	// Identifier of the D1 database to bind to.
	DatabaseID string `json:"database_id" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindD1Type `json:"type" api:"required"`
	// Identifier of the D1 database to bind to.
	//
	// Deprecated: This property has been renamed to `database_id`.
	ID   string                                                                     `json:"id"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindD1JSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindD1JSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindD1]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindD1JSON struct {
	DatabaseID  apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	ID          apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindD1) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindD1JSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindD1) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindD1Type string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindD1TypeD1 DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindD1Type = "d1"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindD1Type) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindD1TypeD1:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDataBlob struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The name of the file containing the data content. Only accepted for
	// `service worker syntax` Workers.
	Part string `json:"part" api:"required"`
	// The kind of resource that the binding provides.
	//
	// Deprecated: deprecated
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDataBlobType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDataBlobJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDataBlobJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDataBlob]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDataBlobJSON struct {
	Name        apijson.Field
	Part        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDataBlob) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDataBlobJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDataBlob) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDataBlobType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDataBlobTypeDataBlob DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDataBlobType = "data_blob"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDataBlobType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDataBlobTypeDataBlob:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespace struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The name of the dispatch namespace.
	Namespace string `json:"namespace" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceType `json:"type" api:"required"`
	// Outbound worker.
	Outbound DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutbound `json:"outbound"`
	JSON     dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceJSON     `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespace]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceJSON struct {
	Name        apijson.Field
	Namespace   apijson.Field
	Type        apijson.Field
	Outbound    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespace) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespace) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceTypeDispatchNamespace DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceType = "dispatch_namespace"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceTypeDispatchNamespace:
		return true
	}
	return false
}

// Outbound worker.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutbound struct {
	// Pass information from the Dispatch Worker to the Outbound Worker through the
	// parameters.
	Params []DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundParam `json:"params"`
	// Outbound worker.
	Worker DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundWorker `json:"worker"`
	JSON   dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundJSON   `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutbound]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundJSON struct {
	Params      apijson.Field
	Worker      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutbound) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundJSON) RawJSON() string {
	return r.raw
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundParam struct {
	// Name of the parameter.
	Name string                                                                                                 `json:"name" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundParamJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundParamJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundParam]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundParamJSON struct {
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundParam) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundParamJSON) RawJSON() string {
	return r.raw
}

// Outbound worker.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundWorker struct {
	// Entrypoint to invoke on the outbound worker.
	Entrypoint string `json:"entrypoint"`
	// Environment of the outbound worker.
	Environment string `json:"environment"`
	// Name of the outbound worker.
	Service string                                                                                                  `json:"service"`
	JSON    dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundWorkerJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundWorkerJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundWorker]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundWorkerJSON struct {
	Entrypoint  apijson.Field
	Environment apijson.Field
	Service     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundWorker) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDispatchNamespaceOutboundWorkerJSON) RawJSON() string {
	return r.raw
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDurableObjectNamespace struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDurableObjectNamespaceType `json:"type" api:"required"`
	// The exported class name of the Durable Object.
	ClassName string `json:"class_name"`
	// The dispatch namespace the Durable Object script belongs to.
	DispatchNamespace string `json:"dispatch_namespace"`
	// The environment of the script_name to bind to.
	Environment string `json:"environment"`
	// Namespace identifier tag.
	NamespaceID string `json:"namespace_id"`
	// The script where the Durable Object is defined, if it is external to this
	// Worker.
	ScriptName string                                                                                         `json:"script_name"`
	JSON       dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDurableObjectNamespaceJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDurableObjectNamespaceJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDurableObjectNamespace]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDurableObjectNamespaceJSON struct {
	Name              apijson.Field
	Type              apijson.Field
	ClassName         apijson.Field
	DispatchNamespace apijson.Field
	Environment       apijson.Field
	NamespaceID       apijson.Field
	ScriptName        apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDurableObjectNamespace) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDurableObjectNamespaceJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDurableObjectNamespace) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDurableObjectNamespaceType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDurableObjectNamespaceTypeDurableObjectNamespace DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDurableObjectNamespaceType = "durable_object_namespace"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDurableObjectNamespaceType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindDurableObjectNamespaceTypeDurableObjectNamespace:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindHyperdrive struct {
	// Identifier of the Hyperdrive connection to bind to.
	ID string `json:"id" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindHyperdriveType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindHyperdriveJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindHyperdriveJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindHyperdrive]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindHyperdriveJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindHyperdrive) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindHyperdriveJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindHyperdrive) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindHyperdriveType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindHyperdriveTypeHyperdrive DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindHyperdriveType = "hyperdrive"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindHyperdriveType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindHyperdriveTypeHyperdrive:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindInherit struct {
	// The name of the inherited binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindInheritType `json:"type" api:"required"`
	// The old name of the inherited binding. If set, the binding will be renamed from
	// `old_name` to `name` in the new version. If not set, the binding will keep the
	// same name between versions.
	OldName string `json:"old_name"`
	// Identifier for the version to inherit the binding from. This can be a version
	// ID, or the literal "latest" to inherit from the most recently uploaded version,
	// which may not be the deployed version. Defaults to "latest". Only the Workers
	// API version endpoints under
	// `/accounts/{account_id}/workers/workers/{worker_id}/versions` accept a version
	// ID. Other endpoints, including script upload and script version upload, accept
	// only "latest" and reject a version ID with error 10057.
	VersionID string                                                                          `json:"version_id"`
	JSON      dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindInheritJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindInheritJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindInherit]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindInheritJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	OldName     apijson.Field
	VersionID   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindInherit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindInheritJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindInherit) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindInheritType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindInheritTypeInherit DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindInheritType = "inherit"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindInheritType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindInheritTypeInherit:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindImages struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindImagesType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindImagesJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindImagesJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindImages]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindImagesJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindImages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindImagesJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindImages) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindImagesType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindImagesTypeImages DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindImagesType = "images"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindImagesType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindImagesTypeImages:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindJson struct {
	// JSON data to use.
	Json interface{} `json:"json" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindJsonType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindJsonJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindJsonJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindJson]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindJsonJSON struct {
	Json        apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindJson) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindJsonJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindJson) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindJsonType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindJsonTypeJson DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindJsonType = "json"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindJsonType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindJsonTypeJson:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindKVNamespace struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// Namespace identifier tag.
	NamespaceID string `json:"namespace_id" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindKVNamespaceType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindKVNamespaceJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindKVNamespaceJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindKVNamespace]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindKVNamespaceJSON struct {
	Name        apijson.Field
	NamespaceID apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindKVNamespace) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindKVNamespaceJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindKVNamespace) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindKVNamespaceType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindKVNamespaceTypeKVNamespace DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindKVNamespaceType = "kv_namespace"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindKVNamespaceType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindKVNamespaceTypeKVNamespace:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMedia struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMediaType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMediaJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMediaJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMedia]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMediaJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMedia) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMediaJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMedia) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMediaType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMediaTypeMedia DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMediaType = "media"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMediaType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMediaTypeMedia:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMTLSCertificate struct {
	// Identifier of the certificate to bind to.
	CertificateID string `json:"certificate_id" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMTLSCertificateType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMTLSCertificateJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMTLSCertificateJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMTLSCertificate]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMTLSCertificateJSON struct {
	CertificateID apijson.Field
	Name          apijson.Field
	Type          apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMTLSCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMTLSCertificateJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMTLSCertificate) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMTLSCertificateType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMTLSCertificateTypeMTLSCertificate DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMTLSCertificateType = "mtls_certificate"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMTLSCertificateType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindMTLSCertificateTypeMTLSCertificate:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPlainText struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The text value to use.
	Text string `json:"text" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPlainTextType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPlainTextJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPlainTextJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPlainText]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPlainTextJSON struct {
	Name        apijson.Field
	Text        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPlainText) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPlainTextJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPlainText) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPlainTextType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPlainTextTypePlainText DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPlainTextType = "plain_text"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPlainTextType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPlainTextTypePlainText:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPipelines struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// Name of the Pipeline to bind to.
	Pipeline string `json:"pipeline" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPipelinesType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPipelinesJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPipelinesJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPipelines]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPipelinesJSON struct {
	Name        apijson.Field
	Pipeline    apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPipelines) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPipelinesJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPipelines) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPipelinesType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPipelinesTypePipelines DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPipelinesType = "pipelines"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPipelinesType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindPipelinesTypePipelines:
		return true
	}
	return false
}

// A K2 stream binding. Available only to accounts enabled for K2.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindK2 struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// ID of a K2 stream owned by the account deploying the Worker.
	Stream string `json:"stream" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindK2Type `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindK2JSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindK2JSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindK2]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindK2JSON struct {
	Name        apijson.Field
	Stream      apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindK2) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindK2JSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindK2) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindK2Type string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindK2TypeK2 DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindK2Type = "k2"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindK2Type) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindK2TypeK2:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindQueue struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// Name of the Queue to bind to.
	QueueName string `json:"queue_name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindQueueType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindQueueJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindQueueJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindQueue]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindQueueJSON struct {
	Name        apijson.Field
	QueueName   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindQueue) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindQueueJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindQueue) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindQueueType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindQueueTypeQueue DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindQueueType = "queue"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindQueueType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindQueueTypeQueue:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimit struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// Identifier of the rate limit namespace to bind to.
	NamespaceID string `json:"namespace_id" api:"required"`
	// The rate limit configuration.
	Simple DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimitSimple `json:"simple" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimitType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimitJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimitJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimit]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimitJSON struct {
	Name        apijson.Field
	NamespaceID apijson.Field
	Simple      apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimitJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimit) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The rate limit configuration.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimitSimple struct {
	// The limit (requests per period).
	Limit float64 `json:"limit" api:"required"`
	// The period in seconds.
	Period int64 `json:"period" api:"required"`
	// Duration in seconds to apply the mitigation action after the rate limit is
	// exceeded. Valid values are 0 (disabled), 10, or multiples of 60 up to 86400.
	// Must be greater than or equal to the period when non-zero.
	MitigationTimeout int64                                                                                   `json:"mitigation_timeout"`
	JSON              dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimitSimpleJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimitSimpleJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimitSimple]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimitSimpleJSON struct {
	Limit             apijson.Field
	Period            apijson.Field
	MitigationTimeout apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimitSimple) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimitSimpleJSON) RawJSON() string {
	return r.raw
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimitType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimitTypeRatelimit DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimitType = "ratelimit"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimitType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindRatelimitTypeRatelimit:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2Bucket struct {
	// R2 bucket to bind to.
	BucketName string `json:"bucket_name" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketType `json:"type" api:"required"`
	// The
	// [jurisdiction](https://developers.cloudflare.com/r2/reference/data-location/#jurisdictional-restrictions)
	// of the R2 bucket.
	Jurisdiction DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketJurisdiction `json:"jurisdiction"`
	JSON         dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketJSON         `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2Bucket]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketJSON struct {
	BucketName   apijson.Field
	Name         apijson.Field
	Type         apijson.Field
	Jurisdiction apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2Bucket) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2Bucket) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketTypeR2Bucket DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketType = "r2_bucket"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketTypeR2Bucket:
		return true
	}
	return false
}

// The
// [jurisdiction](https://developers.cloudflare.com/r2/reference/data-location/#jurisdictional-restrictions)
// of the R2 bucket.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketJurisdiction string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketJurisdictionEu          DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketJurisdiction = "eu"
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketJurisdictionFedramp     DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketJurisdiction = "fedramp"
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketJurisdictionFedrampHigh DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketJurisdiction = "fedramp-high"
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketJurisdictionUs          DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketJurisdiction = "us"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketJurisdiction) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketJurisdictionEu, DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketJurisdictionFedramp, DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketJurisdictionFedrampHigh, DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindR2BucketJurisdictionUs:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretText struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretTextType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretTextJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretTextJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretText]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretTextJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretText) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretTextJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretText) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretTextType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretTextTypeSecretText DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretTextType = "secret_text"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretTextType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretTextTypeSecretText:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSendEmail struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSendEmailType `json:"type" api:"required"`
	// List of allowed destination addresses.
	AllowedDestinationAddresses []string `json:"allowed_destination_addresses" format:"email"`
	// List of allowed sender addresses.
	AllowedSenderAddresses []string `json:"allowed_sender_addresses" format:"email"`
	// Destination address for the email.
	DestinationAddress string                                                                            `json:"destination_address" format:"email"`
	JSON               dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSendEmailJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSendEmailJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSendEmail]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSendEmailJSON struct {
	Name                        apijson.Field
	Type                        apijson.Field
	AllowedDestinationAddresses apijson.Field
	AllowedSenderAddresses      apijson.Field
	DestinationAddress          apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSendEmail) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSendEmailJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSendEmail) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSendEmailType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSendEmailTypeSendEmail DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSendEmailType = "send_email"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSendEmailType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSendEmailTypeSendEmail:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindService struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// Name of Worker to bind to.
	Service string `json:"service" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindServiceType `json:"type" api:"required"`
	// Entrypoint to invoke on the target Worker.
	Entrypoint string `json:"entrypoint"`
	// Optional environment if the Worker utilizes one.
	Environment string                                                                          `json:"environment"`
	JSON        dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindServiceJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindServiceJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindService]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindServiceJSON struct {
	Name        apijson.Field
	Service     apijson.Field
	Type        apijson.Field
	Entrypoint  apijson.Field
	Environment apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindService) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindServiceJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindService) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindServiceType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindServiceTypeService DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindServiceType = "service"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindServiceType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindServiceTypeService:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindTextBlob struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The name of the file containing the text content. Only accepted for
	// `service worker syntax` Workers.
	Part string `json:"part" api:"required"`
	// The kind of resource that the binding provides.
	//
	// Deprecated: deprecated
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindTextBlobType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindTextBlobJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindTextBlobJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindTextBlob]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindTextBlobJSON struct {
	Name        apijson.Field
	Part        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindTextBlob) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindTextBlobJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindTextBlob) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindTextBlobType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindTextBlobTypeTextBlob DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindTextBlobType = "text_blob"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindTextBlobType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindTextBlobTypeTextBlob:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVectorize struct {
	// Name of the Vectorize index to bind to.
	IndexName string `json:"index_name" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVectorizeType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVectorizeJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVectorizeJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVectorize]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVectorizeJSON struct {
	IndexName   apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVectorize) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVectorizeJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVectorize) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVectorizeType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVectorizeTypeVectorize DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVectorizeType = "vectorize"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVectorizeType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVectorizeTypeVectorize:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVersionMetadata struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVersionMetadataType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVersionMetadataJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVersionMetadataJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVersionMetadata]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVersionMetadataJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVersionMetadata) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVersionMetadataJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVersionMetadata) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVersionMetadataType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVersionMetadataTypeVersionMetadata DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVersionMetadataType = "version_metadata"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVersionMetadataType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVersionMetadataTypeVersionMetadata:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretsStoreSecret struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// Name of the secret in the store.
	SecretName string `json:"secret_name" api:"required"`
	// ID of the store containing the secret.
	StoreID string `json:"store_id" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretsStoreSecretType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretsStoreSecretJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretsStoreSecretJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretsStoreSecret]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretsStoreSecretJSON struct {
	Name        apijson.Field
	SecretName  apijson.Field
	StoreID     apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretsStoreSecret) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretsStoreSecretJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretsStoreSecret) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretsStoreSecretType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretsStoreSecretTypeSecretsStoreSecret DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretsStoreSecretType = "secrets_store_secret"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretsStoreSecretType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretsStoreSecretTypeSecretsStoreSecret:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindFlagship struct {
	// ID of the Flagship app to bind to for feature flag evaluation.
	AppID string `json:"app_id" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindFlagshipType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindFlagshipJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindFlagshipJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindFlagship]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindFlagshipJSON struct {
	AppID       apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindFlagship) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindFlagshipJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindFlagship) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindFlagshipType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindFlagshipTypeFlagship DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindFlagshipType = "flagship"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindFlagshipType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindFlagshipTypeFlagship:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKey struct {
	// Algorithm-specific key parameters.
	// [Learn more](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/importKey#algorithm).
	Algorithm interface{} `json:"algorithm" api:"required"`
	// Data format of the key.
	// [Learn more](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/importKey#format).
	Format DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyFormat `json:"format" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyType `json:"type" api:"required"`
	// Allowed operations with the key.
	// [Learn more](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/importKey#keyUsages).
	Usages []DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsage `json:"usages" api:"required"`
	JSON   dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyJSON    `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKey]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyJSON struct {
	Algorithm   apijson.Field
	Format      apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	Usages      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKey) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKey) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// Data format of the key.
// [Learn more](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/importKey#format).
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyFormat string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyFormatRaw   DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyFormat = "raw"
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyFormatPkcs8 DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyFormat = "pkcs8"
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyFormatSpki  DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyFormat = "spki"
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyFormatJwk   DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyFormat = "jwk"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyFormat) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyFormatRaw, DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyFormatPkcs8, DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyFormatSpki, DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyFormatJwk:
		return true
	}
	return false
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyTypeSecretKey DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyType = "secret_key"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyTypeSecretKey:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsage string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsageEncrypt    DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsage = "encrypt"
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsageDecrypt    DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsage = "decrypt"
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsageSign       DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsage = "sign"
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsageVerify     DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsage = "verify"
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsageDeriveKey  DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsage = "deriveKey"
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsageDeriveBits DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsage = "deriveBits"
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsageWrapKey    DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsage = "wrapKey"
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsageUnwrapKey  DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsage = "unwrapKey"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsage) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsageEncrypt, DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsageDecrypt, DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsageSign, DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsageVerify, DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsageDeriveKey, DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsageDeriveBits, DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsageWrapKey, DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindSecretKeyUsageUnwrapKey:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkflow struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkflowType `json:"type" api:"required"`
	// Name of the Workflow to bind to.
	WorkflowName string `json:"workflow_name" api:"required"`
	// Class name of the Workflow. Should only be provided if the Workflow belongs to
	// this script.
	ClassName string `json:"class_name"`
	// Script name that contains the Workflow. If not provided, defaults to this script
	// name.
	ScriptName string                                                                           `json:"script_name"`
	JSON       dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkflowJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkflowJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkflow]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkflowJSON struct {
	Name         apijson.Field
	Type         apijson.Field
	WorkflowName apijson.Field
	ClassName    apijson.Field
	ScriptName   apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkflow) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkflowJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkflow) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkflowType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkflowTypeWorkflow DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkflowType = "workflow"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkflowType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkflowTypeWorkflow:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWasmModule struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The name of the file containing the WebAssembly module content. Only accepted
	// for `service worker syntax` Workers.
	Part string `json:"part" api:"required"`
	// The kind of resource that the binding provides.
	//
	// Deprecated: deprecated
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWasmModuleType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWasmModuleJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWasmModuleJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWasmModule]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWasmModuleJSON struct {
	Name        apijson.Field
	Part        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWasmModule) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWasmModuleJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWasmModule) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWasmModuleType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWasmModuleTypeWasmModule DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWasmModuleType = "wasm_module"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWasmModuleType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWasmModuleTypeWasmModule:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCService struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// Identifier of the VPC service to bind to.
	ServiceID string `json:"service_id" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCServiceType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCServiceJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCServiceJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCService]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCServiceJSON struct {
	Name        apijson.Field
	ServiceID   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCService) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCServiceJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCService) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCServiceType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCServiceTypeVPCService DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCServiceType = "vpc_service"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCServiceType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCServiceTypeVPCService:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetwork struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetworkType `json:"type" api:"required"`
	// Enables Gateway identity for the binding. Requires network_id to be
	// "cf1:network" and cannot be combined with tunnel_id or an explicit
	// "cf1:vnet:<UUID>" network_id.
	Identity DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetworkIdentity `json:"identity"`
	// Identifier of the network to bind to. Use "cf1:network" to select the account's
	// default virtual network at runtime, or "cf1:vnet:<UUID>" to select an explicit
	// virtual network in the Worker's account. Mutually exclusive with tunnel_id.
	NetworkID string `json:"network_id"`
	// UUID of the Cloudflare Tunnel to bind to. Mutually exclusive with network_id.
	TunnelID string                                                                             `json:"tunnel_id"`
	JSON     dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetworkJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetworkJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetwork]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetworkJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	Identity    apijson.Field
	NetworkID   apijson.Field
	TunnelID    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetwork) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetworkJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetwork) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetworkType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetworkTypeVPCNetwork DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetworkType = "vpc_network"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetworkType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetworkTypeVPCNetwork:
		return true
	}
	return false
}

// Enables Gateway identity for the binding. Requires network_id to be
// "cf1:network" and cannot be combined with tunnel_id or an explicit
// "cf1:vnet:<UUID>" network_id.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetworkIdentity string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetworkIdentityRuntimeEmailAlpha DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetworkIdentity = "runtime-email-alpha"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetworkIdentity) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindVPCNetworkIdentityRuntimeEmailAlpha:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkerLoader struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkerLoaderType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkerLoaderJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkerLoaderJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkerLoader]
type dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkerLoaderJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkerLoader) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkerLoaderJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkerLoader) implementsDispatchNamespaceScriptSettingEditResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkerLoaderType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkerLoaderTypeWorkerLoader DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkerLoaderType = "worker_loader"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkerLoaderType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsWorkersBindingKindWorkerLoaderTypeWorkerLoader:
		return true
	}
	return false
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditResponseBindingsType string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsTypeAI                     DispatchNamespaceScriptSettingEditResponseBindingsType = "ai"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeAISearch               DispatchNamespaceScriptSettingEditResponseBindingsType = "ai_search"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeAISearchNamespace      DispatchNamespaceScriptSettingEditResponseBindingsType = "ai_search_namespace"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeMessaging              DispatchNamespaceScriptSettingEditResponseBindingsType = "messaging"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeAnalyticsEngine        DispatchNamespaceScriptSettingEditResponseBindingsType = "analytics_engine"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeArtifacts              DispatchNamespaceScriptSettingEditResponseBindingsType = "artifacts"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeAssets                 DispatchNamespaceScriptSettingEditResponseBindingsType = "assets"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeBrowser                DispatchNamespaceScriptSettingEditResponseBindingsType = "browser"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeD1                     DispatchNamespaceScriptSettingEditResponseBindingsType = "d1"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeDataBlob               DispatchNamespaceScriptSettingEditResponseBindingsType = "data_blob"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeDispatchNamespace      DispatchNamespaceScriptSettingEditResponseBindingsType = "dispatch_namespace"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeDurableObjectNamespace DispatchNamespaceScriptSettingEditResponseBindingsType = "durable_object_namespace"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeHyperdrive             DispatchNamespaceScriptSettingEditResponseBindingsType = "hyperdrive"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeInherit                DispatchNamespaceScriptSettingEditResponseBindingsType = "inherit"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeImages                 DispatchNamespaceScriptSettingEditResponseBindingsType = "images"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeJson                   DispatchNamespaceScriptSettingEditResponseBindingsType = "json"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeKVNamespace            DispatchNamespaceScriptSettingEditResponseBindingsType = "kv_namespace"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeMedia                  DispatchNamespaceScriptSettingEditResponseBindingsType = "media"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeMTLSCertificate        DispatchNamespaceScriptSettingEditResponseBindingsType = "mtls_certificate"
	DispatchNamespaceScriptSettingEditResponseBindingsTypePlainText              DispatchNamespaceScriptSettingEditResponseBindingsType = "plain_text"
	DispatchNamespaceScriptSettingEditResponseBindingsTypePipelines              DispatchNamespaceScriptSettingEditResponseBindingsType = "pipelines"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeK2                     DispatchNamespaceScriptSettingEditResponseBindingsType = "k2"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeQueue                  DispatchNamespaceScriptSettingEditResponseBindingsType = "queue"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeRatelimit              DispatchNamespaceScriptSettingEditResponseBindingsType = "ratelimit"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeR2Bucket               DispatchNamespaceScriptSettingEditResponseBindingsType = "r2_bucket"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeSecretText             DispatchNamespaceScriptSettingEditResponseBindingsType = "secret_text"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeSendEmail              DispatchNamespaceScriptSettingEditResponseBindingsType = "send_email"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeService                DispatchNamespaceScriptSettingEditResponseBindingsType = "service"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeTextBlob               DispatchNamespaceScriptSettingEditResponseBindingsType = "text_blob"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeVectorize              DispatchNamespaceScriptSettingEditResponseBindingsType = "vectorize"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeVersionMetadata        DispatchNamespaceScriptSettingEditResponseBindingsType = "version_metadata"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeSecretsStoreSecret     DispatchNamespaceScriptSettingEditResponseBindingsType = "secrets_store_secret"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeFlagship               DispatchNamespaceScriptSettingEditResponseBindingsType = "flagship"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeSecretKey              DispatchNamespaceScriptSettingEditResponseBindingsType = "secret_key"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeWorkflow               DispatchNamespaceScriptSettingEditResponseBindingsType = "workflow"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeWasmModule             DispatchNamespaceScriptSettingEditResponseBindingsType = "wasm_module"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeVPCService             DispatchNamespaceScriptSettingEditResponseBindingsType = "vpc_service"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeVPCNetwork             DispatchNamespaceScriptSettingEditResponseBindingsType = "vpc_network"
	DispatchNamespaceScriptSettingEditResponseBindingsTypeWorkerLoader           DispatchNamespaceScriptSettingEditResponseBindingsType = "worker_loader"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsTypeAI, DispatchNamespaceScriptSettingEditResponseBindingsTypeAISearch, DispatchNamespaceScriptSettingEditResponseBindingsTypeAISearchNamespace, DispatchNamespaceScriptSettingEditResponseBindingsTypeMessaging, DispatchNamespaceScriptSettingEditResponseBindingsTypeAnalyticsEngine, DispatchNamespaceScriptSettingEditResponseBindingsTypeArtifacts, DispatchNamespaceScriptSettingEditResponseBindingsTypeAssets, DispatchNamespaceScriptSettingEditResponseBindingsTypeBrowser, DispatchNamespaceScriptSettingEditResponseBindingsTypeD1, DispatchNamespaceScriptSettingEditResponseBindingsTypeDataBlob, DispatchNamespaceScriptSettingEditResponseBindingsTypeDispatchNamespace, DispatchNamespaceScriptSettingEditResponseBindingsTypeDurableObjectNamespace, DispatchNamespaceScriptSettingEditResponseBindingsTypeHyperdrive, DispatchNamespaceScriptSettingEditResponseBindingsTypeInherit, DispatchNamespaceScriptSettingEditResponseBindingsTypeImages, DispatchNamespaceScriptSettingEditResponseBindingsTypeJson, DispatchNamespaceScriptSettingEditResponseBindingsTypeKVNamespace, DispatchNamespaceScriptSettingEditResponseBindingsTypeMedia, DispatchNamespaceScriptSettingEditResponseBindingsTypeMTLSCertificate, DispatchNamespaceScriptSettingEditResponseBindingsTypePlainText, DispatchNamespaceScriptSettingEditResponseBindingsTypePipelines, DispatchNamespaceScriptSettingEditResponseBindingsTypeK2, DispatchNamespaceScriptSettingEditResponseBindingsTypeQueue, DispatchNamespaceScriptSettingEditResponseBindingsTypeRatelimit, DispatchNamespaceScriptSettingEditResponseBindingsTypeR2Bucket, DispatchNamespaceScriptSettingEditResponseBindingsTypeSecretText, DispatchNamespaceScriptSettingEditResponseBindingsTypeSendEmail, DispatchNamespaceScriptSettingEditResponseBindingsTypeService, DispatchNamespaceScriptSettingEditResponseBindingsTypeTextBlob, DispatchNamespaceScriptSettingEditResponseBindingsTypeVectorize, DispatchNamespaceScriptSettingEditResponseBindingsTypeVersionMetadata, DispatchNamespaceScriptSettingEditResponseBindingsTypeSecretsStoreSecret, DispatchNamespaceScriptSettingEditResponseBindingsTypeFlagship, DispatchNamespaceScriptSettingEditResponseBindingsTypeSecretKey, DispatchNamespaceScriptSettingEditResponseBindingsTypeWorkflow, DispatchNamespaceScriptSettingEditResponseBindingsTypeWasmModule, DispatchNamespaceScriptSettingEditResponseBindingsTypeVPCService, DispatchNamespaceScriptSettingEditResponseBindingsTypeVPCNetwork, DispatchNamespaceScriptSettingEditResponseBindingsTypeWorkerLoader:
		return true
	}
	return false
}

// Data format of the key.
// [Learn more](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/importKey#format).
type DispatchNamespaceScriptSettingEditResponseBindingsFormat string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsFormatRaw   DispatchNamespaceScriptSettingEditResponseBindingsFormat = "raw"
	DispatchNamespaceScriptSettingEditResponseBindingsFormatPkcs8 DispatchNamespaceScriptSettingEditResponseBindingsFormat = "pkcs8"
	DispatchNamespaceScriptSettingEditResponseBindingsFormatSpki  DispatchNamespaceScriptSettingEditResponseBindingsFormat = "spki"
	DispatchNamespaceScriptSettingEditResponseBindingsFormatJwk   DispatchNamespaceScriptSettingEditResponseBindingsFormat = "jwk"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsFormat) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsFormatRaw, DispatchNamespaceScriptSettingEditResponseBindingsFormatPkcs8, DispatchNamespaceScriptSettingEditResponseBindingsFormatSpki, DispatchNamespaceScriptSettingEditResponseBindingsFormatJwk:
		return true
	}
	return false
}

// Enables Gateway identity for the binding. Requires network_id to be
// "cf1:network" and cannot be combined with tunnel_id or an explicit
// "cf1:vnet:<UUID>" network_id.
type DispatchNamespaceScriptSettingEditResponseBindingsIdentity string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsIdentityRuntimeEmailAlpha DispatchNamespaceScriptSettingEditResponseBindingsIdentity = "runtime-email-alpha"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsIdentity) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsIdentityRuntimeEmailAlpha:
		return true
	}
	return false
}

// The
// [jurisdiction](https://developers.cloudflare.com/r2/reference/data-location/#jurisdictional-restrictions)
// of the R2 bucket.
type DispatchNamespaceScriptSettingEditResponseBindingsJurisdiction string

const (
	DispatchNamespaceScriptSettingEditResponseBindingsJurisdictionEu          DispatchNamespaceScriptSettingEditResponseBindingsJurisdiction = "eu"
	DispatchNamespaceScriptSettingEditResponseBindingsJurisdictionFedramp     DispatchNamespaceScriptSettingEditResponseBindingsJurisdiction = "fedramp"
	DispatchNamespaceScriptSettingEditResponseBindingsJurisdictionFedrampHigh DispatchNamespaceScriptSettingEditResponseBindingsJurisdiction = "fedramp-high"
	DispatchNamespaceScriptSettingEditResponseBindingsJurisdictionUs          DispatchNamespaceScriptSettingEditResponseBindingsJurisdiction = "us"
)

func (r DispatchNamespaceScriptSettingEditResponseBindingsJurisdiction) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseBindingsJurisdictionEu, DispatchNamespaceScriptSettingEditResponseBindingsJurisdictionFedramp, DispatchNamespaceScriptSettingEditResponseBindingsJurisdictionFedrampHigh, DispatchNamespaceScriptSettingEditResponseBindingsJurisdictionUs:
		return true
	}
	return false
}

// Global CacheW configuration for the Worker. When caching is on, the platform
// provisions a `cloudflare.app` zone for the Worker. A `type: worker` entry in the
// `exports` map can override this value for a single entrypoint.
type DispatchNamespaceScriptSettingEditResponseCacheOptions struct {
	// Whether caching is enabled for this Worker.
	Enabled bool `json:"enabled" api:"required"`
	// Whether cached responses are shared across Worker version uploads. This is
	// independent of `enabled`. It can stay true while caching is off, so the
	// preference survives turning caching off and back on.
	CrossVersionCache bool                                                       `json:"cross_version_cache"`
	JSON              dispatchNamespaceScriptSettingEditResponseCacheOptionsJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseCacheOptionsJSON contains the JSON
// metadata for the struct [DispatchNamespaceScriptSettingEditResponseCacheOptions]
type dispatchNamespaceScriptSettingEditResponseCacheOptionsJSON struct {
	Enabled           apijson.Field
	CrossVersionCache apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseCacheOptions) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseCacheOptionsJSON) RawJSON() string {
	return r.raw
}

// A single entry in the `exports` map, keyed by export name (a `WorkerEntrypoint`
// class name, a Durable Object class name, or `default` for the Worker's default
// export). The `type` discriminator selects the top-level shape: `worker`
// entrypoint entries may carry `cache` configuration, while `durable-object`
// entries are further refined by the optional `state` field (default `created`).
// Tombstone states (`deleted`, `renamed`, `transferred`) express destructive
// lifecycle operations declaratively; `expecting-transfer` is the live target side
// of a transfer. The server validates the exact per-(type, state) field
// combinations; fields not listed for a variant are rejected.
type DispatchNamespaceScriptSettingEditResponseExport struct {
	// Marks this entry as a Worker entrypoint export.
	Type DispatchNamespaceScriptSettingEditResponseExportsType `json:"type" api:"required"`
	// This field can have the runtime type of
	// [DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportCache].
	Cache interface{} `json:"cache"`
	// Name of the container (declared in the upload's `metadata.containers`) that
	// backs this Durable Object. When set, the namespace is container-enabled. Valid
	// only on live entries.
	Container string `json:"container"`
	// Live export. May be omitted; defaults to `created`.
	State DispatchNamespaceScriptSettingEditResponseExportsState `json:"state"`
	// Durable Object storage backend. `sqlite` is the recommended (and only) backend
	// for new namespaces. `legacy-kv` is accepted only for a class whose namespace
	// already exists as KV-backed; the `exports` flow never provisions a new
	// `legacy-kv` namespace.
	Storage DispatchNamespaceScriptSettingEditResponseExportsStorage `json:"storage"`
	// The source script name to receive the namespace from. Must be in the same
	// account and dispatch-namespace context. Present on reads for
	// `expecting-transfer` entries.
	TransferFrom string                                               `json:"transfer_from"`
	JSON         dispatchNamespaceScriptSettingEditResponseExportJSON `json:"-"`
	union        DispatchNamespaceScriptSettingEditResponseExportsUnion
}

// dispatchNamespaceScriptSettingEditResponseExportJSON contains the JSON metadata
// for the struct [DispatchNamespaceScriptSettingEditResponseExport]
type dispatchNamespaceScriptSettingEditResponseExportJSON struct {
	Type         apijson.Field
	Cache        apijson.Field
	Container    apijson.Field
	State        apijson.Field
	Storage      apijson.Field
	TransferFrom apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r dispatchNamespaceScriptSettingEditResponseExportJSON) RawJSON() string {
	return r.raw
}

func (r *DispatchNamespaceScriptSettingEditResponseExport) UnmarshalJSON(data []byte) (err error) {
	*r = DispatchNamespaceScriptSettingEditResponseExport{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [DispatchNamespaceScriptSettingEditResponseExportsUnion]
// interface which you can cast to the specific types for more type safety.
//
// Possible runtime types of the union are
// [DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExport],
// [DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExport],
// [DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExport],
// [DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExport],
// [DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExport],
// [DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExport].
func (r DispatchNamespaceScriptSettingEditResponseExport) AsUnion() DispatchNamespaceScriptSettingEditResponseExportsUnion {
	return r.union
}

// A single entry in the `exports` map, keyed by export name (a `WorkerEntrypoint`
// class name, a Durable Object class name, or `default` for the Worker's default
// export). The `type` discriminator selects the top-level shape: `worker`
// entrypoint entries may carry `cache` configuration, while `durable-object`
// entries are further refined by the optional `state` field (default `created`).
// Tombstone states (`deleted`, `renamed`, `transferred`) express destructive
// lifecycle operations declaratively; `expecting-transfer` is the live target side
// of a transfer. The server validates the exact per-(type, state) field
// combinations; fields not listed for a variant are rejected.
//
// Union satisfied by
// [DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExport],
// [DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExport],
// [DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExport],
// [DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExport],
// [DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExport]
// or
// [DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExport].
type DispatchNamespaceScriptSettingEditResponseExportsUnion interface {
	implementsDispatchNamespaceScriptSettingEditResponseExport()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*DispatchNamespaceScriptSettingEditResponseExportsUnion)(nil)).Elem(),
		"type",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExport{}),
			DiscriminatorValue: "worker",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExport{}),
			DiscriminatorValue: "durable-object",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExport{}),
			DiscriminatorValue: "durable-object",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExport{}),
			DiscriminatorValue: "durable-object",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExport{}),
			DiscriminatorValue: "durable-object",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExport{}),
			DiscriminatorValue: "durable-object",
		},
	)
}

// A named Worker entrypoint export (`type: worker`). Worker entrypoints are always
// live (`state: created`) and carry no storage or lifecycle fields. The optional
// `cache` block overrides the Worker's global `cache_options.enabled` for this
// entrypoint.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExport struct {
	// Marks this entry as a Worker entrypoint export.
	Type DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportType `json:"type" api:"required"`
	// Cache override for this entrypoint. Overrides the Worker's global
	// `cache_options.enabled` for this entrypoint only.
	Cache DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportCache `json:"cache"`
	// Live export. May be omitted; defaults to `created`.
	State DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportState `json:"state"`
	JSON  dispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportJSON  `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExport]
type dispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportJSON struct {
	Type        apijson.Field
	Cache       apijson.Field
	State       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExport) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExport) implementsDispatchNamespaceScriptSettingEditResponseExport() {
}

// Marks this entry as a Worker entrypoint export.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportType string

const (
	DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportTypeWorker DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportType = "worker"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportTypeWorker:
		return true
	}
	return false
}

// Cache override for this entrypoint. Overrides the Worker's global
// `cache_options.enabled` for this entrypoint only.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportCache struct {
	// Whether caching is enabled for this entrypoint.
	Enabled bool                                                                          `json:"enabled" api:"required"`
	JSON    dispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportCacheJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportCacheJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportCache]
type dispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportCacheJSON struct {
	Enabled     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportCache) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportCacheJSON) RawJSON() string {
	return r.raw
}

// Live export. May be omitted; defaults to `created`.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportState string

const (
	DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportStateCreated DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportState = "created"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsWorkersWorkerExportStateCreated:
		return true
	}
	return false
}

// A live Durable Object export (`state: created`, the default). The platform
// auto-provisions the namespace on first deploy, matches it on subsequent deploys,
// and never mutates or deletes it as a side effect of a code-only change.
// `storage` is required; `renamed_to`, `transferred_to` and `transfer_from` are
// not allowed on a live entry.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExport struct {
	// Durable Object storage backend. `sqlite` is the recommended (and only) backend
	// for new namespaces. `legacy-kv` is accepted only for a class whose namespace
	// already exists as KV-backed; the `exports` flow never provisions a new
	// `legacy-kv` namespace.
	Storage DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportStorage `json:"storage" api:"required"`
	// Marks this entry as a Durable Object export.
	Type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportType `json:"type" api:"required"`
	// Name of the container (declared in the upload's `metadata.containers`) that
	// backs this Durable Object. When set, the namespace is container-enabled. Valid
	// only on live entries.
	Container string `json:"container"`
	// Live export. May be omitted; defaults to `created`.
	State DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportState `json:"state"`
	JSON  dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportJSON  `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExport]
type dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportJSON struct {
	Storage     apijson.Field
	Type        apijson.Field
	Container   apijson.Field
	State       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExport) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExport) implementsDispatchNamespaceScriptSettingEditResponseExport() {
}

// Durable Object storage backend. `sqlite` is the recommended (and only) backend
// for new namespaces. `legacy-kv` is accepted only for a class whose namespace
// already exists as KV-backed; the `exports` flow never provisions a new
// `legacy-kv` namespace.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportStorage string

const (
	DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportStorageSqlite   DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportStorage = "sqlite"
	DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportStorageLegacyKV DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportStorage = "legacy-kv"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportStorage) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportStorageSqlite, DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportStorageLegacyKV:
		return true
	}
	return false
}

// Marks this entry as a Durable Object export.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportType string

const (
	DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportTypeDurableObject DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportType = "durable-object"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportTypeDurableObject:
		return true
	}
	return false
}

// Live export. May be omitted; defaults to `created`.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportState string

const (
	DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportStateCreated DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportState = "created"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExportStateCreated:
		return true
	}
	return false
}

// A `deleted` tombstone: retires the provisioned namespace for this class and all
// of its data. The class must be absent from the uploaded code and no other Worker
// in the account may bind to the namespace, otherwise the deploy is rejected. No
// other fields are allowed. Deletion is irreversible.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExport struct {
	// Tombstone that deletes the namespace.
	State DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExportState `json:"state" api:"required"`
	// Marks this entry as a Durable Object export.
	Type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExportType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExportJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExportJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExport]
type dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExportJSON struct {
	State       apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExport) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExportJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExport) implementsDispatchNamespaceScriptSettingEditResponseExport() {
}

// Tombstone that deletes the namespace.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExportState string

const (
	DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExportStateDeleted DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExportState = "deleted"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExportState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExportStateDeleted:
		return true
	}
	return false
}

// Marks this entry as a Durable Object export.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExportType string

const (
	DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExportTypeDurableObject DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExportType = "durable-object"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExportType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectDeletedExportTypeDurableObject:
		return true
	}
	return false
}

// A `renamed` tombstone: rewrites the provisioned namespace's class name from this
// map key to `renamed_to`. The source class may stay in code during the rollout
// window (an info notice is emitted). `storage`, `transferred_to` and
// `transfer_from` are not allowed.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExport struct {
	// Tombstone that renames the namespace's class.
	State DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExportState `json:"state" api:"required"`
	// Marks this entry as a Durable Object export.
	Type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExportType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExportJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExportJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExport]
type dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExportJSON struct {
	State       apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExport) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExportJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExport) implementsDispatchNamespaceScriptSettingEditResponseExport() {
}

// Tombstone that renames the namespace's class.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExportState string

const (
	DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExportStateRenamed DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExportState = "renamed"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExportState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExportStateRenamed:
		return true
	}
	return false
}

// Marks this entry as a Durable Object export.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExportType string

const (
	DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExportTypeDurableObject DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExportType = "durable-object"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExportType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectRenamedExportTypeDurableObject:
		return true
	}
	return false
}

// A `transferred` tombstone (source side of a two-phase transfer): hands ownership
// of the provisioned namespace to another script in the same account, named by
// `transferred_to`. The target must have already deployed a matching
// `expecting-transfer` entry. The source class may stay in code during the rollout
// window (an info notice is emitted). `storage`, `renamed_to` and `transfer_from`
// are not allowed.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExport struct {
	// Tombstone that transfers the namespace to another script.
	State DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExportState `json:"state" api:"required"`
	// Marks this entry as a Durable Object export.
	Type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExportType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExportJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExportJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExport]
type dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExportJSON struct {
	State       apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExport) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExportJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExport) implementsDispatchNamespaceScriptSettingEditResponseExport() {
}

// Tombstone that transfers the namespace to another script.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExportState string

const (
	DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExportStateTransferred DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExportState = "transferred"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExportState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExportStateTransferred:
		return true
	}
	return false
}

// Marks this entry as a Durable Object export.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExportType string

const (
	DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExportTypeDurableObject DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExportType = "durable-object"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExportType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectTransferredExportTypeDurableObject:
		return true
	}
	return false
}

// The target side of a two-phase transfer (`state: expecting-transfer`). Declares
// that this script expects to receive a namespace for this class from the
// `transfer_from` script. This is a live entry, not a tombstone: bindings resolve
// through the source's namespace until the source commits with a `transferred`
// tombstone. `storage` and `transfer_from` are required; `renamed_to` and
// `transferred_to` are not allowed.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExport struct {
	// Target side of a two-phase transfer.
	State DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportState `json:"state" api:"required"`
	// Durable Object storage backend. `sqlite` is the recommended (and only) backend
	// for new namespaces. `legacy-kv` is accepted only for a class whose namespace
	// already exists as KV-backed; the `exports` flow never provisions a new
	// `legacy-kv` namespace.
	Storage DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportStorage `json:"storage" api:"required"`
	// The source script name to receive the namespace from. Must be in the same
	// account and dispatch-namespace context. Present on reads for
	// `expecting-transfer` entries.
	TransferFrom string `json:"transfer_from" api:"required"`
	// Marks this entry as a Durable Object export.
	Type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportType `json:"type" api:"required"`
	// Name of the container (declared in the upload's `metadata.containers`) that
	// backs this Durable Object once the transfer settles. Valid only on live entries.
	Container string                                                                                           `json:"container"`
	JSON      dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExport]
type dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportJSON struct {
	State        apijson.Field
	Storage      apijson.Field
	TransferFrom apijson.Field
	Type         apijson.Field
	Container    apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExport) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExport) implementsDispatchNamespaceScriptSettingEditResponseExport() {
}

// Target side of a two-phase transfer.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportState string

const (
	DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportStateExpectingTransfer DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportState = "expecting-transfer"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportStateExpectingTransfer:
		return true
	}
	return false
}

// Durable Object storage backend. `sqlite` is the recommended (and only) backend
// for new namespaces. `legacy-kv` is accepted only for a class whose namespace
// already exists as KV-backed; the `exports` flow never provisions a new
// `legacy-kv` namespace.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportStorage string

const (
	DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportStorageSqlite   DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportStorage = "sqlite"
	DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportStorageLegacyKV DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportStorage = "legacy-kv"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportStorage) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportStorageSqlite, DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportStorageLegacyKV:
		return true
	}
	return false
}

// Marks this entry as a Durable Object export.
type DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportType string

const (
	DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportTypeDurableObject DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportType = "durable-object"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsWorkersDurableObjectExpectingTransferExportTypeDurableObject:
		return true
	}
	return false
}

// Marks this entry as a Worker entrypoint export.
type DispatchNamespaceScriptSettingEditResponseExportsType string

const (
	DispatchNamespaceScriptSettingEditResponseExportsTypeWorker        DispatchNamespaceScriptSettingEditResponseExportsType = "worker"
	DispatchNamespaceScriptSettingEditResponseExportsTypeDurableObject DispatchNamespaceScriptSettingEditResponseExportsType = "durable-object"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsTypeWorker, DispatchNamespaceScriptSettingEditResponseExportsTypeDurableObject:
		return true
	}
	return false
}

// Live export. May be omitted; defaults to `created`.
type DispatchNamespaceScriptSettingEditResponseExportsState string

const (
	DispatchNamespaceScriptSettingEditResponseExportsStateCreated           DispatchNamespaceScriptSettingEditResponseExportsState = "created"
	DispatchNamespaceScriptSettingEditResponseExportsStateDeleted           DispatchNamespaceScriptSettingEditResponseExportsState = "deleted"
	DispatchNamespaceScriptSettingEditResponseExportsStateRenamed           DispatchNamespaceScriptSettingEditResponseExportsState = "renamed"
	DispatchNamespaceScriptSettingEditResponseExportsStateTransferred       DispatchNamespaceScriptSettingEditResponseExportsState = "transferred"
	DispatchNamespaceScriptSettingEditResponseExportsStateExpectingTransfer DispatchNamespaceScriptSettingEditResponseExportsState = "expecting-transfer"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsStateCreated, DispatchNamespaceScriptSettingEditResponseExportsStateDeleted, DispatchNamespaceScriptSettingEditResponseExportsStateRenamed, DispatchNamespaceScriptSettingEditResponseExportsStateTransferred, DispatchNamespaceScriptSettingEditResponseExportsStateExpectingTransfer:
		return true
	}
	return false
}

// Durable Object storage backend. `sqlite` is the recommended (and only) backend
// for new namespaces. `legacy-kv` is accepted only for a class whose namespace
// already exists as KV-backed; the `exports` flow never provisions a new
// `legacy-kv` namespace.
type DispatchNamespaceScriptSettingEditResponseExportsStorage string

const (
	DispatchNamespaceScriptSettingEditResponseExportsStorageSqlite   DispatchNamespaceScriptSettingEditResponseExportsStorage = "sqlite"
	DispatchNamespaceScriptSettingEditResponseExportsStorageLegacyKV DispatchNamespaceScriptSettingEditResponseExportsStorage = "legacy-kv"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsStorage) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsStorageSqlite, DispatchNamespaceScriptSettingEditResponseExportsStorageLegacyKV:
		return true
	}
	return false
}

// Summary of the declarative exports reconciliation that ran on this upload.
// Populated only when the uploaded metadata included an `exports` block. Durable
// Object entries drive reconciliation; `type: worker` entries do not contribute to
// this summary.
type DispatchNamespaceScriptSettingEditResponseExportsReconciliation struct {
	// Class names for which a new namespace was provisioned.
	Created []string `json:"created" api:"required"`
	// Class names whose namespace was deleted by a `deleted` tombstone.
	Deleted []string `json:"deleted" api:"required"`
	// Non-blocking info entries (stale tombstones, tombstone applied with class still
	// in code). See `exports_reconciliation_info`.
	Info []DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfo `json:"info" api:"required"`
	// Source class names whose tombstone entry is now stale and safe to delete from
	// `exports` (no remaining referencing scripts).
	RemovableEntries []string `json:"removable_entries" api:"required"`
	// Applied `renamed` tombstones.
	Renamed []DispatchNamespaceScriptSettingEditResponseExportsReconciliationRenamed `json:"renamed" api:"required"`
	// Phase-1 transfer hints recorded on the target side.
	TransferPending []DispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferPending `json:"transfer_pending" api:"required"`
	// Committed `transferred` tombstones (phase-2).
	Transferred []DispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferred `json:"transferred" api:"required"`
	// Class names whose provisioned namespace was mutated in place.
	Updated []string `json:"updated" api:"required"`
	// Non-blocking warnings. See `exports_reconciliation_warning`.
	Warnings []DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarning `json:"warnings" api:"required"`
	JSON     dispatchNamespaceScriptSettingEditResponseExportsReconciliationJSON      `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseExportsReconciliationJSON contains the
// JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseExportsReconciliation]
type dispatchNamespaceScriptSettingEditResponseExportsReconciliationJSON struct {
	Created          apijson.Field
	Deleted          apijson.Field
	Info             apijson.Field
	RemovableEntries apijson.Field
	Renamed          apijson.Field
	TransferPending  apijson.Field
	Transferred      apijson.Field
	Updated          apijson.Field
	Warnings         apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseExportsReconciliation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseExportsReconciliationJSON) RawJSON() string {
	return r.raw
}

// A non-blocking reconciliation info entry. Emitted for stale tombstones (a no-op
// on this deploy) and for tombstones applied with the source class still in code
// (the supported zero-downtime rollout pattern).
type DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfo struct {
	// The class name the info entry is about.
	Class string `json:"class" api:"required"`
	// Human-readable explanation.
	Message string `json:"message" api:"required"`
	// Stable, machine-readable tag identifying which reconciliation scenario produced
	// an error, warning, or info entry. Clients may branch on this value instead of
	// parsing `message`.
	Scenario DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario `json:"scenario" api:"required"`
	// The provisioned namespace the entry relates to, when applicable.
	NamespaceID string `json:"namespace_id" format:"uuid"`
	// Other Workers in the account that still bind to the affected class. Advisory:
	// while non-empty the tombstone is not yet safe to remove — redeploy these Workers
	// with bindings re-pointed first.
	ReferencingScripts []string                                                                `json:"referencing_scripts"`
	JSON               dispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoJSON contains
// the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfo]
type dispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoJSON struct {
	Class              apijson.Field
	Message            apijson.Field
	Scenario           apijson.Field
	NamespaceID        apijson.Field
	ReferencingScripts apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfo) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoJSON) RawJSON() string {
	return r.raw
}

// Stable, machine-readable tag identifying which reconciliation scenario produced
// an error, warning, or info entry. Clients may branch on this value instead of
// parsing `message`.
type DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario string

const (
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioCodeClassNotInExports                     DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "code_class_not_in_exports"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioProvisionedClassMissingFromConfig         DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "provisioned_class_missing_from_config"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioConfigExportNotInCode                     DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "config_export_not_in_code"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioConfigReferencesNonexistentClass          DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "config_references_nonexistent_class"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioOrphanedProvisionedNamespace              DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "orphaned_provisioned_namespace"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioStorageTypeMismatch                       DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "storage_type_mismatch"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioFreeTierRequiresSqlite                    DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "free_tier_requires_sqlite"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioInvalidExport                             DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "invalid_export"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTombstoneDeleteClassStillInCode           DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "tombstone_delete_class_still_in_code"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTombstoneDeleteBlockedByExternalBindings  DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "tombstone_delete_blocked_by_external_bindings"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTombstoneRenamedToOccupied                DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "tombstone_renamed_to_occupied"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTransferredPendingNotFound                DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "transferred_pending_not_found"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTransferredTargetMissing                  DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "transferred_target_missing"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTransferredTargetMismatch                 DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "transferred_target_mismatch"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioPhaseOneTransferSourceMissing             DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "phase_one_transfer_source_missing"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioPhaseOneTransferSourceNamespaceMissing    DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "phase_one_transfer_source_namespace_missing"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioPhaseOneTransferTargetClassProvisioned    DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "phase_one_transfer_target_class_provisioned"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioPhaseOneTransferAfterCommitMismatch       DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "phase_one_transfer_after_commit_mismatch"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioPhaseOneTransferDuplicate                 DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "phase_one_transfer_duplicate"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioPhaseOneTransferTargetInDispatchNamespace DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "phase_one_transfer_target_in_dispatch_namespace"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioPhaseOneTransferSourceInDispatchNamespace DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "phase_one_transfer_source_in_dispatch_namespace"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTransferredSourceInDispatchNamespace      DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "transferred_source_in_dispatch_namespace"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTransferredTargetInDispatchNamespace      DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "transferred_target_in_dispatch_namespace"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioContainerUndeclaredReference              DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "container_undeclared_reference"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioContainerClassNotDurableObject            DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "container_class_not_durable_object"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioContainerWiringInconsistent               DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "container_wiring_inconsistent"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioContainerMultipleDurableObjects           DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "container_multiple_durable_objects"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTransferContainerParityMismatch           DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "transfer_container_parity_mismatch"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTransferContainerParityMismatchOnCommit   DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "transfer_container_parity_mismatch_on_commit"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTombstoneClassStillInCode                 DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "tombstone_class_still_in_code"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioStaleTombstone                            DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "stale_tombstone"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTransferReceiveAlreadyApplied             DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "transfer_receive_already_applied"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTransferReceiveCleanupComplete            DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario = "transfer_receive_cleanup_complete"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenario) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioCodeClassNotInExports, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioProvisionedClassMissingFromConfig, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioConfigExportNotInCode, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioConfigReferencesNonexistentClass, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioOrphanedProvisionedNamespace, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioStorageTypeMismatch, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioFreeTierRequiresSqlite, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioInvalidExport, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTombstoneDeleteClassStillInCode, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTombstoneDeleteBlockedByExternalBindings, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTombstoneRenamedToOccupied, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTransferredPendingNotFound, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTransferredTargetMissing, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTransferredTargetMismatch, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioPhaseOneTransferSourceMissing, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioPhaseOneTransferSourceNamespaceMissing, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioPhaseOneTransferTargetClassProvisioned, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioPhaseOneTransferAfterCommitMismatch, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioPhaseOneTransferDuplicate, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioPhaseOneTransferTargetInDispatchNamespace, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioPhaseOneTransferSourceInDispatchNamespace, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTransferredSourceInDispatchNamespace, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTransferredTargetInDispatchNamespace, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioContainerUndeclaredReference, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioContainerClassNotDurableObject, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioContainerWiringInconsistent, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioContainerMultipleDurableObjects, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTransferContainerParityMismatch, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTransferContainerParityMismatchOnCommit, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTombstoneClassStillInCode, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioStaleTombstone, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTransferReceiveAlreadyApplied, DispatchNamespaceScriptSettingEditResponseExportsReconciliationInfoScenarioTransferReceiveCleanupComplete:
		return true
	}
	return false
}

// A single applied `renamed` tombstone.
type DispatchNamespaceScriptSettingEditResponseExportsReconciliationRenamed struct {
	// The original (source) class name.
	From string `json:"from" api:"required"`
	// The new class name (`renamed_to`).
	To   string                                                                     `json:"to" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseExportsReconciliationRenamedJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseExportsReconciliationRenamedJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseExportsReconciliationRenamed]
type dispatchNamespaceScriptSettingEditResponseExportsReconciliationRenamedJSON struct {
	From        apijson.Field
	To          apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseExportsReconciliationRenamed) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseExportsReconciliationRenamedJSON) RawJSON() string {
	return r.raw
}

// A single phase-1 transfer hint recorded on the target side (a live
// `expecting-transfer` entry).
type DispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferPending struct {
	// The target-side class name awaiting transfer.
	Class string `json:"class" api:"required"`
	// The source script the namespace will be transferred from.
	From string                                                                             `json:"from" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferPendingJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferPendingJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferPending]
type dispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferPendingJSON struct {
	Class       apijson.Field
	From        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferPending) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferPendingJSON) RawJSON() string {
	return r.raw
}

// A single committed `transferred` tombstone (phase-2 commit).
type DispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferred struct {
	// The source class name that was transferred.
	Class string `json:"class" api:"required"`
	// The transfer phase. Currently always `committed`.
	Phase DispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferredPhase `json:"phase" api:"required"`
	// The destination script that now owns the namespace.
	To   string                                                                         `json:"to" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferredJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferredJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferred]
type dispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferredJSON struct {
	Class       apijson.Field
	Phase       apijson.Field
	To          apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferred) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferredJSON) RawJSON() string {
	return r.raw
}

// The transfer phase. Currently always `committed`.
type DispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferredPhase string

const (
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferredPhaseCommitted DispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferredPhase = "committed"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferredPhase) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsReconciliationTransferredPhaseCommitted:
		return true
	}
	return false
}

// A non-blocking reconciliation warning. Reserved: no scenario populates this
// array today (`code_class_not_in_exports` is surfaced as info and
// `provisioned_class_missing_from_config` is a hard error). Clients should still
// surface any entries that appear.
type DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarning struct {
	// The class name the warning is about.
	Class string `json:"class" api:"required"`
	// Human-readable explanation of the warning.
	Message string `json:"message" api:"required"`
	// Stable, machine-readable tag identifying which reconciliation scenario produced
	// an error, warning, or info entry. Clients may branch on this value instead of
	// parsing `message`.
	Scenario DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario `json:"scenario" api:"required"`
	// The provisioned namespace the warning relates to, when applicable.
	NamespaceID string                                                                     `json:"namespace_id" format:"uuid"`
	JSON        dispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarning]
type dispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningJSON struct {
	Class       apijson.Field
	Message     apijson.Field
	Scenario    apijson.Field
	NamespaceID apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarning) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningJSON) RawJSON() string {
	return r.raw
}

// Stable, machine-readable tag identifying which reconciliation scenario produced
// an error, warning, or info entry. Clients may branch on this value instead of
// parsing `message`.
type DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario string

const (
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioCodeClassNotInExports                     DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "code_class_not_in_exports"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioProvisionedClassMissingFromConfig         DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "provisioned_class_missing_from_config"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioConfigExportNotInCode                     DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "config_export_not_in_code"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioConfigReferencesNonexistentClass          DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "config_references_nonexistent_class"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioOrphanedProvisionedNamespace              DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "orphaned_provisioned_namespace"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioStorageTypeMismatch                       DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "storage_type_mismatch"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioFreeTierRequiresSqlite                    DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "free_tier_requires_sqlite"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioInvalidExport                             DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "invalid_export"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTombstoneDeleteClassStillInCode           DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "tombstone_delete_class_still_in_code"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTombstoneDeleteBlockedByExternalBindings  DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "tombstone_delete_blocked_by_external_bindings"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTombstoneRenamedToOccupied                DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "tombstone_renamed_to_occupied"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTransferredPendingNotFound                DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "transferred_pending_not_found"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTransferredTargetMissing                  DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "transferred_target_missing"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTransferredTargetMismatch                 DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "transferred_target_mismatch"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioPhaseOneTransferSourceMissing             DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "phase_one_transfer_source_missing"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioPhaseOneTransferSourceNamespaceMissing    DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "phase_one_transfer_source_namespace_missing"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioPhaseOneTransferTargetClassProvisioned    DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "phase_one_transfer_target_class_provisioned"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioPhaseOneTransferAfterCommitMismatch       DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "phase_one_transfer_after_commit_mismatch"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioPhaseOneTransferDuplicate                 DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "phase_one_transfer_duplicate"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioPhaseOneTransferTargetInDispatchNamespace DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "phase_one_transfer_target_in_dispatch_namespace"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioPhaseOneTransferSourceInDispatchNamespace DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "phase_one_transfer_source_in_dispatch_namespace"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTransferredSourceInDispatchNamespace      DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "transferred_source_in_dispatch_namespace"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTransferredTargetInDispatchNamespace      DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "transferred_target_in_dispatch_namespace"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioContainerUndeclaredReference              DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "container_undeclared_reference"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioContainerClassNotDurableObject            DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "container_class_not_durable_object"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioContainerWiringInconsistent               DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "container_wiring_inconsistent"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioContainerMultipleDurableObjects           DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "container_multiple_durable_objects"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTransferContainerParityMismatch           DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "transfer_container_parity_mismatch"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTransferContainerParityMismatchOnCommit   DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "transfer_container_parity_mismatch_on_commit"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTombstoneClassStillInCode                 DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "tombstone_class_still_in_code"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioStaleTombstone                            DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "stale_tombstone"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTransferReceiveAlreadyApplied             DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "transfer_receive_already_applied"
	DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTransferReceiveCleanupComplete            DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario = "transfer_receive_cleanup_complete"
)

func (r DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenario) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioCodeClassNotInExports, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioProvisionedClassMissingFromConfig, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioConfigExportNotInCode, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioConfigReferencesNonexistentClass, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioOrphanedProvisionedNamespace, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioStorageTypeMismatch, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioFreeTierRequiresSqlite, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioInvalidExport, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTombstoneDeleteClassStillInCode, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTombstoneDeleteBlockedByExternalBindings, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTombstoneRenamedToOccupied, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTransferredPendingNotFound, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTransferredTargetMissing, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTransferredTargetMismatch, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioPhaseOneTransferSourceMissing, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioPhaseOneTransferSourceNamespaceMissing, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioPhaseOneTransferTargetClassProvisioned, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioPhaseOneTransferAfterCommitMismatch, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioPhaseOneTransferDuplicate, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioPhaseOneTransferTargetInDispatchNamespace, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioPhaseOneTransferSourceInDispatchNamespace, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTransferredSourceInDispatchNamespace, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTransferredTargetInDispatchNamespace, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioContainerUndeclaredReference, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioContainerClassNotDurableObject, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioContainerWiringInconsistent, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioContainerMultipleDurableObjects, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTransferContainerParityMismatch, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTransferContainerParityMismatchOnCommit, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTombstoneClassStillInCode, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioStaleTombstone, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTransferReceiveAlreadyApplied, DispatchNamespaceScriptSettingEditResponseExportsReconciliationWarningsScenarioTransferReceiveCleanupComplete:
		return true
	}
	return false
}

// Limits to apply for this Worker.
type DispatchNamespaceScriptSettingEditResponseLimits struct {
	// The amount of CPU time this Worker can use in milliseconds.
	CPUMs int64 `json:"cpu_ms"`
	// The number of subrequests this Worker can make per request.
	Subrequests int64                                                `json:"subrequests"`
	JSON        dispatchNamespaceScriptSettingEditResponseLimitsJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseLimitsJSON contains the JSON metadata
// for the struct [DispatchNamespaceScriptSettingEditResponseLimits]
type dispatchNamespaceScriptSettingEditResponseLimitsJSON struct {
	CPUMs       apijson.Field
	Subrequests apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseLimits) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseLimitsJSON) RawJSON() string {
	return r.raw
}

// Migrations to apply for Durable Objects associated with this Worker.
type DispatchNamespaceScriptSettingEditResponseMigrations struct {
	// This field can have the runtime type of [[]string].
	DeletedClasses interface{} `json:"deleted_classes"`
	// This field can have the runtime type of [[]string].
	NewClasses interface{} `json:"new_classes"`
	// This field can have the runtime type of [[]string].
	NewSqliteClasses interface{} `json:"new_sqlite_classes"`
	// This field can have the runtime type of
	// [[]workers.SingleStepMigrationRenamedClass].
	RenamedClasses interface{} `json:"renamed_classes"`
	// This field can have the runtime type of [[]workers.MigrationStep].
	Steps interface{} `json:"steps"`
	// This field can have the runtime type of
	// [[]workers.SingleStepMigrationTransferredClass].
	TransferredClasses interface{}                                              `json:"transferred_classes"`
	JSON               dispatchNamespaceScriptSettingEditResponseMigrationsJSON `json:"-"`
	union              DispatchNamespaceScriptSettingEditResponseMigrationsUnion
}

// dispatchNamespaceScriptSettingEditResponseMigrationsJSON contains the JSON
// metadata for the struct [DispatchNamespaceScriptSettingEditResponseMigrations]
type dispatchNamespaceScriptSettingEditResponseMigrationsJSON struct {
	DeletedClasses     apijson.Field
	NewClasses         apijson.Field
	NewSqliteClasses   apijson.Field
	RenamedClasses     apijson.Field
	Steps              apijson.Field
	TransferredClasses apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r dispatchNamespaceScriptSettingEditResponseMigrationsJSON) RawJSON() string {
	return r.raw
}

func (r *DispatchNamespaceScriptSettingEditResponseMigrations) UnmarshalJSON(data []byte) (err error) {
	*r = DispatchNamespaceScriptSettingEditResponseMigrations{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [DispatchNamespaceScriptSettingEditResponseMigrationsUnion]
// interface which you can cast to the specific types for more type safety.
//
// Possible runtime types of the union are [workers.SingleStepMigration],
// [DispatchNamespaceScriptSettingEditResponseMigrationsWorkersMultipleStepMigrations].
func (r DispatchNamespaceScriptSettingEditResponseMigrations) AsUnion() DispatchNamespaceScriptSettingEditResponseMigrationsUnion {
	return r.union
}

// Migrations to apply for Durable Objects associated with this Worker.
//
// Union satisfied by [workers.SingleStepMigration] or
// [DispatchNamespaceScriptSettingEditResponseMigrationsWorkersMultipleStepMigrations].
type DispatchNamespaceScriptSettingEditResponseMigrationsUnion interface {
	ImplementsDispatchNamespaceScriptSettingEditResponseMigrations()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*DispatchNamespaceScriptSettingEditResponseMigrationsUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(workers.SingleStepMigration{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DispatchNamespaceScriptSettingEditResponseMigrationsWorkersMultipleStepMigrations{}),
		},
	)
}

type DispatchNamespaceScriptSettingEditResponseMigrationsWorkersMultipleStepMigrations struct {
	JSON dispatchNamespaceScriptSettingEditResponseMigrationsWorkersMultipleStepMigrationsJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseMigrationsWorkersMultipleStepMigrationsJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseMigrationsWorkersMultipleStepMigrations]
type dispatchNamespaceScriptSettingEditResponseMigrationsWorkersMultipleStepMigrationsJSON struct {
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseMigrationsWorkersMultipleStepMigrations) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseMigrationsWorkersMultipleStepMigrationsJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponseMigrationsWorkersMultipleStepMigrations) ImplementsDispatchNamespaceScriptSettingEditResponseMigrations() {
}

// Observability settings for the Worker.
type DispatchNamespaceScriptSettingEditResponseObservability struct {
	// Whether observability is enabled for the Worker.
	Enabled bool `json:"enabled" api:"required"`
	// Agents observability settings for the Worker.
	Agents DispatchNamespaceScriptSettingEditResponseObservabilityAgents `json:"agents" api:"nullable"`
	// The sampling rate for incoming requests. From 0 to 1 (1 = 100%, 0.1 = 10%).
	// Default is 1.
	HeadSamplingRate float64 `json:"head_sampling_rate" api:"nullable"`
	// Real-time Issues settings for the Worker.
	Issues DispatchNamespaceScriptSettingEditResponseObservabilityIssues `json:"issues" api:"nullable"`
	// Log settings for the Worker.
	Logs DispatchNamespaceScriptSettingEditResponseObservabilityLogs `json:"logs" api:"nullable"`
	// Whether query strings are removed from request URLs in logs and traces.
	RedactQueryString bool `json:"redact_query_string"`
	// Trace settings for the Worker.
	Traces DispatchNamespaceScriptSettingEditResponseObservabilityTraces `json:"traces" api:"nullable"`
	JSON   dispatchNamespaceScriptSettingEditResponseObservabilityJSON   `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseObservabilityJSON contains the JSON
// metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseObservability]
type dispatchNamespaceScriptSettingEditResponseObservabilityJSON struct {
	Enabled           apijson.Field
	Agents            apijson.Field
	HeadSamplingRate  apijson.Field
	Issues            apijson.Field
	Logs              apijson.Field
	RedactQueryString apijson.Field
	Traces            apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseObservability) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseObservabilityJSON) RawJSON() string {
	return r.raw
}

// Agents observability settings for the Worker.
type DispatchNamespaceScriptSettingEditResponseObservabilityAgents struct {
	// Whether Agents observability is enabled for the Worker.
	Enabled bool `json:"enabled"`
	// The sampling rate for Agents observability. From 0 to 1 (1 = 100%, 0.1 = 10%).
	// Defaults to the root head_sampling_rate.
	HeadSamplingRate float64 `json:"head_sampling_rate" api:"nullable"`
	// Whether Agents observability data is persisted for the Worker.
	Persist bool                                                              `json:"persist"`
	JSON    dispatchNamespaceScriptSettingEditResponseObservabilityAgentsJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseObservabilityAgentsJSON contains the
// JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseObservabilityAgents]
type dispatchNamespaceScriptSettingEditResponseObservabilityAgentsJSON struct {
	Enabled          apijson.Field
	HeadSamplingRate apijson.Field
	Persist          apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseObservabilityAgents) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseObservabilityAgentsJSON) RawJSON() string {
	return r.raw
}

// Real-time Issues settings for the Worker.
type DispatchNamespaceScriptSettingEditResponseObservabilityIssues struct {
	// Whether real-time Issues are enabled for the Worker.
	Enabled bool                                                              `json:"enabled"`
	JSON    dispatchNamespaceScriptSettingEditResponseObservabilityIssuesJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseObservabilityIssuesJSON contains the
// JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseObservabilityIssues]
type dispatchNamespaceScriptSettingEditResponseObservabilityIssuesJSON struct {
	Enabled     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseObservabilityIssues) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseObservabilityIssuesJSON) RawJSON() string {
	return r.raw
}

// Log settings for the Worker.
type DispatchNamespaceScriptSettingEditResponseObservabilityLogs struct {
	// Whether logs are enabled for the Worker.
	Enabled bool `json:"enabled" api:"required"`
	// Whether
	// [invocation logs](https://developers.cloudflare.com/workers/observability/logs/workers-logs/#invocation-logs)
	// are enabled for the Worker.
	InvocationLogs bool `json:"invocation_logs" api:"required"`
	// A list of destinations where logs will be exported to.
	Destinations []string `json:"destinations"`
	// The sampling rate for logs. From 0 to 1 (1 = 100%, 0.1 = 10%). Default is 1.
	HeadSamplingRate float64 `json:"head_sampling_rate" api:"nullable"`
	// Whether log persistence is enabled for the Worker.
	Persist bool                                                            `json:"persist"`
	JSON    dispatchNamespaceScriptSettingEditResponseObservabilityLogsJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseObservabilityLogsJSON contains the
// JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseObservabilityLogs]
type dispatchNamespaceScriptSettingEditResponseObservabilityLogsJSON struct {
	Enabled          apijson.Field
	InvocationLogs   apijson.Field
	Destinations     apijson.Field
	HeadSamplingRate apijson.Field
	Persist          apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseObservabilityLogs) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseObservabilityLogsJSON) RawJSON() string {
	return r.raw
}

// Trace settings for the Worker.
type DispatchNamespaceScriptSettingEditResponseObservabilityTraces struct {
	// A list of destinations where traces will be exported to.
	Destinations []string `json:"destinations"`
	// Whether traces are enabled for the Worker.
	Enabled bool `json:"enabled"`
	// The sampling rate for traces. From 0 to 1 (1 = 100%, 0.1 = 10%). Default is 1.
	HeadSamplingRate float64 `json:"head_sampling_rate" api:"nullable"`
	// Whether trace persistence is enabled for the Worker.
	Persist bool `json:"persist"`
	// Controls how inbound trace context (traceparent/tracestate) headers on incoming
	// requests are handled. "authenticated" honors inbound trace context only when
	// accompanied by a valid trace auth token. "accept" unconditionally accepts
	// inbound trace context. Requires the trace propagation feature to be enabled.
	// Returns null when the trace propagation feature is not enabled for the account.
	PropagationPolicy DispatchNamespaceScriptSettingEditResponseObservabilityTracesPropagationPolicy `json:"propagation_policy" api:"nullable"`
	JSON              dispatchNamespaceScriptSettingEditResponseObservabilityTracesJSON              `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseObservabilityTracesJSON contains the
// JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseObservabilityTraces]
type dispatchNamespaceScriptSettingEditResponseObservabilityTracesJSON struct {
	Destinations      apijson.Field
	Enabled           apijson.Field
	HeadSamplingRate  apijson.Field
	Persist           apijson.Field
	PropagationPolicy apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseObservabilityTraces) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseObservabilityTracesJSON) RawJSON() string {
	return r.raw
}

// Controls how inbound trace context (traceparent/tracestate) headers on incoming
// requests are handled. "authenticated" honors inbound trace context only when
// accompanied by a valid trace auth token. "accept" unconditionally accepts
// inbound trace context. Requires the trace propagation feature to be enabled.
// Returns null when the trace propagation feature is not enabled for the account.
type DispatchNamespaceScriptSettingEditResponseObservabilityTracesPropagationPolicy string

const (
	DispatchNamespaceScriptSettingEditResponseObservabilityTracesPropagationPolicyAuthenticated DispatchNamespaceScriptSettingEditResponseObservabilityTracesPropagationPolicy = "authenticated"
	DispatchNamespaceScriptSettingEditResponseObservabilityTracesPropagationPolicyAccept        DispatchNamespaceScriptSettingEditResponseObservabilityTracesPropagationPolicy = "accept"
)

func (r DispatchNamespaceScriptSettingEditResponseObservabilityTracesPropagationPolicy) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseObservabilityTracesPropagationPolicyAuthenticated, DispatchNamespaceScriptSettingEditResponseObservabilityTracesPropagationPolicyAccept:
		return true
	}
	return false
}

// Configuration for
// [Smart Placement](https://developers.cloudflare.com/workers/configuration/smart-placement).
// Specify mode='smart' for Smart Placement, or one of region/hostname/host.
type DispatchNamespaceScriptSettingEditResponsePlacement struct {
	// TCP host and port for targeted placement.
	Host string `json:"host"`
	// HTTP hostname for targeted placement.
	Hostname string `json:"hostname"`
	// Enables
	// [Smart Placement](https://developers.cloudflare.com/workers/configuration/smart-placement).
	Mode DispatchNamespaceScriptSettingEditResponsePlacementModeMode `json:"mode"`
	// Cloud region for targeted placement in format 'provider:region'.
	Region string `json:"region"`
	// This field can have the runtime type of
	// [[]DispatchNamespaceScriptSettingEditResponsePlacementObjectTarget].
	Target interface{}                                             `json:"target"`
	JSON   dispatchNamespaceScriptSettingEditResponsePlacementJSON `json:"-"`
	union  DispatchNamespaceScriptSettingEditResponsePlacementUnion
}

// dispatchNamespaceScriptSettingEditResponsePlacementJSON contains the JSON
// metadata for the struct [DispatchNamespaceScriptSettingEditResponsePlacement]
type dispatchNamespaceScriptSettingEditResponsePlacementJSON struct {
	Host        apijson.Field
	Hostname    apijson.Field
	Mode        apijson.Field
	Region      apijson.Field
	Target      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r dispatchNamespaceScriptSettingEditResponsePlacementJSON) RawJSON() string {
	return r.raw
}

func (r *DispatchNamespaceScriptSettingEditResponsePlacement) UnmarshalJSON(data []byte) (err error) {
	*r = DispatchNamespaceScriptSettingEditResponsePlacement{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [DispatchNamespaceScriptSettingEditResponsePlacementUnion]
// interface which you can cast to the specific types for more type safety.
//
// Possible runtime types of the union are
// [DispatchNamespaceScriptSettingEditResponsePlacementMode],
// [DispatchNamespaceScriptSettingEditResponsePlacementRegion],
// [DispatchNamespaceScriptSettingEditResponsePlacementHostname],
// [DispatchNamespaceScriptSettingEditResponsePlacementHost],
// [DispatchNamespaceScriptSettingEditResponsePlacementObject],
// [DispatchNamespaceScriptSettingEditResponsePlacementObject],
// [DispatchNamespaceScriptSettingEditResponsePlacementObject],
// [DispatchNamespaceScriptSettingEditResponsePlacementObject].
func (r DispatchNamespaceScriptSettingEditResponsePlacement) AsUnion() DispatchNamespaceScriptSettingEditResponsePlacementUnion {
	return r.union
}

// Configuration for
// [Smart Placement](https://developers.cloudflare.com/workers/configuration/smart-placement).
// Specify mode='smart' for Smart Placement, or one of region/hostname/host.
//
// Union satisfied by [DispatchNamespaceScriptSettingEditResponsePlacementMode],
// [DispatchNamespaceScriptSettingEditResponsePlacementRegion],
// [DispatchNamespaceScriptSettingEditResponsePlacementHostname],
// [DispatchNamespaceScriptSettingEditResponsePlacementHost],
// [DispatchNamespaceScriptSettingEditResponsePlacementObject],
// [DispatchNamespaceScriptSettingEditResponsePlacementObject],
// [DispatchNamespaceScriptSettingEditResponsePlacementObject] or
// [DispatchNamespaceScriptSettingEditResponsePlacementObject].
type DispatchNamespaceScriptSettingEditResponsePlacementUnion interface {
	implementsDispatchNamespaceScriptSettingEditResponsePlacement()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*DispatchNamespaceScriptSettingEditResponsePlacementUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DispatchNamespaceScriptSettingEditResponsePlacementMode{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DispatchNamespaceScriptSettingEditResponsePlacementRegion{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DispatchNamespaceScriptSettingEditResponsePlacementHostname{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DispatchNamespaceScriptSettingEditResponsePlacementHost{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DispatchNamespaceScriptSettingEditResponsePlacementObject{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DispatchNamespaceScriptSettingEditResponsePlacementObject{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DispatchNamespaceScriptSettingEditResponsePlacementObject{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DispatchNamespaceScriptSettingEditResponsePlacementObject{}),
		},
	)
}

type DispatchNamespaceScriptSettingEditResponsePlacementMode struct {
	// Enables
	// [Smart Placement](https://developers.cloudflare.com/workers/configuration/smart-placement).
	Mode DispatchNamespaceScriptSettingEditResponsePlacementModeMode `json:"mode" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponsePlacementModeJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponsePlacementModeJSON contains the JSON
// metadata for the struct
// [DispatchNamespaceScriptSettingEditResponsePlacementMode]
type dispatchNamespaceScriptSettingEditResponsePlacementModeJSON struct {
	Mode        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponsePlacementMode) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponsePlacementModeJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponsePlacementMode) implementsDispatchNamespaceScriptSettingEditResponsePlacement() {
}

// Enables
// [Smart Placement](https://developers.cloudflare.com/workers/configuration/smart-placement).
type DispatchNamespaceScriptSettingEditResponsePlacementModeMode string

const (
	DispatchNamespaceScriptSettingEditResponsePlacementModeModeSmart DispatchNamespaceScriptSettingEditResponsePlacementModeMode = "smart"
)

func (r DispatchNamespaceScriptSettingEditResponsePlacementModeMode) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponsePlacementModeModeSmart:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponsePlacementRegion struct {
	// Cloud region for targeted placement in format 'provider:region'.
	Region string                                                        `json:"region" api:"required"`
	JSON   dispatchNamespaceScriptSettingEditResponsePlacementRegionJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponsePlacementRegionJSON contains the JSON
// metadata for the struct
// [DispatchNamespaceScriptSettingEditResponsePlacementRegion]
type dispatchNamespaceScriptSettingEditResponsePlacementRegionJSON struct {
	Region      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponsePlacementRegion) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponsePlacementRegionJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponsePlacementRegion) implementsDispatchNamespaceScriptSettingEditResponsePlacement() {
}

type DispatchNamespaceScriptSettingEditResponsePlacementHostname struct {
	// HTTP hostname for targeted placement.
	Hostname string                                                          `json:"hostname" api:"required"`
	JSON     dispatchNamespaceScriptSettingEditResponsePlacementHostnameJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponsePlacementHostnameJSON contains the
// JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponsePlacementHostname]
type dispatchNamespaceScriptSettingEditResponsePlacementHostnameJSON struct {
	Hostname    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponsePlacementHostname) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponsePlacementHostnameJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponsePlacementHostname) implementsDispatchNamespaceScriptSettingEditResponsePlacement() {
}

type DispatchNamespaceScriptSettingEditResponsePlacementHost struct {
	// TCP host and port for targeted placement.
	Host string                                                      `json:"host" api:"required"`
	JSON dispatchNamespaceScriptSettingEditResponsePlacementHostJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponsePlacementHostJSON contains the JSON
// metadata for the struct
// [DispatchNamespaceScriptSettingEditResponsePlacementHost]
type dispatchNamespaceScriptSettingEditResponsePlacementHostJSON struct {
	Host        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponsePlacementHost) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponsePlacementHostJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponsePlacementHost) implementsDispatchNamespaceScriptSettingEditResponsePlacement() {
}

type DispatchNamespaceScriptSettingEditResponsePlacementObject struct {
	// Targeted placement mode.
	Mode DispatchNamespaceScriptSettingEditResponsePlacementObjectMode `json:"mode" api:"required"`
	// Cloud region for targeted placement in format 'provider:region'.
	Region string                                                        `json:"region" api:"required"`
	JSON   dispatchNamespaceScriptSettingEditResponsePlacementObjectJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponsePlacementObjectJSON contains the JSON
// metadata for the struct
// [DispatchNamespaceScriptSettingEditResponsePlacementObject]
type dispatchNamespaceScriptSettingEditResponsePlacementObjectJSON struct {
	Mode        apijson.Field
	Region      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponsePlacementObject) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponsePlacementObjectJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingEditResponsePlacementObject) implementsDispatchNamespaceScriptSettingEditResponsePlacement() {
}

// Targeted placement mode.
type DispatchNamespaceScriptSettingEditResponsePlacementObjectMode string

const (
	DispatchNamespaceScriptSettingEditResponsePlacementObjectModeTargeted DispatchNamespaceScriptSettingEditResponsePlacementObjectMode = "targeted"
)

func (r DispatchNamespaceScriptSettingEditResponsePlacementObjectMode) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponsePlacementObjectModeTargeted:
		return true
	}
	return false
}

// Usage model for the Worker invocations.
type DispatchNamespaceScriptSettingEditResponseUsageModel string

const (
	DispatchNamespaceScriptSettingEditResponseUsageModelStandard DispatchNamespaceScriptSettingEditResponseUsageModel = "standard"
	DispatchNamespaceScriptSettingEditResponseUsageModelBundled  DispatchNamespaceScriptSettingEditResponseUsageModel = "bundled"
	DispatchNamespaceScriptSettingEditResponseUsageModelUnbound  DispatchNamespaceScriptSettingEditResponseUsageModel = "unbound"
)

func (r DispatchNamespaceScriptSettingEditResponseUsageModel) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseUsageModelStandard, DispatchNamespaceScriptSettingEditResponseUsageModelBundled, DispatchNamespaceScriptSettingEditResponseUsageModelUnbound:
		return true
	}
	return false
}

// Script and version settings for Workers for Platforms namespace scripts. Same as
// script-and-version-settings-item but without annotations, which are not
// supported for namespace scripts.
type DispatchNamespaceScriptSettingGetResponse struct {
	// List of bindings attached to a Worker. You can find more about bindings on our
	// docs:
	// https://developers.cloudflare.com/workers/configuration/multipart-upload-metadata/#bindings.
	Bindings []DispatchNamespaceScriptSettingGetResponseBinding `json:"bindings"`
	// Global CacheW configuration for the Worker. When caching is on, the platform
	// provisions a `cloudflare.app` zone for the Worker. A `type: worker` entry in the
	// `exports` map can override this value for a single entrypoint.
	CacheOptions DispatchNamespaceScriptSettingGetResponseCacheOptions `json:"cache_options"`
	// Date indicating targeted support in the Workers runtime. Backwards incompatible
	// fixes to the runtime following this date will not affect this Worker.
	CompatibilityDate string `json:"compatibility_date"`
	// Flags that enable or disable certain features in the Workers runtime. Used to
	// enable upcoming features or opt in or out of specific changes not included in a
	// `compatibility_date`.
	CompatibilityFlags []string `json:"compatibility_flags"`
	// Summary of the declarative exports reconciliation that ran on this upload.
	// Populated only when the uploaded metadata included an `exports` block. Durable
	// Object entries drive reconciliation; `type: worker` entries do not contribute to
	// this summary.
	ExportsReconciliation DispatchNamespaceScriptSettingGetResponseExportsReconciliation `json:"exports_reconciliation"`
	// Limits to apply for this Worker.
	Limits DispatchNamespaceScriptSettingGetResponseLimits `json:"limits"`
	// Whether Logpush is turned on for the Worker.
	Logpush bool `json:"logpush"`
	// Observability settings for the Worker.
	Observability DispatchNamespaceScriptSettingGetResponseObservability `json:"observability"`
	// Configuration for
	// [Smart Placement](https://developers.cloudflare.com/workers/configuration/smart-placement).
	// Specify mode='smart' for Smart Placement, or one of region/hostname/host.
	Placement DispatchNamespaceScriptSettingGetResponsePlacement `json:"placement"`
	// Tags associated with the Worker.
	Tags []string `json:"tags" api:"nullable"`
	// List of Workers that will consume logs from the attached Worker.
	TailConsumers []workers.ConsumerScript `json:"tail_consumers" api:"nullable"`
	// Usage model for the Worker invocations.
	UsageModel DispatchNamespaceScriptSettingGetResponseUsageModel `json:"usage_model"`
	JSON       dispatchNamespaceScriptSettingGetResponseJSON       `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseJSON contains the JSON metadata for the
// struct [DispatchNamespaceScriptSettingGetResponse]
type dispatchNamespaceScriptSettingGetResponseJSON struct {
	Bindings              apijson.Field
	CacheOptions          apijson.Field
	CompatibilityDate     apijson.Field
	CompatibilityFlags    apijson.Field
	ExportsReconciliation apijson.Field
	Limits                apijson.Field
	Logpush               apijson.Field
	Observability         apijson.Field
	Placement             apijson.Field
	Tags                  apijson.Field
	TailConsumers         apijson.Field
	UsageModel            apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseJSON) RawJSON() string {
	return r.raw
}

// A binding to allow the Worker to communicate with resources.
type DispatchNamespaceScriptSettingGetResponseBinding struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsType `json:"type" api:"required"`
	// Identifier of the D1 database to bind to.
	//
	// Deprecated: This property has been renamed to `database_id`.
	ID string `json:"id"`
	// This field can have the runtime type of [interface{}].
	Algorithm interface{} `json:"algorithm"`
	// This field can have the runtime type of [[]string].
	AllowedDestinationAddresses interface{} `json:"allowed_destination_addresses"`
	// This field can have the runtime type of [[]string].
	AllowedSenderAddresses interface{} `json:"allowed_sender_addresses"`
	// ID of the Flagship app to bind to for feature flag evaluation.
	AppID string `json:"app_id"`
	// R2 bucket to bind to.
	BucketName string `json:"bucket_name"`
	// Identifier of the certificate to bind to.
	CertificateID string `json:"certificate_id"`
	// The exported class name of the Durable Object.
	ClassName string `json:"class_name"`
	// Identifier of the D1 database to bind to.
	DatabaseID string `json:"database_id"`
	// The name of the dataset to bind to.
	Dataset string `json:"dataset"`
	// Destination address for the email.
	DestinationAddress string `json:"destination_address" format:"email"`
	// The dispatch namespace the Durable Object script belongs to.
	DispatchNamespace string `json:"dispatch_namespace"`
	// Entrypoint to invoke on the target Worker.
	Entrypoint string `json:"entrypoint"`
	// The environment of the script_name to bind to.
	Environment string `json:"environment"`
	// Data format of the key.
	// [Learn more](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/importKey#format).
	Format DispatchNamespaceScriptSettingGetResponseBindingsFormat `json:"format"`
	// Enables Gateway identity for the binding. Requires network_id to be
	// "cf1:network" and cannot be combined with tunnel_id or an explicit
	// "cf1:vnet:<UUID>" network_id.
	Identity DispatchNamespaceScriptSettingGetResponseBindingsIdentity `json:"identity"`
	// Name of the Vectorize index to bind to.
	IndexName string `json:"index_name"`
	// The user-chosen instance name. Must exist at deploy time. The worker can search,
	// chat, update, and manage items/jobs on this instance.
	InstanceName string `json:"instance_name"`
	// This field can have the runtime type of [interface{}].
	Json interface{} `json:"json"`
	// The
	// [jurisdiction](https://developers.cloudflare.com/r2/reference/data-location/#jurisdictional-restrictions)
	// of the R2 bucket.
	Jurisdiction DispatchNamespaceScriptSettingGetResponseBindingsJurisdiction `json:"jurisdiction"`
	// This field can have the runtime type of [interface{}].
	KeyJwk interface{} `json:"key_jwk"`
	// The namespace the instance belongs to. Defaults to "default" if omitted.
	// Customers who don't use namespaces can simply omit this field.
	Namespace string `json:"namespace"`
	// Namespace identifier tag.
	NamespaceID string `json:"namespace_id"`
	// Identifier of the network to bind to. Use "cf1:network" to select the account's
	// default virtual network at runtime, or "cf1:vnet:<UUID>" to select an explicit
	// virtual network in the Worker's account. Mutually exclusive with tunnel_id.
	NetworkID string `json:"network_id"`
	// The old name of the inherited binding. If set, the binding will be renamed from
	// `old_name` to `name` in the new version. If not set, the binding will keep the
	// same name between versions.
	OldName string `json:"old_name"`
	// This field can have the runtime type of
	// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutbound].
	Outbound interface{} `json:"outbound"`
	// The name of the file containing the data content. Only accepted for
	// `service worker syntax` Workers.
	Part string `json:"part"`
	// Name of the Pipeline to bind to.
	Pipeline string `json:"pipeline"`
	// Name of the Queue to bind to.
	QueueName string `json:"queue_name"`
	// The script where the Durable Object is defined, if it is external to this
	// Worker.
	ScriptName string `json:"script_name"`
	// Name of the secret in the store.
	SecretName string `json:"secret_name"`
	// Name of Worker to bind to.
	Service string `json:"service"`
	// Identifier of the VPC service to bind to.
	ServiceID string `json:"service_id"`
	// This field can have the runtime type of
	// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimitSimple].
	Simple interface{} `json:"simple"`
	// ID of the store containing the secret.
	StoreID string `json:"store_id"`
	// ID of a K2 stream owned by the account deploying the Worker.
	Stream string `json:"stream"`
	// The text value to use.
	Text string `json:"text"`
	// UUID of the Cloudflare Tunnel to bind to. Mutually exclusive with network_id.
	TunnelID string `json:"tunnel_id"`
	// This field can have the runtime type of
	// [[]DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsage].
	Usages interface{} `json:"usages"`
	// Identifier for the version to inherit the binding from. This can be a version
	// ID, or the literal "latest" to inherit from the most recently uploaded version,
	// which may not be the deployed version. Defaults to "latest". Only the Workers
	// API version endpoints under
	// `/accounts/{account_id}/workers/workers/{worker_id}/versions` accept a version
	// ID. Other endpoints, including script upload and script version upload, accept
	// only "latest" and reject a version ID with error 10057.
	VersionID string `json:"version_id"`
	// Name of the Workflow to bind to.
	WorkflowName string                                               `json:"workflow_name"`
	JSON         dispatchNamespaceScriptSettingGetResponseBindingJSON `json:"-"`
	union        DispatchNamespaceScriptSettingGetResponseBindingsUnion
}

// dispatchNamespaceScriptSettingGetResponseBindingJSON contains the JSON metadata
// for the struct [DispatchNamespaceScriptSettingGetResponseBinding]
type dispatchNamespaceScriptSettingGetResponseBindingJSON struct {
	Name                        apijson.Field
	Type                        apijson.Field
	ID                          apijson.Field
	Algorithm                   apijson.Field
	AllowedDestinationAddresses apijson.Field
	AllowedSenderAddresses      apijson.Field
	AppID                       apijson.Field
	BucketName                  apijson.Field
	CertificateID               apijson.Field
	ClassName                   apijson.Field
	DatabaseID                  apijson.Field
	Dataset                     apijson.Field
	DestinationAddress          apijson.Field
	DispatchNamespace           apijson.Field
	Entrypoint                  apijson.Field
	Environment                 apijson.Field
	Format                      apijson.Field
	Identity                    apijson.Field
	IndexName                   apijson.Field
	InstanceName                apijson.Field
	Json                        apijson.Field
	Jurisdiction                apijson.Field
	KeyJwk                      apijson.Field
	Namespace                   apijson.Field
	NamespaceID                 apijson.Field
	NetworkID                   apijson.Field
	OldName                     apijson.Field
	Outbound                    apijson.Field
	Part                        apijson.Field
	Pipeline                    apijson.Field
	QueueName                   apijson.Field
	ScriptName                  apijson.Field
	SecretName                  apijson.Field
	Service                     apijson.Field
	ServiceID                   apijson.Field
	Simple                      apijson.Field
	StoreID                     apijson.Field
	Stream                      apijson.Field
	Text                        apijson.Field
	TunnelID                    apijson.Field
	Usages                      apijson.Field
	VersionID                   apijson.Field
	WorkflowName                apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r dispatchNamespaceScriptSettingGetResponseBindingJSON) RawJSON() string {
	return r.raw
}

func (r *DispatchNamespaceScriptSettingGetResponseBinding) UnmarshalJSON(data []byte) (err error) {
	*r = DispatchNamespaceScriptSettingGetResponseBinding{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [DispatchNamespaceScriptSettingGetResponseBindingsUnion]
// interface which you can cast to the specific types for more type safety.
//
// Possible runtime types of the union are
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAI],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearch],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchNamespace],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMessaging],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAnalyticsEngine],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindArtifacts],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAssets],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindBrowser],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindD1],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDataBlob],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespace],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDurableObjectNamespace],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindHyperdrive],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindInherit],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindImages],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindJson],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindKVNamespace],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMedia],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMTLSCertificate],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPlainText],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPipelines],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindK2],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindQueue],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimit],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2Bucket],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretText],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSendEmail],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindService],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindTextBlob],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVectorize],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVersionMetadata],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretsStoreSecret],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindFlagship],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKey],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkflow],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWasmModule],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCService],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetwork],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkerLoader].
func (r DispatchNamespaceScriptSettingGetResponseBinding) AsUnion() DispatchNamespaceScriptSettingGetResponseBindingsUnion {
	return r.union
}

// A binding to allow the Worker to communicate with resources.
//
// Union satisfied by
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAI],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearch],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchNamespace],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMessaging],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAnalyticsEngine],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindArtifacts],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAssets],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindBrowser],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindD1],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDataBlob],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespace],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDurableObjectNamespace],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindHyperdrive],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindInherit],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindImages],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindJson],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindKVNamespace],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMedia],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMTLSCertificate],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPlainText],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPipelines],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindK2],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindQueue],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimit],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2Bucket],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretText],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSendEmail],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindService],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindTextBlob],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVectorize],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVersionMetadata],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretsStoreSecret],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindFlagship],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKey],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkflow],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWasmModule],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCService],
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetwork]
// or
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkerLoader].
type DispatchNamespaceScriptSettingGetResponseBindingsUnion interface {
	implementsDispatchNamespaceScriptSettingGetResponseBinding()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*DispatchNamespaceScriptSettingGetResponseBindingsUnion)(nil)).Elem(),
		"type",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAI{}),
			DiscriminatorValue: "ai",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearch{}),
			DiscriminatorValue: "ai_search",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchNamespace{}),
			DiscriminatorValue: "ai_search_namespace",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMessaging{}),
			DiscriminatorValue: "messaging",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAnalyticsEngine{}),
			DiscriminatorValue: "analytics_engine",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindArtifacts{}),
			DiscriminatorValue: "artifacts",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAssets{}),
			DiscriminatorValue: "assets",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindBrowser{}),
			DiscriminatorValue: "browser",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindD1{}),
			DiscriminatorValue: "d1",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDataBlob{}),
			DiscriminatorValue: "data_blob",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespace{}),
			DiscriminatorValue: "dispatch_namespace",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDurableObjectNamespace{}),
			DiscriminatorValue: "durable_object_namespace",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindHyperdrive{}),
			DiscriminatorValue: "hyperdrive",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindInherit{}),
			DiscriminatorValue: "inherit",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindImages{}),
			DiscriminatorValue: "images",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindJson{}),
			DiscriminatorValue: "json",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindKVNamespace{}),
			DiscriminatorValue: "kv_namespace",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMedia{}),
			DiscriminatorValue: "media",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMTLSCertificate{}),
			DiscriminatorValue: "mtls_certificate",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPlainText{}),
			DiscriminatorValue: "plain_text",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPipelines{}),
			DiscriminatorValue: "pipelines",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindK2{}),
			DiscriminatorValue: "k2",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindQueue{}),
			DiscriminatorValue: "queue",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimit{}),
			DiscriminatorValue: "ratelimit",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2Bucket{}),
			DiscriminatorValue: "r2_bucket",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretText{}),
			DiscriminatorValue: "secret_text",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSendEmail{}),
			DiscriminatorValue: "send_email",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindService{}),
			DiscriminatorValue: "service",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindTextBlob{}),
			DiscriminatorValue: "text_blob",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVectorize{}),
			DiscriminatorValue: "vectorize",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVersionMetadata{}),
			DiscriminatorValue: "version_metadata",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretsStoreSecret{}),
			DiscriminatorValue: "secrets_store_secret",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindFlagship{}),
			DiscriminatorValue: "flagship",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKey{}),
			DiscriminatorValue: "secret_key",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkflow{}),
			DiscriminatorValue: "workflow",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWasmModule{}),
			DiscriminatorValue: "wasm_module",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCService{}),
			DiscriminatorValue: "vpc_service",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetwork{}),
			DiscriminatorValue: "vpc_network",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkerLoader{}),
			DiscriminatorValue: "worker_loader",
		},
	)
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAI struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAIType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAIJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAIJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAI]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAIJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAI) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAIJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAI) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAIType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAITypeAI DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAIType = "ai"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAIType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAITypeAI:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearch struct {
	// The user-chosen instance name. Must exist at deploy time. The worker can search,
	// chat, update, and manage items/jobs on this instance.
	InstanceName string `json:"instance_name" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchType `json:"type" api:"required"`
	// The namespace the instance belongs to. Defaults to "default" if omitted.
	// Customers who don't use namespaces can simply omit this field.
	Namespace string                                                                          `json:"namespace"`
	JSON      dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearch]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchJSON struct {
	InstanceName apijson.Field
	Name         apijson.Field
	Type         apijson.Field
	Namespace    apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearch) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearch) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchTypeAISearch DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchType = "ai_search"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchTypeAISearch:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchNamespace struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The user-chosen namespace name. Must exist before deploy -- Wrangler handles
	// auto-creation on deploy failure (R2 bucket pattern). The "default" namespace is
	// auto-created by config-api for new accounts. Grants full access (CRUD + search +
	// chat) to all instances within the namespace.
	Namespace string `json:"namespace" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchNamespaceType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchNamespaceJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchNamespaceJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchNamespace]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchNamespaceJSON struct {
	Name        apijson.Field
	Namespace   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchNamespace) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchNamespaceJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchNamespace) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchNamespaceType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchNamespaceTypeAISearchNamespace DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchNamespaceType = "ai_search_namespace"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchNamespaceType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAISearchNamespaceTypeAISearchNamespace:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMessaging struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The Messaging namespace to bind to.
	Namespace string `json:"namespace" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMessagingType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMessagingJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMessagingJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMessaging]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMessagingJSON struct {
	Name        apijson.Field
	Namespace   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMessaging) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMessagingJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMessaging) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMessagingType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMessagingTypeMessaging DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMessagingType = "messaging"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMessagingType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMessagingTypeMessaging:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAnalyticsEngine struct {
	// The name of the dataset to bind to.
	Dataset string `json:"dataset" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAnalyticsEngineType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAnalyticsEngineJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAnalyticsEngineJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAnalyticsEngine]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAnalyticsEngineJSON struct {
	Dataset     apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAnalyticsEngine) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAnalyticsEngineJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAnalyticsEngine) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAnalyticsEngineType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAnalyticsEngineTypeAnalyticsEngine DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAnalyticsEngineType = "analytics_engine"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAnalyticsEngineType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAnalyticsEngineTypeAnalyticsEngine:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindArtifacts struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The Artifacts namespace exposed to the Worker in the Worker's account. Must be
	// 2-63 characters, start with an ASCII alphanumeric character, contain only ASCII
	// alphanumeric characters, dots, underscores, and hyphens, and must not end with a
	// hyphen. The namespace does not need to be created before binding it.
	Namespace string `json:"namespace" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindArtifactsType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindArtifactsJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindArtifactsJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindArtifacts]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindArtifactsJSON struct {
	Name        apijson.Field
	Namespace   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindArtifacts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindArtifactsJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindArtifacts) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindArtifactsType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindArtifactsTypeArtifacts DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindArtifactsType = "artifacts"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindArtifactsType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindArtifactsTypeArtifacts:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAssets struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAssetsType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAssetsJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAssetsJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAssets]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAssetsJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAssets) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAssetsJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAssets) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAssetsType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAssetsTypeAssets DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAssetsType = "assets"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAssetsType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindAssetsTypeAssets:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindBrowser struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindBrowserType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindBrowserJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindBrowserJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindBrowser]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindBrowserJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindBrowser) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindBrowserJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindBrowser) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindBrowserType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindBrowserTypeBrowser DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindBrowserType = "browser"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindBrowserType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindBrowserTypeBrowser:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindD1 struct {
	// Identifier of the D1 database to bind to.
	DatabaseID string `json:"database_id" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindD1Type `json:"type" api:"required"`
	// Identifier of the D1 database to bind to.
	//
	// Deprecated: This property has been renamed to `database_id`.
	ID   string                                                                    `json:"id"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindD1JSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindD1JSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindD1]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindD1JSON struct {
	DatabaseID  apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	ID          apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindD1) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindD1JSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindD1) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindD1Type string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindD1TypeD1 DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindD1Type = "d1"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindD1Type) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindD1TypeD1:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDataBlob struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The name of the file containing the data content. Only accepted for
	// `service worker syntax` Workers.
	Part string `json:"part" api:"required"`
	// The kind of resource that the binding provides.
	//
	// Deprecated: deprecated
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDataBlobType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDataBlobJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDataBlobJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDataBlob]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDataBlobJSON struct {
	Name        apijson.Field
	Part        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDataBlob) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDataBlobJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDataBlob) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDataBlobType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDataBlobTypeDataBlob DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDataBlobType = "data_blob"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDataBlobType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDataBlobTypeDataBlob:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespace struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The name of the dispatch namespace.
	Namespace string `json:"namespace" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceType `json:"type" api:"required"`
	// Outbound worker.
	Outbound DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutbound `json:"outbound"`
	JSON     dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceJSON     `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespace]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceJSON struct {
	Name        apijson.Field
	Namespace   apijson.Field
	Type        apijson.Field
	Outbound    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespace) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespace) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceTypeDispatchNamespace DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceType = "dispatch_namespace"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceTypeDispatchNamespace:
		return true
	}
	return false
}

// Outbound worker.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutbound struct {
	// Pass information from the Dispatch Worker to the Outbound Worker through the
	// parameters.
	Params []DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundParam `json:"params"`
	// Outbound worker.
	Worker DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundWorker `json:"worker"`
	JSON   dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundJSON   `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutbound]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundJSON struct {
	Params      apijson.Field
	Worker      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutbound) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundJSON) RawJSON() string {
	return r.raw
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundParam struct {
	// Name of the parameter.
	Name string                                                                                                `json:"name" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundParamJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundParamJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundParam]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundParamJSON struct {
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundParam) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundParamJSON) RawJSON() string {
	return r.raw
}

// Outbound worker.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundWorker struct {
	// Entrypoint to invoke on the outbound worker.
	Entrypoint string `json:"entrypoint"`
	// Environment of the outbound worker.
	Environment string `json:"environment"`
	// Name of the outbound worker.
	Service string                                                                                                 `json:"service"`
	JSON    dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundWorkerJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundWorkerJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundWorker]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundWorkerJSON struct {
	Entrypoint  apijson.Field
	Environment apijson.Field
	Service     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundWorker) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDispatchNamespaceOutboundWorkerJSON) RawJSON() string {
	return r.raw
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDurableObjectNamespace struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDurableObjectNamespaceType `json:"type" api:"required"`
	// The exported class name of the Durable Object.
	ClassName string `json:"class_name"`
	// The dispatch namespace the Durable Object script belongs to.
	DispatchNamespace string `json:"dispatch_namespace"`
	// The environment of the script_name to bind to.
	Environment string `json:"environment"`
	// Namespace identifier tag.
	NamespaceID string `json:"namespace_id"`
	// The script where the Durable Object is defined, if it is external to this
	// Worker.
	ScriptName string                                                                                        `json:"script_name"`
	JSON       dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDurableObjectNamespaceJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDurableObjectNamespaceJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDurableObjectNamespace]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDurableObjectNamespaceJSON struct {
	Name              apijson.Field
	Type              apijson.Field
	ClassName         apijson.Field
	DispatchNamespace apijson.Field
	Environment       apijson.Field
	NamespaceID       apijson.Field
	ScriptName        apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDurableObjectNamespace) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDurableObjectNamespaceJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDurableObjectNamespace) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDurableObjectNamespaceType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDurableObjectNamespaceTypeDurableObjectNamespace DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDurableObjectNamespaceType = "durable_object_namespace"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDurableObjectNamespaceType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindDurableObjectNamespaceTypeDurableObjectNamespace:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindHyperdrive struct {
	// Identifier of the Hyperdrive connection to bind to.
	ID string `json:"id" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindHyperdriveType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindHyperdriveJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindHyperdriveJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindHyperdrive]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindHyperdriveJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindHyperdrive) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindHyperdriveJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindHyperdrive) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindHyperdriveType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindHyperdriveTypeHyperdrive DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindHyperdriveType = "hyperdrive"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindHyperdriveType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindHyperdriveTypeHyperdrive:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindInherit struct {
	// The name of the inherited binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindInheritType `json:"type" api:"required"`
	// The old name of the inherited binding. If set, the binding will be renamed from
	// `old_name` to `name` in the new version. If not set, the binding will keep the
	// same name between versions.
	OldName string `json:"old_name"`
	// Identifier for the version to inherit the binding from. This can be a version
	// ID, or the literal "latest" to inherit from the most recently uploaded version,
	// which may not be the deployed version. Defaults to "latest". Only the Workers
	// API version endpoints under
	// `/accounts/{account_id}/workers/workers/{worker_id}/versions` accept a version
	// ID. Other endpoints, including script upload and script version upload, accept
	// only "latest" and reject a version ID with error 10057.
	VersionID string                                                                         `json:"version_id"`
	JSON      dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindInheritJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindInheritJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindInherit]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindInheritJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	OldName     apijson.Field
	VersionID   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindInherit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindInheritJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindInherit) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindInheritType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindInheritTypeInherit DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindInheritType = "inherit"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindInheritType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindInheritTypeInherit:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindImages struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindImagesType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindImagesJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindImagesJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindImages]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindImagesJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindImages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindImagesJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindImages) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindImagesType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindImagesTypeImages DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindImagesType = "images"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindImagesType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindImagesTypeImages:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindJson struct {
	// JSON data to use.
	Json interface{} `json:"json" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindJsonType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindJsonJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindJsonJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindJson]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindJsonJSON struct {
	Json        apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindJson) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindJsonJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindJson) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindJsonType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindJsonTypeJson DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindJsonType = "json"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindJsonType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindJsonTypeJson:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindKVNamespace struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// Namespace identifier tag.
	NamespaceID string `json:"namespace_id" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindKVNamespaceType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindKVNamespaceJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindKVNamespaceJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindKVNamespace]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindKVNamespaceJSON struct {
	Name        apijson.Field
	NamespaceID apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindKVNamespace) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindKVNamespaceJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindKVNamespace) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindKVNamespaceType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindKVNamespaceTypeKVNamespace DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindKVNamespaceType = "kv_namespace"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindKVNamespaceType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindKVNamespaceTypeKVNamespace:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMedia struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMediaType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMediaJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMediaJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMedia]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMediaJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMedia) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMediaJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMedia) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMediaType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMediaTypeMedia DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMediaType = "media"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMediaType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMediaTypeMedia:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMTLSCertificate struct {
	// Identifier of the certificate to bind to.
	CertificateID string `json:"certificate_id" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMTLSCertificateType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMTLSCertificateJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMTLSCertificateJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMTLSCertificate]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMTLSCertificateJSON struct {
	CertificateID apijson.Field
	Name          apijson.Field
	Type          apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMTLSCertificate) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMTLSCertificateJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMTLSCertificate) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMTLSCertificateType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMTLSCertificateTypeMTLSCertificate DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMTLSCertificateType = "mtls_certificate"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMTLSCertificateType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindMTLSCertificateTypeMTLSCertificate:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPlainText struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The text value to use.
	Text string `json:"text" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPlainTextType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPlainTextJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPlainTextJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPlainText]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPlainTextJSON struct {
	Name        apijson.Field
	Text        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPlainText) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPlainTextJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPlainText) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPlainTextType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPlainTextTypePlainText DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPlainTextType = "plain_text"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPlainTextType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPlainTextTypePlainText:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPipelines struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// Name of the Pipeline to bind to.
	Pipeline string `json:"pipeline" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPipelinesType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPipelinesJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPipelinesJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPipelines]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPipelinesJSON struct {
	Name        apijson.Field
	Pipeline    apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPipelines) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPipelinesJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPipelines) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPipelinesType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPipelinesTypePipelines DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPipelinesType = "pipelines"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPipelinesType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindPipelinesTypePipelines:
		return true
	}
	return false
}

// A K2 stream binding. Available only to accounts enabled for K2.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindK2 struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// ID of a K2 stream owned by the account deploying the Worker.
	Stream string `json:"stream" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindK2Type `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindK2JSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindK2JSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindK2]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindK2JSON struct {
	Name        apijson.Field
	Stream      apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindK2) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindK2JSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindK2) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindK2Type string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindK2TypeK2 DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindK2Type = "k2"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindK2Type) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindK2TypeK2:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindQueue struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// Name of the Queue to bind to.
	QueueName string `json:"queue_name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindQueueType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindQueueJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindQueueJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindQueue]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindQueueJSON struct {
	Name        apijson.Field
	QueueName   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindQueue) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindQueueJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindQueue) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindQueueType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindQueueTypeQueue DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindQueueType = "queue"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindQueueType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindQueueTypeQueue:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimit struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// Identifier of the rate limit namespace to bind to.
	NamespaceID string `json:"namespace_id" api:"required"`
	// The rate limit configuration.
	Simple DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimitSimple `json:"simple" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimitType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimitJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimitJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimit]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimitJSON struct {
	Name        apijson.Field
	NamespaceID apijson.Field
	Simple      apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimit) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimitJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimit) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The rate limit configuration.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimitSimple struct {
	// The limit (requests per period).
	Limit float64 `json:"limit" api:"required"`
	// The period in seconds.
	Period int64 `json:"period" api:"required"`
	// Duration in seconds to apply the mitigation action after the rate limit is
	// exceeded. Valid values are 0 (disabled), 10, or multiples of 60 up to 86400.
	// Must be greater than or equal to the period when non-zero.
	MitigationTimeout int64                                                                                  `json:"mitigation_timeout"`
	JSON              dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimitSimpleJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimitSimpleJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimitSimple]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimitSimpleJSON struct {
	Limit             apijson.Field
	Period            apijson.Field
	MitigationTimeout apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimitSimple) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimitSimpleJSON) RawJSON() string {
	return r.raw
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimitType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimitTypeRatelimit DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimitType = "ratelimit"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimitType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindRatelimitTypeRatelimit:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2Bucket struct {
	// R2 bucket to bind to.
	BucketName string `json:"bucket_name" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketType `json:"type" api:"required"`
	// The
	// [jurisdiction](https://developers.cloudflare.com/r2/reference/data-location/#jurisdictional-restrictions)
	// of the R2 bucket.
	Jurisdiction DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketJurisdiction `json:"jurisdiction"`
	JSON         dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketJSON         `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2Bucket]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketJSON struct {
	BucketName   apijson.Field
	Name         apijson.Field
	Type         apijson.Field
	Jurisdiction apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2Bucket) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2Bucket) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketTypeR2Bucket DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketType = "r2_bucket"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketTypeR2Bucket:
		return true
	}
	return false
}

// The
// [jurisdiction](https://developers.cloudflare.com/r2/reference/data-location/#jurisdictional-restrictions)
// of the R2 bucket.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketJurisdiction string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketJurisdictionEu          DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketJurisdiction = "eu"
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketJurisdictionFedramp     DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketJurisdiction = "fedramp"
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketJurisdictionFedrampHigh DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketJurisdiction = "fedramp-high"
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketJurisdictionUs          DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketJurisdiction = "us"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketJurisdiction) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketJurisdictionEu, DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketJurisdictionFedramp, DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketJurisdictionFedrampHigh, DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindR2BucketJurisdictionUs:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretText struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretTextType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretTextJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretTextJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretText]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretTextJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretText) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretTextJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretText) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretTextType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretTextTypeSecretText DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretTextType = "secret_text"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretTextType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretTextTypeSecretText:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSendEmail struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSendEmailType `json:"type" api:"required"`
	// List of allowed destination addresses.
	AllowedDestinationAddresses []string `json:"allowed_destination_addresses" format:"email"`
	// List of allowed sender addresses.
	AllowedSenderAddresses []string `json:"allowed_sender_addresses" format:"email"`
	// Destination address for the email.
	DestinationAddress string                                                                           `json:"destination_address" format:"email"`
	JSON               dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSendEmailJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSendEmailJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSendEmail]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSendEmailJSON struct {
	Name                        apijson.Field
	Type                        apijson.Field
	AllowedDestinationAddresses apijson.Field
	AllowedSenderAddresses      apijson.Field
	DestinationAddress          apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSendEmail) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSendEmailJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSendEmail) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSendEmailType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSendEmailTypeSendEmail DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSendEmailType = "send_email"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSendEmailType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSendEmailTypeSendEmail:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindService struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// Name of Worker to bind to.
	Service string `json:"service" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindServiceType `json:"type" api:"required"`
	// Entrypoint to invoke on the target Worker.
	Entrypoint string `json:"entrypoint"`
	// Optional environment if the Worker utilizes one.
	Environment string                                                                         `json:"environment"`
	JSON        dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindServiceJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindServiceJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindService]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindServiceJSON struct {
	Name        apijson.Field
	Service     apijson.Field
	Type        apijson.Field
	Entrypoint  apijson.Field
	Environment apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindService) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindServiceJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindService) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindServiceType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindServiceTypeService DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindServiceType = "service"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindServiceType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindServiceTypeService:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindTextBlob struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The name of the file containing the text content. Only accepted for
	// `service worker syntax` Workers.
	Part string `json:"part" api:"required"`
	// The kind of resource that the binding provides.
	//
	// Deprecated: deprecated
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindTextBlobType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindTextBlobJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindTextBlobJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindTextBlob]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindTextBlobJSON struct {
	Name        apijson.Field
	Part        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindTextBlob) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindTextBlobJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindTextBlob) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindTextBlobType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindTextBlobTypeTextBlob DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindTextBlobType = "text_blob"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindTextBlobType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindTextBlobTypeTextBlob:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVectorize struct {
	// Name of the Vectorize index to bind to.
	IndexName string `json:"index_name" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVectorizeType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVectorizeJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVectorizeJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVectorize]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVectorizeJSON struct {
	IndexName   apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVectorize) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVectorizeJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVectorize) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVectorizeType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVectorizeTypeVectorize DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVectorizeType = "vectorize"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVectorizeType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVectorizeTypeVectorize:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVersionMetadata struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVersionMetadataType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVersionMetadataJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVersionMetadataJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVersionMetadata]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVersionMetadataJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVersionMetadata) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVersionMetadataJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVersionMetadata) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVersionMetadataType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVersionMetadataTypeVersionMetadata DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVersionMetadataType = "version_metadata"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVersionMetadataType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVersionMetadataTypeVersionMetadata:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretsStoreSecret struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// Name of the secret in the store.
	SecretName string `json:"secret_name" api:"required"`
	// ID of the store containing the secret.
	StoreID string `json:"store_id" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretsStoreSecretType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretsStoreSecretJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretsStoreSecretJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretsStoreSecret]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretsStoreSecretJSON struct {
	Name        apijson.Field
	SecretName  apijson.Field
	StoreID     apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretsStoreSecret) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretsStoreSecretJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretsStoreSecret) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretsStoreSecretType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretsStoreSecretTypeSecretsStoreSecret DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretsStoreSecretType = "secrets_store_secret"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretsStoreSecretType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretsStoreSecretTypeSecretsStoreSecret:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindFlagship struct {
	// ID of the Flagship app to bind to for feature flag evaluation.
	AppID string `json:"app_id" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindFlagshipType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindFlagshipJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindFlagshipJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindFlagship]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindFlagshipJSON struct {
	AppID       apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindFlagship) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindFlagshipJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindFlagship) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindFlagshipType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindFlagshipTypeFlagship DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindFlagshipType = "flagship"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindFlagshipType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindFlagshipTypeFlagship:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKey struct {
	// Algorithm-specific key parameters.
	// [Learn more](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/importKey#algorithm).
	Algorithm interface{} `json:"algorithm" api:"required"`
	// Data format of the key.
	// [Learn more](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/importKey#format).
	Format DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyFormat `json:"format" api:"required"`
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyType `json:"type" api:"required"`
	// Allowed operations with the key.
	// [Learn more](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/importKey#keyUsages).
	Usages []DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsage `json:"usages" api:"required"`
	JSON   dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyJSON    `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKey]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyJSON struct {
	Algorithm   apijson.Field
	Format      apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	Usages      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKey) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKey) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// Data format of the key.
// [Learn more](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/importKey#format).
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyFormat string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyFormatRaw   DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyFormat = "raw"
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyFormatPkcs8 DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyFormat = "pkcs8"
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyFormatSpki  DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyFormat = "spki"
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyFormatJwk   DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyFormat = "jwk"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyFormat) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyFormatRaw, DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyFormatPkcs8, DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyFormatSpki, DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyFormatJwk:
		return true
	}
	return false
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyTypeSecretKey DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyType = "secret_key"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyTypeSecretKey:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsage string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsageEncrypt    DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsage = "encrypt"
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsageDecrypt    DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsage = "decrypt"
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsageSign       DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsage = "sign"
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsageVerify     DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsage = "verify"
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsageDeriveKey  DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsage = "deriveKey"
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsageDeriveBits DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsage = "deriveBits"
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsageWrapKey    DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsage = "wrapKey"
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsageUnwrapKey  DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsage = "unwrapKey"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsage) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsageEncrypt, DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsageDecrypt, DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsageSign, DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsageVerify, DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsageDeriveKey, DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsageDeriveBits, DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsageWrapKey, DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindSecretKeyUsageUnwrapKey:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkflow struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkflowType `json:"type" api:"required"`
	// Name of the Workflow to bind to.
	WorkflowName string `json:"workflow_name" api:"required"`
	// Class name of the Workflow. Should only be provided if the Workflow belongs to
	// this script.
	ClassName string `json:"class_name"`
	// Script name that contains the Workflow. If not provided, defaults to this script
	// name.
	ScriptName string                                                                          `json:"script_name"`
	JSON       dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkflowJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkflowJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkflow]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkflowJSON struct {
	Name         apijson.Field
	Type         apijson.Field
	WorkflowName apijson.Field
	ClassName    apijson.Field
	ScriptName   apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkflow) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkflowJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkflow) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkflowType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkflowTypeWorkflow DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkflowType = "workflow"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkflowType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkflowTypeWorkflow:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWasmModule struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The name of the file containing the WebAssembly module content. Only accepted
	// for `service worker syntax` Workers.
	Part string `json:"part" api:"required"`
	// The kind of resource that the binding provides.
	//
	// Deprecated: deprecated
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWasmModuleType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWasmModuleJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWasmModuleJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWasmModule]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWasmModuleJSON struct {
	Name        apijson.Field
	Part        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWasmModule) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWasmModuleJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWasmModule) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWasmModuleType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWasmModuleTypeWasmModule DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWasmModuleType = "wasm_module"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWasmModuleType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWasmModuleTypeWasmModule:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCService struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// Identifier of the VPC service to bind to.
	ServiceID string `json:"service_id" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCServiceType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCServiceJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCServiceJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCService]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCServiceJSON struct {
	Name        apijson.Field
	ServiceID   apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCService) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCServiceJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCService) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCServiceType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCServiceTypeVPCService DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCServiceType = "vpc_service"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCServiceType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCServiceTypeVPCService:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetwork struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetworkType `json:"type" api:"required"`
	// Enables Gateway identity for the binding. Requires network_id to be
	// "cf1:network" and cannot be combined with tunnel_id or an explicit
	// "cf1:vnet:<UUID>" network_id.
	Identity DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetworkIdentity `json:"identity"`
	// Identifier of the network to bind to. Use "cf1:network" to select the account's
	// default virtual network at runtime, or "cf1:vnet:<UUID>" to select an explicit
	// virtual network in the Worker's account. Mutually exclusive with tunnel_id.
	NetworkID string `json:"network_id"`
	// UUID of the Cloudflare Tunnel to bind to. Mutually exclusive with network_id.
	TunnelID string                                                                            `json:"tunnel_id"`
	JSON     dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetworkJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetworkJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetwork]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetworkJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	Identity    apijson.Field
	NetworkID   apijson.Field
	TunnelID    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetwork) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetworkJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetwork) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetworkType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetworkTypeVPCNetwork DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetworkType = "vpc_network"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetworkType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetworkTypeVPCNetwork:
		return true
	}
	return false
}

// Enables Gateway identity for the binding. Requires network_id to be
// "cf1:network" and cannot be combined with tunnel_id or an explicit
// "cf1:vnet:<UUID>" network_id.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetworkIdentity string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetworkIdentityRuntimeEmailAlpha DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetworkIdentity = "runtime-email-alpha"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetworkIdentity) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindVPCNetworkIdentityRuntimeEmailAlpha:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkerLoader struct {
	// A JavaScript variable name for the binding.
	Name string `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkerLoaderType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkerLoaderJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkerLoaderJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkerLoader]
type dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkerLoaderJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkerLoader) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkerLoaderJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkerLoader) implementsDispatchNamespaceScriptSettingGetResponseBinding() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkerLoaderType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkerLoaderTypeWorkerLoader DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkerLoaderType = "worker_loader"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkerLoaderType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsWorkersBindingKindWorkerLoaderTypeWorkerLoader:
		return true
	}
	return false
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingGetResponseBindingsType string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsTypeAI                     DispatchNamespaceScriptSettingGetResponseBindingsType = "ai"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeAISearch               DispatchNamespaceScriptSettingGetResponseBindingsType = "ai_search"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeAISearchNamespace      DispatchNamespaceScriptSettingGetResponseBindingsType = "ai_search_namespace"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeMessaging              DispatchNamespaceScriptSettingGetResponseBindingsType = "messaging"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeAnalyticsEngine        DispatchNamespaceScriptSettingGetResponseBindingsType = "analytics_engine"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeArtifacts              DispatchNamespaceScriptSettingGetResponseBindingsType = "artifacts"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeAssets                 DispatchNamespaceScriptSettingGetResponseBindingsType = "assets"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeBrowser                DispatchNamespaceScriptSettingGetResponseBindingsType = "browser"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeD1                     DispatchNamespaceScriptSettingGetResponseBindingsType = "d1"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeDataBlob               DispatchNamespaceScriptSettingGetResponseBindingsType = "data_blob"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeDispatchNamespace      DispatchNamespaceScriptSettingGetResponseBindingsType = "dispatch_namespace"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeDurableObjectNamespace DispatchNamespaceScriptSettingGetResponseBindingsType = "durable_object_namespace"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeHyperdrive             DispatchNamespaceScriptSettingGetResponseBindingsType = "hyperdrive"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeInherit                DispatchNamespaceScriptSettingGetResponseBindingsType = "inherit"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeImages                 DispatchNamespaceScriptSettingGetResponseBindingsType = "images"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeJson                   DispatchNamespaceScriptSettingGetResponseBindingsType = "json"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeKVNamespace            DispatchNamespaceScriptSettingGetResponseBindingsType = "kv_namespace"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeMedia                  DispatchNamespaceScriptSettingGetResponseBindingsType = "media"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeMTLSCertificate        DispatchNamespaceScriptSettingGetResponseBindingsType = "mtls_certificate"
	DispatchNamespaceScriptSettingGetResponseBindingsTypePlainText              DispatchNamespaceScriptSettingGetResponseBindingsType = "plain_text"
	DispatchNamespaceScriptSettingGetResponseBindingsTypePipelines              DispatchNamespaceScriptSettingGetResponseBindingsType = "pipelines"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeK2                     DispatchNamespaceScriptSettingGetResponseBindingsType = "k2"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeQueue                  DispatchNamespaceScriptSettingGetResponseBindingsType = "queue"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeRatelimit              DispatchNamespaceScriptSettingGetResponseBindingsType = "ratelimit"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeR2Bucket               DispatchNamespaceScriptSettingGetResponseBindingsType = "r2_bucket"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeSecretText             DispatchNamespaceScriptSettingGetResponseBindingsType = "secret_text"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeSendEmail              DispatchNamespaceScriptSettingGetResponseBindingsType = "send_email"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeService                DispatchNamespaceScriptSettingGetResponseBindingsType = "service"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeTextBlob               DispatchNamespaceScriptSettingGetResponseBindingsType = "text_blob"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeVectorize              DispatchNamespaceScriptSettingGetResponseBindingsType = "vectorize"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeVersionMetadata        DispatchNamespaceScriptSettingGetResponseBindingsType = "version_metadata"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeSecretsStoreSecret     DispatchNamespaceScriptSettingGetResponseBindingsType = "secrets_store_secret"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeFlagship               DispatchNamespaceScriptSettingGetResponseBindingsType = "flagship"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeSecretKey              DispatchNamespaceScriptSettingGetResponseBindingsType = "secret_key"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeWorkflow               DispatchNamespaceScriptSettingGetResponseBindingsType = "workflow"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeWasmModule             DispatchNamespaceScriptSettingGetResponseBindingsType = "wasm_module"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeVPCService             DispatchNamespaceScriptSettingGetResponseBindingsType = "vpc_service"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeVPCNetwork             DispatchNamespaceScriptSettingGetResponseBindingsType = "vpc_network"
	DispatchNamespaceScriptSettingGetResponseBindingsTypeWorkerLoader           DispatchNamespaceScriptSettingGetResponseBindingsType = "worker_loader"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsTypeAI, DispatchNamespaceScriptSettingGetResponseBindingsTypeAISearch, DispatchNamespaceScriptSettingGetResponseBindingsTypeAISearchNamespace, DispatchNamespaceScriptSettingGetResponseBindingsTypeMessaging, DispatchNamespaceScriptSettingGetResponseBindingsTypeAnalyticsEngine, DispatchNamespaceScriptSettingGetResponseBindingsTypeArtifacts, DispatchNamespaceScriptSettingGetResponseBindingsTypeAssets, DispatchNamespaceScriptSettingGetResponseBindingsTypeBrowser, DispatchNamespaceScriptSettingGetResponseBindingsTypeD1, DispatchNamespaceScriptSettingGetResponseBindingsTypeDataBlob, DispatchNamespaceScriptSettingGetResponseBindingsTypeDispatchNamespace, DispatchNamespaceScriptSettingGetResponseBindingsTypeDurableObjectNamespace, DispatchNamespaceScriptSettingGetResponseBindingsTypeHyperdrive, DispatchNamespaceScriptSettingGetResponseBindingsTypeInherit, DispatchNamespaceScriptSettingGetResponseBindingsTypeImages, DispatchNamespaceScriptSettingGetResponseBindingsTypeJson, DispatchNamespaceScriptSettingGetResponseBindingsTypeKVNamespace, DispatchNamespaceScriptSettingGetResponseBindingsTypeMedia, DispatchNamespaceScriptSettingGetResponseBindingsTypeMTLSCertificate, DispatchNamespaceScriptSettingGetResponseBindingsTypePlainText, DispatchNamespaceScriptSettingGetResponseBindingsTypePipelines, DispatchNamespaceScriptSettingGetResponseBindingsTypeK2, DispatchNamespaceScriptSettingGetResponseBindingsTypeQueue, DispatchNamespaceScriptSettingGetResponseBindingsTypeRatelimit, DispatchNamespaceScriptSettingGetResponseBindingsTypeR2Bucket, DispatchNamespaceScriptSettingGetResponseBindingsTypeSecretText, DispatchNamespaceScriptSettingGetResponseBindingsTypeSendEmail, DispatchNamespaceScriptSettingGetResponseBindingsTypeService, DispatchNamespaceScriptSettingGetResponseBindingsTypeTextBlob, DispatchNamespaceScriptSettingGetResponseBindingsTypeVectorize, DispatchNamespaceScriptSettingGetResponseBindingsTypeVersionMetadata, DispatchNamespaceScriptSettingGetResponseBindingsTypeSecretsStoreSecret, DispatchNamespaceScriptSettingGetResponseBindingsTypeFlagship, DispatchNamespaceScriptSettingGetResponseBindingsTypeSecretKey, DispatchNamespaceScriptSettingGetResponseBindingsTypeWorkflow, DispatchNamespaceScriptSettingGetResponseBindingsTypeWasmModule, DispatchNamespaceScriptSettingGetResponseBindingsTypeVPCService, DispatchNamespaceScriptSettingGetResponseBindingsTypeVPCNetwork, DispatchNamespaceScriptSettingGetResponseBindingsTypeWorkerLoader:
		return true
	}
	return false
}

// Data format of the key.
// [Learn more](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/importKey#format).
type DispatchNamespaceScriptSettingGetResponseBindingsFormat string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsFormatRaw   DispatchNamespaceScriptSettingGetResponseBindingsFormat = "raw"
	DispatchNamespaceScriptSettingGetResponseBindingsFormatPkcs8 DispatchNamespaceScriptSettingGetResponseBindingsFormat = "pkcs8"
	DispatchNamespaceScriptSettingGetResponseBindingsFormatSpki  DispatchNamespaceScriptSettingGetResponseBindingsFormat = "spki"
	DispatchNamespaceScriptSettingGetResponseBindingsFormatJwk   DispatchNamespaceScriptSettingGetResponseBindingsFormat = "jwk"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsFormat) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsFormatRaw, DispatchNamespaceScriptSettingGetResponseBindingsFormatPkcs8, DispatchNamespaceScriptSettingGetResponseBindingsFormatSpki, DispatchNamespaceScriptSettingGetResponseBindingsFormatJwk:
		return true
	}
	return false
}

// Enables Gateway identity for the binding. Requires network_id to be
// "cf1:network" and cannot be combined with tunnel_id or an explicit
// "cf1:vnet:<UUID>" network_id.
type DispatchNamespaceScriptSettingGetResponseBindingsIdentity string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsIdentityRuntimeEmailAlpha DispatchNamespaceScriptSettingGetResponseBindingsIdentity = "runtime-email-alpha"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsIdentity) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsIdentityRuntimeEmailAlpha:
		return true
	}
	return false
}

// The
// [jurisdiction](https://developers.cloudflare.com/r2/reference/data-location/#jurisdictional-restrictions)
// of the R2 bucket.
type DispatchNamespaceScriptSettingGetResponseBindingsJurisdiction string

const (
	DispatchNamespaceScriptSettingGetResponseBindingsJurisdictionEu          DispatchNamespaceScriptSettingGetResponseBindingsJurisdiction = "eu"
	DispatchNamespaceScriptSettingGetResponseBindingsJurisdictionFedramp     DispatchNamespaceScriptSettingGetResponseBindingsJurisdiction = "fedramp"
	DispatchNamespaceScriptSettingGetResponseBindingsJurisdictionFedrampHigh DispatchNamespaceScriptSettingGetResponseBindingsJurisdiction = "fedramp-high"
	DispatchNamespaceScriptSettingGetResponseBindingsJurisdictionUs          DispatchNamespaceScriptSettingGetResponseBindingsJurisdiction = "us"
)

func (r DispatchNamespaceScriptSettingGetResponseBindingsJurisdiction) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseBindingsJurisdictionEu, DispatchNamespaceScriptSettingGetResponseBindingsJurisdictionFedramp, DispatchNamespaceScriptSettingGetResponseBindingsJurisdictionFedrampHigh, DispatchNamespaceScriptSettingGetResponseBindingsJurisdictionUs:
		return true
	}
	return false
}

// Global CacheW configuration for the Worker. When caching is on, the platform
// provisions a `cloudflare.app` zone for the Worker. A `type: worker` entry in the
// `exports` map can override this value for a single entrypoint.
type DispatchNamespaceScriptSettingGetResponseCacheOptions struct {
	// Whether caching is enabled for this Worker.
	Enabled bool `json:"enabled" api:"required"`
	// Whether cached responses are shared across Worker version uploads. This is
	// independent of `enabled`. It can stay true while caching is off, so the
	// preference survives turning caching off and back on.
	CrossVersionCache bool                                                      `json:"cross_version_cache"`
	JSON              dispatchNamespaceScriptSettingGetResponseCacheOptionsJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseCacheOptionsJSON contains the JSON
// metadata for the struct [DispatchNamespaceScriptSettingGetResponseCacheOptions]
type dispatchNamespaceScriptSettingGetResponseCacheOptionsJSON struct {
	Enabled           apijson.Field
	CrossVersionCache apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseCacheOptions) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseCacheOptionsJSON) RawJSON() string {
	return r.raw
}

// A single entry in the `exports` map, keyed by export name (a `WorkerEntrypoint`
// class name, a Durable Object class name, or `default` for the Worker's default
// export). The `type` discriminator selects the top-level shape: `worker`
// entrypoint entries may carry `cache` configuration, while `durable-object`
// entries are further refined by the optional `state` field (default `created`).
// Tombstone states (`deleted`, `renamed`, `transferred`) express destructive
// lifecycle operations declaratively; `expecting-transfer` is the live target side
// of a transfer. The server validates the exact per-(type, state) field
// combinations; fields not listed for a variant are rejected.
type DispatchNamespaceScriptSettingGetResponseExport struct {
	// Marks this entry as a Worker entrypoint export.
	Type DispatchNamespaceScriptSettingGetResponseExportsType `json:"type" api:"required"`
	// This field can have the runtime type of
	// [DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportCache].
	Cache interface{} `json:"cache"`
	// Name of the container (declared in the upload's `metadata.containers`) that
	// backs this Durable Object. When set, the namespace is container-enabled. Valid
	// only on live entries.
	Container string `json:"container"`
	// Live export. May be omitted; defaults to `created`.
	State DispatchNamespaceScriptSettingGetResponseExportsState `json:"state"`
	// Durable Object storage backend. `sqlite` is the recommended (and only) backend
	// for new namespaces. `legacy-kv` is accepted only for a class whose namespace
	// already exists as KV-backed; the `exports` flow never provisions a new
	// `legacy-kv` namespace.
	Storage DispatchNamespaceScriptSettingGetResponseExportsStorage `json:"storage"`
	// The source script name to receive the namespace from. Must be in the same
	// account and dispatch-namespace context. Present on reads for
	// `expecting-transfer` entries.
	TransferFrom string                                              `json:"transfer_from"`
	JSON         dispatchNamespaceScriptSettingGetResponseExportJSON `json:"-"`
	union        DispatchNamespaceScriptSettingGetResponseExportsUnion
}

// dispatchNamespaceScriptSettingGetResponseExportJSON contains the JSON metadata
// for the struct [DispatchNamespaceScriptSettingGetResponseExport]
type dispatchNamespaceScriptSettingGetResponseExportJSON struct {
	Type         apijson.Field
	Cache        apijson.Field
	Container    apijson.Field
	State        apijson.Field
	Storage      apijson.Field
	TransferFrom apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r dispatchNamespaceScriptSettingGetResponseExportJSON) RawJSON() string {
	return r.raw
}

func (r *DispatchNamespaceScriptSettingGetResponseExport) UnmarshalJSON(data []byte) (err error) {
	*r = DispatchNamespaceScriptSettingGetResponseExport{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [DispatchNamespaceScriptSettingGetResponseExportsUnion]
// interface which you can cast to the specific types for more type safety.
//
// Possible runtime types of the union are
// [DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExport],
// [DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExport],
// [DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExport],
// [DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExport],
// [DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExport],
// [DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExport].
func (r DispatchNamespaceScriptSettingGetResponseExport) AsUnion() DispatchNamespaceScriptSettingGetResponseExportsUnion {
	return r.union
}

// A single entry in the `exports` map, keyed by export name (a `WorkerEntrypoint`
// class name, a Durable Object class name, or `default` for the Worker's default
// export). The `type` discriminator selects the top-level shape: `worker`
// entrypoint entries may carry `cache` configuration, while `durable-object`
// entries are further refined by the optional `state` field (default `created`).
// Tombstone states (`deleted`, `renamed`, `transferred`) express destructive
// lifecycle operations declaratively; `expecting-transfer` is the live target side
// of a transfer. The server validates the exact per-(type, state) field
// combinations; fields not listed for a variant are rejected.
//
// Union satisfied by
// [DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExport],
// [DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExport],
// [DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExport],
// [DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExport],
// [DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExport]
// or
// [DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExport].
type DispatchNamespaceScriptSettingGetResponseExportsUnion interface {
	implementsDispatchNamespaceScriptSettingGetResponseExport()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*DispatchNamespaceScriptSettingGetResponseExportsUnion)(nil)).Elem(),
		"type",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExport{}),
			DiscriminatorValue: "worker",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExport{}),
			DiscriminatorValue: "durable-object",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExport{}),
			DiscriminatorValue: "durable-object",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExport{}),
			DiscriminatorValue: "durable-object",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExport{}),
			DiscriminatorValue: "durable-object",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExport{}),
			DiscriminatorValue: "durable-object",
		},
	)
}

// A named Worker entrypoint export (`type: worker`). Worker entrypoints are always
// live (`state: created`) and carry no storage or lifecycle fields. The optional
// `cache` block overrides the Worker's global `cache_options.enabled` for this
// entrypoint.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExport struct {
	// Marks this entry as a Worker entrypoint export.
	Type DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportType `json:"type" api:"required"`
	// Cache override for this entrypoint. Overrides the Worker's global
	// `cache_options.enabled` for this entrypoint only.
	Cache DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportCache `json:"cache"`
	// Live export. May be omitted; defaults to `created`.
	State DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportState `json:"state"`
	JSON  dispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportJSON  `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportJSON contains
// the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExport]
type dispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportJSON struct {
	Type        apijson.Field
	Cache       apijson.Field
	State       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExport) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExport) implementsDispatchNamespaceScriptSettingGetResponseExport() {
}

// Marks this entry as a Worker entrypoint export.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportType string

const (
	DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportTypeWorker DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportType = "worker"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportTypeWorker:
		return true
	}
	return false
}

// Cache override for this entrypoint. Overrides the Worker's global
// `cache_options.enabled` for this entrypoint only.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportCache struct {
	// Whether caching is enabled for this entrypoint.
	Enabled bool                                                                         `json:"enabled" api:"required"`
	JSON    dispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportCacheJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportCacheJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportCache]
type dispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportCacheJSON struct {
	Enabled     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportCache) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportCacheJSON) RawJSON() string {
	return r.raw
}

// Live export. May be omitted; defaults to `created`.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportState string

const (
	DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportStateCreated DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportState = "created"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsWorkersWorkerExportStateCreated:
		return true
	}
	return false
}

// A live Durable Object export (`state: created`, the default). The platform
// auto-provisions the namespace on first deploy, matches it on subsequent deploys,
// and never mutates or deletes it as a side effect of a code-only change.
// `storage` is required; `renamed_to`, `transferred_to` and `transfer_from` are
// not allowed on a live entry.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExport struct {
	// Durable Object storage backend. `sqlite` is the recommended (and only) backend
	// for new namespaces. `legacy-kv` is accepted only for a class whose namespace
	// already exists as KV-backed; the `exports` flow never provisions a new
	// `legacy-kv` namespace.
	Storage DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportStorage `json:"storage" api:"required"`
	// Marks this entry as a Durable Object export.
	Type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportType `json:"type" api:"required"`
	// Name of the container (declared in the upload's `metadata.containers`) that
	// backs this Durable Object. When set, the namespace is container-enabled. Valid
	// only on live entries.
	Container string `json:"container"`
	// Live export. May be omitted; defaults to `created`.
	State DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportState `json:"state"`
	JSON  dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportJSON  `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExport]
type dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportJSON struct {
	Storage     apijson.Field
	Type        apijson.Field
	Container   apijson.Field
	State       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExport) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExport) implementsDispatchNamespaceScriptSettingGetResponseExport() {
}

// Durable Object storage backend. `sqlite` is the recommended (and only) backend
// for new namespaces. `legacy-kv` is accepted only for a class whose namespace
// already exists as KV-backed; the `exports` flow never provisions a new
// `legacy-kv` namespace.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportStorage string

const (
	DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportStorageSqlite   DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportStorage = "sqlite"
	DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportStorageLegacyKV DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportStorage = "legacy-kv"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportStorage) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportStorageSqlite, DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportStorageLegacyKV:
		return true
	}
	return false
}

// Marks this entry as a Durable Object export.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportType string

const (
	DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportTypeDurableObject DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportType = "durable-object"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportTypeDurableObject:
		return true
	}
	return false
}

// Live export. May be omitted; defaults to `created`.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportState string

const (
	DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportStateCreated DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportState = "created"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExportStateCreated:
		return true
	}
	return false
}

// A `deleted` tombstone: retires the provisioned namespace for this class and all
// of its data. The class must be absent from the uploaded code and no other Worker
// in the account may bind to the namespace, otherwise the deploy is rejected. No
// other fields are allowed. Deletion is irreversible.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExport struct {
	// Tombstone that deletes the namespace.
	State DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExportState `json:"state" api:"required"`
	// Marks this entry as a Durable Object export.
	Type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExportType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExportJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExportJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExport]
type dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExportJSON struct {
	State       apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExport) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExportJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExport) implementsDispatchNamespaceScriptSettingGetResponseExport() {
}

// Tombstone that deletes the namespace.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExportState string

const (
	DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExportStateDeleted DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExportState = "deleted"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExportState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExportStateDeleted:
		return true
	}
	return false
}

// Marks this entry as a Durable Object export.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExportType string

const (
	DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExportTypeDurableObject DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExportType = "durable-object"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExportType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectDeletedExportTypeDurableObject:
		return true
	}
	return false
}

// A `renamed` tombstone: rewrites the provisioned namespace's class name from this
// map key to `renamed_to`. The source class may stay in code during the rollout
// window (an info notice is emitted). `storage`, `transferred_to` and
// `transfer_from` are not allowed.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExport struct {
	// Tombstone that renames the namespace's class.
	State DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExportState `json:"state" api:"required"`
	// Marks this entry as a Durable Object export.
	Type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExportType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExportJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExportJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExport]
type dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExportJSON struct {
	State       apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExport) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExportJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExport) implementsDispatchNamespaceScriptSettingGetResponseExport() {
}

// Tombstone that renames the namespace's class.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExportState string

const (
	DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExportStateRenamed DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExportState = "renamed"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExportState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExportStateRenamed:
		return true
	}
	return false
}

// Marks this entry as a Durable Object export.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExportType string

const (
	DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExportTypeDurableObject DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExportType = "durable-object"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExportType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectRenamedExportTypeDurableObject:
		return true
	}
	return false
}

// A `transferred` tombstone (source side of a two-phase transfer): hands ownership
// of the provisioned namespace to another script in the same account, named by
// `transferred_to`. The target must have already deployed a matching
// `expecting-transfer` entry. The source class may stay in code during the rollout
// window (an info notice is emitted). `storage`, `renamed_to` and `transfer_from`
// are not allowed.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExport struct {
	// Tombstone that transfers the namespace to another script.
	State DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExportState `json:"state" api:"required"`
	// Marks this entry as a Durable Object export.
	Type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExportType `json:"type" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExportJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExportJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExport]
type dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExportJSON struct {
	State       apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExport) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExportJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExport) implementsDispatchNamespaceScriptSettingGetResponseExport() {
}

// Tombstone that transfers the namespace to another script.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExportState string

const (
	DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExportStateTransferred DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExportState = "transferred"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExportState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExportStateTransferred:
		return true
	}
	return false
}

// Marks this entry as a Durable Object export.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExportType string

const (
	DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExportTypeDurableObject DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExportType = "durable-object"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExportType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectTransferredExportTypeDurableObject:
		return true
	}
	return false
}

// The target side of a two-phase transfer (`state: expecting-transfer`). Declares
// that this script expects to receive a namespace for this class from the
// `transfer_from` script. This is a live entry, not a tombstone: bindings resolve
// through the source's namespace until the source commits with a `transferred`
// tombstone. `storage` and `transfer_from` are required; `renamed_to` and
// `transferred_to` are not allowed.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExport struct {
	// Target side of a two-phase transfer.
	State DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportState `json:"state" api:"required"`
	// Durable Object storage backend. `sqlite` is the recommended (and only) backend
	// for new namespaces. `legacy-kv` is accepted only for a class whose namespace
	// already exists as KV-backed; the `exports` flow never provisions a new
	// `legacy-kv` namespace.
	Storage DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportStorage `json:"storage" api:"required"`
	// The source script name to receive the namespace from. Must be in the same
	// account and dispatch-namespace context. Present on reads for
	// `expecting-transfer` entries.
	TransferFrom string `json:"transfer_from" api:"required"`
	// Marks this entry as a Durable Object export.
	Type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportType `json:"type" api:"required"`
	// Name of the container (declared in the upload's `metadata.containers`) that
	// backs this Durable Object once the transfer settles. Valid only on live entries.
	Container string                                                                                          `json:"container"`
	JSON      dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExport]
type dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportJSON struct {
	State        apijson.Field
	Storage      apijson.Field
	TransferFrom apijson.Field
	Type         apijson.Field
	Container    apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExport) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExport) implementsDispatchNamespaceScriptSettingGetResponseExport() {
}

// Target side of a two-phase transfer.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportState string

const (
	DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportStateExpectingTransfer DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportState = "expecting-transfer"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportStateExpectingTransfer:
		return true
	}
	return false
}

// Durable Object storage backend. `sqlite` is the recommended (and only) backend
// for new namespaces. `legacy-kv` is accepted only for a class whose namespace
// already exists as KV-backed; the `exports` flow never provisions a new
// `legacy-kv` namespace.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportStorage string

const (
	DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportStorageSqlite   DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportStorage = "sqlite"
	DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportStorageLegacyKV DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportStorage = "legacy-kv"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportStorage) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportStorageSqlite, DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportStorageLegacyKV:
		return true
	}
	return false
}

// Marks this entry as a Durable Object export.
type DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportType string

const (
	DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportTypeDurableObject DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportType = "durable-object"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsWorkersDurableObjectExpectingTransferExportTypeDurableObject:
		return true
	}
	return false
}

// Marks this entry as a Worker entrypoint export.
type DispatchNamespaceScriptSettingGetResponseExportsType string

const (
	DispatchNamespaceScriptSettingGetResponseExportsTypeWorker        DispatchNamespaceScriptSettingGetResponseExportsType = "worker"
	DispatchNamespaceScriptSettingGetResponseExportsTypeDurableObject DispatchNamespaceScriptSettingGetResponseExportsType = "durable-object"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsTypeWorker, DispatchNamespaceScriptSettingGetResponseExportsTypeDurableObject:
		return true
	}
	return false
}

// Live export. May be omitted; defaults to `created`.
type DispatchNamespaceScriptSettingGetResponseExportsState string

const (
	DispatchNamespaceScriptSettingGetResponseExportsStateCreated           DispatchNamespaceScriptSettingGetResponseExportsState = "created"
	DispatchNamespaceScriptSettingGetResponseExportsStateDeleted           DispatchNamespaceScriptSettingGetResponseExportsState = "deleted"
	DispatchNamespaceScriptSettingGetResponseExportsStateRenamed           DispatchNamespaceScriptSettingGetResponseExportsState = "renamed"
	DispatchNamespaceScriptSettingGetResponseExportsStateTransferred       DispatchNamespaceScriptSettingGetResponseExportsState = "transferred"
	DispatchNamespaceScriptSettingGetResponseExportsStateExpectingTransfer DispatchNamespaceScriptSettingGetResponseExportsState = "expecting-transfer"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsStateCreated, DispatchNamespaceScriptSettingGetResponseExportsStateDeleted, DispatchNamespaceScriptSettingGetResponseExportsStateRenamed, DispatchNamespaceScriptSettingGetResponseExportsStateTransferred, DispatchNamespaceScriptSettingGetResponseExportsStateExpectingTransfer:
		return true
	}
	return false
}

// Durable Object storage backend. `sqlite` is the recommended (and only) backend
// for new namespaces. `legacy-kv` is accepted only for a class whose namespace
// already exists as KV-backed; the `exports` flow never provisions a new
// `legacy-kv` namespace.
type DispatchNamespaceScriptSettingGetResponseExportsStorage string

const (
	DispatchNamespaceScriptSettingGetResponseExportsStorageSqlite   DispatchNamespaceScriptSettingGetResponseExportsStorage = "sqlite"
	DispatchNamespaceScriptSettingGetResponseExportsStorageLegacyKV DispatchNamespaceScriptSettingGetResponseExportsStorage = "legacy-kv"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsStorage) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsStorageSqlite, DispatchNamespaceScriptSettingGetResponseExportsStorageLegacyKV:
		return true
	}
	return false
}

// Summary of the declarative exports reconciliation that ran on this upload.
// Populated only when the uploaded metadata included an `exports` block. Durable
// Object entries drive reconciliation; `type: worker` entries do not contribute to
// this summary.
type DispatchNamespaceScriptSettingGetResponseExportsReconciliation struct {
	// Class names for which a new namespace was provisioned.
	Created []string `json:"created" api:"required"`
	// Class names whose namespace was deleted by a `deleted` tombstone.
	Deleted []string `json:"deleted" api:"required"`
	// Non-blocking info entries (stale tombstones, tombstone applied with class still
	// in code). See `exports_reconciliation_info`.
	Info []DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfo `json:"info" api:"required"`
	// Source class names whose tombstone entry is now stale and safe to delete from
	// `exports` (no remaining referencing scripts).
	RemovableEntries []string `json:"removable_entries" api:"required"`
	// Applied `renamed` tombstones.
	Renamed []DispatchNamespaceScriptSettingGetResponseExportsReconciliationRenamed `json:"renamed" api:"required"`
	// Phase-1 transfer hints recorded on the target side.
	TransferPending []DispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferPending `json:"transfer_pending" api:"required"`
	// Committed `transferred` tombstones (phase-2).
	Transferred []DispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferred `json:"transferred" api:"required"`
	// Class names whose provisioned namespace was mutated in place.
	Updated []string `json:"updated" api:"required"`
	// Non-blocking warnings. See `exports_reconciliation_warning`.
	Warnings []DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarning `json:"warnings" api:"required"`
	JSON     dispatchNamespaceScriptSettingGetResponseExportsReconciliationJSON      `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseExportsReconciliationJSON contains the
// JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseExportsReconciliation]
type dispatchNamespaceScriptSettingGetResponseExportsReconciliationJSON struct {
	Created          apijson.Field
	Deleted          apijson.Field
	Info             apijson.Field
	RemovableEntries apijson.Field
	Renamed          apijson.Field
	TransferPending  apijson.Field
	Transferred      apijson.Field
	Updated          apijson.Field
	Warnings         apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseExportsReconciliation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseExportsReconciliationJSON) RawJSON() string {
	return r.raw
}

// A non-blocking reconciliation info entry. Emitted for stale tombstones (a no-op
// on this deploy) and for tombstones applied with the source class still in code
// (the supported zero-downtime rollout pattern).
type DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfo struct {
	// The class name the info entry is about.
	Class string `json:"class" api:"required"`
	// Human-readable explanation.
	Message string `json:"message" api:"required"`
	// Stable, machine-readable tag identifying which reconciliation scenario produced
	// an error, warning, or info entry. Clients may branch on this value instead of
	// parsing `message`.
	Scenario DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario `json:"scenario" api:"required"`
	// The provisioned namespace the entry relates to, when applicable.
	NamespaceID string `json:"namespace_id" format:"uuid"`
	// Other Workers in the account that still bind to the affected class. Advisory:
	// while non-empty the tombstone is not yet safe to remove — redeploy these Workers
	// with bindings re-pointed first.
	ReferencingScripts []string                                                               `json:"referencing_scripts"`
	JSON               dispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoJSON contains
// the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfo]
type dispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoJSON struct {
	Class              apijson.Field
	Message            apijson.Field
	Scenario           apijson.Field
	NamespaceID        apijson.Field
	ReferencingScripts apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfo) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoJSON) RawJSON() string {
	return r.raw
}

// Stable, machine-readable tag identifying which reconciliation scenario produced
// an error, warning, or info entry. Clients may branch on this value instead of
// parsing `message`.
type DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario string

const (
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioCodeClassNotInExports                     DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "code_class_not_in_exports"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioProvisionedClassMissingFromConfig         DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "provisioned_class_missing_from_config"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioConfigExportNotInCode                     DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "config_export_not_in_code"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioConfigReferencesNonexistentClass          DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "config_references_nonexistent_class"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioOrphanedProvisionedNamespace              DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "orphaned_provisioned_namespace"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioStorageTypeMismatch                       DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "storage_type_mismatch"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioFreeTierRequiresSqlite                    DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "free_tier_requires_sqlite"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioInvalidExport                             DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "invalid_export"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTombstoneDeleteClassStillInCode           DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "tombstone_delete_class_still_in_code"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTombstoneDeleteBlockedByExternalBindings  DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "tombstone_delete_blocked_by_external_bindings"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTombstoneRenamedToOccupied                DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "tombstone_renamed_to_occupied"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTransferredPendingNotFound                DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "transferred_pending_not_found"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTransferredTargetMissing                  DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "transferred_target_missing"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTransferredTargetMismatch                 DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "transferred_target_mismatch"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioPhaseOneTransferSourceMissing             DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "phase_one_transfer_source_missing"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioPhaseOneTransferSourceNamespaceMissing    DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "phase_one_transfer_source_namespace_missing"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioPhaseOneTransferTargetClassProvisioned    DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "phase_one_transfer_target_class_provisioned"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioPhaseOneTransferAfterCommitMismatch       DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "phase_one_transfer_after_commit_mismatch"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioPhaseOneTransferDuplicate                 DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "phase_one_transfer_duplicate"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioPhaseOneTransferTargetInDispatchNamespace DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "phase_one_transfer_target_in_dispatch_namespace"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioPhaseOneTransferSourceInDispatchNamespace DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "phase_one_transfer_source_in_dispatch_namespace"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTransferredSourceInDispatchNamespace      DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "transferred_source_in_dispatch_namespace"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTransferredTargetInDispatchNamespace      DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "transferred_target_in_dispatch_namespace"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioContainerUndeclaredReference              DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "container_undeclared_reference"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioContainerClassNotDurableObject            DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "container_class_not_durable_object"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioContainerWiringInconsistent               DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "container_wiring_inconsistent"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioContainerMultipleDurableObjects           DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "container_multiple_durable_objects"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTransferContainerParityMismatch           DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "transfer_container_parity_mismatch"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTransferContainerParityMismatchOnCommit   DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "transfer_container_parity_mismatch_on_commit"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTombstoneClassStillInCode                 DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "tombstone_class_still_in_code"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioStaleTombstone                            DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "stale_tombstone"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTransferReceiveAlreadyApplied             DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "transfer_receive_already_applied"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTransferReceiveCleanupComplete            DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario = "transfer_receive_cleanup_complete"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenario) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioCodeClassNotInExports, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioProvisionedClassMissingFromConfig, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioConfigExportNotInCode, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioConfigReferencesNonexistentClass, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioOrphanedProvisionedNamespace, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioStorageTypeMismatch, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioFreeTierRequiresSqlite, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioInvalidExport, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTombstoneDeleteClassStillInCode, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTombstoneDeleteBlockedByExternalBindings, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTombstoneRenamedToOccupied, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTransferredPendingNotFound, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTransferredTargetMissing, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTransferredTargetMismatch, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioPhaseOneTransferSourceMissing, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioPhaseOneTransferSourceNamespaceMissing, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioPhaseOneTransferTargetClassProvisioned, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioPhaseOneTransferAfterCommitMismatch, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioPhaseOneTransferDuplicate, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioPhaseOneTransferTargetInDispatchNamespace, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioPhaseOneTransferSourceInDispatchNamespace, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTransferredSourceInDispatchNamespace, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTransferredTargetInDispatchNamespace, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioContainerUndeclaredReference, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioContainerClassNotDurableObject, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioContainerWiringInconsistent, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioContainerMultipleDurableObjects, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTransferContainerParityMismatch, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTransferContainerParityMismatchOnCommit, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTombstoneClassStillInCode, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioStaleTombstone, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTransferReceiveAlreadyApplied, DispatchNamespaceScriptSettingGetResponseExportsReconciliationInfoScenarioTransferReceiveCleanupComplete:
		return true
	}
	return false
}

// A single applied `renamed` tombstone.
type DispatchNamespaceScriptSettingGetResponseExportsReconciliationRenamed struct {
	// The original (source) class name.
	From string `json:"from" api:"required"`
	// The new class name (`renamed_to`).
	To   string                                                                    `json:"to" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseExportsReconciliationRenamedJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseExportsReconciliationRenamedJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseExportsReconciliationRenamed]
type dispatchNamespaceScriptSettingGetResponseExportsReconciliationRenamedJSON struct {
	From        apijson.Field
	To          apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseExportsReconciliationRenamed) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseExportsReconciliationRenamedJSON) RawJSON() string {
	return r.raw
}

// A single phase-1 transfer hint recorded on the target side (a live
// `expecting-transfer` entry).
type DispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferPending struct {
	// The target-side class name awaiting transfer.
	Class string `json:"class" api:"required"`
	// The source script the namespace will be transferred from.
	From string                                                                            `json:"from" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferPendingJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferPendingJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferPending]
type dispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferPendingJSON struct {
	Class       apijson.Field
	From        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferPending) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferPendingJSON) RawJSON() string {
	return r.raw
}

// A single committed `transferred` tombstone (phase-2 commit).
type DispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferred struct {
	// The source class name that was transferred.
	Class string `json:"class" api:"required"`
	// The transfer phase. Currently always `committed`.
	Phase DispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferredPhase `json:"phase" api:"required"`
	// The destination script that now owns the namespace.
	To   string                                                                        `json:"to" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferredJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferredJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferred]
type dispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferredJSON struct {
	Class       apijson.Field
	Phase       apijson.Field
	To          apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferred) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferredJSON) RawJSON() string {
	return r.raw
}

// The transfer phase. Currently always `committed`.
type DispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferredPhase string

const (
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferredPhaseCommitted DispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferredPhase = "committed"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferredPhase) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsReconciliationTransferredPhaseCommitted:
		return true
	}
	return false
}

// A non-blocking reconciliation warning. Reserved: no scenario populates this
// array today (`code_class_not_in_exports` is surfaced as info and
// `provisioned_class_missing_from_config` is a hard error). Clients should still
// surface any entries that appear.
type DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarning struct {
	// The class name the warning is about.
	Class string `json:"class" api:"required"`
	// Human-readable explanation of the warning.
	Message string `json:"message" api:"required"`
	// Stable, machine-readable tag identifying which reconciliation scenario produced
	// an error, warning, or info entry. Clients may branch on this value instead of
	// parsing `message`.
	Scenario DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario `json:"scenario" api:"required"`
	// The provisioned namespace the warning relates to, when applicable.
	NamespaceID string                                                                    `json:"namespace_id" format:"uuid"`
	JSON        dispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarning]
type dispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningJSON struct {
	Class       apijson.Field
	Message     apijson.Field
	Scenario    apijson.Field
	NamespaceID apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarning) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningJSON) RawJSON() string {
	return r.raw
}

// Stable, machine-readable tag identifying which reconciliation scenario produced
// an error, warning, or info entry. Clients may branch on this value instead of
// parsing `message`.
type DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario string

const (
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioCodeClassNotInExports                     DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "code_class_not_in_exports"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioProvisionedClassMissingFromConfig         DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "provisioned_class_missing_from_config"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioConfigExportNotInCode                     DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "config_export_not_in_code"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioConfigReferencesNonexistentClass          DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "config_references_nonexistent_class"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioOrphanedProvisionedNamespace              DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "orphaned_provisioned_namespace"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioStorageTypeMismatch                       DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "storage_type_mismatch"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioFreeTierRequiresSqlite                    DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "free_tier_requires_sqlite"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioInvalidExport                             DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "invalid_export"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTombstoneDeleteClassStillInCode           DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "tombstone_delete_class_still_in_code"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTombstoneDeleteBlockedByExternalBindings  DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "tombstone_delete_blocked_by_external_bindings"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTombstoneRenamedToOccupied                DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "tombstone_renamed_to_occupied"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTransferredPendingNotFound                DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "transferred_pending_not_found"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTransferredTargetMissing                  DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "transferred_target_missing"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTransferredTargetMismatch                 DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "transferred_target_mismatch"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioPhaseOneTransferSourceMissing             DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "phase_one_transfer_source_missing"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioPhaseOneTransferSourceNamespaceMissing    DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "phase_one_transfer_source_namespace_missing"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioPhaseOneTransferTargetClassProvisioned    DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "phase_one_transfer_target_class_provisioned"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioPhaseOneTransferAfterCommitMismatch       DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "phase_one_transfer_after_commit_mismatch"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioPhaseOneTransferDuplicate                 DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "phase_one_transfer_duplicate"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioPhaseOneTransferTargetInDispatchNamespace DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "phase_one_transfer_target_in_dispatch_namespace"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioPhaseOneTransferSourceInDispatchNamespace DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "phase_one_transfer_source_in_dispatch_namespace"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTransferredSourceInDispatchNamespace      DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "transferred_source_in_dispatch_namespace"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTransferredTargetInDispatchNamespace      DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "transferred_target_in_dispatch_namespace"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioContainerUndeclaredReference              DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "container_undeclared_reference"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioContainerClassNotDurableObject            DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "container_class_not_durable_object"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioContainerWiringInconsistent               DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "container_wiring_inconsistent"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioContainerMultipleDurableObjects           DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "container_multiple_durable_objects"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTransferContainerParityMismatch           DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "transfer_container_parity_mismatch"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTransferContainerParityMismatchOnCommit   DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "transfer_container_parity_mismatch_on_commit"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTombstoneClassStillInCode                 DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "tombstone_class_still_in_code"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioStaleTombstone                            DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "stale_tombstone"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTransferReceiveAlreadyApplied             DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "transfer_receive_already_applied"
	DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTransferReceiveCleanupComplete            DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario = "transfer_receive_cleanup_complete"
)

func (r DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenario) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioCodeClassNotInExports, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioProvisionedClassMissingFromConfig, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioConfigExportNotInCode, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioConfigReferencesNonexistentClass, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioOrphanedProvisionedNamespace, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioStorageTypeMismatch, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioFreeTierRequiresSqlite, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioInvalidExport, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTombstoneDeleteClassStillInCode, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTombstoneDeleteBlockedByExternalBindings, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTombstoneRenamedToOccupied, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTransferredPendingNotFound, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTransferredTargetMissing, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTransferredTargetMismatch, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioPhaseOneTransferSourceMissing, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioPhaseOneTransferSourceNamespaceMissing, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioPhaseOneTransferTargetClassProvisioned, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioPhaseOneTransferAfterCommitMismatch, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioPhaseOneTransferDuplicate, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioPhaseOneTransferTargetInDispatchNamespace, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioPhaseOneTransferSourceInDispatchNamespace, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTransferredSourceInDispatchNamespace, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTransferredTargetInDispatchNamespace, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioContainerUndeclaredReference, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioContainerClassNotDurableObject, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioContainerWiringInconsistent, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioContainerMultipleDurableObjects, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTransferContainerParityMismatch, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTransferContainerParityMismatchOnCommit, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTombstoneClassStillInCode, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioStaleTombstone, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTransferReceiveAlreadyApplied, DispatchNamespaceScriptSettingGetResponseExportsReconciliationWarningsScenarioTransferReceiveCleanupComplete:
		return true
	}
	return false
}

// Limits to apply for this Worker.
type DispatchNamespaceScriptSettingGetResponseLimits struct {
	// The amount of CPU time this Worker can use in milliseconds.
	CPUMs int64 `json:"cpu_ms"`
	// The number of subrequests this Worker can make per request.
	Subrequests int64                                               `json:"subrequests"`
	JSON        dispatchNamespaceScriptSettingGetResponseLimitsJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseLimitsJSON contains the JSON metadata
// for the struct [DispatchNamespaceScriptSettingGetResponseLimits]
type dispatchNamespaceScriptSettingGetResponseLimitsJSON struct {
	CPUMs       apijson.Field
	Subrequests apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseLimits) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseLimitsJSON) RawJSON() string {
	return r.raw
}

// Migrations to apply for Durable Objects associated with this Worker.
type DispatchNamespaceScriptSettingGetResponseMigrations struct {
	// This field can have the runtime type of [[]string].
	DeletedClasses interface{} `json:"deleted_classes"`
	// This field can have the runtime type of [[]string].
	NewClasses interface{} `json:"new_classes"`
	// This field can have the runtime type of [[]string].
	NewSqliteClasses interface{} `json:"new_sqlite_classes"`
	// This field can have the runtime type of
	// [[]workers.SingleStepMigrationRenamedClass].
	RenamedClasses interface{} `json:"renamed_classes"`
	// This field can have the runtime type of [[]workers.MigrationStep].
	Steps interface{} `json:"steps"`
	// This field can have the runtime type of
	// [[]workers.SingleStepMigrationTransferredClass].
	TransferredClasses interface{}                                             `json:"transferred_classes"`
	JSON               dispatchNamespaceScriptSettingGetResponseMigrationsJSON `json:"-"`
	union              DispatchNamespaceScriptSettingGetResponseMigrationsUnion
}

// dispatchNamespaceScriptSettingGetResponseMigrationsJSON contains the JSON
// metadata for the struct [DispatchNamespaceScriptSettingGetResponseMigrations]
type dispatchNamespaceScriptSettingGetResponseMigrationsJSON struct {
	DeletedClasses     apijson.Field
	NewClasses         apijson.Field
	NewSqliteClasses   apijson.Field
	RenamedClasses     apijson.Field
	Steps              apijson.Field
	TransferredClasses apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r dispatchNamespaceScriptSettingGetResponseMigrationsJSON) RawJSON() string {
	return r.raw
}

func (r *DispatchNamespaceScriptSettingGetResponseMigrations) UnmarshalJSON(data []byte) (err error) {
	*r = DispatchNamespaceScriptSettingGetResponseMigrations{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [DispatchNamespaceScriptSettingGetResponseMigrationsUnion]
// interface which you can cast to the specific types for more type safety.
//
// Possible runtime types of the union are [workers.SingleStepMigration],
// [DispatchNamespaceScriptSettingGetResponseMigrationsWorkersMultipleStepMigrations].
func (r DispatchNamespaceScriptSettingGetResponseMigrations) AsUnion() DispatchNamespaceScriptSettingGetResponseMigrationsUnion {
	return r.union
}

// Migrations to apply for Durable Objects associated with this Worker.
//
// Union satisfied by [workers.SingleStepMigration] or
// [DispatchNamespaceScriptSettingGetResponseMigrationsWorkersMultipleStepMigrations].
type DispatchNamespaceScriptSettingGetResponseMigrationsUnion interface {
	ImplementsDispatchNamespaceScriptSettingGetResponseMigrations()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*DispatchNamespaceScriptSettingGetResponseMigrationsUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(workers.SingleStepMigration{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DispatchNamespaceScriptSettingGetResponseMigrationsWorkersMultipleStepMigrations{}),
		},
	)
}

type DispatchNamespaceScriptSettingGetResponseMigrationsWorkersMultipleStepMigrations struct {
	JSON dispatchNamespaceScriptSettingGetResponseMigrationsWorkersMultipleStepMigrationsJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseMigrationsWorkersMultipleStepMigrationsJSON
// contains the JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseMigrationsWorkersMultipleStepMigrations]
type dispatchNamespaceScriptSettingGetResponseMigrationsWorkersMultipleStepMigrationsJSON struct {
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseMigrationsWorkersMultipleStepMigrations) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseMigrationsWorkersMultipleStepMigrationsJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponseMigrationsWorkersMultipleStepMigrations) ImplementsDispatchNamespaceScriptSettingGetResponseMigrations() {
}

// Observability settings for the Worker.
type DispatchNamespaceScriptSettingGetResponseObservability struct {
	// Whether observability is enabled for the Worker.
	Enabled bool `json:"enabled" api:"required"`
	// Agents observability settings for the Worker.
	Agents DispatchNamespaceScriptSettingGetResponseObservabilityAgents `json:"agents" api:"nullable"`
	// The sampling rate for incoming requests. From 0 to 1 (1 = 100%, 0.1 = 10%).
	// Default is 1.
	HeadSamplingRate float64 `json:"head_sampling_rate" api:"nullable"`
	// Real-time Issues settings for the Worker.
	Issues DispatchNamespaceScriptSettingGetResponseObservabilityIssues `json:"issues" api:"nullable"`
	// Log settings for the Worker.
	Logs DispatchNamespaceScriptSettingGetResponseObservabilityLogs `json:"logs" api:"nullable"`
	// Whether query strings are removed from request URLs in logs and traces.
	RedactQueryString bool `json:"redact_query_string"`
	// Trace settings for the Worker.
	Traces DispatchNamespaceScriptSettingGetResponseObservabilityTraces `json:"traces" api:"nullable"`
	JSON   dispatchNamespaceScriptSettingGetResponseObservabilityJSON   `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseObservabilityJSON contains the JSON
// metadata for the struct [DispatchNamespaceScriptSettingGetResponseObservability]
type dispatchNamespaceScriptSettingGetResponseObservabilityJSON struct {
	Enabled           apijson.Field
	Agents            apijson.Field
	HeadSamplingRate  apijson.Field
	Issues            apijson.Field
	Logs              apijson.Field
	RedactQueryString apijson.Field
	Traces            apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseObservability) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseObservabilityJSON) RawJSON() string {
	return r.raw
}

// Agents observability settings for the Worker.
type DispatchNamespaceScriptSettingGetResponseObservabilityAgents struct {
	// Whether Agents observability is enabled for the Worker.
	Enabled bool `json:"enabled"`
	// The sampling rate for Agents observability. From 0 to 1 (1 = 100%, 0.1 = 10%).
	// Defaults to the root head_sampling_rate.
	HeadSamplingRate float64 `json:"head_sampling_rate" api:"nullable"`
	// Whether Agents observability data is persisted for the Worker.
	Persist bool                                                             `json:"persist"`
	JSON    dispatchNamespaceScriptSettingGetResponseObservabilityAgentsJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseObservabilityAgentsJSON contains the
// JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseObservabilityAgents]
type dispatchNamespaceScriptSettingGetResponseObservabilityAgentsJSON struct {
	Enabled          apijson.Field
	HeadSamplingRate apijson.Field
	Persist          apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseObservabilityAgents) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseObservabilityAgentsJSON) RawJSON() string {
	return r.raw
}

// Real-time Issues settings for the Worker.
type DispatchNamespaceScriptSettingGetResponseObservabilityIssues struct {
	// Whether real-time Issues are enabled for the Worker.
	Enabled bool                                                             `json:"enabled"`
	JSON    dispatchNamespaceScriptSettingGetResponseObservabilityIssuesJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseObservabilityIssuesJSON contains the
// JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseObservabilityIssues]
type dispatchNamespaceScriptSettingGetResponseObservabilityIssuesJSON struct {
	Enabled     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseObservabilityIssues) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseObservabilityIssuesJSON) RawJSON() string {
	return r.raw
}

// Log settings for the Worker.
type DispatchNamespaceScriptSettingGetResponseObservabilityLogs struct {
	// Whether logs are enabled for the Worker.
	Enabled bool `json:"enabled" api:"required"`
	// Whether
	// [invocation logs](https://developers.cloudflare.com/workers/observability/logs/workers-logs/#invocation-logs)
	// are enabled for the Worker.
	InvocationLogs bool `json:"invocation_logs" api:"required"`
	// A list of destinations where logs will be exported to.
	Destinations []string `json:"destinations"`
	// The sampling rate for logs. From 0 to 1 (1 = 100%, 0.1 = 10%). Default is 1.
	HeadSamplingRate float64 `json:"head_sampling_rate" api:"nullable"`
	// Whether log persistence is enabled for the Worker.
	Persist bool                                                           `json:"persist"`
	JSON    dispatchNamespaceScriptSettingGetResponseObservabilityLogsJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseObservabilityLogsJSON contains the JSON
// metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseObservabilityLogs]
type dispatchNamespaceScriptSettingGetResponseObservabilityLogsJSON struct {
	Enabled          apijson.Field
	InvocationLogs   apijson.Field
	Destinations     apijson.Field
	HeadSamplingRate apijson.Field
	Persist          apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseObservabilityLogs) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseObservabilityLogsJSON) RawJSON() string {
	return r.raw
}

// Trace settings for the Worker.
type DispatchNamespaceScriptSettingGetResponseObservabilityTraces struct {
	// A list of destinations where traces will be exported to.
	Destinations []string `json:"destinations"`
	// Whether traces are enabled for the Worker.
	Enabled bool `json:"enabled"`
	// The sampling rate for traces. From 0 to 1 (1 = 100%, 0.1 = 10%). Default is 1.
	HeadSamplingRate float64 `json:"head_sampling_rate" api:"nullable"`
	// Whether trace persistence is enabled for the Worker.
	Persist bool `json:"persist"`
	// Controls how inbound trace context (traceparent/tracestate) headers on incoming
	// requests are handled. "authenticated" honors inbound trace context only when
	// accompanied by a valid trace auth token. "accept" unconditionally accepts
	// inbound trace context. Requires the trace propagation feature to be enabled.
	// Returns null when the trace propagation feature is not enabled for the account.
	PropagationPolicy DispatchNamespaceScriptSettingGetResponseObservabilityTracesPropagationPolicy `json:"propagation_policy" api:"nullable"`
	JSON              dispatchNamespaceScriptSettingGetResponseObservabilityTracesJSON              `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseObservabilityTracesJSON contains the
// JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseObservabilityTraces]
type dispatchNamespaceScriptSettingGetResponseObservabilityTracesJSON struct {
	Destinations      apijson.Field
	Enabled           apijson.Field
	HeadSamplingRate  apijson.Field
	Persist           apijson.Field
	PropagationPolicy apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseObservabilityTraces) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseObservabilityTracesJSON) RawJSON() string {
	return r.raw
}

// Controls how inbound trace context (traceparent/tracestate) headers on incoming
// requests are handled. "authenticated" honors inbound trace context only when
// accompanied by a valid trace auth token. "accept" unconditionally accepts
// inbound trace context. Requires the trace propagation feature to be enabled.
// Returns null when the trace propagation feature is not enabled for the account.
type DispatchNamespaceScriptSettingGetResponseObservabilityTracesPropagationPolicy string

const (
	DispatchNamespaceScriptSettingGetResponseObservabilityTracesPropagationPolicyAuthenticated DispatchNamespaceScriptSettingGetResponseObservabilityTracesPropagationPolicy = "authenticated"
	DispatchNamespaceScriptSettingGetResponseObservabilityTracesPropagationPolicyAccept        DispatchNamespaceScriptSettingGetResponseObservabilityTracesPropagationPolicy = "accept"
)

func (r DispatchNamespaceScriptSettingGetResponseObservabilityTracesPropagationPolicy) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseObservabilityTracesPropagationPolicyAuthenticated, DispatchNamespaceScriptSettingGetResponseObservabilityTracesPropagationPolicyAccept:
		return true
	}
	return false
}

// Configuration for
// [Smart Placement](https://developers.cloudflare.com/workers/configuration/smart-placement).
// Specify mode='smart' for Smart Placement, or one of region/hostname/host.
type DispatchNamespaceScriptSettingGetResponsePlacement struct {
	// TCP host and port for targeted placement.
	Host string `json:"host"`
	// HTTP hostname for targeted placement.
	Hostname string `json:"hostname"`
	// Enables
	// [Smart Placement](https://developers.cloudflare.com/workers/configuration/smart-placement).
	Mode DispatchNamespaceScriptSettingGetResponsePlacementModeMode `json:"mode"`
	// Cloud region for targeted placement in format 'provider:region'.
	Region string `json:"region"`
	// This field can have the runtime type of
	// [[]DispatchNamespaceScriptSettingGetResponsePlacementObjectTarget].
	Target interface{}                                            `json:"target"`
	JSON   dispatchNamespaceScriptSettingGetResponsePlacementJSON `json:"-"`
	union  DispatchNamespaceScriptSettingGetResponsePlacementUnion
}

// dispatchNamespaceScriptSettingGetResponsePlacementJSON contains the JSON
// metadata for the struct [DispatchNamespaceScriptSettingGetResponsePlacement]
type dispatchNamespaceScriptSettingGetResponsePlacementJSON struct {
	Host        apijson.Field
	Hostname    apijson.Field
	Mode        apijson.Field
	Region      apijson.Field
	Target      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r dispatchNamespaceScriptSettingGetResponsePlacementJSON) RawJSON() string {
	return r.raw
}

func (r *DispatchNamespaceScriptSettingGetResponsePlacement) UnmarshalJSON(data []byte) (err error) {
	*r = DispatchNamespaceScriptSettingGetResponsePlacement{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [DispatchNamespaceScriptSettingGetResponsePlacementUnion]
// interface which you can cast to the specific types for more type safety.
//
// Possible runtime types of the union are
// [DispatchNamespaceScriptSettingGetResponsePlacementMode],
// [DispatchNamespaceScriptSettingGetResponsePlacementRegion],
// [DispatchNamespaceScriptSettingGetResponsePlacementHostname],
// [DispatchNamespaceScriptSettingGetResponsePlacementHost],
// [DispatchNamespaceScriptSettingGetResponsePlacementObject],
// [DispatchNamespaceScriptSettingGetResponsePlacementObject],
// [DispatchNamespaceScriptSettingGetResponsePlacementObject],
// [DispatchNamespaceScriptSettingGetResponsePlacementObject].
func (r DispatchNamespaceScriptSettingGetResponsePlacement) AsUnion() DispatchNamespaceScriptSettingGetResponsePlacementUnion {
	return r.union
}

// Configuration for
// [Smart Placement](https://developers.cloudflare.com/workers/configuration/smart-placement).
// Specify mode='smart' for Smart Placement, or one of region/hostname/host.
//
// Union satisfied by [DispatchNamespaceScriptSettingGetResponsePlacementMode],
// [DispatchNamespaceScriptSettingGetResponsePlacementRegion],
// [DispatchNamespaceScriptSettingGetResponsePlacementHostname],
// [DispatchNamespaceScriptSettingGetResponsePlacementHost],
// [DispatchNamespaceScriptSettingGetResponsePlacementObject],
// [DispatchNamespaceScriptSettingGetResponsePlacementObject],
// [DispatchNamespaceScriptSettingGetResponsePlacementObject] or
// [DispatchNamespaceScriptSettingGetResponsePlacementObject].
type DispatchNamespaceScriptSettingGetResponsePlacementUnion interface {
	implementsDispatchNamespaceScriptSettingGetResponsePlacement()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*DispatchNamespaceScriptSettingGetResponsePlacementUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DispatchNamespaceScriptSettingGetResponsePlacementMode{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DispatchNamespaceScriptSettingGetResponsePlacementRegion{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DispatchNamespaceScriptSettingGetResponsePlacementHostname{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DispatchNamespaceScriptSettingGetResponsePlacementHost{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DispatchNamespaceScriptSettingGetResponsePlacementObject{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DispatchNamespaceScriptSettingGetResponsePlacementObject{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DispatchNamespaceScriptSettingGetResponsePlacementObject{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DispatchNamespaceScriptSettingGetResponsePlacementObject{}),
		},
	)
}

type DispatchNamespaceScriptSettingGetResponsePlacementMode struct {
	// Enables
	// [Smart Placement](https://developers.cloudflare.com/workers/configuration/smart-placement).
	Mode DispatchNamespaceScriptSettingGetResponsePlacementModeMode `json:"mode" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponsePlacementModeJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponsePlacementModeJSON contains the JSON
// metadata for the struct [DispatchNamespaceScriptSettingGetResponsePlacementMode]
type dispatchNamespaceScriptSettingGetResponsePlacementModeJSON struct {
	Mode        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponsePlacementMode) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponsePlacementModeJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponsePlacementMode) implementsDispatchNamespaceScriptSettingGetResponsePlacement() {
}

// Enables
// [Smart Placement](https://developers.cloudflare.com/workers/configuration/smart-placement).
type DispatchNamespaceScriptSettingGetResponsePlacementModeMode string

const (
	DispatchNamespaceScriptSettingGetResponsePlacementModeModeSmart DispatchNamespaceScriptSettingGetResponsePlacementModeMode = "smart"
)

func (r DispatchNamespaceScriptSettingGetResponsePlacementModeMode) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponsePlacementModeModeSmart:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetResponsePlacementRegion struct {
	// Cloud region for targeted placement in format 'provider:region'.
	Region string                                                       `json:"region" api:"required"`
	JSON   dispatchNamespaceScriptSettingGetResponsePlacementRegionJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponsePlacementRegionJSON contains the JSON
// metadata for the struct
// [DispatchNamespaceScriptSettingGetResponsePlacementRegion]
type dispatchNamespaceScriptSettingGetResponsePlacementRegionJSON struct {
	Region      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponsePlacementRegion) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponsePlacementRegionJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponsePlacementRegion) implementsDispatchNamespaceScriptSettingGetResponsePlacement() {
}

type DispatchNamespaceScriptSettingGetResponsePlacementHostname struct {
	// HTTP hostname for targeted placement.
	Hostname string                                                         `json:"hostname" api:"required"`
	JSON     dispatchNamespaceScriptSettingGetResponsePlacementHostnameJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponsePlacementHostnameJSON contains the JSON
// metadata for the struct
// [DispatchNamespaceScriptSettingGetResponsePlacementHostname]
type dispatchNamespaceScriptSettingGetResponsePlacementHostnameJSON struct {
	Hostname    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponsePlacementHostname) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponsePlacementHostnameJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponsePlacementHostname) implementsDispatchNamespaceScriptSettingGetResponsePlacement() {
}

type DispatchNamespaceScriptSettingGetResponsePlacementHost struct {
	// TCP host and port for targeted placement.
	Host string                                                     `json:"host" api:"required"`
	JSON dispatchNamespaceScriptSettingGetResponsePlacementHostJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponsePlacementHostJSON contains the JSON
// metadata for the struct [DispatchNamespaceScriptSettingGetResponsePlacementHost]
type dispatchNamespaceScriptSettingGetResponsePlacementHostJSON struct {
	Host        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponsePlacementHost) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponsePlacementHostJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponsePlacementHost) implementsDispatchNamespaceScriptSettingGetResponsePlacement() {
}

type DispatchNamespaceScriptSettingGetResponsePlacementObject struct {
	// Targeted placement mode.
	Mode DispatchNamespaceScriptSettingGetResponsePlacementObjectMode `json:"mode" api:"required"`
	// Cloud region for targeted placement in format 'provider:region'.
	Region string                                                       `json:"region" api:"required"`
	JSON   dispatchNamespaceScriptSettingGetResponsePlacementObjectJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponsePlacementObjectJSON contains the JSON
// metadata for the struct
// [DispatchNamespaceScriptSettingGetResponsePlacementObject]
type dispatchNamespaceScriptSettingGetResponsePlacementObjectJSON struct {
	Mode        apijson.Field
	Region      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponsePlacementObject) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponsePlacementObjectJSON) RawJSON() string {
	return r.raw
}

func (r DispatchNamespaceScriptSettingGetResponsePlacementObject) implementsDispatchNamespaceScriptSettingGetResponsePlacement() {
}

// Targeted placement mode.
type DispatchNamespaceScriptSettingGetResponsePlacementObjectMode string

const (
	DispatchNamespaceScriptSettingGetResponsePlacementObjectModeTargeted DispatchNamespaceScriptSettingGetResponsePlacementObjectMode = "targeted"
)

func (r DispatchNamespaceScriptSettingGetResponsePlacementObjectMode) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponsePlacementObjectModeTargeted:
		return true
	}
	return false
}

// Usage model for the Worker invocations.
type DispatchNamespaceScriptSettingGetResponseUsageModel string

const (
	DispatchNamespaceScriptSettingGetResponseUsageModelStandard DispatchNamespaceScriptSettingGetResponseUsageModel = "standard"
	DispatchNamespaceScriptSettingGetResponseUsageModelBundled  DispatchNamespaceScriptSettingGetResponseUsageModel = "bundled"
	DispatchNamespaceScriptSettingGetResponseUsageModelUnbound  DispatchNamespaceScriptSettingGetResponseUsageModel = "unbound"
)

func (r DispatchNamespaceScriptSettingGetResponseUsageModel) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseUsageModelStandard, DispatchNamespaceScriptSettingGetResponseUsageModelBundled, DispatchNamespaceScriptSettingGetResponseUsageModelUnbound:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParams struct {
	// Identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Script and version settings for Workers for Platforms namespace scripts. Same as
	// script-and-version-settings-item but without annotations, which are not
	// supported for namespace scripts.
	Settings param.Field[DispatchNamespaceScriptSettingEditParamsSettings] `json:"settings"`
}

func (r DispatchNamespaceScriptSettingEditParams) MarshalMultipart() (data []byte, contentType string, err error) {
	buf := bytes.NewBuffer(nil)
	writer := multipart.NewWriter(buf)
	err = apiform.MarshalRootWithJSON(r, writer)
	if err != nil {
		writer.Close()
		return nil, "", err
	}
	err = writer.Close()
	if err != nil {
		return nil, "", err
	}
	return buf.Bytes(), writer.FormDataContentType(), nil
}

// Script and version settings for Workers for Platforms namespace scripts. Same as
// script-and-version-settings-item but without annotations, which are not
// supported for namespace scripts.
type DispatchNamespaceScriptSettingEditParamsSettings struct {
	// List of bindings attached to a Worker. You can find more about bindings on our
	// docs:
	// https://developers.cloudflare.com/workers/configuration/multipart-upload-metadata/#bindings.
	Bindings param.Field[[]DispatchNamespaceScriptSettingEditParamsSettingsBindingUnion] `json:"bindings"`
	// Global CacheW configuration for the Worker. When caching is on, the platform
	// provisions a `cloudflare.app` zone for the Worker. A `type: worker` entry in the
	// `exports` map can override this value for a single entrypoint.
	CacheOptions param.Field[DispatchNamespaceScriptSettingEditParamsSettingsCacheOptions] `json:"cache_options"`
	// Date indicating targeted support in the Workers runtime. Backwards incompatible
	// fixes to the runtime following this date will not affect this Worker.
	CompatibilityDate param.Field[string] `json:"compatibility_date"`
	// Flags that enable or disable certain features in the Workers runtime. Used to
	// enable upcoming features or opt in or out of specific changes not included in a
	// `compatibility_date`.
	CompatibilityFlags param.Field[[]string] `json:"compatibility_flags"`
	// Declarative exports for the Worker. Worker entrypoint entries (`type: worker`)
	// carry cache configuration for that entrypoint.
	Exports param.Field[map[string]DispatchNamespaceScriptSettingEditParamsSettingsExportsUnion] `json:"exports"`
	// Limits to apply for this Worker.
	Limits param.Field[DispatchNamespaceScriptSettingEditParamsSettingsLimits] `json:"limits"`
	// Whether Logpush is turned on for the Worker.
	Logpush param.Field[bool] `json:"logpush"`
	// Migrations to apply for Durable Objects associated with this Worker.
	Migrations param.Field[DispatchNamespaceScriptSettingEditParamsSettingsMigrationsUnion] `json:"migrations"`
	// Observability settings for the Worker.
	Observability param.Field[DispatchNamespaceScriptSettingEditParamsSettingsObservability] `json:"observability"`
	// Configuration for
	// [Smart Placement](https://developers.cloudflare.com/workers/configuration/smart-placement).
	// Specify mode='smart' for Smart Placement, or one of region/hostname/host.
	Placement param.Field[DispatchNamespaceScriptSettingEditParamsSettingsPlacementUnion] `json:"placement"`
	// Tags associated with the Worker.
	Tags param.Field[[]string] `json:"tags"`
	// List of Workers that will consume logs from the attached Worker.
	TailConsumers param.Field[[]workers.ConsumerScriptParam] `json:"tail_consumers"`
	// Usage model for the Worker invocations.
	UsageModel param.Field[DispatchNamespaceScriptSettingEditParamsSettingsUsageModel] `json:"usage_model"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettings) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// A binding to allow the Worker to communicate with resources.
type DispatchNamespaceScriptSettingEditParamsSettingsBinding struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsType] `json:"type" api:"required"`
	// Identifier of the D1 database to bind to.
	//
	// Deprecated: This property has been renamed to `database_id`.
	ID                          param.Field[string]      `json:"id"`
	Algorithm                   param.Field[interface{}] `json:"algorithm"`
	AllowedDestinationAddresses param.Field[interface{}] `json:"allowed_destination_addresses"`
	AllowedSenderAddresses      param.Field[interface{}] `json:"allowed_sender_addresses"`
	// ID of the Flagship app to bind to for feature flag evaluation.
	AppID param.Field[string] `json:"app_id"`
	// R2 bucket to bind to.
	BucketName param.Field[string] `json:"bucket_name"`
	// Identifier of the certificate to bind to.
	CertificateID param.Field[string] `json:"certificate_id"`
	// The exported class name of the Durable Object.
	ClassName param.Field[string] `json:"class_name"`
	// Identifier of the D1 database to bind to.
	DatabaseID param.Field[string] `json:"database_id"`
	// The name of the dataset to bind to.
	Dataset param.Field[string] `json:"dataset"`
	// Destination address for the email.
	DestinationAddress param.Field[string] `json:"destination_address" format:"email"`
	// The dispatch namespace the Durable Object script belongs to.
	DispatchNamespace param.Field[string] `json:"dispatch_namespace"`
	// Entrypoint to invoke on the target Worker.
	Entrypoint param.Field[string] `json:"entrypoint"`
	// The environment of the script_name to bind to.
	Environment param.Field[string] `json:"environment"`
	// Data format of the key.
	// [Learn more](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/importKey#format).
	Format param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsFormat] `json:"format"`
	// Enables Gateway identity for the binding. Requires network_id to be
	// "cf1:network" and cannot be combined with tunnel_id or an explicit
	// "cf1:vnet:<UUID>" network_id.
	Identity param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsIdentity] `json:"identity"`
	// Name of the Vectorize index to bind to.
	IndexName param.Field[string] `json:"index_name"`
	// The user-chosen instance name. Must exist at deploy time. The worker can search,
	// chat, update, and manage items/jobs on this instance.
	InstanceName param.Field[string]      `json:"instance_name"`
	Json         param.Field[interface{}] `json:"json"`
	// The
	// [jurisdiction](https://developers.cloudflare.com/r2/reference/data-location/#jurisdictional-restrictions)
	// of the R2 bucket.
	Jurisdiction param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsJurisdiction] `json:"jurisdiction"`
	// Base64-encoded key data. Required if `format` is "raw", "pkcs8", or "spki".
	KeyBase64 param.Field[string]      `json:"key_base64"`
	KeyJwk    param.Field[interface{}] `json:"key_jwk"`
	// The namespace the instance belongs to. Defaults to "default" if omitted.
	// Customers who don't use namespaces can simply omit this field.
	Namespace param.Field[string] `json:"namespace"`
	// Namespace identifier tag.
	NamespaceID param.Field[string] `json:"namespace_id"`
	// Identifier of the network to bind to. Use "cf1:network" to select the account's
	// default virtual network at runtime, or "cf1:vnet:<UUID>" to select an explicit
	// virtual network in the Worker's account. Mutually exclusive with tunnel_id.
	NetworkID param.Field[string] `json:"network_id"`
	// The old name of the inherited binding. If set, the binding will be renamed from
	// `old_name` to `name` in the new version. If not set, the binding will keep the
	// same name between versions.
	OldName  param.Field[string]      `json:"old_name"`
	Outbound param.Field[interface{}] `json:"outbound"`
	// The name of the file containing the data content. Only accepted for
	// `service worker syntax` Workers.
	Part param.Field[string] `json:"part"`
	// Name of the Pipeline to bind to.
	Pipeline param.Field[string] `json:"pipeline"`
	// Name of the Queue to bind to.
	QueueName param.Field[string] `json:"queue_name"`
	// The script where the Durable Object is defined, if it is external to this
	// Worker.
	ScriptName param.Field[string] `json:"script_name"`
	// Name of the secret in the store.
	SecretName param.Field[string] `json:"secret_name"`
	// Name of Worker to bind to.
	Service param.Field[string] `json:"service"`
	// Identifier of the VPC service to bind to.
	ServiceID param.Field[string]      `json:"service_id"`
	Simple    param.Field[interface{}] `json:"simple"`
	// ID of the store containing the secret.
	StoreID param.Field[string] `json:"store_id"`
	// ID of a K2 stream owned by the account deploying the Worker.
	Stream param.Field[string] `json:"stream"`
	// The text value to use.
	Text param.Field[string] `json:"text"`
	// UUID of the Cloudflare Tunnel to bind to. Mutually exclusive with network_id.
	TunnelID param.Field[string]      `json:"tunnel_id"`
	Usages   param.Field[interface{}] `json:"usages"`
	// Identifier for the version to inherit the binding from. This can be a version
	// ID, or the literal "latest" to inherit from the most recently uploaded version,
	// which may not be the deployed version. Defaults to "latest". Only the Workers
	// API version endpoints under
	// `/accounts/{account_id}/workers/workers/{worker_id}/versions` accept a version
	// ID. Other endpoints, including script upload and script version upload, accept
	// only "latest" and reject a version ID with error 10057.
	VersionID param.Field[string] `json:"version_id"`
	// Name of the Workflow to bind to.
	WorkflowName param.Field[string] `json:"workflow_name"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBinding) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBinding) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// A binding to allow the Worker to communicate with resources.
//
// Satisfied by
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAI],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearch],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearchNamespace],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMessaging],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAnalyticsEngine],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindArtifacts],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAssets],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindBrowser],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindD1],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDataBlob],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDispatchNamespace],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDurableObjectNamespace],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindHyperdrive],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindInherit],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindImages],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindJson],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindKVNamespace],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMedia],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMTLSCertificate],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPlainText],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPipelines],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindK2],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindQueue],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindRatelimit],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2Bucket],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretText],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSendEmail],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindService],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindTextBlob],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVectorize],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVersionMetadata],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretsStoreSecret],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindFlagship],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKey],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkflow],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWasmModule],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCService],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCNetwork],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkerLoader],
// [DispatchNamespaceScriptSettingEditParamsSettingsBinding].
type DispatchNamespaceScriptSettingEditParamsSettingsBindingUnion interface {
	implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion()
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAI struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAIType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAI) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAI) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAIType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAITypeAI DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAIType = "ai"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAIType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAITypeAI:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearch struct {
	// The user-chosen instance name. Must exist at deploy time. The worker can search,
	// chat, update, and manage items/jobs on this instance.
	InstanceName param.Field[string] `json:"instance_name" api:"required"`
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearchType] `json:"type" api:"required"`
	// The namespace the instance belongs to. Defaults to "default" if omitted.
	// Customers who don't use namespaces can simply omit this field.
	Namespace param.Field[string] `json:"namespace"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearch) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearch) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearchType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearchTypeAISearch DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearchType = "ai_search"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearchType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearchTypeAISearch:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearchNamespace struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The user-chosen namespace name. Must exist before deploy -- Wrangler handles
	// auto-creation on deploy failure (R2 bucket pattern). The "default" namespace is
	// auto-created by config-api for new accounts. Grants full access (CRUD + search +
	// chat) to all instances within the namespace.
	Namespace param.Field[string] `json:"namespace" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearchNamespaceType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearchNamespace) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearchNamespace) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearchNamespaceType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearchNamespaceTypeAISearchNamespace DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearchNamespaceType = "ai_search_namespace"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearchNamespaceType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAISearchNamespaceTypeAISearchNamespace:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMessaging struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The Messaging namespace to bind to.
	Namespace param.Field[string] `json:"namespace" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMessagingType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMessaging) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMessaging) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMessagingType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMessagingTypeMessaging DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMessagingType = "messaging"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMessagingType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMessagingTypeMessaging:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAnalyticsEngine struct {
	// The name of the dataset to bind to.
	Dataset param.Field[string] `json:"dataset" api:"required"`
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAnalyticsEngineType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAnalyticsEngine) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAnalyticsEngine) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAnalyticsEngineType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAnalyticsEngineTypeAnalyticsEngine DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAnalyticsEngineType = "analytics_engine"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAnalyticsEngineType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAnalyticsEngineTypeAnalyticsEngine:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindArtifacts struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The Artifacts namespace exposed to the Worker in the Worker's account. Must be
	// 2-63 characters, start with an ASCII alphanumeric character, contain only ASCII
	// alphanumeric characters, dots, underscores, and hyphens, and must not end with a
	// hyphen. The namespace does not need to be created before binding it.
	Namespace param.Field[string] `json:"namespace" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindArtifactsType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindArtifacts) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindArtifacts) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindArtifactsType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindArtifactsTypeArtifacts DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindArtifactsType = "artifacts"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindArtifactsType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindArtifactsTypeArtifacts:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAssets struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAssetsType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAssets) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAssets) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAssetsType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAssetsTypeAssets DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAssetsType = "assets"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAssetsType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindAssetsTypeAssets:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindBrowser struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindBrowserType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindBrowser) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindBrowser) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindBrowserType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindBrowserTypeBrowser DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindBrowserType = "browser"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindBrowserType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindBrowserTypeBrowser:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindD1 struct {
	// Identifier of the D1 database to bind to.
	DatabaseID param.Field[string] `json:"database_id" api:"required"`
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindD1Type] `json:"type" api:"required"`
	// Identifier of the D1 database to bind to.
	//
	// Deprecated: This property has been renamed to `database_id`.
	ID param.Field[string] `json:"id"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindD1) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindD1) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindD1Type string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindD1TypeD1 DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindD1Type = "d1"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindD1Type) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindD1TypeD1:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDataBlob struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The name of the file containing the data content. Only accepted for
	// `service worker syntax` Workers.
	Part param.Field[string] `json:"part" api:"required"`
	// The kind of resource that the binding provides.
	//
	// Deprecated: deprecated
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDataBlobType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDataBlob) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDataBlob) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDataBlobType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDataBlobTypeDataBlob DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDataBlobType = "data_blob"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDataBlobType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDataBlobTypeDataBlob:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDispatchNamespace struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The name of the dispatch namespace.
	Namespace param.Field[string] `json:"namespace" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDispatchNamespaceType] `json:"type" api:"required"`
	// Outbound worker.
	Outbound param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDispatchNamespaceOutbound] `json:"outbound"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDispatchNamespace) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDispatchNamespace) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDispatchNamespaceType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDispatchNamespaceTypeDispatchNamespace DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDispatchNamespaceType = "dispatch_namespace"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDispatchNamespaceType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDispatchNamespaceTypeDispatchNamespace:
		return true
	}
	return false
}

// Outbound worker.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDispatchNamespaceOutbound struct {
	// Pass information from the Dispatch Worker to the Outbound Worker through the
	// parameters.
	Params param.Field[[]DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDispatchNamespaceOutboundParam] `json:"params"`
	// Outbound worker.
	Worker param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDispatchNamespaceOutboundWorker] `json:"worker"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDispatchNamespaceOutbound) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDispatchNamespaceOutboundParam struct {
	// Name of the parameter.
	Name param.Field[string] `json:"name" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDispatchNamespaceOutboundParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Outbound worker.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDispatchNamespaceOutboundWorker struct {
	// Entrypoint to invoke on the outbound worker.
	Entrypoint param.Field[string] `json:"entrypoint"`
	// Environment of the outbound worker.
	Environment param.Field[string] `json:"environment"`
	// Name of the outbound worker.
	Service param.Field[string] `json:"service"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDispatchNamespaceOutboundWorker) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDurableObjectNamespace struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDurableObjectNamespaceType] `json:"type" api:"required"`
	// The exported class name of the Durable Object.
	ClassName param.Field[string] `json:"class_name"`
	// The dispatch namespace the Durable Object script belongs to.
	DispatchNamespace param.Field[string] `json:"dispatch_namespace"`
	// The environment of the script_name to bind to.
	Environment param.Field[string] `json:"environment"`
	// Namespace identifier tag.
	NamespaceID param.Field[string] `json:"namespace_id"`
	// The script where the Durable Object is defined, if it is external to this
	// Worker.
	ScriptName param.Field[string] `json:"script_name"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDurableObjectNamespace) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDurableObjectNamespace) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDurableObjectNamespaceType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDurableObjectNamespaceTypeDurableObjectNamespace DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDurableObjectNamespaceType = "durable_object_namespace"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDurableObjectNamespaceType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindDurableObjectNamespaceTypeDurableObjectNamespace:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindHyperdrive struct {
	// Identifier of the Hyperdrive connection to bind to.
	ID param.Field[string] `json:"id" api:"required"`
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindHyperdriveType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindHyperdrive) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindHyperdrive) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindHyperdriveType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindHyperdriveTypeHyperdrive DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindHyperdriveType = "hyperdrive"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindHyperdriveType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindHyperdriveTypeHyperdrive:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindInherit struct {
	// The name of the inherited binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindInheritType] `json:"type" api:"required"`
	// The old name of the inherited binding. If set, the binding will be renamed from
	// `old_name` to `name` in the new version. If not set, the binding will keep the
	// same name between versions.
	OldName param.Field[string] `json:"old_name"`
	// Identifier for the version to inherit the binding from. This can be a version
	// ID, or the literal "latest" to inherit from the most recently uploaded version,
	// which may not be the deployed version. Defaults to "latest". Only the Workers
	// API version endpoints under
	// `/accounts/{account_id}/workers/workers/{worker_id}/versions` accept a version
	// ID. Other endpoints, including script upload and script version upload, accept
	// only "latest" and reject a version ID with error 10057.
	VersionID param.Field[string] `json:"version_id"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindInherit) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindInherit) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindInheritType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindInheritTypeInherit DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindInheritType = "inherit"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindInheritType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindInheritTypeInherit:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindImages struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindImagesType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindImages) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindImages) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindImagesType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindImagesTypeImages DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindImagesType = "images"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindImagesType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindImagesTypeImages:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindJson struct {
	// JSON data to use.
	Json param.Field[interface{}] `json:"json" api:"required"`
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindJsonType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindJson) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindJson) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindJsonType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindJsonTypeJson DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindJsonType = "json"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindJsonType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindJsonTypeJson:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindKVNamespace struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// Namespace identifier tag.
	NamespaceID param.Field[string] `json:"namespace_id" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindKVNamespaceType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindKVNamespace) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindKVNamespace) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindKVNamespaceType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindKVNamespaceTypeKVNamespace DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindKVNamespaceType = "kv_namespace"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindKVNamespaceType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindKVNamespaceTypeKVNamespace:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMedia struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMediaType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMedia) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMedia) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMediaType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMediaTypeMedia DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMediaType = "media"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMediaType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMediaTypeMedia:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMTLSCertificate struct {
	// Identifier of the certificate to bind to.
	CertificateID param.Field[string] `json:"certificate_id" api:"required"`
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMTLSCertificateType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMTLSCertificate) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMTLSCertificate) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMTLSCertificateType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMTLSCertificateTypeMTLSCertificate DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMTLSCertificateType = "mtls_certificate"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMTLSCertificateType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindMTLSCertificateTypeMTLSCertificate:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPlainText struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The text value to use.
	Text param.Field[string] `json:"text" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPlainTextType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPlainText) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPlainText) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPlainTextType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPlainTextTypePlainText DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPlainTextType = "plain_text"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPlainTextType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPlainTextTypePlainText:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPipelines struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// Name of the Pipeline to bind to.
	Pipeline param.Field[string] `json:"pipeline" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPipelinesType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPipelines) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPipelines) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPipelinesType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPipelinesTypePipelines DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPipelinesType = "pipelines"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPipelinesType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindPipelinesTypePipelines:
		return true
	}
	return false
}

// A K2 stream binding. Available only to accounts enabled for K2.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindK2 struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// ID of a K2 stream owned by the account deploying the Worker.
	Stream param.Field[string] `json:"stream" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindK2Type] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindK2) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindK2) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindK2Type string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindK2TypeK2 DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindK2Type = "k2"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindK2Type) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindK2TypeK2:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindQueue struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// Name of the Queue to bind to.
	QueueName param.Field[string] `json:"queue_name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindQueueType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindQueue) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindQueue) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindQueueType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindQueueTypeQueue DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindQueueType = "queue"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindQueueType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindQueueTypeQueue:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindRatelimit struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// Identifier of the rate limit namespace to bind to.
	NamespaceID param.Field[string] `json:"namespace_id" api:"required"`
	// The rate limit configuration.
	Simple param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindRatelimitSimple] `json:"simple" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindRatelimitType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindRatelimit) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindRatelimit) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The rate limit configuration.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindRatelimitSimple struct {
	// The limit (requests per period).
	Limit param.Field[float64] `json:"limit" api:"required"`
	// The period in seconds.
	Period param.Field[int64] `json:"period" api:"required"`
	// Duration in seconds to apply the mitigation action after the rate limit is
	// exceeded. Valid values are 0 (disabled), 10, or multiples of 60 up to 86400.
	// Must be greater than or equal to the period when non-zero.
	MitigationTimeout param.Field[int64] `json:"mitigation_timeout"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindRatelimitSimple) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindRatelimitType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindRatelimitTypeRatelimit DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindRatelimitType = "ratelimit"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindRatelimitType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindRatelimitTypeRatelimit:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2Bucket struct {
	// R2 bucket to bind to.
	BucketName param.Field[string] `json:"bucket_name" api:"required"`
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketType] `json:"type" api:"required"`
	// The
	// [jurisdiction](https://developers.cloudflare.com/r2/reference/data-location/#jurisdictional-restrictions)
	// of the R2 bucket.
	Jurisdiction param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketJurisdiction] `json:"jurisdiction"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2Bucket) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2Bucket) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketTypeR2Bucket DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketType = "r2_bucket"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketTypeR2Bucket:
		return true
	}
	return false
}

// The
// [jurisdiction](https://developers.cloudflare.com/r2/reference/data-location/#jurisdictional-restrictions)
// of the R2 bucket.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketJurisdiction string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketJurisdictionEu          DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketJurisdiction = "eu"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketJurisdictionFedramp     DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketJurisdiction = "fedramp"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketJurisdictionFedrampHigh DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketJurisdiction = "fedramp-high"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketJurisdictionUs          DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketJurisdiction = "us"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketJurisdiction) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketJurisdictionEu, DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketJurisdictionFedramp, DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketJurisdictionFedrampHigh, DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindR2BucketJurisdictionUs:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretText struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The secret value to use.
	Text param.Field[string] `json:"text" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretTextType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretText) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretText) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretTextType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretTextTypeSecretText DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretTextType = "secret_text"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretTextType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretTextTypeSecretText:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSendEmail struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSendEmailType] `json:"type" api:"required"`
	// List of allowed destination addresses.
	AllowedDestinationAddresses param.Field[[]string] `json:"allowed_destination_addresses" format:"email"`
	// List of allowed sender addresses.
	AllowedSenderAddresses param.Field[[]string] `json:"allowed_sender_addresses" format:"email"`
	// Destination address for the email.
	DestinationAddress param.Field[string] `json:"destination_address" format:"email"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSendEmail) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSendEmail) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSendEmailType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSendEmailTypeSendEmail DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSendEmailType = "send_email"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSendEmailType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSendEmailTypeSendEmail:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindService struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// Name of Worker to bind to.
	Service param.Field[string] `json:"service" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindServiceType] `json:"type" api:"required"`
	// Entrypoint to invoke on the target Worker.
	Entrypoint param.Field[string] `json:"entrypoint"`
	// Optional environment if the Worker utilizes one.
	Environment param.Field[string] `json:"environment"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindService) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindService) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindServiceType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindServiceTypeService DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindServiceType = "service"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindServiceType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindServiceTypeService:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindTextBlob struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The name of the file containing the text content. Only accepted for
	// `service worker syntax` Workers.
	Part param.Field[string] `json:"part" api:"required"`
	// The kind of resource that the binding provides.
	//
	// Deprecated: deprecated
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindTextBlobType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindTextBlob) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindTextBlob) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindTextBlobType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindTextBlobTypeTextBlob DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindTextBlobType = "text_blob"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindTextBlobType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindTextBlobTypeTextBlob:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVectorize struct {
	// Name of the Vectorize index to bind to.
	IndexName param.Field[string] `json:"index_name" api:"required"`
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVectorizeType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVectorize) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVectorize) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVectorizeType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVectorizeTypeVectorize DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVectorizeType = "vectorize"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVectorizeType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVectorizeTypeVectorize:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVersionMetadata struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVersionMetadataType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVersionMetadata) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVersionMetadata) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVersionMetadataType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVersionMetadataTypeVersionMetadata DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVersionMetadataType = "version_metadata"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVersionMetadataType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVersionMetadataTypeVersionMetadata:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretsStoreSecret struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// Name of the secret in the store.
	SecretName param.Field[string] `json:"secret_name" api:"required"`
	// ID of the store containing the secret.
	StoreID param.Field[string] `json:"store_id" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretsStoreSecretType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretsStoreSecret) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretsStoreSecret) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretsStoreSecretType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretsStoreSecretTypeSecretsStoreSecret DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretsStoreSecretType = "secrets_store_secret"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretsStoreSecretType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretsStoreSecretTypeSecretsStoreSecret:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindFlagship struct {
	// ID of the Flagship app to bind to for feature flag evaluation.
	AppID param.Field[string] `json:"app_id" api:"required"`
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindFlagshipType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindFlagship) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindFlagship) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindFlagshipType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindFlagshipTypeFlagship DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindFlagshipType = "flagship"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindFlagshipType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindFlagshipTypeFlagship:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKey struct {
	// Algorithm-specific key parameters.
	// [Learn more](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/importKey#algorithm).
	Algorithm param.Field[interface{}] `json:"algorithm" api:"required"`
	// Data format of the key.
	// [Learn more](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/importKey#format).
	Format param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyFormat] `json:"format" api:"required"`
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyType] `json:"type" api:"required"`
	// Allowed operations with the key.
	// [Learn more](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/importKey#keyUsages).
	Usages param.Field[[]DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsage] `json:"usages" api:"required"`
	// Base64-encoded key data. Required if `format` is "raw", "pkcs8", or "spki".
	KeyBase64 param.Field[string] `json:"key_base64"`
	// Key data in
	// [JSON Web Key](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/importKey#json_web_key)
	// format. Required if `format` is "jwk".
	KeyJwk param.Field[interface{}] `json:"key_jwk"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKey) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKey) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// Data format of the key.
// [Learn more](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/importKey#format).
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyFormat string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyFormatRaw   DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyFormat = "raw"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyFormatPkcs8 DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyFormat = "pkcs8"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyFormatSpki  DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyFormat = "spki"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyFormatJwk   DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyFormat = "jwk"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyFormat) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyFormatRaw, DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyFormatPkcs8, DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyFormatSpki, DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyFormatJwk:
		return true
	}
	return false
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyTypeSecretKey DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyType = "secret_key"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyTypeSecretKey:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsage string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsageEncrypt    DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsage = "encrypt"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsageDecrypt    DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsage = "decrypt"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsageSign       DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsage = "sign"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsageVerify     DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsage = "verify"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsageDeriveKey  DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsage = "deriveKey"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsageDeriveBits DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsage = "deriveBits"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsageWrapKey    DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsage = "wrapKey"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsageUnwrapKey  DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsage = "unwrapKey"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsage) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsageEncrypt, DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsageDecrypt, DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsageSign, DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsageVerify, DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsageDeriveKey, DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsageDeriveBits, DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsageWrapKey, DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindSecretKeyUsageUnwrapKey:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkflow struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkflowType] `json:"type" api:"required"`
	// Name of the Workflow to bind to.
	WorkflowName param.Field[string] `json:"workflow_name" api:"required"`
	// Class name of the Workflow. Should only be provided if the Workflow belongs to
	// this script.
	ClassName param.Field[string] `json:"class_name"`
	// Script name that contains the Workflow. If not provided, defaults to this script
	// name.
	ScriptName param.Field[string] `json:"script_name"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkflow) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkflow) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkflowType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkflowTypeWorkflow DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkflowType = "workflow"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkflowType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkflowTypeWorkflow:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWasmModule struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The name of the file containing the WebAssembly module content. Only accepted
	// for `service worker syntax` Workers.
	Part param.Field[string] `json:"part" api:"required"`
	// The kind of resource that the binding provides.
	//
	// Deprecated: deprecated
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWasmModuleType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWasmModule) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWasmModule) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWasmModuleType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWasmModuleTypeWasmModule DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWasmModuleType = "wasm_module"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWasmModuleType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWasmModuleTypeWasmModule:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCService struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// Identifier of the VPC service to bind to.
	ServiceID param.Field[string] `json:"service_id" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCServiceType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCService) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCService) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCServiceType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCServiceTypeVPCService DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCServiceType = "vpc_service"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCServiceType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCServiceTypeVPCService:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCNetwork struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCNetworkType] `json:"type" api:"required"`
	// Enables Gateway identity for the binding. Requires network_id to be
	// "cf1:network" and cannot be combined with tunnel_id or an explicit
	// "cf1:vnet:<UUID>" network_id.
	Identity param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCNetworkIdentity] `json:"identity"`
	// Identifier of the network to bind to. Use "cf1:network" to select the account's
	// default virtual network at runtime, or "cf1:vnet:<UUID>" to select an explicit
	// virtual network in the Worker's account. Mutually exclusive with tunnel_id.
	NetworkID param.Field[string] `json:"network_id"`
	// UUID of the Cloudflare Tunnel to bind to. Mutually exclusive with network_id.
	TunnelID param.Field[string] `json:"tunnel_id"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCNetwork) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCNetwork) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCNetworkType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCNetworkTypeVPCNetwork DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCNetworkType = "vpc_network"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCNetworkType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCNetworkTypeVPCNetwork:
		return true
	}
	return false
}

// Enables Gateway identity for the binding. Requires network_id to be
// "cf1:network" and cannot be combined with tunnel_id or an explicit
// "cf1:vnet:<UUID>" network_id.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCNetworkIdentity string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCNetworkIdentityRuntimeEmailAlpha DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCNetworkIdentity = "runtime-email-alpha"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCNetworkIdentity) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindVPCNetworkIdentityRuntimeEmailAlpha:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkerLoader struct {
	// A JavaScript variable name for the binding.
	Name param.Field[string] `json:"name" api:"required"`
	// The kind of resource that the binding provides.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkerLoaderType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkerLoader) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkerLoader) implementsDispatchNamespaceScriptSettingEditParamsSettingsBindingUnion() {
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkerLoaderType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkerLoaderTypeWorkerLoader DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkerLoaderType = "worker_loader"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkerLoaderType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsWorkersBindingKindWorkerLoaderTypeWorkerLoader:
		return true
	}
	return false
}

// The kind of resource that the binding provides.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeAI                     DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "ai"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeAISearch               DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "ai_search"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeAISearchNamespace      DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "ai_search_namespace"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeMessaging              DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "messaging"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeAnalyticsEngine        DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "analytics_engine"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeArtifacts              DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "artifacts"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeAssets                 DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "assets"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeBrowser                DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "browser"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeD1                     DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "d1"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeDataBlob               DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "data_blob"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeDispatchNamespace      DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "dispatch_namespace"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeDurableObjectNamespace DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "durable_object_namespace"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeHyperdrive             DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "hyperdrive"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeInherit                DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "inherit"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeImages                 DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "images"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeJson                   DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "json"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeKVNamespace            DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "kv_namespace"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeMedia                  DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "media"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeMTLSCertificate        DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "mtls_certificate"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypePlainText              DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "plain_text"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypePipelines              DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "pipelines"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeK2                     DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "k2"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeQueue                  DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "queue"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeRatelimit              DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "ratelimit"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeR2Bucket               DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "r2_bucket"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeSecretText             DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "secret_text"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeSendEmail              DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "send_email"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeService                DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "service"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeTextBlob               DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "text_blob"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeVectorize              DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "vectorize"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeVersionMetadata        DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "version_metadata"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeSecretsStoreSecret     DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "secrets_store_secret"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeFlagship               DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "flagship"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeSecretKey              DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "secret_key"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeWorkflow               DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "workflow"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeWasmModule             DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "wasm_module"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeVPCService             DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "vpc_service"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeVPCNetwork             DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "vpc_network"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeWorkerLoader           DispatchNamespaceScriptSettingEditParamsSettingsBindingsType = "worker_loader"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeAI, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeAISearch, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeAISearchNamespace, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeMessaging, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeAnalyticsEngine, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeArtifacts, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeAssets, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeBrowser, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeD1, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeDataBlob, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeDispatchNamespace, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeDurableObjectNamespace, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeHyperdrive, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeInherit, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeImages, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeJson, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeKVNamespace, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeMedia, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeMTLSCertificate, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypePlainText, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypePipelines, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeK2, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeQueue, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeRatelimit, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeR2Bucket, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeSecretText, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeSendEmail, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeService, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeTextBlob, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeVectorize, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeVersionMetadata, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeSecretsStoreSecret, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeFlagship, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeSecretKey, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeWorkflow, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeWasmModule, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeVPCService, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeVPCNetwork, DispatchNamespaceScriptSettingEditParamsSettingsBindingsTypeWorkerLoader:
		return true
	}
	return false
}

// Data format of the key.
// [Learn more](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/importKey#format).
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsFormat string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsFormatRaw   DispatchNamespaceScriptSettingEditParamsSettingsBindingsFormat = "raw"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsFormatPkcs8 DispatchNamespaceScriptSettingEditParamsSettingsBindingsFormat = "pkcs8"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsFormatSpki  DispatchNamespaceScriptSettingEditParamsSettingsBindingsFormat = "spki"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsFormatJwk   DispatchNamespaceScriptSettingEditParamsSettingsBindingsFormat = "jwk"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsFormat) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsFormatRaw, DispatchNamespaceScriptSettingEditParamsSettingsBindingsFormatPkcs8, DispatchNamespaceScriptSettingEditParamsSettingsBindingsFormatSpki, DispatchNamespaceScriptSettingEditParamsSettingsBindingsFormatJwk:
		return true
	}
	return false
}

// Enables Gateway identity for the binding. Requires network_id to be
// "cf1:network" and cannot be combined with tunnel_id or an explicit
// "cf1:vnet:<UUID>" network_id.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsIdentity string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsIdentityRuntimeEmailAlpha DispatchNamespaceScriptSettingEditParamsSettingsBindingsIdentity = "runtime-email-alpha"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsIdentity) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsIdentityRuntimeEmailAlpha:
		return true
	}
	return false
}

// The
// [jurisdiction](https://developers.cloudflare.com/r2/reference/data-location/#jurisdictional-restrictions)
// of the R2 bucket.
type DispatchNamespaceScriptSettingEditParamsSettingsBindingsJurisdiction string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsJurisdictionEu          DispatchNamespaceScriptSettingEditParamsSettingsBindingsJurisdiction = "eu"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsJurisdictionFedramp     DispatchNamespaceScriptSettingEditParamsSettingsBindingsJurisdiction = "fedramp"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsJurisdictionFedrampHigh DispatchNamespaceScriptSettingEditParamsSettingsBindingsJurisdiction = "fedramp-high"
	DispatchNamespaceScriptSettingEditParamsSettingsBindingsJurisdictionUs          DispatchNamespaceScriptSettingEditParamsSettingsBindingsJurisdiction = "us"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsBindingsJurisdiction) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsBindingsJurisdictionEu, DispatchNamespaceScriptSettingEditParamsSettingsBindingsJurisdictionFedramp, DispatchNamespaceScriptSettingEditParamsSettingsBindingsJurisdictionFedrampHigh, DispatchNamespaceScriptSettingEditParamsSettingsBindingsJurisdictionUs:
		return true
	}
	return false
}

// Global CacheW configuration for the Worker. When caching is on, the platform
// provisions a `cloudflare.app` zone for the Worker. A `type: worker` entry in the
// `exports` map can override this value for a single entrypoint.
type DispatchNamespaceScriptSettingEditParamsSettingsCacheOptions struct {
	// Whether caching is enabled for this Worker.
	Enabled param.Field[bool] `json:"enabled" api:"required"`
	// Whether cached responses are shared across Worker version uploads. This is
	// independent of `enabled`. It can stay true while caching is off, so the
	// preference survives turning caching off and back on.
	CrossVersionCache param.Field[bool] `json:"cross_version_cache"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsCacheOptions) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// A single entry in the `exports` map, keyed by export name (a `WorkerEntrypoint`
// class name, a Durable Object class name, or `default` for the Worker's default
// export). The `type` discriminator selects the top-level shape: `worker`
// entrypoint entries may carry `cache` configuration, while `durable-object`
// entries are further refined by the optional `state` field (default `created`).
// Tombstone states (`deleted`, `renamed`, `transferred`) express destructive
// lifecycle operations declaratively; `expecting-transfer` is the live target side
// of a transfer. The server validates the exact per-(type, state) field
// combinations; fields not listed for a variant are rejected.
type DispatchNamespaceScriptSettingEditParamsSettingsExports struct {
	// Marks this entry as a Worker entrypoint export.
	Type  param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsType] `json:"type" api:"required"`
	Cache param.Field[interface{}]                                                 `json:"cache"`
	// Name of the container (declared in the upload's `metadata.containers`) that
	// backs this Durable Object. When set, the namespace is container-enabled. Valid
	// only on live entries.
	Container param.Field[string] `json:"container"`
	// The destination class name. Must differ from the source class (the map key) and
	// must be declared as a live (`created`) entry in the same `exports` map.
	// Write-only: never present in GET responses.
	RenamedTo param.Field[string] `json:"renamed_to"`
	// Live export. May be omitted; defaults to `created`.
	State param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsState] `json:"state"`
	// Durable Object storage backend. `sqlite` is the recommended (and only) backend
	// for new namespaces. `legacy-kv` is accepted only for a class whose namespace
	// already exists as KV-backed; the `exports` flow never provisions a new
	// `legacy-kv` namespace.
	Storage param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsStorage] `json:"storage"`
	// The source script name to receive the namespace from. Must be in the same
	// account and dispatch-namespace context. Present on reads for
	// `expecting-transfer` entries.
	TransferFrom param.Field[string] `json:"transfer_from"`
	// The destination script name. Must be in the same account and the same
	// dispatch-namespace context (or both non-dispatch). Cross-dispatch-namespace
	// transfers are rejected. Write-only: never present in GET responses.
	TransferredTo param.Field[string] `json:"transferred_to"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExports) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExports) implementsDispatchNamespaceScriptSettingEditParamsSettingsExportsUnion() {
}

// A single entry in the `exports` map, keyed by export name (a `WorkerEntrypoint`
// class name, a Durable Object class name, or `default` for the Worker's default
// export). The `type` discriminator selects the top-level shape: `worker`
// entrypoint entries may carry `cache` configuration, while `durable-object`
// entries are further refined by the optional `state` field (default `created`).
// Tombstone states (`deleted`, `renamed`, `transferred`) express destructive
// lifecycle operations declaratively; `expecting-transfer` is the live target side
// of a transfer. The server validates the exact per-(type, state) field
// combinations; fields not listed for a variant are rejected.
//
// Satisfied by
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersWorkerExport],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExport],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectDeletedExport],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectRenamedExport],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectTransferredExport],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExport],
// [DispatchNamespaceScriptSettingEditParamsSettingsExports].
type DispatchNamespaceScriptSettingEditParamsSettingsExportsUnion interface {
	implementsDispatchNamespaceScriptSettingEditParamsSettingsExportsUnion()
}

// A named Worker entrypoint export (`type: worker`). Worker entrypoints are always
// live (`state: created`) and carry no storage or lifecycle fields. The optional
// `cache` block overrides the Worker's global `cache_options.enabled` for this
// entrypoint.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersWorkerExport struct {
	// Marks this entry as a Worker entrypoint export.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersWorkerExportType] `json:"type" api:"required"`
	// Cache override for this entrypoint. Overrides the Worker's global
	// `cache_options.enabled` for this entrypoint only.
	Cache param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersWorkerExportCache] `json:"cache"`
	// Live export. May be omitted; defaults to `created`.
	State param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersWorkerExportState] `json:"state"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersWorkerExport) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersWorkerExport) implementsDispatchNamespaceScriptSettingEditParamsSettingsExportsUnion() {
}

// Marks this entry as a Worker entrypoint export.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersWorkerExportType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersWorkerExportTypeWorker DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersWorkerExportType = "worker"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersWorkerExportType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersWorkerExportTypeWorker:
		return true
	}
	return false
}

// Cache override for this entrypoint. Overrides the Worker's global
// `cache_options.enabled` for this entrypoint only.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersWorkerExportCache struct {
	// Whether caching is enabled for this entrypoint.
	Enabled param.Field[bool] `json:"enabled" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersWorkerExportCache) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Live export. May be omitted; defaults to `created`.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersWorkerExportState string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersWorkerExportStateCreated DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersWorkerExportState = "created"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersWorkerExportState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersWorkerExportStateCreated:
		return true
	}
	return false
}

// A live Durable Object export (`state: created`, the default). The platform
// auto-provisions the namespace on first deploy, matches it on subsequent deploys,
// and never mutates or deletes it as a side effect of a code-only change.
// `storage` is required; `renamed_to`, `transferred_to` and `transfer_from` are
// not allowed on a live entry.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExport struct {
	// Durable Object storage backend. `sqlite` is the recommended (and only) backend
	// for new namespaces. `legacy-kv` is accepted only for a class whose namespace
	// already exists as KV-backed; the `exports` flow never provisions a new
	// `legacy-kv` namespace.
	Storage param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportStorage] `json:"storage" api:"required"`
	// Marks this entry as a Durable Object export.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportType] `json:"type" api:"required"`
	// Name of the container (declared in the upload's `metadata.containers`) that
	// backs this Durable Object. When set, the namespace is container-enabled. Valid
	// only on live entries.
	Container param.Field[string] `json:"container"`
	// Live export. May be omitted; defaults to `created`.
	State param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportState] `json:"state"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExport) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExport) implementsDispatchNamespaceScriptSettingEditParamsSettingsExportsUnion() {
}

// Durable Object storage backend. `sqlite` is the recommended (and only) backend
// for new namespaces. `legacy-kv` is accepted only for a class whose namespace
// already exists as KV-backed; the `exports` flow never provisions a new
// `legacy-kv` namespace.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportStorage string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportStorageSqlite   DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportStorage = "sqlite"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportStorageLegacyKV DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportStorage = "legacy-kv"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportStorage) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportStorageSqlite, DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportStorageLegacyKV:
		return true
	}
	return false
}

// Marks this entry as a Durable Object export.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportTypeDurableObject DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportType = "durable-object"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportTypeDurableObject:
		return true
	}
	return false
}

// Live export. May be omitted; defaults to `created`.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportState string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportStateCreated DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportState = "created"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExportStateCreated:
		return true
	}
	return false
}

// A `deleted` tombstone: retires the provisioned namespace for this class and all
// of its data. The class must be absent from the uploaded code and no other Worker
// in the account may bind to the namespace, otherwise the deploy is rejected. No
// other fields are allowed. Deletion is irreversible.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectDeletedExport struct {
	// Tombstone that deletes the namespace.
	State param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectDeletedExportState] `json:"state" api:"required"`
	// Marks this entry as a Durable Object export.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectDeletedExportType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectDeletedExport) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectDeletedExport) implementsDispatchNamespaceScriptSettingEditParamsSettingsExportsUnion() {
}

// Tombstone that deletes the namespace.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectDeletedExportState string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectDeletedExportStateDeleted DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectDeletedExportState = "deleted"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectDeletedExportState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectDeletedExportStateDeleted:
		return true
	}
	return false
}

// Marks this entry as a Durable Object export.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectDeletedExportType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectDeletedExportTypeDurableObject DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectDeletedExportType = "durable-object"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectDeletedExportType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectDeletedExportTypeDurableObject:
		return true
	}
	return false
}

// A `renamed` tombstone: rewrites the provisioned namespace's class name from this
// map key to `renamed_to`. The source class may stay in code during the rollout
// window (an info notice is emitted). `storage`, `transferred_to` and
// `transfer_from` are not allowed.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectRenamedExport struct {
	// The destination class name. Must differ from the source class (the map key) and
	// must be declared as a live (`created`) entry in the same `exports` map.
	// Write-only: never present in GET responses.
	RenamedTo param.Field[string] `json:"renamed_to" api:"required"`
	// Tombstone that renames the namespace's class.
	State param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectRenamedExportState] `json:"state" api:"required"`
	// Marks this entry as a Durable Object export.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectRenamedExportType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectRenamedExport) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectRenamedExport) implementsDispatchNamespaceScriptSettingEditParamsSettingsExportsUnion() {
}

// Tombstone that renames the namespace's class.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectRenamedExportState string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectRenamedExportStateRenamed DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectRenamedExportState = "renamed"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectRenamedExportState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectRenamedExportStateRenamed:
		return true
	}
	return false
}

// Marks this entry as a Durable Object export.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectRenamedExportType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectRenamedExportTypeDurableObject DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectRenamedExportType = "durable-object"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectRenamedExportType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectRenamedExportTypeDurableObject:
		return true
	}
	return false
}

// A `transferred` tombstone (source side of a two-phase transfer): hands ownership
// of the provisioned namespace to another script in the same account, named by
// `transferred_to`. The target must have already deployed a matching
// `expecting-transfer` entry. The source class may stay in code during the rollout
// window (an info notice is emitted). `storage`, `renamed_to` and `transfer_from`
// are not allowed.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectTransferredExport struct {
	// Tombstone that transfers the namespace to another script.
	State param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectTransferredExportState] `json:"state" api:"required"`
	// The destination script name. Must be in the same account and the same
	// dispatch-namespace context (or both non-dispatch). Cross-dispatch-namespace
	// transfers are rejected. Write-only: never present in GET responses.
	TransferredTo param.Field[string] `json:"transferred_to" api:"required"`
	// Marks this entry as a Durable Object export.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectTransferredExportType] `json:"type" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectTransferredExport) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectTransferredExport) implementsDispatchNamespaceScriptSettingEditParamsSettingsExportsUnion() {
}

// Tombstone that transfers the namespace to another script.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectTransferredExportState string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectTransferredExportStateTransferred DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectTransferredExportState = "transferred"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectTransferredExportState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectTransferredExportStateTransferred:
		return true
	}
	return false
}

// Marks this entry as a Durable Object export.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectTransferredExportType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectTransferredExportTypeDurableObject DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectTransferredExportType = "durable-object"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectTransferredExportType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectTransferredExportTypeDurableObject:
		return true
	}
	return false
}

// The target side of a two-phase transfer (`state: expecting-transfer`). Declares
// that this script expects to receive a namespace for this class from the
// `transfer_from` script. This is a live entry, not a tombstone: bindings resolve
// through the source's namespace until the source commits with a `transferred`
// tombstone. `storage` and `transfer_from` are required; `renamed_to` and
// `transferred_to` are not allowed.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExport struct {
	// Target side of a two-phase transfer.
	State param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportState] `json:"state" api:"required"`
	// Durable Object storage backend. `sqlite` is the recommended (and only) backend
	// for new namespaces. `legacy-kv` is accepted only for a class whose namespace
	// already exists as KV-backed; the `exports` flow never provisions a new
	// `legacy-kv` namespace.
	Storage param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportStorage] `json:"storage" api:"required"`
	// The source script name to receive the namespace from. Must be in the same
	// account and dispatch-namespace context. Present on reads for
	// `expecting-transfer` entries.
	TransferFrom param.Field[string] `json:"transfer_from" api:"required"`
	// Marks this entry as a Durable Object export.
	Type param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportType] `json:"type" api:"required"`
	// Name of the container (declared in the upload's `metadata.containers`) that
	// backs this Durable Object once the transfer settles. Valid only on live entries.
	Container param.Field[string] `json:"container"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExport) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExport) implementsDispatchNamespaceScriptSettingEditParamsSettingsExportsUnion() {
}

// Target side of a two-phase transfer.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportState string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportStateExpectingTransfer DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportState = "expecting-transfer"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportStateExpectingTransfer:
		return true
	}
	return false
}

// Durable Object storage backend. `sqlite` is the recommended (and only) backend
// for new namespaces. `legacy-kv` is accepted only for a class whose namespace
// already exists as KV-backed; the `exports` flow never provisions a new
// `legacy-kv` namespace.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportStorage string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportStorageSqlite   DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportStorage = "sqlite"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportStorageLegacyKV DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportStorage = "legacy-kv"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportStorage) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportStorageSqlite, DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportStorageLegacyKV:
		return true
	}
	return false
}

// Marks this entry as a Durable Object export.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportTypeDurableObject DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportType = "durable-object"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsWorkersDurableObjectExpectingTransferExportTypeDurableObject:
		return true
	}
	return false
}

// Marks this entry as a Worker entrypoint export.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsType string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsTypeWorker        DispatchNamespaceScriptSettingEditParamsSettingsExportsType = "worker"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsTypeDurableObject DispatchNamespaceScriptSettingEditParamsSettingsExportsType = "durable-object"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsType) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsTypeWorker, DispatchNamespaceScriptSettingEditParamsSettingsExportsTypeDurableObject:
		return true
	}
	return false
}

// Live export. May be omitted; defaults to `created`.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsState string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsStateCreated           DispatchNamespaceScriptSettingEditParamsSettingsExportsState = "created"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsStateDeleted           DispatchNamespaceScriptSettingEditParamsSettingsExportsState = "deleted"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsStateRenamed           DispatchNamespaceScriptSettingEditParamsSettingsExportsState = "renamed"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsStateTransferred       DispatchNamespaceScriptSettingEditParamsSettingsExportsState = "transferred"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsStateExpectingTransfer DispatchNamespaceScriptSettingEditParamsSettingsExportsState = "expecting-transfer"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsState) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsStateCreated, DispatchNamespaceScriptSettingEditParamsSettingsExportsStateDeleted, DispatchNamespaceScriptSettingEditParamsSettingsExportsStateRenamed, DispatchNamespaceScriptSettingEditParamsSettingsExportsStateTransferred, DispatchNamespaceScriptSettingEditParamsSettingsExportsStateExpectingTransfer:
		return true
	}
	return false
}

// Durable Object storage backend. `sqlite` is the recommended (and only) backend
// for new namespaces. `legacy-kv` is accepted only for a class whose namespace
// already exists as KV-backed; the `exports` flow never provisions a new
// `legacy-kv` namespace.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsStorage string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsStorageSqlite   DispatchNamespaceScriptSettingEditParamsSettingsExportsStorage = "sqlite"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsStorageLegacyKV DispatchNamespaceScriptSettingEditParamsSettingsExportsStorage = "legacy-kv"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsStorage) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsStorageSqlite, DispatchNamespaceScriptSettingEditParamsSettingsExportsStorageLegacyKV:
		return true
	}
	return false
}

// Summary of the declarative exports reconciliation that ran on this upload.
// Populated only when the uploaded metadata included an `exports` block. Durable
// Object entries drive reconciliation; `type: worker` entries do not contribute to
// this summary.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliation struct {
	// Class names for which a new namespace was provisioned.
	Created param.Field[[]string] `json:"created" api:"required"`
	// Class names whose namespace was deleted by a `deleted` tombstone.
	Deleted param.Field[[]string] `json:"deleted" api:"required"`
	// Non-blocking info entries (stale tombstones, tombstone applied with class still
	// in code). See `exports_reconciliation_info`.
	Info param.Field[[]DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfo] `json:"info" api:"required"`
	// Source class names whose tombstone entry is now stale and safe to delete from
	// `exports` (no remaining referencing scripts).
	RemovableEntries param.Field[[]string] `json:"removable_entries" api:"required"`
	// Applied `renamed` tombstones.
	Renamed param.Field[[]DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationRenamed] `json:"renamed" api:"required"`
	// Phase-1 transfer hints recorded on the target side.
	TransferPending param.Field[[]DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationTransferPending] `json:"transfer_pending" api:"required"`
	// Committed `transferred` tombstones (phase-2).
	Transferred param.Field[[]DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationTransferred] `json:"transferred" api:"required"`
	// Class names whose provisioned namespace was mutated in place.
	Updated param.Field[[]string] `json:"updated" api:"required"`
	// Non-blocking warnings. See `exports_reconciliation_warning`.
	Warnings param.Field[[]DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarning] `json:"warnings" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliation) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// A non-blocking reconciliation info entry. Emitted for stale tombstones (a no-op
// on this deploy) and for tombstones applied with the source class still in code
// (the supported zero-downtime rollout pattern).
type DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfo struct {
	// The class name the info entry is about.
	Class param.Field[string] `json:"class" api:"required"`
	// Human-readable explanation.
	Message param.Field[string] `json:"message" api:"required"`
	// Stable, machine-readable tag identifying which reconciliation scenario produced
	// an error, warning, or info entry. Clients may branch on this value instead of
	// parsing `message`.
	Scenario param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario] `json:"scenario" api:"required"`
	// The provisioned namespace the entry relates to, when applicable.
	NamespaceID param.Field[string] `json:"namespace_id" format:"uuid"`
	// Other Workers in the account that still bind to the affected class. Advisory:
	// while non-empty the tombstone is not yet safe to remove — redeploy these Workers
	// with bindings re-pointed first.
	ReferencingScripts param.Field[[]string] `json:"referencing_scripts"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfo) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Stable, machine-readable tag identifying which reconciliation scenario produced
// an error, warning, or info entry. Clients may branch on this value instead of
// parsing `message`.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioCodeClassNotInExports                     DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "code_class_not_in_exports"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioProvisionedClassMissingFromConfig         DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "provisioned_class_missing_from_config"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioConfigExportNotInCode                     DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "config_export_not_in_code"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioConfigReferencesNonexistentClass          DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "config_references_nonexistent_class"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioOrphanedProvisionedNamespace              DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "orphaned_provisioned_namespace"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioStorageTypeMismatch                       DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "storage_type_mismatch"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioFreeTierRequiresSqlite                    DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "free_tier_requires_sqlite"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioInvalidExport                             DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "invalid_export"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTombstoneDeleteClassStillInCode           DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "tombstone_delete_class_still_in_code"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTombstoneDeleteBlockedByExternalBindings  DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "tombstone_delete_blocked_by_external_bindings"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTombstoneRenamedToOccupied                DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "tombstone_renamed_to_occupied"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTransferredPendingNotFound                DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "transferred_pending_not_found"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTransferredTargetMissing                  DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "transferred_target_missing"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTransferredTargetMismatch                 DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "transferred_target_mismatch"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioPhaseOneTransferSourceMissing             DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "phase_one_transfer_source_missing"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioPhaseOneTransferSourceNamespaceMissing    DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "phase_one_transfer_source_namespace_missing"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioPhaseOneTransferTargetClassProvisioned    DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "phase_one_transfer_target_class_provisioned"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioPhaseOneTransferAfterCommitMismatch       DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "phase_one_transfer_after_commit_mismatch"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioPhaseOneTransferDuplicate                 DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "phase_one_transfer_duplicate"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioPhaseOneTransferTargetInDispatchNamespace DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "phase_one_transfer_target_in_dispatch_namespace"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioPhaseOneTransferSourceInDispatchNamespace DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "phase_one_transfer_source_in_dispatch_namespace"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTransferredSourceInDispatchNamespace      DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "transferred_source_in_dispatch_namespace"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTransferredTargetInDispatchNamespace      DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "transferred_target_in_dispatch_namespace"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioContainerUndeclaredReference              DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "container_undeclared_reference"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioContainerClassNotDurableObject            DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "container_class_not_durable_object"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioContainerWiringInconsistent               DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "container_wiring_inconsistent"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioContainerMultipleDurableObjects           DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "container_multiple_durable_objects"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTransferContainerParityMismatch           DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "transfer_container_parity_mismatch"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTransferContainerParityMismatchOnCommit   DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "transfer_container_parity_mismatch_on_commit"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTombstoneClassStillInCode                 DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "tombstone_class_still_in_code"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioStaleTombstone                            DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "stale_tombstone"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTransferReceiveAlreadyApplied             DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "transfer_receive_already_applied"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTransferReceiveCleanupComplete            DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario = "transfer_receive_cleanup_complete"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenario) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioCodeClassNotInExports, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioProvisionedClassMissingFromConfig, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioConfigExportNotInCode, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioConfigReferencesNonexistentClass, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioOrphanedProvisionedNamespace, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioStorageTypeMismatch, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioFreeTierRequiresSqlite, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioInvalidExport, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTombstoneDeleteClassStillInCode, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTombstoneDeleteBlockedByExternalBindings, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTombstoneRenamedToOccupied, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTransferredPendingNotFound, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTransferredTargetMissing, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTransferredTargetMismatch, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioPhaseOneTransferSourceMissing, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioPhaseOneTransferSourceNamespaceMissing, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioPhaseOneTransferTargetClassProvisioned, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioPhaseOneTransferAfterCommitMismatch, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioPhaseOneTransferDuplicate, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioPhaseOneTransferTargetInDispatchNamespace, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioPhaseOneTransferSourceInDispatchNamespace, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTransferredSourceInDispatchNamespace, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTransferredTargetInDispatchNamespace, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioContainerUndeclaredReference, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioContainerClassNotDurableObject, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioContainerWiringInconsistent, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioContainerMultipleDurableObjects, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTransferContainerParityMismatch, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTransferContainerParityMismatchOnCommit, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTombstoneClassStillInCode, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioStaleTombstone, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTransferReceiveAlreadyApplied, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationInfoScenarioTransferReceiveCleanupComplete:
		return true
	}
	return false
}

// A single applied `renamed` tombstone.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationRenamed struct {
	// The original (source) class name.
	From param.Field[string] `json:"from" api:"required"`
	// The new class name (`renamed_to`).
	To param.Field[string] `json:"to" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationRenamed) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// A single phase-1 transfer hint recorded on the target side (a live
// `expecting-transfer` entry).
type DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationTransferPending struct {
	// The target-side class name awaiting transfer.
	Class param.Field[string] `json:"class" api:"required"`
	// The source script the namespace will be transferred from.
	From param.Field[string] `json:"from" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationTransferPending) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// A single committed `transferred` tombstone (phase-2 commit).
type DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationTransferred struct {
	// The source class name that was transferred.
	Class param.Field[string] `json:"class" api:"required"`
	// The transfer phase. Currently always `committed`.
	Phase param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationTransferredPhase] `json:"phase" api:"required"`
	// The destination script that now owns the namespace.
	To param.Field[string] `json:"to" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationTransferred) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The transfer phase. Currently always `committed`.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationTransferredPhase string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationTransferredPhaseCommitted DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationTransferredPhase = "committed"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationTransferredPhase) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationTransferredPhaseCommitted:
		return true
	}
	return false
}

// A non-blocking reconciliation warning. Reserved: no scenario populates this
// array today (`code_class_not_in_exports` is surfaced as info and
// `provisioned_class_missing_from_config` is a hard error). Clients should still
// surface any entries that appear.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarning struct {
	// The class name the warning is about.
	Class param.Field[string] `json:"class" api:"required"`
	// Human-readable explanation of the warning.
	Message param.Field[string] `json:"message" api:"required"`
	// Stable, machine-readable tag identifying which reconciliation scenario produced
	// an error, warning, or info entry. Clients may branch on this value instead of
	// parsing `message`.
	Scenario param.Field[DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario] `json:"scenario" api:"required"`
	// The provisioned namespace the warning relates to, when applicable.
	NamespaceID param.Field[string] `json:"namespace_id" format:"uuid"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarning) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Stable, machine-readable tag identifying which reconciliation scenario produced
// an error, warning, or info entry. Clients may branch on this value instead of
// parsing `message`.
type DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioCodeClassNotInExports                     DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "code_class_not_in_exports"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioProvisionedClassMissingFromConfig         DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "provisioned_class_missing_from_config"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioConfigExportNotInCode                     DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "config_export_not_in_code"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioConfigReferencesNonexistentClass          DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "config_references_nonexistent_class"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioOrphanedProvisionedNamespace              DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "orphaned_provisioned_namespace"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioStorageTypeMismatch                       DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "storage_type_mismatch"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioFreeTierRequiresSqlite                    DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "free_tier_requires_sqlite"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioInvalidExport                             DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "invalid_export"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTombstoneDeleteClassStillInCode           DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "tombstone_delete_class_still_in_code"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTombstoneDeleteBlockedByExternalBindings  DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "tombstone_delete_blocked_by_external_bindings"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTombstoneRenamedToOccupied                DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "tombstone_renamed_to_occupied"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTransferredPendingNotFound                DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "transferred_pending_not_found"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTransferredTargetMissing                  DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "transferred_target_missing"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTransferredTargetMismatch                 DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "transferred_target_mismatch"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioPhaseOneTransferSourceMissing             DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "phase_one_transfer_source_missing"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioPhaseOneTransferSourceNamespaceMissing    DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "phase_one_transfer_source_namespace_missing"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioPhaseOneTransferTargetClassProvisioned    DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "phase_one_transfer_target_class_provisioned"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioPhaseOneTransferAfterCommitMismatch       DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "phase_one_transfer_after_commit_mismatch"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioPhaseOneTransferDuplicate                 DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "phase_one_transfer_duplicate"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioPhaseOneTransferTargetInDispatchNamespace DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "phase_one_transfer_target_in_dispatch_namespace"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioPhaseOneTransferSourceInDispatchNamespace DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "phase_one_transfer_source_in_dispatch_namespace"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTransferredSourceInDispatchNamespace      DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "transferred_source_in_dispatch_namespace"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTransferredTargetInDispatchNamespace      DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "transferred_target_in_dispatch_namespace"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioContainerUndeclaredReference              DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "container_undeclared_reference"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioContainerClassNotDurableObject            DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "container_class_not_durable_object"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioContainerWiringInconsistent               DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "container_wiring_inconsistent"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioContainerMultipleDurableObjects           DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "container_multiple_durable_objects"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTransferContainerParityMismatch           DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "transfer_container_parity_mismatch"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTransferContainerParityMismatchOnCommit   DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "transfer_container_parity_mismatch_on_commit"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTombstoneClassStillInCode                 DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "tombstone_class_still_in_code"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioStaleTombstone                            DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "stale_tombstone"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTransferReceiveAlreadyApplied             DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "transfer_receive_already_applied"
	DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTransferReceiveCleanupComplete            DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario = "transfer_receive_cleanup_complete"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenario) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioCodeClassNotInExports, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioProvisionedClassMissingFromConfig, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioConfigExportNotInCode, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioConfigReferencesNonexistentClass, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioOrphanedProvisionedNamespace, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioStorageTypeMismatch, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioFreeTierRequiresSqlite, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioInvalidExport, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTombstoneDeleteClassStillInCode, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTombstoneDeleteBlockedByExternalBindings, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTombstoneRenamedToOccupied, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTransferredPendingNotFound, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTransferredTargetMissing, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTransferredTargetMismatch, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioPhaseOneTransferSourceMissing, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioPhaseOneTransferSourceNamespaceMissing, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioPhaseOneTransferTargetClassProvisioned, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioPhaseOneTransferAfterCommitMismatch, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioPhaseOneTransferDuplicate, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioPhaseOneTransferTargetInDispatchNamespace, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioPhaseOneTransferSourceInDispatchNamespace, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTransferredSourceInDispatchNamespace, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTransferredTargetInDispatchNamespace, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioContainerUndeclaredReference, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioContainerClassNotDurableObject, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioContainerWiringInconsistent, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioContainerMultipleDurableObjects, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTransferContainerParityMismatch, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTransferContainerParityMismatchOnCommit, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTombstoneClassStillInCode, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioStaleTombstone, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTransferReceiveAlreadyApplied, DispatchNamespaceScriptSettingEditParamsSettingsExportsReconciliationWarningsScenarioTransferReceiveCleanupComplete:
		return true
	}
	return false
}

// Limits to apply for this Worker.
type DispatchNamespaceScriptSettingEditParamsSettingsLimits struct {
	// The amount of CPU time this Worker can use in milliseconds.
	CPUMs param.Field[int64] `json:"cpu_ms"`
	// The number of subrequests this Worker can make per request.
	Subrequests param.Field[int64] `json:"subrequests"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsLimits) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Migrations to apply for Durable Objects associated with this Worker.
type DispatchNamespaceScriptSettingEditParamsSettingsMigrations struct {
	DeletedClasses   param.Field[interface{}] `json:"deleted_classes"`
	NewClasses       param.Field[interface{}] `json:"new_classes"`
	NewSqliteClasses param.Field[interface{}] `json:"new_sqlite_classes"`
	// Tag to set as the latest migration tag.
	NewTag param.Field[string] `json:"new_tag"`
	// Tag used to verify against the latest migration tag for this Worker. If they
	// don't match, the upload is rejected.
	OldTag             param.Field[string]      `json:"old_tag"`
	RenamedClasses     param.Field[interface{}] `json:"renamed_classes"`
	Steps              param.Field[interface{}] `json:"steps"`
	TransferredClasses param.Field[interface{}] `json:"transferred_classes"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsMigrations) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsMigrations) ImplementsDispatchNamespaceScriptSettingEditParamsSettingsMigrationsUnion() {
}

// Migrations to apply for Durable Objects associated with this Worker.
//
// Satisfied by [workers.SingleStepMigrationParam],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsMigrationsWorkersMultipleStepMigrations],
// [DispatchNamespaceScriptSettingEditParamsSettingsMigrations].
type DispatchNamespaceScriptSettingEditParamsSettingsMigrationsUnion interface {
	ImplementsDispatchNamespaceScriptSettingEditParamsSettingsMigrationsUnion()
}

type DispatchNamespaceScriptSettingEditParamsSettingsMigrationsWorkersMultipleStepMigrations struct {
	// Tag to set as the latest migration tag.
	NewTag param.Field[string] `json:"new_tag"`
	// Tag used to verify against the latest migration tag for this Worker. If they
	// don't match, the upload is rejected.
	OldTag param.Field[string] `json:"old_tag"`
	// Migrations to apply in order.
	Steps param.Field[[]workers.MigrationStepParam] `json:"steps"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsMigrationsWorkersMultipleStepMigrations) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsMigrationsWorkersMultipleStepMigrations) ImplementsDispatchNamespaceScriptSettingEditParamsSettingsMigrationsUnion() {
}

// Observability settings for the Worker.
type DispatchNamespaceScriptSettingEditParamsSettingsObservability struct {
	// Whether observability is enabled for the Worker.
	Enabled param.Field[bool] `json:"enabled" api:"required"`
	// Agents observability settings for the Worker.
	Agents param.Field[DispatchNamespaceScriptSettingEditParamsSettingsObservabilityAgents] `json:"agents"`
	// The sampling rate for incoming requests. From 0 to 1 (1 = 100%, 0.1 = 10%).
	// Default is 1.
	HeadSamplingRate param.Field[float64] `json:"head_sampling_rate"`
	// Real-time Issues settings for the Worker.
	Issues param.Field[DispatchNamespaceScriptSettingEditParamsSettingsObservabilityIssues] `json:"issues"`
	// Log settings for the Worker.
	Logs param.Field[DispatchNamespaceScriptSettingEditParamsSettingsObservabilityLogs] `json:"logs"`
	// Whether query strings are removed from request URLs in logs and traces.
	RedactQueryString param.Field[bool] `json:"redact_query_string"`
	// Trace settings for the Worker.
	Traces param.Field[DispatchNamespaceScriptSettingEditParamsSettingsObservabilityTraces] `json:"traces"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsObservability) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Agents observability settings for the Worker.
type DispatchNamespaceScriptSettingEditParamsSettingsObservabilityAgents struct {
	// Whether Agents observability is enabled for the Worker.
	Enabled param.Field[bool] `json:"enabled"`
	// The sampling rate for Agents observability. From 0 to 1 (1 = 100%, 0.1 = 10%).
	// Defaults to the root head_sampling_rate.
	HeadSamplingRate param.Field[float64] `json:"head_sampling_rate"`
	// Whether Agents observability data is persisted for the Worker.
	Persist param.Field[bool] `json:"persist"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsObservabilityAgents) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Real-time Issues settings for the Worker.
type DispatchNamespaceScriptSettingEditParamsSettingsObservabilityIssues struct {
	// Whether real-time Issues are enabled for the Worker.
	Enabled param.Field[bool] `json:"enabled"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsObservabilityIssues) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Log settings for the Worker.
type DispatchNamespaceScriptSettingEditParamsSettingsObservabilityLogs struct {
	// Whether logs are enabled for the Worker.
	Enabled param.Field[bool] `json:"enabled" api:"required"`
	// Whether
	// [invocation logs](https://developers.cloudflare.com/workers/observability/logs/workers-logs/#invocation-logs)
	// are enabled for the Worker.
	InvocationLogs param.Field[bool] `json:"invocation_logs" api:"required"`
	// A list of destinations where logs will be exported to.
	Destinations param.Field[[]string] `json:"destinations"`
	// The sampling rate for logs. From 0 to 1 (1 = 100%, 0.1 = 10%). Default is 1.
	HeadSamplingRate param.Field[float64] `json:"head_sampling_rate"`
	// Whether log persistence is enabled for the Worker.
	Persist param.Field[bool] `json:"persist"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsObservabilityLogs) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Trace settings for the Worker.
type DispatchNamespaceScriptSettingEditParamsSettingsObservabilityTraces struct {
	// A list of destinations where traces will be exported to.
	Destinations param.Field[[]string] `json:"destinations"`
	// Whether traces are enabled for the Worker.
	Enabled param.Field[bool] `json:"enabled"`
	// The sampling rate for traces. From 0 to 1 (1 = 100%, 0.1 = 10%). Default is 1.
	HeadSamplingRate param.Field[float64] `json:"head_sampling_rate"`
	// Whether trace persistence is enabled for the Worker.
	Persist param.Field[bool] `json:"persist"`
	// Controls how inbound trace context (traceparent/tracestate) headers on incoming
	// requests are handled. "authenticated" honors inbound trace context only when
	// accompanied by a valid trace auth token. "accept" unconditionally accepts
	// inbound trace context. Requires the trace propagation feature to be enabled.
	// Returns null when the trace propagation feature is not enabled for the account.
	PropagationPolicy param.Field[DispatchNamespaceScriptSettingEditParamsSettingsObservabilityTracesPropagationPolicy] `json:"propagation_policy"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsObservabilityTraces) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Controls how inbound trace context (traceparent/tracestate) headers on incoming
// requests are handled. "authenticated" honors inbound trace context only when
// accompanied by a valid trace auth token. "accept" unconditionally accepts
// inbound trace context. Requires the trace propagation feature to be enabled.
// Returns null when the trace propagation feature is not enabled for the account.
type DispatchNamespaceScriptSettingEditParamsSettingsObservabilityTracesPropagationPolicy string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsObservabilityTracesPropagationPolicyAuthenticated DispatchNamespaceScriptSettingEditParamsSettingsObservabilityTracesPropagationPolicy = "authenticated"
	DispatchNamespaceScriptSettingEditParamsSettingsObservabilityTracesPropagationPolicyAccept        DispatchNamespaceScriptSettingEditParamsSettingsObservabilityTracesPropagationPolicy = "accept"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsObservabilityTracesPropagationPolicy) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsObservabilityTracesPropagationPolicyAuthenticated, DispatchNamespaceScriptSettingEditParamsSettingsObservabilityTracesPropagationPolicyAccept:
		return true
	}
	return false
}

// Configuration for
// [Smart Placement](https://developers.cloudflare.com/workers/configuration/smart-placement).
// Specify mode='smart' for Smart Placement, or one of region/hostname/host.
type DispatchNamespaceScriptSettingEditParamsSettingsPlacement struct {
	// TCP host and port for targeted placement.
	Host param.Field[string] `json:"host"`
	// HTTP hostname for targeted placement.
	Hostname param.Field[string] `json:"hostname"`
	// Enables
	// [Smart Placement](https://developers.cloudflare.com/workers/configuration/smart-placement).
	Mode param.Field[DispatchNamespaceScriptSettingEditParamsSettingsPlacementMode] `json:"mode"`
	// Cloud region for targeted placement in format 'provider:region'.
	Region param.Field[string]      `json:"region"`
	Target param.Field[interface{}] `json:"target"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsPlacement) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsPlacement) implementsDispatchNamespaceScriptSettingEditParamsSettingsPlacementUnion() {
}

// Configuration for
// [Smart Placement](https://developers.cloudflare.com/workers/configuration/smart-placement).
// Specify mode='smart' for Smart Placement, or one of region/hostname/host.
//
// Satisfied by
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsPlacementMode],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsPlacementRegion],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsPlacementHostname],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsPlacementHost],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsPlacementObject],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsPlacementObject],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsPlacementObject],
// [workers_for_platforms.DispatchNamespaceScriptSettingEditParamsSettingsPlacementObject],
// [DispatchNamespaceScriptSettingEditParamsSettingsPlacement].
type DispatchNamespaceScriptSettingEditParamsSettingsPlacementUnion interface {
	implementsDispatchNamespaceScriptSettingEditParamsSettingsPlacementUnion()
}

type DispatchNamespaceScriptSettingEditParamsSettingsPlacementMode struct {
	// Enables
	// [Smart Placement](https://developers.cloudflare.com/workers/configuration/smart-placement).
	Mode param.Field[DispatchNamespaceScriptSettingEditParamsSettingsPlacementModeMode] `json:"mode" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsPlacementMode) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsPlacementMode) implementsDispatchNamespaceScriptSettingEditParamsSettingsPlacementUnion() {
}

// Enables
// [Smart Placement](https://developers.cloudflare.com/workers/configuration/smart-placement).
type DispatchNamespaceScriptSettingEditParamsSettingsPlacementModeMode string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsPlacementModeModeSmart DispatchNamespaceScriptSettingEditParamsSettingsPlacementModeMode = "smart"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsPlacementModeMode) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsPlacementModeModeSmart:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditParamsSettingsPlacementRegion struct {
	// Cloud region for targeted placement in format 'provider:region'.
	Region param.Field[string] `json:"region" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsPlacementRegion) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsPlacementRegion) implementsDispatchNamespaceScriptSettingEditParamsSettingsPlacementUnion() {
}

type DispatchNamespaceScriptSettingEditParamsSettingsPlacementHostname struct {
	// HTTP hostname for targeted placement.
	Hostname param.Field[string] `json:"hostname" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsPlacementHostname) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsPlacementHostname) implementsDispatchNamespaceScriptSettingEditParamsSettingsPlacementUnion() {
}

type DispatchNamespaceScriptSettingEditParamsSettingsPlacementHost struct {
	// TCP host and port for targeted placement.
	Host param.Field[string] `json:"host" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsPlacementHost) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsPlacementHost) implementsDispatchNamespaceScriptSettingEditParamsSettingsPlacementUnion() {
}

type DispatchNamespaceScriptSettingEditParamsSettingsPlacementObject struct {
	// Targeted placement mode.
	Mode param.Field[DispatchNamespaceScriptSettingEditParamsSettingsPlacementObjectMode] `json:"mode" api:"required"`
	// Cloud region for targeted placement in format 'provider:region'.
	Region param.Field[string] `json:"region" api:"required"`
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsPlacementObject) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r DispatchNamespaceScriptSettingEditParamsSettingsPlacementObject) implementsDispatchNamespaceScriptSettingEditParamsSettingsPlacementUnion() {
}

// Targeted placement mode.
type DispatchNamespaceScriptSettingEditParamsSettingsPlacementObjectMode string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsPlacementObjectModeTargeted DispatchNamespaceScriptSettingEditParamsSettingsPlacementObjectMode = "targeted"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsPlacementObjectMode) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsPlacementObjectModeTargeted:
		return true
	}
	return false
}

// Usage model for the Worker invocations.
type DispatchNamespaceScriptSettingEditParamsSettingsUsageModel string

const (
	DispatchNamespaceScriptSettingEditParamsSettingsUsageModelStandard DispatchNamespaceScriptSettingEditParamsSettingsUsageModel = "standard"
	DispatchNamespaceScriptSettingEditParamsSettingsUsageModelBundled  DispatchNamespaceScriptSettingEditParamsSettingsUsageModel = "bundled"
	DispatchNamespaceScriptSettingEditParamsSettingsUsageModelUnbound  DispatchNamespaceScriptSettingEditParamsSettingsUsageModel = "unbound"
)

func (r DispatchNamespaceScriptSettingEditParamsSettingsUsageModel) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditParamsSettingsUsageModelStandard, DispatchNamespaceScriptSettingEditParamsSettingsUsageModelBundled, DispatchNamespaceScriptSettingEditParamsSettingsUsageModelUnbound:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingEditResponseEnvelope struct {
	Errors   []DispatchNamespaceScriptSettingEditResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []DispatchNamespaceScriptSettingEditResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success DispatchNamespaceScriptSettingEditResponseEnvelopeSuccess `json:"success" api:"required"`
	// Script and version settings for Workers for Platforms namespace scripts. Same as
	// script-and-version-settings-item but without annotations, which are not
	// supported for namespace scripts.
	Result DispatchNamespaceScriptSettingEditResponse             `json:"result"`
	JSON   dispatchNamespaceScriptSettingEditResponseEnvelopeJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseEnvelopeJSON contains the JSON
// metadata for the struct [DispatchNamespaceScriptSettingEditResponseEnvelope]
type dispatchNamespaceScriptSettingEditResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type DispatchNamespaceScriptSettingEditResponseEnvelopeErrors struct {
	Code             int64                                                          `json:"code" api:"required"`
	Message          string                                                         `json:"message" api:"required"`
	DocumentationURL string                                                         `json:"documentation_url"`
	Source           DispatchNamespaceScriptSettingEditResponseEnvelopeErrorsSource `json:"source"`
	JSON             dispatchNamespaceScriptSettingEditResponseEnvelopeErrorsJSON   `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseEnvelopeErrorsJSON contains the JSON
// metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseEnvelopeErrors]
type dispatchNamespaceScriptSettingEditResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type DispatchNamespaceScriptSettingEditResponseEnvelopeErrorsSource struct {
	Pointer string                                                             `json:"pointer"`
	JSON    dispatchNamespaceScriptSettingEditResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseEnvelopeErrorsSourceJSON contains the
// JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseEnvelopeErrorsSource]
type dispatchNamespaceScriptSettingEditResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type DispatchNamespaceScriptSettingEditResponseEnvelopeMessages struct {
	Code             int64                                                            `json:"code" api:"required"`
	Message          string                                                           `json:"message" api:"required"`
	DocumentationURL string                                                           `json:"documentation_url"`
	Source           DispatchNamespaceScriptSettingEditResponseEnvelopeMessagesSource `json:"source"`
	JSON             dispatchNamespaceScriptSettingEditResponseEnvelopeMessagesJSON   `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseEnvelopeMessagesJSON contains the JSON
// metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseEnvelopeMessages]
type dispatchNamespaceScriptSettingEditResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type DispatchNamespaceScriptSettingEditResponseEnvelopeMessagesSource struct {
	Pointer string                                                               `json:"pointer"`
	JSON    dispatchNamespaceScriptSettingEditResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// dispatchNamespaceScriptSettingEditResponseEnvelopeMessagesSourceJSON contains
// the JSON metadata for the struct
// [DispatchNamespaceScriptSettingEditResponseEnvelopeMessagesSource]
type dispatchNamespaceScriptSettingEditResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingEditResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingEditResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type DispatchNamespaceScriptSettingEditResponseEnvelopeSuccess bool

const (
	DispatchNamespaceScriptSettingEditResponseEnvelopeSuccessTrue DispatchNamespaceScriptSettingEditResponseEnvelopeSuccess = true
)

func (r DispatchNamespaceScriptSettingEditResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingEditResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type DispatchNamespaceScriptSettingGetParams struct {
	// Identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type DispatchNamespaceScriptSettingGetResponseEnvelope struct {
	Errors   []DispatchNamespaceScriptSettingGetResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []DispatchNamespaceScriptSettingGetResponseEnvelopeMessages `json:"messages" api:"required"`
	// Whether the API call was successful.
	Success DispatchNamespaceScriptSettingGetResponseEnvelopeSuccess `json:"success" api:"required"`
	// Script and version settings for Workers for Platforms namespace scripts. Same as
	// script-and-version-settings-item but without annotations, which are not
	// supported for namespace scripts.
	Result DispatchNamespaceScriptSettingGetResponse             `json:"result"`
	JSON   dispatchNamespaceScriptSettingGetResponseEnvelopeJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseEnvelopeJSON contains the JSON metadata
// for the struct [DispatchNamespaceScriptSettingGetResponseEnvelope]
type dispatchNamespaceScriptSettingGetResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type DispatchNamespaceScriptSettingGetResponseEnvelopeErrors struct {
	Code             int64                                                         `json:"code" api:"required"`
	Message          string                                                        `json:"message" api:"required"`
	DocumentationURL string                                                        `json:"documentation_url"`
	Source           DispatchNamespaceScriptSettingGetResponseEnvelopeErrorsSource `json:"source"`
	JSON             dispatchNamespaceScriptSettingGetResponseEnvelopeErrorsJSON   `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseEnvelopeErrorsJSON contains the JSON
// metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseEnvelopeErrors]
type dispatchNamespaceScriptSettingGetResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type DispatchNamespaceScriptSettingGetResponseEnvelopeErrorsSource struct {
	Pointer string                                                            `json:"pointer"`
	JSON    dispatchNamespaceScriptSettingGetResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseEnvelopeErrorsSourceJSON contains the
// JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseEnvelopeErrorsSource]
type dispatchNamespaceScriptSettingGetResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type DispatchNamespaceScriptSettingGetResponseEnvelopeMessages struct {
	Code             int64                                                           `json:"code" api:"required"`
	Message          string                                                          `json:"message" api:"required"`
	DocumentationURL string                                                          `json:"documentation_url"`
	Source           DispatchNamespaceScriptSettingGetResponseEnvelopeMessagesSource `json:"source"`
	JSON             dispatchNamespaceScriptSettingGetResponseEnvelopeMessagesJSON   `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseEnvelopeMessagesJSON contains the JSON
// metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseEnvelopeMessages]
type dispatchNamespaceScriptSettingGetResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type DispatchNamespaceScriptSettingGetResponseEnvelopeMessagesSource struct {
	Pointer string                                                              `json:"pointer"`
	JSON    dispatchNamespaceScriptSettingGetResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// dispatchNamespaceScriptSettingGetResponseEnvelopeMessagesSourceJSON contains the
// JSON metadata for the struct
// [DispatchNamespaceScriptSettingGetResponseEnvelopeMessagesSource]
type dispatchNamespaceScriptSettingGetResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DispatchNamespaceScriptSettingGetResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r dispatchNamespaceScriptSettingGetResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type DispatchNamespaceScriptSettingGetResponseEnvelopeSuccess bool

const (
	DispatchNamespaceScriptSettingGetResponseEnvelopeSuccessTrue DispatchNamespaceScriptSettingGetResponseEnvelopeSuccess = true
)

func (r DispatchNamespaceScriptSettingGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case DispatchNamespaceScriptSettingGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
