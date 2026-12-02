// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package email_security

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/cloudflare/cloudflare-go/v7/internal/apijson"
	"github.com/cloudflare/cloudflare-go/v7/internal/apiquery"
	"github.com/cloudflare/cloudflare-go/v7/internal/param"
	"github.com/cloudflare/cloudflare-go/v7/internal/requestconfig"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/cloudflare/cloudflare-go/v7/packages/pagination"
)

// SubmissionService contains methods and other services that help with interacting
// with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSubmissionService] method instead.
type SubmissionService struct {
	Options []option.RequestOption
}

// NewSubmissionService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewSubmissionService(opts ...option.RequestOption) (r *SubmissionService) {
	r = &SubmissionService{}
	r.Options = opts
	return
}

// Submits messages for reclassification or to report missed detections.
func (r *SubmissionService) New(ctx context.Context, params SubmissionNewParams, opts ...option.RequestOption) (res *SubmissionNewResponse, err error) {
	var env SubmissionNewResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/email-security/submissions", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Returns information for submissions made to reclassify emails. Shows the status,
// outcome, and disposition changes for reclassification requests made by users or
// the security team. Useful for tracking false positive/negative reports.
func (r *SubmissionService) List(ctx context.Context, params SubmissionListParams, opts ...option.RequestOption) (res *pagination.V4PagePaginationArray[SubmissionListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/email-security/submissions", params.AccountID)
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

// Returns information for submissions made to reclassify emails. Shows the status,
// outcome, and disposition changes for reclassification requests made by users or
// the security team. Useful for tracking false positive/negative reports.
func (r *SubmissionService) ListAutoPaging(ctx context.Context, params SubmissionListParams, opts ...option.RequestOption) *pagination.V4PagePaginationArrayAutoPager[SubmissionListResponse] {
	return pagination.NewV4PagePaginationArrayAutoPager(r.List(ctx, params, opts...))
}

type SubmissionNewResponse struct {
	Results []SubmissionNewResponseResult `json:"results" api:"required"`
	JSON    submissionNewResponseJSON     `json:"-"`
}

// submissionNewResponseJSON contains the JSON metadata for the struct
// [SubmissionNewResponse]
type submissionNewResponseJSON struct {
	Results     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubmissionNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r submissionNewResponseJSON) RawJSON() string {
	return r.raw
}

type SubmissionNewResponseResult struct {
	ID       string                          `json:"id" api:"required"`
	Accepted bool                            `json:"accepted" api:"required"`
	Error    string                          `json:"error" api:"nullable"`
	JSON     submissionNewResponseResultJSON `json:"-"`
}

// submissionNewResponseResultJSON contains the JSON metadata for the struct
// [SubmissionNewResponseResult]
type submissionNewResponseResultJSON struct {
	ID          apijson.Field
	Accepted    apijson.Field
	Error       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubmissionNewResponseResult) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r submissionNewResponseResultJSON) RawJSON() string {
	return r.raw
}

type SubmissionListResponse struct {
	// When the submission was requested (UTC).
	RequestedAt    time.Time                            `json:"requested_at" api:"required" format:"date-time"`
	SubmissionID   string                               `json:"submission_id" api:"required"`
	CustomerStatus SubmissionListResponseCustomerStatus `json:"customer_status" api:"nullable"`
	// The disposition a message is submitted to have.
	EscalatedAs SubmissionListResponseEscalatedAs `json:"escalated_as" api:"nullable"`
	// When the submission was escalated to the security team.
	EscalatedAt time.Time `json:"escalated_at" api:"nullable" format:"date-time"`
	// Email address of the user who escalated the submission.
	EscalatedBy string `json:"escalated_by" api:"nullable"`
	// Submission ID of the escalated team submission, when this user submission was
	// escalated.
	EscalatedSubmissionID string `json:"escalated_submission_id" api:"nullable"`
	// The disposition a message is submitted to have.
	OriginalDisposition SubmissionListResponseOriginalDisposition `json:"original_disposition" api:"nullable"`
	// EDF hash of the original message.
	OriginalEdfHash string `json:"original_edf_hash" api:"nullable"`
	// The postfix ID of the original message that was submitted.
	OriginalPostfixID string `json:"original_postfix_id" api:"nullable"`
	// Processing outcome of the submission.
	Outcome string `json:"outcome" api:"nullable"`
	// The disposition a message is submitted to have.
	OutcomeDisposition SubmissionListResponseOutcomeDisposition `json:"outcome_disposition" api:"nullable"`
	// Email address of the user who requested the submission.
	RequestedBy string `json:"requested_by" api:"nullable"`
	// The disposition a message is submitted to have.
	RequestedDisposition SubmissionListResponseRequestedDisposition `json:"requested_disposition" api:"nullable"`
	// Deprecated, use `requested_at` instead.
	//
	// Deprecated: Use `requested_at` instead.
	RequestedTs string `json:"requested_ts"`
	// Processing status of the submission.
	Status string `json:"status" api:"nullable"`
	// Subject line of the submitted message.
	Subject string `json:"subject" api:"nullable"`
	// Indicates whether a team member or an end user created the submission.
	Type SubmissionListResponseType `json:"type" api:"nullable"`
	JSON submissionListResponseJSON `json:"-"`
}

// submissionListResponseJSON contains the JSON metadata for the struct
// [SubmissionListResponse]
type submissionListResponseJSON struct {
	RequestedAt           apijson.Field
	SubmissionID          apijson.Field
	CustomerStatus        apijson.Field
	EscalatedAs           apijson.Field
	EscalatedAt           apijson.Field
	EscalatedBy           apijson.Field
	EscalatedSubmissionID apijson.Field
	OriginalDisposition   apijson.Field
	OriginalEdfHash       apijson.Field
	OriginalPostfixID     apijson.Field
	Outcome               apijson.Field
	OutcomeDisposition    apijson.Field
	RequestedBy           apijson.Field
	RequestedDisposition  apijson.Field
	RequestedTs           apijson.Field
	Status                apijson.Field
	Subject               apijson.Field
	Type                  apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *SubmissionListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r submissionListResponseJSON) RawJSON() string {
	return r.raw
}

type SubmissionListResponseCustomerStatus string

const (
	SubmissionListResponseCustomerStatusEscalated  SubmissionListResponseCustomerStatus = "escalated"
	SubmissionListResponseCustomerStatusReviewed   SubmissionListResponseCustomerStatus = "reviewed"
	SubmissionListResponseCustomerStatusUnreviewed SubmissionListResponseCustomerStatus = "unreviewed"
)

func (r SubmissionListResponseCustomerStatus) IsKnown() bool {
	switch r {
	case SubmissionListResponseCustomerStatusEscalated, SubmissionListResponseCustomerStatusReviewed, SubmissionListResponseCustomerStatusUnreviewed:
		return true
	}
	return false
}

// The disposition a message is submitted to have.
type SubmissionListResponseEscalatedAs string

const (
	SubmissionListResponseEscalatedAsMalicious  SubmissionListResponseEscalatedAs = "MALICIOUS"
	SubmissionListResponseEscalatedAsSuspicious SubmissionListResponseEscalatedAs = "SUSPICIOUS"
	SubmissionListResponseEscalatedAsSpoof      SubmissionListResponseEscalatedAs = "SPOOF"
	SubmissionListResponseEscalatedAsSpam       SubmissionListResponseEscalatedAs = "SPAM"
	SubmissionListResponseEscalatedAsBulk       SubmissionListResponseEscalatedAs = "BULK"
	SubmissionListResponseEscalatedAsNone       SubmissionListResponseEscalatedAs = "NONE"
)

func (r SubmissionListResponseEscalatedAs) IsKnown() bool {
	switch r {
	case SubmissionListResponseEscalatedAsMalicious, SubmissionListResponseEscalatedAsSuspicious, SubmissionListResponseEscalatedAsSpoof, SubmissionListResponseEscalatedAsSpam, SubmissionListResponseEscalatedAsBulk, SubmissionListResponseEscalatedAsNone:
		return true
	}
	return false
}

// The disposition a message is submitted to have.
type SubmissionListResponseOriginalDisposition string

const (
	SubmissionListResponseOriginalDispositionMalicious  SubmissionListResponseOriginalDisposition = "MALICIOUS"
	SubmissionListResponseOriginalDispositionSuspicious SubmissionListResponseOriginalDisposition = "SUSPICIOUS"
	SubmissionListResponseOriginalDispositionSpoof      SubmissionListResponseOriginalDisposition = "SPOOF"
	SubmissionListResponseOriginalDispositionSpam       SubmissionListResponseOriginalDisposition = "SPAM"
	SubmissionListResponseOriginalDispositionBulk       SubmissionListResponseOriginalDisposition = "BULK"
	SubmissionListResponseOriginalDispositionNone       SubmissionListResponseOriginalDisposition = "NONE"
)

func (r SubmissionListResponseOriginalDisposition) IsKnown() bool {
	switch r {
	case SubmissionListResponseOriginalDispositionMalicious, SubmissionListResponseOriginalDispositionSuspicious, SubmissionListResponseOriginalDispositionSpoof, SubmissionListResponseOriginalDispositionSpam, SubmissionListResponseOriginalDispositionBulk, SubmissionListResponseOriginalDispositionNone:
		return true
	}
	return false
}

// The disposition a message is submitted to have.
type SubmissionListResponseOutcomeDisposition string

const (
	SubmissionListResponseOutcomeDispositionMalicious  SubmissionListResponseOutcomeDisposition = "MALICIOUS"
	SubmissionListResponseOutcomeDispositionSuspicious SubmissionListResponseOutcomeDisposition = "SUSPICIOUS"
	SubmissionListResponseOutcomeDispositionSpoof      SubmissionListResponseOutcomeDisposition = "SPOOF"
	SubmissionListResponseOutcomeDispositionSpam       SubmissionListResponseOutcomeDisposition = "SPAM"
	SubmissionListResponseOutcomeDispositionBulk       SubmissionListResponseOutcomeDisposition = "BULK"
	SubmissionListResponseOutcomeDispositionNone       SubmissionListResponseOutcomeDisposition = "NONE"
)

func (r SubmissionListResponseOutcomeDisposition) IsKnown() bool {
	switch r {
	case SubmissionListResponseOutcomeDispositionMalicious, SubmissionListResponseOutcomeDispositionSuspicious, SubmissionListResponseOutcomeDispositionSpoof, SubmissionListResponseOutcomeDispositionSpam, SubmissionListResponseOutcomeDispositionBulk, SubmissionListResponseOutcomeDispositionNone:
		return true
	}
	return false
}

// The disposition a message is submitted to have.
type SubmissionListResponseRequestedDisposition string

const (
	SubmissionListResponseRequestedDispositionMalicious  SubmissionListResponseRequestedDisposition = "MALICIOUS"
	SubmissionListResponseRequestedDispositionSuspicious SubmissionListResponseRequestedDisposition = "SUSPICIOUS"
	SubmissionListResponseRequestedDispositionSpoof      SubmissionListResponseRequestedDisposition = "SPOOF"
	SubmissionListResponseRequestedDispositionSpam       SubmissionListResponseRequestedDisposition = "SPAM"
	SubmissionListResponseRequestedDispositionBulk       SubmissionListResponseRequestedDisposition = "BULK"
	SubmissionListResponseRequestedDispositionNone       SubmissionListResponseRequestedDisposition = "NONE"
)

func (r SubmissionListResponseRequestedDisposition) IsKnown() bool {
	switch r {
	case SubmissionListResponseRequestedDispositionMalicious, SubmissionListResponseRequestedDispositionSuspicious, SubmissionListResponseRequestedDispositionSpoof, SubmissionListResponseRequestedDispositionSpam, SubmissionListResponseRequestedDispositionBulk, SubmissionListResponseRequestedDispositionNone:
		return true
	}
	return false
}

// Indicates whether a team member or an end user created the submission.
type SubmissionListResponseType string

const (
	SubmissionListResponseTypeTeam SubmissionListResponseType = "Team"
	SubmissionListResponseTypeUser SubmissionListResponseType = "User"
)

func (r SubmissionListResponseType) IsKnown() bool {
	switch r {
	case SubmissionListResponseTypeTeam, SubmissionListResponseTypeUser:
		return true
	}
	return false
}

type SubmissionNewParams struct {
	// Identifier.
	AccountID param.Field[string]          `path:"account_id" api:"required"`
	Body      SubmissionNewParamsBodyUnion `json:"body" api:"required"`
}

func (r SubmissionNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r.Body)
}

type SubmissionNewParamsBody struct {
	Messages param.Field[interface{}]                 `json:"messages" api:"required"`
	Type     param.Field[SubmissionNewParamsBodyType] `json:"type" api:"required"`
}

func (r SubmissionNewParamsBody) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r SubmissionNewParamsBody) implementsSubmissionNewParamsBodyUnion() {}

