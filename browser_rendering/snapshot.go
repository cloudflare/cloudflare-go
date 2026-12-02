// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package browser_rendering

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
	"github.com/cloudflare/cloudflare-go/v7/shared"
	"github.com/tidwall/gjson"
)

// SnapshotService contains methods and other services that help with interacting
// with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSnapshotService] method instead.
type SnapshotService struct {
	Options []option.RequestOption
}

// NewSnapshotService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewSnapshotService(opts ...option.RequestOption) (r *SnapshotService) {
	r = &SnapshotService{}
	r.Options = opts
	return
}

// Capture at least two formats from one prepared page: HTML, screenshot, Markdown,
// accessibility tree, PDF, links, scrape, or JSON. Defaults to HTML and
// screenshot. Format-specific options use the same fields as standalone actions.
// Scrape requires elements. JSON snapshots share one actionTimeout budget across
// navigation, captures, retries, and AI (default 60 seconds, maximum 120 seconds).
// Other snapshots retain existing timeout behavior. Formats use a fixed capture
// order, not array order; a live page may change between captures. Any format
// failure fails the request.
func (r *SnapshotService) New(ctx context.Context, params SnapshotNewParams, opts ...option.RequestOption) (res *SnapshotNewResponse, err error) {
	var env SnapshotNewResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/browser-rendering/snapshot", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type SnapshotNewResponse struct {
	// Accessibility tree node
	AccessibilityTree SnapshotNewResponseAccessibilityTree `json:"accessibilityTree"`
	// HTML content.
	Content string `json:"content"`
	// Data extracted from the page HTML by the requested prompt.
	Json SnapshotNewResponseJsonUnion `json:"json"`
	// Links found on the page.
	Links []string `json:"links"`
	// Markdown content. Prefixed with YAML frontmatter (e.g. `title`) when the page
	// provides that metadata.
	Markdown string `json:"markdown"`
	// Base64 encoded PDF.
	PDF string `json:"pdf"`
	// Elements matched by the requested selectors.
	Scrape []SnapshotNewResponseScrape `json:"scrape"`
	// Base64 encoded image.
	Screenshot string                  `json:"screenshot"`
	JSON       snapshotNewResponseJSON `json:"-"`
}

// snapshotNewResponseJSON contains the JSON metadata for the struct
// [SnapshotNewResponse]
type snapshotNewResponseJSON struct {
	AccessibilityTree apijson.Field
	Content           apijson.Field
	Json              apijson.Field
	Links             apijson.Field
	Markdown          apijson.Field
	PDF               apijson.Field
	Scrape            apijson.Field
	Screenshot        apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *SnapshotNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r snapshotNewResponseJSON) RawJSON() string {
	return r.raw
}

// Accessibility tree node
type SnapshotNewResponseAccessibilityTree struct {
	Role            string                                           `json:"role" api:"required"`
	Autocomplete    string                                           `json:"autocomplete"`
	Checked         SnapshotNewResponseAccessibilityTreeCheckedUnion `json:"checked"`
	Children        []interface{}                                    `json:"children"`
	Description     string                                           `json:"description"`
	Disabled        bool                                             `json:"disabled"`
	Expanded        bool                                             `json:"expanded"`
	Focused         bool                                             `json:"focused"`
	Haspopup        string                                           `json:"haspopup"`
	Invalid         string                                           `json:"invalid"`
	Keyshortcuts    string                                           `json:"keyshortcuts"`
	Level           float64                                          `json:"level"`
	Modal           bool                                             `json:"modal"`
	Multiline       bool                                             `json:"multiline"`
	Multiselectable bool                                             `json:"multiselectable"`
	Name            string                                           `json:"name"`
	Orientation     string                                           `json:"orientation"`
	Pressed         SnapshotNewResponseAccessibilityTreePressedUnion `json:"pressed"`
	Readonly        bool                                             `json:"readonly"`
	Required        bool                                             `json:"required"`
	Roledescription string                                           `json:"roledescription"`
	Selected        bool                                             `json:"selected"`
	Value           SnapshotNewResponseAccessibilityTreeValueUnion   `json:"value"`
	Valuemax        float64                                          `json:"valuemax"`
	Valuemin        float64                                          `json:"valuemin"`
	Valuetext       string                                           `json:"valuetext"`
	JSON            snapshotNewResponseAccessibilityTreeJSON         `json:"-"`
}

// snapshotNewResponseAccessibilityTreeJSON contains the JSON metadata for the
// struct [SnapshotNewResponseAccessibilityTree]
type snapshotNewResponseAccessibilityTreeJSON struct {
	Role            apijson.Field
	Autocomplete    apijson.Field
	Checked         apijson.Field
	Children        apijson.Field
	Description     apijson.Field
	Disabled        apijson.Field
	Expanded        apijson.Field
	Focused         apijson.Field
	Haspopup        apijson.Field
	Invalid         apijson.Field
	Keyshortcuts    apijson.Field
	Level           apijson.Field
	Modal           apijson.Field
	Multiline       apijson.Field
	Multiselectable apijson.Field
	Name            apijson.Field
	Orientation     apijson.Field
	Pressed         apijson.Field
	Readonly        apijson.Field
	Required        apijson.Field
	Roledescription apijson.Field
	Selected        apijson.Field
	Value           apijson.Field
	Valuemax        apijson.Field
	Valuemin        apijson.Field
	Valuetext       apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *SnapshotNewResponseAccessibilityTree) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r snapshotNewResponseAccessibilityTreeJSON) RawJSON() string {
	return r.raw
}

// Union satisfied by [shared.UnionBool] or
// [SnapshotNewResponseAccessibilityTreeCheckedString].
type SnapshotNewResponseAccessibilityTreeCheckedUnion interface {
	ImplementsSnapshotNewResponseAccessibilityTreeCheckedUnion()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*SnapshotNewResponseAccessibilityTreeCheckedUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.True,
			Type:       reflect.TypeOf(shared.UnionBool(false)),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.False,
			Type:       reflect.TypeOf(shared.UnionBool(false)),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(SnapshotNewResponseAccessibilityTreeCheckedString("")),
		},
	)
}

type SnapshotNewResponseAccessibilityTreeCheckedString string

const (
	SnapshotNewResponseAccessibilityTreeCheckedStringMixed SnapshotNewResponseAccessibilityTreeCheckedString = "mixed"
)

func (r SnapshotNewResponseAccessibilityTreeCheckedString) IsKnown() bool {
	switch r {
	case SnapshotNewResponseAccessibilityTreeCheckedStringMixed:
		return true
	}
	return false
}

func (r SnapshotNewResponseAccessibilityTreeCheckedString) ImplementsSnapshotNewResponseAccessibilityTreeCheckedUnion() {
}

// Union satisfied by [shared.UnionBool] or
// [SnapshotNewResponseAccessibilityTreePressedString].
type SnapshotNewResponseAccessibilityTreePressedUnion interface {
	ImplementsSnapshotNewResponseAccessibilityTreePressedUnion()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*SnapshotNewResponseAccessibilityTreePressedUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.True,
			Type:       reflect.TypeOf(shared.UnionBool(false)),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.False,
			Type:       reflect.TypeOf(shared.UnionBool(false)),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(SnapshotNewResponseAccessibilityTreePressedString("")),
		},
	)
}

