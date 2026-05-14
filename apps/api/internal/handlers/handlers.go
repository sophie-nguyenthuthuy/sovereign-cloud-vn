// Package handlers implements REST handlers for the control plane.
//
// These handlers are intentionally thin: they validate input, enforce tenant
// scoping, then delegate to downstream services (k8s-broker, baremetal,
// billing, compliance, contracts) via gRPC clients elsewhere.
package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/scvn/sovereign-cloud-vn/apps/api/internal/auth"
	"github.com/scvn/sovereign-cloud-vn/apps/api/internal/repo"
	"github.com/scvn/sovereign-cloud-vn/apps/api/internal/residency"
)

type Handler struct {
	db      *repo.DB
	region  string
	version string
}

func New(db *repo.DB, region, version string) *Handler {
	return &Handler{db: db, region: region, version: version}
}

func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"region":  h.region,
		"version": h.version,
		"now":     time.Now().UTC(),
	})
}

func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	if err := h.db.Ping(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "db unreachable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ready"})
}

func (h *Handler) ListRegions(w http.ResponseWriter, _ *http.Request) {
	out := make([]residency.Region, 0, len(residency.AllowedRegions))
	for _, r := range residency.AllowedRegions {
		out = append(out, r)
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) GetAttestation(w http.ResponseWriter, r *http.Request) {
	region := chi.URLParam(r, "region")
	if err := residency.Validate(region); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"region":  region,
		"as_of":   time.Now().UTC(),
		"control": "Decree 53/2022 Art. 26.2",
		"todo":    "wire to services/compliance attestation store",
	})
}

func (h *Handler) ListClusters(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	if !p.HasScope("clusters:read") {
		writeError(w, http.StatusForbidden, "missing scope clusters:read")
		return
	}
	writeJSON(w, http.StatusOK, []any{})
}

type createClusterReq struct {
	Name             string `json:"name"`
	Region           string `json:"region"`
	KubernetesVer    string `json:"kubernetes_version"`
	ControlPlaneSize string `json:"control_plane_size"`
	NodePoolCount    int    `json:"node_pool_count"`
}

func (h *Handler) CreateCluster(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	if !p.HasScope("clusters:write") {
		writeError(w, http.StatusForbidden, "missing scope clusters:write")
		return
	}
	var req createClusterReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if err := residency.Validate(req.Region); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if req.Region != h.region {
		writeError(w, http.StatusUnavailableForLegalReasons, "this API server serves "+h.region+"; route to a "+req.Region+" endpoint")
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"id":     "stub-id",
		"status": "Provisioning",
	})
}

func (h *Handler) GetCluster(w http.ResponseWriter, _ *http.Request)    { writeJSON(w, http.StatusOK, map[string]any{}) }
func (h *Handler) DeleteCluster(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusAccepted) }

func (h *Handler) ListBareMetal(w http.ResponseWriter, _ *http.Request)      { writeJSON(w, http.StatusOK, []any{}) }
func (h *Handler) ProvisionBareMetal(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusAccepted, map[string]any{}) }

func (h *Handler) ListInvoices(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusOK, []any{}) }
func (h *Handler) GetInvoice(w http.ResponseWriter, _ *http.Request)   { writeJSON(w, http.StatusOK, map[string]any{}) }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg, "status": status})
}
