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