type SnapshotNewResponseAccessibilityTreePressedString string

const (
	SnapshotNewResponseAccessibilityTreePressedStringMixed SnapshotNewResponseAccessibilityTreePressedString = "mixed"
)

func (r SnapshotNewResponseAccessibilityTreePressedString) IsKnown() bool {
	switch r {
	case SnapshotNewResponseAccessibilityTreePressedStringMixed:
		return true
	}
	return false
}

func (r SnapshotNewResponseAccessibilityTreePressedString) ImplementsSnapshotNewResponseAccessibilityTreePressedUnion() {
}

// Union satisfied by [shared.UnionString] or [shared.UnionFloat].
type SnapshotNewResponseAccessibilityTreeValueUnion interface {
	ImplementsSnapshotNewResponseAccessibilityTreeValueUnion()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*SnapshotNewResponseAccessibilityTreeValueUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(shared.UnionString("")),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.Number,
			Type:       reflect.TypeOf(shared.UnionFloat(0)),
		},
	)
}

// Data extracted from the page HTML by the requested prompt.
//
// Union satisfied by [SnapshotNewResponseJsonMap] or
// [SnapshotNewResponseJsonArray].
type SnapshotNewResponseJsonUnion interface {
	implementsSnapshotNewResponseJsonUnion()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*SnapshotNewResponseJsonUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(SnapshotNewResponseJsonMap{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(SnapshotNewResponseJsonArray{}),
		},
	)
}

type SnapshotNewResponseJsonMap map[string]interface{}

func (r SnapshotNewResponseJsonMap) implementsSnapshotNewResponseJsonUnion() {}

type SnapshotNewResponseJsonArray []interface{}

func (r SnapshotNewResponseJsonArray) implementsSnapshotNewResponseJsonUnion() {}

type SnapshotNewResponseScrape struct {
	Results  []SnapshotNewResponseScrapeResult `json:"results" api:"required"`
	Selector string                            `json:"selector" api:"required"`
	JSON     snapshotNewResponseScrapeJSON     `json:"-"`
}

// snapshotNewResponseScrapeJSON contains the JSON metadata for the struct
// [SnapshotNewResponseScrape]
type snapshotNewResponseScrapeJSON struct {
	Results     apijson.Field
	Selector    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SnapshotNewResponseScrape) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r snapshotNewResponseScrapeJSON) RawJSON() string {
	return r.raw
}

type SnapshotNewResponseScrapeResult struct {
	Attributes []SnapshotNewResponseScrapeResultsAttribute `json:"attributes" api:"required"`
	HTML       string                                      `json:"html" api:"required"`
	Left       float64                                     `json:"left" api:"required"`
	Top        float64                                     `json:"top" api:"required"`
	Height     float64                                     `json:"height"`
	Text       string                                      `json:"text"`
	Width      float64                                     `json:"width"`
	JSON       snapshotNewResponseScrapeResultJSON         `json:"-"`
}

// snapshotNewResponseScrapeResultJSON contains the JSON metadata for the struct
// [SnapshotNewResponseScrapeResult]
type snapshotNewResponseScrapeResultJSON struct {
	Attributes  apijson.Field
	HTML        apijson.Field
	Left        apijson.Field
	Top         apijson.Field
	Height      apijson.Field
	Text        apijson.Field
	Width       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SnapshotNewResponseScrapeResult) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r snapshotNewResponseScrapeResultJSON) RawJSON() string {
	return r.raw
}

type SnapshotNewResponseScrapeResultsAttribute struct {
	Name  string                                        `json:"name" api:"required"`
	Value string                                        `json:"value" api:"required"`
	JSON  snapshotNewResponseScrapeResultsAttributeJSON `json:"-"`
}

// snapshotNewResponseScrapeResultsAttributeJSON contains the JSON metadata for the
// struct [SnapshotNewResponseScrapeResultsAttribute]
type snapshotNewResponseScrapeResultsAttributeJSON struct {
	Name        apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SnapshotNewResponseScrapeResultsAttribute) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r snapshotNewResponseScrapeResultsAttributeJSON) RawJSON() string {
	return r.raw
}

type SnapshotNewParams struct {
	// Account ID.
	AccountID param.Field[string]        `path:"account_id" api:"required"`
	Body      SnapshotNewParamsBodyUnion `json:"body" api:"required"`
	// Rendering backend. Set to `kitesurf` to use Kitesurf (beta).
	Browser param.Field[SnapshotNewParamsBrowser] `query:"browser"`
	// Cache TTL default is 5s. Set to 0 to disable.
	CacheTTL param.Field[float64] `query:"cacheTTL"`
}

func (r SnapshotNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r.Body)
}

// URLQuery serializes [SnapshotNewParams]'s query parameters as `url.Values`.
func (r SnapshotNewParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type SnapshotNewParamsBody struct {
	// The maximum duration allowed for the browser action to complete after the page
	// has loaded (such as taking screenshots, extracting content, or generating PDFs).
	// If this time limit is exceeded, the action stops and returns a timeout error.
	ActionTimeout       param.Field[float64]     `json:"actionTimeout"`
	AddScriptTag        param.Field[interface{}] `json:"addScriptTag"`
	AddStyleTag         param.Field[interface{}] `json:"addStyleTag"`
	AllowRequestPattern param.Field[interface{}] `json:"allowRequestPattern"`
	AllowResourceTypes  param.Field[interface{}] `json:"allowResourceTypes"`
	Authenticate        param.Field[interface{}] `json:"authenticate"`
	// Attempt to proceed when 'awaited' events fail or timeout.
	BestAttempt          param.Field[bool]        `json:"bestAttempt"`
	Cookies              param.Field[interface{}] `json:"cookies"`
	CustomAI             param.Field[interface{}] `json:"custom_ai"`
	Elements             param.Field[interface{}] `json:"elements"`
	EmulateMediaType     param.Field[string]      `json:"emulateMediaType"`
	ExcludeExternalLinks param.Field[bool]        `json:"excludeExternalLinks"`
	Formats              param.Field[interface{}] `json:"formats"`
	GotoOptions          param.Field[interface{}] `json:"gotoOptions"`
	HTML                 param.Field[string]      `json:"html"`
	InterestingOnly      param.Field[bool]        `json:"interestingOnly"`
	PDFOptions           param.Field[interface{}] `json:"pdfOptions"`
	Prompt               param.Field[string]      `json:"prompt"`
	RejectRequestPattern param.Field[interface{}] `json:"rejectRequestPattern"`
	RejectResourceTypes  param.Field[interface{}] `json:"rejectResourceTypes"`
	ResponseFormat       param.Field[interface{}] `json:"response_format"`
	Root                 param.Field[string]      `json:"root"`
	ScreenshotOptions    param.Field[interface{}] `json:"screenshotOptions"`
	ScrollPage           param.Field[bool]        `json:"scrollPage"`
	Selector             param.Field[string]      `json:"selector"`
	SetExtraHTTPHeaders  param.Field[interface{}] `json:"setExtraHTTPHeaders"`
	SetJavaScriptEnabled param.Field[bool]        `json:"setJavaScriptEnabled"`
	URL                  param.Field[string]      `json:"url"`
	UserAgent            param.Field[string]      `json:"userAgent"`
	Viewport             param.Field[interface{}] `json:"viewport"`
	VisibleLinksOnly     param.Field[bool]        `json:"visibleLinksOnly"`
	WaitForSelector      param.Field[interface{}] `json:"waitForSelector"`
	// Waits for a specified timeout before continuing.
	WaitForTimeout param.Field[float64] `json:"waitForTimeout"`
}

func (r SnapshotNewParamsBody) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r SnapshotNewParamsBody) implementsSnapshotNewParamsBodyUnion() {}

