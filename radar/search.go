// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package radar

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"slices"

	"github.com/cloudflare/cloudflare-go/v7/internal/apijson"
	"github.com/cloudflare/cloudflare-go/v7/internal/apiquery"
	"github.com/cloudflare/cloudflare-go/v7/internal/param"
	"github.com/cloudflare/cloudflare-go/v7/internal/requestconfig"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/tidwall/gjson"
)

// SearchService contains methods and other services that help with interacting
// with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSearchService] method instead.
type SearchService struct {
	Options []option.RequestOption
}

// NewSearchService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewSearchService(opts ...option.RequestOption) (r *SearchService) {
	r = &SearchService{}
	r.Options = opts
	return
}

// Searches for locations, autonomous systems, reports, bots, bot operators,
// certificate logs, certificate authorities, industries and verticals. Location
// names can be localized by sending an `Accept-Language` HTTP header with a BCP 47
// language tag (e.g., `Accept-Language: pt-PT`). The full quality-value chain is
// supported (e.g., `pt-PT,pt;q=0.9,en;q=0.8`). ASN, ADM1 and ADM2 results include
// an `entity` with details about the matched entity.
func (r *SearchService) Global(ctx context.Context, query SearchGlobalParams, opts ...option.RequestOption) (res *SearchGlobalResponse, err error) {
	var env SearchGlobalResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	path := "radar/search/global"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type SearchGlobalResponse struct {
	Search []SearchGlobalResponseSearch `json:"search" api:"required"`
	JSON   searchGlobalResponseJSON     `json:"-"`
}

// searchGlobalResponseJSON contains the JSON metadata for the struct
// [SearchGlobalResponse]
type searchGlobalResponseJSON struct {
	Search      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SearchGlobalResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r searchGlobalResponseJSON) RawJSON() string {
	return r.raw
}

type SearchGlobalResponseSearch struct {
	Code string `json:"code" api:"required"`
	Name string `json:"name" api:"required"`
	Type string `json:"type" api:"required"`
	// Matched entity: an AS for `asn` results, a geolocation for `adm1` and `adm2`.
	// Null for other types.
	Entity SearchGlobalResponseSearchEntity `json:"entity"`
	JSON   searchGlobalResponseSearchJSON   `json:"-"`
}

// searchGlobalResponseSearchJSON contains the JSON metadata for the struct
// [SearchGlobalResponseSearch]
type searchGlobalResponseSearchJSON struct {
	Code        apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	Entity      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SearchGlobalResponseSearch) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r searchGlobalResponseSearchJSON) RawJSON() string {
	return r.raw
}

// Matched entity: an AS for `asn` results, a geolocation for `adm1` and `adm2`.
// Null for other types.
type SearchGlobalResponseSearchEntity struct {
	// AS name.
	Name string `json:"name" api:"required,nullable"`
	// Alternative name of the AS.
	Aka string `json:"aka" api:"nullable"`
	// AS number.
	ASN int64 `json:"asn"`
	// Inferred network type of the AS: `ACCESS_ISP` (networks connecting end users,
	// plus transit), `HOSTING_CLOUD_CONTENT` (hosting providers, clouds and CDNs) or
	// `ORGANIZATION` (enterprises, universities, governments, banks and IXP route
	// servers). `null` when the AS is not classified.
	Category SearchGlobalResponseSearchEntityCategory `json:"category" api:"nullable"`
	// Alpha-2 code of the country or territory where the AS is registered.
	Country string `json:"country" api:"nullable"`
	// GeoNames ID of the geolocation.
	GeoID string `json:"geoId"`
	// This field can have the runtime type of
	// [SearchGlobalResponseSearchEntityObjectParent].
	Parent interface{}                          `json:"parent"`
	JSON   searchGlobalResponseSearchEntityJSON `json:"-"`
	union  SearchGlobalResponseSearchEntityUnion
}

