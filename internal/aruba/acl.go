package aruba

import (
	"fmt"
	"math/bits"
	"net"
	"sort"
	"strconv"
	"strings"
)

// Access control lists (issue #48), read from the running config that every
// collection already brings: no extra commands and no extra rights.
//
// AOS-S:  ip access-list extended "NAME" / standard "NAME", applied with
//         ip access-group "NAME" in|out|vlan|vlan-in|vlan-out under a VLAN
//         or ip access-group "NAME" in|out under an interface.
// AOS-CX: access-list ip NAME, applied with apply access-list ip NAME
//         in|out|routed-in|routed-out under a VLAN or an interface.

// ACLRule is one line of an ACL.
type ACLRule struct {
	Seq     int    `json:"seq"`
	Action  string `json:"action"` // permit, deny, remark
	Proto   string `json:"proto,omitempty"`
	Src     string `json:"src,omitempty"`
	SrcPort string `json:"srcPort,omitempty"`
	Dst     string `json:"dst,omitempty"`
	DstPort string `json:"dstPort,omitempty"`
	Options string `json:"options,omitempty"` // established, log, an ICMP type...
	Remark  string `json:"remark,omitempty"`
	Line    string `json:"line"`
	// Unread is set when SwitchDesk couldn't read every part of the rule
	// (an object group, a port name it doesn't know). Such a rule is never
	// taken to match or not to match: answers that depend on it say so.
	Unread bool `json:"unread,omitempty"`
	m      aceMatch
}

// ACLUse is one place an ACL is applied.
type ACLUse struct {
	ACL  string `json:"acl"`
	Kind string `json:"kind"` // ip, ipv6, mac
	VLAN int    `json:"vlan,omitempty"`
	Port string `json:"port,omitempty"`
	Dir  string `json:"dir"` // as the config says it
	// Scope is what the ACL filters there: routed-in, routed-out (traffic
	// the switch routes into or out of a VLAN), vlan-in, vlan-out (all
	// traffic entering or leaving a VLAN), port-in, port-out.
	Scope string `json:"scope"`
}

// Where names the place in a few words: "VLAN 10 in (routed)".
func (u ACLUse) Where() string {
	place := "port " + u.Port
	if u.VLAN > 0 {
		place = fmt.Sprintf("VLAN %d", u.VLAN)
	}
	switch u.Scope {
	case "routed-in":
		return place + " in (routed)"
	case "routed-out":
		return place + " out (routed)"
	case "vlan-in", "port-in":
		return place + " in"
	case "vlan-out", "port-out":
		return place + " out"
	}
	return place + " " + u.Dir
}

// ACL is one access list with the places it's applied.
type ACL struct {
	Name  string    `json:"name"`
	Kind  string    `json:"kind"` // ip (extended), standard, ipv6, mac
	Rules []ACLRule `json:"rules"`
	Uses  []ACLUse  `json:"uses"`
}

// ACLFinding is something worth a look in an ACL.
type ACLFinding struct {
	ACL      string `json:"acl"`
	Seq      int    `json:"seq,omitempty"`
	Severity string `json:"severity"` // warning, info
	Title    string `json:"title"`
	Detail   string `json:"detail"`
}

// VLANSubnet is an IPv4 address the switch has on a VLAN.
type VLANSubnet struct {
	VLAN   int    `json:"vlan"`
	Name   string `json:"name,omitempty"`
	CIDR   string `json:"cidr"` // 172.16.10.0/24
	IP     string `json:"ip"`   // the switch's own address there
	net    uint32
	mask   uint32
	prefix int
}

// Contains reports whether ip is in the subnet.
func (s VLANSubnet) Contains(ip uint32) bool { return ip&s.mask == s.net }

// ACLSet is everything about ACLs in one switch's config.
type ACLSet struct {
	ACLs     []ACL        `json:"acls"`
	Missing  []ACLUse     `json:"missing,omitempty"` // applied, but not in the config
	Findings []ACLFinding `json:"findings"`
	// Routing is set when the switch routes between its VLANs.
	Routing bool         `json:"routing"`
	Subnets []VLANSubnet `json:"subnets"`
}

// ACL returns the list with this name, or nil.
func (s *ACLSet) ACL(name string) *ACL {
	for i := range s.ACLs {
		if s.ACLs[i].Name == name {
			return &s.ACLs[i]
		}
	}
	return nil
}