// Satisfied by [browser_rendering.SnapshotNewParamsBodyObject],
// [browser_rendering.SnapshotNewParamsBodyObject], [SnapshotNewParamsBody].
type SnapshotNewParamsBodyUnion interface {
	implementsSnapshotNewParamsBodyUnion()
}

type SnapshotNewParamsBodyObject struct {
	URL param.Field[string] `json:"url" api:"required"`
	// The maximum duration allowed for the browser action to complete after the page
	// has loaded (such as taking screenshots, extracting content, or generating PDFs).
	// If this time limit is exceeded, the action stops and returns a timeout error.
	ActionTimeout param.Field[float64] `json:"actionTimeout"`
	// Adds a script element into the page with the desired URL or content.
	AddScriptTag param.Field[[]SnapshotNewParamsBodyObjectAddScriptTag] `json:"addScriptTag"`
	// Adds a `<link rel="stylesheet">` tag into the page with the desired URL or a
	// `<style type="text/css">` tag with the content.
	AddStyleTag param.Field[[]SnapshotNewParamsBodyObjectAddStyleTag] `json:"addStyleTag"`
	// Only allow requests that match the provided regex patterns, eg. '/^.\*\.(css)'.
	// Reject rules are applied first.
	AllowRequestPattern param.Field[[]string] `json:"allowRequestPattern"`
	// Only allow requests that match the provided resource types, eg. 'image' or
	// 'script'. Reject rules are applied first.
	AllowResourceTypes param.Field[[]SnapshotNewParamsBodyObjectAllowResourceType] `json:"allowResourceTypes"`
	// Provide credentials for HTTP authentication.
	Authenticate param.Field[SnapshotNewParamsBodyObjectAuthenticate] `json:"authenticate"`
	// Attempt to proceed when 'awaited' events fail or timeout.
	BestAttempt param.Field[bool] `json:"bestAttempt"`
	// Check [options](https://pptr.dev/api/puppeteer.page.setcookie).
	Cookies param.Field[[]SnapshotNewParamsBodyObjectCookie] `json:"cookies"`
	// Optional list of custom AI models to use for the request. The models will be
	// tried in the order provided, and in case a model returns an error, the next one
	// will be used as fallback.
	CustomAI             param.Field[[]SnapshotNewParamsBodyObjectCustomAI] `json:"custom_ai"`
	Elements             param.Field[[]SnapshotNewParamsBodyObjectElement]  `json:"elements"`
	EmulateMediaType     param.Field[string]                                `json:"emulateMediaType"`
	ExcludeExternalLinks param.Field[bool]                                  `json:"excludeExternalLinks"`
	Formats              param.Field[[]SnapshotNewParamsBodyObjectFormat]   `json:"formats"`
	// Check [options](https://pptr.dev/api/puppeteer.gotooptions).
	GotoOptions     param.Field[SnapshotNewParamsBodyObjectGotoOptions] `json:"gotoOptions"`
	HTML            param.Field[string]                                 `json:"html"`
	InterestingOnly param.Field[bool]                                   `json:"interestingOnly"`
	// Check [options](https://pptr.dev/api/puppeteer.pdfoptions).
	PDFOptions param.Field[SnapshotNewParamsBodyObjectPDFOptions] `json:"pdfOptions"`
	Prompt     param.Field[string]                                `json:"prompt"`
	// Block undesired requests that match the provided regex patterns, eg.
	// '/^.\*\.(css)'.
	RejectRequestPattern param.Field[[]string] `json:"rejectRequestPattern"`
	// Block undesired requests that match the provided resource types, eg. 'image' or
	// 'script'.
	RejectResourceTypes  param.Field[[]SnapshotNewParamsBodyObjectRejectResourceType] `json:"rejectResourceTypes"`
	ResponseFormat       param.Field[SnapshotNewParamsBodyObjectResponseFormat]       `json:"response_format"`
	Root                 param.Field[string]                                          `json:"root"`
	ScreenshotOptions    param.Field[SnapshotNewParamsBodyObjectScreenshotOptions]    `json:"screenshotOptions"`
	ScrollPage           param.Field[bool]                                            `json:"scrollPage"`
	Selector             param.Field[string]                                          `json:"selector"`
	SetExtraHTTPHeaders  param.Field[map[string]string]                               `json:"setExtraHTTPHeaders"`
	SetJavaScriptEnabled param.Field[bool]                                            `json:"setJavaScriptEnabled"`
	UserAgent            param.Field[string]                                          `json:"userAgent"`
	// Check [options](https://pptr.dev/api/puppeteer.page.setviewport).
	Viewport         param.Field[SnapshotNewParamsBodyObjectViewport] `json:"viewport"`
	VisibleLinksOnly param.Field[bool]                                `json:"visibleLinksOnly"`
	// Wait for the selector to appear in page. Check
	// [options](https://pptr.dev/api/puppeteer.page.waitforselector).
	WaitForSelector param.Field[SnapshotNewParamsBodyObjectWaitForSelector] `json:"waitForSelector"`
	// Waits for a specified timeout before continuing.
	WaitForTimeout param.Field[float64] `json:"waitForTimeout"`
}

func (r SnapshotNewParamsBodyObject) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r SnapshotNewParamsBodyObject) implementsSnapshotNewParamsBodyUnion() {}

type SnapshotNewParamsBodyObjectAddScriptTag struct {
	ID      param.Field[string] `json:"id"`
	Content param.Field[string] `json:"content"`
	Type    param.Field[string] `json:"type"`
	URL     param.Field[string] `json:"url" format:"uri"`
}

func (r SnapshotNewParamsBodyObjectAddScriptTag) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type SnapshotNewParamsBodyObjectAddStyleTag struct {
	Content param.Field[string] `json:"content"`
	URL     param.Field[string] `json:"url" format:"uri"`
}

func (r SnapshotNewParamsBodyObjectAddStyleTag) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type SnapshotNewParamsBodyObjectAllowResourceType string