// Satisfied by [email_security.SubmissionNewParamsBodyReclassification],
// [email_security.SubmissionNewParamsBodyMissedDetection],
// [SubmissionNewParamsBody].
type SubmissionNewParamsBodyUnion interface {
	implementsSubmissionNewParamsBodyUnion()
}

type SubmissionNewParamsBodyReclassification struct {
	Messages param.Field[[]SubmissionNewParamsBodyReclassificationMessage] `json:"messages" api:"required"`
	Type     param.Field[SubmissionNewParamsBodyReclassificationType]      `json:"type" api:"required"`
}

func (r SubmissionNewParamsBodyReclassification) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r SubmissionNewParamsBodyReclassification) implementsSubmissionNewParamsBodyUnion() {}

type SubmissionNewParamsBodyReclassificationMessage struct {
	// Alert ID of the detection to reclassify.
	AlertID param.Field[string] `json:"alert_id" api:"required"`
	// The disposition a message is submitted to have.
	ExpectedDisposition param.Field[SubmissionNewParamsBodyReclassificationMessagesExpectedDisposition] `json:"expected_disposition" api:"required"`
	// Submission ID of the original user submission, when reclassifying an escalated
	// user report.
	EscalatedSubmissionID param.Field[string] `json:"escalated_submission_id"`
}

