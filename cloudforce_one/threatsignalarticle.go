// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloudforce_one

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
)

// ThreatSignalArticleService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewThreatSignalArticleService] method instead.
type ThreatSignalArticleService struct {
	Options      []option.RequestOption
	Content      *ThreatSignalArticleContentService
	Tags         *ThreatSignalArticleTagService
	SkillOutputs *ThreatSignalArticleSkillOutputService
}

// NewThreatSignalArticleService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewThreatSignalArticleService(opts ...option.RequestOption) (r *ThreatSignalArticleService) {
	r = &ThreatSignalArticleService{}
	r.Options = opts
	r.Content = NewThreatSignalArticleContentService(opts...)
	r.Tags = NewThreatSignalArticleTagService(opts...)
	r.SkillOutputs = NewThreatSignalArticleSkillOutputService(opts...)
	return
}

// Lists articles from the account's Threat Signals feeds.
func (r *ThreatSignalArticleService) List(ctx context.Context, params ThreatSignalArticleListParams, opts ...option.RequestOption) (res *ThreatSignalArticleListResponse, err error) {
	var env ThreatSignalArticleListResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/cloudforce-one/v2/threat-signals/articles", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Marks up to 50 Threat Signals articles as read or unread.
func (r *ThreatSignalArticleService) BulkEdit(ctx context.Context, params ThreatSignalArticleBulkEditParams, opts ...option.RequestOption) (res *ThreatSignalArticleBulkEditResponse, err error) {
	var env ThreatSignalArticleBulkEditResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/cloudforce-one/v2/threat-signals/articles", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Marks a Threat Signals article as read or unread.
func (r *ThreatSignalArticleService) Edit(ctx context.Context, articleID string, params ThreatSignalArticleEditParams, opts ...option.RequestOption) (res *ThreatSignalArticleEditResponse, err error) {
	var env ThreatSignalArticleEditResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if articleID == "" {
		err = errors.New("missing required article_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/cloudforce-one/v2/threat-signals/articles/%s", params.AccountID, articleID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Retrieves a Threat Signals article with its summary, tags, indicator status,
// processing status and relevance to the account's Priority Intelligence
// Requirements.
func (r *ThreatSignalArticleService) Get(ctx context.Context, articleID string, query ThreatSignalArticleGetParams, opts ...option.RequestOption) (res *ThreatSignalArticleGetResponse, err error) {
	var env ThreatSignalArticleGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if articleID == "" {
		err = errors.New("missing required article_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/cloudforce-one/v2/threat-signals/articles/%s", query.AccountID, articleID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type ThreatSignalArticleListResponse struct {
	Articles          []ThreatSignalArticleListResponseArticle `json:"articles" api:"required"`
	HasMore           bool                                     `json:"has_more" api:"required"`
	NextCursor        string                                   `json:"next_cursor" api:"required,nullable"`
	TotalCount        float64                                  `json:"total_count" api:"required,nullable"`
	TotalCountIsExact bool                                     `json:"total_count_is_exact" api:"required"`
	JSON              threatSignalArticleListResponseJSON      `json:"-"`
}

// threatSignalArticleListResponseJSON contains the JSON metadata for the struct
// [ThreatSignalArticleListResponse]
type threatSignalArticleListResponseJSON struct {
	Articles          apijson.Field
	HasMore           apijson.Field
	NextCursor        apijson.Field
	TotalCount        apijson.Field
	TotalCountIsExact apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *ThreatSignalArticleListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleListResponseJSON) RawJSON() string {
	return r.raw
}

type ThreatSignalArticleListResponseArticle struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// Threat Events dataset identifier for the article redirect. Null when the account
	// feeds dataset mapping is unavailable.
	DatasetID string `json:"dataset_id" api:"required,nullable"`
	// Threat Events event identifier associated with this article for a UI redirect.
	// Null when no event has been linked.
	EventID         string `json:"event_id" api:"required,nullable"`
	FeedDisplayName string `json:"feed_display_name" api:"required,nullable"`
	FeedID          string `json:"feed_id" api:"required" format:"uuid"`
	FetchedAt       string `json:"fetched_at" api:"required"`
	Link            string `json:"link" api:"required,nullable"`
	// Processing status of each stage. content runs first, then indicators and
	// enrichment. Null when it could not be read.
	Processing  ThreatSignalArticleListResponseArticlesProcessing `json:"processing" api:"required,nullable"`
	PublishedAt string                                            `json:"published_at" api:"required,nullable"`
	Read        bool                                              `json:"read" api:"required"`
	ReadAt      string                                            `json:"read_at" api:"required,nullable"`
	// Beta. The article's relevance to the account's active Priority Intelligence
	// Requirements. Null when the article has not been scored against them, including
	// when the account has no active PIRs, or has not been scored against the
	// requested pir_id.
	Relevance ThreatSignalArticleListResponseArticlesRelevance `json:"relevance" api:"required,nullable"`
	// Beta. Whether relevance and severity reflect the account's current Priority
	// Intelligence Requirements, organization profile, and the article's current
	// content. current: they do. stale: they were scored before a change; articles
	// fetched in the last 7 days are being rescored, older articles keep these scores.
	// pending: not scored yet, fetched in the last 7 days. unavailable: not scored,
	// and will not be scored automatically, because it was fetched more than 7 days
	// ago or processing failed. Updates to managed topics can take up to a day to mark
	// scores stale. Null when the account has no active PIRs or none of its articles
	// has been scored yet.
	RelevanceCoverage ThreatSignalArticleListResponseArticlesRelevanceCoverage `json:"relevance_coverage" api:"required,nullable"`
	// Beta. Intrinsic article severity band, from informational to critical,
	// independent of any organisation or Priority Intelligence Requirement. Null when
	// the account has no active Priority Intelligence Requirements, scoring has not
	// completed, or a historic article has not entered an automatic rescore window.
	Severity ThreatSignalArticleListResponseArticlesSeverity `json:"severity" api:"required,nullable"`
	// Persisted enrichment summary. Null until enrichment produces a summary.
	Summary string                                       `json:"summary" api:"required,nullable"`
	Tags    []ThreatSignalArticleListResponseArticlesTag `json:"tags" api:"required"`
	Title   string                                       `json:"title" api:"required,nullable"`
	JSON    threatSignalArticleListResponseArticleJSON   `json:"-"`
}

// threatSignalArticleListResponseArticleJSON contains the JSON metadata for the
// struct [ThreatSignalArticleListResponseArticle]
type threatSignalArticleListResponseArticleJSON struct {
	ID                apijson.Field
	DatasetID         apijson.Field
	EventID           apijson.Field
	FeedDisplayName   apijson.Field
	FeedID            apijson.Field
	FetchedAt         apijson.Field
	Link              apijson.Field
	Processing        apijson.Field
	PublishedAt       apijson.Field
	Read              apijson.Field
	ReadAt            apijson.Field
	Relevance         apijson.Field
	RelevanceCoverage apijson.Field
	Severity          apijson.Field
	Summary           apijson.Field
	Tags              apijson.Field
	Title             apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *ThreatSignalArticleListResponseArticle) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleListResponseArticleJSON) RawJSON() string {
	return r.raw
}

// Processing status of each stage. content runs first, then indicators and
// enrichment. Null when it could not be read.
type ThreatSignalArticleListResponseArticlesProcessing struct {
	// pending: not started. running: in progress. succeeded: finished, including when
	// there was nothing to extract. failed: stopped without finishing; a later
	// recovery can still finish it. skipped: not run, because it is disabled or an
	// earlier stage failed or was skipped.
	Content ThreatSignalArticleListResponseArticlesProcessingContent `json:"content" api:"required"`
	// True when every stage succeeded, failed or was skipped. Clients can stop polling
	// then.
	Done bool `json:"done" api:"required"`
	// pending: not started. running: in progress. succeeded: finished, including when
	// there was nothing to extract. failed: stopped without finishing; a later
	// recovery can still finish it. skipped: not run, because it is disabled or an
	// earlier stage failed or was skipped.
	Enrichment ThreatSignalArticleListResponseArticlesProcessingEnrichment `json:"enrichment" api:"required"`
	// pending: not started. running: in progress. succeeded: finished, including when
	// there was nothing to extract. failed: stopped without finishing; a later
	// recovery can still finish it. skipped: not run, because it is disabled or an
	// earlier stage failed or was skipped.
	Indicators ThreatSignalArticleListResponseArticlesProcessingIndicators `json:"indicators" api:"required"`
	JSON       threatSignalArticleListResponseArticlesProcessingJSON       `json:"-"`
}

// threatSignalArticleListResponseArticlesProcessingJSON contains the JSON metadata
// for the struct [ThreatSignalArticleListResponseArticlesProcessing]
type threatSignalArticleListResponseArticlesProcessingJSON struct {
	Content     apijson.Field
	Done        apijson.Field
	Enrichment  apijson.Field
	Indicators  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleListResponseArticlesProcessing) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleListResponseArticlesProcessingJSON) RawJSON() string {
	return r.raw
}

// pending: not started. running: in progress. succeeded: finished, including when
// there was nothing to extract. failed: stopped without finishing; a later
// recovery can still finish it. skipped: not run, because it is disabled or an
// earlier stage failed or was skipped.
type ThreatSignalArticleListResponseArticlesProcessingContent string

const (
	ThreatSignalArticleListResponseArticlesProcessingContentPending   ThreatSignalArticleListResponseArticlesProcessingContent = "pending"
	ThreatSignalArticleListResponseArticlesProcessingContentRunning   ThreatSignalArticleListResponseArticlesProcessingContent = "running"
	ThreatSignalArticleListResponseArticlesProcessingContentSucceeded ThreatSignalArticleListResponseArticlesProcessingContent = "succeeded"
	ThreatSignalArticleListResponseArticlesProcessingContentFailed    ThreatSignalArticleListResponseArticlesProcessingContent = "failed"
	ThreatSignalArticleListResponseArticlesProcessingContentSkipped   ThreatSignalArticleListResponseArticlesProcessingContent = "skipped"
)

func (r ThreatSignalArticleListResponseArticlesProcessingContent) IsKnown() bool {
	switch r {
	case ThreatSignalArticleListResponseArticlesProcessingContentPending, ThreatSignalArticleListResponseArticlesProcessingContentRunning, ThreatSignalArticleListResponseArticlesProcessingContentSucceeded, ThreatSignalArticleListResponseArticlesProcessingContentFailed, ThreatSignalArticleListResponseArticlesProcessingContentSkipped:
		return true
	}
	return false
}

// pending: not started. running: in progress. succeeded: finished, including when
// there was nothing to extract. failed: stopped without finishing; a later
// recovery can still finish it. skipped: not run, because it is disabled or an
// earlier stage failed or was skipped.
type ThreatSignalArticleListResponseArticlesProcessingEnrichment string

const (
	ThreatSignalArticleListResponseArticlesProcessingEnrichmentPending   ThreatSignalArticleListResponseArticlesProcessingEnrichment = "pending"
	ThreatSignalArticleListResponseArticlesProcessingEnrichmentRunning   ThreatSignalArticleListResponseArticlesProcessingEnrichment = "running"
	ThreatSignalArticleListResponseArticlesProcessingEnrichmentSucceeded ThreatSignalArticleListResponseArticlesProcessingEnrichment = "succeeded"
	ThreatSignalArticleListResponseArticlesProcessingEnrichmentFailed    ThreatSignalArticleListResponseArticlesProcessingEnrichment = "failed"
	ThreatSignalArticleListResponseArticlesProcessingEnrichmentSkipped   ThreatSignalArticleListResponseArticlesProcessingEnrichment = "skipped"
)

func (r ThreatSignalArticleListResponseArticlesProcessingEnrichment) IsKnown() bool {
	switch r {
	case ThreatSignalArticleListResponseArticlesProcessingEnrichmentPending, ThreatSignalArticleListResponseArticlesProcessingEnrichmentRunning, ThreatSignalArticleListResponseArticlesProcessingEnrichmentSucceeded, ThreatSignalArticleListResponseArticlesProcessingEnrichmentFailed, ThreatSignalArticleListResponseArticlesProcessingEnrichmentSkipped:
		return true
	}
	return false
}

// pending: not started. running: in progress. succeeded: finished, including when
// there was nothing to extract. failed: stopped without finishing; a later
// recovery can still finish it. skipped: not run, because it is disabled or an
// earlier stage failed or was skipped.
type ThreatSignalArticleListResponseArticlesProcessingIndicators string

const (
	ThreatSignalArticleListResponseArticlesProcessingIndicatorsPending   ThreatSignalArticleListResponseArticlesProcessingIndicators = "pending"
	ThreatSignalArticleListResponseArticlesProcessingIndicatorsRunning   ThreatSignalArticleListResponseArticlesProcessingIndicators = "running"
	ThreatSignalArticleListResponseArticlesProcessingIndicatorsSucceeded ThreatSignalArticleListResponseArticlesProcessingIndicators = "succeeded"
	ThreatSignalArticleListResponseArticlesProcessingIndicatorsFailed    ThreatSignalArticleListResponseArticlesProcessingIndicators = "failed"
	ThreatSignalArticleListResponseArticlesProcessingIndicatorsSkipped   ThreatSignalArticleListResponseArticlesProcessingIndicators = "skipped"
)

func (r ThreatSignalArticleListResponseArticlesProcessingIndicators) IsKnown() bool {
	switch r {
	case ThreatSignalArticleListResponseArticlesProcessingIndicatorsPending, ThreatSignalArticleListResponseArticlesProcessingIndicatorsRunning, ThreatSignalArticleListResponseArticlesProcessingIndicatorsSucceeded, ThreatSignalArticleListResponseArticlesProcessingIndicatorsFailed, ThreatSignalArticleListResponseArticlesProcessingIndicatorsSkipped:
		return true
	}
	return false
}

// Beta. The article's relevance to the account's active Priority Intelligence
// Requirements. Null when the article has not been scored against them, including
// when the account has no active PIRs, or has not been scored against the
// requested pir_id.
type ThreatSignalArticleListResponseArticlesRelevance struct {
	// Beta. How relevant the article is to a Priority Intelligence Requirement: high,
	// medium, or low. Cloudflare may change the scores behind each band as relevance
	// scoring is calibrated.
	Band ThreatSignalArticleListResponseArticlesRelevanceBand `json:"band" api:"required"`
	// Beta. The pir_id requested from the article list, or otherwise the account's
	// most relevant active PIR for this article.
	PirID string `json:"pir_id" api:"required" format:"uuid"`
	// Beta. Every active PIR the article was scored against, most relevant first.
	// Draft and deleted PIRs are excluded.
	Pirs []ThreatSignalArticleListResponseArticlesRelevancePir `json:"pirs" api:"required"`
	JSON threatSignalArticleListResponseArticlesRelevanceJSON  `json:"-"`
}

// threatSignalArticleListResponseArticlesRelevanceJSON contains the JSON metadata
// for the struct [ThreatSignalArticleListResponseArticlesRelevance]
type threatSignalArticleListResponseArticlesRelevanceJSON struct {
	Band        apijson.Field
	PirID       apijson.Field
	Pirs        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleListResponseArticlesRelevance) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleListResponseArticlesRelevanceJSON) RawJSON() string {
	return r.raw
}

// Beta. How relevant the article is to a Priority Intelligence Requirement: high,
// medium, or low. Cloudflare may change the scores behind each band as relevance
// scoring is calibrated.
type ThreatSignalArticleListResponseArticlesRelevanceBand string

const (
	ThreatSignalArticleListResponseArticlesRelevanceBandLow    ThreatSignalArticleListResponseArticlesRelevanceBand = "low"
	ThreatSignalArticleListResponseArticlesRelevanceBandMedium ThreatSignalArticleListResponseArticlesRelevanceBand = "medium"
	ThreatSignalArticleListResponseArticlesRelevanceBandHigh   ThreatSignalArticleListResponseArticlesRelevanceBand = "high"
)

func (r ThreatSignalArticleListResponseArticlesRelevanceBand) IsKnown() bool {
	switch r {
	case ThreatSignalArticleListResponseArticlesRelevanceBandLow, ThreatSignalArticleListResponseArticlesRelevanceBandMedium, ThreatSignalArticleListResponseArticlesRelevanceBandHigh:
		return true
	}
	return false
}

type ThreatSignalArticleListResponseArticlesRelevancePir struct {
	// Beta. How relevant the article is to a Priority Intelligence Requirement: high,
	// medium, or low. Cloudflare may change the scores behind each band as relevance
	// scoring is calibrated.
	Band  ThreatSignalArticleListResponseArticlesRelevancePirsBand `json:"band" api:"required"`
	PirID string                                                   `json:"pir_id" api:"required" format:"uuid"`
	// Beta. current: scored against the PIR's current requirement. saved: the PIR's
	// structured definition no longer generates a valid requirement, for example
	// because its topic was retired, so the requirement from its last save was scored
	// instead.
	RequirementBasis ThreatSignalArticleListResponseArticlesRelevancePirsRequirementBasis `json:"requirement_basis" api:"required"`
	JSON             threatSignalArticleListResponseArticlesRelevancePirJSON              `json:"-"`
}

// threatSignalArticleListResponseArticlesRelevancePirJSON contains the JSON
// metadata for the struct [ThreatSignalArticleListResponseArticlesRelevancePir]
type threatSignalArticleListResponseArticlesRelevancePirJSON struct {
	Band             apijson.Field
	PirID            apijson.Field
	RequirementBasis apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *ThreatSignalArticleListResponseArticlesRelevancePir) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleListResponseArticlesRelevancePirJSON) RawJSON() string {
	return r.raw
}

// Beta. How relevant the article is to a Priority Intelligence Requirement: high,
// medium, or low. Cloudflare may change the scores behind each band as relevance
// scoring is calibrated.
type ThreatSignalArticleListResponseArticlesRelevancePirsBand string

const (
	ThreatSignalArticleListResponseArticlesRelevancePirsBandLow    ThreatSignalArticleListResponseArticlesRelevancePirsBand = "low"
	ThreatSignalArticleListResponseArticlesRelevancePirsBandMedium ThreatSignalArticleListResponseArticlesRelevancePirsBand = "medium"
	ThreatSignalArticleListResponseArticlesRelevancePirsBandHigh   ThreatSignalArticleListResponseArticlesRelevancePirsBand = "high"
)

func (r ThreatSignalArticleListResponseArticlesRelevancePirsBand) IsKnown() bool {
	switch r {
	case ThreatSignalArticleListResponseArticlesRelevancePirsBandLow, ThreatSignalArticleListResponseArticlesRelevancePirsBandMedium, ThreatSignalArticleListResponseArticlesRelevancePirsBandHigh:
		return true
	}
	return false
}

// Beta. current: scored against the PIR's current requirement. saved: the PIR's
// structured definition no longer generates a valid requirement, for example
// because its topic was retired, so the requirement from its last save was scored
// instead.
type ThreatSignalArticleListResponseArticlesRelevancePirsRequirementBasis string

const (
	ThreatSignalArticleListResponseArticlesRelevancePirsRequirementBasisCurrent ThreatSignalArticleListResponseArticlesRelevancePirsRequirementBasis = "current"
	ThreatSignalArticleListResponseArticlesRelevancePirsRequirementBasisSaved   ThreatSignalArticleListResponseArticlesRelevancePirsRequirementBasis = "saved"
)

func (r ThreatSignalArticleListResponseArticlesRelevancePirsRequirementBasis) IsKnown() bool {
	switch r {
	case ThreatSignalArticleListResponseArticlesRelevancePirsRequirementBasisCurrent, ThreatSignalArticleListResponseArticlesRelevancePirsRequirementBasisSaved:
		return true
	}
	return false
}

// Beta. Whether relevance and severity reflect the account's current Priority
// Intelligence Requirements, organization profile, and the article's current
// content. current: they do. stale: they were scored before a change; articles
// fetched in the last 7 days are being rescored, older articles keep these scores.
// pending: not scored yet, fetched in the last 7 days. unavailable: not scored,
// and will not be scored automatically, because it was fetched more than 7 days
// ago or processing failed. Updates to managed topics can take up to a day to mark
// scores stale. Null when the account has no active PIRs or none of its articles
// has been scored yet.
type ThreatSignalArticleListResponseArticlesRelevanceCoverage string

const (
	ThreatSignalArticleListResponseArticlesRelevanceCoverageCurrent     ThreatSignalArticleListResponseArticlesRelevanceCoverage = "current"
	ThreatSignalArticleListResponseArticlesRelevanceCoverageStale       ThreatSignalArticleListResponseArticlesRelevanceCoverage = "stale"
	ThreatSignalArticleListResponseArticlesRelevanceCoveragePending     ThreatSignalArticleListResponseArticlesRelevanceCoverage = "pending"
	ThreatSignalArticleListResponseArticlesRelevanceCoverageUnavailable ThreatSignalArticleListResponseArticlesRelevanceCoverage = "unavailable"
)

func (r ThreatSignalArticleListResponseArticlesRelevanceCoverage) IsKnown() bool {
	switch r {
	case ThreatSignalArticleListResponseArticlesRelevanceCoverageCurrent, ThreatSignalArticleListResponseArticlesRelevanceCoverageStale, ThreatSignalArticleListResponseArticlesRelevanceCoveragePending, ThreatSignalArticleListResponseArticlesRelevanceCoverageUnavailable:
		return true
	}
	return false
}

// Beta. Intrinsic article severity band, from informational to critical,
// independent of any organisation or Priority Intelligence Requirement. Null when
// the account has no active Priority Intelligence Requirements, scoring has not
// completed, or a historic article has not entered an automatic rescore window.
type ThreatSignalArticleListResponseArticlesSeverity string

const (
	ThreatSignalArticleListResponseArticlesSeverityInformational ThreatSignalArticleListResponseArticlesSeverity = "informational"
	ThreatSignalArticleListResponseArticlesSeverityLow           ThreatSignalArticleListResponseArticlesSeverity = "low"
	ThreatSignalArticleListResponseArticlesSeverityMedium        ThreatSignalArticleListResponseArticlesSeverity = "medium"
	ThreatSignalArticleListResponseArticlesSeverityHigh          ThreatSignalArticleListResponseArticlesSeverity = "high"
	ThreatSignalArticleListResponseArticlesSeverityCritical      ThreatSignalArticleListResponseArticlesSeverity = "critical"
)

func (r ThreatSignalArticleListResponseArticlesSeverity) IsKnown() bool {
	switch r {
	case ThreatSignalArticleListResponseArticlesSeverityInformational, ThreatSignalArticleListResponseArticlesSeverityLow, ThreatSignalArticleListResponseArticlesSeverityMedium, ThreatSignalArticleListResponseArticlesSeverityHigh, ThreatSignalArticleListResponseArticlesSeverityCritical:
		return true
	}
	return false
}

type ThreatSignalArticleListResponseArticlesTag struct {
	AppliedBy  ThreatSignalArticleListResponseArticlesTagsAppliedBy `json:"applied_by" api:"required"`
	CategoryID string                                               `json:"categoryId" api:"required,nullable" format:"uuid"`
	UUID       string                                               `json:"uuid" api:"required" format:"uuid"`
	Value      string                                               `json:"value" api:"required"`
	JSON       threatSignalArticleListResponseArticlesTagJSON       `json:"-"`
}

// threatSignalArticleListResponseArticlesTagJSON contains the JSON metadata for
// the struct [ThreatSignalArticleListResponseArticlesTag]
type threatSignalArticleListResponseArticlesTagJSON struct {
	AppliedBy   apijson.Field
	CategoryID  apijson.Field
	UUID        apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleListResponseArticlesTag) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleListResponseArticlesTagJSON) RawJSON() string {
	return r.raw
}

type ThreatSignalArticleListResponseArticlesTagsAppliedBy string

const (
	ThreatSignalArticleListResponseArticlesTagsAppliedByAI      ThreatSignalArticleListResponseArticlesTagsAppliedBy = "ai"
	ThreatSignalArticleListResponseArticlesTagsAppliedByAnalyst ThreatSignalArticleListResponseArticlesTagsAppliedBy = "analyst"
	ThreatSignalArticleListResponseArticlesTagsAppliedBySystem  ThreatSignalArticleListResponseArticlesTagsAppliedBy = "system"
)

func (r ThreatSignalArticleListResponseArticlesTagsAppliedBy) IsKnown() bool {
	switch r {
	case ThreatSignalArticleListResponseArticlesTagsAppliedByAI, ThreatSignalArticleListResponseArticlesTagsAppliedByAnalyst, ThreatSignalArticleListResponseArticlesTagsAppliedBySystem:
		return true
	}
	return false
}

type ThreatSignalArticleBulkEditResponse struct {
	UpdatedCount float64                                 `json:"updated_count" api:"required"`
	JSON         threatSignalArticleBulkEditResponseJSON `json:"-"`
}

// threatSignalArticleBulkEditResponseJSON contains the JSON metadata for the
// struct [ThreatSignalArticleBulkEditResponse]
type threatSignalArticleBulkEditResponseJSON struct {
	UpdatedCount apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *ThreatSignalArticleBulkEditResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleBulkEditResponseJSON) RawJSON() string {
	return r.raw
}

type ThreatSignalArticleEditResponse struct {
	ID              string                                      `json:"id" api:"required" format:"uuid"`
	BulletPoints    ThreatSignalArticleEditResponseBulletPoints `json:"bullet_points" api:"required,nullable"`
	ContentR2Key    string                                      `json:"content_r2_key" api:"required,nullable"`
	FeedDisplayName string                                      `json:"feed_display_name" api:"required,nullable"`
	FeedID          string                                      `json:"feed_id" api:"required" format:"uuid"`
	FetchedAt       string                                      `json:"fetched_at" api:"required"`
	// Progress of the article's indicator extraction and IOC contextualization run.
	// complete and failed are terminal; unknown means no run has been recorded.
	IndicatorExtractionStatus ThreatSignalArticleEditResponseIndicatorExtractionStatus `json:"indicator_extraction_status" api:"required"`
	Link                      string                                                   `json:"link" api:"required,nullable"`
	Metadata                  map[string]interface{}                                   `json:"metadata" api:"required,nullable"`
	PublishedAt               string                                                   `json:"published_at" api:"required,nullable"`
	Read                      bool                                                     `json:"read" api:"required"`
	ReadAt                    string                                                   `json:"read_at" api:"required,nullable"`
	// Beta. Intrinsic article severity band, from informational to critical,
	// independent of any organisation or Priority Intelligence Requirement. Null when
	// the account has no active Priority Intelligence Requirements, scoring has not
	// completed, or a historic article has not entered an automatic rescore window.
	Severity    ThreatSignalArticleEditResponseSeverity `json:"severity" api:"required,nullable"`
	SourceCount float64                                 `json:"source_count" api:"required"`
	// Persisted enrichment summary. Null until enrichment produces a summary.
	Summary         string                               `json:"summary" api:"required,nullable"`
	SummaryR2Key    string                               `json:"summary_r2_key" api:"required,nullable"`
	Tags            []ThreatSignalArticleEditResponseTag `json:"tags" api:"required"`
	Title           string                               `json:"title" api:"required,nullable"`
	SkillVersion    string                               `json:"skill_version" api:"nullable"`
	TagSkillVersion string                               `json:"tag_skill_version" api:"nullable"`
	JSON            threatSignalArticleEditResponseJSON  `json:"-"`
}

// threatSignalArticleEditResponseJSON contains the JSON metadata for the struct
// [ThreatSignalArticleEditResponse]
type threatSignalArticleEditResponseJSON struct {
	ID                        apijson.Field
	BulletPoints              apijson.Field
	ContentR2Key              apijson.Field
	FeedDisplayName           apijson.Field
	FeedID                    apijson.Field
	FetchedAt                 apijson.Field
	IndicatorExtractionStatus apijson.Field
	Link                      apijson.Field
	Metadata                  apijson.Field
	PublishedAt               apijson.Field
	Read                      apijson.Field
	ReadAt                    apijson.Field
	Severity                  apijson.Field
	SourceCount               apijson.Field
	Summary                   apijson.Field
	SummaryR2Key              apijson.Field
	Tags                      apijson.Field
	Title                     apijson.Field
	SkillVersion              apijson.Field
	TagSkillVersion           apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *ThreatSignalArticleEditResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleEditResponseJSON) RawJSON() string {
	return r.raw
}

type ThreatSignalArticleEditResponseBulletPoints struct {
	Impact       string                                          `json:"impact" api:"required"`
	WhatHappened string                                          `json:"what_happened" api:"required"`
	WhoAffected  string                                          `json:"who_affected" api:"required"`
	JSON         threatSignalArticleEditResponseBulletPointsJSON `json:"-"`
}

// threatSignalArticleEditResponseBulletPointsJSON contains the JSON metadata for
// the struct [ThreatSignalArticleEditResponseBulletPoints]
type threatSignalArticleEditResponseBulletPointsJSON struct {
	Impact       apijson.Field
	WhatHappened apijson.Field
	WhoAffected  apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *ThreatSignalArticleEditResponseBulletPoints) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleEditResponseBulletPointsJSON) RawJSON() string {
	return r.raw
}

// Progress of the article's indicator extraction and IOC contextualization run.
// complete and failed are terminal; unknown means no run has been recorded.
type ThreatSignalArticleEditResponseIndicatorExtractionStatus string

const (
	ThreatSignalArticleEditResponseIndicatorExtractionStatusInProgress ThreatSignalArticleEditResponseIndicatorExtractionStatus = "in_progress"
	ThreatSignalArticleEditResponseIndicatorExtractionStatusComplete   ThreatSignalArticleEditResponseIndicatorExtractionStatus = "complete"
	ThreatSignalArticleEditResponseIndicatorExtractionStatusFailed     ThreatSignalArticleEditResponseIndicatorExtractionStatus = "failed"
	ThreatSignalArticleEditResponseIndicatorExtractionStatusUnknown    ThreatSignalArticleEditResponseIndicatorExtractionStatus = "unknown"
)

func (r ThreatSignalArticleEditResponseIndicatorExtractionStatus) IsKnown() bool {
	switch r {
	case ThreatSignalArticleEditResponseIndicatorExtractionStatusInProgress, ThreatSignalArticleEditResponseIndicatorExtractionStatusComplete, ThreatSignalArticleEditResponseIndicatorExtractionStatusFailed, ThreatSignalArticleEditResponseIndicatorExtractionStatusUnknown:
		return true
	}
	return false
}

// Beta. Intrinsic article severity band, from informational to critical,
// independent of any organisation or Priority Intelligence Requirement. Null when
// the account has no active Priority Intelligence Requirements, scoring has not
// completed, or a historic article has not entered an automatic rescore window.
type ThreatSignalArticleEditResponseSeverity string

const (
	ThreatSignalArticleEditResponseSeverityInformational ThreatSignalArticleEditResponseSeverity = "informational"
	ThreatSignalArticleEditResponseSeverityLow           ThreatSignalArticleEditResponseSeverity = "low"
	ThreatSignalArticleEditResponseSeverityMedium        ThreatSignalArticleEditResponseSeverity = "medium"
	ThreatSignalArticleEditResponseSeverityHigh          ThreatSignalArticleEditResponseSeverity = "high"
	ThreatSignalArticleEditResponseSeverityCritical      ThreatSignalArticleEditResponseSeverity = "critical"
)

func (r ThreatSignalArticleEditResponseSeverity) IsKnown() bool {
	switch r {
	case ThreatSignalArticleEditResponseSeverityInformational, ThreatSignalArticleEditResponseSeverityLow, ThreatSignalArticleEditResponseSeverityMedium, ThreatSignalArticleEditResponseSeverityHigh, ThreatSignalArticleEditResponseSeverityCritical:
		return true
	}
	return false
}

type ThreatSignalArticleEditResponseTag struct {
	AppliedBy  ThreatSignalArticleEditResponseTagsAppliedBy `json:"applied_by" api:"required"`
	CategoryID string                                       `json:"categoryId" api:"required,nullable" format:"uuid"`
	UUID       string                                       `json:"uuid" api:"required" format:"uuid"`
	Value      string                                       `json:"value" api:"required"`
	JSON       threatSignalArticleEditResponseTagJSON       `json:"-"`
}

// threatSignalArticleEditResponseTagJSON contains the JSON metadata for the struct
// [ThreatSignalArticleEditResponseTag]
type threatSignalArticleEditResponseTagJSON struct {
	AppliedBy   apijson.Field
	CategoryID  apijson.Field
	UUID        apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleEditResponseTag) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleEditResponseTagJSON) RawJSON() string {
	return r.raw
}