const (
	SnapshotNewParamsBodyObjectAllowResourceTypeDocument           SnapshotNewParamsBodyObjectAllowResourceType = "document"
	SnapshotNewParamsBodyObjectAllowResourceTypeStylesheet         SnapshotNewParamsBodyObjectAllowResourceType = "stylesheet"
	SnapshotNewParamsBodyObjectAllowResourceTypeImage              SnapshotNewParamsBodyObjectAllowResourceType = "image"
	SnapshotNewParamsBodyObjectAllowResourceTypeMedia              SnapshotNewParamsBodyObjectAllowResourceType = "media"
	SnapshotNewParamsBodyObjectAllowResourceTypeFont               SnapshotNewParamsBodyObjectAllowResourceType = "font"
	SnapshotNewParamsBodyObjectAllowResourceTypeScript             SnapshotNewParamsBodyObjectAllowResourceType = "script"
	SnapshotNewParamsBodyObjectAllowResourceTypeTexttrack          SnapshotNewParamsBodyObjectAllowResourceType = "texttrack"
	SnapshotNewParamsBodyObjectAllowResourceTypeXHR                SnapshotNewParamsBodyObjectAllowResourceType = "xhr"
	SnapshotNewParamsBodyObjectAllowResourceTypeFetch              SnapshotNewParamsBodyObjectAllowResourceType = "fetch"
	SnapshotNewParamsBodyObjectAllowResourceTypePrefetch           SnapshotNewParamsBodyObjectAllowResourceType = "prefetch"
	SnapshotNewParamsBodyObjectAllowResourceTypeEventsource        SnapshotNewParamsBodyObjectAllowResourceType = "eventsource"
	SnapshotNewParamsBodyObjectAllowResourceTypeWebsocket          SnapshotNewParamsBodyObjectAllowResourceType = "websocket"
	SnapshotNewParamsBodyObjectAllowResourceTypeManifest           SnapshotNewParamsBodyObjectAllowResourceType = "manifest"
	SnapshotNewParamsBodyObjectAllowResourceTypeSignedexchange     SnapshotNewParamsBodyObjectAllowResourceType = "signedexchange"
	SnapshotNewParamsBodyObjectAllowResourceTypePing               SnapshotNewParamsBodyObjectAllowResourceType = "ping"
	SnapshotNewParamsBodyObjectAllowResourceTypeCspviolationreport SnapshotNewParamsBodyObjectAllowResourceType = "cspviolationreport"
	SnapshotNewParamsBodyObjectAllowResourceTypePreflight          SnapshotNewParamsBodyObjectAllowResourceType = "preflight"
	SnapshotNewParamsBodyObjectAllowResourceTypeOther              SnapshotNewParamsBodyObjectAllowResourceType = "other"
)

func (r SnapshotNewParamsBodyObjectAllowResourceType) IsKnown() bool {
	switch r {
	case SnapshotNewParamsBodyObjectAllowResourceTypeDocument, SnapshotNewParamsBodyObjectAllowResourceTypeStylesheet, SnapshotNewParamsBodyObjectAllowResourceTypeImage, SnapshotNewParamsBodyObjectAllowResourceTypeMedia, SnapshotNewParamsBodyObjectAllowResourceTypeFont, SnapshotNewParamsBodyObjectAllowResourceTypeScript, SnapshotNewParamsBodyObjectAllowResourceTypeTexttrack, SnapshotNewParamsBodyObjectAllowResourceTypeXHR, SnapshotNewParamsBodyObjectAllowResourceTypeFetch, SnapshotNewParamsBodyObjectAllowResourceTypePrefetch, SnapshotNewParamsBodyObjectAllowResourceTypeEventsource, SnapshotNewParamsBodyObjectAllowResourceTypeWebsocket, SnapshotNewParamsBodyObjectAllowResourceTypeManifest, SnapshotNewParamsBodyObjectAllowResourceTypeSignedexchange, SnapshotNewParamsBodyObjectAllowResourceTypePing, SnapshotNewParamsBodyObjectAllowResourceTypeCspviolationreport, SnapshotNewParamsBodyObjectAllowResourceTypePreflight, SnapshotNewParamsBodyObjectAllowResourceTypeOther:
		return true
	}
	return false
}

// Provide credentials for HTTP authentication.
type SnapshotNewParamsBodyObjectAuthenticate struct {
	Password param.Field[string] `json:"password" api:"required"`
	Username param.Field[string] `json:"username" api:"required"`
}

func (r SnapshotNewParamsBodyObjectAuthenticate) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type SnapshotNewParamsBodyObjectCookie struct {
	// Cookie name.
	Name         param.Field[string]                                         `json:"name" api:"required"`
	Value        param.Field[string]                                         `json:"value" api:"required"`
	Domain       param.Field[string]                                         `json:"domain"`
	Expires      param.Field[float64]                                        `json:"expires"`
	HTTPOnly     param.Field[bool]                                           `json:"httpOnly"`
	PartitionKey param.Field[string]                                         `json:"partitionKey"`
	Path         param.Field[string]                                         `json:"path"`
	Priority     param.Field[SnapshotNewParamsBodyObjectCookiesPriority]     `json:"priority"`
	SameParty    param.Field[bool]                                           `json:"sameParty"`
	SameSite     param.Field[SnapshotNewParamsBodyObjectCookiesSameSite]     `json:"sameSite"`
	Secure       param.Field[bool]                                           `json:"secure"`
	SourcePort   param.Field[float64]                                        `json:"sourcePort"`
	SourceScheme param.Field[SnapshotNewParamsBodyObjectCookiesSourceScheme] `json:"sourceScheme"`
	URL          param.Field[string]                                         `json:"url"`
}

func (r SnapshotNewParamsBodyObjectCookie) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type SnapshotNewParamsBodyObjectCookiesPriority string

const (
	SnapshotNewParamsBodyObjectCookiesPriorityLow    SnapshotNewParamsBodyObjectCookiesPriority = "Low"
	SnapshotNewParamsBodyObjectCookiesPriorityMedium SnapshotNewParamsBodyObjectCookiesPriority = "Medium"
	SnapshotNewParamsBodyObjectCookiesPriorityHigh   SnapshotNewParamsBodyObjectCookiesPriority = "High"
)

func (r SnapshotNewParamsBodyObjectCookiesPriority) IsKnown() bool {
	switch r {
	case SnapshotNewParamsBodyObjectCookiesPriorityLow, SnapshotNewParamsBodyObjectCookiesPriorityMedium, SnapshotNewParamsBodyObjectCookiesPriorityHigh:
		return true
	}
	return false
}

type SnapshotNewParamsBodyObjectCookiesSameSite string

const (
	SnapshotNewParamsBodyObjectCookiesSameSiteStrict SnapshotNewParamsBodyObjectCookiesSameSite = "Strict"
	SnapshotNewParamsBodyObjectCookiesSameSiteLax    SnapshotNewParamsBodyObjectCookiesSameSite = "Lax"
	SnapshotNewParamsBodyObjectCookiesSameSiteNone   SnapshotNewParamsBodyObjectCookiesSameSite = "None"
)

func (r SnapshotNewParamsBodyObjectCookiesSameSite) IsKnown() bool {
	switch r {
	case SnapshotNewParamsBodyObjectCookiesSameSiteStrict, SnapshotNewParamsBodyObjectCookiesSameSiteLax, SnapshotNewParamsBodyObjectCookiesSameSiteNone:
		return true
	}
	return false
}

type SnapshotNewParamsBodyObjectCookiesSourceScheme string

