// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package analytics_engine

import (
	"github.com/cloudflare/cloudflare-go/v7/option"
)

// AnalyticsEngineService contains methods and other services that help with
// interacting with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAnalyticsEngineService] method instead.
type AnalyticsEngineService struct {
	Options []option.RequestOption
	Sql     *SqlService
}

// NewAnalyticsEngineService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAnalyticsEngineService(opts ...option.RequestOption) (r *AnalyticsEngineService) {
	r = &AnalyticsEngineService{}
	r.Options = opts
	r.Sql = NewSqlService(opts...)
	return
}
