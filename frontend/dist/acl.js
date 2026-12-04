"use strict";
/* Access control lists (issue #48): a switch's ACLs tab, the network-wide
   ACLs page with its findings, and "Can it get through?". Everything is read
   from the running configs SwitchDesk already collects. */

// ---------- addresses ----------
const ip4n = (s) => {
  const m = /^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$/.exec((s || "").trim());
  if (!m || m.slice(1).some((x) => +x > 255)) return null;
  return ((+m[1] << 24) | (+m[2] << 16) | (+m[3] << 8) | +m[4]) >>> 0;
};
// does a rule's address ("any", "10.0.0.1", "10.0.0.0/8", "10.1.0.0 wildcard 0.0.255.0") hold ip?
function aclAddrHas(text, ip) {
  if (!text || text === "any") return true;
  let base, wild = 0;
  const w = /^(\S+) wildcard (\S+)$/.exec(text);
  if (w) { base = ip4n(w[1]); wild = ip4n(w[2]); }
  else if (text.includes("/")) {
    const [a, n] = text.split("/");
    base = ip4n(a);
    wild = +n >= 32 ? 0 : (0xffffffff >>> +n) >>> 0;
  } else base = ip4n(text);
  if (base === null || wild === null) return false;
  return (((ip ^ base) & ~wild) >>> 0) === 0;
}

const ACL_SCOPE = { "routed-in": "routed in", "routed-out": "routed out", "vlan-in": "in", "vlan-out": "out", "port-in": "in", "port-out": "out" };
const aclUseText = (u) => `${u.vlan ? `VLAN ${u.vlan}` : `port ${u.port}`} ${ACL_SCOPE[u.scope] || u.dir}`;
const aclSevChip = (s) => `<span class="sev ${s}">${s === "warning" ? "Warning" : "Note"}</span>`;

// ---------- the switch's ACLs tab ----------
function tabACLs(d) {
  const set = d.acls;
  if (!set || (!set.acls.length && !(set.missing || []).length)) {
    return `<section class="panel"><div class="empty"><h3>No access lists</h3><p>This switch's config has no IPv4 ACLs. They show up here once the config has some.</p>
      <button class="btn small" data-go="#/acls">Check a connection</button></div></section>`;
  }
  if (S.aclf?.id !== d.id) S.aclf = { id: d.id, q: "" };
  const ipv4 = set.acls.filter((a) => a.kind === "ip" || a.kind === "standard");
  const other = set.acls.filter((a) => a.kind !== "ip" && a.kind !== "standard");
  const finds = set.findings || [];
  return `<section class="panel"><h2 id="acltools">Access lists<span class="faint" style="font-weight:400;font-size:13px;margin-left:10px">${plural(ipv4.length, "list")}</span>${set.routing ? `<span class="faint" style="font-weight:400;font-size:13px;margin-left:6px">· routes between VLANs</span>` : ""}<span class="grow"></span>
      <input type="search" class="psearch" placeholder="Find an address, e.g. 172.16.10.5" value="${esc(S.aclf.q)}" oninput="S.aclf.q=this.value;aclRules()">
      <button class="btn small" onclick="aclCheckFrom('${d.id}')">Check a connection</button></h2>
    ${finds.length ? `<div>${finds.map((f) => `<div class="issue" style="cursor:default"><div>${aclSevChip(f.severity)}</div><div><div><span class="t">${esc(f.title)}</span></div><div class="d">${esc(f.detail)}</div></div></div>`).join("")}</div>`
      : `<div class="faint" style="padding:10px 16px;font-size:13px">No problems found in these lists.</div>`}
    ${set.subnets?.length ? `<div class="faint" style="padding:10px 16px;font-size:12.5px;border-top:1px solid var(--line-soft)">VLAN addresses: <span class="mono">${set.subnets.map((n) => `${n.vlan}: ${esc(n.cidr)}`).join(" · ")}</span></div>` : ""}</section>
    <div id="aclrules">${aclRulesHTML(d)}</div>
    ${other.length ? `<section class="panel" style="margin-top:16px"><h2>Other lists</h2><div class="faint" style="padding:10px 16px;font-size:13px">${other.map((a) => `<span class="mono">${esc(a.name)}</span> (${esc(a.kind)}${a.uses?.length ? ", " + a.uses.map(aclUseText).join(", ") : ""})`).join(" · ")}</div><div class="faint" style="padding:0 16px 10px;font-size:12.5px">IPv6 and MAC lists are listed here, not checked.</div></section>` : ""}`;
}