// UsesOn lists the IPv4 ACL uses on a VLAN with one of the scopes.
func (s *ACLSet) UsesOn(vlan int, scopes ...string) []ACLUse {
	var out []ACLUse
	for _, a := range s.ACLs {
		for _, u := range a.Uses {
			if u.VLAN == vlan && u.Kind == "ip" {
				for _, sc := range scopes {
					if u.Scope == sc {
						out = append(out, u)
					}
				}
			}
		}
	}
	return out
}

// SubnetOf returns the VLAN subnet holding ip.
func (s *ACLSet) SubnetOf(ip uint32) (VLANSubnet, bool) {
	best, ok := VLANSubnet{}, false
	for _, n := range s.Subnets {
		if n.Contains(ip) && (!ok || n.prefix > best.prefix) {
			best, ok = n, true
		}
	}
	return best, ok
}

// ParseACLs reads the ACLs of an AOS-S or AOS-CX config. It returns nil
// when the config has nothing about ACLs and no VLAN addresses.
func ParseACLs(f Family, cfg string) *ACLSet {
	if strings.TrimSpace(cfg) == "" || (f != FamilyAOSS && f != FamilyAOSCX) {
		return nil
	}
	s := &ACLSet{ACLs: []ACL{}, Findings: []ACLFinding{}, Subnets: []VLANSubnet{}}
	byName := map[string]int{}
	var uses []ACLUse
	names := map[int]string{}
	addSubnet := func(vlan int, spec string) {
		if n, ok := parseVLANAddr(vlan, spec); ok {
			s.Subnets = append(s.Subnets, n)
		}
	}
	for _, b := range splitConfig(cfg) {
		h := b.header
		switch {
		case f == FamilyAOSS && h == "ip routing":
			s.Routing = true
		case f == FamilyAOSS && strings.HasPrefix(h, "ip access-list "):
			kind, name := "ip", ""
			rest := strings.TrimPrefix(h, "ip access-list ")
			switch {
			case strings.HasPrefix(rest, "extended "):
				name = unquote(strings.TrimPrefix(rest, "extended "))
			case strings.HasPrefix(rest, "standard "):
				kind, name = "standard", unquote(strings.TrimPrefix(rest, "standard "))
			default:
				name = unquote(rest)
			}
			byName[name] = len(s.ACLs)
			s.ACLs = append(s.ACLs, ACL{Name: name, Kind: kind, Rules: parseACEs(f, kind, b.lines)})
		case f == FamilyAOSS && strings.HasPrefix(h, "ipv6 access-list "):
			name := unquote(strings.TrimPrefix(h, "ipv6 access-list "))
			byName["v6:"+name] = len(s.ACLs)
			s.ACLs = append(s.ACLs, ACL{Name: name, Kind: "ipv6", Rules: rawACEs(b.lines)})
		case f == FamilyAOSCX && strings.HasPrefix(h, "access-list "):
			fs := strings.Fields(h)
			if len(fs) < 3 {
				continue
			}
			kind, name := fs[1], unquote(strings.Join(fs[2:], " "))
			key := name
			if kind != "ip" {
				key = kind + ":" + name
			}
			byName[key] = len(s.ACLs)
			if kind == "ip" {
				s.ACLs = append(s.ACLs, ACL{Name: name, Kind: "ip", Rules: parseACEs(f, "ip", b.lines)})
			} else {
				s.ACLs = append(s.ACLs, ACL{Name: name, Kind: kind, Rules: rawACEs(b.lines)})
			}
		case vlanHeaderRe.MatchString(h):
			id, _ := strconv.Atoi(vlanHeaderRe.FindStringSubmatch(h)[1])
			for _, l := range b.lines {
				switch {
				case strings.HasPrefix(l, "name "):
					names[id] = unquote(strings.TrimPrefix(l, "name "))
				case f == FamilyAOSS && strings.HasPrefix(l, "ip address "):
					addSubnet(id, strings.TrimPrefix(l, "ip address "))
				}
				if u, ok := parseACLUse(f, l); ok {
					u.VLAN = id
					u.Scope = aclScope(f, true, false, u.Dir)
					uses = append(uses, u)
				}
			}
		case strings.HasPrefix(h, "interface "):
			port := strings.TrimSpace(strings.TrimPrefix(h, "interface "))
			svi := 0
			if f == FamilyAOSCX && strings.HasPrefix(port, "vlan") {
				svi, _ = strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(port, "vlan")))
			}
			port = strings.ReplaceAll(port, "lag ", "lag")
			for _, l := range b.lines {
				if svi > 0 && strings.HasPrefix(l, "ip address ") {
					addSubnet(svi, strings.TrimPrefix(l, "ip address "))
					s.Routing = true
				}
				if u, ok := parseACLUse(f, l); ok {
					if svi > 0 {
						u.VLAN = svi
						u.Scope = aclScope(f, false, true, u.Dir)
					} else {
						u.Port = port
						u.Scope = aclScope(f, false, false, u.Dir)
					}
					uses = append(uses, u)
				}
			}
		}
	}
	for i := range s.Subnets {
		s.Subnets[i].Name = names[s.Subnets[i].VLAN]
	}
	for _, u := range uses {
		key := u.ACL
		if u.Kind != "ip" {
			key = u.Kind + ":" + u.ACL
		}
		i, ok := byName[key]
		if !ok && u.Kind == "ip" {
			// AOS-S applies standard and extended lists with the same command
			i, ok = byName[u.ACL]
		}
		if !ok {
			s.Missing = append(s.Missing, u)
			continue
		}
		s.ACLs[i].Uses = append(s.ACLs[i].Uses, u)
	}
	if len(s.ACLs) == 0 && len(s.Missing) == 0 && len(s.Subnets) == 0 {
		return nil
	}
	sort.SliceStable(s.Subnets, func(i, j int) bool { return s.Subnets[i].VLAN < s.Subnets[j].VLAN })
	s.Findings = aclFindings(f, s)
	return s
}