func (r SubmissionNewParamsBodyReclassificationMessage) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The disposition a message is submitted to have.
type SubmissionNewParamsBodyReclassificationMessagesExpectedDisposition string

const (
	SubmissionNewParamsBodyReclassificationMessagesExpectedDispositionMalicious  SubmissionNewParamsBodyReclassificationMessagesExpectedDisposition = "MALICIOUS"
	SubmissionNewParamsBodyReclassificationMessagesExpectedDispositionSuspicious SubmissionNewParamsBodyReclassificationMessagesExpectedDisposition = "SUSPICIOUS"
	SubmissionNewParamsBodyReclassificationMessagesExpectedDispositionSpoof      SubmissionNewParamsBodyReclassificationMessagesExpectedDisposition = "SPOOF"
	SubmissionNewParamsBodyReclassificationMessagesExpectedDispositionSpam       SubmissionNewParamsBodyReclassificationMessagesExpectedDisposition = "SPAM"
	SubmissionNewParamsBodyReclassificationMessagesExpectedDispositionBulk       SubmissionNewParamsBodyReclassificationMessagesExpectedDisposition = "BULK"
	SubmissionNewParamsBodyReclassificationMessagesExpectedDispositionNone       SubmissionNewParamsBodyReclassificationMessagesExpectedDisposition = "NONE"
)

