package core

import (
	"net"
	"regexp"
	"sort"
	"strings"

	"github.com/jaba0x/switchdesk/internal/aruba"
	"github.com/jaba0x/switchdesk/internal/store"
)

type Node struct {
	ID       string   `json:"id"`
	Label    string   `json:"label"`
	Kind     string   `json:"kind"` // switch, external-switch, router, ap, phone, host
	Managed  bool     `json:"managed"`
	Host     string   `json:"host"`
	Model    string   `json:"model"`
	Online   bool     `json:"online"`
	Disabled bool     `json:"disabled"`
	Severity Severity `json:"severity"`
	Issues   int      `json:"issues"`
	StpRoot  bool     `json:"stpRoot"`
	X        *float64 `json:"x,omitempty"`
	Y        *float64 `json:"y,omitempty"`
}

type Edge struct {
	ID        string   `json:"id"`
	From      string   `json:"from"`
	To        string   `json:"to"`
	FromPort  string   `json:"fromPort"`
	ToPort    string   `json:"toPort"`
	Protocols []string `json:"protocols"`
	Blocking  bool     `json:"blocking"`
	Up        bool     `json:"up"`
}

type Topology struct {
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
}

type switchInfo struct {
	sw     store.Switch
	snap   *aruba.Snapshot
	online bool
	issues []Issue
}