// parseVLANAddr reads "172.16.10.1 255.255.255.0" or "10.1.1.1/24".
func parseVLANAddr(vlan int, spec string) (VLANSubnet, bool) {
	fs := strings.Fields(spec)
	if len(fs) == 0 {
		return VLANSubnet{}, false
	}
	var ip, mask uint32
	var ok bool
	if i := strings.IndexByte(fs[0], '/'); i > 0 {
		ip, ok = ip4(fs[0][:i])
		n, err := strconv.Atoi(fs[0][i+1:])
		if !ok || err != nil || n < 0 || n > 32 {
			return VLANSubnet{}, false
		}
		mask = prefixMask(n)
	} else {
		if len(fs) < 2 {
			return VLANSubnet{}, false
		}
		var mok bool
		ip, ok = ip4(fs[0])
		mask, mok = ip4(fs[1])
		if !ok || !mok || (^mask+1)&^mask != 0 {
			return VLANSubnet{}, false
		}
	}
	p := bits.OnesCount32(mask)
	return VLANSubnet{VLAN: vlan, CIDR: fmt.Sprintf("%s/%d", ipStr(ip&mask), p), IP: ipStr(ip), net: ip & mask, mask: mask, prefix: p}, true
}

func parseACLUse(f Family, l string) (ACLUse, bool) {
	fs := strings.Fields(l)
	if f == FamilyAOSS {
		// ip access-group "NAME" in
		if len(fs) >= 4 && (fs[0] == "ip" || fs[0] == "ipv6") && fs[1] == "access-group" {
			name := unquote(strings.Join(fs[2:len(fs)-1], " "))
			kind := "ip"
			if fs[0] == "ipv6" {
				kind = "ipv6"
			}
			return ACLUse{ACL: name, Kind: kind, Dir: fs[len(fs)-1]}, true
		}
		if len(fs) >= 3 && fs[0] == "mac-access-group" {
			return ACLUse{ACL: unquote(strings.Join(fs[1:len(fs)-1], " ")), Kind: "mac", Dir: fs[len(fs)-1]}, true
		}
		return ACLUse{}, false
	}
	// apply access-list ip NAME in
	if len(fs) >= 5 && fs[0] == "apply" && fs[1] == "access-list" {
		return ACLUse{ACL: unquote(strings.Join(fs[3:len(fs)-1], " ")), Kind: fs[2], Dir: fs[len(fs)-1]}, true
	}
	return ACLUse{}, false
}

