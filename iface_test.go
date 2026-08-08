package main

import (
	"net"
	"testing"
)

func fixture() []Interface {
	return []Interface{
		{Name: "eth0", Index: 2, MTU: 1500, Up: true, Flags: []string{"up"}, Addrs: []string{"10.0.0.5/24"}},
		{Name: "lo", Index: 1, MTU: 65536, Up: true, Flags: []string{"up", "loopback"}, Addrs: []string{"127.0.0.1/8"}},
		{Name: "tun0", Index: 5, MTU: 1380, Up: false, Addrs: nil},
	}
}

func names(items []Interface) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Name)
	}
	return out
}

func TestSelectSortsByIndex(t *testing.T) {
	got := Select(fixture(), false, 0)
	if len(got) != 3 {
		t.Fatalf("want 3 interfaces, got %d", len(got))
	}
	if got[0].Name != "lo" || got[2].Name != "tun0" {
		t.Fatalf("unexpected order: %v", names(got))
	}
}

func TestSelectUpOnly(t *testing.T) {
	got := Select(fixture(), true, 0)
	if len(got) != 2 {
		t.Fatalf("want 2 interfaces, got %v", names(got))
	}
	for _, item := range got {
		if !item.Up {
			t.Fatalf("%s should have been filtered out", item.Name)
		}
	}
}

func TestSelectMinMTU(t *testing.T) {
	got := Select(fixture(), false, 1400)
	if len(got) != 2 {
		t.Fatalf("want 2 interfaces, got %v", names(got))
	}
	if got[1].Name != "eth0" {
		t.Fatalf("unexpected second interface: %s", got[1].Name)
	}
}

func TestSplitFlags(t *testing.T) {
	got := splitFlags(net.FlagUp | net.FlagLoopback | net.FlagRunning)
	want := []string{"up", "loopback", "running"}
	if len(got) != len(want) {
		t.Fatalf("want %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("want %v, got %v", want, got)
		}
	}
}
