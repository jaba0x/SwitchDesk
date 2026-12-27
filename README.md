<p align="center">
  <img src="docs/banner.png" alt="SwitchDesk" width="820">
</p>

<p align="center">
  A desktop app for Aruba switches. It reads each switch over SSH and shows what's down, what's misconfigured and how the switches connect to each other.
</p>

<p align="center">
  <a href="https://github.com/jaba0x/SwitchDesk/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/jaba0x/SwitchDesk?style=flat-square&color=4cc38a&label=release"></a>
  <a href="https://github.com/jaba0x/SwitchDesk/releases"><img alt="Downloads" src="https://img.shields.io/github/downloads/jaba0x/SwitchDesk/total?style=flat-square&color=1b212b"></a>
  <img alt="macOS" src="https://img.shields.io/badge/macOS-universal-1b212b?style=flat-square&logo=apple&logoColor=white">
  <img alt="Windows" src="https://img.shields.io/badge/Windows-10%20%7C%2011-1b212b?style=flat-square&logo=windows&logoColor=white">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.26+-1b212b?style=flat-square&logo=go&logoColor=white">
  <img alt="Wails" src="https://img.shields.io/badge/Wails-v2-1b212b?style=flat-square">
  <a href="LICENSE"><img alt="MIT License" src="https://img.shields.io/badge/license-MIT-1b212b?style=flat-square"></a>
  <a href="https://github.com/jaba0x/SwitchDesk/stargazers"><img alt="Stars" src="https://img.shields.io/github/stars/jaba0x/SwitchDesk?style=flat-square&color=e3b341&logo=github"></a>
</p>

<p align="center">
  <a href="https://github.com/jaba0x/SwitchDesk/releases/latest"><b>⬇️ Download</b></a> ·
  <a href="https://jaba0x.github.io/SwitchDesk/"><b>Website</b></a> ·
  <a href="https://jaba0x.github.io/SwitchDesk/docs/"><b>Documentation</b></a> ·
  <a href="https://jaba0x.github.io/SwitchDesk/docs/changelog/"><b>What's new</b></a> ·
  <a href="https://github.com/jaba0x/SwitchDesk/discussions"><b>Discussions</b></a> ·
  <a href="https://www.patreon.com/jaba0x"><b>❤️ Donate</b></a>
</p>

<p align="center">
  <img src="docs/readme/tour.gif" alt="SwitchDesk: dashboard, a switch's ports, a VLAN change with the commands shown first, the network map and ACLs" width="900">
</p>

<table>
  <tr>
    <td align="center" width="25%">🔌<br><b>Plain SSH</b><br><sub>No agents, no SNMP setup, no server. Your laptop and the switches.</sub></td>
    <td align="center" width="25%">🚨<br><b>Problems first</b><br><sub>Offline switches, STP trouble, weak security and failing optics, sorted by severity.</sub></td>
    <td align="center" width="25%">🗺️<br><b>Map and ports</b><br><sub>LLDP/CDP network map, every port of every switch, where each MAC is plugged in.</sub></td>
    <td align="center" width="25%">🛠️<br><b>Changes you review</b><br><sub>VLANs, port names, 802.1X and firmware, with every command shown before it's sent.</sub></td>
  </tr>
</table>

## 💡 Why

Every morning I want to know the same things about the switch network: is everything up, did anything change overnight, is spanning tree still sane, and which port goes where. Clicking through web UIs one switch at a time is slow, and a full NMS is a lot to run for a few dozen switches. SwitchDesk reads the switches over plain SSH and keeps everything on your machine. It started with a few dozen switches and is used on networks of several hundred, across several sites.

## 📸 Tour