func aclScope(f Family, vlanCtx, svi bool, dir string) string {
	if vlanCtx {
		if f == FamilyAOSS {
			switch dir {
			case "in":
				return "routed-in"
			case "out":
				return "routed-out"
			case "vlan", "vlan-in":
				return "vlan-in"
			case "vlan-out":
				return "vlan-out"
			}
			return dir
		}
		if dir == "out" {
			return "vlan-out"
		}
		return "vlan-in"
	}
	if svi {
		if strings.HasSuffix(dir, "out") {
			return "routed-out"
		}
		return "routed-in"
	}
	switch dir {
	case "routed-in", "routed-out":
		return dir
	case "out":
		return "port-out"
	}
	return "port-in"
}

// ---------- rules ----------

type portRange struct{ lo, hi int }

type addrSet struct{ base, wild uint32 } // wild: bits that may be anything

func (a addrSet) has(ip uint32) bool      { return (ip^a.base)&^a.wild == 0 }
func (a addrSet) covers(b addrSet) bool   { return b.wild&^a.wild == 0 && (a.base^b.base)&^a.wild == 0 }
func (a addrSet) overlaps(b addrSet) bool { return (a.base^b.base)&^(a.wild|b.wild) == 0 }
func (a addrSet) isAny() bool             { return a.wild == 0xffffffff }

type aceMatch struct {
	ok          bool
	proto       int // -1 any IP protocol
	src, dst    addrSet
	sports      []portRange // nil: any
	dports      []portRange
	established bool
	icmpType    int  // -1 any
	extra       bool // options that narrow the match (tos, precedence, flags...)
}

var protoNums = map[string]int{"ip": -1, "any": -1, "icmp": 1, "igmp": 2, "ip-in-ip": 4, "tcp": 6, "udp": 17, "ipv6-in-ip": 41, "gre": 47, "esp": 50, "ah": 51, "ospf": 89, "pim": 103, "vrrp": 112, "sctp": 132}

// ProtoNumber turns tcp, udp, icmp or a number into the IP protocol number.
func ProtoNumber(p string) (int, bool) {
	p = strings.ToLower(strings.TrimSpace(p))
	if n, ok := protoNums[p]; ok {
		return n, true
	}
	n, err := strconv.Atoi(p)
	return n, err == nil && n >= 0 && n <= 255
}

var portNames = map[string]int{"ftp-data": 20, "ftp": 21, "ssh": 22, "telnet": 23, "smtp": 25, "tacacs": 49, "domain": 53, "dns": 53, "bootps": 67, "bootpc": 68, "tftp": 69, "www": 80, "http": 80, "kerberos": 88, "pop3": 110, "sunrpc": 111, "ntp": 123, "netbios-ns": 137, "netbios-dgm": 138, "netbios-ssn": 139, "imap": 143, "imap4": 143, "snmp": 161, "snmp-trap": 162, "snmptrap": 162, "bgp": 179, "ldap": 389, "https": 443, "microsoft-ds": 445, "isakmp": 500, "syslog": 514, "rip": 520, "ldaps": 636, "radius": 1812, "radius-acct": 1813}

var icmpNames = map[string]int{"echo-reply": 0, "unreachable": 3, "destination-unreachable": 3, "source-quench": 4, "redirect": 5, "echo": 8, "echo-request": 8, "router-advertisement": 9, "router-solicitation": 10, "time-exceeded": 11, "ttl-exceeded": 11, "parameter-problem": 12, "timestamp-request": 13, "timestamp-reply": 14}

func portNum(t string) (int, bool) {
	if n, err := strconv.Atoi(t); err == nil && n >= 0 && n <= 65535 {
		return n, true
	}
	n, ok := portNames[strings.ToLower(t)]
	return n, ok
}

func ip4(s string) (uint32, bool) {
	ip := net.ParseIP(s)
	if ip == nil || ip.To4() == nil || !strings.Contains(s, ".") {
		return 0, false
	}
	v := ip.To4()
	return uint32(v[0])<<24 | uint32(v[1])<<16 | uint32(v[2])<<8 | uint32(v[3]), true
}

// ParseIPv4 reads a dotted IPv4 address.
func ParseIPv4(s string) (uint32, bool) { return ip4(strings.TrimSpace(s)) }

func ipStr(v uint32) string {
	return fmt.Sprintf("%d.%d.%d.%d", v>>24, v>>16&255, v>>8&255, v&255)
}

func prefixMask(n int) uint32 {
	if n <= 0 {
		return 0
	}
	return ^uint32(0) << (32 - n)
}

