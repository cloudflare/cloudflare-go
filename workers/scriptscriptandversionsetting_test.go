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

func TestScriptScriptAndVersionSettingEditWithOptionalParams(t *testing.T) {
	t.Skip("422 Unprocessable Entity: needs schema update which is merged but not published")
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
	_, err := client.Workers.Scripts.ScriptAndVersionSettings.Edit(
		context.TODO(),
		"this-is_my_script-01",
		workers.ScriptScriptAndVersionSettingEditParams{
			AccountID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
			Settings: cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettings{
				Annotations: cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsAnnotations{
					WorkersMessage: cloudflare.F("Fixed bug."),
					WorkersTag:     cloudflare.F("v1.0.1"),
				}),
				Bindings: cloudflare.F([]workers.ScriptScriptAndVersionSettingEditParamsSettingsBindingUnion{workers.ScriptScriptAndVersionSettingEditParamsSettingsBindingsWorkersBindingKindPlainText{
					Name: cloudflare.F("MY_ENV_VAR"),
					Text: cloudflare.F("my_data"),
					Type: cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsBindingsWorkersBindingKindPlainTextTypePlainText),
				}}),
				CacheOptions: cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsCacheOptions{
					Enabled:           cloudflare.F(true),
					CrossVersionCache: cloudflare.F(true),
				}),
				CompatibilityDate:  cloudflare.F("2021-01-01T00:00:00Z"),
				CompatibilityFlags: cloudflare.F([]string{"nodejs_compat"}),
				Exports: cloudflare.F(map[string]workers.ScriptScriptAndVersionSettingEditParamsSettingsExportsUnion{
					"Admin": workers.ScriptScriptAndVersionSettingEditParamsSettingsExportsWorkersWorkerExport{
						Type: cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsExportsWorkersWorkerExportTypeWorker),
						Cache: cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsExportsWorkersWorkerExportCache{
							Enabled: cloudflare.F(true),
						}),
						State: cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsExportsWorkersWorkerExportStateCreated),
					},
					"Counter": workers.ScriptScriptAndVersionSettingEditParamsSettingsExportsWorkersDurableObjectExport{
						Storage:   cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsExportsWorkersDurableObjectExportStorageSqlite),
						Type:      cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsExportsWorkersDurableObjectExportTypeDurableObject),
						Container: cloudflare.F("my-container"),
						State:     cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsExportsWorkersDurableObjectExportStateCreated),
					},
					"OldCounter": workers.ScriptScriptAndVersionSettingEditParamsSettingsExportsWorkersDurableObjectRenamedExport{
						RenamedTo: cloudflare.F("Counter"),
						State:     cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsExportsWorkersDurableObjectRenamedExportStateRenamed),
						Type:      cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsExportsWorkersDurableObjectRenamedExportTypeDurableObject),
					},
					"default": workers.ScriptScriptAndVersionSettingEditParamsSettingsExportsWorkersWorkerExport{
						Type: cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsExportsWorkersWorkerExportTypeWorker),
						Cache: cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsExportsWorkersWorkerExportCache{
							Enabled: cloudflare.F(false),
						}),
						State: cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsExportsWorkersWorkerExportStateCreated),
					},
				}),
				Limits: cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsLimits{
					CPUMs:       cloudflare.F(int64(50)),
					Subrequests: cloudflare.F(int64(1000)),
				}),
				Logpush: cloudflare.F(false),
				Migrations: cloudflare.F[workers.ScriptScriptAndVersionSettingEditParamsSettingsMigrationsUnion](workers.SingleStepMigrationParam{
					DeletedClasses:   cloudflare.F([]string{"string"}),
					NewClasses:       cloudflare.F([]string{"string"}),
					NewSqliteClasses: cloudflare.F([]string{"string"}),
					NewTag:           cloudflare.F("v2"),
					OldTag:           cloudflare.F("v1"),
					RenamedClasses: cloudflare.F([]workers.SingleStepMigrationRenamedClassParam{{
						From: cloudflare.F("from"),
						To:   cloudflare.F("to"),
					}}),
					TransferredClasses: cloudflare.F([]workers.SingleStepMigrationTransferredClassParam{{
						From:       cloudflare.F("from"),
						FromScript: cloudflare.F("from_script"),
						To:         cloudflare.F("to"),
					}}),
				}),
				Observability: cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsObservability{
					Enabled: cloudflare.F(true),
					Agents: cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsObservabilityAgents{
						Enabled:          cloudflare.F(true),
						HeadSamplingRate: cloudflare.F(0.100000),
						Persist:          cloudflare.F(true),
					}),
					HeadSamplingRate: cloudflare.F(0.100000),
					Issues: cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsObservabilityIssues{
						Enabled: cloudflare.F(true),
					}),
					Logs: cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsObservabilityLogs{
						Enabled:          cloudflare.F(true),
						InvocationLogs:   cloudflare.F(true),
						Destinations:     cloudflare.F([]string{"cloudflare"}),
						HeadSamplingRate: cloudflare.F(0.100000),
						Persist:          cloudflare.F(true),
					}),
					RedactQueryString: cloudflare.F(false),
					Traces: cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsObservabilityTraces{
						Destinations:      cloudflare.F([]string{"cloudflare"}),
						Enabled:           cloudflare.F(true),
						HeadSamplingRate:  cloudflare.F(0.100000),
						Persist:           cloudflare.F(true),
						PropagationPolicy: cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsObservabilityTracesPropagationPolicyAuthenticated),
					}),
				}),
				Placement: cloudflare.F[workers.ScriptScriptAndVersionSettingEditParamsSettingsPlacementUnion](workers.ScriptScriptAndVersionSettingEditParamsSettingsPlacementMode{
					Mode: cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsPlacementModeModeSmart),
				}),
				Tags: cloudflare.F([]string{"my-team", "my-public-api"}),
				TailConsumers: cloudflare.F([]workers.ConsumerScriptParam{{
					Service:     cloudflare.F("my-log-consumer"),
					Environment: cloudflare.F("production"),
					Namespace:   cloudflare.F("my-namespace"),
				}}),
				UsageModel: cloudflare.F(workers.ScriptScriptAndVersionSettingEditParamsSettingsUsageModelStandard),
			}),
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

func TestScriptScriptAndVersionSettingGet(t *testing.T) {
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
	_, err := client.Workers.Scripts.ScriptAndVersionSettings.Get(
		context.TODO(),
		"this-is_my_script-01",
		workers.ScriptScriptAndVersionSettingGetParams{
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