<table>
  <tr>
    <td width="50%"><img src="docs/readme/switch.png" alt="A switch, with its faceplate and problems" width="440"><br><sub><b>Every switch in detail.</b> A faceplate that follows the hardware, its problems, firmware banks, spanning tree and stack.</sub></td>
    <td width="50%"><img src="docs/readme/map.png" alt="Network map" width="440"><br><sub><b>Network map.</b> Built from LLDP and CDP, laid out from the spanning-tree root, blocked and down links marked.</sub></td>
  </tr>
  <tr>
    <td><img src="docs/readme/switch-ports.png" alt="Ports tab with the MAC copy menu" width="440"><br><sub><b>Ports.</b> Search and filter, optical levels, the MAC on each port, copied in the format you need.</sub></td>
    <td><img src="docs/readme/port-names.png" alt="Port name editor" width="440"><br><sub><b>Port names.</b> Rename ports in one list, or fill them from the LLDP neighbors.</sub></td>
  </tr>
  <tr>
    <td><img src="docs/readme/vlans.png" alt="VLAN matrix" width="440"><br><sub><b>VLANs across the network.</b> Which switch carries which VLAN, with names that don't match flagged.</sub></td>
    <td><img src="docs/readme/firmware.png" alt="Firmware page" width="440"><br><sub><b>Firmware.</b> Both banks, the library, and updates that reboot one switch at a time, edge first.</sub></td>
  </tr>
  <tr>
    <td><img src="docs/readme/clients.png" alt="Clients page" width="440"><br><sub><b>Clients.</b> Every MAC address once, at the port it's plugged into.</sub></td>
    <td><img src="docs/readme/switches.png" alt="Switch list" width="440"><br><sub><b>Switch list.</b> Sites, tags, columns you pick, and actions for many switches at once.</sub></td>
  </tr>
  <tr>
    <td><img src="docs/readme/acls.png" alt="Access lists page with a connection check" width="440"><br><sub><b>Can it get through?</b> One connection followed through every ACL on the way, both directions, with the rule that decides.</sub></td>
    <td><img src="docs/readme/switch-acls.png" alt="ACLs tab of a switch" width="440"><br><sub><b>Access lists.</b> Every rule, where the list is applied, and the rules that never match.</sub></td>
  </tr>
  <tr>
    <td><img src="docs/readme/update.png" alt="Status bar with an update ready" width="440"><br><sub><b>Updates inside the app.</b> Downloaded and checked in the background; one restart from the bar at the bottom.</sub></td>
    <td><img src="docs/readme/safety.png" alt="Safety switches in Settings" width="440"><br><sub><b>Safety switches.</b> Make SwitchDesk read-only, one switch at a time, or keep firmware alone.</sub></td>
  </tr>
</table>

## ✨ Features

### 🚨 Dashboard and problems
Online and offline counts, a problem list sorted by severity, and every switch drawn as a faceplate with one LED per port. Green is up, grey is down, a slashed outline is disabled, amber means spanning tree is blocking it. The faceplates follow the hardware: copper, SFP and module ports sit in separate blocks, and each member of a stack gets its own row.

| Area | Checks |
|---|---|
| Reachability | Switch offline, SSH login failing, SSH host key changed |
| Spanning tree | STP disabled, topology changes since last check, root picked by default priority, more than one root in the network |
| Security | Telnet on, plain HTTP management on, default SNMP community, no manager password, outdated SSH ciphers, failed login attempts, local user accounts changed |
| Port access | Port authentication with no RADIUS server, 802.1X set on ports but off for the switch |
| Management | No NTP, no syslog, no time zone, local accounts only, unsaved config, wrong clock (Instant On) |
| Hardware | Fan, power supply and temperature faults, stack members missing, broken stack ring, high CPU or memory |
| Optics | SFP/QSFP receive power out of range, against the optic's own levels (AOS-CX) or its recent alarms (AOS-S) |
| Logs | Major and error events in the recent log, ports flapping |

### 🔍 Every switch, in detail
System facts, a management-access checklist, spanning tree (bridge, root, port roles and states), ports with their names, MAC addresses and optical levels for SFPs, VLANs, LLDP and CDP neighbors, logs with search, the running config, and the raw output of every command it ran. Config copies are saved whenever the config changes, and any two can be compared side by side. A console runs `show`, `ping` and `traceroute`, and nothing else. The header and tabs stay at the top while you scroll.

