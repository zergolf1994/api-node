package handlers

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"api-node/internal/parsers"
)

// Route the probe's HTTPS calls to a local HTTP/2 server, trusting only its certificate.
func testMissAVServer(t *testing.T, handler http.HandlerFunc) *Handler {
	t.Helper()
	s := httptest.NewUnstartedServer(handler)
	s.EnableHTTP2 = true
	s.StartTLS()
	t.Cleanup(s.Close)
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	transport := original.(*http.Transport).Clone()
	roots := x509.NewCertPool()
	roots.AddCert(s.Certificate())
	transport.TLSClientConfig = &tls.Config{RootCAs: roots, ServerName: "example.com"}
	transport.Proxy = nil
	transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, s.Listener.Addr().String())
	}
	http.DefaultTransport = transport
	registry := parsers.NewRegistry()
	registry.Register(parsers.NewMissAVParser())
	return NewHandler(registry)
}

func TestMissAVScraperUsesIsolatedHTTP(t *testing.T) {
	var logs bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logs)
	defer log.SetOutput(previous)
	peers := make(chan string, 2)
	h := testMissAVServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "missav.ai" || r.RequestURI != "/en/demo-001?trial=private" || r.ProtoMajor != 2 {
			t.Errorf("unexpected request %s %s %s", r.Host, r.RequestURI, r.Proto)
		}
		select {
		case peers <- r.RemoteAddr:
		default:
			t.Error("unexpected extra HTTP request")
		}
		w.Header().Set("CF-Cache-Status", "MISS")
		_, _ = w.Write([]byte(`<meta property="og:title" content="DEMO-001 Example">`))
	})
	for range 2 {
		w := httptest.NewRecorder()
		target := url.QueryEscape("https://missav.ai/dm2/th/demo-001?trial=private#watch")
		h.Scraper(w, httptest.NewRequest("GET", "/scraper?url="+target, nil))
		var out struct {
			Success bool
			Data    map[string]any
			URL     string
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil || !out.Success ||
			out.URL != "https://missav.ai/en/demo-001?trial=private" ||
			out.Data["code"] != "demo-001" || out.Data["title"] != "Example" {
			t.Fatal(w.Body.String())
		}
	}
	if len(peers) != 2 || <-peers == <-peers {
		t.Fatal("expected independent connections")
	}
	if strings.Contains(logs.String(), "private") || !strings.Contains(logs.String(), "cf_cache_status=MISS") {
		t.Fatalf("unexpected diagnostics: %s", logs.String())
	}
}

func TestMissAVScraperRejectsChallenge(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusForbidden} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var calls atomic.Int32
			h := testMissAVServer(t, func(w http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				w.Header().Set("Cf-Mitigated", "challenge")
				w.WriteHeader(status)
				_, _ = w.Write([]byte("<title>Just a moment...</title>"))
			})
			w := httptest.NewRecorder()
			h.Scraper(w, httptest.NewRequest("GET", "/scraper?url=https://missav.ai/en/demo-001", nil))
			var out struct {
				Success bool
				Error   string
			}
			if json.Unmarshal(w.Body.Bytes(), &out) != nil || out.Success || out.Error == "" ||
				strings.Contains(out.Error, "browser") || calls.Load() != 1 {
				t.Fatalf("got %d calls and response %s", calls.Load(), w.Body.String())
			}
		})
	}
}

func TestMissAVRemoteKeepsCanonicalIdentity(t *testing.T) {
	support := supportURL("https://missav.ws/dm2/th/demo-001?trial=2#watch")
	if support.Source != "https://missav.ai/dm2/th/demo-001" {
		t.Fatalf("changed duplicate key: %s", support.Source)
	}
	if support.FetchSource != "https://missav.ws/dm2/th/demo-001?trial=2" {
		t.Fatalf("lost fetch host/query: %s", support.FetchSource)
	}
	var calls atomic.Int32
	h := testMissAVServer(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Host != "missav.ws" || r.RequestURI != "/en/demo-001?trial=2" {
			t.Errorf("wrong remote request: %s %s", r.Host, r.RequestURI)
		}
		w.Header().Set("Cf-Mitigated", "challenge")
		w.WriteHeader(http.StatusForbidden)
	})
	_, err := h.scrapeSource(context.Background(), support.Type, support.FetchSource)
	if err == nil || !strings.Contains(err.Error(), "403 Forbidden") ||
		strings.Contains(err.Error(), "browser") || calls.Load() != 1 {
		t.Fatalf("got %d calls, error %v", calls.Load(), err)
	}
}
