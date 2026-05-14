// Package pricing exposes the published price catalog in VND.
//
// Prices are published in `prices.yaml` and embedded at build time. Changes go
// through CODEOWNERS review by finance.
package pricing

import (
	_ "embed"

	"github.com/scvn/sovereign-cloud-vn/services/billing/internal/vnd"
)

//go:embed prices.yaml
var rawPrices []byte

// Item is a single chargeable SKU.
type Item struct {
	SKU         string      `yaml:"sku"`
	NameVI      string      `yaml:"name_vi"`
	NameEN      string      `yaml:"name_en"`
	Unit        string      `yaml:"unit"`     // e.g. "node-hour", "GB-month"
	UnitPriceVND vnd.Amount `yaml:"unit_price_vnd"`
	VATRate     int         `yaml:"vat_rate"` // 10 default
}

// Catalog returns the currently published catalog. (Stub — wire YAML decoding
// when full schema is finalised.)
func Catalog() []Item {
	return []Item{
		{
			SKU: "k8s.control-plane.standard", NameVI: "Mặt phẳng điều khiển K8s (chuẩn)", NameEN: "Managed K8s control plane (standard)",
			Unit: "cluster-hour", UnitPriceVND: 8_500, VATRate: 10,
		},
		{
			SKU: "k8s.worker.4vcpu-16gb", NameVI: "Worker K8s 4vCPU 16GB", NameEN: "K8s worker 4vCPU 16GB",
			Unit: "node-hour", UnitPriceVND: 9_200, VATRate: 10,
		},
		{
			SKU: "baremetal.amd.epyc-7763-256g", NameVI: "Máy chủ bare-metal EPYC 7763 / 256GB", NameEN: "Bare metal EPYC 7763 / 256GB",
			Unit: "host-hour", UnitPriceVND: 78_000, VATRate: 10,
		},
		{
			SKU: "storage.block.ssd-nvme", NameVI: "Lưu trữ block SSD NVMe", NameEN: "Block storage SSD NVMe",
			Unit: "GB-month", UnitPriceVND: 4_800, VATRate: 10,
		},
		{
			SKU: "network.egress.vn", NameVI: "Băng thông ra (trong nước)", NameEN: "Egress (in-country)",
			Unit: "GB", UnitPriceVND: 0, VATRate: 10,
		},
	}
}
