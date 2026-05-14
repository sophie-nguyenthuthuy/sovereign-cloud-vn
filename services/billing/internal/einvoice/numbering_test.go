package einvoice

import "testing"

func TestSeriesString(t *testing.T) {
	got, err := Series{Mode: ModeWithCode, Year: 2026, Suffix: "HN1"}.String()
	if err != nil {
		t.Fatal(err)
	}
	if got != "1C26THN1" {
		t.Fatalf("got %q", got)
	}
}

func TestSeriesValidation(t *testing.T) {
	if _, err := (Series{Mode: ModeWithCode, Year: 1999, Suffix: "HN1"}).String(); err == nil {
		t.Fatal("expected year-range error")
	}
	if _, err := (Series{Mode: ModeWithCode, Year: 2026, Suffix: "HN"}).String(); err == nil {
		t.Fatal("expected suffix error")
	}
}