const (
	SnapshotNewParamsBodyObjectCookiesSourceSchemeUnset     SnapshotNewParamsBodyObjectCookiesSourceScheme = "Unset"
	SnapshotNewParamsBodyObjectCookiesSourceSchemeNonSecure SnapshotNewParamsBodyObjectCookiesSourceScheme = "NonSecure"
	SnapshotNewParamsBodyObjectCookiesSourceSchemeSecure    SnapshotNewParamsBodyObjectCookiesSourceScheme = "Secure"
)

func (r SnapshotNewParamsBodyObjectCookiesSourceScheme) IsKnown() bool {
	switch r {
	case SnapshotNewParamsBodyObjectCookiesSourceSchemeUnset, SnapshotNewParamsBodyObjectCookiesSourceSchemeNonSecure, SnapshotNewParamsBodyObjectCookiesSourceSchemeSecure:
		return true
	}
	return false
}

type SnapshotNewParamsBodyObjectCustomAI struct {
	// AI model to use for the request. Must be formed as `<provider>/<model_name>`,
	// e.g. `workers-ai/@cf/meta/llama-3.3-70b-instruct-fp8-fast`.
	Model param.Field[string] `json:"model" api:"required"`
	// Authorization token for the AI model: `Bearer <token>`. Not needed for
	// workers-ai models.
	Authorization param.Field[string] `json:"authorization"`
}

func (r SnapshotNewParamsBodyObjectCustomAI) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type SnapshotNewParamsBodyObjectElement struct {
	Selector param.Field[string] `json:"selector" api:"required"`
}

func (r SnapshotNewParamsBodyObjectElement) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type SnapshotNewParamsBodyObjectFormat string

const (
	SnapshotNewParamsBodyObjectFormatContent           SnapshotNewParamsBodyObjectFormat = "content"
	SnapshotNewParamsBodyObjectFormatScreenshot        SnapshotNewParamsBodyObjectFormat = "screenshot"
	SnapshotNewParamsBodyObjectFormatMarkdown          SnapshotNewParamsBodyObjectFormat = "markdown"
	SnapshotNewParamsBodyObjectFormatAccessibilityTree SnapshotNewParamsBodyObjectFormat = "accessibilityTree"
	SnapshotNewParamsBodyObjectFormatPDF               SnapshotNewParamsBodyObjectFormat = "pdf"
	SnapshotNewParamsBodyObjectFormatLinks             SnapshotNewParamsBodyObjectFormat = "links"
	SnapshotNewParamsBodyObjectFormatScrape            SnapshotNewParamsBodyObjectFormat = "scrape"
	SnapshotNewParamsBodyObjectFormatJson              SnapshotNewParamsBodyObjectFormat = "json"
)

func (r SnapshotNewParamsBodyObjectFormat) IsKnown() bool {
	switch r {
	case SnapshotNewParamsBodyObjectFormatContent, SnapshotNewParamsBodyObjectFormatScreenshot, SnapshotNewParamsBodyObjectFormatMarkdown, SnapshotNewParamsBodyObjectFormatAccessibilityTree, SnapshotNewParamsBodyObjectFormatPDF, SnapshotNewParamsBodyObjectFormatLinks, SnapshotNewParamsBodyObjectFormatScrape, SnapshotNewParamsBodyObjectFormatJson:
		return true
	}
	return false
}

// Check [options](https://pptr.dev/api/puppeteer.gotooptions).
type SnapshotNewParamsBodyObjectGotoOptions struct {
	Referer        param.Field[string]                                               `json:"referer"`
	ReferrerPolicy param.Field[string]                                               `json:"referrerPolicy"`
	Timeout        param.Field[float64]                                              `json:"timeout"`
	WaitUntil      param.Field[SnapshotNewParamsBodyObjectGotoOptionsWaitUntilUnion] `json:"waitUntil"`
}

func (r SnapshotNewParamsBodyObjectGotoOptions) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Satisfied by
// [browser_rendering.SnapshotNewParamsBodyObjectGotoOptionsWaitUntilString],
// [browser_rendering.SnapshotNewParamsBodyObjectGotoOptionsWaitUntilArray].
type SnapshotNewParamsBodyObjectGotoOptionsWaitUntilUnion interface {
	implementsSnapshotNewParamsBodyObjectGotoOptionsWaitUntilUnion()
}

type SnapshotNewParamsBodyObjectGotoOptionsWaitUntilString string

const (
	SnapshotNewParamsBodyObjectGotoOptionsWaitUntilStringLoad             SnapshotNewParamsBodyObjectGotoOptionsWaitUntilString = "load"
	SnapshotNewParamsBodyObjectGotoOptionsWaitUntilStringDomcontentloaded SnapshotNewParamsBodyObjectGotoOptionsWaitUntilString = "domcontentloaded"
	SnapshotNewParamsBodyObjectGotoOptionsWaitUntilStringNetworkidle0     SnapshotNewParamsBodyObjectGotoOptionsWaitUntilString = "networkidle0"
	SnapshotNewParamsBodyObjectGotoOptionsWaitUntilStringNetworkidle2     SnapshotNewParamsBodyObjectGotoOptionsWaitUntilString = "networkidle2"
)

func (r SnapshotNewParamsBodyObjectGotoOptionsWaitUntilString) IsKnown() bool {
	switch r {
	case SnapshotNewParamsBodyObjectGotoOptionsWaitUntilStringLoad, SnapshotNewParamsBodyObjectGotoOptionsWaitUntilStringDomcontentloaded, SnapshotNewParamsBodyObjectGotoOptionsWaitUntilStringNetworkidle0, SnapshotNewParamsBodyObjectGotoOptionsWaitUntilStringNetworkidle2:
		return true
	}
	return false
}

func (r SnapshotNewParamsBodyObjectGotoOptionsWaitUntilString) implementsSnapshotNewParamsBodyObjectGotoOptionsWaitUntilUnion() {
}

type SnapshotNewParamsBodyObjectGotoOptionsWaitUntilArray []SnapshotNewParamsBodyObjectGotoOptionsWaitUntilArrayItem

func (r SnapshotNewParamsBodyObjectGotoOptionsWaitUntilArray) implementsSnapshotNewParamsBodyObjectGotoOptionsWaitUntilUnion() {
}

type SnapshotNewParamsBodyObjectGotoOptionsWaitUntilArrayItem string

const (
	SnapshotNewParamsBodyObjectGotoOptionsWaitUntilArrayItemLoad             SnapshotNewParamsBodyObjectGotoOptionsWaitUntilArrayItem = "load"
	SnapshotNewParamsBodyObjectGotoOptionsWaitUntilArrayItemDomcontentloaded SnapshotNewParamsBodyObjectGotoOptionsWaitUntilArrayItem = "domcontentloaded"
	SnapshotNewParamsBodyObjectGotoOptionsWaitUntilArrayItemNetworkidle0     SnapshotNewParamsBodyObjectGotoOptionsWaitUntilArrayItem = "networkidle0"
	SnapshotNewParamsBodyObjectGotoOptionsWaitUntilArrayItemNetworkidle2     SnapshotNewParamsBodyObjectGotoOptionsWaitUntilArrayItem = "networkidle2"
)

