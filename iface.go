package main

import (
	"fmt"
	"net"
	"sort"
)

// Interface is a flattened, printable view of one network interface.
type Interface struct {
	Name  string   `json:"name"`
	Index int      `json:"index"`
	MTU   int      `json:"mtu"`
	Up    bool     `json:"up"`
	Flags []string `json:"flags"`
	MAC   string   `json:"mac"`
	Addrs []string `json:"addrs"`
}

// Collect reads every interface the operating system reports and copies the
// fields the lister needs into plain Go values.
func Collect() ([]Interface, error) {
	raw, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("read interfaces: %w", err)
	}
	items := make([]Interface, 0, len(raw))
	for _, iface := range raw {
		item := Interface{
			Name:  iface.Name,
			Index: iface.Index,
			MTU:   iface.MTU,
			Up:    iface.Flags&net.FlagUp != 0,
			Flags: splitFlags(iface.Flags),
			MAC:   iface.HardwareAddr.String(),
			Addrs: make([]string, 0, 2),
		}
		addrs, err := iface.Addrs()
		if err != nil {
			return nil, fmt.Errorf("read addresses for %s: %w", iface.Name, err)
		}
		for _, addr := range addrs {
			item.Addrs = append(item.Addrs, addr.String())
		}
		items = append(items, item)
	}
	return items, nil
}

func splitFlags(flags net.Flags) []string {
	type pair struct {
		flag net.Flags
		name string
	}
	known := []pair{
		{net.FlagUp, "up"},
		{net.FlagBroadcast, "broadcast"},
		{net.FlagLoopback, "loopback"},
		{net.FlagPointToPoint, "pointtopoint"},
		{net.FlagMulticast, "multicast"},
		{net.FlagRunning, "running"},
	}
	names := make([]string, 0, len(known))
	for _, item := range known {
		if flags&item.flag != 0 {
			names = append(names, item.name)
		}
	}
	return names
}

// Select applies the CLI filters and returns interfaces ordered by index so
// repeated runs on the same host line up row for row.
func Select(items []Interface, upOnly bool, minMTU int) []Interface {
	picked := make([]Interface, 0, len(items))
	for _, item := range items {
		if upOnly && !item.Up {
			continue
		}
		if item.MTU < minMTU {
			continue
		}
		picked = append(picked, item)
	}
	sort.SliceStable(picked, func(i, j int) bool {
		if picked[i].Index == picked[j].Index {
			return picked[i].Name < picked[j].Name
		}
		return picked[i].Index < picked[j].Index
	})
	return picked
}
