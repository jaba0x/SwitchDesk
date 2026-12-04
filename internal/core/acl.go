package core

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/jaba0x/switchdesk/internal/aruba"
)

// ACLs across the network (issue #48).

type aclSwitch struct {
	id, name, site string
	set            *aruba.ACLSet
}

func (m *Manager) aclSwitches(ids []string) []aclSwitch {
	_, infos, _, _ := m.views()
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	var out []aclSwitch
	for _, in := range infos {
		if in.snap == nil || (len(ids) > 0 && !want[in.sw.ID]) {
			continue
		}
		if set := aruba.ParseACLs(in.snap.Family, in.snap.RunningConfig); set != nil {
			out = append(out, aclSwitch{in.sw.ID, displayName(in.sw, in.snap), in.sw.Site, set})
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].name) < strings.ToLower(out[j].name) })
	return out
}

// NetACLSwitch is one switch's copy of a list.
type NetACLSwitch struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Rules int      `json:"rules"`
	Uses  []string `json:"uses"`
	// Variant numbers the different versions of the list: switches with the
	// same number have the same rules.
	Variant int `json:"variant"`
}

// NetACL is a list name and the switches that have it.
type NetACL struct {
	Name     string         `json:"name"`
	Switches []NetACLSwitch `json:"switches"`
	Differs  bool           `json:"differs"`
}

// NetFinding is an ACL finding with its switch.
type NetFinding struct {
	aruba.ACLFinding
	SwitchID string `json:"switchId"`
	Switch   string `json:"switch"`
}

// NetworkACLs is the ACLs page.
type NetworkACLs struct {
	Lists    []NetACL     `json:"lists"`
	Findings []NetFinding `json:"findings"`
	Switches int          `json:"switches"` // switches whose config was read
}

// NetworkACLs gathers the IPv4 lists of every switch, or of the ones in ids.
func (m *Manager) NetworkACLs(ids []string) NetworkACLs {
	out := NetworkACLs{Lists: []NetACL{}, Findings: []NetFinding{}}
	byName := map[string]*NetACL{}
	var order []string
	versions := map[string][]aruba.ACL{}
	for _, s := range m.aclSwitches(ids) {
		out.Switches++
		for _, f := range s.set.Findings {
			out.Findings = append(out.Findings, NetFinding{f, s.id, s.name})
		}
		for _, a := range s.set.ACLs {
			if a.Kind != "ip" && a.Kind != "standard" {
				continue
			}
			n := byName[a.Name]
			if n == nil {
				n = &NetACL{Name: a.Name}
				byName[a.Name] = n
				order = append(order, a.Name)
			}
			v := 0
			for i, o := range versions[a.Name] {
				if aruba.SameRules(o, a) {
					v = i + 1
					break
				}
			}
			if v == 0 {
				versions[a.Name] = append(versions[a.Name], a)
				v = len(versions[a.Name])
			}
			rules := 0
			for _, r := range a.Rules {
				if r.Action != "remark" {
					rules++
				}
			}
			uses := []string{}
			for _, u := range a.Uses {
				uses = append(uses, u.Where())
			}
			n.Switches = append(n.Switches, NetACLSwitch{ID: s.id, Name: s.name, Rules: rules, Uses: uses, Variant: v})
		}
	}
	sort.Slice(order, func(i, j int) bool { return strings.ToLower(order[i]) < strings.ToLower(order[j]) })
	for _, name := range order {
		n := byName[name]
		n.Differs = len(versions[name]) > 1
		if n.Differs {
			var w []string
			for _, s := range n.Switches {
				w = append(w, fmt.Sprintf("%s (version %d)", s.Name, s.Variant))
			}
			out.Findings = append(out.Findings, NetFinding{ACLFinding: aruba.ACLFinding{ACL: name, Severity: "warning",
				Title:  fmt.Sprintf("%s isn't the same on every switch", name),
				Detail: fmt.Sprintf("There are %d versions: %s.", len(versions[name]), strings.Join(w, ", "))}})
		}
		out.Lists = append(out.Lists, *n)
	}
	return out
}

// ReachQuery asks whether one address can reach another.
type ReachQuery struct {
	Src   string   `json:"src"`
	Dst   string   `json:"dst"`
	Proto string   `json:"proto"` // tcp, udp, icmp
	Port  int      `json:"port"`
	IDs   []string `json:"ids"` // the switches to look at; empty for all
}