func buildTopology(infos []switchInfo, layout map[string]store.Point, showEndpoints bool) Topology {
	idx := map[string]string{} // match key -> node id
	ext := &extIndex{short: map[string]string{}, macs: map[string][]string{}, ips: map[string][]string{}, at: map[string]map[string]bool{}}
	macs := map[string]map[string]bool{} // node id -> MACs that switch is known by
	nodes := map[string]*Node{}
	for _, in := range infos {
		n := &Node{ID: in.sw.ID, Label: displayName(in.sw, in.snap), Kind: "switch", Managed: true, Host: in.sw.Host, Online: in.online, Disabled: in.sw.Disabled}
		idx["ip:"+in.sw.Host] = in.sw.ID
		if in.snap != nil {
			n.Model = in.snap.Facts.Model
			n.StpRoot = in.snap.STP.Enabled && in.snap.STP.IsRoot
			if h := strings.ToLower(in.snap.Facts.Hostname); h != "" {
				idx["name:"+h] = in.sw.ID
			}
			for _, m := range []string{in.snap.Facts.BaseMAC, in.snap.STP.BridgeMAC} {
				if mac := aruba.NormMAC(m); mac != "" {
					idx["mac:"+mac] = in.sw.ID
					if macs[in.sw.ID] == nil {
						macs[in.sw.ID] = map[string]bool{}
					}
					macs[in.sw.ID][mac] = true
				}
			}
		}
		if n.Label != "" {
			idx["name:"+strings.ToLower(n.Label)] = in.sw.ID
		}
		n.Issues = len(in.issues)
		n.Severity = Info
		for _, is := range in.issues {
			if is.Severity.rank() < n.Severity.rank() {
				n.Severity = is.Severity
			}
		}
		if len(in.issues) == 0 {
			n.Severity = ""
		}
		nodes[n.ID] = n
	}

	// A chassis MAC is unique; an IP address or a name isn't. Branches behind
	// routers often reuse the same private subnets and switch names, so a
	// neighbor that matches a managed switch by IP or name is only taken to be
	// that switch when its chassis MAC doesn't say otherwise.
	// A stack can advertise a MAC we never read, so a disagreeing MAC is still
	// accepted when the other switch reports the link back.
	byID := map[string]switchInfo{}
	for _, in := range infos {
		byID[in.sw.ID] = in
	}
	seesBack := func(id, reporter string) bool {
		other, me := byID[id], byID[reporter]
		if other.snap == nil {
			return false
		}
		for _, nb := range other.snap.Neighbors {
			if (nb.MgmtIP != "" && nb.MgmtIP == me.sw.Host) || macs[reporter][aruba.NormMAC(nb.ChassisID)] {
				return true
			}
		}
		return false
	}
	chassis := func(nb aruba.Neighbor) string { return aruba.NormMAC(nb.ChassisID) }
	var reporter string
	agrees := func(id string, nb aruba.Neighbor) bool {
		mac := chassis(nb)
		if mac == "" || len(macs[id]) == 0 || macs[id][mac] {
			return true
		}
		return seesBack(id, reporter)
	}
	resolve := func(nb aruba.Neighbor) (string, bool) {
		if mac := chassis(nb); mac != "" {
			if id, ok := idx["mac:"+mac]; ok {
				return id, true
			}
		}
		if nb.MgmtIP != "" {
			if id, ok := idx["ip:"+nb.MgmtIP]; ok && agrees(id, nb) {
				return id, true
			}
		}
		name := strings.ToLower(nb.SysName)
		if name != "" {
			if id, ok := idx["name:"+name]; ok && agrees(id, nb) {
				return id, true
			}
			// CDP device IDs are often FQDNs, sometimes with the serial number
			if short, _ := extIdentity(nb); short != "" && short != name {
				if id, ok := idx["name:"+short]; ok && agrees(id, nb) {
					return id, true
				}
			}
		}
		// A device that speaks both LLDP and CDP, or is seen by several
		// switches, is reported under different names: a chassis MAC on one,
		// a CDP device ID with the domain or serial number on the other
		// (issue #49). It's one node when a MAC or its short name agrees, or
		// its address does and the names don't disagree.
		short, macs := extIdentity(nb)
		kind := classify(nb)
		// a phone, PC or access point hangs off one port; its LLDP port ID is
		// often its own MAC, which tells phones that share a hostname apart
		// (a device that says nothing about itself isn't assumed to be one)
		endpoint := kind == "phone" || kind == "ap" || strings.Contains(strings.ToLower(nb.Capabilities), "station")
		if endpoint {
			if m := aruba.NormMAC(nb.PortID); m != "" && !contains(macs, m) {
				macs = append(macs, m)
			}
		}
		here := reporter + "|" + nb.LocalPort
		seen := func(id string) string { return ext.seen(idx, id, short, macs, nb.MgmtIP, here) }
		for _, m := range macs {
			if id, ok := idx["extmac:"+m]; ok {
				return seen(id), false
			}
		}
		// The same name is the same device only when nothing says otherwise:
		// other MACs, another address, or (for an endpoint) another port.
		// Phones often share one hostname (issue #54).
		same := func(id string) bool { return ext.same(id, macs, nb.MgmtIP, here, endpoint) }
		if short != "" {
			if id, ok := idx["extname:"+short]; ok && same(id) {
				return seen(id), false
			}
		}
		if nb.MgmtIP != "" {
			if id, ok := idx["extip:"+nb.MgmtIP]; ok && (short == "" || ext.short[id] == "" || ext.short[id] == short) && same(id) {
				return seen(id), false
			}
		}
		key := ""
		switch {
		case len(macs) > 0:
			key = "ext:" + macs[0]
		case name != "":
			key = "ext:" + name
		case nb.MgmtIP != "":
			key = "ext:" + nb.MgmtIP
		default:
			return "", false
		}
		if ext.known(key) && !same(key) {
			// another device under a name already taken
			if nb.MgmtIP != "" {
				key += "@" + nb.MgmtIP
			} else {
				key += "@" + here
			}
		}
		return seen(key), false
	}

	edges := map[string]*Edge{}
	// links already found between two switches, in the order found, so a
	// second report of the same link is matched without scanning every link
	// (that scan made the dashboard take seconds with a few hundred switches)
	byPair := map[[2]string][]string{}
	for _, in := range infos {
		if in.snap == nil {
			continue
		}
		blocking := map[string]bool{}
		for _, p := range in.snap.STP.Ports {
			if p.State == "Blocking" || p.State == "Discarding" {
				blocking[p.Port] = true
			}
		}
		portUp := map[string]bool{}
		for _, p := range in.snap.Ports {
			portUp[p.Name] = p.Up
		}
		reporter = in.sw.ID
		for _, nb := range in.snap.Neighbors {
			to, managed := resolve(nb)
			if to == "" || to == in.sw.ID {
				continue
			}
			kind := classify(nb)
			if !managed {
				if !showEndpoints && (kind == "phone" || kind == "host") {
					continue
				}
				if _, ok := nodes[to]; !ok {
					label := nb.SysName
					if label == "" {
						label = nb.MgmtIP
					}
					nodes[to] = &Node{ID: to, Label: label, Kind: kind, Host: nb.MgmtIP, Model: shorten(nb.Description), Online: true}
				} else if n := nodes[to]; n != nil {
					// the same device seen again: keep the most telling name and details
					if nb.SysName != "" && (n.Label == "" || n.Label == n.Host || strictMAC.MatchString(n.Label)) && !strictMAC.MatchString(nb.SysName) {
						n.Label = nb.SysName
					}
					if n.Host == "" {
						n.Host = nb.MgmtIP
					}
					if n.Model == "" {
						n.Model = shorten(nb.Description)
					}
					if n.Kind == "host" && kind != "host" {
						n.Kind = kind
					}
				}
			}
			remotePort := nb.PortID
			if aruba.NormMAC(remotePort) != "" && nb.PortDescr != "" {
				remotePort = nb.PortDescr
			}
			a, pa, b, pb := in.sw.ID, nb.LocalPort, to, remotePort
			if a > b {
				a, pa, b, pb = b, pb, a, pa
			}
			key := a + "|" + pa + "|" + b + "|" + pb
			// if the other side already reported this link with a different
			// remote-port spelling, merge on the port we know is exact
			pair := [2]string{a, b}
			if _, ok := edges[key]; !ok {
				for _, k := range byPair[pair] {
					e := edges[k]
					if (e.From == in.sw.ID && e.To == to && e.FromPort == nb.LocalPort) || (e.To == in.sw.ID && e.From == to && e.ToPort == nb.LocalPort) {
						key = k
						break
					}
				}
			}
			// a side that didn't say its port (the Instant On portal never
			// does) still merges with a report that did
			if _, ok := edges[key]; !ok {
				for _, k := range byPair[pair] {
					e := edges[k]
					if (e.FromPort == pa || e.FromPort == "" || pa == "") && (e.ToPort == pb || e.ToPort == "" || pb == "") {
						key = k
						break
					}
				}
			}
			e, ok := edges[key]
			if !ok {
				e = &Edge{ID: key, From: a, To: b, FromPort: pa, ToPort: pb, Up: true}
				edges[key] = e
				byPair[pair] = append(byPair[pair], key)
			}
			if e.FromPort == "" {
				e.FromPort = pa
			}
			if e.ToPort == "" {
				e.ToPort = pb
			}
			if !contains(e.Protocols, nb.Protocol) {
				e.Protocols = append(e.Protocols, nb.Protocol)
			}
			if blocking[nb.LocalPort] {
				e.Blocking = true
			}
			if up, ok := portUp[nb.LocalPort]; ok && !up {
				e.Up = false
			}
		}
	}

	// empty lists, not null: a network without links still draws (issue #55)
	t := Topology{Nodes: []Node{}, Edges: []Edge{}}
	for _, n := range nodes {
		if p, ok := layout[n.ID]; ok {
			x, y := p.X, p.Y
			n.X, n.Y = &x, &y
		}
		t.Nodes = append(t.Nodes, *n)
	}
	sort.Slice(t.Nodes, func(i, j int) bool { return t.Nodes[i].ID < t.Nodes[j].ID })
	for _, e := range edges {
		t.Edges = append(t.Edges, *e)
	}
	sort.Slice(t.Edges, func(i, j int) bool { return t.Edges[i].ID < t.Edges[j].ID })
	return t
}

