# Access lists

SwitchDesk reads the IPv4 access lists (ACLs) from the running config it already collects from each switch. Nothing extra is sent to the switches and no extra rights are needed. It works with AOS-S (`ip access-list extended` and `standard`, applied with `ip access-group`) and AOS-CX (`access-list ip`, applied with `apply access-list ip`).

## On one switch

![ACLs tab of a switch](images/switch-acls.png){ .shot }

The **ACLs** tab of a switch lists each access list with its rules in a table: rule number, permit or deny, protocol, source and destination with their ports, and options such as `established`. Next to the name it shows where the list is applied, for example **VLAN 10 routed in**. The last row of every list is the implicit deny that ends every ACL.

**Find an address** narrows the rules to the ones whose source or destination includes it, so `172.16.10.25` shows every rule that could touch that host. Typing a word instead searches the rule text.

Above the lists, SwitchDesk points out what's worth a look:

| Finding | It means |
|---|---|
| Rule N never matches | An earlier rule already catches everything it would, with the opposite action. It does nothing until it's moved up. |
| Rule N is never used | An earlier rule already does the same thing, so this one can go. |
| Rule N doesn't fit where it's applied | Its source (or destination, for an outbound list) is outside the VLAN's subnet, so it only matters for traffic from a router behind that VLAN. |
| Only denies, or empty | Everything where the list is applied is blocked. |
| Isn't applied anywhere | It filters nothing here, unless a RADIUS server or a user role hands it out. |
| Applied, but not in the config | A VLAN or port uses a list name the config doesn't have. |
| Has no effect | A routed list (`in` or `out` on a VLAN) on an AOS-S switch with IP routing off. |

Rules SwitchDesk can't read completely, such as AOS-CX object groups, are marked **not fully read**. They're never guessed at: checks that reach them say they aren't sure.

## Across the network

**ACLs** in the sidebar lists every access list on every switch, where each one is applied, and the findings of all switches together. A list with the same name but different rules on different switches is flagged, with a version number per switch, so copies that drifted apart stand out.

### Can it get through?

![A connection followed through the ACLs](images/acls.png){ .shot }

Enter two addresses, a protocol and a port, and SwitchDesk follows the connection through the ACLs on the way, in both directions:

1. Into the switches from the source's VLAN: lists applied to that VLAN, and the routed `in` list of the switch that routes it.
2. Out into the destination's VLAN: the routed `out` list and the VLAN lists there.
3. The same way back for the answer. A TCP answer counts as `established`, so a list that only lets replies through is shown working the way it's meant to.

For each step it shows the switch, the place, the list and the rule that decided, or the implicit deny when nothing matched. The result is one of **Gets through**, **Blocked** (the way there is stopped) or **No answer comes back** (it arrives, but the reply is stopped).

What it can't see, it says so:

- When the destination isn't in a subnet of your switches, the traffic leaves through the switch's routes and a firewall beyond may filter it too.
- When two subnets are routed by different switches, there may be routers or a firewall in between.
- ACLs on single ports aren't part of the check, because SwitchDesk doesn't know which port each address is plugged into.

The map's card for a switch lists the ACLs it applies, with a link to its ACLs tab.
