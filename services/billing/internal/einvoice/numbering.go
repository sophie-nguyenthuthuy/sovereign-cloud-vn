package einvoice

import (
	"errors"
	"fmt"
)

// Series encodes the ký hiệu hoá đơn format mandated by Circular 78/2021 §4.
//
//   Position 1   : "1" = invoice; "2" = sales receipt; ... we only use "1".
//   Position 2   : "C" = with-code; "K" = without-code.
//   Positions 3-4: last two digits of the fiscal year (e.g. "24" for 2024).
//   Position 5   : "T" = electronic; "D" = paper (legacy). We always use "T".
//   Positions 6-7-8: free-form 3-letter code chosen by seller to disambiguate
//                    series (e.g. "AAA"). We use the region code: "HN1"/"HCM" etc.
type Series struct {
	Mode   Mode
	Year   int    // 4-digit, e.g. 2026
	Suffix string // 3 letters, region-derived
}

func (s Series) String() (string, error) {
	if s.Year < 2000 || s.Year > 2099 {
		return "", fmt.Errorf("year out of range: %d", s.Year)
	}
	if len(s.Suffix) != 3 {
		return "", errors.New("suffix must be exactly 3 characters")
	}
	prefix := "1"
	mode := "C"
	if s.Mode == ModeWithoutCode {
		mode = "K"
	}
	return fmt.Sprintf("%s%s%02dT%s", prefix, mode, s.Year%100, s.Suffix), nil
}
