package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"text/tabwriter"
)

// Output formats accepted by the --format flag.
const (
	FormatTable = "table"
	FormatJSON  = "json"
	FormatCSV   = "csv"
)

// ParseFormat normalises and validates a format name.
func ParseFormat(value string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case FormatTable:
		return FormatTable, nil
	case FormatJSON:
		return FormatJSON, nil
	case FormatCSV:
		return FormatCSV, nil
	default:
		return "", fmt.Errorf("unknown format %q", value)
	}
}

// Render turns the selected interfaces into the requested output format.
func Render(items []Interface, format string) (string, error) {
	switch format {
	case FormatTable:
		return renderTable(items), nil
	case FormatJSON:
		return renderJSON(items)
	case FormatCSV:
		return renderCSV(items)
	default:
		return "", fmt.Errorf("unknown format %q", format)
	}
}

func renderTable(items []Interface) string {
	var buf bytes.Buffer
	writer := tabwriter.NewWriter(&buf, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "NAME\tINDEX\tMTU\tUP\tADDRESSES")
	for _, item := range items {
		fmt.Fprintf(writer, "%s\t%d\t%d\t%s\t%s\n", item.Name, item.Index, item.MTU, boolLabel(item.Up), strings.Join(item.Addrs, ","))
	}
	writer.Flush()
	return buf.String()
}

func renderJSON(items []Interface) (string, error) {
	payload, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encode json: %w", err)
	}
	return string(payload) + "\n", nil
}

func renderCSV(items []Interface) (string, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	header := []string{"name", "index", "mtu", "up", "mac", "addrs"}
	if err := writer.Write(header); err != nil {
		return "", fmt.Errorf("write csv header: %w", err)
	}
	for _, item := range items {
		row := []string{
			item.Name,
			strconv.Itoa(item.Index),
			strconv.Itoa(item.MTU),
			boolLabel(item.Up),
			item.MAC,
			strings.Join(item.Addrs, " "),
		}
		if err := writer.Write(row); err != nil {
			return "", fmt.Errorf("write csv row: %w", err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return "", fmt.Errorf("flush csv: %w", err)
	}
	return buf.String(), nil
}

func boolLabel(value bool) string {
	if value {
		return "yes"
	}
	return "no"
}