function aclRulesHTML(d) {
  const set = d.acls, q = (S.aclf?.q || "").trim(), ip = ip4n(q);
  const byRule = new Map();
  for (const f of set.findings || []) if (f.seq) byRule.set(f.acl + "|" + f.seq, f);
  const lists = set.acls.filter((a) => a.kind === "ip" || a.kind === "standard");
  const out = lists.map((a) => {
    const rules = a.rules.filter((r) => !q || (ip !== null ? r.action !== "remark" && (aclAddrHas(r.src, ip) || aclAddrHas(r.dst, ip)) : r.line.toLowerCase().includes(q.toLowerCase())));
    if (q && !rules.length && !a.name.toLowerCase().includes(q.toLowerCase())) return "";
    const uses = (a.uses || []).map((u) => `<span class="chip" style="cursor:default">${esc(aclUseText(u))}</span>`).join(" ");
    const row = (r) => {
      if (r.action === "remark") return `<tr><td class="num mono faint">${r.seq}</td><td colspan="8" class="faint">${esc(r.remark)}</td></tr>`;
      const f = byRule.get(a.name + "|" + r.seq);
      return `<tr title="${esc(r.line)}"><td class="num mono">${r.seq}</td><td><span class="aclact ${r.action}">${r.action === "permit" ? "permit" : "deny"}</span></td>
        <td class="mono">${esc(r.proto)}</td><td class="mono">${esc(r.src)}</td><td class="mono">${esc(r.srcPort)}</td><td class="mono">${esc(r.dst)}</td><td class="mono">${esc(r.dstPort)}</td>
        <td class="mono faint">${esc(r.options)}${r.unread ? ` <span class="sev info" title="SwitchDesk couldn't read every part of this rule, so checks that reach it say they aren't sure">not fully read</span>` : ""}</td>
        <td>${f ? `<span class="sev ${f.severity}" title="${esc(f.title + ". " + f.detail)}">${f.severity === "warning" ? "Never matches" : "Not needed"}</span>` : ""}</td></tr>`;
    };
    return `<section class="panel" style="margin-top:16px"><h2><span class="mono">${esc(a.name)}</span>${a.kind === "standard" ? `<span class="faint" style="font-weight:400;font-size:13px;margin-left:8px">standard</span>` : ""}<span class="grow"></span>
        <span style="font-weight:400;display:flex;gap:6px;flex-wrap:wrap;justify-content:flex-end">${uses || `<span class="faint" style="font-size:13px">not applied</span>`}</span></h2>
      <table class="acltable"><thead><tr><th class="num">Rule</th><th>Action</th><th>Protocol</th><th>Source</th><th>Port</th><th>Destination</th><th>Port</th><th>Options</th><th></th></tr></thead><tbody>
      ${rules.map(row).join("")}
      ${!q ? `<tr class="faint"><td class="num mono"></td><td><span class="aclact deny">deny</span></td><td colspan="7">everything else (the implicit deny at the end of every list)</td></tr>` : ""}</tbody></table></section>`;
  }).join("");
  const missing = (set.missing || []).map((u) => `<span class="mono">${esc(u.acl)}</span> on ${esc(aclUseText(u))}`).join(", ");
  return (out || `<section class="panel" style="margin-top:16px"><div class="empty">No rule matches ${esc(q)}</div></section>`) +
    (missing && !q ? `<div class="msg err" style="margin-top:12px"><b>Applied but not in the config:</b> ${missing}</div>` : "");
}
function aclRules() {
  const b = $("#aclrules");
  if (b && S.detail) b.innerHTML = aclRulesHTML(S.detail);
}
function aclCheckFrom(id) {
  const n = S.detail?.acls?.subnets?.[0];
  S.reachQ = { ...(S.reachQ || {}), src: S.reachQ?.src || (ip4n(S.aclf?.q) !== null ? S.aclf.q.trim() : n ? n.ip.replace(/\.\d+$/, ".10") : "") };
  location.hash = "#/acls";
}