func (a addrSet) String() string {
	switch {
	case a.isAny():
		return "any"
	case a.wild == 0:
		return ipStr(a.base)
	case (a.wild+1)&a.wild == 0:
		return fmt.Sprintf("%s/%d", ipStr(a.base&^a.wild), 32-bits.OnesCount32(a.wild))
	}
	return ipStr(a.base) + " wildcard " + ipStr(a.wild)
}

func portsString(p []portRange) string {
	if p == nil {
		return ""
	}
	if len(p) == 2 && p[0].lo == 0 && p[1].hi == 65535 && p[0].hi+2 == p[1].lo {
		return fmt.Sprintf("not %d", p[0].hi+1)
	}
	var out []string
	for _, r := range p {
		switch {
		case r.lo == r.hi:
			out = append(out, strconv.Itoa(r.lo))
		case r.lo == 0:
			out = append(out, fmt.Sprintf("below %d", r.hi+1))
		case r.hi == 65535:
			out = append(out, fmt.Sprintf("above %d", r.lo-1))
		default:
			out = append(out, fmt.Sprintf("%d-%d", r.lo, r.hi))
		}
	}
	return strings.Join(out, ", ")
}

func rawACEs(lines []string) []ACLRule {
	out := []ACLRule{}
	for _, l := range lines {
		r := ACLRule{Line: l, Unread: true}
		fs := strings.Fields(l)
		if len(fs) > 0 {
			if n, err := strconv.Atoi(fs[0]); err == nil {
				r.Seq = n
				fs = fs[1:]
			}
		}
		if len(fs) > 0 {
			r.Action = fs[0]
		}
		out = append(out, r)
	}
	return out
}

func parseACEs(f Family, kind string, lines []string) []ACLRule {
	out := []ACLRule{}
	for _, l := range lines {
		r := parseACE(f, kind, l)
		if r.Seq == 0 {
			r.Seq = (len(out) + 1) * 10
		}
		out = append(out, r)
	}
	return out
}

