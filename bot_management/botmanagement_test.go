// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package bot_management_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/bot_management"
	"github.com/cloudflare/cloudflare-go/v7/internal/testutil"
	"github.com/cloudflare/cloudflare-go/v7/option"
)

func TestBotManagementUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.BotManagement.Update(context.TODO(), bot_management.BotManagementUpdateParams{
		ZoneID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
		Body: bot_management.BotFightModeConfigurationParam{
			AIAgents: cloudflare.F(bot_management.BotFightModeConfigurationAIAgentsParam{
				AnthropicAgent: cloudflare.F(bot_management.BotFightModeConfigurationAIAgentsAnthropicAgentBlock),
				GoogleAgent:    cloudflare.F(bot_management.BotFightModeConfigurationAIAgentsGoogleAgentBlock),
				Instinct:       cloudflare.F(bot_management.BotFightModeConfigurationAIAgentsInstinctBlock),
				Muse:           cloudflare.F(bot_management.BotFightModeConfigurationAIAgentsMuseBlock),
				OpenAIAgent:    cloudflare.F(bot_management.BotFightModeConfigurationAIAgentsOpenAIAgentBlock),
			}),
			AIBotsMigrationOptOut:      cloudflare.F(false),
			AIBotsProtection:           cloudflare.F(bot_management.BotFightModeConfigurationAIBotsProtectionBlock),
			AISearch:                   cloudflare.F(bot_management.BotFightModeConfigurationAISearchBlock),
			AITraining:                 cloudflare.F(bot_management.BotFightModeConfigurationAITrainingDisallow),
			AIUser:                     cloudflare.F(bot_management.BotFightModeConfigurationAIUserOnlyOnADPages),
			BotPreferenceSyncEnabled:   cloudflare.F(true),
			CfRobotsVariant:            cloudflare.F(bot_management.BotFightModeConfigurationCfRobotsVariantPolicyOnly),
			ContentBotsProtection:      cloudflare.F(bot_management.BotFightModeConfigurationContentBotsProtectionDisabled),
			CrawlerProtection:          cloudflare.F(bot_management.BotFightModeConfigurationCrawlerProtectionEnabled),
			EnableJS:                   cloudflare.F(true),
			FightMode:                  cloudflare.F(true),
			IsRobotsTXTManaged:         cloudflare.F(false),
			JsdAPIResultsEnabled:       cloudflare.F(true),
			SiteInsightsSharingEnabled: cloudflare.F(true),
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

func TestBotManagementGet(t *testing.T) {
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
	_, err := client.BotManagement.Get(context.TODO(), bot_management.BotManagementGetParams{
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
