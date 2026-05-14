// Package tax computes Vietnamese VAT.
//
// The default VAT rate for cloud services is 10%. The National Assembly has
// periodically lowered the rate to 8% (e.g. Resolution 43/2022/QH15 and its
// extensions) for specific commodities. This package supports per-line rates
// so an invoice can carry mixed-rate items.
package tax

import "github.com/scvn/sovereign-cloud-vn/services/billing/internal/vnd"

type Rate int // percent

const (
	StandardRate Rate = 10
	ReliefRate   Rate = 8
	ZeroRate     Rate = 0
)

// VAT returns the tax amount for net at the given rate, rounded half-up.
func VAT(net vnd.Amount, r Rate) vnd.Amount {
	return vnd.PercentRound(net, int(r))
}
