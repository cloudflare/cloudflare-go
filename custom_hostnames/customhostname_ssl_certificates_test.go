package custom_hostnames_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/cloudflare/cloudflare-go/v7/custom_hostnames"
)

const customHostnameSSLCertificatesPayload = `{
	"id": "0d89c70d-ad9f-4843-b99f-6cc0252067e9",
	"hostname": "app.example.com",
	"status": "active",
	"ssl": {
		"id": "f174e90a-3a9e-4c4b-9e6a-1b2c3d4e5f60",
		"type": "dv",
		"method": "txt",
		"status": "active",
		"bundle_method": "ubiquitous",
		"certificate_authority": "google",
		"certificates": [
			{
				"id": "cert-ecdsa-1",
				"issuer": "GoogleTrustServices",
				"serial_number": "1234567890abcdef",
				"signature": "ECDSAWithSHA256",
				"fingerprint_sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
				"issued_on": "2026-01-01T00:00:00Z",
				"expires_on": "2026-04-01T00:00:00Z",
				"uploaded_on": "2026-01-01T00:05:00Z"
			},
			{
				"id": "cert-rsa-2",
				"issuer": "CloudflareInc",
				"serial_number": "fedcba0987654321",
				"signature": "SHA256WithRSA",
				"fingerprint_sha256": "cf23df2207d99a74fbe169e3eba035e633b65d9471040e20aed93764f569faa8",
				"issued_on": "2026-01-02T00:00:00Z",
				"expires_on": "2026-04-02T00:00:00Z",
				"uploaded_on": "2026-01-02T00:05:00Z"
			}
		]
	}
}`

func TestCustomHostnameSSLCertificatesUnmarshal(t *testing.T) {
	wantIssued0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	wantExpires0 := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	wantUploaded0 := time.Date(2026, 1, 1, 0, 5, 0, 0, time.UTC)

	t.Run("CustomHostnameGetResponse", func(t *testing.T) {
		var res custom_hostnames.CustomHostnameGetResponse
		if err := json.Unmarshal([]byte(customHostnameSSLCertificatesPayload), &res); err != nil {
			t.Fatalf("json.Unmarshal failed: %v", err)
		}
		if len(res.SSL.Certificates) != 2 {
			t.Fatalf("got %d certificates, want 2", len(res.SSL.Certificates))
		}
		cert := res.SSL.Certificates[0]
		if cert.ID != "cert-ecdsa-1" {
			t.Errorf("ID = %q, want %q", cert.ID, "cert-ecdsa-1")
		}
		if cert.Issuer != "GoogleTrustServices" {
			t.Errorf("Issuer = %q, want %q", cert.Issuer, "GoogleTrustServices")
		}
		if cert.SerialNumber != "1234567890abcdef" {
			t.Errorf("SerialNumber = %q, want %q", cert.SerialNumber, "1234567890abcdef")
		}
		if cert.Signature != "ECDSAWithSHA256" {
			t.Errorf("Signature = %q, want %q", cert.Signature, "ECDSAWithSHA256")
		}
		if cert.FingerprintSha256 != "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855" {
			t.Errorf("FingerprintSha256 = %q, want expected sha256", cert.FingerprintSha256)
		}
		if !cert.IssuedOn.Equal(wantIssued0) {
			t.Errorf("IssuedOn = %v, want %v", cert.IssuedOn, wantIssued0)
		}
		if !cert.ExpiresOn.Equal(wantExpires0) {
			t.Errorf("ExpiresOn = %v, want %v", cert.ExpiresOn, wantExpires0)
		}
		if !cert.UploadedOn.Equal(wantUploaded0) {
			t.Errorf("UploadedOn = %v, want %v", cert.UploadedOn, wantUploaded0)
		}
		if cert.JSON.RawJSON() == "" {
			t.Errorf("expected cert.JSON.RawJSON() to be populated")
		}
	})

	t.Run("CustomHostnameListResponse", func(t *testing.T) {
		var res custom_hostnames.CustomHostnameListResponse
		if err := json.Unmarshal([]byte(customHostnameSSLCertificatesPayload), &res); err != nil {
			t.Fatalf("json.Unmarshal failed: %v", err)
		}
		if len(res.SSL.Certificates) != 2 {
			t.Fatalf("got %d certificates, want 2", len(res.SSL.Certificates))
		}
		if res.SSL.Certificates[1].Issuer != "CloudflareInc" {
			t.Errorf("Certificates[1].Issuer = %q, want %q", res.SSL.Certificates[1].Issuer, "CloudflareInc")
		}
	})

	t.Run("CustomHostnameNewResponse", func(t *testing.T) {
		var res custom_hostnames.CustomHostnameNewResponse
		if err := json.Unmarshal([]byte(customHostnameSSLCertificatesPayload), &res); err != nil {
			t.Fatalf("json.Unmarshal failed: %v", err)
		}
		if len(res.SSL.Certificates) != 2 {
			t.Fatalf("got %d certificates, want 2", len(res.SSL.Certificates))
		}
		if res.SSL.Certificates[0].SerialNumber != "1234567890abcdef" {
			t.Errorf("Certificates[0].SerialNumber = %q, want %q", res.SSL.Certificates[0].SerialNumber, "1234567890abcdef")
		}
	})

	t.Run("CustomHostnameEditResponse", func(t *testing.T) {
		var res custom_hostnames.CustomHostnameEditResponse
		if err := json.Unmarshal([]byte(customHostnameSSLCertificatesPayload), &res); err != nil {
			t.Fatalf("json.Unmarshal failed: %v", err)
		}
		if len(res.SSL.Certificates) != 2 {
			t.Fatalf("got %d certificates, want 2", len(res.SSL.Certificates))
		}
		if res.SSL.Certificates[0].Signature != "ECDSAWithSHA256" {
			t.Errorf("Certificates[0].Signature = %q, want %q", res.SSL.Certificates[0].Signature, "ECDSAWithSHA256")
		}
	})

	t.Run("CertificatePackCertificateUpdateResponse", func(t *testing.T) {
		var res custom_hostnames.CertificatePackCertificateUpdateResponse
		if err := json.Unmarshal([]byte(customHostnameSSLCertificatesPayload), &res); err != nil {
			t.Fatalf("json.Unmarshal failed: %v", err)
		}
		if len(res.SSL.Certificates) != 2 {
			t.Fatalf("got %d certificates, want 2", len(res.SSL.Certificates))
		}
		if res.SSL.Certificates[1].ID != "cert-rsa-2" {
			t.Errorf("Certificates[1].ID = %q, want %q", res.SSL.Certificates[1].ID, "cert-rsa-2")
		}
	})
}