func (r SnapshotNewParamsBodyObjectGotoOptionsWaitUntilArrayItem) IsKnown() bool {
	switch r {
	case SnapshotNewParamsBodyObjectGotoOptionsWaitUntilArrayItemLoad, SnapshotNewParamsBodyObjectGotoOptionsWaitUntilArrayItemDomcontentloaded, SnapshotNewParamsBodyObjectGotoOptionsWaitUntilArrayItemNetworkidle0, SnapshotNewParamsBodyObjectGotoOptionsWaitUntilArrayItemNetworkidle2:
		return true
	}
	return false
}

// Check [options](https://pptr.dev/api/puppeteer.pdfoptions).
type SnapshotNewParamsBodyObjectPDFOptions struct {
	// Whether to show the header and footer.
	DisplayHeaderFooter param.Field[bool] `json:"displayHeaderFooter"`
	// HTML template for the print footer.
	FooterTemplate param.Field[string] `json:"footerTemplate"`
	// Paper format. Takes priority over width and height if set.
	Format param.Field[SnapshotNewParamsBodyObjectPDFOptionsFormat] `json:"format"`
	// HTML template for the print header.
	HeaderTemplate param.Field[string] `json:"headerTemplate"`
	// Sets the height of paper. Can be a number or string with unit.
	Height param.Field[SnapshotNewParamsBodyObjectPDFOptionsHeightUnion] `json:"height"`
	// Whether to print in landscape orientation.
	Landscape param.Field[bool] `json:"landscape"`
	// Set the PDF margins. Useful when setting header and footer.
	Margin param.Field[SnapshotNewParamsBodyObjectPDFOptionsMargin] `json:"margin"`
	// Hides default white background and allows generating pdfs with transparency.
	OmitBackground param.Field[bool] `json:"omitBackground"`
	// Generate document outline.
	Outline param.Field[bool] `json:"outline"`
	// Paper ranges to print, e.g. '1-5, 8, 11-13'.
	PageRanges param.Field[string] `json:"pageRanges"`
	// Give CSS @page size priority over other size declarations.
	PreferCSSPageSize param.Field[bool] `json:"preferCSSPageSize"`
	// Set to true to print background graphics.
	PrintBackground param.Field[bool] `json:"printBackground"`
	// Scales the rendering of the web page. Amount must be between 0.1 and 2.
	Scale param.Field[float64] `json:"scale"`
	// Generate tagged (accessible) PDF.
	Tagged param.Field[bool] `json:"tagged"`
	// Timeout in milliseconds.
	Timeout param.Field[float64] `json:"timeout"`
	// Sets the width of paper. Can be a number or string with unit.
	Width param.Field[SnapshotNewParamsBodyObjectPDFOptionsWidthUnion] `json:"width"`
}

func (r SnapshotNewParamsBodyObjectPDFOptions) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Paper format. Takes priority over width and height if set.
type SnapshotNewParamsBodyObjectPDFOptionsFormat string

const (
	SnapshotNewParamsBodyObjectPDFOptionsFormatLetter  SnapshotNewParamsBodyObjectPDFOptionsFormat = "letter"
	SnapshotNewParamsBodyObjectPDFOptionsFormatLegal   SnapshotNewParamsBodyObjectPDFOptionsFormat = "legal"
	SnapshotNewParamsBodyObjectPDFOptionsFormatTabloid SnapshotNewParamsBodyObjectPDFOptionsFormat = "tabloid"
	SnapshotNewParamsBodyObjectPDFOptionsFormatLedger  SnapshotNewParamsBodyObjectPDFOptionsFormat = "ledger"
	SnapshotNewParamsBodyObjectPDFOptionsFormatA0      SnapshotNewParamsBodyObjectPDFOptionsFormat = "a0"
	SnapshotNewParamsBodyObjectPDFOptionsFormatA1      SnapshotNewParamsBodyObjectPDFOptionsFormat = "a1"
	SnapshotNewParamsBodyObjectPDFOptionsFormatA2      SnapshotNewParamsBodyObjectPDFOptionsFormat = "a2"
	SnapshotNewParamsBodyObjectPDFOptionsFormatA3      SnapshotNewParamsBodyObjectPDFOptionsFormat = "a3"
	SnapshotNewParamsBodyObjectPDFOptionsFormatA4      SnapshotNewParamsBodyObjectPDFOptionsFormat = "a4"
	SnapshotNewParamsBodyObjectPDFOptionsFormatA5      SnapshotNewParamsBodyObjectPDFOptionsFormat = "a5"
	SnapshotNewParamsBodyObjectPDFOptionsFormatA6      SnapshotNewParamsBodyObjectPDFOptionsFormat = "a6"
)

func (r SnapshotNewParamsBodyObjectPDFOptionsFormat) IsKnown() bool {
	switch r {
	case SnapshotNewParamsBodyObjectPDFOptionsFormatLetter, SnapshotNewParamsBodyObjectPDFOptionsFormatLegal, SnapshotNewParamsBodyObjectPDFOptionsFormatTabloid, SnapshotNewParamsBodyObjectPDFOptionsFormatLedger, SnapshotNewParamsBodyObjectPDFOptionsFormatA0, SnapshotNewParamsBodyObjectPDFOptionsFormatA1, SnapshotNewParamsBodyObjectPDFOptionsFormatA2, SnapshotNewParamsBodyObjectPDFOptionsFormatA3, SnapshotNewParamsBodyObjectPDFOptionsFormatA4, SnapshotNewParamsBodyObjectPDFOptionsFormatA5, SnapshotNewParamsBodyObjectPDFOptionsFormatA6:
		return true
	}
	return false
}

// Sets the height of paper. Can be a number or string with unit.
//
// Satisfied by [shared.UnionString], [shared.UnionFloat].
type SnapshotNewParamsBodyObjectPDFOptionsHeightUnion interface {
	ImplementsSnapshotNewParamsBodyObjectPDFOptionsHeightUnion()
}

// Set the PDF margins. Useful when setting header and footer.
type SnapshotNewParamsBodyObjectPDFOptionsMargin struct {
	Bottom param.Field[SnapshotNewParamsBodyObjectPDFOptionsMarginBottomUnion] `json:"bottom"`
	Left   param.Field[SnapshotNewParamsBodyObjectPDFOptionsMarginLeftUnion]   `json:"left"`
	Right  param.Field[SnapshotNewParamsBodyObjectPDFOptionsMarginRightUnion]  `json:"right"`
	Top    param.Field[SnapshotNewParamsBodyObjectPDFOptionsMarginTopUnion]    `json:"top"`
}

func (r SnapshotNewParamsBodyObjectPDFOptionsMargin) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Satisfied by [shared.UnionString], [shared.UnionFloat].
type SnapshotNewParamsBodyObjectPDFOptionsMarginBottomUnion interface {
	ImplementsSnapshotNewParamsBodyObjectPDFOptionsMarginBottomUnion()
}

// Satisfied by [shared.UnionString], [shared.UnionFloat].
type SnapshotNewParamsBodyObjectPDFOptionsMarginLeftUnion interface {
	ImplementsSnapshotNewParamsBodyObjectPDFOptionsMarginLeftUnion()
}

