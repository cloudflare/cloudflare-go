package email_sending_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/cloudflare-go/v7/email_sending"
	"github.com/cloudflare/cloudflare-go/v7/option"
)

func decodeScope(t *testing.T, data string, v any) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("decoding %s panicked: %v", data, r)
		}
	}()
	if err := json.Unmarshal([]byte(data), v); err != nil {
		t.Fatalf("decoding %s: %v", data, err)
	}
}

func TestSuppressionScopeUnmarshal(t *testing.T) {
	t.Run("SuppressionListResponseScope", func(t *testing.T) {
		var acct, domain email_sending.SuppressionListResponseScope
		decodeScope(t, `{"type":"account"}`, &acct)
		decodeScope(t, `{"type":"sending_domain","value":"mail.example.com"}`, &domain)
		if acct.Type != email_sending.SuppressionListResponseScopeTypeTypeAccount {
			t.Errorf("Type = %q, want %q", acct.Type, "account")
		}
		if domain.Type != "sending_domain" || domain.Value != "mail.example.com" {
			t.Errorf("got (%q, %q), want (%q, %q)", domain.Type, domain.Value, "sending_domain", "mail.example.com")
		}
	})

	t.Run("SuppressionNewResponseScope", func(t *testing.T) {
		var acct, domain email_sending.SuppressionNewResponseScope
		decodeScope(t, `{"type":"account"}`, &acct)
		decodeScope(t, `{"type":"sending_domain","value":"mail.example.com"}`, &domain)
		if acct.Type != email_sending.SuppressionNewResponseScopeTypeTypeAccount {
			t.Errorf("Type = %q, want %q", acct.Type, "account")
		}
		if domain.Value != "mail.example.com" {
			t.Errorf("Value = %q, want %q", domain.Value, "mail.example.com")
		}
	})

	t.Run("SuppressionDeleteResponseScope", func(t *testing.T) {
		var acct email_sending.SuppressionDeleteResponseScope
		decodeScope(t, `{"type":"account"}`, &acct)
		if acct.Type != email_sending.SuppressionDeleteResponseScopeTypeTypeAccount {
			t.Errorf("Type = %q, want %q", acct.Type, "account")
		}
	})

	t.Run("SuppressionEditResponseScope", func(t *testing.T) {
		var acct email_sending.SuppressionEditResponseScope
		decodeScope(t, `{"type":"account"}`, &acct)
		if acct.Type != email_sending.SuppressionEditResponseScopeTypeTypeAccount {
			t.Errorf("Type = %q, want %q", acct.Type, "account")
		}
	})

	t.Run("SuppressionGetResponseScope", func(t *testing.T) {
		var acct email_sending.SuppressionGetResponseScope
		decodeScope(t, `{"type":"account"}`, &acct)
		if acct.Type != email_sending.SuppressionGetResponseScopeTypeTypeAccount {
			t.Errorf("Type = %q, want %q", acct.Type, "account")
		}
	})

	t.Run("SuppressionImportResponseItemsScope", func(t *testing.T) {
		var acct email_sending.SuppressionImportResponseItemsScope
		decodeScope(t, `{"type":"account"}`, &acct)
		if acct.Type != email_sending.SuppressionImportResponseItemsScopeTypeTypeAccount {
			t.Errorf("Type = %q, want %q", acct.Type, "account")
		}
	})
}

func TestSuppressionServiceListAccountScope(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{
			"success": true, "errors": [], "messages": [],
			"result": [{
				"id": "00000000-0000-0000-0000-000000000001",
				"email": "recipient@example.com",
				"created_at": "2026-12-03T00:00:00Z",
				"expires_at": null, "note": null, "reason": "manual",
				"read_only": false, "scope": {"type": "account"}
			}],
			"result_info": {"count": 1, "per_page": 1, "next_cursor": null}
		}`)
	}))
	defer server.Close()

	client := email_sending.NewSuppressionService(
		option.WithBaseURL(server.URL+"/"),
		option.WithAPIToken("fake-local-token"),
	)
	params := email_sending.SuppressionListParams{}
	params.AccountID.Value, params.AccountID.Present = "fixture", true
	params.PerPage.Value, params.PerPage.Present = 1, true

	page, err := client.List(context.Background(), params)
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(page.Result) != 1 {
		t.Fatalf("len(Result) = %d, want 1", len(page.Result))
	}
	if got := page.Result[0].Scope.Type; got != email_sending.SuppressionListResponseScopeTypeTypeAccount {
		t.Errorf("Scope.Type = %q, want %q", got, "account")
	}
}
