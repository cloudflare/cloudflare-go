package requestconfig

import (
	"net/http"
	"testing"
	"time"
)

func TestRetryAfterHTTPDateFormats(t *testing.T) {
	future := time.Now().Add(time.Hour).UTC()

	tests := []struct {
		name  string
		value string
	}{
		{name: "IMF-fixdate", value: future.Format(http.TimeFormat)},
		{name: "RFC 850", value: future.Format("Monday, 02-Jan-06 15:04:05 GMT")},
		{name: "ANSI C", value: future.Format("Mon Jan _2 15:04:05 2006")},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res := &http.Response{Header: http.Header{
				"Retry-After": []string{test.value},
			}}
			delay, ok := parseRetryAfterHeader(res)
			if !ok {
				t.Fatalf("valid HTTP-date Retry-After %q was not parsed", test.value)
			}
			if delay <= 0 {
				t.Fatalf("Retry-After delay = %v, want positive", delay)
			}
		})
	}
}
