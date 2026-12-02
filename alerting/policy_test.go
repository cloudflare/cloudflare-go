// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package alerting_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/alerting"
	"github.com/cloudflare/cloudflare-go/v7/internal/testutil"
	"github.com/cloudflare/cloudflare-go/v7/option"
)

func TestPolicyNewWithOptionalParams(t *testing.T) {
	t.Skip("prism errors - https://github.com/cloudflare/cloudflare-python/actions/runs/9327225061/job/25676826349?pr=482#step:5:4274")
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
	_, err := client.Alerting.Policies.New(context.TODO(), alerting.PolicyNewParams{
		AccountID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
		AlertType: cloudflare.F(alerting.PolicyNewParamsAlertTypeUniversalSSLEventType),
		Enabled:   cloudflare.F(true),
		Mechanisms: cloudflare.F(alerting.MechanismParam{
			Email: cloudflare.F([]alerting.MechanismEmailParam{{
				ID: cloudflare.F("id"),
			}}),
			Pagerduty: cloudflare.F([]alerting.MechanismPagerdutyParam{{
				ID: cloudflare.F("f174e90afafe4643bbbc4a0ed4fc8415"),
			}}),
			Webhooks: cloudflare.F([]alerting.MechanismWebhookParam{{
				ID: cloudflare.F("f174e90afafe4643bbbc4a0ed4fc8415"),
			}}),
		}),
		Name:          cloudflare.F("SSL Notification Event Policy"),
		AlertInterval: cloudflare.F("30m"),
		Description:   cloudflare.F("Something describing the policy."),
		Filters: cloudflare.F(alerting.PolicyFilterParam{
			Actions:                                 cloudflare.F([]string{"string"}),
			AffectedASNs:                            cloudflare.F([]string{"string"}),
			AffectedComponents:                      cloudflare.F([]string{"string"}),
			AffectedLocations:                       cloudflare.F([]string{"string"}),
			AirportCode:                             cloudflare.F([]string{"string"}),
			AlertTriggerPreferences:                 cloudflare.F([]string{"string"}),
			AlertTriggerPreferencesLongWindow:       cloudflare.F([]string{"4h"}),
			AlertTriggerPreferencesMinimumThreshold: cloudflare.F([]string{"string"}),
			AlertTriggerPreferencesOperator:         cloudflare.F([]alerting.PolicyFilterAlertTriggerPreferencesOperator{alerting.PolicyFilterAlertTriggerPreferencesOperatorGreater}),
			AlertTriggerPreferencesShortWindow:      cloudflare.F([]string{"5m"}),
			AlertTriggerPreferencesValue:            cloudflare.F([]string{"string"}),
			CheckID:                                 cloudflare.F([]string{"699d9864-2c56-4d2e-855e-9661899b7252"}),
			Enabled:                                 cloudflare.F([]string{"string"}),
			Environment:                             cloudflare.F([]string{"string"}),
			Event:                                   cloudflare.F([]string{"string"}),
			EventSource:                             cloudflare.F([]string{"string"}),
			EventType:                               cloudflare.F([]string{"string"}),
			ExecutionInterval:                       cloudflare.F([]string{"5m"}),
			GroupBy:                                 cloudflare.F([]string{"string"}),
			HealthCheckID:                           cloudflare.F([]string{"string"}),
			IncidentImpact:                          cloudflare.F([]alerting.PolicyFilterIncidentImpact{alerting.PolicyFilterIncidentImpactIncidentImpactNone}),
			InputID:                                 cloudflare.F([]string{"string"}),
			InsightClass:                            cloudflare.F([]string{"string"}),
			Limit:                                   cloudflare.F([]string{"string"}),
			LogoTag:                                 cloudflare.F([]string{"string"}),
			MegabitsPerSecond:                       cloudflare.F([]string{"string"}),
			NewHealth:                               cloudflare.F([]string{"string"}),
			NewStatus:                               cloudflare.F([]string{"string"}),
			PacketsPerSecond:                        cloudflare.F([]string{"string"}),
			PoolID:                                  cloudflare.F([]string{"string"}),
			POPNames:                                cloudflare.F([]string{"string"}),
			Product:                                 cloudflare.F([]string{"string"}),
			ProjectID:                               cloudflare.F([]string{"string"}),
			Protocol:                                cloudflare.F([]string{"string"}),
			QueryID:                                 cloudflare.F([]string{"string"}),
			QueryTag:                                cloudflare.F([]string{"string"}),
			RequestsPerSecond:                       cloudflare.F([]string{"string"}),
			Selectors:                               cloudflare.F([]string{"string"}),
			Services:                                cloudflare.F([]string{"string"}),
			Slo:                                     cloudflare.F([]string{"99.9"}),
			Source:                                  cloudflare.F([]alerting.PolicyFilterSource{alerting.PolicyFilterSourceSqlAPI}),
			Status:                                  cloudflare.F([]string{"string"}),
			TargetHostname:                          cloudflare.F([]string{"string"}),
			TargetIP:                                cloudflare.F([]string{"string"}),
			TargetZoneName:                          cloudflare.F([]string{"string"}),
			TokenID:                                 cloudflare.F([]string{"x"}),
			TotalSpendDollars:                       cloudflare.F([]string{"100"}),
			TrafficExclusions:                       cloudflare.F([]alerting.PolicyFilterTrafficExclusion{alerting.PolicyFilterTrafficExclusionSecurityEvents}),
			TunnelID:                                cloudflare.F([]string{"string"}),
			TunnelName:                              cloudflare.F([]string{"string"}),
			Type:                                    cloudflare.F([]string{"string"}),
			Where:                                   cloudflare.F([]string{"string"}),
			Zones:                                   cloudflare.F([]string{"string"}),
		}),
	})
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestPolicyUpdateWithOptionalParams(t *testing.T) {
	t.Skip("prism errors - https://github.com/cloudflare/cloudflare-python/actions/runs/9327225061/job/25676826349?pr=482#step:5:4274")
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
	_, err := client.Alerting.Policies.Update(
		context.TODO(),
		"0da2b59ef118439d8097bdfb215203c9",
		alerting.PolicyUpdateParams{
			AccountID:     cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
			AlertInterval: cloudflare.F("30m"),
			AlertType:     cloudflare.F(alerting.PolicyUpdateParamsAlertTypeUniversalSSLEventType),
			Description:   cloudflare.F("Something describing the policy."),
			Enabled:       cloudflare.F(true),
			Filters: cloudflare.F(alerting.PolicyFilterParam{
				Actions:                                 cloudflare.F([]string{"string"}),
				AffectedASNs:                            cloudflare.F([]string{"string"}),
				AffectedComponents:                      cloudflare.F([]string{"string"}),
				AffectedLocations:                       cloudflare.F([]string{"string"}),
				AirportCode:                             cloudflare.F([]string{"string"}),
				AlertTriggerPreferences:                 cloudflare.F([]string{"string"}),
				AlertTriggerPreferencesLongWindow:       cloudflare.F([]string{"4h"}),
				AlertTriggerPreferencesMinimumThreshold: cloudflare.F([]string{"string"}),
				AlertTriggerPreferencesOperator:         cloudflare.F([]alerting.PolicyFilterAlertTriggerPreferencesOperator{alerting.PolicyFilterAlertTriggerPreferencesOperatorGreater}),
				AlertTriggerPreferencesShortWindow:      cloudflare.F([]string{"5m"}),
				AlertTriggerPreferencesValue:            cloudflare.F([]string{"string"}),
				CheckID:                                 cloudflare.F([]string{"699d9864-2c56-4d2e-855e-9661899b7252"}),
				Enabled:                                 cloudflare.F([]string{"string"}),
				Environment:                             cloudflare.F([]string{"string"}),
				Event:                                   cloudflare.F([]string{"string"}),
				EventSource:                             cloudflare.F([]string{"string"}),
				EventType:                               cloudflare.F([]string{"string"}),
				ExecutionInterval:                       cloudflare.F([]string{"5m"}),
				GroupBy:                                 cloudflare.F([]string{"string"}),
				HealthCheckID:                           cloudflare.F([]string{"string"}),
				IncidentImpact:                          cloudflare.F([]alerting.PolicyFilterIncidentImpact{alerting.PolicyFilterIncidentImpactIncidentImpactNone}),
				InputID:                                 cloudflare.F([]string{"string"}),
				InsightClass:                            cloudflare.F([]string{"string"}),
				Limit:                                   cloudflare.F([]string{"string"}),
				LogoTag:                                 cloudflare.F([]string{"string"}),
				MegabitsPerSecond:                       cloudflare.F([]string{"string"}),
				NewHealth:                               cloudflare.F([]string{"string"}),
				NewStatus:                               cloudflare.F([]string{"string"}),
				PacketsPerSecond:                        cloudflare.F([]string{"string"}),
				PoolID:                                  cloudflare.F([]string{"string"}),
				POPNames:                                cloudflare.F([]string{"string"}),
				Product:                                 cloudflare.F([]string{"string"}),
				ProjectID:                               cloudflare.F([]string{"string"}),
				Protocol:                                cloudflare.F([]string{"string"}),
				QueryID:                                 cloudflare.F([]string{"string"}),
				QueryTag:                                cloudflare.F([]string{"string"}),
				RequestsPerSecond:                       cloudflare.F([]string{"string"}),
				Selectors:                               cloudflare.F([]string{"string"}),
				Services:                                cloudflare.F([]string{"string"}),
				Slo:                                     cloudflare.F([]string{"99.9"}),
				Source:                                  cloudflare.F([]alerting.PolicyFilterSource{alerting.PolicyFilterSourceSqlAPI}),
				Status:                                  cloudflare.F([]string{"string"}),
				TargetHostname:                          cloudflare.F([]string{"string"}),
				TargetIP:                                cloudflare.F([]string{"string"}),
				TargetZoneName:                          cloudflare.F([]string{"string"}),
				TokenID:                                 cloudflare.F([]string{"x"}),
				TotalSpendDollars:                       cloudflare.F([]string{"100"}),
				TrafficExclusions:                       cloudflare.F([]alerting.PolicyFilterTrafficExclusion{alerting.PolicyFilterTrafficExclusionSecurityEvents}),
				TunnelID:                                cloudflare.F([]string{"string"}),
				TunnelName:                              cloudflare.F([]string{"string"}),
				Type:                                    cloudflare.F([]string{"string"}),
				Where:                                   cloudflare.F([]string{"string"}),
				Zones:                                   cloudflare.F([]string{"string"}),
			}),
			Mechanisms: cloudflare.F(alerting.MechanismParam{
				Email: cloudflare.F([]alerting.MechanismEmailParam{{
					ID: cloudflare.F("id"),
				}}),
				Pagerduty: cloudflare.F([]alerting.MechanismPagerdutyParam{{
					ID: cloudflare.F("f174e90afafe4643bbbc4a0ed4fc8415"),
				}}),
				Webhooks: cloudflare.F([]alerting.MechanismWebhookParam{{
					ID: cloudflare.F("f174e90afafe4643bbbc4a0ed4fc8415"),
				}}),
			}),
			Name: cloudflare.F("SSL Notification Event Policy"),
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

func TestPolicyList(t *testing.T) {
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
	_, err := client.Alerting.Policies.List(context.TODO(), alerting.PolicyListParams{
		AccountID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
	})
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestPolicyDelete(t *testing.T) {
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
	_, err := client.Alerting.Policies.Delete(
		context.TODO(),
		"0da2b59ef118439d8097bdfb215203c9",
		alerting.PolicyDeleteParams{
			AccountID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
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

func TestPolicyGet(t *testing.T) {
	t.Skip("prism errors - https://github.com/cloudflare/cloudflare-python/actions/runs/9327225061/job/25676826349?pr=482#step:5:4274")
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
	_, err := client.Alerting.Policies.Get(
		context.TODO(),
		"0da2b59ef118439d8097bdfb215203c9",
		alerting.PolicyGetParams{
			AccountID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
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

func TestPolicyTestWithOptionalParams(t *testing.T) {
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
	_, err := client.Alerting.Policies.Test(
		context.TODO(),
		"0da2b59ef118439d8097bdfb215203c9",
		alerting.PolicyTestParams{
			AccountID:          cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
			Severity:           cloudflare.F(alerting.PolicyTestParamsSeverity1),
			Source:             cloudflare.F("source"),
			StateCorrelationID: cloudflare.F("state_correlation_id"),
			StateEvent:         cloudflare.F(alerting.PolicyTestParamsStateEvent0),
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
