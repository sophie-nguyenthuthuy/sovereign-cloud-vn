package residency

import (
	"errors"
	"testing"
)

func TestValidate(t *testing.T) {
	cases := []struct {
		name string
		code string
		want error
	}{
		{"active HN region", "vn-hn-1", nil},
		{"active HCM region", "vn-hcm-1", nil},
		{"inactive DN region", "vn-dn-1", ErrInactiveRegion},
		{"unknown region", "us-east-1", ErrUnknownRegion},
		{"empty region", "", ErrUnknownRegion},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Validate(c.code)
			switch {
			case c.want == nil && err != nil:
				t.Fatalf("got %v, want nil", err)
			case c.want != nil && !errors.Is(err, c.want):
				t.Fatalf("got %v, want %v", err, c.want)
			}
		})
	}
}
