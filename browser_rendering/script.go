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

// ScriptService contains methods and other services that help with interacting
// with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewScriptService] method instead.
type ScriptService struct {
	Options []option.RequestOption
}

// NewScriptService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewScriptService(opts ...option.RequestOption) (r *ScriptService) {
	r = &ScriptService{}
	r.Options = opts
	return
}

// Acquires a browser session and runs the provided code in it. The session stays
// open for reuse; close it with `DELETE /devtools/browser/:sessionId` or
// `browser.close()`, otherwise it ends at the idle timeout.
func (r *ScriptService) New(ctx context.Context, params ScriptNewParams, opts ...option.RequestOption) (res *ScriptNewResponseUnion, err error) {
	var env ScriptNewResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/browser-rendering/script", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Runs the provided code in an existing browser session. The session stays open;
// close it with `DELETE /devtools/browser/:sessionId` or `browser.close()`,
// otherwise it ends at the idle timeout.
func (r *ScriptService) Execute(ctx context.Context, sessionID string, params ScriptExecuteParams, opts ...option.RequestOption) (res *ScriptExecuteResponseUnion, err error) {
	var env ScriptExecuteResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if sessionID == "" {
		err = errors.New("missing required session_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/browser-rendering/script/%s", params.AccountID, sessionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// The script's return value, or null when it returned nothing. Arrays nested
// inside arrays are also returned, but this schema does not describe them.
//
// Union satisfied by [shared.UnionString], [shared.UnionFloat],
// [shared.UnionBool], [ScriptNewResponseMap] or [ScriptNewResponseArray].
type ScriptNewResponseUnion interface {
	ImplementsScriptNewResponseUnion()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*ScriptNewResponseUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(shared.UnionString("")),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.Number,
			Type:       reflect.TypeOf(shared.UnionFloat(0)),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.True,
			Type:       reflect.TypeOf(shared.UnionBool(false)),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.False,
			Type:       reflect.TypeOf(shared.UnionBool(false)),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ScriptNewResponseMap{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ScriptNewResponseArray{}),
		},
	)
}

type ScriptNewResponseMap map[string]interface{}

func (r ScriptNewResponseMap) ImplementsScriptNewResponseUnion() {}

type ScriptNewResponseArray []ScriptNewResponseArrayUnionItem

func (r ScriptNewResponseArray) ImplementsScriptNewResponseUnion() {}

// Union satisfied by [shared.UnionString], [shared.UnionFloat], [shared.UnionBool]
// or [ScriptNewResponseArrayMap].
type ScriptNewResponseArrayUnionItem interface {
	ImplementsScriptNewResponseArrayUnionItem()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*ScriptNewResponseArrayUnionItem)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(shared.UnionString("")),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.Number,
			Type:       reflect.TypeOf(shared.UnionFloat(0)),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.True,
			Type:       reflect.TypeOf(shared.UnionBool(false)),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.False,
			Type:       reflect.TypeOf(shared.UnionBool(false)),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ScriptNewResponseArrayMap{}),
		},
	)
}

type ScriptNewResponseArrayMap map[string]interface{}

func (r ScriptNewResponseArrayMap) ImplementsScriptNewResponseArrayUnionItem() {}

// The script's return value, or null when it returned nothing. Arrays nested
// inside arrays are also returned, but this schema does not describe them.
//
// Union satisfied by [shared.UnionString], [shared.UnionFloat],
// [shared.UnionBool], [ScriptExecuteResponseMap] or [ScriptExecuteResponseArray].
type ScriptExecuteResponseUnion interface {
	ImplementsScriptExecuteResponseUnion()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*ScriptExecuteResponseUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(shared.UnionString("")),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.Number,
			Type:       reflect.TypeOf(shared.UnionFloat(0)),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.True,
			Type:       reflect.TypeOf(shared.UnionBool(false)),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.False,
			Type:       reflect.TypeOf(shared.UnionBool(false)),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ScriptExecuteResponseMap{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ScriptExecuteResponseArray{}),
		},
	)
}

type ScriptExecuteResponseMap map[string]interface{}

func (r ScriptExecuteResponseMap) ImplementsScriptExecuteResponseUnion() {}

type ScriptExecuteResponseArray []ScriptExecuteResponseArrayUnionItem

func (r ScriptExecuteResponseArray) ImplementsScriptExecuteResponseUnion() {}

// Union satisfied by [shared.UnionString], [shared.UnionFloat], [shared.UnionBool]
// or [ScriptExecuteResponseArrayMap].
type ScriptExecuteResponseArrayUnionItem interface {
	ImplementsScriptExecuteResponseArrayUnionItem()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*ScriptExecuteResponseArrayUnionItem)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(shared.UnionString("")),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.Number,
			Type:       reflect.TypeOf(shared.UnionFloat(0)),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.True,
			Type:       reflect.TypeOf(shared.UnionBool(false)),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.False,
			Type:       reflect.TypeOf(shared.UnionBool(false)),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ScriptExecuteResponseArrayMap{}),
		},
	)
}