// Satisfied by [shared.UnionString], [shared.UnionFloat].
type SnapshotNewParamsBodyObjectPDFOptionsMarginRightUnion interface {
	ImplementsSnapshotNewParamsBodyObjectPDFOptionsMarginRightUnion()
}

// Satisfied by [shared.UnionString], [shared.UnionFloat].
type SnapshotNewParamsBodyObjectPDFOptionsMarginTopUnion interface {
	ImplementsSnapshotNewParamsBodyObjectPDFOptionsMarginTopUnion()
}

// Sets the width of paper. Can be a number or string with unit.
//
// Satisfied by [shared.UnionString], [shared.UnionFloat].
type SnapshotNewParamsBodyObjectPDFOptionsWidthUnion interface {
	ImplementsSnapshotNewParamsBodyObjectPDFOptionsWidthUnion()
}

type SnapshotNewParamsBodyObjectRejectResourceType string

const (
	SnapshotNewParamsBodyObjectRejectResourceTypeDocument           SnapshotNewParamsBodyObjectRejectResourceType = "document"
	SnapshotNewParamsBodyObjectRejectResourceTypeStylesheet         SnapshotNewParamsBodyObjectRejectResourceType = "stylesheet"
	SnapshotNewParamsBodyObjectRejectResourceTypeImage              SnapshotNewParamsBodyObjectRejectResourceType = "image"
	SnapshotNewParamsBodyObjectRejectResourceTypeMedia              SnapshotNewParamsBodyObjectRejectResourceType = "media"
	SnapshotNewParamsBodyObjectRejectResourceTypeFont               SnapshotNewParamsBodyObjectRejectResourceType = "font"
	SnapshotNewParamsBodyObjectRejectResourceTypeScript             SnapshotNewParamsBodyObjectRejectResourceType = "script"
	SnapshotNewParamsBodyObjectRejectResourceTypeTexttrack          SnapshotNewParamsBodyObjectRejectResourceType = "texttrack"
	SnapshotNewParamsBodyObjectRejectResourceTypeXHR                SnapshotNewParamsBodyObjectRejectResourceType = "xhr"
	SnapshotNewParamsBodyObjectRejectResourceTypeFetch              SnapshotNewParamsBodyObjectRejectResourceType = "fetch"
	SnapshotNewParamsBodyObjectRejectResourceTypePrefetch           SnapshotNewParamsBodyObjectRejectResourceType = "prefetch"
	SnapshotNewParamsBodyObjectRejectResourceTypeEventsource        SnapshotNewParamsBodyObjectRejectResourceType = "eventsource"
	SnapshotNewParamsBodyObjectRejectResourceTypeWebsocket          SnapshotNewParamsBodyObjectRejectResourceType = "websocket"
	SnapshotNewParamsBodyObjectRejectResourceTypeManifest           SnapshotNewParamsBodyObjectRejectResourceType = "manifest"
	SnapshotNewParamsBodyObjectRejectResourceTypeSignedexchange     SnapshotNewParamsBodyObjectRejectResourceType = "signedexchange"
	SnapshotNewParamsBodyObjectRejectResourceTypePing               SnapshotNewParamsBodyObjectRejectResourceType = "ping"
	SnapshotNewParamsBodyObjectRejectResourceTypeCspviolationreport SnapshotNewParamsBodyObjectRejectResourceType = "cspviolationreport"
	SnapshotNewParamsBodyObjectRejectResourceTypePreflight          SnapshotNewParamsBodyObjectRejectResourceType = "preflight"
	SnapshotNewParamsBodyObjectRejectResourceTypeOther              SnapshotNewParamsBodyObjectRejectResourceType = "other"
)

func (r SnapshotNewParamsBodyObjectRejectResourceType) IsKnown() bool {
	switch r {
	case SnapshotNewParamsBodyObjectRejectResourceTypeDocument, SnapshotNewParamsBodyObjectRejectResourceTypeStylesheet, SnapshotNewParamsBodyObjectRejectResourceTypeImage, SnapshotNewParamsBodyObjectRejectResourceTypeMedia, SnapshotNewParamsBodyObjectRejectResourceTypeFont, SnapshotNewParamsBodyObjectRejectResourceTypeScript, SnapshotNewParamsBodyObjectRejectResourceTypeTexttrack, SnapshotNewParamsBodyObjectRejectResourceTypeXHR, SnapshotNewParamsBodyObjectRejectResourceTypeFetch, SnapshotNewParamsBodyObjectRejectResourceTypePrefetch, SnapshotNewParamsBodyObjectRejectResourceTypeEventsource, SnapshotNewParamsBodyObjectRejectResourceTypeWebsocket, SnapshotNewParamsBodyObjectRejectResourceTypeManifest, SnapshotNewParamsBodyObjectRejectResourceTypeSignedexchange, SnapshotNewParamsBodyObjectRejectResourceTypePing, SnapshotNewParamsBodyObjectRejectResourceTypeCspviolationreport, SnapshotNewParamsBodyObjectRejectResourceTypePreflight, SnapshotNewParamsBodyObjectRejectResourceTypeOther:
		return true
	}
	return false
}

type SnapshotNewParamsBodyObjectResponseFormat struct {
	Type param.Field[string] `json:"type" api:"required"`
	// Schema for the response format. More information here:
	// https://developers.cloudflare.com/workers-ai/json-mode/
	JsonSchema param.Field[map[string]interface{}] `json:"json_schema"`
}

func (r SnapshotNewParamsBodyObjectResponseFormat) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type SnapshotNewParamsBodyObjectScreenshotOptions struct {
	CaptureBeyondViewport param.Field[bool]                                             `json:"captureBeyondViewport"`
	Clip                  param.Field[SnapshotNewParamsBodyObjectScreenshotOptionsClip] `json:"clip"`
	FromSurface           param.Field[bool]                                             `json:"fromSurface"`
	FullPage              param.Field[bool]                                             `json:"fullPage"`
	OmitBackground        param.Field[bool]                                             `json:"omitBackground"`
	OptimizeForSpeed      param.Field[bool]                                             `json:"optimizeForSpeed"`
	Quality               param.Field[float64]                                          `json:"quality"`
	Type                  param.Field[SnapshotNewParamsBodyObjectScreenshotOptionsType] `json:"type"`
}

func (r SnapshotNewParamsBodyObjectScreenshotOptions) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type SnapshotNewParamsBodyObjectScreenshotOptionsClip struct {
	Height param.Field[float64] `json:"height" api:"required"`
	Width  param.Field[float64] `json:"width" api:"required"`
	X      param.Field[float64] `json:"x" api:"required"`
	Y      param.Field[float64] `json:"y" api:"required"`
	Scale  param.Field[float64] `json:"scale"`
}

func (r SnapshotNewParamsBodyObjectScreenshotOptionsClip) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type SnapshotNewParamsBodyObjectScreenshotOptionsType string