**Web** opens a switch's own web interface in your browser. **SSH** opens it in your own terminal, or in the client you pick in Settings: PuTTY, MobaXterm, SecureCRT, Windows Terminal, iTerm2 and others, or a command of your own. Select several switches and open them all at once.

### 🔌 Ports and clients
- **Ports tab:** search by port, name, VLAN or MAC, filter by status and speed, and click a port on the faceplate to jump to its row. Click a MAC to copy it as colon, hyphen, Cisco dotted, HPE or plain.
- **Port names:** rename ports in one list, or fill empty ones from the device LLDP sees on them. Names you typed are never overwritten, and an optional setting keeps LLDP names up to date on its own.
- **Ports page:** every port of every switch in one searchable list.
- **Clients:** type a MAC address and get the switch and the edge port, with the uplinks along the path told apart from it.

### 🧩 VLANs without the CLI
Create, rename and delete VLANs, and set port membership by clicking ports through untagged, tagged and off. Before anything is sent you see the exact commands. Sending stops at the first line the switch rejects, and `write memory` only runs when every line before it went through. Leave it out, and the switch shows **Unsaved changes** with a **Save** button until you save.

A network-wide matrix shows which switch carries which VLAN and flags names that don't match between switches. From there you can rename, add or remove a VLAN on many switches at once, and review every switch's commands before anything is sent.

### 🔐 Port access (802.1X and MAC authentication)
On AOS-S and AOS-CX, add or remove RADIUS servers and turn 802.1X and MAC authentication on or off per port, with the client limit and re-authentication period. On AOS-S you pick the VLAN for clients that don't log in. On AOS-CX you create local roles with their VLAN and choose per port which role a client gets after a login, after a rejected login, while RADIUS can't be reached and before a login. AOS-CX also lists the connected clients from `show port-access clients detail`: port, MAC address, user, IP address, login method, status, role and the VLAN the client was put in. Ports that link to another switch or an access point are marked, and you're warned before turning on a login there. Shared secrets never appear on screen, in the command preview or in the transcript.

### 🛡️ Access lists
The ACLs tab of a switch shows every IPv4 access list on it (AOS-S and AOS-CX) with its rules and where it's applied, read from the running config, so nothing extra is sent to the switch. Search by an address to see only the rules that touch it. SwitchDesk points out rules that never match because an earlier one already catches them, rules that aren't needed, rules that don't fit the VLAN they're on, lists that only deny, and lists applied but missing from the config.

The **ACLs** page does the same for the whole network and flags a list that has different rules on different switches. **Can it get through?** takes two addresses, a protocol and a port, follows the connection through the ACLs both ways, and shows the rule that allows or stops it at each step. Where traffic leaves your switches for a firewall, it says so instead of guessing.

### 🗺️ Network map
Built from LLDP and CDP and laid out top-down from the spanning-tree root. Drag switches wherever you like and the layout is kept. Blocked links are dashed amber, down links red. Firewalls, access points and switches you don't manage get their own shapes. Phones and hosts stay hidden until you turn them on, and you can hide single devices or all access points at once. Hover a switch to see port numbers on its links, double-click to open it. A device that LLDP and CDP name differently, or that several switches see, is drawn once.

**Layout…** arranges the map as a tree from the top down or from left to right, or as a circle. **Save as…** saves the whole map as a PDF or a PNG with the port numbers on every link.

### 🏢 Sites, tags and the switch list
Search by name, address, site, model or software, or by state: `offline`, `disabled`, `problem`. Words combine, so `acc offline` finds offline access switches. Press `/` to jump to the search box. Pick the columns, drag them around and resize them. Tick switches to collect, disable, enable or delete them together, give them a site or tags, or open them all in the browser or SSH. **Export** saves the list as a CSV file for Excel or an inventory system.

