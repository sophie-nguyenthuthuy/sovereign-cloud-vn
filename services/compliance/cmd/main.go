// Compliance service entrypoint.
package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/scvn/sovereign-cloud-vn/services/compliance/internal/residency"
)

func main() {
	log.Logger = zerolog.New(os.Stderr).With().Timestamp().Str("service", "compliance").Logger()

	r := chi.NewRouter()
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// Admission webhook: POST /v1/admission/placement
	r.Post("/v1/admission/placement", func(w http.ResponseWriter, r *http.Request) {
		var req residency.PlacementRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		d := residency.ReviewPlacement(req)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(d)
	})

	addr := os.Getenv("SCVN_COMPLIANCE_HTTP_ADDR")
	if addr == "" {
		addr = ":8082"
	}
	srv := &http.Server{Addr: addr, Handler: r, ReadHeaderTimeout: 10 * time.Second}
	log.Info().Str("addr", addr).Msg("compliance listening")
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal().Err(err).Msg("listen")
	}
}