type ThreatSignalArticleEditResponseTagsAppliedBy string

const (
	ThreatSignalArticleEditResponseTagsAppliedByAI      ThreatSignalArticleEditResponseTagsAppliedBy = "ai"
	ThreatSignalArticleEditResponseTagsAppliedByAnalyst ThreatSignalArticleEditResponseTagsAppliedBy = "analyst"
	ThreatSignalArticleEditResponseTagsAppliedBySystem  ThreatSignalArticleEditResponseTagsAppliedBy = "system"
)

func (r ThreatSignalArticleEditResponseTagsAppliedBy) IsKnown() bool {
	switch r {
	case ThreatSignalArticleEditResponseTagsAppliedByAI, ThreatSignalArticleEditResponseTagsAppliedByAnalyst, ThreatSignalArticleEditResponseTagsAppliedBySystem:
		return true
	}
	return false
}

type ThreatSignalArticleGetResponse struct {
	ID              string                                     `json:"id" api:"required" format:"uuid"`
	BulletPoints    ThreatSignalArticleGetResponseBulletPoints `json:"bullet_points" api:"required,nullable"`
	ContentR2Key    string                                     `json:"content_r2_key" api:"required,nullable"`
	FeedDisplayName string                                     `json:"feed_display_name" api:"required,nullable"`
	FeedID          string                                     `json:"feed_id" api:"required" format:"uuid"`
	FetchedAt       string                                     `json:"fetched_at" api:"required"`
	// Progress of the article's indicator extraction and IOC contextualization run.
	// complete and failed are terminal; unknown means no run has been recorded.
	IndicatorExtractionStatus ThreatSignalArticleGetResponseIndicatorExtractionStatus `json:"indicator_extraction_status" api:"required"`
	Link                      string                                                  `json:"link" api:"required,nullable"`
	Metadata                  map[string]interface{}                                  `json:"metadata" api:"required,nullable"`
	// Processing status of each stage, with times and step counts. Every step is at
	// /articles/{article_id}/processing. Null when it could not be read.
	Processing  ThreatSignalArticleGetResponseProcessing `json:"processing" api:"required,nullable"`
	PublishedAt string                                   `json:"published_at" api:"required,nullable"`
	Read        bool                                     `json:"read" api:"required"`
	ReadAt      string                                   `json:"read_at" api:"required,nullable"`
	// Beta. The article's relevance to the account's active Priority Intelligence
	// Requirements. Null when the article has not been scored against them, including
	// when the account has no active PIRs, or has not been scored against the
	// requested pir_id.
	Relevance ThreatSignalArticleGetResponseRelevance `json:"relevance" api:"required,nullable"`
	// Beta. Whether relevance and severity reflect the account's current Priority
	// Intelligence Requirements, organization profile, and the article's current
	// content. current: they do. stale: they were scored before a change; articles
	// fetched in the last 7 days are being rescored, older articles keep these scores.
	// pending: not scored yet, fetched in the last 7 days. unavailable: not scored,
	// and will not be scored automatically, because it was fetched more than 7 days
	// ago or processing failed. Updates to managed topics can take up to a day to mark
	// scores stale. Null when the account has no active PIRs or none of its articles
	// has been scored yet.
	RelevanceCoverage ThreatSignalArticleGetResponseRelevanceCoverage `json:"relevance_coverage" api:"required,nullable"`
	// Beta. Intrinsic article severity band, from informational to critical,
	// independent of any organisation or Priority Intelligence Requirement. Null when
	// the account has no active Priority Intelligence Requirements, scoring has not
	// completed, or a historic article has not entered an automatic rescore window.
	Severity    ThreatSignalArticleGetResponseSeverity `json:"severity" api:"required,nullable"`
	SourceCount float64                                `json:"source_count" api:"required"`
	// Persisted enrichment summary. Null until enrichment produces a summary.
	Summary         string                              `json:"summary" api:"required,nullable"`
	SummaryR2Key    string                              `json:"summary_r2_key" api:"required,nullable"`
	Tags            []ThreatSignalArticleGetResponseTag `json:"tags" api:"required"`
	Title           string                              `json:"title" api:"required,nullable"`
	SkillVersion    string                              `json:"skill_version" api:"nullable"`
	TagSkillVersion string                              `json:"tag_skill_version" api:"nullable"`
	JSON            threatSignalArticleGetResponseJSON  `json:"-"`
}