Give switches a site and every page gets site tabs: the dashboard, switch list, network map, ports, VLANs, clients and firmware narrow to that site's switches, so a VLAN added or renamed there only reaches that site. That matters when VLAN 2 is voice on one site and production on another.

### ⬆️ Firmware updates
Each switch shows the version it runs, what's in its primary and secondary bank, and whether your firmware library has something newer for its platform. **Update** copies the image into the spare bank (the running version stays in the other one as a fallback), sets it as the boot default, saves the config and reboots, then checks that the switch came back on the new version. Or choose **copy only** and reboot whenever suits you.

Pick several switches and they're updated one at a time, bottom-up: the ones furthest from the core first, the core last. If a switch doesn't come back properly, the reboots still waiting stop. A lock keeps a switch on the version it runs.

<details>
<summary>How the image gets to the switch</summary>

On AOS-S, SwitchDesk uploads the image to the switch over SSH (SFTP, or SCP on older firmware). The switch never has to connect back to your computer, so this works over a VPN or zero trust access. For the upload it turns on `ip ssh filetransfer`, which also switches off the switch's TFTP client and server, and afterwards it puts those settings back the way they were.

On AOS-CX, which has no SFTP or SCP server, the image goes over HTTPS to the switch's REST API, again from your computer to the switch. If the web server is off in the management VRF, SwitchDesk turns it on for the upload and off again afterwards.

Only if the upload is refused does the switch pull the image from SwitchDesk over TFTP (UDP 69). For that the switch has to be able to reach your computer.

HPE only offers firmware downloads after you sign in, so you fill the library yourself. Add `.swi` files you downloaded, or paste a download link from the HPE Networking Support Portal and SwitchDesk fetches it. Images are matched to switches by platform code (WC, YA, KB, FL, PL…), read from the file name or the image itself.

**Automatic mode** (Settings) can copy new firmware to every switch's spare bank as soon as it lands in the library, or also install it by rebooting one switch at a time inside a maintenance window you set.
</details>

### ⏱️ Status checks
Between full reads, SwitchDesk checks that each switch is still up, and Settings decides how. By default it opens a TCP connection to port 22 and closes it straight away. That works over most VPN and zero trust setups, but the switch logs every check as an SSH connection, which fills the log on a busy network. Switch the check to ping and no SSH connections are made, as long as ICMP reaches the switches. Turn it off and a switch's status only changes when it's read. With the read interval at 0 as well, SwitchDesk connects only when you click **Collect now**.

### 🧯 Safety switches
Settings → Safety decides what SwitchDesk may change: nothing at all (read-only, handy on a computer that should only watch), only one switch at a time, or no firmware updates. The checks run in the app's core, so a turned-off change can't slip through any screen.

### 🔒 Optional app password
Off by default. Turn it on in Settings and SwitchDesk asks for a password when it starts. The saved switch passwords can't be read without it, not even from the data folder. The window can also lock itself after some idle time.

