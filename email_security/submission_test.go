// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package email_security_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/email_security"
	"github.com/cloudflare/cloudflare-go/v7/internal/testutil"
	"github.com/cloudflare/cloudflare-go/v7/option"
)

func TestSubmissionNew(t *testing.T) {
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
	_, err := client.EmailSecurity.Submissions.New(context.TODO(), email_security.SubmissionNewParams{
		AccountID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
		Body: email_security.SubmissionNewParamsBodyReclassification{
			Messages: cloudflare.F([]email_security.SubmissionNewParamsBodyReclassificationMessage{{
				AlertID:               cloudflare.F("alert_id"),
				ExpectedDisposition:   cloudflare.F(email_security.SubmissionNewParamsBodyReclassificationMessagesExpectedDispositionMalicious),
				EscalatedSubmissionID: cloudflare.F("escalated_submission_id"),
			}}),
			Type: cloudflare.F(email_security.SubmissionNewParamsBodyReclassificationTypeReclassification),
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

func TestSubmissionListWithOptionalParams(t *testing.T) {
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
	_, err := client.EmailSecurity.Submissions.List(context.TODO(), email_security.SubmissionListParams{
		AccountID:            cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
		Direction:            cloudflare.F(email_security.SubmissionListParamsDirectionAsc),
		End:                  cloudflare.F(time.Now()),
		EscalatedFromUser:    cloudflare.F(true),
		Order:                cloudflare.F(email_security.SubmissionListParamsOrderSubmissionID),
		OriginalDisposition:  cloudflare.F(email_security.SubmissionListParamsOriginalDispositionMalicious),
		OutcomeDisposition:   cloudflare.F(email_security.SubmissionListParamsOutcomeDispositionMalicious),
		Page:                 cloudflare.F(int64(1)),
		PerPage:              cloudflare.F(int64(20)),
		Query:                cloudflare.F("query"),
		RequestedDisposition: cloudflare.F(email_security.SubmissionListParamsRequestedDispositionMalicious),
		Start:                cloudflare.F(time.Now()),
		Status:               cloudflare.F("status"),
		SubmissionID:         cloudflare.F("submission_id"),
		Type:                 cloudflare.F(email_security.SubmissionListParamsTypeTeam),
	})
	if err != nil {
		var apierr *cloudflare.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