// threatSignalArticleGetResponseJSON contains the JSON metadata for the struct
// [ThreatSignalArticleGetResponse]
type threatSignalArticleGetResponseJSON struct {
	ID                        apijson.Field
	BulletPoints              apijson.Field
	ContentR2Key              apijson.Field
	FeedDisplayName           apijson.Field
	FeedID                    apijson.Field
	FetchedAt                 apijson.Field
	IndicatorExtractionStatus apijson.Field
	Link                      apijson.Field
	Metadata                  apijson.Field
	Processing                apijson.Field
	PublishedAt               apijson.Field
	Read                      apijson.Field
	ReadAt                    apijson.Field
	Relevance                 apijson.Field
	RelevanceCoverage         apijson.Field
	Severity                  apijson.Field
	SourceCount               apijson.Field
	Summary                   apijson.Field
	SummaryR2Key              apijson.Field
	Tags                      apijson.Field
	Title                     apijson.Field
	SkillVersion              apijson.Field
	TagSkillVersion           apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *ThreatSignalArticleGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleGetResponseJSON) RawJSON() string {
	return r.raw
}

type ThreatSignalArticleGetResponseBulletPoints struct {
	Impact       string                                         `json:"impact" api:"required"`
	WhatHappened string                                         `json:"what_happened" api:"required"`
	WhoAffected  string                                         `json:"who_affected" api:"required"`
	JSON         threatSignalArticleGetResponseBulletPointsJSON `json:"-"`
}