func (r SubmissionNewParamsBodyReclassificationMessagesExpectedDisposition) IsKnown() bool {
	switch r {
	case SubmissionNewParamsBodyReclassificationMessagesExpectedDispositionMalicious, SubmissionNewParamsBodyReclassificationMessagesExpectedDispositionSuspicious, SubmissionNewParamsBodyReclassificationMessagesExpectedDispositionSpoof, SubmissionNewParamsBodyReclassificationMessagesExpectedDispositionSpam, SubmissionNewParamsBodyReclassificationMessagesExpectedDispositionBulk, SubmissionNewParamsBodyReclassificationMessagesExpectedDispositionNone:
		return true
	}
	return false
}

type SubmissionNewParamsBodyReclassificationType string

const (
	SubmissionNewParamsBodyReclassificationTypeReclassification SubmissionNewParamsBodyReclassificationType = "reclassification"
)

func (r SubmissionNewParamsBodyReclassificationType) IsKnown() bool {
	switch r {
	case SubmissionNewParamsBodyReclassificationTypeReclassification:
		return true
	}
	return false
}

type SubmissionNewParamsBodyMissedDetection struct {
	Messages param.Field[[]SubmissionNewParamsBodyMissedDetectionMessage] `json:"messages" api:"required"`
	Type     param.Field[SubmissionNewParamsBodyMissedDetectionType]      `json:"type" api:"required"`
}

