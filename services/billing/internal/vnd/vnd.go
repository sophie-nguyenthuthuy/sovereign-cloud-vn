// Package vnd models Vietnamese đồng amounts as int64 minor-units-less integers.
//
// VND has no minor unit; one đồng is the smallest unit. We keep all monetary
// arithmetic in int64 to avoid floating-point drift, and expose helpers for
// formatting per Vietnamese conventions (e.g. "1.250.000 ₫").
package vnd

import (
	"errors"
	"fmt"
	"strings"
)

// Amount is a non-negative VND amount.
type Amount int64

var (
	ErrNegative = errors.New("vnd: negative amount not permitted in billing context")
	ErrOverflow = errors.New("vnd: arithmetic overflow")
)

// Add returns a + b, or an error on overflow.
func Add(a, b Amount) (Amount, error) {
	s := a + b
	if (s < a) != (b < 0) {
		return 0, ErrOverflow
	}
	return s, nil
}

// Mul multiplies an amount by a non-negative integer multiplier.
func Mul(a Amount, n int64) (Amount, error) {
	if n < 0 {
		return 0, ErrNegative
	}
	if n != 0 && int64(a) != 0 && int64(a)*n/n != int64(a) {
		return 0, ErrOverflow
	}
	return a * Amount(n), nil
}

// PercentRound applies a percent (e.g. 10 for VAT) and rounds half-up to the
// nearest đồng.
func PercentRound(a Amount, percent int) Amount {
	// (a * percent + 50) / 100   -- half-up rounding
	return Amount((int64(a)*int64(percent) + 50) / 100)
}

// Format renders an amount in Vietnamese style with thousands separator "." and
// suffix " ₫", e.g. Format(1250000) -> "1.250.000 ₫".
func (a Amount) Format() string {
	s := fmt.Sprintf("%d", int64(a))
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	n := len(s)
	if n <= 3 {
		if neg {
			return "-" + s + " ₫"
		}
		return s + " ₫"
	}
	var b strings.Builder
	pre := n % 3
	if pre > 0 {
		b.WriteString(s[:pre])
		if n > pre {
			b.WriteByte('.')
		}
	}
	for i := pre; i < n; i += 3 {
		b.WriteString(s[i : i+3])
		if i+3 < n {
			b.WriteByte('.')
		}
	}
	if neg {
		return "-" + b.String() + " ₫"
	}
	return b.String() + " ₫"
}