// threatSignalArticleGetResponseBulletPointsJSON contains the JSON metadata for
// the struct [ThreatSignalArticleGetResponseBulletPoints]
type threatSignalArticleGetResponseBulletPointsJSON struct {
	Impact       apijson.Field
	WhatHappened apijson.Field
	WhoAffected  apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *ThreatSignalArticleGetResponseBulletPoints) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleGetResponseBulletPointsJSON) RawJSON() string {
	return r.raw
}

// Progress of the article's indicator extraction and IOC contextualization run.
// complete and failed are terminal; unknown means no run has been recorded.
type ThreatSignalArticleGetResponseIndicatorExtractionStatus string

const (
	ThreatSignalArticleGetResponseIndicatorExtractionStatusInProgress ThreatSignalArticleGetResponseIndicatorExtractionStatus = "in_progress"
	ThreatSignalArticleGetResponseIndicatorExtractionStatusComplete   ThreatSignalArticleGetResponseIndicatorExtractionStatus = "complete"
	ThreatSignalArticleGetResponseIndicatorExtractionStatusFailed     ThreatSignalArticleGetResponseIndicatorExtractionStatus = "failed"
	ThreatSignalArticleGetResponseIndicatorExtractionStatusUnknown    ThreatSignalArticleGetResponseIndicatorExtractionStatus = "unknown"
)

func (r ThreatSignalArticleGetResponseIndicatorExtractionStatus) IsKnown() bool {
	switch r {
	case ThreatSignalArticleGetResponseIndicatorExtractionStatusInProgress, ThreatSignalArticleGetResponseIndicatorExtractionStatusComplete, ThreatSignalArticleGetResponseIndicatorExtractionStatusFailed, ThreatSignalArticleGetResponseIndicatorExtractionStatusUnknown:
		return true
	}
	return false
}

// Processing status of each stage, with times and step counts. Every step is at
// /articles/{article_id}/processing. Null when it could not be read.
type ThreatSignalArticleGetResponseProcessing struct {
	// Step counts by status. Custom skills count once they start; the other steps
	// always count.
	Counts ThreatSignalArticleGetResponseProcessingCounts `json:"counts" api:"required"`
	// True when every stage succeeded, failed or was skipped. Clients can stop polling
	// then.
	Done   bool                                           `json:"done" api:"required"`
	Stages ThreatSignalArticleGetResponseProcessingStages `json:"stages" api:"required"`
	// When the article's processing last changed.
	UpdatedAt string                                       `json:"updated_at" api:"required"`
	JSON      threatSignalArticleGetResponseProcessingJSON `json:"-"`
}

// threatSignalArticleGetResponseProcessingJSON contains the JSON metadata for the
// struct [ThreatSignalArticleGetResponseProcessing]
type threatSignalArticleGetResponseProcessingJSON struct {
	Counts      apijson.Field
	Done        apijson.Field
	Stages      apijson.Field
	UpdatedAt   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleGetResponseProcessing) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleGetResponseProcessingJSON) RawJSON() string {
	return r.raw
}

// Step counts by status. Custom skills count once they start; the other steps
// always count.
type ThreatSignalArticleGetResponseProcessingCounts struct {
	Failed      int64                                              `json:"failed" api:"required"`
	NotRecorded int64                                              `json:"not_recorded" api:"required"`
	Pending     int64                                              `json:"pending" api:"required"`
	Running     int64                                              `json:"running" api:"required"`
	Skipped     int64                                              `json:"skipped" api:"required"`
	Succeeded   int64                                              `json:"succeeded" api:"required"`
	Total       int64                                              `json:"total" api:"required"`
	JSON        threatSignalArticleGetResponseProcessingCountsJSON `json:"-"`
}

// threatSignalArticleGetResponseProcessingCountsJSON contains the JSON metadata
// for the struct [ThreatSignalArticleGetResponseProcessingCounts]
type threatSignalArticleGetResponseProcessingCountsJSON struct {
	Failed      apijson.Field
	NotRecorded apijson.Field
	Pending     apijson.Field
	Running     apijson.Field
	Skipped     apijson.Field
	Succeeded   apijson.Field
	Total       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleGetResponseProcessingCounts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleGetResponseProcessingCountsJSON) RawJSON() string {
	return r.raw
}

type ThreatSignalArticleGetResponseProcessingStages struct {
	Content    ThreatSignalArticleGetResponseProcessingStagesContent    `json:"content" api:"required"`
	Enrichment ThreatSignalArticleGetResponseProcessingStagesEnrichment `json:"enrichment" api:"required"`
	Indicators ThreatSignalArticleGetResponseProcessingStagesIndicators `json:"indicators" api:"required"`
	JSON       threatSignalArticleGetResponseProcessingStagesJSON       `json:"-"`
}

// threatSignalArticleGetResponseProcessingStagesJSON contains the JSON metadata
// for the struct [ThreatSignalArticleGetResponseProcessingStages]
type threatSignalArticleGetResponseProcessingStagesJSON struct {
	Content     apijson.Field
	Enrichment  apijson.Field
	Indicators  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleGetResponseProcessingStages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleGetResponseProcessingStagesJSON) RawJSON() string {
	return r.raw
}

