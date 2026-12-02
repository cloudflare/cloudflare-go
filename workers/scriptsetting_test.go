// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package workers_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/internal/testutil"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/cloudflare/cloudflare-go/v7/workers"
)

func TestScriptSettingEditWithOptionalParams(t *testing.T) {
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
	_, err := client.Workers.Scripts.Settings.Edit(
		context.TODO(),
		"this-is_my_script-01",
		workers.ScriptSettingEditParams{
			AccountID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
			ScriptSetting: workers.ScriptSettingParam{
				Logpush: cloudflare.F(false),
				Observability: cloudflare.F(workers.ScriptSettingObservabilityParam{
					Enabled: cloudflare.F(true),
					Agents: cloudflare.F(workers.ScriptSettingObservabilityAgentsParam{
						Enabled:          cloudflare.F(true),
						HeadSamplingRate: cloudflare.F(0.100000),
						Persist:          cloudflare.F(true),
					}),
					HeadSamplingRate: cloudflare.F(0.100000),
					Issues: cloudflare.F(workers.ScriptSettingObservabilityIssuesParam{
						Enabled: cloudflare.F(true),
					}),
					Logs: cloudflare.F(workers.ScriptSettingObservabilityLogsParam{
						Enabled:          cloudflare.F(true),
						InvocationLogs:   cloudflare.F(true),
						Destinations:     cloudflare.F([]string{"cloudflare"}),
						HeadSamplingRate: cloudflare.F(0.100000),
						Persist:          cloudflare.F(true),
					}),
					RedactQueryString: cloudflare.F(false),
					Traces: cloudflare.F(workers.ScriptSettingObservabilityTracesParam{
						Destinations:      cloudflare.F([]string{"cloudflare"}),
						Enabled:           cloudflare.F(true),
						HeadSamplingRate:  cloudflare.F(0.100000),
						Persist:           cloudflare.F(true),
						PropagationPolicy: cloudflare.F(workers.ScriptSettingObservabilityTracesPropagationPolicyAuthenticated),
					}),
				}),
				Tags: cloudflare.F([]string{"my-team", "my-public-api"}),
				TailConsumers: cloudflare.F([]workers.ConsumerScriptParam{{
					Service:     cloudflare.F("my-log-consumer"),
					Environment: cloudflare.F("production"),
					Namespace:   cloudflare.F("my-namespace"),
				}}),
			},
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

func TestScriptSettingGet(t *testing.T) {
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
	_, err := client.Workers.Scripts.Settings.Get(
		context.TODO(),
		"this-is_my_script-01",
		workers.ScriptSettingGetParams{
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
