# Changelog

## 1.0.32

- **Star** in the bar at the bottom opens SwitchDesk on GitHub. After a week of use, a card asks once whether you'd give it a star; it never comes back, whichever button closes it.
- **Homebrew:** `brew tap jaba0x/switchdesk https://github.com/jaba0x/SwitchDesk` and then `brew install --cask switchdesk`. The cask follows each release.

## 1.0.31

- **Network map:** phones that share a hostname stay apart even when they don't report their MAC as the LLDP chassis ID. SwitchDesk also tells them apart by their address, by a MAC in their LLDP port ID, or by the switch port they're on ([#54](https://github.com/jaba0x/SwitchDesk/issues/54), thanks [@glepping](https://github.com/glepping)).

## 1.0.30

- **SSH algorithms:** SwitchDesk only suggests turning off an outdated algorithm when the switch offers something stronger of the same kind. When hmac-sha1 is the best MAC a firmware has, as on K.16.02, it says to keep it, since SSH stops working without it, and shows a note instead of a warning ([#59](https://github.com/jaba0x/SwitchDesk/issues/59), thanks [@mattgrimley](https://github.com/mattgrimley)).
- **Plain HTTP warning:** when port 80 takes the connection but answers nothing, SwitchDesk asks a second time, and if it still hears nothing it goes by the config (`no web-management plaintext`) instead of warning. What port 80 said, or that it said nothing, is always in Raw output under *HTTP probe (port 80)* ([#18](https://github.com/jaba0x/SwitchDesk/issues/18)).

## 1.0.29

- **Network map:** phones and other devices that share one hostname are drawn separately when their MACs differ, instead of as one device linked to several switches ([#54](https://github.com/jaba0x/SwitchDesk/issues/54), thanks [@glepping](https://github.com/glepping)).

## 1.0.28

- **Network map** opens again when the switches have no LLDP or CDP links between them. It failed with "topo.edges is not iterable" ([#55](https://github.com/jaba0x/SwitchDesk/issues/55), thanks [@weed-](https://github.com/weed-)).
- German: the network map is now called **Netzwerkplan**.
- Updates from inside the app never write through a link inside the downloaded archive.

## 1.0.27

**Updates from inside the app.** A new version downloads in the background, is checked against the release's checksums, and a restart from the bar at the bottom finishes it. Switches and settings stay where they are. Settings → Download new versions in the background turns the download off. This works from 1.0.27 on, so the step to 1.0.27 itself is still a download from GitHub.

**A status bar along the bottom** with the version, the app's memory and CPU, how an update stands, how many switches are online, **Donate** ([Patreon](https://www.patreon.com/jaba0x)) and **Feedback**.

**Access lists** ([#48](https://github.com/jaba0x/SwitchDesk/issues/48), asked for by [@glepping](https://github.com/glepping)), read from the running configs SwitchDesk already collects, on AOS-S and AOS-CX:

- **ACLs tab** on each switch: every list with its rules, where it's applied, and a search by address.
- **Findings:** rules that never match because an earlier rule catches them first, rules that aren't needed, rules that don't fit the VLAN they're applied to, lists that only deny, lists applied but missing from the config, and lists that aren't applied anywhere.
- **ACLs page** for the whole network, which also flags a list that has different rules on different switches.
- **Can it get through?** follows one connection through the ACLs in both directions and shows the rule that decides at each step.
- The map's card for a switch lists the ACLs it applies.

From [@jasonmtravis](https://github.com/jasonmtravis) in [#49](https://github.com/jaba0x/SwitchDesk/issues/49):

- **Settings → Safety:** switches to turn off changes to switches, changes to several switches at once, and firmware updates. With changes off, SwitchDesk only reads and the sidebar says **Read only**.
- **Fewer doubles on the map:** a device that LLDP and CDP name differently, or that several switches see, is drawn once.
- **Map layouts:** a tree from the top down or left to right, and a circle.
- **Save the map** as a PNG picture or a PDF, with the port numbers on every link.
- **Export the switch list** as a CSV file for Excel or an inventory system.

## 1.0.24

- **Fixed: firmware upload over HTTPS failed on AOS-CX 10.16** with `HTTP 400: Bad Request` ([#46](https://github.com/jaba0x/SwitchDesk/issues/46), reported by [@pkmasters](https://github.com/pkmasters)). The upload now tells the switch its size up front (a `Content-Length`, like a browser or curl) instead of streaming it in chunks. If the switch still answers 400, SwitchDesk tries the older REST API versions the switch offers before falling back to TFTP.

## 1.0.23

- **Fixed: "Plain HTTP web management is enabled" came back** on AOS-S switches whose port 80 only redirects to HTTPS ([#18](https://github.com/jaba0x/SwitchDesk/issues/18), reported again by [@mattgrimley](https://github.com/mattgrimley)). SwitchDesk now reads the answer from port 80 as plain text, so a web server that doesn't follow HTTP to the letter can't turn a redirect into a warning. A page that only forwards to `https://` counts as a redirect too, and what port 80 answered is shown on the **Raw output** tab as *HTTP probe (port 80)*.

## 1.0.22

From [@JasonZhang0320](https://github.com/JasonZhang0320) in [#38](https://github.com/jaba0x/SwitchDesk/issues/38), [#39](https://github.com/jaba0x/SwitchDesk/issues/39), [#41](https://github.com/jaba0x/SwitchDesk/issues/41), [#42](https://github.com/jaba0x/SwitchDesk/issues/42) and [#43](https://github.com/jaba0x/SwitchDesk/issues/43):

- **Site tabs** on the Dashboard, Switches, Ports, VLANs, Clients and Firmware pages, when sites are in use (#42).
- **Site & tags for many switches:** select switches and set or clear their site, add tags or remove tags (#43).
- **The switch header and tabs stay at the top** while scrolling, folding the details line away; the pin turns it off (#41).
- **Clients:** the search stays in view and only the table scrolls (#41).
- **Logs tab:** search and severity filter (#41).
- **Delete several VLANs at once** on a switch's VLANs tab, and deleting a VLAN now asks about saving to startup config and is tracked as unsaved when not saved (#38).
- **Settings → Ask before opening more than** sets when Web or SSH for many switches asks first; 0 never asks (#39).

## 1.0.21

From [@JasonZhang0320](https://github.com/JasonZhang0320) in [#39](https://github.com/jaba0x/SwitchDesk/issues/39) and [#40](https://github.com/jaba0x/SwitchDesk/issues/40):

- **VLANs page:** the switch names stay at the top and the VLAN names at the left while scrolling, and the table scrolls inside the window, so its sideways scrollbar is always on screen. Hold the middle mouse button (or Space) and drag to pan in any direction; Shift+wheel scrolls sideways.
- **Open several switches at once:** select switches in the Switches list and click **Web** or **SSH** in the selection bar.
- **Ports up** in the Switches list is shorter: `14/52/1`, with the disabled count in amber and the details on hover.
- **VLANs column** in the Switches list: how many VLANs each switch has. Click it to open the switch's VLANs tab.

## 1.0.20

From [@JasonZhang0320](https://github.com/JasonZhang0320) in [#33](https://github.com/jaba0x/SwitchDesk/issues/33), [#36](https://github.com/jaba0x/SwitchDesk/issues/36), [#37](https://github.com/jaba0x/SwitchDesk/issues/37) and [#38](https://github.com/jaba0x/SwitchDesk/issues/38):

- **Fixed: dialogs closed when selecting text by dragging** past the edge of a field (#36).
- **Fixed: the port panel of stacks with SFP+ ports** (such as the 3810M 16SFP+) broke into pieces wherever a cage was empty. Empty cages now sit with their neighbours, and module slots A and B are separate blocks (#36).
- **Network map:** hide all access points, other switches, or routers and firewalls at once; **Show all** can be undone (#37).
- **Port panel:** size buttons on the Ports tab too, an option to show port numbers under the ports, and a click on a port jumps to its row in the table (#37).
- **Unsaved changes:** a switch with changes sent without `write memory` shows **Unsaved changes** with a **Save** button, and the **Save to startup config** box keeps its last state until SwitchDesk is closed (#38).
- **MAC copy:** plain uppercase (`AABBCCDDEEFF`) added (#33).

## 1.0.19

From [@JasonZhang0320](https://github.com/JasonZhang0320) in [#33](https://github.com/jaba0x/SwitchDesk/issues/33), [#34](https://github.com/jaba0x/SwitchDesk/issues/34) and [#35](https://github.com/jaba0x/SwitchDesk/issues/35):

- **The port name editor opens at the port you clicked** (#35).
- **Ports tab:** search, filters for status and speed, and a **MAC** column. Click a MAC to copy it as colon, hyphen, Cisco dotted, HPE or plain. Click a port name to copy it, double-click to rename.
- **VLANs tab:** click a VLAN name to copy it, double-click a row to edit it.
- **Ports page** in the sidebar: every port of every switch in one searchable list.
- **Back button** on a switch page returns to the page you came from (VLANs, Ports, Firmware…), scrolled where you were.
- **Firmware page:** a search box, and a lock to hold a switch on its current firmware. Held switches can't be ticked and automatic updates skip them.
- **Network map:** hide devices you don't want to see; **Hidden** brings them back.
- **Clear button** in every search box, and every table row lights up under the pointer.
- **Safer batch firmware updates** (#34): switches reboot bottom-up, furthest from the core first; if one doesn't come back properly, the reboots still waiting stop; and **Settings → Wait between reboots** adds a pause for spanning tree after each switch.

## 1.0.18

From [@Marcel1285](https://github.com/Marcel1285) in [#32](https://github.com/jaba0x/SwitchDesk/issues/32):

- **Rename ports.** On a switch's Ports tab, click **Edit names** or a port's name to change it. SwitchDesk shows the commands before it sends them (`name` on AOS-S, `description` on AOS-CX).
- **Port names from LLDP.** **Fill from LLDP** names ports after the device seen on them. Only ports without a name are filled, plus ports SwitchDesk named from LLDP before whose neighbor has changed; names you typed are never overwritten.
- **Automatic LLDP names**, off by default: **Settings → Name ports after their LLDP neighbors automatically** does the same each time a switch is read, and saves the config.

## 1.0.17

From [@JasonZhang0320](https://github.com/JasonZhang0320) in [#31](https://github.com/jaba0x/SwitchDesk/issues/31):

- **Firmware page: Address column and sorting.** The Updates list shows each switch's address, and every column sorts with a click on its header. The order is remembered.
- **Headers stay in view** in the Updates list and the firmware library while scrolling.
- **Pick an image to see its switches.** Click an image in the firmware library to list only the switches it would update. Click it again, or **Show all**, to go back.
- **Back to top.** A button appears in the corner of any long page once you scroll down, and takes you back to the top.

## 1.0.16

- **Turn off the automatic update check.** **Settings → Check for new versions automatically** stops SwitchDesk asking GitHub for new versions in the background. **Check for updates** still works when you click it.
- **Privacy policy and code signing policy.** [PRIVACY.md](https://github.com/jaba0x/SwitchDesk/blob/main/PRIVACY.md) lists everything SwitchDesk connects to and when; [CODE_SIGNING_POLICY.md](https://github.com/jaba0x/SwitchDesk/blob/main/CODE_SIGNING_POLICY.md) describes how releases are built and signed. Code signing for the Windows exe through SignPath Foundation is on its way ([#30](https://github.com/jaba0x/SwitchDesk/issues/30)).

## 1.0.15

- **Verifiable downloads.** Each release now comes with `SHA256SUMS.txt` and a signed build attestation from GitHub, so anyone can check that a download was built by this repository's workflow from its source: `gh attestation verify <file> --repo jaba0x/SwitchDesk`. See [SECURITY.md](https://github.com/jaba0x/SwitchDesk/blob/main/SECURITY.md) for why some antivirus products flag the unsigned Windows exe ([#30](https://github.com/jaba0x/SwitchDesk/issues/30)).

## 1.0.14

- **Stack models read cleanly.** AOS-S cuts long member models short in `show stacking` ("…3810M-16SFP+-2-slot S..."); the cut-off word is dropped, so a 3810M stack shows as "Aruba JL075A 3810M-16SFP+-2-slot". Checked against real output from [@JasonZhang0320](https://github.com/JasonZhang0320) in [#27](https://github.com/jaba0x/SwitchDesk/issues/27).

## 1.0.13

From [@JasonZhang0320](https://github.com/JasonZhang0320) in [#27](https://github.com/jaba0x/SwitchDesk/issues/27) and [#28](https://github.com/jaba0x/SwitchDesk/issues/28):

- **More front panel photos and SFP layouts.** The model list from the NetBox device type library only read files whose name starts with "Aruba", so models filed under other names (5400R, the 2930M and others) were missing. It now has 173 models, 88 with a photo, up from 108 and 68.
- **Your own front panel photos.** For a model the library has no picture of, put one in the data folder's `hardware` folder named after its part number, such as `JL256A.png`.
- **Fixed: a 3810M stack showed "hpStack_KB" as its model.** The model of a stack now comes from its members, so the faceplate, photo and firmware match work. 2930F and 2930M VSF stacks are now read too (`show vsf`), not only 3810M and 5400R stacking.
- **One uptime format** for every family, such as `64d 19h`, in the list and on the switch page. Hover it for the switch's own wording. Sorting by uptime sorts by time.
- **Resize and move columns** in the switch list: drag a header's edge to resize, drag a header onto another to move it. **Reset columns** in the Columns menu undoes it.
- **Headers stay in view** while scrolling the switch list and the tables on the switch pages.
- **Fold the sidebar** to its icons with **«** next to the SwitchDesk name.
- **Ctrl + mouse wheel zoom**, and Ctrl + plus, minus and 0 (⌘ on a Mac), from 75% to 150%. It's saved as the interface size in Settings.
- **Bigger port panel.** S, M, L and XL under the port panel on the Overview tab.

## 1.0.12

- **Sort the switch list by any column.** Click a header; click again to reverse. Addresses sort by number, so `10.0.0.20` comes before `10.0.0.132`.
- **Choose the columns.** A **Columns** button above the list shows or hides each column. New optional columns: Serial, **Boot ROM** (the AOS-S ROM version or the AOS-CX ServiceOS version) and Uptime.
- **Tags.** Give switches your own labels, such as core, access or building A, in their Edit dialog. Tags show in the list, are searchable, and clicking one shows only those switches, ready to select for a bulk action.
- **Interface font and size** in Settings, for readability on different screens.
- **Fixed: the Web button opened HTTPS on switches that only serve plain HTTP.** It now uses what the switch has on.
- **Fixed: "No time zone set" on switches that are right to run on UTC.** A switch without a time zone runs on UTC, which is correct in the UK, Ireland, Portugal or Iceland, so the note now only appears when your computer isn't on UTC/GMT.

The first five come from [@JasonZhang0320](https://github.com/JasonZhang0320) in [#25](https://github.com/jaba0x/SwitchDesk/issues/25), the time zone fix from [@mattgrimley](https://github.com/mattgrimley) in [#24](https://github.com/jaba0x/SwitchDesk/issues/24).

## 1.0.11

- **Clients lists every device.** The Clients page now opens with all learned MAC addresses, once each, at the port they're plugged into, with how many switches saw them on the way. Type to filter by address, switch, port, description or VLAN; click an address for its full path.

## 1.0.10

- **Settings uses the whole window**, like the other pages, instead of a narrow column.

## 1.0.9

- **Open a switch's web interface.** A **Web** button next to **SSH** on each switch's page, and a globe icon on each row of the switch list, open the switch's own web interface in your browser ([#23](https://github.com/jaba0x/SwitchDesk/issues/23)).

## 1.0.8

- **Choose your SSH client.** **Settings → SSH client** is now a list of the clients SwitchDesk knows for your computer: Windows Terminal, PuTTY, KiTTY, MobaXterm, SecureCRT and OpenSSH on Windows; Terminal, iTerm2, Ghostty, WezTerm and SecureCRT on macOS; the usual terminals on Linux. It finds them in their install folders, marks the ones that aren't installed, and shows the exact command it will run. **Custom command** is still there for anything else, now with `{dest}` (user@host) and `{url}` (ssh://…) too. A custom command set in 1.0.7 keeps working. ([#23](https://github.com/jaba0x/SwitchDesk/issues/23))

## 1.0.7

- **Open a switch in your own SSH client.** An **SSH** button on each switch's page, and a terminal icon on each row of the switch list. By default it uses the computer's terminal (Terminal on macOS, Windows Terminal or OpenSSH on Windows). Under **Settings → SSH client** you can set any program instead, such as PuTTY, MobaXterm or SecureCRT, with `{host}`, `{port}`, `{user}` and `{name}` filled in. The password is never passed on. Suggested by [@JasonZhang0320](https://github.com/JasonZhang0320) in [#23](https://github.com/jaba0x/SwitchDesk/issues/23).

## 1.0.6

- **Fixed: the false stack warning from 1.0.4 stayed until the next collection.** Snapshots saved by 1.0.4 still carried the old verdict, so a standalone AOS-CX switch kept showing "Stack member 1 is conductor" after updating, until it was collected again. Saved snapshots are now re-checked when SwitchDesk starts ([#22](https://github.com/jaba0x/SwitchDesk/issues/22)).

## 1.0.5

- **Fixed: standalone AOS-CX switches reported as a broken stack.** On AOS-CX 10.10 and later a switch calls itself the "conductor" (older releases said "master"), and a standalone 6100, 6200 or 6300 still lists itself as VSF member 1. SwitchDesk 1.0.4 took both as a failed stack member. A single member is now treated as no stack, and conductor counts as healthy. Reported by [@ThomasWestbeld](https://github.com/ThomasWestbeld) in [#22](https://github.com/jaba0x/SwitchDesk/issues/22).
- **Backup imports** skip archive entries with non-canonical paths.

## 1.0.4

Most of this release comes from a Reddit thread about SwitchDesk. Thanks to everyone who wrote in.

- **Clients: where is this device?** A new page in the sidebar. Type a MAC address, or part of one, and SwitchDesk lists every switch that learned it, with the **edge port** first and the uplinks along the path marked with the switch they lead to. Address tables are now read with every collection.
- **New checks.** Failed login attempts in the recent log; ports that keep flapping; local user accounts added or removed since the last collection; outdated SSH ciphers, MACs and key exchange still offered by the switch; no time zone set.
- **Stacks.** AOS-S stacking and AOS-CX VSF members are read with their status and shown on the switch page. A missing or failed member is a critical problem, and a stack running as a chain instead of a ring is a warning.
- **Dependencies.** golang.org/x/crypto and the other golang.org/x modules are brought up to date, and the builds use Go 1.26. A workflow keeps them current.

## 1.0.3

- **SFP cages from the hardware.** SwitchDesk now knows which ports of each Aruba and HPE model are SFP cages, from the [NetBox device type library](https://github.com/netbox-community/devicetype-library). The faceplate draws them as SFP ports even when they're empty or hold a copper module. 108 models are in the list.
- **Front panel photos, if you want them.** Turn on **Settings → Show front panel photos** and the switch's Overview tab shows a photo of its model, for the 68 models the library has one of. Each photo is downloaded once from GitHub and kept in the data folder. It's off by default, so SwitchDesk doesn't go online unless you ask.

Suggested by [@deuce361](https://github.com/deuce361) in [#20](https://github.com/jaba0x/SwitchDesk/issues/20).

## 1.0.2

- **Site filter.** Pick a site at the top of the sidebar, and the dashboard, switch list, network map, VLANs and firmware pages show only that site's switches. A VLAN change made there only reaches that site, which matters when the same VLAN ID means different things at different sites. With all sites shown, the multi-switch VLAN dialogs tag each switch with its site and warn when a change spans several. Contributed by [Arne Naessens](https://github.com/ArneNaessens) in [#19](https://github.com/jaba0x/SwitchDesk/pull/19).
- Fixed: AOS-S switches with `web-management ssl` and `no web-management plaintext` were still flagged for plain HTTP. They keep answering on port 80, but only to redirect the browser to HTTPS. SwitchDesk now looks at what port 80 sends back, and a redirect to HTTPS no longer counts. Reported by [@mattgrimley](https://github.com/mattgrimley) in [#18](https://github.com/jaba0x/SwitchDesk/issues/18).

## 1.0.1

- Fixed: on AOS-S, ports that belong to a trunk (listed as `13-Trk3` or `1/A1-Trk1`) were left out of the port list and the faceplate. They're back, and the port's tooltip names its trunk.
- Fixed: fiber ports reported as `1000SX`, `1000LX` or `100FX` were drawn as copper ports.
- Dual-personality (combo) ports, such as 21-24 on a 2930M 24G, stay together in one block whatever is plugged in, and the gaps between the copper, SFP and module blocks are wider.

Thanks to [@glepping](https://github.com/glepping) for the output from a 2930M stack ([#14](https://github.com/jaba0x/SwitchDesk/issues/14)).

## 1.0.0

- **Languages.** Pick the interface language under **Settings → Language**, or let SwitchDesk follow your computer. English and a German draft come with this release, and translations are plain JSON files: put one in the data folder's `translations` folder and it shows up in the list, no building needed. Every language is welcome, see [Translating](translating.md). Asked for by [@RashbaNor](https://github.com/RashbaNor) in [discussion #5](https://github.com/jaba0x/SwitchDesk/discussions/5).
- **Optional app password.** Off unless you turn it on in **Settings → App password**. SwitchDesk then asks for it at start and reads nothing until it's entered. The key for the saved switch passwords is stored encrypted with it (Argon2id + AES-GCM), so they can't be read from the data folder without the password. The window can lock after an idle time, or with **Lock now**. A forgotten password can be dropped from the lock screen, which clears the saved switch passwords but keeps everything else. Suggested by [@BarracudaGDU](https://github.com/BarracudaGDU) in [#13](https://github.com/jaba0x/SwitchDesk/issues/13).
- **Faceplates look like the hardware.** Each member of a stacked switch gets its own row, and SFP and module ports (`A1`…) are separate blocks with a gap. Suggested by [@glepping](https://github.com/glepping) in [#14](https://github.com/jaba0x/SwitchDesk/issues/14).
- Fixed: on stacked AOS-S switches (2930M, 3810, VSF), the module ports such as `1/A1` were missing, and port ranges like `1/1-1/24` weren't understood, so VLAN membership on stacks was read wrong ([#14](https://github.com/jaba0x/SwitchDesk/issues/14)).
- Fixed: the firmware table's last column covered another one in a narrow window; the table now scrolls.

## 0.9.10

- **Port access.** A new tab on AOS-S and AOS-CX switches manages RADIUS servers, 802.1X and MAC authentication per port and switch-wide, the VLAN for clients that don't log in (AOS-S), and local roles (AOS-CX). AOS-CX switches also list their connected clients. Two new checks: port authentication with no RADIUS server, and 802.1X set on ports but off for the switch. Contributed by [Arne Naessens](https://github.com/ArneNaessens) in [#15](https://github.com/jaba0x/SwitchDesk/pull/15).
- Fixed: the VLANs page crashed when a switch had no VLAN list, for example after a failed read. Fixed by [Arne Naessens](https://github.com/ArneNaessens) in [#16](https://github.com/jaba0x/SwitchDesk/pull/16).
- Hardening: names read from a switch's config (RADIUS hosts, roles, ports, MAC addresses) no longer go into inline JavaScript on the Port access tab, and a RADIUS secret can't contain `?`, which the switch CLI would take as a request for help.

## 0.9.9

- Fixed: with a few hundred switches, the window could stay empty after a restart once every switch had been read ([#7](https://github.com/jaba0x/SwitchDesk/issues/7)). Measured with 284 fully read switches:
  - The window no longer waits for the saved data. It opens at once and says "Loading saved data… 120 of 284 switches" while the rest comes in.
  - Saved data loads about twice as fast. The raw command output, the bulk of each switch's file, is now read only when you open that switch's **Raw output** tab.
  - The dashboard and the network map are about 15 times faster to build (0.16 s instead of 2–3 s). Matching up links between switches used to compare every link with every other.
  - If the first load is ever slow, the window says "Loading the dashboard…" instead of staying empty.

  Thanks to [@Y4nnickB](https://github.com/Y4nnickB) for the report and the screenshot.

## 0.9.8

- Fixed: switches whose hostname has a character such as `+`, `&`, `/`, a space or an umlaut couldn't be read. SwitchDesk didn't recognise their prompt and stopped with "no CLI prompt within 20s". Reported by [@MarcelW85](https://github.com/MarcelW85) and [@new-it](https://github.com/new-it) in [#10](https://github.com/jaba0x/SwitchDesk/issues/10).

## 0.9.7

- **Port names.** The names set on the switch now show in the ports table and when you hover a port on any faceplate, for example "Port 3 · Printer-2nd-floor". SwitchDesk reads `name "..."` from the AOS-S config and the full `description` from AOS-CX. Names appear after the next read of each switch. Requested by [@MarcelW85](https://github.com/MarcelW85) in [#9](https://github.com/jaba0x/SwitchDesk/issues/9).

## 0.9.6

- **Disabled ports look different from ports that are down.** On the faceplates a disabled port is now an outline with a slash, and a key explains the colours. The ports table has one Status column (Up, Down or Disabled), and port counts read like "12/48 · 3 disabled". Contributed by [Arne Naessens](https://github.com/ArneNaessens) in [#8](https://github.com/jaba0x/SwitchDesk/pull/8).
- Fixed: AOS-S switches that name their time server with `ntp server-name`, such as the J9774A and J9775A, were reported as having no NTP server. Contributed by [Arne Naessens](https://github.com/ArneNaessens) in [#12](https://github.com/jaba0x/SwitchDesk/pull/12), reported by [@new-it](https://github.com/new-it) in [#11](https://github.com/jaba0x/SwitchDesk/issues/11).

## 0.9.5

- Fixed: with a big firmware folder, or files in it that aren't switch images, the window could stay blank at startup. SwitchDesk read every file in the folder before the window could load, and read files it didn't recognise again on every start. Now it starts from the saved list of images and looks at the folder in the background. Files it can't recognise are remembered and skipped until they change. Thanks to [@aw-glaronia](https://github.com/aw-glaronia) for finding that clearing the firmware folder helped, and to [@Y4nnickB](https://github.com/Y4nnickB) for the report ([#7](https://github.com/jaba0x/SwitchDesk/issues/7)).

## 0.9.4

- Fixed: clicking a switch that has no problems at all did nothing on the Switches page (it just jumped to the top). The switch's problem list arrived empty in a form the page didn't expect. The dashboard had the same weakness on a network with no problems. Thanks to [@aw-glaronia](https://github.com/aw-glaronia) for the report and the error details ([#4](https://github.com/jaba0x/SwitchDesk/issues/4)).

## 0.9.3

- **Change a VLAN on many switches at once.** The VLANs page has **Edit** and **Delete** on every row and a **New VLAN** button. Rename a VLAN everywhere, add it to switches, or remove it, then review the exact commands for each switch before anything is sent. Contributed by [Arne Naessens](https://github.com/ArneNaessens) in [#6](https://github.com/jaba0x/SwitchDesk/pull/6). Thank you!
- VLAN changes show up right away instead of after the next read of the switch.
- When a page can't be shown, SwitchDesk now says so, with details you can copy into an issue, instead of showing nothing ([#4](https://github.com/jaba0x/SwitchDesk/issues/4), [#7](https://github.com/jaba0x/SwitchDesk/issues/7)).
- With many switches, starting up could take longer than the window waited for, which left it empty. It now waits up to 30 seconds and shows "Starting SwitchDesk…" meanwhile ([#7](https://github.com/jaba0x/SwitchDesk/issues/7)).

## 0.9.2

This release fixes security issues found in a code review and by GitHub code scanning (CodeQL). Please update.

### Security

| Severity | Issue | Who could exploit it |
|---|---|---|
| High | Switch IDs in an imported `.sdbak` were used as file paths | Someone who gets you to import a crafted export |
| Medium | Imported switch IDs were shown in the window without escaping | Someone who gets you to import a crafted export |
| Medium | Firmware file names could add commands to the switch's `copy` command | Someone who gets a crafted file into your firmware folder (macOS/Linux) |
| Medium | AOS-CX firmware upload accepted any HTTPS certificate | Someone on the network between you and the switch |
| Medium | Instant On (web interface) login accepted any certificate and could be downgraded to plain text | Someone on the network between you and the switch |
| Medium | Test connection ignored the saved SSH host key | Someone on the network between you and the switch |

In detail:

- **Imports.** IDs in an imported `.sdbak` are checked, and replaced when they aren't in the form SwitchDesk uses. Before, a crafted ID such as `../../folder` let the app read, write or delete files outside the data folder, and markup in an ID could run script in the window. Files already on disk are checked too. In merge mode, an imported credential is matched to one of yours only when both the username and the password match, so an imported switch can't borrow your password. Imported settings are kept within the normal ranges.
- **HTTPS certificates are pinned.** AOS-CX firmware uploads and Instant On sign-ins now remember the certificate a switch shows the first time, the same way SSH host keys are remembered. If it changes, SwitchDesk stops before sending the password and shows a warning. **Trust new key** on the switch page clears it.
- **No plaintext downgrade.** Once an Instant On switch has offered encrypted login, a later request for the password in plain text is refused.
- **Test connection** on a saved switch checks the stored SSH host key, so it doesn't send the password to a switch with a different key.
- **Firmware file names.** Files copied into the firmware folder by hand get a safe name if theirs has spaces, quotes, line breaks or other unusual characters. Every value in the switch's `copy tftp` command is checked as well.
- **Smaller fixes.** The Instant On session path and redirects have to stay on the switch itself. The Download update button only opens this project's release pages. File names and links no longer go into inline JavaScript in the window.

### What you'll notice

- After updating, each AOS-CX and Instant On switch learns its HTTPS certificate on its next connection. You don't need to do anything.
- If a switch is later reset or replaced, its page shows "The switch's identity changed" until you click **Trust new key**.
- A firmware image you copied in by hand with an unusual name may now show up under a slightly different name.

To report a security problem, see [SECURITY.md](https://github.com/jaba0x/SwitchDesk/blob/main/SECURITY.md).

## 0.9.1

- Pages use the full width of the window. The switch list no longer scrolls sideways on wide screens.
- Instant On 1930 (web interface): a reading no longer stops with "the web session has ended" when the switch answers a page it doesn't have, such as PoE on the 8-port JL680A. SwitchDesk checks the session is still alive and carries on. PoE isn't read from models without PoE.
- Instant On: the sign-in also works when the switch sets its session cookie without a path.
- When a session really does end, the message now says which page was refused and what the switch said.

## 0.9.0

- New **Status check** setting under Settings → Monitoring: **SSH port** (what earlier versions did), **Ping (ICMP)** or **Off**. The SSH port check opens a connection to every switch every 30 seconds, and switches log each one as an SSH connection. Ping avoids that; Off stops background checks completely, and a switch's status then comes from its reads. Old settings keep the SSH port check.

## 0.8.3

- The window opens maximised.
- The dashboard's problems list has a quick filter: type to match the problem, switch name or details (press `/` to jump there, Esc to clear), and pick a category. It works together with the severity chips and shows how many of the problems match.

## 0.8.2

- Delete and Remove buttons work in the Mac app. They asked for confirmation with a browser dialog that the app's window doesn't show, so the answer was always "cancel". Confirmation now uses SwitchDesk's own dialog, for switches, firmware images, credentials and replacing data on import.

## 0.8.1

- **Instant On (web interface)** is back in the switch type list, in both Add switch and Edit switch. Picking it switches the dialog to the web interface: port 443 and the switch's web login. Editing an Instant On switch that was added for SSH opens it this way too, so saving moves it to the web interface.

## 0.8.0

- Optical levels for SFP, SFP+ and QSFP transceivers on AOS-S and AOS-CX: Rx and Tx power in dBm (per lane on QSFP), temperature, model and serial, in a new **Optics** table on the Ports tab and in the port LED tooltips.
- New problems: **Optical power alarm** and **Optical power warning**. On AOS-CX they use the levels the transceiver itself reports. AOS-S doesn't report levels, so its recent optical alarms are shown as a warning. Unused SFPs in ports that are down are ignored.

## 0.7.0

- Instant On switches in local management mode can be added. They have no SSH, so SwitchDesk signs in to the switch's web interface with its admin login, the same encrypted login the web page uses, and signs out after each reading. In **Add switch**, pick **Instant On (local)**; in **Add many**, pick **Instant On (web interface)**.
- They show model, firmware, ports with PoE and loops, spanning tree, LLDP neighbors for the map, VLANs, fans, power, temperature and logs.
- New problems for them: a clock that's out (with the SNTP server that never answered), and no loop protection when spanning tree is off too.
- Instant On switches added over SSH earlier get a **Use web interface** button on their page.
- AOS-S: "Unsaved changes" no longer shows when the switch says its running configuration hasn't changed since the last save.

## 0.6.0

- Instant On switches managed from the cloud can be added. They have no SSH, so SwitchDesk reads them from the Instant On portal with your Instant On account. In **Add switch**, pick **Instant On cloud**, sign in, and choose switches from every site the account can see.
- They show online/offline status, ports with PoE draw and loops, portal alerts, firmware status and PoE budget. The devices on their ports put them on the network map.
- Instant On accounts are kept with your other credentials, encrypted, and move with an export.
- The map merges a link reported from both ends even when one end doesn't name its port.

## 0.5.3

- The network map no longer draws links between branches that are only connected through routers. A neighbor is now matched to a switch by its chassis MAC first. A matching IP address or name only counts if the MAC agrees, or if the other switch reports the link back. Branches that reuse the same private subnets used to get false links this way.
- "Different spanning-tree roots" is only raised for switches joined by layer 2 links. Routed branches each have their own root, and that's no longer flagged.

## 0.5.2

- AOS-CX firmware upload over HTTPS works with switches whose self-signed certificate has a negative serial number, such as the 6100. Before, the upload failed with "x509: negative serial number" and fell back to TFTP.
- The job log lists exactly which web server settings were changed for the upload.

## 0.5.1

- Firmware updates on AOS-CX upload the image over HTTPS to the switch's REST API, so the switch no longer has to reach your computer over TFTP. The web server is turned on in the management VRF for the upload if it was off, and turned off again afterwards.
- Firmware updates on AOS-CX no longer hang at "Continue (y/n)?". AOS-CX needs Enter after the answer; SwitchDesk now presses it, and switches that act on the single key (AOS-S) still get only the key.
- A TFTP copy that the switch never starts, or that stops moving, now fails after two minutes with the reason, instead of waiting until the switch logs the session out.
- Telnet and plain HTTP are checked by trying TCP ports 23 and 80 directly. A config that couldn't be read, or an Instant On switch, no longer shows a Telnet warning that isn't true. The switch page shows what was seen on each port.

## 0.5.0

- Firmware updates on AOS-S upload the image over SSH (SFTP or SCP), so they work over a VPN or zero trust access where the switch can't reach your computer. `ip ssh filetransfer` is turned on for the upload and the previous settings are restored afterwards.
- TFTP stays as the fallback and for AOS-CX. A failed TFTP copy now says when the switch couldn't reach your computer.

## 0.4.0

- A yellow bar tells you when a newer SwitchDesk is on GitHub; **Settings → Check for updates** checks on demand.
- About section and author credit.

## 0.3.0

- Firmware updates: library of images (add files or download links), available updates per switch, primary and secondary banks, one-click update with reboot or copy only, update jobs with logs.
- Automatic firmware updates: copy to the spare bank, or install inside a maintenance window.
- Built-in TFTP server for switches to download images from.

## 0.2.0

- Switch list: checkboxes with bulk collect, disable, enable and delete; per-row buttons; search by name, address, model or state.
- Disabled switches: paused without losing their data.
- Choose where the data folder lives; move or copy it.
- Export and import between computers with a passphrase-protected `.sdbak` file.

## 0.1.0

- First release: dashboard with problems and port faceplates, switch pages (system, spanning tree, ports, VLANs, neighbors, config, logs, console, raw output), VLAN editing with review, VLAN matrix, LLDP/CDP network map, config copies with compare.
- AOS-CX, AOS-S and Instant On over SSH.
