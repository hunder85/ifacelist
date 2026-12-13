package main

import "testing"

func TestParseArgsDefaults(t *testing.T) {
	opts, err := parseArgs(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.Format != FormatTable || opts.UpOnly || opts.MinMTU != 0 {
		t.Fatalf("unexpected defaults: %+v", opts)
	}
}

func TestParseArgsRejectsNegativeMTU(t *testing.T) {
	if _, err := parseArgs([]string{"--min-mtu", "-1"}); err == nil {
		t.Fatal("expected an error for a negative mtu")
	}
}

func TestParseArgsNormalisesFormat(t *testing.T) {
	opts, err := parseArgs([]string{"--format", "JSON", "--up-only"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.Format != FormatJSON || !opts.UpOnly {
		t.Fatalf("unexpected options: %+v", opts)
	}
}
