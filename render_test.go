package main

import (
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"
)

func TestParseFormat(t *testing.T) {
	for _, value := range []string{"table", "JSON", " csv "} {
		if _, err := ParseFormat(value); err != nil {
			t.Fatalf("ParseFormat(%q) returned %v", value, err)
		}
	}
	if _, err := ParseFormat("yaml"); err == nil {
		t.Fatal("expected an error for unsupported format")
	}
}

func TestRenderTable(t *testing.T) {
	out, err := Render(Select(fixture(), false, 0), FormatTable)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 4 {
		t.Fatalf("want 4 lines, got %d: %q", len(lines), out)
	}
	if !strings.HasPrefix(lines[0], "NAME") {
		t.Fatalf("unexpected header: %q", lines[0])
	}
	if !strings.Contains(lines[1], "lo") || !strings.Contains(lines[1], "65536") {
		t.Fatalf("unexpected loopback row: %q", lines[1])
	}
	if !strings.Contains(lines[3], "no") {
		t.Fatalf("down interface should render as no: %q", lines[3])
	}
}

func TestRenderJSON(t *testing.T) {
	out, err := Render(Select(fixture(), true, 0), FormatJSON)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var decoded []Interface
	if err := json.Unmarshal([]byte(out), &decoded); err != nil {
		t.Fatalf("output is not valid json: %v", err)
	}
	if len(decoded) != 2 {
		t.Fatalf("want 2 interfaces, got %d", len(decoded))
	}
	if decoded[0].Name != "lo" {
		t.Fatalf("unexpected first interface: %s", decoded[0].Name)
	}
}

func TestRenderCSV(t *testing.T) {
	out, err := Render(Select(fixture(), false, 0), FormatCSV)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	records, err := csv.NewReader(strings.NewReader(out)).ReadAll()
	if err != nil {
		t.Fatalf("output is not valid csv: %v", err)
	}
	if len(records) != 4 {
		t.Fatalf("want 4 records, got %d", len(records))
	}
	if records[0][0] != "name" || records[0][5] != "addrs" {
		t.Fatalf("unexpected header: %v", records[0])
	}
	if records[2][5] != "10.0.0.5/24" {
		t.Fatalf("unexpected address field: %q", records[2][5])
	}
}