// ---------- the network ACLs page ----------
async function renderACLs(soft) {
  const ids = S.site ? siteDash().switches.map((v) => v.id) : [];
  const data = await call("NetworkACLs", ids);
  if (S.route[0] !== "acls") return;
  S.netACLs = data;
  const q = (S.reachQ ||= { src: "", dst: "", proto: "tcp", port: 443 });
  const finds = data.findings || [];
  const html = `<div class="page"><div class="head"><h1>Access lists</h1>${siteSub()}</div>
    <section class="panel"><h2>Can it get through?</h2><div class="body">
      <p class="muted" style="margin:0 0 12px;font-size:13px">Follows one connection through the ACLs your switches apply, in both directions, and shows the rule that decides at each step. Read from the configs SwitchDesk already has; nothing is sent to the switches.</p>
      <div class="row reachrow" style="align-items:flex-end">
        <label class="f"><span>From</span><input type="text" id="rq-src" class="mono" placeholder="172.16.10.25" value="${esc(q.src)}"></label>
        <label class="f"><span>To</span><input type="text" id="rq-dst" class="mono" placeholder="172.16.30.5" value="${esc(q.dst)}"></label>
        <label class="f" style="max-width:120px"><span>Protocol</span><select id="rq-proto" onchange="$('#rq-port').disabled=this.value==='icmp'">${["tcp", "udp", "icmp"].map((p) => `<option value="${p}" ${q.proto === p ? "selected" : ""}>${p === "icmp" ? "ICMP (ping)" : p.toUpperCase()}</option>`).join("")}</select></label>
        <label class="f" style="max-width:110px"><span>Port</span><input type="number" id="rq-port" min="1" max="65535" value="${esc(q.port)}" ${q.proto === "icmp" ? "disabled" : ""}></label>
        <span style="flex:none;margin-bottom:14px"><button class="btn primary" id="rq-go" onclick="runReach()">Check</button></span></div>
      <div id="reachres">${S.reachRes ? reachHTML(S.reachRes) : ""}</div></div></section>
    <section class="panel" style="margin-top:18px"><h2>Findings<span class="faint" style="font-weight:400;font-size:13px;margin-left:10px">${finds.length || ""}</span></h2>
      ${finds.length ? finds.map((f) => `<div class="issue" ${f.switchId ? `data-go="#/switch/${f.switchId}/acls"` : `style="cursor:default"`}><div>${aclSevChip(f.severity)}</div><div><div><span class="t">${esc(f.title)}</span>${f.switch ? ` <span class="w">on ${esc(f.switch)}</span>` : ""}</div><div class="d">${esc(f.detail)}</div></div></div>`).join("")
      : `<div class="empty">${data.switches ? "Nothing to fix in the access lists." : "No switch config has been read yet."}</div>`}</section>
    <section class="panel" style="margin-top:18px"><h2>Lists<span class="faint" style="font-weight:400;font-size:13px;margin-left:10px">${data.lists.length ? `${plural(data.lists.length, "list")} on ${plural(data.switches, "switch").replace("switchs", "switches")}` : ""}</span></h2>
      ${data.lists.length ? `<table><thead><tr><th>Name</th><th>Switch</th><th class="num">Rules</th><th>Applied on</th><th></th></tr></thead><tbody>
        ${data.lists.flatMap((l) => l.switches.map((s, i) => `<tr class="click" data-go="#/switch/${s.id}/acls"><td class="mono">${i ? "" : esc(l.name)}</td><td>${esc(s.name)}</td><td class="num mono">${s.rules}</td>
          <td class="mono" style="font-size:12.5px">${s.uses.length ? esc(s.uses.join(", ")) : `<span class="faint">not applied</span>`}</td>
          <td>${l.differs ? `<span class="sev warning" title="This list has different rules on different switches">version ${s.variant}</span>` : ""}</td></tr>`)).join("")}</tbody></table>`
      : `<div class="empty"><h3>No access lists</h3><p>None of the configs read so far has an IPv4 ACL.</p></div>`}</section></div>`;
  $("#main").innerHTML = html;
  if (!soft) setTimeout(() => (q.src ? $("#rq-dst") : $("#rq-src"))?.focus(), 30);
  $("#main").addEventListener("keydown", (e) => { if (e.key === "Enter" && e.target.closest?.(".reachrow")) runReach(); });
}