// parseACE reads one rule, such as
//
//	40 permit tcp 172.16.100.0 0.0.0.255 172.16.30.0 0.0.0.255 established
//	10 permit tcp 10.0.0.0/255.255.255.0 any eq 22 count
func parseACE(f Family, kind, line string) ACLRule {
	r := ACLRule{Line: line}
	fs := strings.Fields(line)
	if len(fs) > 0 {
		if n, err := strconv.Atoi(fs[0]); err == nil {
			r.Seq = n
			fs = fs[1:]
		}
	}
	if len(fs) == 0 {
		r.Unread = true
		return r
	}
	r.Action = strings.ToLower(fs[0])
	if r.Action == "remark" || r.Action == "comment" {
		r.Action = "remark"
		r.Remark = unquote(strings.Join(fs[1:], " "))
		return r
	}
	if r.Action != "permit" && r.Action != "deny" {
		r.Unread = true
		return r
	}
	toks := fs[1:]
	m := aceMatch{proto: -1, icmpType: -1}
	bad := false
	addr := func() addrSet {
		if len(toks) == 0 {
			bad = true
			return addrSet{}
		}
		t := toks[0]
		toks = toks[1:]
		switch {
		case t == "any":
			return addrSet{0, 0xffffffff}
		case t == "host" && len(toks) > 0:
			ip, ok := ip4(toks[0])
			toks = toks[1:]
			if !ok {
				bad = true
			}
			return addrSet{ip, 0}
		case strings.Contains(t, "/"):
			i := strings.IndexByte(t, '/')
			ip, ok := ip4(t[:i])
			if !ok {
				bad = true
				return addrSet{}
			}
			if n, err := strconv.Atoi(t[i+1:]); err == nil && n >= 0 && n <= 32 {
				w := ^prefixMask(n)
				return addrSet{ip &^ w, w}
			}
			mask, ok := ip4(t[i+1:])
			if !ok {
				bad = true
				return addrSet{}
			}
			if f == FamilyAOSS {
				return addrSet{ip &^ mask, mask} // written as a wildcard
			}
			return addrSet{ip & mask, ^mask}
		}
		ip, ok := ip4(t)
		if !ok {
			bad = true
			return addrSet{}
		}
		if f == FamilyAOSS && len(toks) > 0 {
			if w, ok := ip4(toks[0]); ok {
				toks = toks[1:]
				return addrSet{ip &^ w, w}
			}
		}
		return addrSet{ip, 0} // a lone address is one host
	}
	ports := func() []portRange {
		if len(toks) == 0 {
			return nil
		}
		op := toks[0]
		switch op {
		case "eq", "neq", "lt", "gt":
			if len(toks) < 2 {
				bad = true
				return nil
			}
			n, ok := portNum(toks[1])
			toks = toks[2:]
			if !ok {
				bad = true
				return nil
			}
			switch op {
			case "eq":
				return []portRange{{n, n}}
			case "neq":
				var p []portRange
				if n > 0 {
					p = append(p, portRange{0, n - 1})
				}
				if n < 65535 {
					p = append(p, portRange{n + 1, 65535})
				}
				return p
			case "lt":
				if n == 0 {
					bad = true
					return nil
				}
				return []portRange{{0, n - 1}}
			default:
				if n == 65535 {
					bad = true
					return nil
				}
				return []portRange{{n + 1, 65535}}
			}
		case "range":
			if len(toks) < 3 {
				bad = true
				return nil
			}
			a, ok1 := portNum(toks[1])
			b, ok2 := portNum(toks[2])
			toks = toks[3:]
			if !ok1 || !ok2 || a > b {
				bad = true
				return nil
			}
			return []portRange{{a, b}}
		case "group":
			toks = toks[min(2, len(toks)):]
			bad = true
			return nil
		}
		return nil
	}
	if kind == "standard" {
		m.src = addr()
		m.dst = addrSet{0, 0xffffffff}
	} else {
		if len(toks) == 0 {
			r.Unread = true
			return r
		}
		p, ok := ProtoNumber(toks[0])
		if !ok {
			bad = true
		}
		m.proto = p
		r.Proto = strings.ToLower(toks[0])
		if r.Proto == "any" {
			r.Proto = "ip"
		}
		toks = toks[1:]
		if len(toks) > 0 && toks[0] == "group" {
			bad = true
		}
		m.src = addr()
		if m.proto == 6 || m.proto == 17 || m.proto == 132 {
			m.sports = ports()
		}
		if len(toks) > 0 && toks[0] == "group" {
			bad = true
		}
		m.dst = addr()
		if m.proto == 6 || m.proto == 17 || m.proto == 132 {
			m.dports = ports()
		}
	}
	var opts []string
	for i := 0; i < len(toks); i++ {
		t := strings.ToLower(toks[i])
		switch {
		case t == "log" || t == "count" || t == "log-deny":
			opts = append(opts, t)
		case t == "established" && m.proto == 6:
			m.established = true
			opts = append(opts, t)
		case m.proto == 1 && i == 0 && m.icmpType < 0:
			if n, err := strconv.Atoi(t); err == nil {
				m.icmpType = n
				opts = append(opts, "icmp type "+t)
				if i+1 < len(toks) {
					if _, err := strconv.Atoi(toks[i+1]); err == nil {
						m.extra = true // an ICMP code narrows it further
						i++
					}
				}
			} else if n, ok := icmpNames[t]; ok {
				m.icmpType = n
				opts = append(opts, t)
			} else {
				m.extra = true
				opts = append(opts, t)
			}
		default:
			// precedence, tos, dscp, fragments, TCP flags, ttl...: they only
			// make the rule match less
			m.extra = true
			opts = append(opts, t)
		}
	}
	m.ok = !bad
	r.Unread = bad
	r.Src, r.Dst = m.src.String(), m.dst.String()
	r.SrcPort, r.DstPort = portsString(m.sports), portsString(m.dports)
	if kind == "standard" {
		r.Proto, r.Dst = "ip", "any"
	}
	r.Options = strings.Join(opts, " ")
	r.m = m
	return r
}

// covers reports whether every packet b matches, a matches too.
func (a aceMatch) covers(b aceMatch) bool {
	if !a.ok || !b.ok || a.extra {
		return false
	}
	if a.proto != -1 && a.proto != b.proto {
		return false
	}
	if !a.src.covers(b.src) || !a.dst.covers(b.dst) {
		return false
	}
	if !portsCover(a.sports, b.sports) || !portsCover(a.dports, b.dports) {
		return false
	}
	if a.established && !b.established {
		return false
	}
	if a.icmpType >= 0 && a.icmpType != b.icmpType {
		return false
	}
	return true
}

