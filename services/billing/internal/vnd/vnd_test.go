package vnd

import "testing"

func TestFormat(t *testing.T) {
	cases := []struct {
		in   Amount
		want string
	}{
		{0, "0 ₫"},
		{1, "1 ₫"},
		{999, "999 ₫"},
		{1000, "1.000 ₫"},
		{12500, "12.500 ₫"},
		{1250000, "1.250.000 ₫"},
		{1234567890, "1.234.567.890 ₫"},
	}
	for _, c := range cases {
		if got := c.in.Format(); got != c.want {
			t.Errorf("Format(%d) = %q; want %q", c.in, got, c.want)
		}
	}
}

func TestPercentRound(t *testing.T) {
	if got := PercentRound(1000, 10); got != 100 {
		t.Errorf("got %d", got)
	}
	if got := PercentRound(1234, 10); got != 123 {
		t.Errorf("got %d", got)
	}
	if got := PercentRound(1235, 10); got != 124 { // half-up
		t.Errorf("got %d", got)
	}
}
