// Package residency provides a Kubernetes-style admission decision for
// resource placement.
//
// The function ReviewPlacement evaluates whether a desired placement is
// permissible given (a) the platform's allowed-region set, (b) the tenant's
// home region, and (c) any opt-in flags such as cross-region replication.
// It returns a structured Decision suitable for both a webhook response and
// an audit-log attribute set.
package residency

import "fmt"

type Decision struct {
	Allow  bool
	Reason string
	Code   string
}

// PlacementRequest is the input to a residency review.
type PlacementRequest struct {
	TenantHomeRegion        string
	RequestedRegion         string
	CrossRegionReplication  bool
	AllowedCrossRegionPairs map[string][]string // tenant opt-ins
	TenantID                string
}

// ReviewPlacement returns Decision{Allow:true} only if the requested region
// is the tenant's home region OR a cross-region target the tenant has opted
// into. Non-VN placement is always denied.
func ReviewPlacement(req PlacementRequest) Decision {
	if req.RequestedRegion == "" {
		return Decision{Allow: false, Reason: "no region requested", Code: "RESIDENCY_NO_REGION"}
	}
	if !isVN(req.RequestedRegion) {
		return Decision{
			Allow:  false,
			Reason: fmt.Sprintf("placement in %s is outside VN territory — prohibited by Decree 53/2022 Art. 26.2", req.RequestedRegion),
			Code:   "RESIDENCY_NOT_VN",
		}
	}
	if req.RequestedRegion == req.TenantHomeRegion {
		return Decision{Allow: true, Reason: "placement matches tenant home region", Code: "RESIDENCY_OK"}
	}
	// Different VN region — only allowed if tenant has opted in.
	if peers, ok := req.AllowedCrossRegionPairs[req.TenantID]; ok {
		for _, p := range peers {
			if p == req.RequestedRegion {
				return Decision{Allow: true, Reason: "cross-region opt-in honoured", Code: "RESIDENCY_OPTIN"}
			}
		}
	}
	return Decision{
		Allow:  false,
		Reason: fmt.Sprintf("cross-region placement (%s -> %s) requires tenant opt-in addendum", req.TenantHomeRegion, req.RequestedRegion),
		Code:   "RESIDENCY_NEEDS_OPTIN",
	}
}

func isVN(region string) bool {
	switch region {
	case "vn-hn-1", "vn-hcm-1", "vn-dn-1":
		return true
	default:
		return false
	}
}