type ThreatSignalArticleGetResponseProcessingStagesContent struct {
	// Step counts by status. Custom skills count once they start; the other steps
	// always count.
	Counts ThreatSignalArticleGetResponseProcessingStagesContentCounts `json:"counts" api:"required"`
	// When the stage's last step finished. Null until the stage is done.
	FinishedAt string `json:"finished_at" api:"required,nullable"`
	// When the stage's first step started.
	StartedAt string `json:"started_at" api:"required,nullable"`
	// pending: not started. running: in progress. succeeded: finished, including when
	// there was nothing to extract. failed: stopped without finishing; a later
	// recovery can still finish it. skipped: not run, because it is disabled or an
	// earlier stage failed or was skipped.
	Status ThreatSignalArticleGetResponseProcessingStagesContentStatus `json:"status" api:"required"`
	JSON   threatSignalArticleGetResponseProcessingStagesContentJSON   `json:"-"`
}

// threatSignalArticleGetResponseProcessingStagesContentJSON contains the JSON
// metadata for the struct [ThreatSignalArticleGetResponseProcessingStagesContent]
type threatSignalArticleGetResponseProcessingStagesContentJSON struct {
	Counts      apijson.Field
	FinishedAt  apijson.Field
	StartedAt   apijson.Field
	Status      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleGetResponseProcessingStagesContent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleGetResponseProcessingStagesContentJSON) RawJSON() string {
	return r.raw
}

// Step counts by status. Custom skills count once they start; the other steps
// always count.
type ThreatSignalArticleGetResponseProcessingStagesContentCounts struct {
	Failed      int64                                                           `json:"failed" api:"required"`
	NotRecorded int64                                                           `json:"not_recorded" api:"required"`
	Pending     int64                                                           `json:"pending" api:"required"`
	Running     int64                                                           `json:"running" api:"required"`
	Skipped     int64                                                           `json:"skipped" api:"required"`
	Succeeded   int64                                                           `json:"succeeded" api:"required"`
	Total       int64                                                           `json:"total" api:"required"`
	JSON        threatSignalArticleGetResponseProcessingStagesContentCountsJSON `json:"-"`
}

// threatSignalArticleGetResponseProcessingStagesContentCountsJSON contains the
// JSON metadata for the struct
// [ThreatSignalArticleGetResponseProcessingStagesContentCounts]
type threatSignalArticleGetResponseProcessingStagesContentCountsJSON struct {
	Failed      apijson.Field
	NotRecorded apijson.Field
	Pending     apijson.Field
	Running     apijson.Field
	Skipped     apijson.Field
	Succeeded   apijson.Field
	Total       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleGetResponseProcessingStagesContentCounts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleGetResponseProcessingStagesContentCountsJSON) RawJSON() string {
	return r.raw
}

// pending: not started. running: in progress. succeeded: finished, including when
// there was nothing to extract. failed: stopped without finishing; a later
// recovery can still finish it. skipped: not run, because it is disabled or an
// earlier stage failed or was skipped.
type ThreatSignalArticleGetResponseProcessingStagesContentStatus string

const (
	ThreatSignalArticleGetResponseProcessingStagesContentStatusPending   ThreatSignalArticleGetResponseProcessingStagesContentStatus = "pending"
	ThreatSignalArticleGetResponseProcessingStagesContentStatusRunning   ThreatSignalArticleGetResponseProcessingStagesContentStatus = "running"
	ThreatSignalArticleGetResponseProcessingStagesContentStatusSucceeded ThreatSignalArticleGetResponseProcessingStagesContentStatus = "succeeded"
	ThreatSignalArticleGetResponseProcessingStagesContentStatusFailed    ThreatSignalArticleGetResponseProcessingStagesContentStatus = "failed"
	ThreatSignalArticleGetResponseProcessingStagesContentStatusSkipped   ThreatSignalArticleGetResponseProcessingStagesContentStatus = "skipped"
)

func (r ThreatSignalArticleGetResponseProcessingStagesContentStatus) IsKnown() bool {
	switch r {
	case ThreatSignalArticleGetResponseProcessingStagesContentStatusPending, ThreatSignalArticleGetResponseProcessingStagesContentStatusRunning, ThreatSignalArticleGetResponseProcessingStagesContentStatusSucceeded, ThreatSignalArticleGetResponseProcessingStagesContentStatusFailed, ThreatSignalArticleGetResponseProcessingStagesContentStatusSkipped:
		return true
	}
	return false
}

type ThreatSignalArticleGetResponseProcessingStagesEnrichment struct {
	// Step counts by status. Custom skills count once they start; the other steps
	// always count.
	Counts ThreatSignalArticleGetResponseProcessingStagesEnrichmentCounts `json:"counts" api:"required"`
	// When the stage's last step finished. Null until the stage is done.
	FinishedAt string `json:"finished_at" api:"required,nullable"`
	// When the stage's first step started.
	StartedAt string `json:"started_at" api:"required,nullable"`
	// pending: not started. running: in progress. succeeded: finished, including when
	// there was nothing to extract. failed: stopped without finishing; a later
	// recovery can still finish it. skipped: not run, because it is disabled or an
	// earlier stage failed or was skipped.
	Status ThreatSignalArticleGetResponseProcessingStagesEnrichmentStatus `json:"status" api:"required"`
	JSON   threatSignalArticleGetResponseProcessingStagesEnrichmentJSON   `json:"-"`
}

// threatSignalArticleGetResponseProcessingStagesEnrichmentJSON contains the JSON
// metadata for the struct
// [ThreatSignalArticleGetResponseProcessingStagesEnrichment]
type threatSignalArticleGetResponseProcessingStagesEnrichmentJSON struct {
	Counts      apijson.Field
	FinishedAt  apijson.Field
	StartedAt   apijson.Field
	Status      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleGetResponseProcessingStagesEnrichment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleGetResponseProcessingStagesEnrichmentJSON) RawJSON() string {
	return r.raw
}

// Step counts by status. Custom skills count once they start; the other steps
// always count.
type ThreatSignalArticleGetResponseProcessingStagesEnrichmentCounts struct {
	Failed      int64                                                              `json:"failed" api:"required"`
	NotRecorded int64                                                              `json:"not_recorded" api:"required"`
	Pending     int64                                                              `json:"pending" api:"required"`
	Running     int64                                                              `json:"running" api:"required"`
	Skipped     int64                                                              `json:"skipped" api:"required"`
	Succeeded   int64                                                              `json:"succeeded" api:"required"`
	Total       int64                                                              `json:"total" api:"required"`
	JSON        threatSignalArticleGetResponseProcessingStagesEnrichmentCountsJSON `json:"-"`
}

// threatSignalArticleGetResponseProcessingStagesEnrichmentCountsJSON contains the
// JSON metadata for the struct
// [ThreatSignalArticleGetResponseProcessingStagesEnrichmentCounts]
type threatSignalArticleGetResponseProcessingStagesEnrichmentCountsJSON struct {
	Failed      apijson.Field
	NotRecorded apijson.Field
	Pending     apijson.Field
	Running     apijson.Field
	Skipped     apijson.Field
	Succeeded   apijson.Field
	Total       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleGetResponseProcessingStagesEnrichmentCounts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleGetResponseProcessingStagesEnrichmentCountsJSON) RawJSON() string {
	return r.raw
}

// pending: not started. running: in progress. succeeded: finished, including when
// there was nothing to extract. failed: stopped without finishing; a later
// recovery can still finish it. skipped: not run, because it is disabled or an
// earlier stage failed or was skipped.
type ThreatSignalArticleGetResponseProcessingStagesEnrichmentStatus string

const (
	ThreatSignalArticleGetResponseProcessingStagesEnrichmentStatusPending   ThreatSignalArticleGetResponseProcessingStagesEnrichmentStatus = "pending"
	ThreatSignalArticleGetResponseProcessingStagesEnrichmentStatusRunning   ThreatSignalArticleGetResponseProcessingStagesEnrichmentStatus = "running"
	ThreatSignalArticleGetResponseProcessingStagesEnrichmentStatusSucceeded ThreatSignalArticleGetResponseProcessingStagesEnrichmentStatus = "succeeded"
	ThreatSignalArticleGetResponseProcessingStagesEnrichmentStatusFailed    ThreatSignalArticleGetResponseProcessingStagesEnrichmentStatus = "failed"
	ThreatSignalArticleGetResponseProcessingStagesEnrichmentStatusSkipped   ThreatSignalArticleGetResponseProcessingStagesEnrichmentStatus = "skipped"
)

func (r ThreatSignalArticleGetResponseProcessingStagesEnrichmentStatus) IsKnown() bool {
	switch r {
	case ThreatSignalArticleGetResponseProcessingStagesEnrichmentStatusPending, ThreatSignalArticleGetResponseProcessingStagesEnrichmentStatusRunning, ThreatSignalArticleGetResponseProcessingStagesEnrichmentStatusSucceeded, ThreatSignalArticleGetResponseProcessingStagesEnrichmentStatusFailed, ThreatSignalArticleGetResponseProcessingStagesEnrichmentStatusSkipped:
		return true
	}
	return false
}

type ThreatSignalArticleGetResponseProcessingStagesIndicators struct {
	// Step counts by status. Custom skills count once they start; the other steps
	// always count.
	Counts ThreatSignalArticleGetResponseProcessingStagesIndicatorsCounts `json:"counts" api:"required"`
	// When the stage's last step finished. Null until the stage is done.
	FinishedAt string `json:"finished_at" api:"required,nullable"`
	// When the stage's first step started.
	StartedAt string `json:"started_at" api:"required,nullable"`
	// pending: not started. running: in progress. succeeded: finished, including when
	// there was nothing to extract. failed: stopped without finishing; a later
	// recovery can still finish it. skipped: not run, because it is disabled or an
	// earlier stage failed or was skipped.
	Status ThreatSignalArticleGetResponseProcessingStagesIndicatorsStatus `json:"status" api:"required"`
	JSON   threatSignalArticleGetResponseProcessingStagesIndicatorsJSON   `json:"-"`
}

// threatSignalArticleGetResponseProcessingStagesIndicatorsJSON contains the JSON
// metadata for the struct
// [ThreatSignalArticleGetResponseProcessingStagesIndicators]
type threatSignalArticleGetResponseProcessingStagesIndicatorsJSON struct {
	Counts      apijson.Field
	FinishedAt  apijson.Field
	StartedAt   apijson.Field
	Status      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleGetResponseProcessingStagesIndicators) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleGetResponseProcessingStagesIndicatorsJSON) RawJSON() string {
	return r.raw
}