func (r SubmissionNewParamsBodyMissedDetection) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r SubmissionNewParamsBodyMissedDetection) implementsSubmissionNewParamsBodyUnion() {}

type SubmissionNewParamsBodyMissedDetectionMessage struct {
	// The disposition a message is submitted to have.
	ExpectedDisposition param.Field[SubmissionNewParamsBodyMissedDetectionMessagesExpectedDisposition] `json:"expected_disposition" api:"required"`
	// Message-ID header value of the reported message.
	MessageID param.Field[string] `json:"message_id" api:"required"`
	// The identifier of the message.
	PostfixID param.Field[string] `json:"postfix_id" api:"required"`
	// Recipient email addresses of the reported message.
	RecipientEmails param.Field[[]string] `json:"recipient_emails" api:"required"`
	// Base64 encoded content of the EML file.
	EmlContent param.Field[string] `json:"eml_content"`
	// Submission ID of the original user submission, when escalating an escalated user
	// report.
	EscalatedSubmissionID param.Field[string] `json:"escalated_submission_id"`
}

func (r SubmissionNewParamsBodyMissedDetectionMessage) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The disposition a message is submitted to have.
type SubmissionNewParamsBodyMissedDetectionMessagesExpectedDisposition string

const (
	SubmissionNewParamsBodyMissedDetectionMessagesExpectedDispositionMalicious  SubmissionNewParamsBodyMissedDetectionMessagesExpectedDisposition = "MALICIOUS"
	SubmissionNewParamsBodyMissedDetectionMessagesExpectedDispositionSuspicious SubmissionNewParamsBodyMissedDetectionMessagesExpectedDisposition = "SUSPICIOUS"
	SubmissionNewParamsBodyMissedDetectionMessagesExpectedDispositionSpoof      SubmissionNewParamsBodyMissedDetectionMessagesExpectedDisposition = "SPOOF"
	SubmissionNewParamsBodyMissedDetectionMessagesExpectedDispositionSpam       SubmissionNewParamsBodyMissedDetectionMessagesExpectedDisposition = "SPAM"
	SubmissionNewParamsBodyMissedDetectionMessagesExpectedDispositionBulk       SubmissionNewParamsBodyMissedDetectionMessagesExpectedDisposition = "BULK"
	SubmissionNewParamsBodyMissedDetectionMessagesExpectedDispositionNone       SubmissionNewParamsBodyMissedDetectionMessagesExpectedDisposition = "NONE"
)

func (r SubmissionNewParamsBodyMissedDetectionMessagesExpectedDisposition) IsKnown() bool {
	switch r {
	case SubmissionNewParamsBodyMissedDetectionMessagesExpectedDispositionMalicious, SubmissionNewParamsBodyMissedDetectionMessagesExpectedDispositionSuspicious, SubmissionNewParamsBodyMissedDetectionMessagesExpectedDispositionSpoof, SubmissionNewParamsBodyMissedDetectionMessagesExpectedDispositionSpam, SubmissionNewParamsBodyMissedDetectionMessagesExpectedDispositionBulk, SubmissionNewParamsBodyMissedDetectionMessagesExpectedDispositionNone:
		return true
	}
	return false
}

type SubmissionNewParamsBodyMissedDetectionType string

const (
	SubmissionNewParamsBodyMissedDetectionTypeMissedDetection SubmissionNewParamsBodyMissedDetectionType = "missed_detection"
)

