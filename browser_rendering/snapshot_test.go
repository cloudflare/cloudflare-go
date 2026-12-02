// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package browser_rendering_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/browser_rendering"
	"github.com/cloudflare/cloudflare-go/v7/internal/testutil"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/cloudflare/cloudflare-go/v7/shared"
)

func TestSnapshotNewWithOptionalParams(t *testing.T) {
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
	_, err := client.BrowserRendering.Snapshot.New(context.TODO(), browser_rendering.SnapshotNewParams{
		AccountID: cloudflare.F("account_id"),
		Body: browser_rendering.SnapshotNewParamsBodyObject{
			URL:           cloudflare.F("https://www.example.com/"),
			ActionTimeout: cloudflare.F(120000.000000),
			AddScriptTag: cloudflare.F([]browser_rendering.SnapshotNewParamsBodyObjectAddScriptTag{{
				ID:      cloudflare.F("id"),
				Content: cloudflare.F("content"),
				Type:    cloudflare.F("type"),
				URL:     cloudflare.F("https://example.com"),
			}}),
			AddStyleTag: cloudflare.F([]browser_rendering.SnapshotNewParamsBodyObjectAddStyleTag{{
				Content: cloudflare.F("content"),
				URL:     cloudflare.F("https://example.com"),
			}}),
			AllowRequestPattern: cloudflare.F([]string{"string"}),
			AllowResourceTypes:  cloudflare.F([]browser_rendering.SnapshotNewParamsBodyObjectAllowResourceType{browser_rendering.SnapshotNewParamsBodyObjectAllowResourceTypeDocument}),
			Authenticate: cloudflare.F(browser_rendering.SnapshotNewParamsBodyObjectAuthenticate{
				Password: cloudflare.F("x"),
				Username: cloudflare.F("x"),
			}),
			BestAttempt: cloudflare.F(true),
			Cookies: cloudflare.F([]browser_rendering.SnapshotNewParamsBodyObjectCookie{{
				Name:         cloudflare.F("name"),
				Value:        cloudflare.F("value"),
				Domain:       cloudflare.F("domain"),
				Expires:      cloudflare.F(0.000000),
				HTTPOnly:     cloudflare.F(true),
				PartitionKey: cloudflare.F("partitionKey"),
				Path:         cloudflare.F("path"),
				Priority:     cloudflare.F(browser_rendering.SnapshotNewParamsBodyObjectCookiesPriorityLow),
				SameParty:    cloudflare.F(true),
				SameSite:     cloudflare.F(browser_rendering.SnapshotNewParamsBodyObjectCookiesSameSiteStrict),
				Secure:       cloudflare.F(true),
				SourcePort:   cloudflare.F(0.000000),
				SourceScheme: cloudflare.F(browser_rendering.SnapshotNewParamsBodyObjectCookiesSourceSchemeUnset),
				URL:          cloudflare.F("url"),
			}}),
			CustomAI: cloudflare.F([]browser_rendering.SnapshotNewParamsBodyObjectCustomAI{{
				Model:         cloudflare.F("model"),
				Authorization: cloudflare.F("authorization"),
			}}),
			Elements: cloudflare.F([]browser_rendering.SnapshotNewParamsBodyObjectElement{{
				Selector: cloudflare.F("selector"),
			}}),
			EmulateMediaType:     cloudflare.F("emulateMediaType"),
			ExcludeExternalLinks: cloudflare.F(true),
			Formats:              cloudflare.F([]browser_rendering.SnapshotNewParamsBodyObjectFormat{browser_rendering.SnapshotNewParamsBodyObjectFormatContent, browser_rendering.SnapshotNewParamsBodyObjectFormatScreenshot}),
			GotoOptions: cloudflare.F(browser_rendering.SnapshotNewParamsBodyObjectGotoOptions{
				Referer:        cloudflare.F("referer"),
				ReferrerPolicy: cloudflare.F("referrerPolicy"),
				Timeout:        cloudflare.F(60000.000000),
				WaitUntil:      cloudflare.F[browser_rendering.SnapshotNewParamsBodyObjectGotoOptionsWaitUntilUnion](browser_rendering.SnapshotNewParamsBodyObjectGotoOptionsWaitUntilString(browser_rendering.SnapshotNewParamsBodyObjectGotoOptionsWaitUntilStringLoad)),
			}),
			HTML:            cloudflare.F("html"),
			InterestingOnly: cloudflare.F(true),
			PDFOptions: cloudflare.F(browser_rendering.SnapshotNewParamsBodyObjectPDFOptions{
				DisplayHeaderFooter: cloudflare.F(true),
				FooterTemplate:      cloudflare.F("footerTemplate"),
				Format:              cloudflare.F(browser_rendering.SnapshotNewParamsBodyObjectPDFOptionsFormatLetter),
				HeaderTemplate:      cloudflare.F("headerTemplate"),
				Height:              cloudflare.F[browser_rendering.SnapshotNewParamsBodyObjectPDFOptionsHeightUnion](shared.UnionString("string")),
				Landscape:           cloudflare.F(true),
				Margin: cloudflare.F(browser_rendering.SnapshotNewParamsBodyObjectPDFOptionsMargin{
					Bottom: cloudflare.F[browser_rendering.SnapshotNewParamsBodyObjectPDFOptionsMarginBottomUnion](shared.UnionString("string")),
					Left:   cloudflare.F[browser_rendering.SnapshotNewParamsBodyObjectPDFOptionsMarginLeftUnion](shared.UnionString("string")),
					Right:  cloudflare.F[browser_rendering.SnapshotNewParamsBodyObjectPDFOptionsMarginRightUnion](shared.UnionString("string")),
					Top:    cloudflare.F[browser_rendering.SnapshotNewParamsBodyObjectPDFOptionsMarginTopUnion](shared.UnionString("string")),
				}),
				OmitBackground:    cloudflare.F(true),
				Outline:           cloudflare.F(true),
				PageRanges:        cloudflare.F("pageRanges"),
				PreferCSSPageSize: cloudflare.F(true),
				PrintBackground:   cloudflare.F(true),
				Scale:             cloudflare.F(0.100000),
				Tagged:            cloudflare.F(true),
				Timeout:           cloudflare.F(0.000000),
				Width:             cloudflare.F[browser_rendering.SnapshotNewParamsBodyObjectPDFOptionsWidthUnion](shared.UnionString("string")),
			}),
			Prompt:               cloudflare.F("prompt"),
			RejectRequestPattern: cloudflare.F([]string{"string"}),
			RejectResourceTypes:  cloudflare.F([]browser_rendering.SnapshotNewParamsBodyObjectRejectResourceType{browser_rendering.SnapshotNewParamsBodyObjectRejectResourceTypeDocument}),
			ResponseFormat: cloudflare.F(browser_rendering.SnapshotNewParamsBodyObjectResponseFormat{
				Type: cloudflare.F("type"),
				JsonSchema: cloudflare.F(map[string]interface{}{
					"foo": "bar",
				}),
			}),
			Root: cloudflare.F("root"),
			ScreenshotOptions: cloudflare.F(browser_rendering.SnapshotNewParamsBodyObjectScreenshotOptions{
				CaptureBeyondViewport: cloudflare.F(true),
				Clip: cloudflare.F(browser_rendering.SnapshotNewParamsBodyObjectScreenshotOptionsClip{
					Height: cloudflare.F(0.000000),
					Width:  cloudflare.F(0.000000),
					X:      cloudflare.F(0.000000),
					Y:      cloudflare.F(0.000000),
					Scale:  cloudflare.F(0.000000),
				}),
				FromSurface:      cloudflare.F(true),
				FullPage:         cloudflare.F(true),
				OmitBackground:   cloudflare.F(true),
				OptimizeForSpeed: cloudflare.F(true),
				Quality:          cloudflare.F(0.000000),
				Type:             cloudflare.F(browser_rendering.SnapshotNewParamsBodyObjectScreenshotOptionsTypePNG),
			}),
			ScrollPage: cloudflare.F(true),
			Selector:   cloudflare.F("selector"),
			SetExtraHTTPHeaders: cloudflare.F(map[string]string{
				"foo": "string",
			}),
			SetJavaScriptEnabled: cloudflare.F(true),
			UserAgent:            cloudflare.F("userAgent"),
			Viewport: cloudflare.F(browser_rendering.SnapshotNewParamsBodyObjectViewport{
				Height:            cloudflare.F(0.000000),
				Width:             cloudflare.F(0.000000),
				DeviceScaleFactor: cloudflare.F(0.000000),
				HasTouch:          cloudflare.F(true),
				IsLandscape:       cloudflare.F(true),
				IsMobile:          cloudflare.F(true),
			}),
			VisibleLinksOnly: cloudflare.F(true),
			WaitForSelector: cloudflare.F(browser_rendering.SnapshotNewParamsBodyObjectWaitForSelector{
				Selector: cloudflare.F("selector"),
				Hidden:   cloudflare.F(browser_rendering.SnapshotNewParamsBodyObjectWaitForSelectorHiddenTrue),
				Timeout:  cloudflare.F(120000.000000),
				Visible:  cloudflare.F(browser_rendering.SnapshotNewParamsBodyObjectWaitForSelectorVisibleTrue),
			}),
			WaitForTimeout: cloudflare.F(120000.000000),
		},
		Browser:  cloudflare.F(browser_rendering.SnapshotNewParamsBrowserKitesurf),
		CacheTTL: cloudflare.F(0.000000),
	})
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