// Step counts by status. Custom skills count once they start; the other steps
// always count.
type ThreatSignalArticleGetResponseProcessingStagesIndicatorsCounts struct {
	Failed      int64                                                              `json:"failed" api:"required"`
	NotRecorded int64                                                              `json:"not_recorded" api:"required"`
	Pending     int64                                                              `json:"pending" api:"required"`
	Running     int64                                                              `json:"running" api:"required"`
	Skipped     int64                                                              `json:"skipped" api:"required"`
	Succeeded   int64                                                              `json:"succeeded" api:"required"`
	Total       int64                                                              `json:"total" api:"required"`
	JSON        threatSignalArticleGetResponseProcessingStagesIndicatorsCountsJSON `json:"-"`
}

// threatSignalArticleGetResponseProcessingStagesIndicatorsCountsJSON contains the
// JSON metadata for the struct
// [ThreatSignalArticleGetResponseProcessingStagesIndicatorsCounts]
type threatSignalArticleGetResponseProcessingStagesIndicatorsCountsJSON struct {
	Failed      apijson.Field
	NotRecorded apijson.Field
	Pending     apijson.Field
	Running     apijson.Field
	Skipped     apijson.Field
	Succeeded   apijson.Field
	Total       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleGetResponseProcessingStagesIndicatorsCounts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleGetResponseProcessingStagesIndicatorsCountsJSON) RawJSON() string {
	return r.raw
}

// pending: not started. running: in progress. succeeded: finished, including when
// there was nothing to extract. failed: stopped without finishing; a later
// recovery can still finish it. skipped: not run, because it is disabled or an
// earlier stage failed or was skipped.
type ThreatSignalArticleGetResponseProcessingStagesIndicatorsStatus string

const (
	ThreatSignalArticleGetResponseProcessingStagesIndicatorsStatusPending   ThreatSignalArticleGetResponseProcessingStagesIndicatorsStatus = "pending"
	ThreatSignalArticleGetResponseProcessingStagesIndicatorsStatusRunning   ThreatSignalArticleGetResponseProcessingStagesIndicatorsStatus = "running"
	ThreatSignalArticleGetResponseProcessingStagesIndicatorsStatusSucceeded ThreatSignalArticleGetResponseProcessingStagesIndicatorsStatus = "succeeded"
	ThreatSignalArticleGetResponseProcessingStagesIndicatorsStatusFailed    ThreatSignalArticleGetResponseProcessingStagesIndicatorsStatus = "failed"
	ThreatSignalArticleGetResponseProcessingStagesIndicatorsStatusSkipped   ThreatSignalArticleGetResponseProcessingStagesIndicatorsStatus = "skipped"
)

func (r ThreatSignalArticleGetResponseProcessingStagesIndicatorsStatus) IsKnown() bool {
	switch r {
	case ThreatSignalArticleGetResponseProcessingStagesIndicatorsStatusPending, ThreatSignalArticleGetResponseProcessingStagesIndicatorsStatusRunning, ThreatSignalArticleGetResponseProcessingStagesIndicatorsStatusSucceeded, ThreatSignalArticleGetResponseProcessingStagesIndicatorsStatusFailed, ThreatSignalArticleGetResponseProcessingStagesIndicatorsStatusSkipped:
		return true
	}
	return false
}

// Beta. The article's relevance to the account's active Priority Intelligence
// Requirements. Null when the article has not been scored against them, including
// when the account has no active PIRs, or has not been scored against the
// requested pir_id.
type ThreatSignalArticleGetResponseRelevance struct {
	// Beta. How relevant the article is to a Priority Intelligence Requirement: high,
	// medium, or low. Cloudflare may change the scores behind each band as relevance
	// scoring is calibrated.
	Band ThreatSignalArticleGetResponseRelevanceBand `json:"band" api:"required"`
	// Beta. The pir_id requested from the article list, or otherwise the account's
	// most relevant active PIR for this article.
	PirID string `json:"pir_id" api:"required" format:"uuid"`
	// Beta. Every active PIR the article was scored against, most relevant first.
	// Draft and deleted PIRs are excluded.
	Pirs []ThreatSignalArticleGetResponseRelevancePir `json:"pirs" api:"required"`
	JSON threatSignalArticleGetResponseRelevanceJSON  `json:"-"`
}

// threatSignalArticleGetResponseRelevanceJSON contains the JSON metadata for the
// struct [ThreatSignalArticleGetResponseRelevance]
type threatSignalArticleGetResponseRelevanceJSON struct {
	Band        apijson.Field
	PirID       apijson.Field
	Pirs        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleGetResponseRelevance) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleGetResponseRelevanceJSON) RawJSON() string {
	return r.raw
}

// Beta. How relevant the article is to a Priority Intelligence Requirement: high,
// medium, or low. Cloudflare may change the scores behind each band as relevance
// scoring is calibrated.
type ThreatSignalArticleGetResponseRelevanceBand string

const (
	ThreatSignalArticleGetResponseRelevanceBandLow    ThreatSignalArticleGetResponseRelevanceBand = "low"
	ThreatSignalArticleGetResponseRelevanceBandMedium ThreatSignalArticleGetResponseRelevanceBand = "medium"
	ThreatSignalArticleGetResponseRelevanceBandHigh   ThreatSignalArticleGetResponseRelevanceBand = "high"
)

func (r ThreatSignalArticleGetResponseRelevanceBand) IsKnown() bool {
	switch r {
	case ThreatSignalArticleGetResponseRelevanceBandLow, ThreatSignalArticleGetResponseRelevanceBandMedium, ThreatSignalArticleGetResponseRelevanceBandHigh:
		return true
	}
	return false
}

type ThreatSignalArticleGetResponseRelevancePir struct {
	// Beta. How relevant the article is to a Priority Intelligence Requirement: high,
	// medium, or low. Cloudflare may change the scores behind each band as relevance
	// scoring is calibrated.
	Band  ThreatSignalArticleGetResponseRelevancePirsBand `json:"band" api:"required"`
	PirID string                                          `json:"pir_id" api:"required" format:"uuid"`
	// Beta. current: scored against the PIR's current requirement. saved: the PIR's
	// structured definition no longer generates a valid requirement, for example
	// because its topic was retired, so the requirement from its last save was scored
	// instead.
	RequirementBasis ThreatSignalArticleGetResponseRelevancePirsRequirementBasis `json:"requirement_basis" api:"required"`
	JSON             threatSignalArticleGetResponseRelevancePirJSON              `json:"-"`
}

// threatSignalArticleGetResponseRelevancePirJSON contains the JSON metadata for
// the struct [ThreatSignalArticleGetResponseRelevancePir]
type threatSignalArticleGetResponseRelevancePirJSON struct {
	Band             apijson.Field
	PirID            apijson.Field
	RequirementBasis apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *ThreatSignalArticleGetResponseRelevancePir) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleGetResponseRelevancePirJSON) RawJSON() string {
	return r.raw
}

// Beta. How relevant the article is to a Priority Intelligence Requirement: high,
// medium, or low. Cloudflare may change the scores behind each band as relevance
// scoring is calibrated.
type ThreatSignalArticleGetResponseRelevancePirsBand string

const (
	ThreatSignalArticleGetResponseRelevancePirsBandLow    ThreatSignalArticleGetResponseRelevancePirsBand = "low"
	ThreatSignalArticleGetResponseRelevancePirsBandMedium ThreatSignalArticleGetResponseRelevancePirsBand = "medium"
	ThreatSignalArticleGetResponseRelevancePirsBandHigh   ThreatSignalArticleGetResponseRelevancePirsBand = "high"
)

func (r ThreatSignalArticleGetResponseRelevancePirsBand) IsKnown() bool {
	switch r {
	case ThreatSignalArticleGetResponseRelevancePirsBandLow, ThreatSignalArticleGetResponseRelevancePirsBandMedium, ThreatSignalArticleGetResponseRelevancePirsBandHigh:
		return true
	}
	return false
}

// Beta. current: scored against the PIR's current requirement. saved: the PIR's
// structured definition no longer generates a valid requirement, for example
// because its topic was retired, so the requirement from its last save was scored
// instead.
type ThreatSignalArticleGetResponseRelevancePirsRequirementBasis string

const (
	ThreatSignalArticleGetResponseRelevancePirsRequirementBasisCurrent ThreatSignalArticleGetResponseRelevancePirsRequirementBasis = "current"
	ThreatSignalArticleGetResponseRelevancePirsRequirementBasisSaved   ThreatSignalArticleGetResponseRelevancePirsRequirementBasis = "saved"
)

func (r ThreatSignalArticleGetResponseRelevancePirsRequirementBasis) IsKnown() bool {
	switch r {
	case ThreatSignalArticleGetResponseRelevancePirsRequirementBasisCurrent, ThreatSignalArticleGetResponseRelevancePirsRequirementBasisSaved:
		return true
	}
	return false
}

// Beta. Whether relevance and severity reflect the account's current Priority
// Intelligence Requirements, organization profile, and the article's current
// content. current: they do. stale: they were scored before a change; articles
// fetched in the last 7 days are being rescored, older articles keep these scores.
// pending: not scored yet, fetched in the last 7 days. unavailable: not scored,
// and will not be scored automatically, because it was fetched more than 7 days
// ago or processing failed. Updates to managed topics can take up to a day to mark
// scores stale. Null when the account has no active PIRs or none of its articles
// has been scored yet.
type ThreatSignalArticleGetResponseRelevanceCoverage string

const (
	ThreatSignalArticleGetResponseRelevanceCoverageCurrent     ThreatSignalArticleGetResponseRelevanceCoverage = "current"
	ThreatSignalArticleGetResponseRelevanceCoverageStale       ThreatSignalArticleGetResponseRelevanceCoverage = "stale"
	ThreatSignalArticleGetResponseRelevanceCoveragePending     ThreatSignalArticleGetResponseRelevanceCoverage = "pending"
	ThreatSignalArticleGetResponseRelevanceCoverageUnavailable ThreatSignalArticleGetResponseRelevanceCoverage = "unavailable"
)

func (r ThreatSignalArticleGetResponseRelevanceCoverage) IsKnown() bool {
	switch r {
	case ThreatSignalArticleGetResponseRelevanceCoverageCurrent, ThreatSignalArticleGetResponseRelevanceCoverageStale, ThreatSignalArticleGetResponseRelevanceCoveragePending, ThreatSignalArticleGetResponseRelevanceCoverageUnavailable:
		return true
	}
	return false
}

// Beta. Intrinsic article severity band, from informational to critical,
// independent of any organisation or Priority Intelligence Requirement. Null when
// the account has no active Priority Intelligence Requirements, scoring has not
// completed, or a historic article has not entered an automatic rescore window.
type ThreatSignalArticleGetResponseSeverity string

const (
	ThreatSignalArticleGetResponseSeverityInformational ThreatSignalArticleGetResponseSeverity = "informational"
	ThreatSignalArticleGetResponseSeverityLow           ThreatSignalArticleGetResponseSeverity = "low"
	ThreatSignalArticleGetResponseSeverityMedium        ThreatSignalArticleGetResponseSeverity = "medium"
	ThreatSignalArticleGetResponseSeverityHigh          ThreatSignalArticleGetResponseSeverity = "high"
	ThreatSignalArticleGetResponseSeverityCritical      ThreatSignalArticleGetResponseSeverity = "critical"
)

