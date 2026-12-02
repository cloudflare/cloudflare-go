// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package queues

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"slices"

	"github.com/cloudflare/cloudflare-go/v7/internal/apijson"
	"github.com/cloudflare/cloudflare-go/v7/internal/apiquery"
	"github.com/cloudflare/cloudflare-go/v7/internal/param"
	"github.com/cloudflare/cloudflare-go/v7/internal/requestconfig"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/cloudflare/cloudflare-go/v7/packages/pagination"
	"github.com/cloudflare/cloudflare-go/v7/shared"
	"github.com/tidwall/gjson"
)

// QueueService contains methods and other services that help with interacting with
// the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewQueueService] method instead.
type QueueService struct {
	Options       []option.RequestOption
	Messages      *MessageService
	Purge         *PurgeService
	Consumers     *ConsumerService
	Subscriptions *SubscriptionService
}

// NewQueueService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewQueueService(opts ...option.RequestOption) (r *QueueService) {
	r = &QueueService{}
	r.Options = opts
	r.Messages = NewMessageService(opts...)
	r.Purge = NewPurgeService(opts...)
	r.Consumers = NewConsumerService(opts...)
	r.Subscriptions = NewSubscriptionService(opts...)
	return
}

// Creates a Queue in the account.
func (r *QueueService) New(ctx context.Context, params QueueNewParams, opts ...option.RequestOption) (res *Queue, err error) {
	var env QueueNewResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/queues", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Replaces a Queue's configuration with the supplied configuration. This endpoint
// does not support partial updates.
func (r *QueueService) Update(ctx context.Context, queueID string, params QueueUpdateParams, opts ...option.RequestOption) (res *Queue, err error) {
	var env QueueUpdateResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if queueID == "" {
		err = errors.New("missing required queue_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/queues/%s", params.AccountID, queueID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Returns the queues owned by an account.
func (r *QueueService) List(ctx context.Context, params QueueListParams, opts ...option.RequestOption) (res *pagination.V4PagePaginationArray[Queue], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/queues", params.AccountID)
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

// Returns the queues owned by an account.
func (r *QueueService) ListAutoPaging(ctx context.Context, params QueueListParams, opts ...option.RequestOption) *pagination.V4PagePaginationArrayAutoPager[Queue] {
	return pagination.NewV4PagePaginationArrayAutoPager(r.List(ctx, params, opts...))
}

// Deletes a Queue.
func (r *QueueService) Delete(ctx context.Context, queueID string, body QueueDeleteParams, opts ...option.RequestOption) (res *QueueDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if body.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if queueID == "" {
		err = errors.New("missing required queue_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/queues/%s", body.AccountID, queueID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Updates part of a Queue's configuration.
func (r *QueueService) Edit(ctx context.Context, queueID string, params QueueEditParams, opts ...option.RequestOption) (res *Queue, err error) {
	var env QueueEditResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if queueID == "" {
		err = errors.New("missing required queue_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/queues/%s", params.AccountID, queueID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Returns details about a specific Queue.
func (r *QueueService) Get(ctx context.Context, queueID string, query QueueGetParams, opts ...option.RequestOption) (res *Queue, err error) {
	var env QueueGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if queueID == "" {
		err = errors.New("missing required queue_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/queues/%s", query.AccountID, queueID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Returns best-effort metrics for a Queue. Values may be approximate due to the
// distributed nature of Queues.
func (r *QueueService) GetMetrics(ctx context.Context, queueID string, query QueueGetMetricsParams, opts ...option.RequestOption) (res *QueueGetMetricsResponse, err error) {
	var env QueueGetMetricsResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if queueID == "" {
		err = errors.New("missing required queue_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/queues/%s/metrics", query.AccountID, queueID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type Queue struct {
	Consumers           []Consumer        `json:"consumers"`
	ConsumersTotalCount float64           `json:"consumers_total_count"`
	CreatedOn           string            `json:"created_on"`
	Jurisdiction        QueueJurisdiction `json:"jurisdiction"`
	ModifiedOn          string            `json:"modified_on"`
	Producers           []QueueProducer   `json:"producers"`
	ProducersTotalCount float64           `json:"producers_total_count"`
	QueueID             string            `json:"queue_id"`
	QueueName           string            `json:"queue_name"`
	Settings            QueueSettings     `json:"settings"`
	JSON                queueJSON         `json:"-"`
}

// queueJSON contains the JSON metadata for the struct [Queue]
type queueJSON struct {
	Consumers           apijson.Field
	ConsumersTotalCount apijson.Field
	CreatedOn           apijson.Field
	Jurisdiction        apijson.Field
	ModifiedOn          apijson.Field
	Producers           apijson.Field
	ProducersTotalCount apijson.Field
	QueueID             apijson.Field
	QueueName           apijson.Field
	Settings            apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *Queue) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r queueJSON) RawJSON() string {
	return r.raw
}

type QueueJurisdiction string

const (
	QueueJurisdictionEu      QueueJurisdiction = "eu"
	QueueJurisdictionUs      QueueJurisdiction = "us"
	QueueJurisdictionFedramp QueueJurisdiction = "fedramp"
)

func (r QueueJurisdiction) IsKnown() bool {
	switch r {
	case QueueJurisdictionEu, QueueJurisdictionUs, QueueJurisdictionFedramp:
		return true
	}
	return false
}

type QueueProducer struct {
	BucketName string             `json:"bucket_name"`
	Script     string             `json:"script"`
	Type       QueueProducersType `json:"type"`
	JSON       queueProducerJSON  `json:"-"`
	union      QueueProducersUnion
}

// queueProducerJSON contains the JSON metadata for the struct [QueueProducer]
type queueProducerJSON struct {
	BucketName  apijson.Field
	Script      apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r queueProducerJSON) RawJSON() string {
	return r.raw
}

func (r *QueueProducer) UnmarshalJSON(data []byte) (err error) {
	*r = QueueProducer{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [QueueProducersUnion] interface which you can cast to the
// specific types for more type safety.
//
// Possible runtime types of the union are [QueueProducersMqWorkerProducer],
// [QueueProducersMqR2Producer].
func (r QueueProducer) AsUnion() QueueProducersUnion {
	return r.union
}

// Union satisfied by [QueueProducersMqWorkerProducer] or
// [QueueProducersMqR2Producer].
type QueueProducersUnion interface {
	implementsQueueProducer()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*QueueProducersUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(QueueProducersMqWorkerProducer{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(QueueProducersMqR2Producer{}),
		},
	)
}

type QueueProducersMqWorkerProducer struct {
	Script string                             `json:"script"`
	Type   QueueProducersMqWorkerProducerType `json:"type"`
	JSON   queueProducersMqWorkerProducerJSON `json:"-"`
}

// queueProducersMqWorkerProducerJSON contains the JSON metadata for the struct
// [QueueProducersMqWorkerProducer]
type queueProducersMqWorkerProducerJSON struct {
	Script      apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *QueueProducersMqWorkerProducer) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r queueProducersMqWorkerProducerJSON) RawJSON() string {
	return r.raw
}

func (r QueueProducersMqWorkerProducer) implementsQueueProducer() {}

type QueueProducersMqWorkerProducerType string

const (
	QueueProducersMqWorkerProducerTypeWorker QueueProducersMqWorkerProducerType = "worker"
)

func (r QueueProducersMqWorkerProducerType) IsKnown() bool {
	switch r {
	case QueueProducersMqWorkerProducerTypeWorker:
		return true
	}
	return false
}

type QueueProducersMqR2Producer struct {
	BucketName string                         `json:"bucket_name"`
	Type       QueueProducersMqR2ProducerType `json:"type"`
	JSON       queueProducersMqR2ProducerJSON `json:"-"`
}

// queueProducersMqR2ProducerJSON contains the JSON metadata for the struct
// [QueueProducersMqR2Producer]
type queueProducersMqR2ProducerJSON struct {
	BucketName  apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *QueueProducersMqR2Producer) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r queueProducersMqR2ProducerJSON) RawJSON() string {
	return r.raw
}

func (r QueueProducersMqR2Producer) implementsQueueProducer() {}

type QueueProducersMqR2ProducerType string

const (
	QueueProducersMqR2ProducerTypeR2Bucket QueueProducersMqR2ProducerType = "r2_bucket"
)

func (r QueueProducersMqR2ProducerType) IsKnown() bool {
	switch r {
	case QueueProducersMqR2ProducerTypeR2Bucket:
		return true
	}
	return false
}

type QueueProducersType string

const (
	QueueProducersTypeWorker   QueueProducersType = "worker"
	QueueProducersTypeR2Bucket QueueProducersType = "r2_bucket"
)

func (r QueueProducersType) IsKnown() bool {
	switch r {
	case QueueProducersTypeWorker, QueueProducersTypeR2Bucket:
		return true
	}
	return false
}

type QueueSettings struct {
	// Number of seconds to delay delivery of all messages to consumers.
	DeliveryDelay float64 `json:"delivery_delay"`
	// Indicates if message delivery to consumers is currently paused.
	DeliveryPaused bool `json:"delivery_paused"`
	// Number of seconds after which an unconsumed message will be delayed.
	MessageRetentionPeriod float64           `json:"message_retention_period"`
	JSON                   queueSettingsJSON `json:"-"`
}

// queueSettingsJSON contains the JSON metadata for the struct [QueueSettings]
type queueSettingsJSON struct {
	DeliveryDelay          apijson.Field
	DeliveryPaused         apijson.Field
	MessageRetentionPeriod apijson.Field
	raw                    string
	ExtraFields            map[string]apijson.Field
}

func (r *QueueSettings) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r queueSettingsJSON) RawJSON() string {
	return r.raw
}

type QueueParam struct {
	Jurisdiction param.Field[QueueJurisdiction]  `json:"jurisdiction"`
	QueueName    param.Field[string]             `json:"queue_name"`
	Settings     param.Field[QueueSettingsParam] `json:"settings"`
}

func (r QueueParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type QueueProducerParam struct {
	BucketName param.Field[string]             `json:"bucket_name"`
	Script     param.Field[string]             `json:"script"`
	Type       param.Field[QueueProducersType] `json:"type"`
}

func (r QueueProducerParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r QueueProducerParam) implementsQueueProducersUnionParam() {}

// Satisfied by [queues.QueueProducersMqWorkerProducerParam],
// [queues.QueueProducersMqR2ProducerParam], [QueueProducerParam].
type QueueProducersUnionParam interface {
	implementsQueueProducersUnionParam()
}

type QueueProducersMqWorkerProducerParam struct {
	Script param.Field[string]                             `json:"script"`
	Type   param.Field[QueueProducersMqWorkerProducerType] `json:"type"`
}

func (r QueueProducersMqWorkerProducerParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r QueueProducersMqWorkerProducerParam) implementsQueueProducersUnionParam() {}

type QueueProducersMqR2ProducerParam struct {
	BucketName param.Field[string]                         `json:"bucket_name"`
	Type       param.Field[QueueProducersMqR2ProducerType] `json:"type"`
}

func (r QueueProducersMqR2ProducerParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r QueueProducersMqR2ProducerParam) implementsQueueProducersUnionParam() {}

type QueueSettingsParam struct {
	// Number of seconds to delay delivery of all messages to consumers.
	DeliveryDelay param.Field[float64] `json:"delivery_delay"`
	// Indicates if message delivery to consumers is currently paused.
	DeliveryPaused param.Field[bool] `json:"delivery_paused"`
	// Number of seconds after which an unconsumed message will be delayed.
	MessageRetentionPeriod param.Field[float64] `json:"message_retention_period"`
}

func (r QueueSettingsParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type QueueDeleteResponse struct {
	Errors   []shared.ResponseInfo `json:"errors"`
	Messages []string              `json:"messages"`
	// Indicates if the API call was successful or not.
	Success QueueDeleteResponseSuccess `json:"success"`
	JSON    queueDeleteResponseJSON    `json:"-"`
}

// queueDeleteResponseJSON contains the JSON metadata for the struct
// [QueueDeleteResponse]
type queueDeleteResponseJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *QueueDeleteResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r queueDeleteResponseJSON) RawJSON() string {
	return r.raw
}

// Indicates if the API call was successful or not.
type QueueDeleteResponseSuccess bool

const (
	QueueDeleteResponseSuccessTrue QueueDeleteResponseSuccess = true
)

func (r QueueDeleteResponseSuccess) IsKnown() bool {
	switch r {
	case QueueDeleteResponseSuccessTrue:
		return true
	}
	return false
}

// Best-effort metrics for the queue. Values may be approximate due to the
// distributed nature of queues.
type QueueGetMetricsResponse struct {
	// The size in bytes of unacknowledged messages in the queue.
	BacklogBytes float64 `json:"backlog_bytes" api:"required"`
	// The number of unacknowledged messages in the queue.
	BacklogCount float64 `json:"backlog_count" api:"required"`
	// Unix timestamp in milliseconds of the oldest unacknowledged message in the
	// queue. Returns 0 if unknown.
	OldestMessageTimestampMs float64                     `json:"oldest_message_timestamp_ms" api:"required"`
	JSON                     queueGetMetricsResponseJSON `json:"-"`
}

// queueGetMetricsResponseJSON contains the JSON metadata for the struct
// [QueueGetMetricsResponse]
type queueGetMetricsResponseJSON struct {
	BacklogBytes             apijson.Field
	BacklogCount             apijson.Field
	OldestMessageTimestampMs apijson.Field
	raw                      string
	ExtraFields              map[string]apijson.Field
}

func (r *QueueGetMetricsResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r queueGetMetricsResponseJSON) RawJSON() string {
	return r.raw
}

type QueueNewParams struct {
	// A Resource identifier.
	AccountID    param.Field[string]                     `path:"account_id" api:"required"`
	QueueName    param.Field[string]                     `json:"queue_name" api:"required"`
	Jurisdiction param.Field[QueueNewParamsJurisdiction] `json:"jurisdiction"`
	// Optional delivery and message retention settings for the new queue.
	Settings param.Field[QueueNewParamsSettings] `json:"settings"`
}

func (r QueueNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type QueueNewParamsJurisdiction string

const (
	QueueNewParamsJurisdictionEu      QueueNewParamsJurisdiction = "eu"
	QueueNewParamsJurisdictionUs      QueueNewParamsJurisdiction = "us"
	QueueNewParamsJurisdictionFedramp QueueNewParamsJurisdiction = "fedramp"
)

func (r QueueNewParamsJurisdiction) IsKnown() bool {
	switch r {
	case QueueNewParamsJurisdictionEu, QueueNewParamsJurisdictionUs, QueueNewParamsJurisdictionFedramp:
		return true
	}
	return false
}

// Optional delivery and message retention settings for the new queue.
type QueueNewParamsSettings struct {
	// Number of seconds to delay delivery of all messages to consumers.
	DeliveryDelay param.Field[int64] `json:"delivery_delay"`
	// Number of seconds to retain unconsumed messages before they expire. The maximum
	// is 86400 seconds (24 hours) on the Workers Free plan.
	MessageRetentionPeriod param.Field[int64] `json:"message_retention_period"`
}

func (r QueueNewParamsSettings) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type QueueNewResponseEnvelope struct {
	Errors   []shared.ResponseInfo `json:"errors"`
	Messages []string              `json:"messages"`
	Result   Queue                 `json:"result"`
	// Indicates if the API call was successful or not.
	Success QueueNewResponseEnvelopeSuccess `json:"success"`
	JSON    queueNewResponseEnvelopeJSON    `json:"-"`
}

// queueNewResponseEnvelopeJSON contains the JSON metadata for the struct
// [QueueNewResponseEnvelope]
type queueNewResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *QueueNewResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r queueNewResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Indicates if the API call was successful or not.
type QueueNewResponseEnvelopeSuccess bool

const (
	QueueNewResponseEnvelopeSuccessTrue QueueNewResponseEnvelopeSuccess = true
)

func (r QueueNewResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case QueueNewResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type QueueUpdateParams struct {
	// A Resource identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	Queue     QueueParam          `json:"queue"`
}

func (r QueueUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r.Queue)
}

type QueueUpdateResponseEnvelope struct {
	Errors   []shared.ResponseInfo `json:"errors"`
	Messages []string              `json:"messages"`
	Result   Queue                 `json:"result"`
	// Indicates if the API call was successful or not.
	Success QueueUpdateResponseEnvelopeSuccess `json:"success"`
	JSON    queueUpdateResponseEnvelopeJSON    `json:"-"`
}

// queueUpdateResponseEnvelopeJSON contains the JSON metadata for the struct
// [QueueUpdateResponseEnvelope]
type queueUpdateResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *QueueUpdateResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r queueUpdateResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Indicates if the API call was successful or not.
type QueueUpdateResponseEnvelopeSuccess bool

const (
	QueueUpdateResponseEnvelopeSuccessTrue QueueUpdateResponseEnvelopeSuccess = true
)

func (r QueueUpdateResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case QueueUpdateResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type QueueListParams struct {
	// A Resource identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Page number of queues, starting at 1.
	Page param.Field[int64] `query:"page"`
	// Number of queues per page. Takes precedence over the legacy perPage query
	// parameter.
	PerPage param.Field[int64] `query:"per_page"`
}

// URLQuery serializes [QueueListParams]'s query parameters as `url.Values`.
func (r QueueListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type QueueDeleteParams struct {
	// A Resource identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type QueueEditParams struct {
	// A Resource identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	Queue     QueueParam          `json:"queue"`
}

func (r QueueEditParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r.Queue)
}

type QueueEditResponseEnvelope struct {
	Errors   []shared.ResponseInfo `json:"errors"`
	Messages []string              `json:"messages"`
	Result   Queue                 `json:"result"`
	// Indicates if the API call was successful or not.
	Success QueueEditResponseEnvelopeSuccess `json:"success"`
	JSON    queueEditResponseEnvelopeJSON    `json:"-"`
}

// queueEditResponseEnvelopeJSON contains the JSON metadata for the struct
// [QueueEditResponseEnvelope]
type queueEditResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *QueueEditResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r queueEditResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Indicates if the API call was successful or not.
type QueueEditResponseEnvelopeSuccess bool

const (
	QueueEditResponseEnvelopeSuccessTrue QueueEditResponseEnvelopeSuccess = true
)

func (r QueueEditResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case QueueEditResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type QueueGetParams struct {
	// A Resource identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type QueueGetResponseEnvelope struct {
	Errors   []shared.ResponseInfo `json:"errors"`
	Messages []string              `json:"messages"`
	Result   Queue                 `json:"result"`
	// Indicates if the API call was successful or not.
	Success QueueGetResponseEnvelopeSuccess `json:"success"`
	JSON    queueGetResponseEnvelopeJSON    `json:"-"`
}

// queueGetResponseEnvelopeJSON contains the JSON metadata for the struct
// [QueueGetResponseEnvelope]
type queueGetResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *QueueGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r queueGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Indicates if the API call was successful or not.
type QueueGetResponseEnvelopeSuccess bool

const (
	QueueGetResponseEnvelopeSuccessTrue QueueGetResponseEnvelopeSuccess = true
)

func (r QueueGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case QueueGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type QueueGetMetricsParams struct {
	// A Resource identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type QueueGetMetricsResponseEnvelope struct {
	Errors   []shared.ResponseInfo `json:"errors"`
	Messages []string              `json:"messages"`
	// Best-effort metrics for the queue. Values may be approximate due to the
	// distributed nature of queues.
	Result QueueGetMetricsResponse `json:"result"`
	// Indicates if the API call was successful or not.
	Success QueueGetMetricsResponseEnvelopeSuccess `json:"success"`
	JSON    queueGetMetricsResponseEnvelopeJSON    `json:"-"`
}

// queueGetMetricsResponseEnvelopeJSON contains the JSON metadata for the struct
// [QueueGetMetricsResponseEnvelope]
type queueGetMetricsResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *QueueGetMetricsResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r queueGetMetricsResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

// Indicates if the API call was successful or not.
type QueueGetMetricsResponseEnvelopeSuccess bool

const (
	QueueGetMetricsResponseEnvelopeSuccessTrue QueueGetMetricsResponseEnvelopeSuccess = true
)

func (r QueueGetMetricsResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case QueueGetMetricsResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
