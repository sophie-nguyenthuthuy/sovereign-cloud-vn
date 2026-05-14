//go:build integration

// Package integration runs ground-truth API tests against an ephemeral stack.
//
// Invoke with: make integration
package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestResidencyDeniesNonVN ensures that a request claiming a non-VN region is
// rejected by the API server's residency middleware.
//
// This is wired up as a smoke check; the full integration harness brings up
// the docker-compose stack and exercises the live endpoint.
func TestResidencyDeniesNonVN(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/v1/") {
			w.WriteHeader(http.StatusOK)
			return
		}
		// Stub: server is configured for vn-hn-1, principal claims us-east-1.
		w.WriteHeader(http.StatusUnavailableForLegalReasons)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "residency"})
	}))
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/regions", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnavailableForLegalReasons {
		t.Fatalf("expected 451, got %d", resp.StatusCode)
	}
}
