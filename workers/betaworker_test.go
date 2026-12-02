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

func TestBetaWorkerNewWithOptionalParams(t *testing.T) {
	t.Skip("HTTP 400 error from prism")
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
	_, err := client.Workers.Beta.Workers.New(context.TODO(), workers.BetaWorkerNewParams{
		AccountID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
		Worker: workers.WorkerParam{
			Logpush: cloudflare.F(true),
			Name:    cloudflare.F("my-worker"),
			Observability: cloudflare.F(workers.WorkerObservabilityParam{
				Agents: cloudflare.F(workers.WorkerObservabilityAgentsParam{
					Enabled:          cloudflare.F(true),
					HeadSamplingRate: cloudflare.F(1.000000),
					Persist:          cloudflare.F(true),
				}),
				Enabled:          cloudflare.F(true),
				HeadSamplingRate: cloudflare.F(1.000000),
				Issues: cloudflare.F(workers.WorkerObservabilityIssuesParam{
					Enabled: cloudflare.F(true),
				}),
				Logs: cloudflare.F(workers.WorkerObservabilityLogsParam{
					Destinations:     cloudflare.F([]string{"string"}),
					Enabled:          cloudflare.F(true),
					HeadSamplingRate: cloudflare.F(1.000000),
					InvocationLogs:   cloudflare.F(true),
					Persist:          cloudflare.F(true),
				}),
				RedactQueryString: cloudflare.F(true),
				Traces: cloudflare.F(workers.WorkerObservabilityTracesParam{
					Destinations:      cloudflare.F([]string{"string"}),
					Enabled:           cloudflare.F(true),
					HeadSamplingRate:  cloudflare.F(1.000000),
					Persist:           cloudflare.F(true),
					PropagationPolicy: cloudflare.F(workers.WorkerObservabilityTracesPropagationPolicyAuthenticated),
				}),
			}),
			Subdomain: cloudflare.F(workers.WorkerSubdomainParam{
				Enabled:         cloudflare.F(true),
				PreviewsEnabled: cloudflare.F(true),
			}),
			Tags: cloudflare.F([]string{"my-team", "my-public-api"}),
			TailConsumers: cloudflare.F([]workers.WorkerTailConsumerParam{{
				Name: cloudflare.F("my-tail-consumer"),
			}}),
			PreviewsBaseConfig: cloudflare.F(workers.WorkerPreviewsBaseConfigParam{
				CacheOptions: cloudflare.F(workers.WorkerPreviewsBaseConfigCacheOptionsParam{
					Enabled:           cloudflare.F(true),
					CrossVersionCache: cloudflare.F(true),
				}),
				Env: cloudflare.F(map[string]workers.WorkerPreviewsBaseConfigEnvParam{
					"MY_ENV_VAR": {
						Type: cloudflare.F("plain_text"),
					},
				}),
				Limits: cloudflare.F(workers.WorkerPreviewsBaseConfigLimitsParam{
					CPUMs:       cloudflare.F(int64(50)),
					Subrequests: cloudflare.F(int64(1000)),
				}),
				Logpush: cloudflare.F(true),
				Observability: cloudflare.F(workers.WorkerPreviewsBaseConfigObservabilityParam{
					Agents: cloudflare.F(workers.WorkerPreviewsBaseConfigObservabilityAgentsParam{
						Enabled:          cloudflare.F(true),
						HeadSamplingRate: cloudflare.F(1.000000),
						Persist:          cloudflare.F(true),
					}),
					Enabled:          cloudflare.F(true),
					HeadSamplingRate: cloudflare.F(1.000000),
					Issues: cloudflare.F(workers.WorkerPreviewsBaseConfigObservabilityIssuesParam{
						Enabled: cloudflare.F(true),
					}),
					Logs: cloudflare.F(workers.WorkerPreviewsBaseConfigObservabilityLogsParam{
						Destinations:     cloudflare.F([]string{"string"}),
						Enabled:          cloudflare.F(true),
						HeadSamplingRate: cloudflare.F(1.000000),
						InvocationLogs:   cloudflare.F(true),
						Persist:          cloudflare.F(true),
					}),
					RedactQueryString: cloudflare.F(true),
					Traces: cloudflare.F(workers.WorkerPreviewsBaseConfigObservabilityTracesParam{
						Destinations:      cloudflare.F([]string{"string"}),
						Enabled:           cloudflare.F(true),
						HeadSamplingRate:  cloudflare.F(1.000000),
						Persist:           cloudflare.F(true),
						PropagationPolicy: cloudflare.F(workers.WorkerPreviewsBaseConfigObservabilityTracesPropagationPolicyAuthenticated),
					}),
				}),
				Placement: cloudflare.F[workers.WorkerPreviewsBaseConfigPlacementUnionParam](workers.WorkerPreviewsBaseConfigPlacementModeParam{
					Mode: cloudflare.F(workers.WorkerPreviewsBaseConfigPlacementModeModeSmart),
				}),
				TailConsumers: cloudflare.F([]workers.WorkerPreviewsBaseConfigTailConsumerParam{{
					Name: cloudflare.F("my-tail-consumer"),
				}}),
			}),
		},
	})
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestBetaWorkerUpdateWithOptionalParams(t *testing.T) {
	t.Skip("HTTP 400 error from prism")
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
	_, err := client.Workers.Beta.Workers.Update(
		context.TODO(),
		"worker_id",
		workers.BetaWorkerUpdateParams{
			AccountID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
			Worker: workers.WorkerParam{
				Logpush: cloudflare.F(true),
				Name:    cloudflare.F("my-worker"),
				Observability: cloudflare.F(workers.WorkerObservabilityParam{
					Agents: cloudflare.F(workers.WorkerObservabilityAgentsParam{
						Enabled:          cloudflare.F(true),
						HeadSamplingRate: cloudflare.F(1.000000),
						Persist:          cloudflare.F(true),
					}),
					Enabled:          cloudflare.F(true),
					HeadSamplingRate: cloudflare.F(1.000000),
					Issues: cloudflare.F(workers.WorkerObservabilityIssuesParam{
						Enabled: cloudflare.F(true),
					}),
					Logs: cloudflare.F(workers.WorkerObservabilityLogsParam{
						Destinations:     cloudflare.F([]string{"string"}),
						Enabled:          cloudflare.F(true),
						HeadSamplingRate: cloudflare.F(1.000000),
						InvocationLogs:   cloudflare.F(true),
						Persist:          cloudflare.F(true),
					}),
					RedactQueryString: cloudflare.F(true),
					Traces: cloudflare.F(workers.WorkerObservabilityTracesParam{
						Destinations:      cloudflare.F([]string{"string"}),
						Enabled:           cloudflare.F(true),
						HeadSamplingRate:  cloudflare.F(1.000000),
						Persist:           cloudflare.F(true),
						PropagationPolicy: cloudflare.F(workers.WorkerObservabilityTracesPropagationPolicyAuthenticated),
					}),
				}),
				Subdomain: cloudflare.F(workers.WorkerSubdomainParam{
					Enabled:         cloudflare.F(true),
					PreviewsEnabled: cloudflare.F(true),
				}),
				Tags: cloudflare.F([]string{"my-team", "my-public-api"}),
				TailConsumers: cloudflare.F([]workers.WorkerTailConsumerParam{{
					Name: cloudflare.F("my-tail-consumer"),
				}}),
				PreviewsBaseConfig: cloudflare.F(workers.WorkerPreviewsBaseConfigParam{
					CacheOptions: cloudflare.F(workers.WorkerPreviewsBaseConfigCacheOptionsParam{
						Enabled:           cloudflare.F(true),
						CrossVersionCache: cloudflare.F(true),
					}),
					Env: cloudflare.F(map[string]workers.WorkerPreviewsBaseConfigEnvParam{
						"MY_ENV_VAR": {
							Type: cloudflare.F("plain_text"),
						},
					}),
					Limits: cloudflare.F(workers.WorkerPreviewsBaseConfigLimitsParam{
						CPUMs:       cloudflare.F(int64(50)),
						Subrequests: cloudflare.F(int64(1000)),
					}),
					Logpush: cloudflare.F(true),
					Observability: cloudflare.F(workers.WorkerPreviewsBaseConfigObservabilityParam{
						Agents: cloudflare.F(workers.WorkerPreviewsBaseConfigObservabilityAgentsParam{
							Enabled:          cloudflare.F(true),
							HeadSamplingRate: cloudflare.F(1.000000),
							Persist:          cloudflare.F(true),
						}),
						Enabled:          cloudflare.F(true),
						HeadSamplingRate: cloudflare.F(1.000000),
						Issues: cloudflare.F(workers.WorkerPreviewsBaseConfigObservabilityIssuesParam{
							Enabled: cloudflare.F(true),
						}),
						Logs: cloudflare.F(workers.WorkerPreviewsBaseConfigObservabilityLogsParam{
							Destinations:     cloudflare.F([]string{"string"}),
							Enabled:          cloudflare.F(true),
							HeadSamplingRate: cloudflare.F(1.000000),
							InvocationLogs:   cloudflare.F(true),
							Persist:          cloudflare.F(true),
						}),
						RedactQueryString: cloudflare.F(true),
						Traces: cloudflare.F(workers.WorkerPreviewsBaseConfigObservabilityTracesParam{
							Destinations:      cloudflare.F([]string{"string"}),
							Enabled:           cloudflare.F(true),
							HeadSamplingRate:  cloudflare.F(1.000000),
							Persist:           cloudflare.F(true),
							PropagationPolicy: cloudflare.F(workers.WorkerPreviewsBaseConfigObservabilityTracesPropagationPolicyAuthenticated),
						}),
					}),
					Placement: cloudflare.F[workers.WorkerPreviewsBaseConfigPlacementUnionParam](workers.WorkerPreviewsBaseConfigPlacementModeParam{
						Mode: cloudflare.F(workers.WorkerPreviewsBaseConfigPlacementModeModeSmart),
					}),
					TailConsumers: cloudflare.F([]workers.WorkerPreviewsBaseConfigTailConsumerParam{{
						Name: cloudflare.F("my-tail-consumer"),
					}}),
				}),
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

func TestBetaWorkerListWithOptionalParams(t *testing.T) {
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
	_, err := client.Workers.Beta.Workers.List(context.TODO(), workers.BetaWorkerListParams{
		AccountID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
		Order:     cloudflare.F(workers.BetaWorkerListParamsOrderAsc),
		OrderBy:   cloudflare.F(workers.BetaWorkerListParamsOrderByDeployedOn),
		Page:      cloudflare.F(int64(1)),
		PerPage:   cloudflare.F(int64(1)),
	})
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestBetaWorkerDeleteWithOptionalParams(t *testing.T) {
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
	_, err := client.Workers.Beta.Workers.Delete(
		context.TODO(),
		"worker_id",
		workers.BetaWorkerDeleteParams{
			AccountID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
			Force:     cloudflare.F(true),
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

func TestBetaWorkerEditWithOptionalParams(t *testing.T) {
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
	_, err := client.Workers.Beta.Workers.Edit(
		context.TODO(),
		"worker_id",
		workers.BetaWorkerEditParams{
			AccountID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
			Worker: workers.WorkerParam{
				Logpush: cloudflare.F(true),
				Name:    cloudflare.F("my-worker"),
				Observability: cloudflare.F(workers.WorkerObservabilityParam{
					Agents: cloudflare.F(workers.WorkerObservabilityAgentsParam{
						Enabled:          cloudflare.F(true),
						HeadSamplingRate: cloudflare.F(1.000000),
						Persist:          cloudflare.F(true),
					}),
					Enabled:          cloudflare.F(true),
					HeadSamplingRate: cloudflare.F(1.000000),
					Issues: cloudflare.F(workers.WorkerObservabilityIssuesParam{
						Enabled: cloudflare.F(true),
					}),
					Logs: cloudflare.F(workers.WorkerObservabilityLogsParam{
						Destinations:     cloudflare.F([]string{"string"}),
						Enabled:          cloudflare.F(true),
						HeadSamplingRate: cloudflare.F(1.000000),
						InvocationLogs:   cloudflare.F(true),
						Persist:          cloudflare.F(true),
					}),
					RedactQueryString: cloudflare.F(true),
					Traces: cloudflare.F(workers.WorkerObservabilityTracesParam{
						Destinations:      cloudflare.F([]string{"string"}),
						Enabled:           cloudflare.F(true),
						HeadSamplingRate:  cloudflare.F(1.000000),
						Persist:           cloudflare.F(true),
						PropagationPolicy: cloudflare.F(workers.WorkerObservabilityTracesPropagationPolicyAuthenticated),
					}),
				}),
				Subdomain: cloudflare.F(workers.WorkerSubdomainParam{
					Enabled:         cloudflare.F(true),
					PreviewsEnabled: cloudflare.F(true),
				}),
				Tags: cloudflare.F([]string{"my-team", "my-public-api"}),
				TailConsumers: cloudflare.F([]workers.WorkerTailConsumerParam{{
					Name: cloudflare.F("my-tail-consumer"),
				}}),
				PreviewsBaseConfig: cloudflare.F(workers.WorkerPreviewsBaseConfigParam{
					CacheOptions: cloudflare.F(workers.WorkerPreviewsBaseConfigCacheOptionsParam{
						Enabled:           cloudflare.F(true),
						CrossVersionCache: cloudflare.F(true),
					}),
					Env: cloudflare.F(map[string]workers.WorkerPreviewsBaseConfigEnvParam{
						"MY_ENV_VAR": {
							Type: cloudflare.F("plain_text"),
						},
					}),
					Limits: cloudflare.F(workers.WorkerPreviewsBaseConfigLimitsParam{
						CPUMs:       cloudflare.F(int64(50)),
						Subrequests: cloudflare.F(int64(1000)),
					}),
					Logpush: cloudflare.F(true),
					Observability: cloudflare.F(workers.WorkerPreviewsBaseConfigObservabilityParam{
						Agents: cloudflare.F(workers.WorkerPreviewsBaseConfigObservabilityAgentsParam{
							Enabled:          cloudflare.F(true),
							HeadSamplingRate: cloudflare.F(1.000000),
							Persist:          cloudflare.F(true),
						}),
						Enabled:          cloudflare.F(true),
						HeadSamplingRate: cloudflare.F(1.000000),
						Issues: cloudflare.F(workers.WorkerPreviewsBaseConfigObservabilityIssuesParam{
							Enabled: cloudflare.F(true),
						}),
						Logs: cloudflare.F(workers.WorkerPreviewsBaseConfigObservabilityLogsParam{
							Destinations:     cloudflare.F([]string{"string"}),
							Enabled:          cloudflare.F(true),
							HeadSamplingRate: cloudflare.F(1.000000),
							InvocationLogs:   cloudflare.F(true),
							Persist:          cloudflare.F(true),
						}),
						RedactQueryString: cloudflare.F(true),
						Traces: cloudflare.F(workers.WorkerPreviewsBaseConfigObservabilityTracesParam{
							Destinations:      cloudflare.F([]string{"string"}),
							Enabled:           cloudflare.F(true),
							HeadSamplingRate:  cloudflare.F(1.000000),
							Persist:           cloudflare.F(true),
							PropagationPolicy: cloudflare.F(workers.WorkerPreviewsBaseConfigObservabilityTracesPropagationPolicyAuthenticated),
						}),
					}),
					Placement: cloudflare.F[workers.WorkerPreviewsBaseConfigPlacementUnionParam](workers.WorkerPreviewsBaseConfigPlacementModeParam{
						Mode: cloudflare.F(workers.WorkerPreviewsBaseConfigPlacementModeModeSmart),
					}),
					TailConsumers: cloudflare.F([]workers.WorkerPreviewsBaseConfigTailConsumerParam{{
						Name: cloudflare.F("my-tail-consumer"),
					}}),
				}),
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

func TestBetaWorkerGet(t *testing.T) {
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
	_, err := client.Workers.Beta.Workers.Get(
		context.TODO(),
		"worker_id",
		workers.BetaWorkerGetParams{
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
