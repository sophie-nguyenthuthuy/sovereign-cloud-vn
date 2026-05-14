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

	"github.com/scvn/sovereign-cloud-vn/services/k8s-broker/internal/cluster"
	"github.com/scvn/sovereign-cloud-vn/services/k8s-broker/internal/provisioner"
)

func main() {
	log.Logger = zerolog.New(os.Stderr).With().Timestamp().Str("service", "k8s-broker").Logger()

	r := chi.NewRouter()
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	r.Post("/v1/clusters/render", func(w http.ResponseWriter, r *http.Request) {
		var s cluster.Spec
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if err := s.Validate(); err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		manifest, err := provisioner.Render(s)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/x-yaml; charset=utf-8")
		_, _ = w.Write([]byte(manifest))
	})

	addr := os.Getenv("SCVN_K8S_BROKER_HTTP_ADDR")
	if addr == "" {
		addr = ":8083"
	}
	srv := &http.Server{Addr: addr, Handler: r, ReadHeaderTimeout: 10 * time.Second}
	log.Info().Str("addr", addr).Msg("k8s-broker listening")
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal().Err(err).Msg("listen")
	}
}