// ReachStep is one ACL on the way.
type ReachStep struct {
	SwitchID string `json:"switchId"`
	Switch   string `json:"switch"`
	Where    string `json:"where"`
	ACL      string `json:"acl"`
	Seq      int    `json:"seq"` // 0: the implicit deny at the end
	Rule     string `json:"rule"`
	Permit   bool   `json:"permit"`
	Unsure   bool   `json:"unsure,omitempty"`
	Missing  bool   `json:"missing,omitempty"` // applied but not in the config
}

// ReachLeg is one direction.
type ReachLeg struct {
	From   string      `json:"from"`
	To     string      `json:"to"`
	What   string      `json:"what"` // the protocol and port, in words
	Steps  []ReachStep `json:"steps"`
	Permit bool        `json:"permit"`
	Unsure bool        `json:"unsure,omitempty"`
	Notes  []string    `json:"notes,omitempty"`
}

// ReachResult answers a ReachQuery.
type ReachResult struct {
	// Verdict: allowed, blocked (the request), noreply (the answer is
	// blocked) or unsure
	Verdict string   `json:"verdict"`
	SrcNet  string   `json:"srcNet"` // the source's VLAN, subnet and routing switch
	DstNet  string   `json:"dstNet"`
	Request ReachLeg `json:"request"`
	Reply   ReachLeg `json:"reply"`
	Notes   []string `json:"notes,omitempty"`
}

const ephemeral = 50000

type gw struct {
	sw  aclSwitch
	net aruba.VLANSubnet
}

// CheckReach follows a flow through the ACLs the switches apply.
func (m *Manager) CheckReach(q ReachQuery) (ReachResult, error) {
	src, ok1 := aruba.ParseIPv4(q.Src)
	dst, ok2 := aruba.ParseIPv4(q.Dst)
	if !ok1 || !ok2 {
		return ReachResult{}, errors.New("enter two IPv4 addresses")
	}
	proto, ok := aruba.ProtoNumber(q.Proto)
	if !ok || (proto != 6 && proto != 17 && proto != 1) {
		return ReachResult{}, errors.New("pick TCP, UDP or ICMP")
	}
	if proto != 1 && (q.Port < 1 || q.Port > 65535) {
		return ReachResult{}, errors.New("enter a port from 1 to 65535")
	}
	sws := m.aclSwitches(q.IDs)
	if len(sws) == 0 {
		return ReachResult{}, errors.New("no switch config has been read yet")
	}
	return checkReach(sws, src, dst, proto, q.Port), nil
}

// gateways returns the routing switches with an address in ip's subnet,
// and else any switch that has one.
func gateways(sws []aclSwitch, ip uint32) []gw {
	var routing, other []gw
	for _, s := range sws {
		if n, ok := s.set.SubnetOf(ip); ok {
			if s.set.Routing {
				routing = append(routing, gw{s, n})
			} else {
				other = append(other, gw{s, n})
			}
		}
	}
	if len(routing) > 0 {
		return routing
	}
	return other
}

func netText(g []gw) string {
	if len(g) == 0 {
		return ""
	}
	n := g[0].net
	t := fmt.Sprintf("VLAN %d", n.VLAN)
	if n.Name != "" {
		t += " " + n.Name
	}
	return fmt.Sprintf("%s · %s · %s", t, n.CIDR, g[0].sw.name)
}

