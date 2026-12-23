package scraper

import (
	"context"
	"crypto/tls"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMissAVRequiresTrustedCertificate(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("request reached server with an untrusted certificate")
	}))
	defer server.Close()

	_, err := FetchMissAVHTML(t.Context(), server.URL+"?trial=private")
	var certErr *tls.CertificateVerificationError
	if !errors.As(err, &certErr) || strings.Contains(err.Error(), "private") {
		t.Fatalf("expected a certificate error without query parameters, got %v", err)
	}
}

func TestFetchHTMLWithRetryHonorsContextDuringBackoff(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "try again", http.StatusInternalServerError)
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	started := time.Now()
	_, err := NewHTMLClient().FetchHTMLWithRetry(ctx, server.URL, 3)
	if err == nil {
		t.Fatal("FetchHTMLWithRetry() error = nil, want context cancellation")
	}
	if !strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
		t.Fatalf("FetchHTMLWithRetry() error = %q, want deadline exceeded", err)
	}
	if elapsed := time.Since(started); elapsed > 500*time.Millisecond {
		t.Fatalf("FetchHTMLWithRetry() took %s, context did not stop retry backoff", elapsed)
	}
}