func (r SubmissionNewParamsBodyMissedDetectionType) IsKnown() bool {
	switch r {
	case SubmissionNewParamsBodyMissedDetectionTypeMissedDetection:
		return true
	}
	return false
}

type SubmissionNewParamsBodyType string

const (
	SubmissionNewParamsBodyTypeReclassification SubmissionNewParamsBodyType = "reclassification"
	SubmissionNewParamsBodyTypeMissedDetection  SubmissionNewParamsBodyType = "missed_detection"
)

func (r SubmissionNewParamsBodyType) IsKnown() bool {
	switch r {
	case SubmissionNewParamsBodyTypeReclassification, SubmissionNewParamsBodyTypeMissedDetection:
		return true
	}
	return false
}

type SubmissionNewResponseEnvelope struct {
	Errors   []SubmissionNewResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []SubmissionNewResponseEnvelopeMessages `json:"messages" api:"required"`
	Result   SubmissionNewResponse                   `json:"result" api:"required"`
	// Whether the API call was successful.
	Success SubmissionNewResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    submissionNewResponseEnvelopeJSON    `json:"-"`
}

// submissionNewResponseEnvelopeJSON contains the JSON metadata for the struct
// [SubmissionNewResponseEnvelope]
type submissionNewResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubmissionNewResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r submissionNewResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type SubmissionNewResponseEnvelopeErrors struct {
	Code             int64                                     `json:"code" api:"required"`
	Message          string                                    `json:"message" api:"required"`
	DocumentationURL string                                    `json:"documentation_url"`
	Source           SubmissionNewResponseEnvelopeErrorsSource `json:"source"`
	JSON             submissionNewResponseEnvelopeErrorsJSON   `json:"-"`
}

// submissionNewResponseEnvelopeErrorsJSON contains the JSON metadata for the
// struct [SubmissionNewResponseEnvelopeErrors]
type submissionNewResponseEnvelopeErrorsJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *SubmissionNewResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r submissionNewResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type SubmissionNewResponseEnvelopeErrorsSource struct {
	Pointer string                                        `json:"pointer"`
	JSON    submissionNewResponseEnvelopeErrorsSourceJSON `json:"-"`
}

// submissionNewResponseEnvelopeErrorsSourceJSON contains the JSON metadata for the
// struct [SubmissionNewResponseEnvelopeErrorsSource]
type submissionNewResponseEnvelopeErrorsSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubmissionNewResponseEnvelopeErrorsSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r submissionNewResponseEnvelopeErrorsSourceJSON) RawJSON() string {
	return r.raw
}

type SubmissionNewResponseEnvelopeMessages struct {
	Code             int64                                       `json:"code" api:"required"`
	Message          string                                      `json:"message" api:"required"`
	DocumentationURL string                                      `json:"documentation_url"`
	Source           SubmissionNewResponseEnvelopeMessagesSource `json:"source"`
	JSON             submissionNewResponseEnvelopeMessagesJSON   `json:"-"`
}

