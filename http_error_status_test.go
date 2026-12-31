package chargebee

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDo_FallbackErrorHTTPStatus(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		body     string
		wantCode string
	}{
		{"empty bad request", http.StatusBadRequest, "", "internal_error"},
		{"empty not found", http.StatusNotFound, "", "internal_error"},
		{"misleading body", http.StatusTooManyRequests, "upstream reference 503", "internal_error"},
		{"empty unavailable", http.StatusServiceUnavailable, "", "internal_temporary_error"},
		{"empty gateway timeout", http.StatusGatewayTimeout, "", "gateway_timeout"},
		{"internal server error", http.StatusInternalServerError, "unexpected error", "internal_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				io.WriteString(w, tt.body)
			}))
			defer server.Close()

			req, err := http.NewRequest(http.MethodGet, server.URL, nil)
			if err != nil {
				t.Fatal(err)
			}
			_, err = Do(req, false, &ClientConfig{HTTPClient: server.Client()})
			if err == nil {
				t.Fatal("expected an error")
			}
			wantStatus := fmt.Sprintf("http_status_code: %d,", tt.status)
			if !strings.Contains(err.Error(), wantStatus) || !strings.Contains(err.Error(), "error_code: "+tt.wantCode+",") {
				t.Errorf("want status %d and error code %s, got %v", tt.status, tt.wantCode, err)
			}
		})
	}
}

func TestDo_StructuredErrorUnchanged(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, `{"http_status_code":400,"type":"invalid_request","api_error_code":"invalid_param","message":"Invalid customer ID"}`)
	}))
	defer server.Close()

	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Do(req, false, &ClientConfig{HTTPClient: server.Client()})
	cbErr, ok := err.(*Error)
	if !ok || cbErr.HTTPStatusCode != http.StatusBadRequest || cbErr.APIErrorCode != "invalid_param" || cbErr.Type != InvalidRequestError {
		t.Fatalf("expected structured invalid request error, got %v", err)
	}
}
