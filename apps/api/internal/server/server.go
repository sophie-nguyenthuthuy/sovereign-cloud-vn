// Package server wires routes, middleware, and handlers.
package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/scvn/sovereign-cloud-vn/apps/api/internal/auth"
	"github.com/scvn/sovereign-cloud-vn/apps/api/internal/config"
	"github.com/scvn/sovereign-cloud-vn/apps/api/internal/handlers"
	mw "github.com/scvn/sovereign-cloud-vn/apps/api/internal/middleware"
	"github.com/scvn/sovereign-cloud-vn/apps/api/internal/repo"
)

func New(cfg *config.Config, db *repo.DB, version string) (http.Handler, error) {
	verifier, err := auth.NewVerifier(cfg.JWTPublicKey)
	if err != nil {
		return nil, err
	}

	r := chi.NewRouter()
	r.Use(mw.RequestID)
	r.Use(mw.Logger)
	r.Use(mw.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type", "X-Request-ID"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	h := handlers.New(db, cfg.Region, version)

	r.Get("/healthz", h.Health)
	r.Get("/readyz", h.Ready)
	r.Handle("/metrics", promhttp.Handler())

	r.Route("/v1", func(r chi.Router) {
		r.Use(mw.Auth(verifier))
		r.Use(mw.Residency(cfg.Region))

		r.Get("/regions", h.ListRegions)
		r.Get("/regions/{region}/attestations", h.GetAttestation)

		r.Route("/tenants/{tenant}", func(r chi.Router) {
			r.Get("/clusters", h.ListClusters)
			r.Post("/clusters", h.CreateCluster)
			r.Get("/clusters/{id}", h.GetCluster)
			r.Delete("/clusters/{id}", h.DeleteCluster)

			r.Get("/baremetal", h.ListBareMetal)
			r.Post("/baremetal", h.ProvisionBareMetal)

			r.Get("/invoices", h.ListInvoices)
			r.Get("/invoices/{id}", h.GetInvoice)
		})
	})

	return r, nil
}
