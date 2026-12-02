// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/internal/testutil"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/cloudflare/cloudflare-go/v7/zero_trust"
)

func TestGatewayConfigurationUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.ZeroTrust.Gateway.Configurations.Update(context.TODO(), zero_trust.GatewayConfigurationUpdateParams{
		AccountID: cloudflare.F("699d98642c564d2e855e9661899b7252"),
		Settings: cloudflare.F(zero_trust.GatewayConfigurationSettingsParam{
			ActivityLog: cloudflare.F(zero_trust.ActivityLogSettingsParam{
				Enabled: cloudflare.F(true),
			}),
			Antivirus: cloudflare.F(zero_trust.AntiVirusSettingsParam{
				EnabledDownloadPhase: cloudflare.F(false),
				EnabledUploadPhase:   cloudflare.F(false),
				FailClosed:           cloudflare.F(false),
				NotificationSettings: cloudflare.F(zero_trust.NotificationSettingsParam{
					Enabled:        cloudflare.F(true),
					IncludeContext: cloudflare.F(true),
					Msg:            cloudflare.F("msg"),
					SupportURL:     cloudflare.F("support_url"),
				}),
			}),
			BlockPage: cloudflare.F(zero_trust.BlockPageSettingsParam{
				BackgroundColor: cloudflare.F("background_color"),
				Enabled:         cloudflare.F(true),
				FooterText:      cloudflare.F("--footer--"),
				HeaderText:      cloudflare.F("--header--"),
				IncludeContext:  cloudflare.F(true),
				LogoPath:        cloudflare.F("https://logos.com/a.png"),
				MailtoAddress:   cloudflare.F("admin@example.com"),
				MailtoSubject:   cloudflare.F("Blocked User Inquiry"),
				Mode:            cloudflare.F(zero_trust.BlockPageSettingsModeEmpty),
				Name:            cloudflare.F("Cloudflare"),
				SuppressFooter:  cloudflare.F(false),
				TargetURI:       cloudflare.F("https://example.com"),
			}),
			BodyScanning: cloudflare.F(zero_trust.BodyScanningSettingsParam{
				InspectionMode: cloudflare.F(zero_trust.BodyScanningSettingsInspectionModeDeep),
			}),
			BrowserIsolation: cloudflare.F(zero_trust.BrowserIsolationSettingsParam{
				NonIdentityEnabled:         cloudflare.F(true),
				URLBrowserIsolationEnabled: cloudflare.F(true),
			}),
			Certificate: cloudflare.F(zero_trust.GatewayConfigurationSettingsCertificateParam{
				ID: cloudflare.F("d1b364c5-1311-466e-a194-f0e943e0799f"),
			}),
			CustomCertificate: cloudflare.F(zero_trust.CustomCertificateSettingsParam{
				Enabled: cloudflare.F(true),
				ID:      cloudflare.F("d1b364c5-1311-466e-a194-f0e943e0799f"),
			}),
			ExtendedEmailMatching: cloudflare.F(zero_trust.ExtendedEmailMatchingParam{
				Enabled: cloudflare.F(true),
			}),
			Fips: cloudflare.F(zero_trust.FipsSettingsParam{
				TLS: cloudflare.F(true),
			}),
			HostSelector: cloudflare.F(zero_trust.GatewayConfigurationSettingsHostSelectorParam{
				Enabled: cloudflare.F(false),
			}),
			Inspection: cloudflare.F(zero_trust.GatewayConfigurationSettingsInspectionParam{
				Mode: cloudflare.F(zero_trust.GatewayConfigurationSettingsInspectionModeStatic),
			}),
			MaxTTLSecs: cloudflare.F(int64(3600)),
			ProtocolDetection: cloudflare.F(zero_trust.ProtocolDetectionParam{
				Enabled: cloudflare.F(true),
			}),
			Regions: cloudflare.F(map[string]zero_trust.GatewayConfigurationSettingsRegionParam{
				"wnam": {
					TLSDecrypt: cloudflare.F(zero_trust.TLSSettingsParam{
						Enabled: cloudflare.F(true),
					}),
					Certificate: cloudflare.F(zero_trust.GatewayConfigurationSettingsRegionsCertificateParam{
						ID: cloudflare.F("d1b364c5-1311-466e-a194-f0e943e0799f"),
					}),
				},
			}),
			Sandbox: cloudflare.F(zero_trust.GatewayConfigurationSettingsSandboxParam{
				Enabled:        cloudflare.F(true),
				FallbackAction: cloudflare.F(zero_trust.GatewayConfigurationSettingsSandboxFallbackActionAllow),
			}),
			TLSDecrypt: cloudflare.F(zero_trust.TLSSettingsParam{
				Enabled: cloudflare.F(true),
			}),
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

func TestGatewayConfigurationEditWithOptionalParams(t *testing.T) {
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
	_, err := client.ZeroTrust.Gateway.Configurations.Edit(context.TODO(), zero_trust.GatewayConfigurationEditParams{
		AccountID: cloudflare.F("699d98642c564d2e855e9661899b7252"),
		Settings: cloudflare.F(zero_trust.GatewayConfigurationSettingsParam{
			ActivityLog: cloudflare.F(zero_trust.ActivityLogSettingsParam{
				Enabled: cloudflare.F(true),
			}),
			Antivirus: cloudflare.F(zero_trust.AntiVirusSettingsParam{
				EnabledDownloadPhase: cloudflare.F(false),
				EnabledUploadPhase:   cloudflare.F(false),
				FailClosed:           cloudflare.F(false),
				NotificationSettings: cloudflare.F(zero_trust.NotificationSettingsParam{
					Enabled:        cloudflare.F(true),
					IncludeContext: cloudflare.F(true),
					Msg:            cloudflare.F("msg"),
					SupportURL:     cloudflare.F("support_url"),
				}),
			}),
			BlockPage: cloudflare.F(zero_trust.BlockPageSettingsParam{
				BackgroundColor: cloudflare.F("background_color"),
				Enabled:         cloudflare.F(true),
				FooterText:      cloudflare.F("--footer--"),
				HeaderText:      cloudflare.F("--header--"),
				IncludeContext:  cloudflare.F(true),
				LogoPath:        cloudflare.F("https://logos.com/a.png"),
				MailtoAddress:   cloudflare.F("admin@example.com"),
				MailtoSubject:   cloudflare.F("Blocked User Inquiry"),
				Mode:            cloudflare.F(zero_trust.BlockPageSettingsModeEmpty),
				Name:            cloudflare.F("Cloudflare"),
				SuppressFooter:  cloudflare.F(false),
				TargetURI:       cloudflare.F("https://example.com"),
			}),
			BodyScanning: cloudflare.F(zero_trust.BodyScanningSettingsParam{
				InspectionMode: cloudflare.F(zero_trust.BodyScanningSettingsInspectionModeDeep),
			}),
			BrowserIsolation: cloudflare.F(zero_trust.BrowserIsolationSettingsParam{
				NonIdentityEnabled:         cloudflare.F(true),
				URLBrowserIsolationEnabled: cloudflare.F(true),
			}),
			Certificate: cloudflare.F(zero_trust.GatewayConfigurationSettingsCertificateParam{
				ID: cloudflare.F("d1b364c5-1311-466e-a194-f0e943e0799f"),
			}),
			CustomCertificate: cloudflare.F(zero_trust.CustomCertificateSettingsParam{
				Enabled: cloudflare.F(true),
				ID:      cloudflare.F("d1b364c5-1311-466e-a194-f0e943e0799f"),
			}),
			ExtendedEmailMatching: cloudflare.F(zero_trust.ExtendedEmailMatchingParam{
				Enabled: cloudflare.F(true),
			}),
			Fips: cloudflare.F(zero_trust.FipsSettingsParam{
				TLS: cloudflare.F(true),
			}),
			HostSelector: cloudflare.F(zero_trust.GatewayConfigurationSettingsHostSelectorParam{
				Enabled: cloudflare.F(false),
			}),
			Inspection: cloudflare.F(zero_trust.GatewayConfigurationSettingsInspectionParam{
				Mode: cloudflare.F(zero_trust.GatewayConfigurationSettingsInspectionModeStatic),
			}),
			MaxTTLSecs: cloudflare.F(int64(3600)),
			ProtocolDetection: cloudflare.F(zero_trust.ProtocolDetectionParam{
				Enabled: cloudflare.F(true),
			}),
			Regions: cloudflare.F(map[string]zero_trust.GatewayConfigurationSettingsRegionParam{
				"wnam": {
					TLSDecrypt: cloudflare.F(zero_trust.TLSSettingsParam{
						Enabled: cloudflare.F(true),
					}),
					Certificate: cloudflare.F(zero_trust.GatewayConfigurationSettingsRegionsCertificateParam{
						ID: cloudflare.F("d1b364c5-1311-466e-a194-f0e943e0799f"),
					}),
				},
			}),
			Sandbox: cloudflare.F(zero_trust.GatewayConfigurationSettingsSandboxParam{
				Enabled:        cloudflare.F(true),
				FallbackAction: cloudflare.F(zero_trust.GatewayConfigurationSettingsSandboxFallbackActionAllow),
			}),
			TLSDecrypt: cloudflare.F(zero_trust.TLSSettingsParam{
				Enabled: cloudflare.F(true),
			}),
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

func TestGatewayConfigurationGet(t *testing.T) {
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
	_, err := client.ZeroTrust.Gateway.Configurations.Get(context.TODO(), zero_trust.GatewayConfigurationGetParams{
		AccountID: cloudflare.F("699d98642c564d2e855e9661899b7252"),
	})
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
