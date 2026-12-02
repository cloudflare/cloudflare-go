// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package analytics_engine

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

// SqlService contains methods and other services that help with interacting with
// the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSqlService] method instead.
type SqlService struct {
	Options []option.RequestOption
}

// NewSqlService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewSqlService(opts ...option.RequestOption) (r *SqlService) {
	r = &SqlService{}
	r.Options = opts
	return
}

// Executes a SQL query against Workers Analytics Engine data. Pass the SQL query
// in the request body as plain text. The response uses newline-delimited JSON
// (NDJSON) by default, or a single JSON object when the query includes a FORMAT
// JSON clause. Prefer this method for longer queries that may exceed URL length
// limits.
func (r *SqlService) Query(ctx context.Context, params SqlQueryParams, opts ...option.RequestOption) (res *SqlQueryResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/analytics_engine/sql", params.AccountID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Response structure when FORMAT JSON is specified in the query. Contains the
// query result rows, column metadata, and a row count.
type SqlQueryResponse struct {
	// Array of result rows. Each row is an object with keys corresponding to the
	// selected columns.
	Data []map[string]interface{} `json:"data" api:"required"`
	// Column metadata describing the name and type of each column in the result set.
	Meta []SqlQueryResponseMeta `json:"meta" api:"required"`
	// Total number of rows in the result set.
	Rows int64                `json:"rows" api:"required"`
	JSON sqlQueryResponseJSON `json:"-"`
}

// sqlQueryResponseJSON contains the JSON metadata for the struct
// [SqlQueryResponse]
type sqlQueryResponseJSON struct {
	Data        apijson.Field
	Meta        apijson.Field
	Rows        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SqlQueryResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r sqlQueryResponseJSON) RawJSON() string {
	return r.raw
}

type SqlQueryResponseMeta struct {
	// Column name.
	Name string `json:"name" api:"required"`
	// Column data type.
	Type string                   `json:"type" api:"required"`
	JSON sqlQueryResponseMetaJSON `json:"-"`
}

// sqlQueryResponseMetaJSON contains the JSON metadata for the struct
// [SqlQueryResponseMeta]
type sqlQueryResponseMetaJSON struct {
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SqlQueryResponseMeta) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r sqlQueryResponseMetaJSON) RawJSON() string {
	return r.raw
}

type SqlQueryParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	// Supply a SQL query to run against your Analytics Engine datasets. Use only
	// SELECT statements. The service validates the query against a restricted SQL
	// grammar before execution.
	Body string `json:"body" api:"required"`
}

func (r SqlQueryParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r.Body)
}
