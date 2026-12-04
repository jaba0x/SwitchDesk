package core

import (
	"strings"
	"testing"

	"github.com/jaba0x/switchdesk/internal/aruba"
)

// Issue #48: can A reach B through the ACLs of a routing stack?
func TestCheckReach(t *testing.T) {
	core := `hostname "CORE"
ip routing
ip access-list extended "SEGMENT_A_ACL"
   40 permit tcp 172.16.100.0 0.0.0.255 172.16.30.0 0.0.0.255 established
 1000 deny ip 172.16.100.0 0.0.0.255 0.0.0.0 255.255.255.255
exit
ip access-list extended "SEGMENT_D_ACL"
   10 permit udp 172.16.20.0 0.0.0.255 198.51.100.18 0.0.0.0 eq 53
   20 permit tcp 172.16.20.0 0.0.0.255 172.16.30.0 0.0.0.255 eq 445
 1000 deny ip 172.16.20.0 0.0.0.255 0.0.0.0 255.255.255.255
exit
vlan 20
   ip address 172.16.20.1 255.255.255.0
   ip access-group "SEGMENT_D_ACL" in
   exit
vlan 30
   ip address 172.16.30.1 255.255.255.0
   exit
vlan 100
   ip address 172.16.100.1 255.255.255.0
   ip access-group "SEGMENT_A_ACL" in
   exit
interface 5
   ip access-group "SEGMENT_A_ACL" in
   exit
`
	sws := []aclSwitch{{id: "c", name: "CORE", set: aruba.ParseACLs(aruba.FamilyAOSS, core)}}
	ip := func(s string) uint32 { v, _ := aruba.ParseIPv4(s); return v }

	// a server opens a connection into segment A: the answer is allowed by rule 40
	r := checkReach(sws, ip("172.16.30.5"), ip("172.16.100.7"), 6, 22)
	if r.Verdict != "allowed" || len(r.Request.Steps) != 0 || len(r.Reply.Steps) != 1 || r.Reply.Steps[0].Seq != 40 {
		t.Fatalf("server to A: %+v", r)
	}
	if !strings.Contains(r.SrcNet, "VLAN 30") || !strings.Contains(r.DstNet, "172.16.100.0/24 · CORE") {
		t.Fatalf("nets: %q %q", r.SrcNet, r.DstNet)
	}
	// segment A can't open one itself
	r = checkReach(sws, ip("172.16.100.7"), ip("172.16.30.5"), 6, 22)
	if r.Verdict != "blocked" || r.Request.Steps[0].Seq != 1000 || r.Request.Steps[0].ACL != "SEGMENT_A_ACL" {
		t.Fatalf("A to server: %+v", r)
	}
	// D reaches a file server, but the server's answer isn't filtered (no list on VLAN 30)
	r = checkReach(sws, ip("172.16.20.9"), ip("172.16.30.5"), 6, 445)
	if r.Verdict != "allowed" || r.Request.Steps[0].Seq != 20 {
		t.Fatalf("D to files: %+v", r)
	}
	// a server answering D: the request passes VLAN 30 freely, the reply is cut by D's list
	r = checkReach(sws, ip("172.16.30.5"), ip("172.16.20.9"), 17, 161)
	if r.Verdict != "noreply" || r.Reply.Steps[0].Seq != 1000 {
		t.Fatalf("server to D: %+v", r)
	}
	// DNS out of the building: allowed here, a firewall may still decide
	r = checkReach(sws, ip("172.16.20.9"), ip("198.51.100.18"), 17, 53)
	if !strings.HasPrefix(r.Verdict, "allowed") || r.DstNet != "" || len(r.Notes) < 2 || !strings.Contains(strings.Join(r.Notes, " "), "CORE 5") {
		t.Fatalf("dns: %+v", r)
	}
	// same subnet: no routed list applies
	r = checkReach(sws, ip("172.16.100.7"), ip("172.16.100.8"), 1, 0)
	if r.Verdict != "allowed" || len(r.Request.Steps) != 0 {
		t.Fatalf("same subnet: %+v", r)
	}
}