// searchGlobalResponseSearchEntityJSON contains the JSON metadata for the struct
// [SearchGlobalResponseSearchEntity]
type searchGlobalResponseSearchEntityJSON struct {
	Name        apijson.Field
	Aka         apijson.Field
	ASN         apijson.Field
	Category    apijson.Field
	Country     apijson.Field
	GeoID       apijson.Field
	Parent      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r searchGlobalResponseSearchEntityJSON) RawJSON() string {
	return r.raw
}

func (r *SearchGlobalResponseSearchEntity) UnmarshalJSON(data []byte) (err error) {
	*r = SearchGlobalResponseSearchEntity{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [SearchGlobalResponseSearchEntityUnion] interface which you
// can cast to the specific types for more type safety.
//
// Possible runtime types of the union are
// [SearchGlobalResponseSearchEntityObject],
// [SearchGlobalResponseSearchEntityObject].
func (r SearchGlobalResponseSearchEntity) AsUnion() SearchGlobalResponseSearchEntityUnion {
	return r.union
}

// Matched entity: an AS for `asn` results, a geolocation for `adm1` and `adm2`.
// Null for other types.
//
// Union satisfied by [SearchGlobalResponseSearchEntityObject] or
// [SearchGlobalResponseSearchEntityObject].
type SearchGlobalResponseSearchEntityUnion interface {
	implementsSearchGlobalResponseSearchEntity()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*SearchGlobalResponseSearchEntityUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(SearchGlobalResponseSearchEntityObject{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(SearchGlobalResponseSearchEntityObject{}),
		},
	)
}

type SearchGlobalResponseSearchEntityObject struct {
	// Alternative name of the AS.
	Aka string `json:"aka" api:"required,nullable"`
	// AS number.
	ASN int64 `json:"asn" api:"required"`
	// Inferred network type of the AS: `ACCESS_ISP` (networks connecting end users,
	// plus transit), `HOSTING_CLOUD_CONTENT` (hosting providers, clouds and CDNs) or
	// `ORGANIZATION` (enterprises, universities, governments, banks and IXP route
	// servers). `null` when the AS is not classified.
	Category SearchGlobalResponseSearchEntityObjectCategory `json:"category" api:"required,nullable"`
	// Alpha-2 code of the country or territory where the AS is registered.
	Country string `json:"country" api:"required,nullable"`
	// AS name.
	Name string                                     `json:"name" api:"required,nullable"`
	JSON searchGlobalResponseSearchEntityObjectJSON `json:"-"`
}

// searchGlobalResponseSearchEntityObjectJSON contains the JSON metadata for the
// struct [SearchGlobalResponseSearchEntityObject]
type searchGlobalResponseSearchEntityObjectJSON struct {
	Aka         apijson.Field
	ASN         apijson.Field
	Category    apijson.Field
	Country     apijson.Field
	Name        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SearchGlobalResponseSearchEntityObject) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r searchGlobalResponseSearchEntityObjectJSON) RawJSON() string {
	return r.raw
}

func (r SearchGlobalResponseSearchEntityObject) implementsSearchGlobalResponseSearchEntity() {}

// Inferred network type of the AS: `ACCESS_ISP` (networks connecting end users,
// plus transit), `HOSTING_CLOUD_CONTENT` (hosting providers, clouds and CDNs) or
// `ORGANIZATION` (enterprises, universities, governments, banks and IXP route
// servers). `null` when the AS is not classified.
type SearchGlobalResponseSearchEntityObjectCategory string

const (
	SearchGlobalResponseSearchEntityObjectCategoryAccessISP           SearchGlobalResponseSearchEntityObjectCategory = "ACCESS_ISP"
	SearchGlobalResponseSearchEntityObjectCategoryHostingCloudContent SearchGlobalResponseSearchEntityObjectCategory = "HOSTING_CLOUD_CONTENT"
	SearchGlobalResponseSearchEntityObjectCategoryOrganization        SearchGlobalResponseSearchEntityObjectCategory = "ORGANIZATION"
)

func (r SearchGlobalResponseSearchEntityObjectCategory) IsKnown() bool {
	switch r {
	case SearchGlobalResponseSearchEntityObjectCategoryAccessISP, SearchGlobalResponseSearchEntityObjectCategoryHostingCloudContent, SearchGlobalResponseSearchEntityObjectCategoryOrganization:
		return true
	}
	return false
}

// Inferred network type of the AS: `ACCESS_ISP` (networks connecting end users,
// plus transit), `HOSTING_CLOUD_CONTENT` (hosting providers, clouds and CDNs) or
// `ORGANIZATION` (enterprises, universities, governments, banks and IXP route
// servers). `null` when the AS is not classified.
type SearchGlobalResponseSearchEntityCategory string

const (
	SearchGlobalResponseSearchEntityCategoryAccessISP           SearchGlobalResponseSearchEntityCategory = "ACCESS_ISP"
	SearchGlobalResponseSearchEntityCategoryHostingCloudContent SearchGlobalResponseSearchEntityCategory = "HOSTING_CLOUD_CONTENT"
	SearchGlobalResponseSearchEntityCategoryOrganization        SearchGlobalResponseSearchEntityCategory = "ORGANIZATION"
)

func (r SearchGlobalResponseSearchEntityCategory) IsKnown() bool {
	switch r {
	case SearchGlobalResponseSearchEntityCategoryAccessISP, SearchGlobalResponseSearchEntityCategoryHostingCloudContent, SearchGlobalResponseSearchEntityCategoryOrganization:
		return true
	}
	return false
}

type SearchGlobalParams struct {
	// String used to perform the search operation.
	Query param.Field[string] `query:"query" api:"required"`
	// Search types excluded from results.
	Exclude param.Field[[]SearchGlobalParamsExclude] `query:"exclude"`
	// Format in which results will be returned.
	Format param.Field[SearchGlobalParamsFormat] `query:"format"`
	// Search types included in results.
	Include param.Field[[]SearchGlobalParamsInclude] `query:"include"`
	// Limits the number of objects returned in the response.
	Limit param.Field[int64] `query:"limit"`
	// Limits the number of objects per search category.
	LimitPerGroup param.Field[float64] `query:"limitPerGroup"`
}

// URLQuery serializes [SearchGlobalParams]'s query parameters as `url.Values`.
func (r SearchGlobalParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type SearchGlobalParamsExclude string

const (
	SearchGlobalParamsExcludeAdm1S                  SearchGlobalParamsExclude = "ADM1S"
	SearchGlobalParamsExcludeASNs                   SearchGlobalParamsExclude = "ASNS"
	SearchGlobalParamsExcludeBots                   SearchGlobalParamsExclude = "BOTS"
	SearchGlobalParamsExcludeBotOperators           SearchGlobalParamsExclude = "BOT_OPERATORS"
	SearchGlobalParamsExcludeCertificateAuthorities SearchGlobalParamsExclude = "CERTIFICATE_AUTHORITIES"
	SearchGlobalParamsExcludeCertificateLogs        SearchGlobalParamsExclude = "CERTIFICATE_LOGS"
	SearchGlobalParamsExcludeOrigins                SearchGlobalParamsExclude = "ORIGINS"
	SearchGlobalParamsExcludeOriginRegions          SearchGlobalParamsExclude = "ORIGIN_REGIONS"
	SearchGlobalParamsExcludeIndustries             SearchGlobalParamsExclude = "INDUSTRIES"
	SearchGlobalParamsExcludeLocations              SearchGlobalParamsExclude = "LOCATIONS"
	SearchGlobalParamsExcludeNotebooks              SearchGlobalParamsExclude = "NOTEBOOKS"
	SearchGlobalParamsExcludeTLDs                   SearchGlobalParamsExclude = "TLDS"
	SearchGlobalParamsExcludeVerticals              SearchGlobalParamsExclude = "VERTICALS"
)

func (r SearchGlobalParamsExclude) IsKnown() bool {
	switch r {
	case SearchGlobalParamsExcludeAdm1S, SearchGlobalParamsExcludeASNs, SearchGlobalParamsExcludeBots, SearchGlobalParamsExcludeBotOperators, SearchGlobalParamsExcludeCertificateAuthorities, SearchGlobalParamsExcludeCertificateLogs, SearchGlobalParamsExcludeOrigins, SearchGlobalParamsExcludeOriginRegions, SearchGlobalParamsExcludeIndustries, SearchGlobalParamsExcludeLocations, SearchGlobalParamsExcludeNotebooks, SearchGlobalParamsExcludeTLDs, SearchGlobalParamsExcludeVerticals:
		return true
	}
	return false
}

// Format in which results will be returned.
type SearchGlobalParamsFormat string

const (
	SearchGlobalParamsFormatJson SearchGlobalParamsFormat = "JSON"
	SearchGlobalParamsFormatCsv  SearchGlobalParamsFormat = "CSV"
)

func (r SearchGlobalParamsFormat) IsKnown() bool {
	switch r {
	case SearchGlobalParamsFormatJson, SearchGlobalParamsFormatCsv:
		return true
	}
	return false
}

type SearchGlobalParamsInclude string

const (
	SearchGlobalParamsIncludeAdm1S                  SearchGlobalParamsInclude = "ADM1S"
	SearchGlobalParamsIncludeASNs                   SearchGlobalParamsInclude = "ASNS"
	SearchGlobalParamsIncludeBots                   SearchGlobalParamsInclude = "BOTS"
	SearchGlobalParamsIncludeBotOperators           SearchGlobalParamsInclude = "BOT_OPERATORS"
	SearchGlobalParamsIncludeCertificateAuthorities SearchGlobalParamsInclude = "CERTIFICATE_AUTHORITIES"
	SearchGlobalParamsIncludeCertificateLogs        SearchGlobalParamsInclude = "CERTIFICATE_LOGS"
	SearchGlobalParamsIncludeOrigins                SearchGlobalParamsInclude = "ORIGINS"
	SearchGlobalParamsIncludeOriginRegions          SearchGlobalParamsInclude = "ORIGIN_REGIONS"
	SearchGlobalParamsIncludeIndustries             SearchGlobalParamsInclude = "INDUSTRIES"
	SearchGlobalParamsIncludeLocations              SearchGlobalParamsInclude = "LOCATIONS"
	SearchGlobalParamsIncludeNotebooks              SearchGlobalParamsInclude = "NOTEBOOKS"
	SearchGlobalParamsIncludeTLDs                   SearchGlobalParamsInclude = "TLDS"
	SearchGlobalParamsIncludeVerticals              SearchGlobalParamsInclude = "VERTICALS"
)

func (r SearchGlobalParamsInclude) IsKnown() bool {
	switch r {
	case SearchGlobalParamsIncludeAdm1S, SearchGlobalParamsIncludeASNs, SearchGlobalParamsIncludeBots, SearchGlobalParamsIncludeBotOperators, SearchGlobalParamsIncludeCertificateAuthorities, SearchGlobalParamsIncludeCertificateLogs, SearchGlobalParamsIncludeOrigins, SearchGlobalParamsIncludeOriginRegions, SearchGlobalParamsIncludeIndustries, SearchGlobalParamsIncludeLocations, SearchGlobalParamsIncludeNotebooks, SearchGlobalParamsIncludeTLDs, SearchGlobalParamsIncludeVerticals:
		return true
	}
	return false
}

type SearchGlobalResponseEnvelope struct {
	Result  SearchGlobalResponse             `json:"result" api:"required"`
	Success bool                             `json:"success" api:"required"`
	JSON    searchGlobalResponseEnvelopeJSON `json:"-"`
}

// searchGlobalResponseEnvelopeJSON contains the JSON metadata for the struct
// [SearchGlobalResponseEnvelope]
type searchGlobalResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SearchGlobalResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r searchGlobalResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}