// submissionNewResponseEnvelopeMessagesJSON contains the JSON metadata for the
// struct [SubmissionNewResponseEnvelopeMessages]
type submissionNewResponseEnvelopeMessagesJSON struct {
	Code             apijson.Field
	Message          apijson.Field
	DocumentationURL apijson.Field
	Source           apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *SubmissionNewResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r submissionNewResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type SubmissionNewResponseEnvelopeMessagesSource struct {
	Pointer string                                          `json:"pointer"`
	JSON    submissionNewResponseEnvelopeMessagesSourceJSON `json:"-"`
}

// submissionNewResponseEnvelopeMessagesSourceJSON contains the JSON metadata for
// the struct [SubmissionNewResponseEnvelopeMessagesSource]
type submissionNewResponseEnvelopeMessagesSourceJSON struct {
	Pointer     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SubmissionNewResponseEnvelopeMessagesSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r submissionNewResponseEnvelopeMessagesSourceJSON) RawJSON() string {
	return r.raw
}

// Whether the API call was successful.
type SubmissionNewResponseEnvelopeSuccess bool

const (
	SubmissionNewResponseEnvelopeSuccessTrue SubmissionNewResponseEnvelopeSuccess = true
)

func (r SubmissionNewResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case SubmissionNewResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type SubmissionListParams struct {
	// Identifier.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// The sorting direction.
	Direction param.Field[SubmissionListParamsDirection] `query:"direction"`
	// The end of the search date range. Defaults to `now`.
	End param.Field[time.Time] `query:"end" format:"date-time"`
	// When true, return only submissions that were escalated by an end user (vs. by
	// the security team). When false, return only submissions that were not escalated
	// by an end user. When omitted, no filter is applied.
	EscalatedFromUser param.Field[bool] `query:"escalated_from_user"`
	// Field to sort by.
	Order param.Field[SubmissionListParamsOrder] `query:"order"`
	// The disposition a message is submitted to have.
	OriginalDisposition param.Field[SubmissionListParamsOriginalDisposition] `query:"original_disposition"`
	// The disposition a message is submitted to have.
	OutcomeDisposition param.Field[SubmissionListParamsOutcomeDisposition] `query:"outcome_disposition"`
	// Current page within paginated list of results.
	Page param.Field[int64] `query:"page"`
	// The number of results per page. Maximum value is 1000.
	PerPage param.Field[int64] `query:"per_page"`
	// Search term for filtering submissions.
	Query param.Field[string] `query:"query"`
	// The disposition a message is submitted to have.
	RequestedDisposition param.Field[SubmissionListParamsRequestedDisposition] `query:"requested_disposition"`
	// The beginning of the search date range. Defaults to `now - 30 days`.
	Start param.Field[time.Time] `query:"start" format:"date-time"`
	// Filter by review status — `escalated`, `reviewed`, or `unreviewed`.
	Status param.Field[string] `query:"status"`
	// Filter by a specific submission ID.
	SubmissionID param.Field[string] `query:"submission_id"`
	// Filter by who created the submission — `TEAM` for security team members or
	// `USER` for end users.
	Type param.Field[SubmissionListParamsType] `query:"type"`
}

// URLQuery serializes [SubmissionListParams]'s query parameters as `url.Values`.
func (r SubmissionListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// The sorting direction.
type SubmissionListParamsDirection string

const (
	SubmissionListParamsDirectionAsc  SubmissionListParamsDirection = "asc"
	SubmissionListParamsDirectionDesc SubmissionListParamsDirection = "desc"
)

func (r SubmissionListParamsDirection) IsKnown() bool {
	switch r {
	case SubmissionListParamsDirectionAsc, SubmissionListParamsDirectionDesc:
		return true
	}
	return false
}

// Field to sort by.
type SubmissionListParamsOrder string

const (
	SubmissionListParamsOrderSubmissionID         SubmissionListParamsOrder = "submission_id"
	SubmissionListParamsOrderSubject              SubmissionListParamsOrder = "subject"
	SubmissionListParamsOrderOriginalDisposition  SubmissionListParamsOrder = "original_disposition"
	SubmissionListParamsOrderRequestedDisposition SubmissionListParamsOrder = "requested_disposition"
	SubmissionListParamsOrderOutcomeDisposition   SubmissionListParamsOrder = "outcome_disposition"
	SubmissionListParamsOrderRequestedAt          SubmissionListParamsOrder = "requested_at"
)

func (r SubmissionListParamsOrder) IsKnown() bool {
	switch r {
	case SubmissionListParamsOrderSubmissionID, SubmissionListParamsOrderSubject, SubmissionListParamsOrderOriginalDisposition, SubmissionListParamsOrderRequestedDisposition, SubmissionListParamsOrderOutcomeDisposition, SubmissionListParamsOrderRequestedAt:
		return true
	}
	return false
}

// The disposition a message is submitted to have.
type SubmissionListParamsOriginalDisposition string

const (
	SubmissionListParamsOriginalDispositionMalicious  SubmissionListParamsOriginalDisposition = "MALICIOUS"
	SubmissionListParamsOriginalDispositionSuspicious SubmissionListParamsOriginalDisposition = "SUSPICIOUS"
	SubmissionListParamsOriginalDispositionSpoof      SubmissionListParamsOriginalDisposition = "SPOOF"
	SubmissionListParamsOriginalDispositionSpam       SubmissionListParamsOriginalDisposition = "SPAM"
	SubmissionListParamsOriginalDispositionBulk       SubmissionListParamsOriginalDisposition = "BULK"
	SubmissionListParamsOriginalDispositionNone       SubmissionListParamsOriginalDisposition = "NONE"
)

func (r SubmissionListParamsOriginalDisposition) IsKnown() bool {
	switch r {
	case SubmissionListParamsOriginalDispositionMalicious, SubmissionListParamsOriginalDispositionSuspicious, SubmissionListParamsOriginalDispositionSpoof, SubmissionListParamsOriginalDispositionSpam, SubmissionListParamsOriginalDispositionBulk, SubmissionListParamsOriginalDispositionNone:
		return true
	}
	return false
}

// The disposition a message is submitted to have.
type SubmissionListParamsOutcomeDisposition string

const (
	SubmissionListParamsOutcomeDispositionMalicious  SubmissionListParamsOutcomeDisposition = "MALICIOUS"
	SubmissionListParamsOutcomeDispositionSuspicious SubmissionListParamsOutcomeDisposition = "SUSPICIOUS"
	SubmissionListParamsOutcomeDispositionSpoof      SubmissionListParamsOutcomeDisposition = "SPOOF"
	SubmissionListParamsOutcomeDispositionSpam       SubmissionListParamsOutcomeDisposition = "SPAM"
	SubmissionListParamsOutcomeDispositionBulk       SubmissionListParamsOutcomeDisposition = "BULK"
	SubmissionListParamsOutcomeDispositionNone       SubmissionListParamsOutcomeDisposition = "NONE"
)

func (r SubmissionListParamsOutcomeDisposition) IsKnown() bool {
	switch r {
	case SubmissionListParamsOutcomeDispositionMalicious, SubmissionListParamsOutcomeDispositionSuspicious, SubmissionListParamsOutcomeDispositionSpoof, SubmissionListParamsOutcomeDispositionSpam, SubmissionListParamsOutcomeDispositionBulk, SubmissionListParamsOutcomeDispositionNone:
		return true
	}
	return false
}

// The disposition a message is submitted to have.
type SubmissionListParamsRequestedDisposition string

const (
	SubmissionListParamsRequestedDispositionMalicious  SubmissionListParamsRequestedDisposition = "MALICIOUS"
	SubmissionListParamsRequestedDispositionSuspicious SubmissionListParamsRequestedDisposition = "SUSPICIOUS"
	SubmissionListParamsRequestedDispositionSpoof      SubmissionListParamsRequestedDisposition = "SPOOF"
	SubmissionListParamsRequestedDispositionSpam       SubmissionListParamsRequestedDisposition = "SPAM"
	SubmissionListParamsRequestedDispositionBulk       SubmissionListParamsRequestedDisposition = "BULK"
	SubmissionListParamsRequestedDispositionNone       SubmissionListParamsRequestedDisposition = "NONE"
)

func (r SubmissionListParamsRequestedDisposition) IsKnown() bool {
	switch r {
	case SubmissionListParamsRequestedDispositionMalicious, SubmissionListParamsRequestedDispositionSuspicious, SubmissionListParamsRequestedDispositionSpoof, SubmissionListParamsRequestedDispositionSpam, SubmissionListParamsRequestedDispositionBulk, SubmissionListParamsRequestedDispositionNone:
		return true
	}
	return false
}

// Filter by who created the submission — `TEAM` for security team members or
// `USER` for end users.
type SubmissionListParamsType string

const (
	SubmissionListParamsTypeTeam SubmissionListParamsType = "TEAM"
	SubmissionListParamsTypeUser SubmissionListParamsType = "USER"
)

func (r SubmissionListParamsType) IsKnown() bool {
	switch r {
	case SubmissionListParamsTypeTeam, SubmissionListParamsTypeUser:
		return true
	}
	return false
}