const (
	SnapshotNewParamsBodyObjectScreenshotOptionsTypePNG  SnapshotNewParamsBodyObjectScreenshotOptionsType = "png"
	SnapshotNewParamsBodyObjectScreenshotOptionsTypeJPEG SnapshotNewParamsBodyObjectScreenshotOptionsType = "jpeg"
	SnapshotNewParamsBodyObjectScreenshotOptionsTypeWebP SnapshotNewParamsBodyObjectScreenshotOptionsType = "webp"
)

func (r SnapshotNewParamsBodyObjectScreenshotOptionsType) IsKnown() bool {
	switch r {
	case SnapshotNewParamsBodyObjectScreenshotOptionsTypePNG, SnapshotNewParamsBodyObjectScreenshotOptionsTypeJPEG, SnapshotNewParamsBodyObjectScreenshotOptionsTypeWebP:
		return true
	}
	return false
}

// Check [options](https://pptr.dev/api/puppeteer.page.setviewport).
type SnapshotNewParamsBodyObjectViewport struct {
	Height            param.Field[float64] `json:"height" api:"required"`
	Width             param.Field[float64] `json:"width" api:"required"`
	DeviceScaleFactor param.Field[float64] `json:"deviceScaleFactor"`
	HasTouch          param.Field[bool]    `json:"hasTouch"`
	IsLandscape       param.Field[bool]    `json:"isLandscape"`
	IsMobile          param.Field[bool]    `json:"isMobile"`
}

func (r SnapshotNewParamsBodyObjectViewport) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Wait for the selector to appear in page. Check
// [options](https://pptr.dev/api/puppeteer.page.waitforselector).
type SnapshotNewParamsBodyObjectWaitForSelector struct {
	Selector param.Field[string]                                            `json:"selector" api:"required"`
	Hidden   param.Field[SnapshotNewParamsBodyObjectWaitForSelectorHidden]  `json:"hidden"`
	Timeout  param.Field[float64]                                           `json:"timeout"`
	Visible  param.Field[SnapshotNewParamsBodyObjectWaitForSelectorVisible] `json:"visible"`
}

func (r SnapshotNewParamsBodyObjectWaitForSelector) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type SnapshotNewParamsBodyObjectWaitForSelectorHidden bool

const (
	SnapshotNewParamsBodyObjectWaitForSelectorHiddenTrue SnapshotNewParamsBodyObjectWaitForSelectorHidden = true
)

func (r SnapshotNewParamsBodyObjectWaitForSelectorHidden) IsKnown() bool {
	switch r {
	case SnapshotNewParamsBodyObjectWaitForSelectorHiddenTrue:
		return true
	}
	return false
}

type SnapshotNewParamsBodyObjectWaitForSelectorVisible bool

const (
	SnapshotNewParamsBodyObjectWaitForSelectorVisibleTrue SnapshotNewParamsBodyObjectWaitForSelectorVisible = true
)

func (r SnapshotNewParamsBodyObjectWaitForSelectorVisible) IsKnown() bool {
	switch r {
	case SnapshotNewParamsBodyObjectWaitForSelectorVisibleTrue:
		return true
	}
	return false
}

// Rendering backend. Set to `kitesurf` to use Kitesurf (beta).
type SnapshotNewParamsBrowser string

const (
	SnapshotNewParamsBrowserKitesurf SnapshotNewParamsBrowser = "kitesurf"
)

func (r SnapshotNewParamsBrowser) IsKnown() bool {
	switch r {
	case SnapshotNewParamsBrowserKitesurf:
		return true
	}
	return false
}

type SnapshotNewResponseEnvelope struct {
	Meta SnapshotNewResponseEnvelopeMeta `json:"meta" api:"required"`
	// Response status.
	Success bool                                `json:"success" api:"required"`
	Errors  []SnapshotNewResponseEnvelopeErrors `json:"errors"`
	Result  SnapshotNewResponse                 `json:"result"`
	JSON    snapshotNewResponseEnvelopeJSON     `json:"-"`
}

// snapshotNewResponseEnvelopeJSON contains the JSON metadata for the struct
// [SnapshotNewResponseEnvelope]
type snapshotNewResponseEnvelopeJSON struct {
	Meta        apijson.Field
	Success     apijson.Field
	Errors      apijson.Field
	Result      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SnapshotNewResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r snapshotNewResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type SnapshotNewResponseEnvelopeMeta struct {
	// URL that served the response, after any redirects the browser followed.
	FinalURL string `json:"finalUrl"`
	// Origin response headers, lowercased. Repeated headers are joined with a newline.
	// Credential and transport-only headers that do not survive rendering are omitted.
	Headers map[string]string `json:"headers"`
	// HTTP redirects followed to reach `finalUrl`, oldest first. Omitted for direct
	// navigation and for client-side redirects such as meta refresh. An empty array
	// means redirects occurred but their intermediate responses could not be read.
	RedirectChain []SnapshotNewResponseEnvelopeMetaRedirectChain `json:"redirectChain"`
	// HTTP status returned by the origin.
	Status float64 `json:"status"`
	// Page title.
	Title string                              `json:"title"`
	JSON  snapshotNewResponseEnvelopeMetaJSON `json:"-"`
}

// snapshotNewResponseEnvelopeMetaJSON contains the JSON metadata for the struct
// [SnapshotNewResponseEnvelopeMeta]
type snapshotNewResponseEnvelopeMetaJSON struct {
	FinalURL      apijson.Field
	Headers       apijson.Field
	RedirectChain apijson.Field
	Status        apijson.Field
	Title         apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *SnapshotNewResponseEnvelopeMeta) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r snapshotNewResponseEnvelopeMetaJSON) RawJSON() string {
	return r.raw
}

type SnapshotNewResponseEnvelopeMetaRedirectChain struct {
	// Redirect response headers, including `location`.
	Headers map[string]string `json:"headers" api:"required"`
	// HTTP status of the redirect.
	Status float64 `json:"status" api:"required"`
	// URL that returned the redirect.
	URL  string                                           `json:"url" api:"required"`
	JSON snapshotNewResponseEnvelopeMetaRedirectChainJSON `json:"-"`
}

// snapshotNewResponseEnvelopeMetaRedirectChainJSON contains the JSON metadata for
// the struct [SnapshotNewResponseEnvelopeMetaRedirectChain]
type snapshotNewResponseEnvelopeMetaRedirectChainJSON struct {
	Headers     apijson.Field
	Status      apijson.Field
	URL         apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SnapshotNewResponseEnvelopeMetaRedirectChain) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r snapshotNewResponseEnvelopeMetaRedirectChainJSON) RawJSON() string {
	return r.raw
}

type SnapshotNewResponseEnvelopeErrors struct {
	// Error code.
	Code float64 `json:"code" api:"required"`
	// Error message.
	Message string                                `json:"message" api:"required"`
	JSON    snapshotNewResponseEnvelopeErrorsJSON `json:"-"`
}

// snapshotNewResponseEnvelopeErrorsJSON contains the JSON metadata for the struct
// [SnapshotNewResponseEnvelopeErrors]
type snapshotNewResponseEnvelopeErrorsJSON struct {
	Code        apijson.Field
	Message     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SnapshotNewResponseEnvelopeErrors) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r snapshotNewResponseEnvelopeErrorsJSON) RawJSON() string {
	return r.raw
}