func (r ThreatSignalArticleGetResponseSeverity) IsKnown() bool {
	switch r {
	case ThreatSignalArticleGetResponseSeverityInformational, ThreatSignalArticleGetResponseSeverityLow, ThreatSignalArticleGetResponseSeverityMedium, ThreatSignalArticleGetResponseSeverityHigh, ThreatSignalArticleGetResponseSeverityCritical:
		return true
	}
	return false
}

type ThreatSignalArticleGetResponseTag struct {
	AppliedBy  ThreatSignalArticleGetResponseTagsAppliedBy `json:"applied_by" api:"required"`
	CategoryID string                                      `json:"categoryId" api:"required,nullable" format:"uuid"`
	UUID       string                                      `json:"uuid" api:"required" format:"uuid"`
	Value      string                                      `json:"value" api:"required"`
	JSON       threatSignalArticleGetResponseTagJSON       `json:"-"`
}

// threatSignalArticleGetResponseTagJSON contains the JSON metadata for the struct
// [ThreatSignalArticleGetResponseTag]
type threatSignalArticleGetResponseTagJSON struct {
	AppliedBy   apijson.Field
	CategoryID  apijson.Field
	UUID        apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleGetResponseTag) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleGetResponseTagJSON) RawJSON() string {
	return r.raw
}

type ThreatSignalArticleGetResponseTagsAppliedBy string

const (
	ThreatSignalArticleGetResponseTagsAppliedByAI      ThreatSignalArticleGetResponseTagsAppliedBy = "ai"
	ThreatSignalArticleGetResponseTagsAppliedByAnalyst ThreatSignalArticleGetResponseTagsAppliedBy = "analyst"
	ThreatSignalArticleGetResponseTagsAppliedBySystem  ThreatSignalArticleGetResponseTagsAppliedBy = "system"
)

func (r ThreatSignalArticleGetResponseTagsAppliedBy) IsKnown() bool {
	switch r {
	case ThreatSignalArticleGetResponseTagsAppliedByAI, ThreatSignalArticleGetResponseTagsAppliedByAnalyst, ThreatSignalArticleGetResponseTagsAppliedBySystem:
		return true
	}
	return false
}

type ThreatSignalArticleListParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Repeatable article UUID filter. Returns the union of matching account-owned
	// articles; use this to list every Threat Signals article referenced by an
	// indicator's sources.
	ArticleID param.Field[[]string] `query:"article_id" format:"uuid"`
	// Opaque cursor from a previous response's `next_cursor`. When provided,
	// pagination, ordering, totals, and article filters come from the cursor. Sending
	// `per_page`, `sort`, `include_total`, or any article filter alongside it returns
	// a 400 `CursorFilterConflictError`.
	Cursor param.Field[string] `query:"cursor"`
	// Exact match on a feed's legacy free-form category after trimming. Omit to
	// include every category; to filter by the categories shown on feeds, use
	// feed_category_id.
	FeedCategory param.Field[string] `query:"feed_category"`
	// Repeatable feed category UUID filter, using the ids from the feed categories
	// list. An article matches when its feed has any selected category; feeds without
	// a category never match.
	FeedCategoryID param.Field[[]ThreatSignalArticleListParamsFeedCategoryID] `query:"feed_category_id"`
	// Repeatable feed UUID filter. An article matches any selected feed. Omit to
	// include articles from every account feed.
	FeedID param.Field[[]string] `query:"feed_id" format:"uuid"`
	// Include articles fetched at or after this ISO 8601 date-time with Z or a numeric
	// UTC offset; normalized to UTC.
	FetchedAfter param.Field[time.Time] `query:"fetched_after" format:"date-time"`
	// Include articles fetched at or before this ISO 8601 date-time with Z or a
	// numeric UTC offset; normalized to UTC.
	FetchedBefore param.Field[time.Time] `query:"fetched_before" format:"date-time"`
	// When true on the first page, count matching articles and return an exact total.
	// Defaults to false; cursor pages do not recalculate totals.
	IncludeTotal param.Field[bool] `query:"include_total"`
	// Beta. Return only articles at or above this relevance band for pir_id, or for
	// any active PIR when pir_id is omitted. Excludes articles that have not been
	// scored.
	MinRelevance param.Field[ThreatSignalArticleListParamsMinRelevance] `query:"min_relevance"`
	// Number of articles per cursor page, from 1 to 100. Defaults to 20.
	PerPage param.Field[int64] `query:"per_page"`
	// Beta. Active Priority Intelligence Requirement to report, filter, and sort
	// relevance by. Omit to use each article's most relevant active PIR. Returns a 400
	// error unless the PIR is active.
	PirID param.Field[string] `query:"pir_id" format:"uuid"`
	// Include articles published at or after this ISO 8601 date-time with Z or a
	// numeric UTC offset; normalized to UTC.
	PublishedAfter param.Field[time.Time] `query:"published_after" format:"date-time"`
	// Include articles published at or before this ISO 8601 date-time with Z or a
	// numeric UTC offset; normalized to UTC.
	PublishedBefore param.Field[time.Time] `query:"published_before" format:"date-time"`
	// Filter by read state. Accepts true, false, 1, or 0; omit to include read and
	// unread articles.
	Read param.Field[bool] `query:"read"`
	// NFC-normalized, trimmed literal substring filter on article titles; ASCII
	// case-insensitive, from 1 to 500 characters.
	Search param.Field[string] `query:"search"`
	// Beta. Repeatable intrinsic severity band filter. An article matches any selected
	// band, the band reported as its severity. Excludes articles without a severity.
	// Like the severity field, severity is reported only while the account has an
	// active Priority Intelligence Requirement; otherwise no articles match.
	Severity param.Field[[]ThreatSignalArticleListParamsSeverity] `query:"severity"`
	// Sort by fetched_at, published_at, title, or relevance (beta). Prefix the field
	// with - for descending order; defaults to -fetched_at. -relevance lists the most
	// relevant articles first, by pir_id or by each article's most relevant active
	// PIR, with unscored articles last.
	Sort param.Field[string] `query:"sort"`
	// Filter by curated or custom feed source. Omit to include both source types.
	SourceType param.Field[ThreatSignalArticleListParamsSourceType] `query:"source_type"`
	// Legacy human-readable tag-value filter. Ignored when tag_id is supplied; prefer
	// tag_id.
	Tag param.Field[string] `query:"tag"`
	// Assignment provenance filter. When combined with tag_id or tag_category_id, the
	// matching assignment must have this provenance.
	TagAppliedBy param.Field[ThreatSignalArticleListParamsTagAppliedBy] `query:"tag_applied_by"`
	// Legacy category-name disambiguator for tag. It has no effect without tag; prefer
	// tag_category_id.
	TagCategory param.Field[string] `query:"tag_category"`
	// Repeatable tag-category UUID filter. An article matches any selected category;
	// when tag_id is also present, the tag and category groups are ANDed.
	TagCategoryID param.Field[[]string] `query:"tag_category_id" format:"uuid"`
	// Repeatable tag UUID filter. An article matches any selected tag.
	TagID param.Field[[]string] `query:"tag_id" format:"uuid"`
}