### 🌍 Languages
The interface comes in English and German so far, and every language is welcome. Translations are plain JSON files that anyone can write or fix without building anything: drop one into the data folder and pick it in Settings. See [Translating SwitchDesk](https://jaba0x.github.io/SwitchDesk/docs/translating/), and claim your language in [#17](https://github.com/jaba0x/SwitchDesk/issues/17). Even a half-finished file helps, since anything left empty stays in English.

## 🧰 Supported switches

| Family | Models | Support |
|---|---|---|
| AOS-CX | 6000, 6100, 6200, 6300, 6400, 8xxx | Full |
| AOS-S / ProCurve | 2530 (YA/YB), 2540, 2930F/M, 3810, 5400R, including stacks (2930M, 3810, VSF on 2930F) | Full |
| Instant On | 1830, 1930, 1960 | Read-only. Local management: read through the switch's web interface with its admin login (ports, PoE where the model has it, spanning tree, LLDP, VLANs, hardware, logs). Cloud management: read from the Instant On portal with your Instant On account. Changes stay on the switch's web page or in the Instant On app. |

AOS-CX and AOS-S switches only need SSH, plus LLDP if you want the map. Instant On switches need nothing on the switch. Locally managed ones are read through their web interface; cloud-managed ones through the Instant On portal, with an account that has two-step verification turned off (a separate view-only account works best).

If your model isn't listed or reads wrong, open an [issue](https://github.com/jaba0x/SwitchDesk/issues/new) with the model number, its firmware version and the output of `show version`. When a reading fails, paste the message SwitchDesk shows too. It names the command or page that failed.

## 📦 Install

Download the latest build from **[Releases](https://github.com/jaba0x/SwitchDesk/releases/latest)**. Each release lists SHA-256 checksums and carries a signed build attestation; see the [code signing policy](CODE_SIGNING_POLICY.md) and the [privacy policy](PRIVACY.md). Free code signing provided by [SignPath.io](https://about.signpath.io), certificate by [SignPath Foundation](https://signpath.org).

### macOS

With [Homebrew](https://brew.sh):

```sh
brew tap jaba0x/switchdesk https://github.com/jaba0x/SwitchDesk
brew install --cask switchdesk
```

Homebrew clears the download flag, so SwitchDesk opens straight away. Or get `SwitchDesk-…-macos-universal.zip` (runs on Apple Silicon and Intel), unzip it and drag **SwitchDesk** into Applications. The app isn't notarized by Apple, so the first time right-click it and choose **Open**, or run:

```sh
xattr -dr com.apple.quarantine /Applications/SwitchDesk.app
```

### Windows

Get `SwitchDesk-…-windows-x64.zip`, unzip it and run `SwitchDesk.exe`. If SmartScreen warns about an unknown publisher, choose **More info → Run anyway**. WebView2 is already part of Windows 10 and 11.

### Build it yourself

With Go 1.26+ installed (on a Mac also the Xcode command line tools):

```sh
git clone https://github.com/jaba0x/SwitchDesk.git
cd switchdesk
./scripts/build-mac.sh          # macOS: builds, installs to /Applications and opens it
.\scripts\build-windows.ps1     # Windows: builds build\bin\SwitchDesk.exe
```

### Staying up to date

SwitchDesk checks GitHub for a newer release when it starts and every few hours after. From 1.0.27 on it updates itself: the new version downloads in the background and is checked against the release's SHA-256 checksums, then **Restart** in the bar at the bottom puts it in place and opens SwitchDesk again. Your switches and settings stay, since they live in the data folder. Settings can turn the background download off, and **Check for updates** checks on demand.

On macOS SwitchDesk has to sit in a folder it can write to, such as Applications. Run straight from Downloads, macOS starts it from a temporary place, and the bar offers the download instead.

### Releases

The **build** workflow publishes a release with both downloads attached. Push a tag like `v0.2.0`, or run the workflow from the Actions tab and enter a version.

## 🚀 Getting started

1. **Add a switch** with its address and credentials. **Test connection** shows the hostname and switch family before you save.
2. **Add many** takes one address per line, `name, address` pairs, or ranges such as `10.0.1.20-10.0.1.40`.
3. The first read starts right away. After that, each switch's SSH port is checked every 30 seconds and each switch is re-read every 15 minutes. In Settings you can change both, check with ping instead, or turn the checks off.

## 💾 Your data

Everything stays on your computer, in one folder.

| OS | Default folder |
|---|---|
| macOS | `~/Library/Application Support/SwitchDesk` |
| Windows | `%AppData%\SwitchDesk` |

- `inventory.json` holds switches, settings and map positions. Passwords are encrypted with AES-GCM using a key in `secret.key`, readable only by your user. With an app password set, `secret.lock` replaces it: the same key, encrypted with your password.
- `snapshots/` keeps the last reading of each switch, so the app opens with data. It loads in the background, so the window opens straight away even with hundreds of switches.
- `translations/` is where your own translation files go (optional).
- `backups/` keeps a copy of a switch's running config each time it changes.

To use another folder, go to Settings → Data → Change. You can move the data to another disk or a synced drive, copy it there, or open a folder that already has SwitchDesk data. The key moves with the folder, so the same folder works from any computer that can reach it.

To move to another computer, use Settings → Data → Export. It writes a single `.sdbak` file. Passwords inside are re-encrypted with a passphrase you pick (Argon2id + AES-GCM), so the file is safe to carry around and opens on any machine. On the other computer, Import either adds the file's switches to the ones already there or replaces everything with the file's contents.

SSH host keys are pinned on first connect. If a switch later presents a different key, SwitchDesk stops connecting to it until you confirm on the switch page.

## 📚 Documentation

The full guide is at **[jaba0x.github.io/SwitchDesk/docs](https://jaba0x.github.io/SwitchDesk/docs/)**: install, first steps, every screen, firmware updates, moving your data, and troubleshooting. It's built with MkDocs from the `docs/` folder. The landing page at [jaba0x.github.io/SwitchDesk](https://jaba0x.github.io/SwitchDesk/) is plain HTML in `web/`. Both are published on every push.

## 🧑‍💻 Development

```sh
go test ./internal/...
wails dev
```

The UI is plain HTML, CSS and JavaScript in `frontend/dist` with no build step. To work on it in a normal browser with sample data, open `frontend/dev/preview.html`. Add `?lang=de` to see it in German, or `?locked` for the lock screen.

The interface is written in English. `frontend/dist/i18n.js` swaps in the chosen language as the page is drawn, so new code needs nothing special. After changing interface text, refresh the list translators work from with `cd tools/i18n && npm install && npm run extract`.

```
internal/sshx    SSH shell sessions (prompts, paging, escape codes, legacy ciphers) and SFTP/SCP uploads
internal/aruba   command sets per family, output parsers, VLAN and port-access change builders, ACL reader
internal/core    polling, problem rules, network map, ACL checks
internal/store     inventory, encrypted credentials, snapshots, config copies
internal/firmware  image library, version matching, built-in TFTP server
internal/cxrest    firmware upload to AOS-CX over its REST API
internal/pdfimg    the one-page PDF for a saved network map
internal/instanton Instant On portal sign-in and reads
internal/ionlocal  Instant On web interface sign-in and reads (local management)
tools/i18n         collects the interface text into frontend/dist/i18n/en.json
```

The parsers are tested against sample output from AOS-S and AOS-CX. When a switch prints something they misread, the **Raw output** tab shows exactly what came back. That output makes a good test case.

## 👋 Author

<a href="https://clihero.com">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/clihero-logo-white.png">
    <img src="docs/clihero-logo.png" alt="clihero.com" width="220">
  </picture>
</a>

Built by **Jaba Macharashvili**. More of my infra, homelab and hardware projects are on [clihero.com](https://clihero.com).

## 🙏 Credits

Thanks to [Arne Naessens](https://github.com/ArneNaessens) for mass VLAN editing, port access, the site filter, the disabled-port display and the `ntp server-name` fix, to [@JasonZhang0320](https://github.com/JasonZhang0320) for a long run of ideas and bug reports from multi-site networks, and to everyone who reports issues or helps translate.

If SwitchDesk saves you time, a ⭐ on the repo helps others find it.

## ❤️ Support

SwitchDesk is free and stays that way. If it saves you or your team time, you can support its development on **[Patreon](https://www.patreon.com/jaba0x)**, also from **Donate** at the bottom of the app. Companies that want their logo here or priority help can reach me at jaba@clihero.com.

SwitchDesk is released under the [MIT License](LICENSE). [Code signing policy](CODE_SIGNING_POLICY.md) · [Privacy policy](PRIVACY.md) · [Code of conduct](CODE_OF_CONDUCT.md)

Built with [Wails](https://wails.io). Fonts are [IBM Plex](https://github.com/IBM/plex), under the SIL Open Font License. Port layouts and front panel photos come from the [NetBox device type library](https://github.com/netbox-community/devicetype-library) (CC0).