func portsCover(a, b []portRange) bool {
	if a == nil {
		return true
	}
	if b == nil {
		return false
	}
	for _, rb := range b {
		in := false
		for _, ra := range a {
			if rb.lo >= ra.lo && rb.hi <= ra.hi {
				in = true
				break
			}
		}
		if !in {
			return false
		}
	}
	return true
}

func portsHave(p []portRange, n int) bool {
	if p == nil {
		return true
	}
	for _, r := range p {
		if n >= r.lo && n <= r.hi {
			return true
		}
	}
	return false
}

// Packet is one packet to test against an ACL.
type Packet struct {
	Proto       int    `json:"proto"`
	Src         uint32 `json:"-"`
	Dst         uint32 `json:"-"`
	SrcPort     int    `json:"srcPort"`
	DstPort     int    `json:"dstPort"`
	Established bool   `json:"established"` // a TCP packet with ACK or RST set
	ICMPType    int    `json:"icmpType"`
}

func (a aceMatch) matches(p Packet) bool {
	if a.proto != -1 && a.proto != p.Proto {
		return false
	}
	if !a.src.has(p.Src) || !a.dst.has(p.Dst) {
		return false
	}
	if p.Proto == 6 || p.Proto == 17 || p.Proto == 132 {
		if !portsHave(a.sports, p.SrcPort) || !portsHave(a.dports, p.DstPort) {
			return false
		}
	}
	if a.established && !(p.Proto == 6 && p.Established) {
		return false
	}
	if a.icmpType >= 0 && a.icmpType != p.ICMPType {
		return false
	}
	return true
}

// ACLDecision is what an ACL does with a packet.
type ACLDecision struct {
	Permit bool   `json:"permit"`
	Seq    int    `json:"seq"`  // 0: nothing matched, the implicit deny at the end
	Rule   string `json:"rule"` // the rule line that decided
	// Unsure is set when a rule SwitchDesk couldn't read fully comes before
	// the deciding one and might have matched first.
	Unsure bool `json:"unsure,omitempty"`
}

// Decide runs the packet through the rules: the first match wins, and
// nothing matching means deny.
func (a *ACL) Decide(p Packet) ACLDecision {
	unsure := false
	for _, r := range a.Rules {
		if r.Action == "remark" {
			continue
		}
		if r.Unread || !r.m.ok || r.m.extra {
			if r.Unread || !r.m.ok || r.m.matchesIgnoringExtra(p) {
				unsure = true
			}
			continue
		}
		if r.m.matches(p) {
			return ACLDecision{Permit: r.Action == "permit", Seq: r.Seq, Rule: r.Line, Unsure: unsure}
		}
	}
	return ACLDecision{Permit: false, Unsure: unsure}
}

func (a aceMatch) matchesIgnoringExtra(p Packet) bool {
	b := a
	b.extra = false
	return b.matches(p)
}

// ---------- findings ----------