// URLQuery serializes [ThreatSignalArticleListParams]'s query parameters as
// `url.Values`.
func (r ThreatSignalArticleListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type ThreatSignalArticleListParamsFeedCategoryID string

const (
	ThreatSignalArticleListParamsFeedCategoryIDB12a0fd6F7b9_5393_9ef3F888d506c550  ThreatSignalArticleListParamsFeedCategoryID = "b12a0fd6-f7b9-5393-9ef3-f888d506c550"
	ThreatSignalArticleListParamsFeedCategoryIDD5b70eaa626f5761B55b6d9590df49fb    ThreatSignalArticleListParamsFeedCategoryID = "d5b70eaa-626f-5761-b55b-6d9590df49fb"
	ThreatSignalArticleListParamsFeedCategoryID3b572d2b890d5286_9433F18c85079030   ThreatSignalArticleListParamsFeedCategoryID = "3b572d2b-890d-5286-9433-f18c85079030"
	ThreatSignalArticleListParamsFeedCategoryID17f90d3b37d3_5241_8ad4_7d6abbc2006c ThreatSignalArticleListParamsFeedCategoryID = "17f90d3b-37d3-5241-8ad4-7d6abbc2006c"
	ThreatSignalArticleListParamsFeedCategoryIDC68f28e9_7e8f5d4b853bF3076893a9ee   ThreatSignalArticleListParamsFeedCategoryID = "c68f28e9-7e8f-5d4b-853b-f3076893a9ee"
	ThreatSignalArticleListParamsFeedCategoryIDBb0e4a94_38ab5c14_80a7_28cee9f4b139 ThreatSignalArticleListParamsFeedCategoryID = "bb0e4a94-38ab-5c14-80a7-28cee9f4b139"
	ThreatSignalArticleListParamsFeedCategoryIDB1ef66d9A73c58dcB269_22d34dfd11f4   ThreatSignalArticleListParamsFeedCategoryID = "b1ef66d9-a73c-58dc-b269-22d34dfd11f4"
	ThreatSignalArticleListParamsFeedCategoryIDAb02a976_0a20_5c76A553_7f6325afacfe ThreatSignalArticleListParamsFeedCategoryID = "ab02a976-0a20-5c76-a553-7f6325afacfe"
)

func (r ThreatSignalArticleListParamsFeedCategoryID) IsKnown() bool {
	switch r {
	case ThreatSignalArticleListParamsFeedCategoryIDB12a0fd6F7b9_5393_9ef3F888d506c550, ThreatSignalArticleListParamsFeedCategoryIDD5b70eaa626f5761B55b6d9590df49fb, ThreatSignalArticleListParamsFeedCategoryID3b572d2b890d5286_9433F18c85079030, ThreatSignalArticleListParamsFeedCategoryID17f90d3b37d3_5241_8ad4_7d6abbc2006c, ThreatSignalArticleListParamsFeedCategoryIDC68f28e9_7e8f5d4b853bF3076893a9ee, ThreatSignalArticleListParamsFeedCategoryIDBb0e4a94_38ab5c14_80a7_28cee9f4b139, ThreatSignalArticleListParamsFeedCategoryIDB1ef66d9A73c58dcB269_22d34dfd11f4, ThreatSignalArticleListParamsFeedCategoryIDAb02a976_0a20_5c76A553_7f6325afacfe:
		return true
	}
	return false
}

// Beta. Return only articles at or above this relevance band for pir_id, or for
// any active PIR when pir_id is omitted. Excludes articles that have not been
// scored.
type ThreatSignalArticleListParamsMinRelevance string

const (
	ThreatSignalArticleListParamsMinRelevanceLow    ThreatSignalArticleListParamsMinRelevance = "low"
	ThreatSignalArticleListParamsMinRelevanceMedium ThreatSignalArticleListParamsMinRelevance = "medium"
	ThreatSignalArticleListParamsMinRelevanceHigh   ThreatSignalArticleListParamsMinRelevance = "high"
)

func (r ThreatSignalArticleListParamsMinRelevance) IsKnown() bool {
	switch r {
	case ThreatSignalArticleListParamsMinRelevanceLow, ThreatSignalArticleListParamsMinRelevanceMedium, ThreatSignalArticleListParamsMinRelevanceHigh:
		return true
	}
	return false
}

type ThreatSignalArticleListParamsSeverity string

const (
	ThreatSignalArticleListParamsSeverityInformational ThreatSignalArticleListParamsSeverity = "informational"
	ThreatSignalArticleListParamsSeverityLow           ThreatSignalArticleListParamsSeverity = "low"
	ThreatSignalArticleListParamsSeverityMedium        ThreatSignalArticleListParamsSeverity = "medium"
	ThreatSignalArticleListParamsSeverityHigh          ThreatSignalArticleListParamsSeverity = "high"
	ThreatSignalArticleListParamsSeverityCritical      ThreatSignalArticleListParamsSeverity = "critical"
)

func (r ThreatSignalArticleListParamsSeverity) IsKnown() bool {
	switch r {
	case ThreatSignalArticleListParamsSeverityInformational, ThreatSignalArticleListParamsSeverityLow, ThreatSignalArticleListParamsSeverityMedium, ThreatSignalArticleListParamsSeverityHigh, ThreatSignalArticleListParamsSeverityCritical:
		return true
	}
	return false
}

// Filter by curated or custom feed source. Omit to include both source types.
type ThreatSignalArticleListParamsSourceType string

const (
	ThreatSignalArticleListParamsSourceTypeCurated ThreatSignalArticleListParamsSourceType = "curated"
	ThreatSignalArticleListParamsSourceTypeCustom  ThreatSignalArticleListParamsSourceType = "custom"
)

func (r ThreatSignalArticleListParamsSourceType) IsKnown() bool {
	switch r {
	case ThreatSignalArticleListParamsSourceTypeCurated, ThreatSignalArticleListParamsSourceTypeCustom:
		return true
	}
	return false
}

// Assignment provenance filter. When combined with tag_id or tag_category_id, the
// matching assignment must have this provenance.
type ThreatSignalArticleListParamsTagAppliedBy string

const (
	ThreatSignalArticleListParamsTagAppliedByAI      ThreatSignalArticleListParamsTagAppliedBy = "ai"
	ThreatSignalArticleListParamsTagAppliedByAnalyst ThreatSignalArticleListParamsTagAppliedBy = "analyst"
	ThreatSignalArticleListParamsTagAppliedBySystem  ThreatSignalArticleListParamsTagAppliedBy = "system"
)

func (r ThreatSignalArticleListParamsTagAppliedBy) IsKnown() bool {
	switch r {
	case ThreatSignalArticleListParamsTagAppliedByAI, ThreatSignalArticleListParamsTagAppliedByAnalyst, ThreatSignalArticleListParamsTagAppliedBySystem:
		return true
	}
	return false
}

type ThreatSignalArticleListResponseEnvelope struct {
	Errors  []ThreatSignalArticleListResponseEnvelopeErrors `json:"errors" api:"required"`
	Result  ThreatSignalArticleListResponse                 `json:"result" api:"required"`
	Success ThreatSignalArticleListResponseEnvelopeSuccess  `json:"success" api:"required"`
	JSON    threatSignalArticleListResponseEnvelopeJSON     `json:"-"`
}

// threatSignalArticleListResponseEnvelopeJSON contains the JSON metadata for the
// struct [ThreatSignalArticleListResponseEnvelope]
type threatSignalArticleListResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleListResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleListResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type ThreatSignalArticleListResponseEnvelopeErrors struct {
	Message string                                            `json:"message" api:"required"`
	JSON    threatSignalArticleListResponseEnvelopeErrorsJSON `json:"-"`
}

// threatSignalArticleListResponseEnvelopeErrorsJSON contains the JSON metadata for
// the struct [ThreatSignalArticleListResponseEnvelopeErrors]
type threatSignalArticleListResponseEnvelopeErrorsJSON struct {
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleListResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleListResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type ThreatSignalArticleListResponseEnvelopeSuccess bool

const (
	ThreatSignalArticleListResponseEnvelopeSuccessTrue ThreatSignalArticleListResponseEnvelopeSuccess = true
)

func (r ThreatSignalArticleListResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case ThreatSignalArticleListResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type ThreatSignalArticleBulkEditParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Array of article UUIDs to mark (1-50).
	ArticleIDs param.Field[[]string] `json:"article_ids" api:"required" format:"uuid"`
	// True to mark read, false to mark unread.
	Read param.Field[bool] `json:"read" api:"required"`
}

func (r ThreatSignalArticleBulkEditParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ThreatSignalArticleBulkEditResponseEnvelope struct {
	Errors   []ThreatSignalArticleBulkEditResponseEnvelopeErrors   `json:"errors" api:"required"`
	Messages []ThreatSignalArticleBulkEditResponseEnvelopeMessages `json:"messages" api:"required"`
	Result   ThreatSignalArticleBulkEditResponse                   `json:"result" api:"required"`
	Success  ThreatSignalArticleBulkEditResponseEnvelopeSuccess    `json:"success" api:"required"`
	JSON     threatSignalArticleBulkEditResponseEnvelopeJSON       `json:"-"`
}

// threatSignalArticleBulkEditResponseEnvelopeJSON contains the JSON metadata for
// the struct [ThreatSignalArticleBulkEditResponseEnvelope]
type threatSignalArticleBulkEditResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Messages    apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleBulkEditResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleBulkEditResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type ThreatSignalArticleBulkEditResponseEnvelopeErrors struct {
	Message string                                                `json:"message" api:"required"`
	JSON    threatSignalArticleBulkEditResponseEnvelopeErrorsJSON `json:"-"`
}

// threatSignalArticleBulkEditResponseEnvelopeErrorsJSON contains the JSON metadata
// for the struct [ThreatSignalArticleBulkEditResponseEnvelopeErrors]
type threatSignalArticleBulkEditResponseEnvelopeErrorsJSON struct {
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleBulkEditResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleBulkEditResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type ThreatSignalArticleBulkEditResponseEnvelopeMessages struct {
	Message  string                                                  `json:"message" api:"required"`
	Code     float64                                                 `json:"code"`
	Expected string                                                  `json:"expected"`
	Path     []string                                                `json:"path"`
	JSON     threatSignalArticleBulkEditResponseEnvelopeMessagesJSON `json:"-"`
}

// threatSignalArticleBulkEditResponseEnvelopeMessagesJSON contains the JSON
// metadata for the struct [ThreatSignalArticleBulkEditResponseEnvelopeMessages]
type threatSignalArticleBulkEditResponseEnvelopeMessagesJSON struct {
	Message     apijson.Field
	Code        apijson.Field
	Expected    apijson.Field
	Path        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleBulkEditResponseEnvelopeMessages) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleBulkEditResponseEnvelopeMessagesJSON) RawJSON() string {
	return r.raw
}

type ThreatSignalArticleBulkEditResponseEnvelopeSuccess bool

const (
	ThreatSignalArticleBulkEditResponseEnvelopeSuccessTrue ThreatSignalArticleBulkEditResponseEnvelopeSuccess = true
)

func (r ThreatSignalArticleBulkEditResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case ThreatSignalArticleBulkEditResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type ThreatSignalArticleEditParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// True to mark the article read, false to mark unread.
	Read param.Field[bool] `json:"read" api:"required"`
}

func (r ThreatSignalArticleEditParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ThreatSignalArticleEditResponseEnvelope struct {
	Errors  []ThreatSignalArticleEditResponseEnvelopeErrors `json:"errors" api:"required"`
	Result  ThreatSignalArticleEditResponse                 `json:"result" api:"required"`
	Success ThreatSignalArticleEditResponseEnvelopeSuccess  `json:"success" api:"required"`
	JSON    threatSignalArticleEditResponseEnvelopeJSON     `json:"-"`
}

// threatSignalArticleEditResponseEnvelopeJSON contains the JSON metadata for the
// struct [ThreatSignalArticleEditResponseEnvelope]
type threatSignalArticleEditResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleEditResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleEditResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type ThreatSignalArticleEditResponseEnvelopeErrors struct {
	Message string                                            `json:"message" api:"required"`
	JSON    threatSignalArticleEditResponseEnvelopeErrorsJSON `json:"-"`
}

// threatSignalArticleEditResponseEnvelopeErrorsJSON contains the JSON metadata for
// the struct [ThreatSignalArticleEditResponseEnvelopeErrors]
type threatSignalArticleEditResponseEnvelopeErrorsJSON struct {
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleEditResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleEditResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type ThreatSignalArticleEditResponseEnvelopeSuccess bool

const (
	ThreatSignalArticleEditResponseEnvelopeSuccessTrue ThreatSignalArticleEditResponseEnvelopeSuccess = true
)

func (r ThreatSignalArticleEditResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case ThreatSignalArticleEditResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type ThreatSignalArticleGetParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type ThreatSignalArticleGetResponseEnvelope struct {
	Errors  []ThreatSignalArticleGetResponseEnvelopeErrors `json:"errors" api:"required"`
	Result  ThreatSignalArticleGetResponse                 `json:"result" api:"required"`
	Success ThreatSignalArticleGetResponseEnvelopeSuccess  `json:"success" api:"required"`
	JSON    threatSignalArticleGetResponseEnvelopeJSON     `json:"-"`
}

// threatSignalArticleGetResponseEnvelopeJSON contains the JSON metadata for the
// struct [ThreatSignalArticleGetResponseEnvelope]
type threatSignalArticleGetResponseEnvelopeJSON struct {
	Errors      apijson.Field
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type ThreatSignalArticleGetResponseEnvelopeErrors struct {
	Message string                                           `json:"message" api:"required"`
	JSON    threatSignalArticleGetResponseEnvelopeErrorsJSON `json:"-"`
}

// threatSignalArticleGetResponseEnvelopeErrorsJSON contains the JSON metadata for
// the struct [ThreatSignalArticleGetResponseEnvelopeErrors]
type threatSignalArticleGetResponseEnvelopeErrorsJSON struct {
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreatSignalArticleGetResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threatSignalArticleGetResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}

type ThreatSignalArticleGetResponseEnvelopeSuccess bool

const (
	ThreatSignalArticleGetResponseEnvelopeSuccessTrue ThreatSignalArticleGetResponseEnvelopeSuccess = true
)

func (r ThreatSignalArticleGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case ThreatSignalArticleGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