var (
	strictMAC = regexp.MustCompile(`^(?i)([0-9a-f]{2}[:-]?){5}[0-9a-f]{2}$|^(?i)[0-9a-f]{4}\.[0-9a-f]{4}\.[0-9a-f]{4}$`)
	sepMAC    = regexp.MustCompile(`^(?i)sep([0-9a-f]{12})$`)
	cdpSerial = regexp.MustCompile(`\([^()]*\)$`)
)

// extIdentity is how an outside device can be recognised again: its name
// without domain or serial number, and the MACs it reports or is named after.
func extIdentity(nb aruba.Neighbor) (string, []string) {
	var macs []string
	addMAC := func(s string) {
		if m := aruba.NormMAC(s); m != "" && !contains(macs, m) {
			macs = append(macs, m)
		}
	}
	if aruba.NormMAC(nb.ChassisID) != "" {
		addMAC(nb.ChassisID)
	}
	name := strings.ToLower(strings.TrimSpace(nb.SysName))
	switch {
	case strictMAC.MatchString(name):
		addMAC(name)
		return "", macs
	case sepMAC.MatchString(name):
		addMAC(sepMAC.FindStringSubmatch(name)[1]) // Cisco phones: SEP + MAC
	}
	name = strings.TrimSpace(cdpSerial.ReplaceAllString(name, "")) // sw01(FOC1234X0YZ)
	if net.ParseIP(name) == nil {
		if i := strings.IndexByte(name, '.'); i > 0 {
			name = name[:i] // sw01.corp.example
		}
	}
	return name, macs
}

