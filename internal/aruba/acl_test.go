package aruba

import (
	"strings"
	"testing"
)

// Issue #48: the anonymized 2930M stack config from the report, with the
// VLANs that apply its lists added.
const aclConfigAOSS = `; JL319A Configuration Editor; Created on release #WC.16.11.0020
hostname "SWITCH-STACK-01"
ip routing
ip access-list extended "SEGMENT_A_ACL"
   40 permit tcp 172.16.100.0 0.0.0.255 172.16.30.0 0.0.0.255 established
 1000 deny ip 172.16.100.0 0.0.0.255 0.0.0.0 255.255.255.255
exit
ip access-list extended "SEGMENT_B_ACL"
   10 remark "monitoring"
   35 permit icmp 172.16.10.0 0.0.0.255 172.16.30.0 0.0.0.255
   40 permit tcp 172.16.10.0 0.0.0.255 172.16.30.0 0.0.0.255 established
   50 permit tcp 172.16.10.10 0.0.0.0 172.16.40.0 0.0.0.255 established
   55 permit tcp 172.16.10.10 0.0.0.0 198.51.100.20 0.0.0.0 established
  110 permit udp 172.16.10.0 0.0.0.255 eq 161 198.51.100.9 0.0.0.0
  130 permit udp 172.16.10.10 0.0.0.0 198.51.100.18 0.0.0.0 eq 123
  140 permit tcp 172.16.10.0 0.0.0.255 172.16.30.0 0.0.0.255 established
  150 permit udp 172.16.99.0 0.0.0.255 198.51.100.18 0.0.0.0 eq 53
 1000 deny ip 172.16.10.0 0.0.0.255 0.0.0.0 255.255.255.255
exit
ip access-list extended "UNUSED_ACL"
   10 permit ip any any
   20 deny tcp any any eq 23
exit
ip access-list extended "DENY_ONLY"
   10 deny ip any any log
exit
vlan 10
   name "SEG_B"
   untagged 1/1-1/10
   ip address 172.16.10.1 255.255.255.0
   ip access-group "SEGMENT_B_ACL" in
   exit
vlan 30
   name "SERVERS"
   ip address 172.16.30.1 255.255.255.0
   exit
vlan 100
   name "SEG_A"
   ip address 172.16.100.1 255.255.255.0
   ip access-group "SEGMENT_A_ACL" in
   ip access-group "DENY_ONLY" vlan-out
   ip access-group "NOT_THERE" vlan
   exit
interface 1/A1
   ip access-group "SEGMENT_A_ACL" in
   exit
`

func TestParseACLsAOSS(t *testing.T) {
	s := ParseACLs(FamilyAOSS, aclConfigAOSS)
	if s == nil || !s.Routing || len(s.ACLs) != 4 || len(s.Subnets) != 3 {
		t.Fatalf("got %+v", s)
	}
	b := s.ACL("SEGMENT_B_ACL")
	if b == nil || len(b.Rules) != 10 || len(b.Uses) != 1 || b.Uses[0].Scope != "routed-in" || b.Uses[0].VLAN != 10 {
		t.Fatalf("B: %+v", b)
	}
	if r := b.Rules[0]; r.Action != "remark" || r.Remark != "monitoring" {
		t.Fatalf("remark: %+v", r)
	}
	r := b.Rules[3]
	if r.Seq != 50 || r.Src != "172.16.10.10" || r.Dst != "172.16.40.0/24" || r.Options != "established" || r.Unread {
		t.Fatalf("rule 50: %+v", r)
	}
	if r := b.Rules[5]; r.SrcPort != "161" || r.DstPort != "" || r.Proto != "udp" {
		t.Fatalf("rule 110: %+v", r)
	}
	if r := b.Rules[9]; r.Dst != "any" || r.Action != "deny" {
		t.Fatalf("rule 1000: %+v", r)
	}
	a := s.ACL("SEGMENT_A_ACL")
	if len(a.Uses) != 2 || a.Uses[1].Port != "1/A1" || a.Uses[1].Scope != "port-in" {
		t.Fatalf("A uses: %+v", a.Uses)
	}
	if len(s.Missing) != 1 || s.Missing[0].ACL != "NOT_THERE" || s.Missing[0].Scope != "vlan-in" {
		t.Fatalf("missing: %+v", s.Missing)
	}
	if n, ok := s.SubnetOf(mustIP("172.16.30.77")); !ok || n.VLAN != 30 || n.CIDR != "172.16.30.0/24" || n.Name != "SERVERS" {
		t.Fatalf("subnet: %+v", n)
	}

	got := map[string]bool{}
	for _, f := range s.Findings {
		got[f.ACL+"|"+f.Severity+"|"+f.Title] = true
	}
	for _, want := range []string{
		"SEGMENT_B_ACL|info|Rule 140 in SEGMENT_B_ACL is never used",
		"SEGMENT_B_ACL|info|Rule 150 in SEGMENT_B_ACL doesn't fit where it's applied",
		"UNUSED_ACL|info|UNUSED_ACL isn't applied anywhere",
		"UNUSED_ACL|warning|Rule 20 in UNUSED_ACL never matches",
		"DENY_ONLY|warning|DENY_ONLY only denies",
		"NOT_THERE|warning|NOT_THERE is applied on VLAN 100 in, but isn't in the config",
	} {
		if !got[want] {
			t.Errorf("missing finding %q", want)
		}
	}
	if len(s.Findings) != 6 {
		for _, f := range s.Findings {
			t.Logf("%+v", f)
		}
		t.Errorf("%d findings", len(s.Findings))
	}

	// a reply from VLAN 10 to a server: allowed by rule 40
	pkt := Packet{Proto: 6, Src: mustIP("172.16.10.5"), Dst: mustIP("172.16.30.9"), SrcPort: 443, DstPort: 50000, Established: true}
	if d := b.Decide(pkt); !d.Permit || d.Seq != 40 {
		t.Fatalf("reply: %+v", d)
	}
	// a new connection from VLAN 10 to a server: the deny at 1000
	pkt.Established = false
	if d := b.Decide(pkt); d.Permit || d.Seq != 1000 {
		t.Fatalf("new: %+v", d)
	}
	// something no rule covers: the implicit deny
	if d := b.Decide(Packet{Proto: 17, Src: mustIP("10.9.9.9"), Dst: mustIP("1.1.1.1"), SrcPort: 1, DstPort: 2}); d.Permit || d.Seq != 0 {
		t.Fatalf("implicit: %+v", d)
	}
}