func checkReach(sws []aclSwitch, src, dst uint32, proto, port int) ReachResult {
	sg, dg := gateways(sws, src), gateways(sws, dst)
	res := ReachResult{SrcNet: netText(sg), DstNet: netText(dg)}
	req := aruba.Packet{Proto: proto, Src: src, Dst: dst, SrcPort: ephemeral, DstPort: port, ICMPType: 8}
	rep := aruba.Packet{Proto: proto, Src: dst, Dst: src, SrcPort: port, DstPort: ephemeral, Established: true, ICMPType: 0}
	res.Request = leg(sws, sg, dg, req)
	res.Reply = leg(sws, dg, sg, rep)
	res.Request.From, res.Request.To = ipText(src), ipText(dst)
	res.Reply.From, res.Reply.To = ipText(dst), ipText(src)
	switch proto {
	case 6:
		res.Request.What = fmt.Sprintf("TCP %d, new connection", port)
		res.Reply.What = fmt.Sprintf("TCP from port %d, the answer", port)
	case 17:
		res.Request.What = fmt.Sprintf("UDP %d", port)
		res.Reply.What = fmt.Sprintf("UDP from port %d, the answer", port)
	default:
		res.Request.What, res.Reply.What = "ICMP echo (ping)", "ICMP echo reply"
	}
	if len(sg) == 0 && len(dg) == 0 {
		res.Verdict = "unsure"
		res.Notes = append(res.Notes, "Neither address is in a VLAN subnet of the switches SwitchDesk reads, so no ACL on them applies to this traffic as far as their configs show.")
		return res
	}
	if len(sg) == 0 {
		res.Notes = append(res.Notes, fmt.Sprintf("%s isn't in a VLAN subnet of these switches. Only the lists on the way into the VLAN of %s are checked.", ipText(src), ipText(dst)))
	}
	if len(dg) == 0 {
		res.Notes = append(res.Notes, fmt.Sprintf("%s isn't in a VLAN subnet of these switches. The traffic leaves through the routes of %s, and a firewall or router beyond it may filter it too.", ipText(dst), sg[0].sw.name))
	}
	if len(sg) > 1 {
		res.Notes = append(res.Notes, fmt.Sprintf("%d switches have an address in %s; the lists of %s were used.", len(sg), sg[0].net.CIDR, sg[0].sw.name))
	}
	ports := map[string]bool{}
	for _, s := range sws {
		for _, a := range s.set.ACLs {
			for _, u := range a.Uses {
				if u.Port != "" && u.Kind == "ip" {
					ports[s.name+" "+u.Port] = true
				}
			}
		}
	}
	if len(ports) > 0 {
		var l []string
		for p := range ports {
			l = append(l, p)
		}
		sort.Strings(l)
		if len(l) > 4 {
			l = append(l[:4], "…")
		}
		res.Notes = append(res.Notes, fmt.Sprintf("ACLs on single ports (%s) aren't part of this check: SwitchDesk doesn't know which port each address is plugged into.", strings.Join(l, ", ")))
	}
	switch {
	case !res.Request.Permit:
		res.Verdict = "blocked"
	case !res.Reply.Permit:
		res.Verdict = "noreply"
	default:
		res.Verdict = "allowed"
	}
	if res.Request.Unsure || (res.Request.Permit && res.Reply.Unsure) {
		res.Verdict += "-unsure"
	}
	return res
}

func ipText(v uint32) string {
	return fmt.Sprintf("%d.%d.%d.%d", v>>24, v>>16&255, v>>8&255, v&255)
}

// leg follows one direction: into the switches from the source's VLAN,
// routed across, and out into the destination's VLAN.
func leg(sws []aclSwitch, from, to []gw, p aruba.Packet) ReachLeg {
	l := ReachLeg{Permit: true, Steps: []ReachStep{}}
	stopped := false
	try := func(s aclSwitch, uses []aruba.ACLUse) {
		for _, u := range uses {
			if stopped {
				return
			}
			st := ReachStep{SwitchID: s.id, Switch: s.name, Where: u.Where(), ACL: u.ACL}
			if a := s.set.ACL(u.ACL); a != nil {
				d := a.Decide(p)
				st.Seq, st.Rule, st.Permit, st.Unsure = d.Seq, d.Rule, d.Permit, d.Unsure
			} else {
				st.Missing, st.Unsure, st.Permit = true, true, true
			}
			l.Steps = append(l.Steps, st)
			if st.Unsure {
				l.Unsure = true
			}
			if !st.Permit {
				l.Permit = false
				stopped = true
			}
		}
	}
	// lists on every switch that carries the VLAN, for all traffic in it
	vlanACLs := func(g []gw, scope string) {
		if len(g) == 0 {
			return
		}
		n := g[0].net
		for _, s := range sws {
			other := false
			for _, x := range s.set.Subnets {
				// the same VLAN number with another subnet is another network
				other = other || (x.VLAN == n.VLAN && x.CIDR != n.CIDR)
			}
			if other {
				continue
			}
			try(s, s.set.UsesOn(n.VLAN, scope))
		}
	}
	vlanACLs(from, "vlan-in")
	same := len(from) > 0 && len(to) > 0 && from[0].net.CIDR == to[0].net.CIDR
	if same {
		l.Notes = append(l.Notes, "Both are in the same subnet, so the switches don't route this traffic: only VLAN lists apply.")
		return l
	}
	if len(from) > 0 {
		try(from[0].sw, from[0].sw.set.UsesOn(from[0].net.VLAN, "routed-in"))
	}
	if len(to) > 0 {
		if len(from) > 0 && from[0].sw.id != to[0].sw.id {
			l.Notes = append(l.Notes, fmt.Sprintf("Between %s and %s the traffic may pass other routers or a firewall, which aren't checked.", from[0].sw.name, to[0].sw.name))
		}
		try(to[0].sw, to[0].sw.set.UsesOn(to[0].net.VLAN, "routed-out"))
		vlanACLs(to, "vlan-out")
	}
	return l
}
