// Package residency enforces VN-only placement of resources.
//
// Every Resource must declare a region; this package rejects any region not in
// the AllowedRegions set. The policy is intentionally a hard whitelist so that
// adding new regions is a deliberate code change reviewable under CODEOWNERS.
package residency

import (
	"errors"
	"fmt"
)

// AllowedRegions is the closed set of Vietnam-resident regions we operate.
var AllowedRegions = map[string]Region{
	"vn-hn-1": {
		Code: "vn-hn-1", Metro: "HN", Country: "VN", Active: true,
	},
	"vn-hcm-1": {
		Code: "vn-hcm-1", Metro: "HCM", Country: "VN", Active: true,
	},
	"vn-dn-1": {
		Code: "vn-dn-1", Metro: "DN", Country: "VN", Active: false, // planned
	},
}

type Region struct {
	Code    string
	Metro   string
	Country string
	Active  bool
}

var (
	ErrUnknownRegion  = errors.New("unknown region")
	ErrInactiveRegion = errors.New("region not yet active")
	ErrNotVN          = errors.New("placement outside VN territory is prohibited by Decree 53/2022 Art. 26.2")
)

// Validate returns nil only when code names an active VN region.
func Validate(code string) error {
	r, ok := AllowedRegions[code]
	if !ok {
		return fmt.Errorf("%w: %s", ErrUnknownRegion, code)
	}
	if r.Country != "VN" {
		return ErrNotVN
	}
	if !r.Active {
		return fmt.Errorf("%w: %s", ErrInactiveRegion, code)
	}
	return nil
}