func aclFindings(f Family, s *ACLSet) []ACLFinding {
	out := []ACLFinding{}
	add := func(acl string, seq int, sev, title, detail string) {
		out = append(out, ACLFinding{ACL: acl, Seq: seq, Severity: sev, Title: title, Detail: detail})
	}
	subnet := map[int][]VLANSubnet{}
	for _, n := range s.Subnets {
		subnet[n.VLAN] = append(subnet[n.VLAN], n)
	}
	for _, u := range s.Missing {
		add(u.ACL, 0, "warning", fmt.Sprintf("%s is applied on %s, but isn't in the config", u.ACL, u.Where()),
			"The switch filters with a list SwitchDesk can't see. Check the name, or remove the line that applies it.")
	}
	for _, a := range s.ACLs {
		if a.Kind != "ip" && a.Kind != "standard" {
			continue
		}
		permits, rules := 0, 0
		for _, r := range a.Rules {
			if r.Action == "permit" {
				permits++
			}
			if r.Action == "permit" || r.Action == "deny" {
				rules++
			}
		}
		switch {
		case len(a.Uses) == 0:
			add(a.Name, 0, "info", fmt.Sprintf("%s isn't applied anywhere", a.Name),
				"No VLAN or port uses it in this config, so it filters nothing here, unless a RADIUS server or a user role hands it out.")
		case rules > 0 && permits == 0:
			add(a.Name, 0, "warning", fmt.Sprintf("%s only denies", a.Name),
				fmt.Sprintf("It has no permit rule, so everything where it's applied is blocked: %s.", usesText(a.Uses)))
		case rules == 0:
			add(a.Name, 0, "warning", fmt.Sprintf("%s is empty", a.Name),
				fmt.Sprintf("An ACL with no rules ends in the implicit deny, so it blocks everything where it's applied: %s.", usesText(a.Uses)))
		}
		if f == FamilyAOSS && !s.Routing {
			for _, u := range a.Uses {
				if u.Scope == "routed-in" || u.Scope == "routed-out" {
					add(a.Name, 0, "info", fmt.Sprintf("%s on %s has no effect", a.Name, u.Where()),
						"It's applied to routed traffic, but IP routing is off on this switch. Use \"vlan\" instead of \"in\" to filter traffic inside the VLAN.")
					break
				}
			}
		}
		// earlier rules that already catch everything a later rule would
		for j, rj := range a.Rules {
			if rj.Action != "permit" && rj.Action != "deny" || !rj.m.ok {
				continue
			}
			for _, ri := range a.Rules[:j] {
				if ri.Action != "permit" && ri.Action != "deny" || !ri.m.covers(rj.m) {
					continue
				}
				if ri.Action == rj.Action {
					detail := fmt.Sprintf("Rule %d already permits everything it would. It can go.", ri.Seq)
					if ri.Action == "deny" {
						detail = fmt.Sprintf("Rule %d already denies everything it would. It can go.", ri.Seq)
					}
					add(a.Name, rj.Seq, "info", fmt.Sprintf("Rule %d in %s is never used", rj.Seq, a.Name), detail)
				} else {
					detail := fmt.Sprintf("Rule %d comes first and already permits all of it, so this deny never happens. Move it up if it's meant to work.", ri.Seq)
					if ri.Action == "deny" {
						detail = fmt.Sprintf("Rule %d comes first and already denies all of it, so this permit never happens. Move it up if it's meant to work.", ri.Seq)
					}
					add(a.Name, rj.Seq, "warning", fmt.Sprintf("Rule %d in %s never matches", rj.Seq, a.Name), detail)
				}
				break
			}
		}
		// rules whose addresses can't occur where the list is applied
		if len(a.Uses) == 0 {
			continue
		}
		for _, r := range a.Rules {
			if r.Action != "permit" && r.Action != "deny" || !r.m.ok {
				continue
			}
			possible, known := false, true
			var where []string
			for _, u := range a.Uses {
				nets := subnet[u.VLAN]
				if u.VLAN == 0 || len(nets) == 0 || !strings.HasPrefix(u.Scope, "routed") && !strings.HasPrefix(u.Scope, "vlan") {
					known = false
					break
				}
				side := r.m.src
				if strings.HasSuffix(u.Scope, "-out") {
					side = r.m.dst
				}
				for _, n := range nets {
					if side.overlaps(addrSet{n.net, ^n.mask}) {
						possible = true
					}
				}
				where = append(where, fmt.Sprintf("VLAN %d (%s)", u.VLAN, nets[0].CIDR))
			}
			if known && !possible {
				detail := fmt.Sprintf("Its source is outside %s, so it only matters for traffic from other subnets arriving there, such as through a router behind it.", strings.Join(dedupe(where), ", "))
				if strings.HasSuffix(a.Uses[0].Scope, "-out") {
					detail = fmt.Sprintf("Its destination is outside %s, so it only matters for traffic to other subnets leaving there, such as to a router behind it.", strings.Join(dedupe(where), ", "))
				}
				add(a.Name, r.Seq, "info", fmt.Sprintf("Rule %d in %s doesn't fit where it's applied", r.Seq, a.Name), detail)
			}
		}
	}
	return out
}

func usesText(u []ACLUse) string {
	var w []string
	for _, x := range u {
		w = append(w, x.Where())
	}
	return strings.Join(w, ", ")
}

func dedupe(l []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range l {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// SameRules reports whether two ACLs have the same rules, ignoring remarks.
func SameRules(a, b ACL) bool {
	strip := func(x ACL) []string {
		var out []string
		for _, r := range x.Rules {
			if r.Action != "remark" {
				out = append(out, strings.Join(strings.Fields(r.Line), " "))
			}
		}
		return out
	}
	sa, sb := strip(a), strip(b)
	if len(sa) != len(sb) {
		return false
	}
	for i := range sa {
		if sa[i] != sb[i] {
			return false
		}
	}
	return true
}