// extIndex remembers what each outside device reported, to recognise it
// again and to tell apart different devices that share a name.
type extIndex struct {
	short map[string]string          // id -> short name
	macs  map[string][]string        // id -> MACs
	ips   map[string][]string        // id -> management addresses
	at    map[string]map[string]bool // id -> "switch|port" it was seen on
}

func (x *extIndex) known(id string) bool { return len(x.at[id]) > 0 }

// same reports whether a neighbor could be the device id: no MAC or address
// disagrees, and an endpoint isn't on another port.
func (x *extIndex) same(id string, macs []string, ip, here string, endpoint bool) bool {
	if macsDiffer(x.macs[id], macs) {
		return false
	}
	if ip != "" && len(x.ips[id]) > 0 && !contains(x.ips[id], ip) {
		return false
	}
	if endpoint && len(x.at[id]) > 0 && !x.at[id][here] {
		return false
	}
	return true
}

// seen records the ways an outside device can be found again, and returns its id.
func (x *extIndex) seen(idx map[string]string, id, name string, macs []string, ip, here string) string {
	for _, m := range macs {
		if _, ok := idx["extmac:"+m]; !ok {
			idx["extmac:"+m] = id
		}
		if !contains(x.macs[id], m) {
			x.macs[id] = append(x.macs[id], m)
		}
	}
	if name != "" {
		if _, ok := idx["extname:"+name]; !ok {
			idx["extname:"+name] = id
		}
		if x.short[id] == "" {
			x.short[id] = name
		}
	}
	if ip != "" {
		if _, ok := idx["extip:"+ip]; !ok {
			idx["extip:"+ip] = id
		}
		if !contains(x.ips[id], ip) {
			x.ips[id] = append(x.ips[id], ip)
		}
	}
	if x.at[id] == nil {
		x.at[id] = map[string]bool{}
	}
	x.at[id][here] = true
	return id
}

// macsDiffer reports whether both sides know MACs and none of them match.
func macsDiffer(a, b []string) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	for _, m := range b {
		if contains(a, m) {
			return false
		}
	}
	return true
}

func classify(nb aruba.Neighbor) string {
	d := strings.ToLower(nb.Description + " " + nb.SysName)
	c := strings.ToLower(nb.Capabilities)
	switch {
	case strings.Contains(d, "phone") || strings.HasPrefix(strings.ToLower(nb.SysName), "sep") || strings.Contains(c, "telephone"):
		return "phone"
	case strings.Contains(d, "access point") || strings.Contains(d, "air-ap") || strings.Contains(d, "instant on ap") ||
		looksLikeAP(d) || strings.Contains(c, "wlan"):
		return "ap"
	case strings.Contains(c, "bridge") || strings.Contains(c, "switch") || strings.Contains(d, "switch"):
		return "external-switch"
	case strings.Contains(c, "router") || strings.Contains(d, "fortigate") || strings.Contains(d, "router") || strings.Contains(d, "mikrotik"):
		return "router"
	}
	return "host"
}

func looksLikeAP(d string) bool {
	for _, k := range []string{" ap-", "ap1", "ap2", "ap3", "ap5", "iap", "instant on ap", "ap22", "ap25", "ap51", "ap6"} {
		if strings.Contains(d, k) {
			return true
		}
	}
	return false
}

func shorten(s string) string {
	if len(s) > 60 {
		return s[:57] + "..."
	}
	return s
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}
