package core

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/jaba0x/switchdesk/internal/aruba"
	"github.com/jaba0x/switchdesk/internal/store"
)

// Issue #49: a device heard over LLDP and CDP, or by two switches under
// different names, is one node on the map.
func TestTopologyMergesLLDPAndCDP(t *testing.T) {
	a := store.Switch{ID: "a", Host: "10.0.0.1"}
	b := store.Switch{ID: "b", Host: "10.0.0.2"}
	aSnap := &aruba.Snapshot{Family: aruba.FamilyAOSS, Facts: aruba.Facts{Hostname: "sw-a"}, Neighbors: []aruba.Neighbor{
		{Protocol: "lldp", LocalPort: "24", SysName: "edge-fw", ChassisID: "70:4c:a5:00:00:01", MgmtIP: "10.0.0.254", Capabilities: "Router", PortID: "port3"},
		{Protocol: "cdp", LocalPort: "24", SysName: "edge-fw.corp.example(FGT60F123)", MgmtIP: "10.0.0.254", PortID: "port3"},
		{Protocol: "cdp", LocalPort: "7", SysName: "SEP00AABBCCDDEE", MgmtIP: "10.0.30.21", Capabilities: "Host Phone", PortID: "Port 1"},
		{Protocol: "lldp", LocalPort: "7", SysName: "00:aa:bb:cc:dd:ee", ChassisID: "00:aa:bb:cc:dd:ee", Description: "Cisco IP Phone 8841", Capabilities: "Bridge, Telephone"},
		{Protocol: "lldp", LocalPort: "9", SysName: "ap-lobby", MgmtIP: "10.0.40.4", Capabilities: "WLAN"},
	}}
	bSnap := &aruba.Snapshot{Family: aruba.FamilyAOSS, Facts: aruba.Facts{Hostname: "sw-b"}, Neighbors: []aruba.Neighbor{
		{Protocol: "cdp", LocalPort: "1", SysName: "EDGE-FW", PortID: "port4"},
		// another site's firewall with the same private address but its own name
		{Protocol: "lldp", LocalPort: "2", SysName: "branch-fw", MgmtIP: "10.0.0.254", Capabilities: "Router"},
	}}
	topo := buildTopology([]switchInfo{{sw: a, snap: aSnap}, {sw: b, snap: bSnap}}, nil, true)
	names := map[string]int{}
	for _, n := range topo.Nodes {
		names[n.Label]++
	}
	// sw-a, sw-b, edge-fw, the phone, ap-lobby, branch-fw
	if len(topo.Nodes) != 6 || names["edge-fw"] != 1 || names["SEP00AABBCCDDEE"] != 1 || names["branch-fw"] != 1 {
		t.Fatalf("nodes: %+v", topo.Nodes)
	}
	fw := 0
	for _, e := range topo.Edges {
		if e.To == "ext:70:4c:a5:00:00:01" || e.From == "ext:70:4c:a5:00:00:01" {
			fw++
		}
	}
	if fw != 2 { // one link from each switch
		t.Fatalf("firewall links: %+v", topo.Edges)
	}
}

// Issue #55: switches without any LLDP or CDP links still give lists, not
// null, so the map can draw them.
func TestTopologyWithoutLinks(t *testing.T) {
	sw := store.Switch{ID: "a", Host: "10.0.0.1"}
	topo := buildTopology([]switchInfo{{sw: sw, snap: &aruba.Snapshot{Family: aruba.FamilyAOSS}}}, nil, true)
	b, _ := json.Marshal(topo)
	if !strings.Contains(string(b), `"edges":[]`) || len(topo.Nodes) != 1 {
		t.Fatalf("%s", b)
	}
	if b, _ := json.Marshal(buildTopology(nil, nil, true)); string(b) != `{"nodes":[],"edges":[]}` {
		t.Fatalf("empty: %s", b)
	}
}

// Issue #54: phones that share one hostname are separate devices when their
// MACs differ, even when two switches see them.
func TestTopologyKeepsSameNamedPhonesApart(t *testing.T) {
	a := store.Switch{ID: "a", Host: "10.0.0.1"}
	b := store.Switch{ID: "b", Host: "10.0.0.2"}
	phone := func(port, mac string) aruba.Neighbor {
		return aruba.Neighbor{Protocol: "lldp", LocalPort: port, SysName: "Yealink-T46U", ChassisID: mac, Capabilities: "Bridge, Telephone"}
	}
	aSnap := &aruba.Snapshot{Family: aruba.FamilyAOSS, Facts: aruba.Facts{Hostname: "sw-a"}, Neighbors: []aruba.Neighbor{
		phone("1", "80:5e:c0:00:00:01"), phone("2", "80:5e:c0:00:00:02"),
		{Protocol: "cdp", LocalPort: "1", SysName: "Yealink-T46U"}, // the first phone over CDP, no MAC: still one device
	}}
	bSnap := &aruba.Snapshot{Family: aruba.FamilyAOSS, Facts: aruba.Facts{Hostname: "sw-b"}, Neighbors: []aruba.Neighbor{phone("5", "80:5e:c0:00:00:03")}}
	topo := buildTopology([]switchInfo{{sw: a, snap: aSnap}, {sw: b, snap: bSnap}}, nil, true)
	phones := 0
	for _, n := range topo.Nodes {
		if n.Label == "Yealink-T46U" {
			phones++
		}
	}
	if phones != 3 || len(topo.Edges) != 3 {
		t.Fatalf("nodes %+v edges %+v", topo.Nodes, topo.Edges)
	}
}

// Issue #54 again: phones that report no MAC as their chassis ID (an
// address instead, or nothing) and share a hostname are still apart, told
// by their address, their port ID or the port they're on.
func TestTopologyPhonesWithoutChassisMAC(t *testing.T) {
	a := store.Switch{ID: "a", Host: "10.0.0.1"}
	b := store.Switch{ID: "b", Host: "10.0.0.2"}
	ph := func(port, chassis, portID, ip string) aruba.Neighbor {
		return aruba.Neighbor{Protocol: "lldp", LocalPort: port, SysName: "IP-Phone", ChassisID: chassis, PortID: portID, MgmtIP: ip, Capabilities: "Bridge, Telephone"}
	}
	aSnap := &aruba.Snapshot{Family: aruba.FamilyAOSS, Facts: aruba.Facts{Hostname: "sw-a"}, Neighbors: []aruba.Neighbor{
		ph("1", "172.16.30.21", "", "172.16.30.21"), // chassis ID is the address
		ph("2", "172.16.30.22", "", "172.16.30.22"),
		ph("3", "", "80:5e:c0:00:00:33", ""), // only the port ID is a MAC
		ph("4", "", "", ""),                  // nothing but the port it's on
		ph("5", "", "", ""),
		{Protocol: "cdp", LocalPort: "1", SysName: "IP-Phone", MgmtIP: "172.16.30.21"}, // phone 1 again
	}}
	bSnap := &aruba.Snapshot{Family: aruba.FamilyAOSS, Facts: aruba.Facts{Hostname: "sw-b"}, Neighbors: []aruba.Neighbor{ph("7", "172.16.30.23", "", "172.16.30.23")}}
	topo := buildTopology([]switchInfo{{sw: a, snap: aSnap}, {sw: b, snap: bSnap}}, nil, true)
	phones := 0
	for _, n := range topo.Nodes {
		if n.Label == "IP-Phone" {
			phones++
		}
	}
	if phones != 6 || len(topo.Edges) != 6 {
		t.Fatalf("phones %d, edges %d: %+v", phones, len(topo.Edges), topo.Edges)
	}
}
