// Billing service entrypoint.
package main

import (
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/scvn/sovereign-cloud-vn/services/billing/internal/handlers"
)

func main() {
	log.Logger = zerolog.New(os.Stderr).With().Timestamp().Str("service", "billing").Logger()

	h := handlers.New()
	r := chi.NewRouter()
	r.Get("/healthz", h.Health)
	r.Get("/v1/catalog", h.ListCatalog)
	r.Post("/v1/quote", h.Quote)

	addr := os.Getenv("SCVN_BILLING_HTTP_ADDR")
	if addr == "" {
		addr = ":8081"
	}
	srv := &http.Server{Addr: addr, Handler: r, ReadHeaderTimeout: 10 * time.Second}
	log.Info().Str("addr", addr).Msg("billing listening")
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal().Err(err).Msg("listen")
	}
}
