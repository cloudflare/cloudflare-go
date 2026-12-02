// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package dns_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/dns"
	"github.com/cloudflare/cloudflare-go/v7/internal/testutil"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/cloudflare/cloudflare-go/v7/shared"
)

func TestRecordNewWithOptionalParams(t *testing.T) {
	t.Skip("TODO: investigate broken test")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := cloudflare.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIToken("Sn3lZJTBX6kkg7OdcBUAxOO963GEIyGQqnFTOFYY"),
		option.WithAPIKey("144c9defac04969c7bfad8efaa8ea194"),
		option.WithAPIEmail("user@example.com"),
	)
	_, err := client.DNS.Records.New(context.TODO(), dns.RecordNewParams{
		ZoneID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
		Body: dns.ARecordParam{
			Name:           cloudflare.F("example.com"),
			TTL:            cloudflare.F(dns.TTL1),
			Type:           cloudflare.F(dns.ARecordTypeA),
			Comment:        cloudflare.F("Domain verification record"),
			Content:        cloudflare.F("198.51.100.4"),
			PrivateRouting: cloudflare.F(true),
			Proxied:        cloudflare.F(true),
			Settings: cloudflare.F(dns.ARecordSettingsParam{
				IPV4Only: cloudflare.F(true),
				IPV6Only: cloudflare.F(true),
			}),
			Tags: cloudflare.F([]dns.RecordTagsParam{"owner:dns-team"}),
		},
		IncludeShadowMetadata: cloudflare.F(true),
	})
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRecordUpdateWithOptionalParams(t *testing.T) {
	t.Skip("TODO: investigate broken test")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := cloudflare.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIToken("Sn3lZJTBX6kkg7OdcBUAxOO963GEIyGQqnFTOFYY"),
		option.WithAPIKey("144c9defac04969c7bfad8efaa8ea194"),
		option.WithAPIEmail("user@example.com"),
	)
	_, err := client.DNS.Records.Update(
		context.TODO(),
		"023e105f4ecef8ad9ca31a8372d0c353",
		dns.RecordUpdateParams{
			ZoneID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
			Body: dns.ARecordParam{
				Name:           cloudflare.F("example.com"),
				TTL:            cloudflare.F(dns.TTL1),
				Type:           cloudflare.F(dns.ARecordTypeA),
				Comment:        cloudflare.F("Domain verification record"),
				Content:        cloudflare.F("198.51.100.4"),
				PrivateRouting: cloudflare.F(true),
				Proxied:        cloudflare.F(true),
				Settings: cloudflare.F(dns.ARecordSettingsParam{
					IPV4Only: cloudflare.F(true),
					IPV6Only: cloudflare.F(true),
				}),
				Tags: cloudflare.F([]dns.RecordTagsParam{"owner:dns-team"}),
			},
			IncludeShadowMetadata: cloudflare.F(true),
		},
	)
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRecordListWithOptionalParams(t *testing.T) {
	t.Skip("mock server returns invalid data")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := cloudflare.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIToken("Sn3lZJTBX6kkg7OdcBUAxOO963GEIyGQqnFTOFYY"),
		option.WithAPIKey("144c9defac04969c7bfad8efaa8ea194"),
		option.WithAPIEmail("user@example.com"),
	)
	_, err := client.DNS.Records.List(context.TODO(), dns.RecordListParams{
		ZoneID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
		Comment: cloudflare.F(dns.RecordListParamsComment{
			Absent:     cloudflare.F("absent"),
			Contains:   cloudflare.F("ello, worl"),
			Endswith:   cloudflare.F("o, world"),
			Exact:      cloudflare.F("Hello, world"),
			Present:    cloudflare.F("present"),
			Startswith: cloudflare.F("Hello, w"),
		}),
		Content: cloudflare.F(dns.RecordListParamsContent{
			Contains:   cloudflare.F("7.0.0."),
			Endswith:   cloudflare.F(".0.1"),
			Exact:      cloudflare.F("127.0.0.1"),
			Startswith: cloudflare.F("127.0."),
		}),
		Cursor:                cloudflare.F("cursor"),
		Direction:             cloudflare.F(shared.SortDirectionAsc),
		IncludeShadowMetadata: cloudflare.F(true),
		Match:                 cloudflare.F(dns.RecordListParamsMatchAny),
		Name: cloudflare.F(dns.RecordListParamsName{
			Contains:   cloudflare.F("w.example."),
			Endswith:   cloudflare.F(".example.com"),
			Exact:      cloudflare.F("www.example.com"),
			Startswith: cloudflare.F("www.example"),
		}),
		Order:          cloudflare.F(dns.RecordListParamsOrderType),
		Page:           cloudflare.F(1.000000),
		PerPage:        cloudflare.F(5.000000),
		PrevCursor:     cloudflare.F("x"),
		Proxied:        cloudflare.F(true),
		Search:         cloudflare.F("www.cloudflare.com"),
		ShadowedByName: cloudflare.F("sub.example.com"),
		ShadowingName:  cloudflare.F("www.sub.example.com"),
		Tag: cloudflare.F(dns.RecordListParamsTag{
			Absent:     cloudflare.F("important"),
			Contains:   cloudflare.F("greeting:ello, worl"),
			Endswith:   cloudflare.F("greeting:o, world"),
			Exact:      cloudflare.F("greeting:Hello, world"),
			Present:    cloudflare.F("important"),
			Startswith: cloudflare.F("greeting:Hello, w"),
		}),
		TagMatch: cloudflare.F(dns.RecordListParamsTagMatchAny),
		Type:     cloudflare.F(dns.RecordListParamsTypeA),
	})
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRecordDelete(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := cloudflare.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIToken("Sn3lZJTBX6kkg7OdcBUAxOO963GEIyGQqnFTOFYY"),
		option.WithAPIKey("144c9defac04969c7bfad8efaa8ea194"),
		option.WithAPIEmail("user@example.com"),
	)
	_, err := client.DNS.Records.Delete(
		context.TODO(),
		"023e105f4ecef8ad9ca31a8372d0c353",
		dns.RecordDeleteParams{
			ZoneID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
		},
	)
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRecordBatchWithOptionalParams(t *testing.T) {
	t.Skip("TODO: investigate auth errors on test suite")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := cloudflare.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIToken("Sn3lZJTBX6kkg7OdcBUAxOO963GEIyGQqnFTOFYY"),
		option.WithAPIKey("144c9defac04969c7bfad8efaa8ea194"),
		option.WithAPIEmail("user@example.com"),
	)
	_, err := client.DNS.Records.Batch(context.TODO(), dns.RecordBatchParams{
		ZoneID:                cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
		IncludeShadowMetadata: cloudflare.F(true),
		Deletes: cloudflare.F([]dns.RecordBatchParamsDelete{{
			ID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
		}}),
		Patches: cloudflare.F([]dns.BatchPatchUnionParam{dns.BatchPatchARecordParam(dns.BatchPatchARecordParam{
			ARecordParam: dns.ARecordParam{
				Name:           cloudflare.F("example.com"),
				TTL:            cloudflare.F(dns.TTL1),
				Type:           cloudflare.F(dns.ARecordTypeA),
				Comment:        cloudflare.F("Domain verification record"),
				Content:        cloudflare.F("198.51.100.4"),
				PrivateRouting: cloudflare.F(true),
				Proxied:        cloudflare.F(true),
				Settings: cloudflare.F(dns.ARecordSettingsParam{
					IPV4Only: cloudflare.F(true),
					IPV6Only: cloudflare.F(true),
				}),
				Tags: cloudflare.F([]dns.RecordTagsParam{"owner:dns-team"}),
			},
			ID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
		})}),
		Posts: cloudflare.F([]dns.RecordBatchParamsPostUnion{dns.ARecordParam{
			Name:           cloudflare.F("example.com"),
			TTL:            cloudflare.F(dns.TTL1),
			Type:           cloudflare.F(dns.ARecordTypeA),
			Comment:        cloudflare.F("Domain verification record"),
			Content:        cloudflare.F("198.51.100.4"),
			PrivateRouting: cloudflare.F(true),
			Proxied:        cloudflare.F(true),
			Settings: cloudflare.F(dns.ARecordSettingsParam{
				IPV4Only: cloudflare.F(true),
				IPV6Only: cloudflare.F(true),
			}),
			Tags: cloudflare.F([]dns.RecordTagsParam{"owner:dns-team"}),
		}}),
		Puts: cloudflare.F([]dns.BatchPutUnionParam{dns.BatchPutARecordParam(dns.BatchPutARecordParam{
			ARecordParam: dns.ARecordParam{
				Name:           cloudflare.F("example.com"),
				TTL:            cloudflare.F(dns.TTL1),
				Type:           cloudflare.F(dns.ARecordTypeA),
				Comment:        cloudflare.F("Domain verification record"),
				Content:        cloudflare.F("198.51.100.4"),
				PrivateRouting: cloudflare.F(true),
				Proxied:        cloudflare.F(true),
				Settings: cloudflare.F(dns.ARecordSettingsParam{
					IPV4Only: cloudflare.F(true),
					IPV6Only: cloudflare.F(true),
				}),
				Tags: cloudflare.F([]dns.RecordTagsParam{"owner:dns-team"}),
			},
			ID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
		})}),
	})
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRecordEditWithOptionalParams(t *testing.T) {
	t.Skip("TODO: investigate broken test")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := cloudflare.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIToken("Sn3lZJTBX6kkg7OdcBUAxOO963GEIyGQqnFTOFYY"),
		option.WithAPIKey("144c9defac04969c7bfad8efaa8ea194"),
		option.WithAPIEmail("user@example.com"),
	)
	_, err := client.DNS.Records.Edit(
		context.TODO(),
		"023e105f4ecef8ad9ca31a8372d0c353",
		dns.RecordEditParams{
			ZoneID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
			Body: dns.ARecordParam{
				Name:           cloudflare.F("example.com"),
				TTL:            cloudflare.F(dns.TTL1),
				Type:           cloudflare.F(dns.ARecordTypeA),
				Comment:        cloudflare.F("Domain verification record"),
				Content:        cloudflare.F("198.51.100.4"),
				PrivateRouting: cloudflare.F(true),
				Proxied:        cloudflare.F(true),
				Settings: cloudflare.F(dns.ARecordSettingsParam{
					IPV4Only: cloudflare.F(true),
					IPV6Only: cloudflare.F(true),
				}),
				Tags: cloudflare.F([]dns.RecordTagsParam{"owner:dns-team"}),
			},
			IncludeShadowMetadata: cloudflare.F(true),
		},
	)
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRecordExportWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := cloudflare.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIToken("Sn3lZJTBX6kkg7OdcBUAxOO963GEIyGQqnFTOFYY"),
		option.WithAPIKey("144c9defac04969c7bfad8efaa8ea194"),
		option.WithAPIEmail("user@example.com"),
	)
	_, err := client.DNS.Records.Export(context.TODO(), dns.RecordExportParams{
		ZoneID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
		Comment: cloudflare.F(dns.RecordExportParamsComment{
			Absent:     cloudflare.F("absent"),
			Contains:   cloudflare.F("ello, worl"),
			Endswith:   cloudflare.F("o, world"),
			Exact:      cloudflare.F("Hello, world"),
			Present:    cloudflare.F("present"),
			Startswith: cloudflare.F("Hello, w"),
		}),
		Content: cloudflare.F(dns.RecordExportParamsContent{
			Contains:   cloudflare.F("7.0.0."),
			Endswith:   cloudflare.F(".0.1"),
			Exact:      cloudflare.F("127.0.0.1"),
			Startswith: cloudflare.F("127.0."),
		}),
		IncludeGeneratedRecords: cloudflare.F(false),
		IncludeShadowMetadata:   cloudflare.F(true),
		Match:                   cloudflare.F(dns.RecordExportParamsMatchAny),
		Name: cloudflare.F(dns.RecordExportParamsName{
			Contains:   cloudflare.F("w.example."),
			Endswith:   cloudflare.F(".example.com"),
			Exact:      cloudflare.F("www.example.com"),
			Startswith: cloudflare.F("www.example"),
		}),
		Proxied:        cloudflare.F(true),
		Search:         cloudflare.F("www.cloudflare.com"),
		ShadowedByName: cloudflare.F("sub.example.com"),
		ShadowingName:  cloudflare.F("www.sub.example.com"),
		Tag: cloudflare.F(dns.RecordExportParamsTag{
			Absent:     cloudflare.F("important"),
			Contains:   cloudflare.F("greeting:ello, worl"),
			Endswith:   cloudflare.F("greeting:o, world"),
			Exact:      cloudflare.F("greeting:Hello, world"),
			Present:    cloudflare.F("important"),
			Startswith: cloudflare.F("greeting:Hello, w"),
		}),
		TagMatch: cloudflare.F(dns.RecordExportParamsTagMatchAny),
		Type:     cloudflare.F(dns.RecordExportParamsTypeA),
	})
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRecordGetWithOptionalParams(t *testing.T) {
	t.Skip("mock server returns invalid data")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := cloudflare.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIToken("Sn3lZJTBX6kkg7OdcBUAxOO963GEIyGQqnFTOFYY"),
		option.WithAPIKey("144c9defac04969c7bfad8efaa8ea194"),
		option.WithAPIEmail("user@example.com"),
	)
	_, err := client.DNS.Records.Get(
		context.TODO(),
		"023e105f4ecef8ad9ca31a8372d0c353",
		dns.RecordGetParams{
			ZoneID:                cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
			IncludeShadowMetadata: cloudflare.F(true),
		},
	)
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRecordImportWithOptionalParams(t *testing.T) {
	t.Skip("TODO: investigate broken test")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := cloudflare.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIToken("Sn3lZJTBX6kkg7OdcBUAxOO963GEIyGQqnFTOFYY"),
		option.WithAPIKey("144c9defac04969c7bfad8efaa8ea194"),
		option.WithAPIEmail("user@example.com"),
	)
	_, err := client.DNS.Records.Import(context.TODO(), dns.RecordImportParams{
		ZoneID:  cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
		File:    cloudflare.F("www.example.com. 300 IN  A 127.0.0.1"),
		Proxied: cloudflare.F("true"),
	})
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRecordScan(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := cloudflare.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIToken("Sn3lZJTBX6kkg7OdcBUAxOO963GEIyGQqnFTOFYY"),
		option.WithAPIKey("144c9defac04969c7bfad8efaa8ea194"),
		option.WithAPIEmail("user@example.com"),
	)
	_, err := client.DNS.Records.Scan(context.TODO(), dns.RecordScanParams{
		ZoneID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
	})
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRecordScanList(t *testing.T) {
	t.Skip("mock server returns invalid data")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := cloudflare.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIToken("Sn3lZJTBX6kkg7OdcBUAxOO963GEIyGQqnFTOFYY"),
		option.WithAPIKey("144c9defac04969c7bfad8efaa8ea194"),
		option.WithAPIEmail("user@example.com"),
	)
	_, err := client.DNS.Records.ScanList(context.TODO(), dns.RecordScanListParams{
		ZoneID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
	})
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRecordScanReviewWithOptionalParams(t *testing.T) {
	t.Skip("mock server returns invalid data")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := cloudflare.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIToken("Sn3lZJTBX6kkg7OdcBUAxOO963GEIyGQqnFTOFYY"),
		option.WithAPIKey("144c9defac04969c7bfad8efaa8ea194"),
		option.WithAPIEmail("user@example.com"),
	)
	_, err := client.DNS.Records.ScanReview(context.TODO(), dns.RecordScanReviewParams{
		ZoneID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
		Accepts: cloudflare.F([]dns.RecordScanReviewParamsAcceptUnion{dns.ARecordParam{
			Name:           cloudflare.F("example.com"),
			TTL:            cloudflare.F(dns.TTL1),
			Type:           cloudflare.F(dns.ARecordTypeA),
			Comment:        cloudflare.F("Domain verification record"),
			Content:        cloudflare.F("198.51.100.4"),
			PrivateRouting: cloudflare.F(true),
			Proxied:        cloudflare.F(true),
			Settings: cloudflare.F(dns.ARecordSettingsParam{
				IPV4Only: cloudflare.F(true),
				IPV6Only: cloudflare.F(true),
			}),
			Tags: cloudflare.F([]dns.RecordTagsParam{"owner:dns-team"}),
		}}),
		Rejects: cloudflare.F([]dns.RecordScanReviewParamsReject{{
			ID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
		}}),
	})
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRecordScanTrigger(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := cloudflare.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIToken("Sn3lZJTBX6kkg7OdcBUAxOO963GEIyGQqnFTOFYY"),
		option.WithAPIKey("144c9defac04969c7bfad8efaa8ea194"),
		option.WithAPIEmail("user@example.com"),
	)
	_, err := client.DNS.Records.ScanTrigger(context.TODO(), dns.RecordScanTriggerParams{
		ZoneID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
	})
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
