// Package einvoice integrates with the General Department of Taxation (GDT)
// e-invoice system at hoadondientu.gdt.gov.vn.
//
// Per Circular 78/2021/TT-BTC and Decree 123/2020/ND-CP, e-invoices must:
//   - Carry a tax-authority code (mã của cơ quan thuế) for businesses using
//     "có mã" (with code) issuance, or be signed by the seller's digital
//     certificate for "không có mã" (without code).
//   - Use a deterministic ký hiệu (series identifier) and serial number per
//     fiscal year.
//   - Be transmitted to GDT within the prescribed window (immediate for "có
//     mã", batched daily for "không có mã").
//
// This package defines the abstract submission interface; concrete transport
// implementations live alongside (e.g. gdt_http.go for direct submission,
// gdt_partner.go for an authorised service provider like VNPT, MISA, Viettel).
package einvoice

import (
	"context"
	"time"

	"github.com/scvn/sovereign-cloud-vn/services/billing/internal/vnd"
)

// Mode is the invoice issuance mode.
type Mode string

const (
	ModeWithCode    Mode = "co-ma"     // "Có mã của cơ quan thuế"
	ModeWithoutCode Mode = "khong-ma"  // "Không có mã của cơ quan thuế"
)

// Invoice is the input to GDT submission.
type Invoice struct {
	InvoiceNo    int       // số hoá đơn — monotonic within (series, year)
	Series       string    // ký hiệu — e.g. "1C24TAA"
	IssuedAt     time.Time // ngày lập hoá đơn
	SellerTaxNo  string
	BuyerTaxNo   string
	BuyerName    string
	BuyerAddress string
	Lines        []Line
	Net          vnd.Amount
	VAT          vnd.Amount
	Total        vnd.Amount
	Mode         Mode
}

// Line is one row of the invoice.
type Line struct {
	SKU       string
	NameVI    string
	Quantity  int
	Unit      string
	UnitPrice vnd.Amount
	Subtotal  vnd.Amount
	VATRate   int
}

// Submitter sends an invoice to GDT (or a partner) and returns the assigned
// authority code (when Mode == ModeWithCode) or a partner reference.
type Submitter interface {
	Submit(ctx context.Context, inv Invoice) (Receipt, error)
	Cancel(ctx context.Context, ref string, reason string) error
}

// Receipt is GDT's acknowledgement.
type Receipt struct {
	AuthorityCode string    // mã của cơ quan thuế
	Reference     string    // partner-side reference
	AcceptedAt    time.Time
	Raw           []byte    // signed XML (for archival)
}