async function runReach() {
  const q = S.reachQ = { src: $("#rq-src").value.trim(), dst: $("#rq-dst").value.trim(), proto: $("#rq-proto").value, port: +$("#rq-port").value || 0 };
  const b = $("#rq-go");
  b.disabled = true;
  try {
    const ids = S.site ? siteDash().switches.map((v) => v.id) : [];
    S.reachRes = await call("CheckReach", { ...q, ids });
    $("#reachres").innerHTML = reachHTML(S.reachRes);
  } catch (e) {
    $("#reachres").innerHTML = `<div class="msg err">${esc(e.message)}</div>`;
  } finally { b.disabled = false; }
}

const REACH = {
  allowed: ["okchip", "Gets through", "The switches let the connection through, and its answers back."],
  blocked: ["critical", "Blocked", "An ACL stops it on the way there."],
  noreply: ["warning", "No answer comes back", "It gets there, but an ACL stops the answer on the way back, so a connection can't be set up."],
  unsure: ["info", "Not sure", ""],
};
function reachHTML(r) {
  const [base, unsure] = r.verdict.split("-");
  const [cls, title, text] = REACH[base] || REACH.unsure;
  const leg = (l) => `<div class="reachleg"><div class="reachhead"><span class="mono">${esc(l.from)}</span> → <span class="mono">${esc(l.to)}</span> <span class="faint">${esc(l.what)}</span>
      <span class="grow" style="flex:1"></span>${l.permit ? `<span class="sev okchip">passes</span>` : `<span class="sev critical">stopped</span>`}</div>
    ${l.steps.length ? l.steps.map((s) => `<div class="reachstep ${s.permit ? "ok" : "bad"}"><span class="sev ${s.permit ? "okchip" : "critical"}">${s.permit ? "permit" : "deny"}</span>
      <div><div><a data-go="#/switch/${s.switchId}/acls">${esc(s.switch)}</a> · <span>${esc(s.where)}</span> · <span class="mono">${esc(s.acl)}</span></div>
      <div class="faint" style="font-size:12.5px">${s.missing ? "this list isn't in the config, so SwitchDesk can't say what it does" : s.seq ? `<span>rule ${s.seq}:</span> <span class="mono">${esc(s.rule.replace(/^\s*\d+\s+/, ""))}</span>` : "no rule matches: the implicit deny at the end of the list"}</div>
      ${s.unsure && !s.missing ? `<div class="faint" style="font-size:12.5px">A rule before it couldn't be read fully and might match first.</div>` : ""}</div></div>`).join("")
    : `<div class="faint" style="font-size:13px;padding:6px 0 2px">No ACL on the way.</div>`}
    ${(l.notes || []).map((n) => `<div class="faint" style="font-size:12.5px;margin-top:6px">${esc(n)}</div>`).join("")}</div>`;
  return `<div class="reachout"><div class="reachverdict"><span class="sev ${cls}" style="font-size:13px;padding:3px 10px">${title}</span>${unsure ? ` <span class="sev info">not sure</span>` : ""}
      <span class="muted" style="font-size:13px">${text}${unsure ? " A rule SwitchDesk couldn't read fully, or a list missing from the config, may change this." : ""}</span></div>
    <div class="faint" style="font-size:12.5px;margin:6px 0 10px">${r.srcNet ? `<span>From ${esc(r.srcNet)}</span>` : ""}${r.srcNet && r.dstNet ? " &nbsp;→&nbsp; " : ""}${r.dstNet ? `<span>To ${esc(r.dstNet)}</span>` : ""}</div>
    ${leg(r.request)}${leg(r.reply)}
    ${(r.notes || []).map((n) => `<div class="msg warnm" style="margin-top:8px">${esc(n)}</div>`).join("")}</div>`;
}

// ---------- on the map ----------
// the lists a switch on the map applies, under its links in the side card
async function mapACLs(n, el) {
  try {
    const d = await call("NetworkACLs", [n.id]);
    const uses = d.lists.flatMap((l) => l.switches.filter((s) => s.id === n.id && s.uses.length).map((s) => `<div><span class="mono">${esc(l.name)}</span> <span class="faint">${esc(s.uses.join(", "))}</span></div>`));
    if (!uses.length || !el.isConnected) return;
    el.innerHTML = `<div class="faint" style="font-size:12px;margin:10px 0 4px">Access lists</div><div style="font-size:12.5px;line-height:1.6">${uses.join("")}</div>
      <a data-go="#/switch/${n.id}/acls" style="font-size:12.5px">Rules and findings</a>`;
  } catch {}
}