func TestParseACLsCX(t *testing.T) {
	cfg := `hostname core
access-list ip SERVERS-IN
    10 comment let web in
    10 permit tcp 10.10.0.0/255.255.0.0 10.20.0.0/24 eq 443 count
    20 permit tcp any 10.20.0.5 range 8000 8100
    30 permit tcp 10.10.1.0/24 10.20.0.0/24 eq 443
    40 permit udp any group DNS-SERVERS eq 53
    50 deny any any any
vlan 20
    name servers
    apply access-list ip SERVERS-IN out
interface vlan20
    ip address 10.20.0.1/24
    apply access-list ip SERVERS-IN routed-out
interface lag 1
    apply access-list ip SERVERS-IN in
`
	s := ParseACLs(FamilyAOSCX, cfg)
	a := s.ACL("SERVERS-IN")
	if a == nil || len(a.Rules) != 6 || len(a.Uses) != 3 || !s.Routing {
		t.Fatalf("%+v", s)
	}
	if a.Uses[0].Scope != "vlan-out" || a.Uses[1].Scope != "routed-out" || a.Uses[1].VLAN != 20 || a.Uses[2].Port != "lag1" || a.Uses[2].Scope != "port-in" {
		t.Fatalf("uses: %+v", a.Uses)
	}
	if r := a.Rules[1]; r.Src != "10.10.0.0/16" || r.DstPort != "443" || r.Options != "count" {
		t.Fatalf("rule 10: %+v", r)
	}
	if r := a.Rules[2]; r.Dst != "10.20.0.5" || r.DstPort != "8000-8100" {
		t.Fatalf("rule 20: %+v", r)
	}
	if !a.Rules[4].Unread {
		t.Fatal("object group read as known")
	}
	// rule 30 sits inside rule 10
	found := false
	for _, f := range s.Findings {
		if f.Seq == 30 && f.Title == "Rule 30 in SERVERS-IN is never used" {
			found = true
		}
	}
	if !found {
		t.Fatalf("findings: %+v", s.Findings)
	}
	// DNS: rule 40 can't be read, so the answer isn't certain
	d := a.Decide(Packet{Proto: 17, Src: mustIP("10.10.1.1"), Dst: mustIP("10.20.0.53"), SrcPort: 50000, DstPort: 53})
	if d.Permit || d.Seq != 50 || !d.Unsure {
		t.Fatalf("dns: %+v", d)
	}
}

func TestACLRuleForms(t *testing.T) {
	for _, c := range []struct{ line, src, sp, dst, dp, opt string }{
		{"10 permit ip any host 10.0.0.1", "any", "", "10.0.0.1", "", ""},
		{"20 deny tcp 10.0.0.0/8 any neq 22", "10.0.0.0/8", "", "any", "not 22", ""},
		{"30 permit tcp any gt 1023 any lt 1024", "any", "above 1023", "any", "below 1024", ""},
		{"40 permit icmp any any echo-reply", "any", "", "any", "", "echo-reply"},
		{"50 permit udp 10.1.0.0 0.0.255.0 any eq ntp log", "10.1.0.0 wildcard 0.0.255.0", "", "any", "123", "log"},
	} {
		r := parseACE(FamilyAOSS, "ip", c.line)
		if r.Unread || r.Src != c.src || r.SrcPort != c.sp || r.Dst != c.dst || r.DstPort != c.dp || r.Options != c.opt {
			t.Errorf("%s: %+v", c.line, r)
		}
	}
	r := parseACE(FamilyAOSS, "standard", "10 permit 192.168.1.0 0.0.0.255")
	if r.Unread || r.Src != "192.168.1.0/24" || r.Dst != "any" {
		t.Errorf("standard: %+v", r)
	}
	if !parseACE(FamilyAOSS, "ip", "10 permit tcp any any eq whatever").Unread {
		t.Error("unknown port name read")
	}
	// a wildcard that isn't a subnet still matches the right hosts
	m := parseACE(FamilyAOSS, "ip", "50 permit udp 10.1.0.0 0.0.255.0 any").m
	if !m.matches(Packet{Proto: 17, Src: mustIP("10.1.7.0"), Dst: 1}) || m.matches(Packet{Proto: 17, Src: mustIP("10.1.7.1"), Dst: 1}) {
		t.Error("wildcard match")
	}
	if !strings.Contains(ACLUse{VLAN: 10, Scope: "routed-in"}.Where(), "VLAN 10 in (routed)") {
		t.Error("where")
	}
}

func mustIP(s string) uint32 {
	v, ok := ip4(s)
	if !ok {
		panic(s)
	}
	return v
}
