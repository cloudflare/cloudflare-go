// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package ai_search_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/ai_search"
	"github.com/cloudflare/cloudflare-go/v7/internal/testutil"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/cloudflare/cloudflare-go/v7/shared"
)

func TestInstanceNewWithOptionalParams(t *testing.T) {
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
	_, err := client.AISearch.Instances.New(context.TODO(), ai_search.InstanceNewParams{
		AccountID:      cloudflare.F("c3dc5f0b34a14ff8e1b3ec04895e1b22"),
		ID:             cloudflare.F("my-ai-search"),
		AIGatewayID:    cloudflare.F("ai_gateway_id"),
		AISearchModel:  cloudflare.F("ai_search_model"),
		Cache:          cloudflare.F(true),
		CacheThreshold: cloudflare.F(ai_search.InstanceNewParamsCacheThresholdSuperStrictMatch),
		CacheTTL:       cloudflare.F(ai_search.InstanceNewParamsCacheTTL600),
		Chunk:          cloudflare.F(true),
		ChunkOverlap:   cloudflare.F(int64(0)),
		ChunkSize:      cloudflare.F(int64(64)),
		CustomMetadata: cloudflare.F([]ai_search.InstanceNewParamsCustomMetadata{{
			DataType:  cloudflare.F(ai_search.InstanceNewParamsCustomMetadataDataTypeText),
			FieldName: cloudflare.F("x"),
		}}),
		EmbeddingModel:      cloudflare.F("embedding_model"),
		FusionMethod:        cloudflare.F(ai_search.InstanceNewParamsFusionMethodMax),
		HybridSearchEnabled: cloudflare.F(true),
		IndexMethod: cloudflare.F(ai_search.InstanceNewParamsIndexMethod{
			Keyword: cloudflare.F(true),
			Vector:  cloudflare.F(true),
		}),
		IndexingOptions: cloudflare.F(ai_search.InstanceNewParamsIndexingOptions{
			FileSummary:      cloudflare.F(true),
			KeywordTokenizer: cloudflare.F(ai_search.InstanceNewParamsIndexingOptionsKeywordTokenizerPorter),
			UseOCR:           cloudflare.F(true),
		}),
		MaxNumResults: cloudflare.F(int64(1)),
		Metadata: cloudflare.F(ai_search.InstanceNewParamsMetadata{
			CreatedFromAISearchWizard: cloudflare.F(true),
			CreatedFromEmdashPlugin: cloudflare.F(ai_search.InstanceNewParamsMetadataCreatedFromEmdashPlugin{
				Type:    cloudflare.F(ai_search.InstanceNewParamsMetadataCreatedFromEmdashPluginTypeNative),
				Version: cloudflare.F("version"),
			}),
			WorkerDomain: cloudflare.F("worker_domain"),
		}),
		PublicEndpointParams: cloudflare.F(ai_search.InstanceNewParamsPublicEndpointParams{
			AuthorizedHosts: cloudflare.F([]string{"string"}),
			ChatCompletionsEndpoint: cloudflare.F(ai_search.InstanceNewParamsPublicEndpointParamsChatCompletionsEndpoint{
				Disabled: cloudflare.F(true),
			}),
			CustomDomains:        cloudflare.F([]string{"search.example.com"}),
			DefaultDomainEnabled: cloudflare.F(true),
			Enabled:              cloudflare.F(true),
			Mcp: cloudflare.F(ai_search.InstanceNewParamsPublicEndpointParamsMcp{
				Description: cloudflare.F("description"),
				Disabled:    cloudflare.F(true),
			}),
			RateLimit: cloudflare.F(ai_search.InstanceNewParamsPublicEndpointParamsRateLimit{
				PeriodMs:  cloudflare.F(int64(60000)),
				Requests:  cloudflare.F(int64(1)),
				Technique: cloudflare.F(ai_search.InstanceNewParamsPublicEndpointParamsRateLimitTechniqueFixed),
			}),
			SearchEndpoint: cloudflare.F(ai_search.InstanceNewParamsPublicEndpointParamsSearchEndpoint{
				Disabled: cloudflare.F(true),
			}),
		}),
		Reranking:      cloudflare.F(true),
		RerankingModel: cloudflare.F("reranking_model"),
		RetrievalOptions: cloudflare.F(ai_search.InstanceNewParamsRetrievalOptions{
			BoostBy: cloudflare.F([]ai_search.InstanceNewParamsRetrievalOptionsBoostBy{{
				Field:     cloudflare.F("timestamp"),
				Direction: cloudflare.F(ai_search.InstanceNewParamsRetrievalOptionsBoostByDirectionDesc),
			}}),
			KeywordMatchMode: cloudflare.F(ai_search.InstanceNewParamsRetrievalOptionsKeywordMatchModeAnd),
		}),
		RewriteModel:   cloudflare.F("rewrite_model"),
		RewriteQuery:   cloudflare.F(true),
		ScoreThreshold: cloudflare.F(0.000000),
		Source:         cloudflare.F("source"),
		SourceParams: cloudflare.F(ai_search.InstanceNewParamsSourceParams{
			D1: cloudflare.F(ai_search.InstanceNewParamsSourceParamsD1{
				Query:    cloudflare.F("x"),
				Template: cloudflare.F(ai_search.InstanceNewParamsSourceParamsD1TemplateLabelled),
			}),
			ExcludeItems:   cloudflare.F([]string{"/admin/**", "/private/**", "**\\temp\\**"}),
			IncludeItems:   cloudflare.F([]string{"/blog/**", "/docs/**/*.html", "**\\blog\\**.html"}),
			Prefix:         cloudflare.F("prefix"),
			R2Jurisdiction: cloudflare.F("r2_jurisdiction"),
			WebCrawler: cloudflare.F(ai_search.InstanceNewParamsSourceParamsWebCrawler{
				DiscoverOptions: cloudflare.F(ai_search.InstanceNewParamsSourceParamsWebCrawlerDiscoverOptions{
					Depth:                cloudflare.F(5.000000),
					IncludeExternalLinks: cloudflare.F(false),
					IncludeSubdomains:    cloudflare.F(false),
					Limit:                cloudflare.F(10000.000000),
					MaxAge:               cloudflare.F(86400.000000),
					Source:               cloudflare.F(ai_search.InstanceNewParamsSourceParamsWebCrawlerDiscoverOptionsSourceAll),
				}),
				ParseOptions: cloudflare.F(ai_search.InstanceNewParamsSourceParamsWebCrawlerParseOptions{
					BrowserRenderingWaitUntil: cloudflare.F(ai_search.InstanceNewParamsSourceParamsWebCrawlerParseOptionsBrowserRenderingWaitUntilLoad),
					ContentSelector: cloudflare.F([]ai_search.InstanceNewParamsSourceParamsWebCrawlerParseOptionsContentSelector{{
						Path:     cloudflare.F("**/blog/**"),
						Selector: cloudflare.F("article div.post-body"),
					}, {
						Path:     cloudflare.F("**/docs/**"),
						Selector: cloudflare.F("main"),
					}}),
					IncludeHeaders: cloudflare.F(map[string]string{
						"cache-control": "no-cache, no-store",
					}),
					IncludeImages:       cloudflare.F(true),
					SpecificSitemaps:    cloudflare.F([]string{"https://example.com/sitemap.xml", "https://example.com/blog-sitemap.xml"}),
					UseBrowserRendering: cloudflare.F(true),
				}),
				ParseType: cloudflare.F(ai_search.InstanceNewParamsSourceParamsWebCrawlerParseTypeSitemap),
			}),
		}),
		SyncInterval: cloudflare.F(ai_search.InstanceNewParamsSyncInterval900),
		TokenID:      cloudflare.F("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
		Type:         cloudflare.F(ai_search.InstanceNewParamsTypeR2),
	})
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestInstanceUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.AISearch.Instances.Update(
		context.TODO(),
		"my-ai-search",
		ai_search.InstanceUpdateParams{
			AccountID:      cloudflare.F("c3dc5f0b34a14ff8e1b3ec04895e1b22"),
			AIGatewayID:    cloudflare.F("ai_gateway_id"),
			AISearchModel:  cloudflare.F("ai_search_model"),
			Cache:          cloudflare.F(true),
			CacheThreshold: cloudflare.F(ai_search.InstanceUpdateParamsCacheThresholdSuperStrictMatch),
			CacheTTL:       cloudflare.F(ai_search.InstanceUpdateParamsCacheTTL600),
			Chunk:          cloudflare.F(true),
			ChunkOverlap:   cloudflare.F(int64(0)),
			ChunkSize:      cloudflare.F(int64(64)),
			CustomMetadata: cloudflare.F([]ai_search.InstanceUpdateParamsCustomMetadata{{
				DataType:  cloudflare.F(ai_search.InstanceUpdateParamsCustomMetadataDataTypeText),
				FieldName: cloudflare.F("x"),
			}}),
			EmbeddingModel: cloudflare.F("embedding_model"),
			FusionMethod:   cloudflare.F(ai_search.InstanceUpdateParamsFusionMethodMax),
			IndexMethod: cloudflare.F(ai_search.InstanceUpdateParamsIndexMethod{
				Keyword: cloudflare.F(true),
				Vector:  cloudflare.F(true),
			}),
			IndexingOptions: cloudflare.F(ai_search.InstanceUpdateParamsIndexingOptions{
				FileSummary:      cloudflare.F(true),
				KeywordTokenizer: cloudflare.F(ai_search.InstanceUpdateParamsIndexingOptionsKeywordTokenizerPorter),
				UseOCR:           cloudflare.F(true),
			}),
			MaxNumResults: cloudflare.F(int64(1)),
			Metadata: cloudflare.F(ai_search.InstanceUpdateParamsMetadata{
				CreatedFromAISearchWizard: cloudflare.F(true),
				CreatedFromEmdashPlugin: cloudflare.F(ai_search.InstanceUpdateParamsMetadataCreatedFromEmdashPlugin{
					Type:    cloudflare.F(ai_search.InstanceUpdateParamsMetadataCreatedFromEmdashPluginTypeNative),
					Version: cloudflare.F("version"),
				}),
				WorkerDomain: cloudflare.F("worker_domain"),
			}),
			Paused: cloudflare.F(true),
			PublicEndpointParams: cloudflare.F(ai_search.InstanceUpdateParamsPublicEndpointParams{
				AuthorizedHosts: cloudflare.F([]string{"string"}),
				ChatCompletionsEndpoint: cloudflare.F(ai_search.InstanceUpdateParamsPublicEndpointParamsChatCompletionsEndpoint{
					Disabled: cloudflare.F(true),
				}),
				CustomDomains:        cloudflare.F([]string{"search.example.com"}),
				DefaultDomainEnabled: cloudflare.F(true),
				Enabled:              cloudflare.F(true),
				Mcp: cloudflare.F(ai_search.InstanceUpdateParamsPublicEndpointParamsMcp{
					Description: cloudflare.F("description"),
					Disabled:    cloudflare.F(true),
				}),
				RateLimit: cloudflare.F(ai_search.InstanceUpdateParamsPublicEndpointParamsRateLimit{
					PeriodMs:  cloudflare.F(int64(60000)),
					Requests:  cloudflare.F(int64(1)),
					Technique: cloudflare.F(ai_search.InstanceUpdateParamsPublicEndpointParamsRateLimitTechniqueFixed),
				}),
				SearchEndpoint: cloudflare.F(ai_search.InstanceUpdateParamsPublicEndpointParamsSearchEndpoint{
					Disabled: cloudflare.F(true),
				}),
			}),
			Reranking:      cloudflare.F(true),
			RerankingModel: cloudflare.F("reranking_model"),
			RetrievalOptions: cloudflare.F(ai_search.InstanceUpdateParamsRetrievalOptions{
				BoostBy: cloudflare.F([]ai_search.InstanceUpdateParamsRetrievalOptionsBoostBy{{
					Field:     cloudflare.F("timestamp"),
					Direction: cloudflare.F(ai_search.InstanceUpdateParamsRetrievalOptionsBoostByDirectionDesc),
				}}),
				KeywordMatchMode: cloudflare.F(ai_search.InstanceUpdateParamsRetrievalOptionsKeywordMatchModeAnd),
			}),
			RewriteModel:   cloudflare.F("rewrite_model"),
			RewriteQuery:   cloudflare.F(true),
			ScoreThreshold: cloudflare.F(0.000000),
			Source:         cloudflare.F("source"),
			SourceParams: cloudflare.F(ai_search.InstanceUpdateParamsSourceParams{
				D1: cloudflare.F(ai_search.InstanceUpdateParamsSourceParamsD1{
					Query:    cloudflare.F("x"),
					Template: cloudflare.F(ai_search.InstanceUpdateParamsSourceParamsD1TemplateLabelled),
				}),
				ExcludeItems:   cloudflare.F([]string{"/admin/**", "/private/**", "**\\temp\\**"}),
				IncludeItems:   cloudflare.F([]string{"/blog/**", "/docs/**/*.html", "**\\blog\\**.html"}),
				Prefix:         cloudflare.F("prefix"),
				R2Jurisdiction: cloudflare.F("r2_jurisdiction"),
				WebCrawler: cloudflare.F(ai_search.InstanceUpdateParamsSourceParamsWebCrawler{
					DiscoverOptions: cloudflare.F(ai_search.InstanceUpdateParamsSourceParamsWebCrawlerDiscoverOptions{
						Depth:                cloudflare.F(5.000000),
						IncludeExternalLinks: cloudflare.F(false),
						IncludeSubdomains:    cloudflare.F(false),
						Limit:                cloudflare.F(10000.000000),
						MaxAge:               cloudflare.F(86400.000000),
						Source:               cloudflare.F(ai_search.InstanceUpdateParamsSourceParamsWebCrawlerDiscoverOptionsSourceAll),
					}),
					ParseOptions: cloudflare.F(ai_search.InstanceUpdateParamsSourceParamsWebCrawlerParseOptions{
						BrowserRenderingWaitUntil: cloudflare.F(ai_search.InstanceUpdateParamsSourceParamsWebCrawlerParseOptionsBrowserRenderingWaitUntilLoad),
						ContentSelector: cloudflare.F([]ai_search.InstanceUpdateParamsSourceParamsWebCrawlerParseOptionsContentSelector{{
							Path:     cloudflare.F("**/blog/**"),
							Selector: cloudflare.F("article div.post-body"),
						}, {
							Path:     cloudflare.F("**/docs/**"),
							Selector: cloudflare.F("main"),
						}}),
						IncludeHeaders: cloudflare.F(map[string]string{
							"cache-control": "no-cache, no-store",
						}),
						IncludeImages:       cloudflare.F(true),
						SpecificSitemaps:    cloudflare.F([]string{"https://example.com/sitemap.xml", "https://example.com/blog-sitemap.xml"}),
						UseBrowserRendering: cloudflare.F(true),
					}),
					ParseType: cloudflare.F(ai_search.InstanceUpdateParamsSourceParamsWebCrawlerParseTypeSitemap),
				}),
			}),
			Summarization:                  cloudflare.F(true),
			SummarizationModel:             cloudflare.F("summarization_model"),
			SyncInterval:                   cloudflare.F(ai_search.InstanceUpdateParamsSyncInterval900),
			SystemPromptAISearch:           cloudflare.F("system_prompt_ai_search"),
			SystemPromptIndexSummarization: cloudflare.F("system_prompt_index_summarization"),
			SystemPromptRewriteQuery:       cloudflare.F("system_prompt_rewrite_query"),
			TokenID:                        cloudflare.F("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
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

func TestInstanceListWithOptionalParams(t *testing.T) {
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
	_, err := client.AISearch.Instances.List(context.TODO(), ai_search.InstanceListParams{
		AccountID:        cloudflare.F("c3dc5f0b34a14ff8e1b3ec04895e1b22"),
		Hostname:         cloudflare.F("x"),
		Namespace:        cloudflare.F("namespace"),
		OrderBy:          cloudflare.F(ai_search.InstanceListParamsOrderByCreatedAt),
		OrderByDirection: cloudflare.F(ai_search.InstanceListParamsOrderByDirectionAsc),
		Page:             cloudflare.F(int64(1)),
		PerPage:          cloudflare.F(int64(20)),
		Search:           cloudflare.F("search"),
	})
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestInstanceDelete(t *testing.T) {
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
	_, err := client.AISearch.Instances.Delete(
		context.TODO(),
		"my-ai-search",
		ai_search.InstanceDeleteParams{
			AccountID: cloudflare.F("c3dc5f0b34a14ff8e1b3ec04895e1b22"),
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

func TestInstanceChatCompletionsWithOptionalParams(t *testing.T) {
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
	_, err := client.AISearch.Instances.ChatCompletions(
		context.TODO(),
		"my-ai-search",
		ai_search.InstanceChatCompletionsParams{
			AccountID: cloudflare.F("c3dc5f0b34a14ff8e1b3ec04895e1b22"),
			Messages: cloudflare.F([]ai_search.InstanceChatCompletionsParamsMessage{{
				Content: cloudflare.F[ai_search.InstanceChatCompletionsParamsMessagesContentUnion](shared.UnionString("string")),
				Role:    cloudflare.F(ai_search.InstanceChatCompletionsParamsMessagesRoleSystem),
			}}),
			AISearchOptions: cloudflare.F(ai_search.InstanceChatCompletionsParamsAISearchOptions{
				Cache: cloudflare.F(ai_search.InstanceChatCompletionsParamsAISearchOptionsCache{
					CacheThreshold: cloudflare.F(ai_search.InstanceChatCompletionsParamsAISearchOptionsCacheCacheThresholdSuperStrictMatch),
					Enabled:        cloudflare.F(true),
				}),
				CustomMetadata: cloudflare.F(map[string]ai_search.InstanceChatCompletionsParamsAISearchOptionsCustomMetadataUnion{
					"test":    shared.UnionBool(true),
					"user_id": shared.UnionString("user-123"),
				}),
				QueryRewrite: cloudflare.F(ai_search.InstanceChatCompletionsParamsAISearchOptionsQueryRewrite{
					Enabled:       cloudflare.F(true),
					Model:         cloudflare.F("model"),
					RewritePrompt: cloudflare.F("rewrite_prompt"),
				}),
				Reranking: cloudflare.F(ai_search.InstanceChatCompletionsParamsAISearchOptionsReranking{
					Enabled:        cloudflare.F(true),
					MatchThreshold: cloudflare.F(0.000000),
					Model:          cloudflare.F("model"),
				}),
				Retrieval: cloudflare.F(ai_search.InstanceChatCompletionsParamsAISearchOptionsRetrieval{
					BoostBy: cloudflare.F([]ai_search.InstanceChatCompletionsParamsAISearchOptionsRetrievalBoostBy{{
						Field:     cloudflare.F("timestamp"),
						Direction: cloudflare.F(ai_search.InstanceChatCompletionsParamsAISearchOptionsRetrievalBoostByDirectionDesc),
					}}),
					ContextExpansion: cloudflare.F(int64(0)),
					Filters: cloudflare.F(map[string]interface{}{
						"foo": "bar",
					}),
					FusionMethod:     cloudflare.F(ai_search.InstanceChatCompletionsParamsAISearchOptionsRetrievalFusionMethodMax),
					KeywordMatchMode: cloudflare.F(ai_search.InstanceChatCompletionsParamsAISearchOptionsRetrievalKeywordMatchModeAnd),
					MatchThreshold:   cloudflare.F(0.000000),
					MaxNumResults:    cloudflare.F(int64(1)),
					RetrievalType:    cloudflare.F(ai_search.InstanceChatCompletionsParamsAISearchOptionsRetrievalRetrievalTypeVector),
					ReturnOnFailure:  cloudflare.F(true),
				}),
			}),
			Model:  cloudflare.F("model"),
			Stream: cloudflare.F(true),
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

func TestInstanceRead(t *testing.T) {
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
	_, err := client.AISearch.Instances.Read(
		context.TODO(),
		"my-ai-search",
		ai_search.InstanceReadParams{
			AccountID: cloudflare.F("c3dc5f0b34a14ff8e1b3ec04895e1b22"),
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

func TestInstanceSearchWithOptionalParams(t *testing.T) {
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
	_, err := client.AISearch.Instances.Search(
		context.TODO(),
		"my-ai-search",
		ai_search.InstanceSearchParams{
			AccountID: cloudflare.F("c3dc5f0b34a14ff8e1b3ec04895e1b22"),
			AISearchOptions: cloudflare.F(ai_search.InstanceSearchParamsAISearchOptions{
				Cache: cloudflare.F(ai_search.InstanceSearchParamsAISearchOptionsCache{
					CacheThreshold: cloudflare.F(ai_search.InstanceSearchParamsAISearchOptionsCacheCacheThresholdSuperStrictMatch),
					Enabled:        cloudflare.F(true),
				}),
				CustomMetadata: cloudflare.F(map[string]ai_search.InstanceSearchParamsAISearchOptionsCustomMetadataUnion{
					"test":    shared.UnionBool(true),
					"user_id": shared.UnionString("user-123"),
				}),
				QueryRewrite: cloudflare.F(ai_search.InstanceSearchParamsAISearchOptionsQueryRewrite{
					Enabled:       cloudflare.F(true),
					Model:         cloudflare.F("model"),
					RewritePrompt: cloudflare.F("rewrite_prompt"),
				}),
				Reranking: cloudflare.F(ai_search.InstanceSearchParamsAISearchOptionsReranking{
					Enabled:        cloudflare.F(true),
					MatchThreshold: cloudflare.F(0.000000),
					Model:          cloudflare.F("model"),
				}),
				Retrieval: cloudflare.F(ai_search.InstanceSearchParamsAISearchOptionsRetrieval{
					BoostBy: cloudflare.F([]ai_search.InstanceSearchParamsAISearchOptionsRetrievalBoostBy{{
						Field:     cloudflare.F("timestamp"),
						Direction: cloudflare.F(ai_search.InstanceSearchParamsAISearchOptionsRetrievalBoostByDirectionDesc),
					}}),
					ContextExpansion: cloudflare.F(int64(0)),
					Filters: cloudflare.F(map[string]interface{}{
						"foo": "bar",
					}),
					FusionMethod:     cloudflare.F(ai_search.InstanceSearchParamsAISearchOptionsRetrievalFusionMethodMax),
					KeywordMatchMode: cloudflare.F(ai_search.InstanceSearchParamsAISearchOptionsRetrievalKeywordMatchModeAnd),
					MatchThreshold:   cloudflare.F(0.000000),
					MaxNumResults:    cloudflare.F(int64(1)),
					RetrievalType:    cloudflare.F(ai_search.InstanceSearchParamsAISearchOptionsRetrievalRetrievalTypeVector),
					ReturnOnFailure:  cloudflare.F(true),
				}),
			}),
			Messages: cloudflare.F([]ai_search.InstanceSearchParamsMessage{{
				Content: cloudflare.F[ai_search.InstanceSearchParamsMessagesContentUnion](shared.UnionString("string")),
				Role:    cloudflare.F(ai_search.InstanceSearchParamsMessagesRoleSystem),
			}}),
			Query: cloudflare.F("x"),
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

func TestInstanceStats(t *testing.T) {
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
	_, err := client.AISearch.Instances.Stats(
		context.TODO(),
		"my-ai-search",
		ai_search.InstanceStatsParams{
			AccountID: cloudflare.F("c3dc5f0b34a14ff8e1b3ec04895e1b22"),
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