type ScriptExecuteResponseArrayMap map[string]interface{}

func (r ScriptExecuteResponseArrayMap) ImplementsScriptExecuteResponseArrayUnionItem() {}

type ScriptNewParams struct {
	// Account ID.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Function body executed against the selected library's runner.
	Code param.Field[string] `json:"code" api:"required"`
	// Rendering backend for this script. Set to `kitesurf` to run it on Kitesurf
	// (beta), which supports CDP only and rejects `keep_alive`, `lab` and `recording`.
	Browser param.Field[ScriptNewParamsBrowser] `query:"browser"`
	// Keep-alive time in milliseconds
	KeepAlive param.Field[float64] `query:"keep_alive"`
	// Use experimental browser.
	Lab param.Field[bool] `query:"lab"`
	// Record the browser session. Retrieve it with `GET /recording/:session_id`.
	Recording param.Field[bool] `query:"recording"`
	// Library the script runs with. Defaults to raw CDP when omitted.
	Library param.Field[ScriptNewParamsLibrary] `json:"library"`
	// Maximum script run time in milliseconds.
	Timeout param.Field[int64] `json:"timeout"`
}

func (r ScriptNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// URLQuery serializes [ScriptNewParams]'s query parameters as `url.Values`.
func (r ScriptNewParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

// Rendering backend for this script. Set to `kitesurf` to run it on Kitesurf
// (beta), which supports CDP only and rejects `keep_alive`, `lab` and `recording`.
type ScriptNewParamsBrowser string

const (
	ScriptNewParamsBrowserKitesurf ScriptNewParamsBrowser = "kitesurf"
)

func (r ScriptNewParamsBrowser) IsKnown() bool {
	switch r {
	case ScriptNewParamsBrowserKitesurf:
		return true
	}
	return false
}

// Library the script runs with. Defaults to raw CDP when omitted.
type ScriptNewParamsLibrary string

const (
	ScriptNewParamsLibraryPlaywright ScriptNewParamsLibrary = "playwright"
	ScriptNewParamsLibraryPuppeteer  ScriptNewParamsLibrary = "puppeteer"
)

func (r ScriptNewParamsLibrary) IsKnown() bool {
	switch r {
	case ScriptNewParamsLibraryPlaywright, ScriptNewParamsLibraryPuppeteer:
		return true
	}
	return false
}

type ScriptNewResponseEnvelope struct {
	// The script's return value, or null when it returned nothing. Arrays nested
	// inside arrays are also returned, but this schema does not describe them.
	Result  ScriptNewResponseUnion           `json:"result" api:"required"`
	Success ScriptNewResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    scriptNewResponseEnvelopeJSON    `json:"-"`
}

// scriptNewResponseEnvelopeJSON contains the JSON metadata for the struct
// [ScriptNewResponseEnvelope]
type scriptNewResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ScriptNewResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scriptNewResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type ScriptNewResponseEnvelopeSuccess bool

const (
	ScriptNewResponseEnvelopeSuccessTrue ScriptNewResponseEnvelopeSuccess = true
)

func (r ScriptNewResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case ScriptNewResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type ScriptExecuteParams struct {
	// Account ID.
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Function body executed against the selected library's runner.
	Code param.Field[string] `json:"code" api:"required"`
	// Library the script runs with. Defaults to raw CDP when omitted.
	Library param.Field[ScriptExecuteParamsLibrary] `json:"library"`
	// Page target the script attaches to. Defaults to the session's first page.
	TargetID param.Field[string] `json:"targetId"`
	// Maximum script run time in milliseconds.
	Timeout param.Field[int64] `json:"timeout"`
}

func (r ScriptExecuteParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Library the script runs with. Defaults to raw CDP when omitted.
type ScriptExecuteParamsLibrary string

const (
	ScriptExecuteParamsLibraryPlaywright ScriptExecuteParamsLibrary = "playwright"
	ScriptExecuteParamsLibraryPuppeteer  ScriptExecuteParamsLibrary = "puppeteer"
)

func (r ScriptExecuteParamsLibrary) IsKnown() bool {
	switch r {
	case ScriptExecuteParamsLibraryPlaywright, ScriptExecuteParamsLibraryPuppeteer:
		return true
	}
	return false
}

type ScriptExecuteResponseEnvelope struct {
	// The script's return value, or null when it returned nothing. Arrays nested
	// inside arrays are also returned, but this schema does not describe them.
	Result  ScriptExecuteResponseUnion           `json:"result" api:"required"`
	Success ScriptExecuteResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    scriptExecuteResponseEnvelopeJSON    `json:"-"`
}

// scriptExecuteResponseEnvelopeJSON contains the JSON metadata for the struct
// [ScriptExecuteResponseEnvelope]
type scriptExecuteResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ScriptExecuteResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r scriptExecuteResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type ScriptExecuteResponseEnvelopeSuccess bool

const (
	ScriptExecuteResponseEnvelopeSuccessTrue ScriptExecuteResponseEnvelopeSuccess = true
)

func (r ScriptExecuteResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case ScriptExecuteResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
