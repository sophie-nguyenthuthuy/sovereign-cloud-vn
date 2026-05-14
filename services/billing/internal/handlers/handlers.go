// Package handlers serves the billing REST API.
package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/scvn/sovereign-cloud-vn/services/billing/internal/pricing"
	"github.com/scvn/sovereign-cloud-vn/services/billing/internal/tax"
	"github.com/scvn/sovereign-cloud-vn/services/billing/internal/vnd"
)

type Handler struct{}

func New() *Handler { return &Handler{} }

func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "now": time.Now().UTC()})
}

func (h *Handler) ListCatalog(w http.ResponseWriter, _ *http.Request) {
	items := pricing.Catalog()
	out := make([]map[string]any, 0, len(items))
	for _, it := range items {
		out = append(out, map[string]any{
			"sku":            it.SKU,
			"name_vi":        it.NameVI,
			"name_en":        it.NameEN,
			"unit":           it.Unit,
			"unit_price_vnd": int64(it.UnitPriceVND),
			"unit_price_display": it.UnitPriceVND.Format(),
			"vat_rate":       it.VATRate,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

type quoteLine struct {
	SKU      string `json:"sku"`
	Quantity int64  `json:"quantity"`
}

// QuoteRequest is a synchronous price-out for a basket of items.
type QuoteRequest struct {
	Lines []quoteLine `json:"lines"`
}

func (h *Handler) Quote(w http.ResponseWriter, r *http.Request) {
	var req QuoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	catalog := pricing.Catalog()
	bySKU := make(map[string]pricing.Item, len(catalog))
	for _, it := range catalog {
		bySKU[it.SKU] = it
	}

	var net, vat vnd.Amount
	lines := make([]map[string]any, 0, len(req.Lines))
	for _, l := range req.Lines {
		it, ok := bySKU[l.SKU]
		if !ok {
			http.Error(w, "unknown SKU: "+l.SKU, http.StatusUnprocessableEntity)
			return
		}
		sub, err := vnd.Mul(it.UnitPriceVND, l.Quantity)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		lineVAT := tax.VAT(sub, tax.Rate(it.VATRate))
		net, _ = vnd.Add(net, sub)
		vat, _ = vnd.Add(vat, lineVAT)
		lines = append(lines, map[string]any{
			"sku":       it.SKU,
			"quantity":  l.Quantity,
			"subtotal":  int64(sub),
			"vat":       int64(lineVAT),
			"vat_rate":  it.VATRate,
			"display":   sub.Format(),
		})
	}
	total, _ := vnd.Add(net, vat)

	writeJSON(w, http.StatusOK, map[string]any{
		"currency":     "VND",
		"lines":        lines,
		"net":          int64(net),
		"vat":          int64(vat),
		"total":        int64(total),
		"net_display":   net.Format(),
		"vat_display":   vat.Format(),
		"total_display": total.Format(),
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
