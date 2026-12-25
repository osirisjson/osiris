# OSIRIS JSON Network Resource Taxonomy<!-- omit in toc -->

| Field | Value |
|---|---|
| Author | Tia Zanella ([@skhell](https://github.com/skhell)) |
| Revision  | `1.1.0-DRAFT.1` |
| Creation date | 13 November 2026 |
| Last revision date | 24 December 2026 |
| Status    | Draft |
| OSIRIS JSON Target Specification | [OSIRIS JSON Specification v1.1 working draft](../../../../specification/v1.1/OSIRIS-JSON-v1.1.md) |
| OSIRIS JSON Target Core schema | [OSIRIS JSON v1.1 schema draft](../../../../schema/v1.1/osiris.schema.json) |
| License | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) |

## Table of Contents<!-- omit in toc -->

- [How to find an OSIRIS JSON type](#how-to-find-an-osiris-json-type)
  - [OSIRIS JSON Network Type Index](#osiris-json-network-type-index)
- [How to read an entry](#how-to-read-an-entry)
  - [Metadata consistency](#metadata-consistency)
- [Use the property profiles](#use-the-property-profiles)
  - [Choosing property names](#choosing-property-names)
- [Clarifications proposed in this draft](#clarifications-proposed-in-this-draft)
- [Source and generated artifacts](#source-and-generated-artifacts)

We maintain the network resource vocabulary in the JSON files in this
directory. Each entry describes a type, when to select it, optional
portable properties and an example resource.

> [!NOTE]
> This is draft `1.1.0-DRAFT.1`, targeting `OSIRIS JSON Specification v1.1 working draft`.
> It contains a whole new `network.*` OSIRIS JSON types expansion from
> the 11 plus 4 in Appendix C.2 presented in the [OSIRIS JSON Specification v1.0](../../../../specification/v1.0/OSIRIS-JSON-v1.0.md#75-network-resources).
> Completed placeholders and proposed clarifications are identified in
> each entry's `draft_notes`. All entries remain draft, these additions
> do not amend the OSIRIS JSON Specification or declare a release.

## How to find an OSIRIS JSON type

The OSIRIS JSON Type filenames organize the source for maintainers and
contributors.

### OSIRIS JSON Network Type Index

| OSIRIS JSON Type | Definition | Source |
|---|---|---|
| `network.accesspoint` | Wireless Access Point | [wireless.json](wireless.json) |
| `network.accesspoint.port` | Access Point Port | [interfaces.json](interfaces.json) |
| `network.acl` | Network Access Control List | [security.json](security.json) |
| `network.bridge.domain` | Layer 2 Bridge Domain | [logical.json](logical.json) |
| `network.circuit` | Network Circuit | [connectivity.json](connectivity.json) |
| `network.client` | Network Client | [devices.json](devices.json) |
| `network.cluster` | Network Device Cluster | [devices.json](devices.json) |
| `network.controller` | Network Controller | [devices.json](devices.json) |
| `network.dhcp.server` | DHCP Service | [services.json](services.json) |
| `network.dns.record` | DNS Record or Record Set | [services.json](services.json) |
| `network.dns.server` | DNS Server or Resolver | [services.json](services.json) |
| `network.dns.zone` | DNS Zone | [services.json](services.json) |
| `network.endpoint` | Private Service Endpoint | [connectivity.json](connectivity.json) |
| `network.firewall` | Network Firewall | [security.json](security.json) |
| `network.firewall.port` | Firewall Port or Interface | [interfaces.json](interfaces.json) |
| `network.firewall.rule` | Firewall Rule | [security.json](security.json) |
| `network.gateway` | Network Gateway | [devices.json](devices.json) |
| `network.gateway.port` | Gateway Port or Interface | [interfaces.json](interfaces.json) |
| `network.interface` | Network Interface | [interfaces.json](interfaces.json) |
| `network.interface.bridge` | Bridge Interface | [interfaces.json](interfaces.json) |
| `network.interface.cellular` | Cellular Data Interface | [interfaces.json](interfaces.json) |
| `network.interface.lag` | Link Aggregation Interface | [interfaces.json](interfaces.json) |
| `network.interface.radio` | Wireless Radio Interface | [interfaces.json](interfaces.json) |
| `network.ip` | Independently managed IP address, reservation or shared virtual IP | [logical.json](logical.json) |
| `network.ip.pool` | Managed pool of IP address ranges or prefixes available for allocation | [logical.json](logical.json) |
| `network.loadbalancer` | Network Load Balancer | [devices.json](devices.json) |
| `network.loadbalancer.port` | Load Balancer Port or Interface | [interfaces.json](interfaces.json) |
| `network.modem` | Network Modem | [devices.json](devices.json) |
| `network.nat` | Network Address Translation Service | [services.json](services.json) |
| `network.nat.rule` | Network Address Translation Rule | [security.json](security.json) |
| `network.ntp` | Network Time Service | [services.json](services.json) |
| `network.ont` | Optical Network Terminal | [devices.json](devices.json) |
| `network.router` | Network Router | [devices.json](devices.json) |
| `network.router.port` | Router Port or Interface | [interfaces.json](interfaces.json) |
| `network.routetable` | Route Table | [logical.json](logical.json) |
| `network.security.group` | Network Security Group | [security.json](security.json) |
| `network.ssid` | Wireless Network Profile | [wireless.json](wireless.json) |
| `network.subnet` | IP Subnet | [logical.json](logical.json) |
| `network.switch` | Network Switch | [devices.json](devices.json) |
| `network.switch.port` | Switch Port or Interface | [interfaces.json](interfaces.json) |
| `network.tunnel` | Network Tunnel | [connectivity.json](connectivity.json) |
| `network.tunnel.endpoint` | Tunnel Endpoint | [connectivity.json](connectivity.json) |
| `network.vlan` | Virtual LAN | [logical.json](logical.json) |
| `network.vpc` | Virtual Private Cloud or Virtual Network | [virtual.json](virtual.json) |
| `network.vpc.peering` | Virtual Network Peering | [connectivity.json](connectivity.json) |
| `network.vpn` | Virtual Private Network | [connectivity.json](connectivity.json) |
| `network.vrf` | Virtual Routing and Forwarding Instance | [logical.json](logical.json) |
| `network.vxlan` | VXLAN Segment | [virtual.json](virtual.json) |

All entries here have `kind: "resource"`. A group or connection can have
the same type spelling with different semantics. These files do not
define those other kinds or the complete historical alias catalogue.

## How to read an entry

| OSIRIS JSON Field | Definition |
|---|---|
| `metadata` | Module contract version, draft status and target specification version. |
| `family`, `category` | Source organization; not part of a resource object. |
| `resources` | Maintained resource definitions in this module. |
| `kind`, `type` | The registry identity, such as `(resource, network.router)`. |
| `approval_status` | Review status of this lexicon entry, currently `draft`. |
| `title`, `definition` | Short label and meaning of the resource type. |
| `domains` | Applicable domains: IT, OT and IoT; these are not type prefixes. |
| `use_when`, `do_not_use` | Guidance for distinguishing neighboring types. |
| `related_types` | Related resource types, not aliases or required relationships. |
| `properties_schema` | Advisory JSON Schema profile for the resource's `properties` object. |
| `osiris_example_resource` | One resource object; wrap it in a document to validate a complete snapshot. |
| `draft_notes` | Proposed definitions or differences to reconcile with the OSIRIS JSON Specification. |
| `references` | Supporting technical references where useful; they do not establish OSIRIS JSON Specification approval. |

For example, find `network.router` in [devices.json](devices.json).
Its property definitions give the JSON type, description and examples
for `manufacturer`, `model`, `version`, `management_ip` and
`routing_protocol`. The example resource shows how those properties fit
alongside `id`, `type`, `name`, `provider` and `status`.

Module metadata and entry approval status are separate from a
resource's operational `status`. The draft contract version is also
separate from the OSIRIS JSON document version and OSIRIS JSON Producer
software version.

### Metadata consistency

We use consistent metadata meanings across the eight network modules:

| OSIRIS JSON metadata field | Definition |
|---|---|
| `contract` | Identity of the resource lexicon contract, shared by its source modules. |
| `version` | Version of that contract, currently `1.1.0-draft.1`. |
| `status` | Contract publication status, currently `draft`. |
| `specification_version` | Target OSIRIS JSON specification version, currently `1.1.0`; separate from the lexicon version. |
| `introduced` | Date this source contract was introduced, currently `2026-12-13`. It is not the first specification release of each resource type or the last edit date. |
| `schema_file` | Planned aggregate auto-generated registry schema, resolved relative to the module file: `../../osiris.lexicon.schema.json`. It is not a schema for validating this source module. |
| `schema_dialect` | JSON Schema dialect used by the property profiles and planned auto-generated schema. |
| `schema_id` | Omitted until the generated aggregate declares a `$id`; any future value MUST match that identifier, rather than being inferred from a filename. |
| `description`, `repository` | Contract context and its owning repository. |

## Use the property profiles

All listed properties are optional. Omit unavailable values rather than
inventing a value or using an empty string, zero or `null` for unknown
information. A real zero or empty collection can still be meaningful.

The profiles use JSON Schema Draft 2020-12 and allow additional
properties. `x_osiris_suggested_values` gives vocabulary suggestions,
not a closed enumeration; `x_osiris_unit` documents a unit. Each profile
is self-contained so it can be read without resolving a generated
registry.

A profile check can report that a known property has an unexpected type
or value. It MUST NOT be used as an extra condition for accepting an
OSIRIS JSON document. The core schema and canonical SDK validator continue to
govern document validity, including acceptance of unknown valid types
and free-form properties. A missing property is not a validation error.

Use the common names when their meanings fit the source. Keep
provider-specific fields in namespaced `extensions` when they cannot be
translated faithfully. `provider.name` identifies the source system;
`properties.manufacturer` identifies the device manufacturer.

References in properties are advisory inventory data. Prefer OSIRIS JSON
resource IDs where a mapping is available. Represent topology links with
connections, and ensure their endpoints exist in the exported snapshot.
Do not invent resources just to satisfy an optional property reference.

The retained `interfaces.json` `fault_status` profile describes current
device faults at snapshot time.
OSIRIS JSON Producer execution events follow the separate
[operational log contract](../../log/log.json); its severity vocabulary
does not redefine device fault severity.

### Choosing property names

The [network naming schema](../../naming/resources.properties.network.json)
includes the [shared checks](../../naming/properties.json). Its default
check follows the [working specification](../../../../specification/v1.1/OSIRIS-JSON-v1.1.md).
Use the [naming guide](../../naming/README.md#distinguish-documented-names-from-proposals)
to compare current spellings with proposals. We check proposals in a
[separate check](../../naming/README.md#check-an-example). When adding
a top-level property, [check network coverage](../../naming/README.md#check-network-coverage)
to catch any missing names.

| Source value | Working draft | Proposed mapping | Example of the proposal |
|---|---|---|---|
| Private address or addresses | `private_ip` | `private_ip_address` | `"192.0.2.45"` or `["192.0.2.45"]` |
| Public address | `public_ip` | `public_ip_address` | `"203.0.113.10"` |
| All assigned interface addresses | `ip_addresses` | `ip_address` as an array | `["192.0.2.1", "2001:db8::1"]` |
| A designated primary router or firewall port address | `ip_address` as a string | `primary_ip_address` | `"192.0.2.1"` |
| All controller management addresses | `management_ips` in the table | `management_ip` as an array | `["192.0.2.10", "2001:db8::10"]` |
| A designated primary controller address | `management_ip` in the example | `primary_management_ip` | `"192.0.2.10"` |

- `network.client` and `network.interface` use a string for
  `private_ip_address`. `network.nat` uses an array. The
  `network.endpoint` profile accepts either form.
- On `network.controller`, `network.router.port` and
  `network.firewall.port`, keep the full list and report the primary
  address only when the source identifies it. Array order alone does
  not establish which address is primary. A firewall's primary address
  may include a prefix length. List entries contain bare addresses.
- A single address in the working draft does not establish that it
  is primary. Preserve the source's meaning when mapping older data.
  Other device profiles can still use a string for `management_ip`.
- `network.vlan` uses `vlan_id` for a numeric tag. On `network.ssid`,
  the same key refers to a VLAN resource. A reference can consist
  entirely of digits, so check the source definition before mapping it.
  We are considering `vlan_resource_id` for references. The bridge
  domain profile proposes a list of tags under `vlan_id`.

## Clarifications proposed in this draft

| Topic | Proposed treatment |
|---|---|
| Physical and virtual devices | `network.firewall`, `network.gateway`, `network.loadbalancer`, `network.router` and `network.switch` describe network roles for both physical devices and virtual appliances. Deployment form does not change the type; their corresponding `.port` types cover physical or logical interfaces. |
| Radio and SSID | `network.interface.radio` describes the operating radio; `network.ssid` describes the WLAN profile. The draft's copied WLAN mappings belong to the latter. |
| Aggregation | Prefer `network.interface.lag` for a new aggregate identity. Its member ports keep their own types. Preserve existing device-port aggregate mappings without duplicate resources. |
| Load balancer and its ports | `network.loadbalancer` identifies a physical or virtual appliance, software instance or managed load-balancing service. `network.loadbalancer.port` identifies its physical or logical network interfaces, following the same device/interface distinction as routers and switches. |
| Controller references | Refer to the declared `network.controller`; the draft's `network.wlc` mention does not register another type. |
| Gateway, NAT and VPN | Choose the specific known managed function. A multifunction device and a separate service need separate source identities before becoming separate resources. |
| DNS names | `network.loadbalancer.dns_fqdn` holds a DNS name. `network.vpc.dns_fqdn` is a boolean setting. We propose `dns_hostnames_enabled` for the VPC setting and retain both current spellings for review. |
| DHCP options | Configuration options alone do not establish an independently identifiable DHCP server. The draft provider mapping needs review. |
| Property naming | Preserve documented spellings while identifying preferred shared names. `vendor`/`manufacturer`, `name`/`vlan_name` and VPN endpoint names MUST be resolved before finalizing the property registry. |
| VLAN references | On `network.vlan`, `vlan_id` is an integer tag. SSID `vlan_id` and AP-port `native_vlan_id` currently mean string resource references. The field names need reconciliation, not silent coercion. |
| Gateway addresses | The gateway port table declares `ip_addresses` as an array. Its example uses an object. We accept both in the naming check while the profile proposes a list under `ip_address`. |
| Duplex | The existing specification permits `auto` as a configured setting. It does not mean an observed negotiated duplex mode. |

These are draft lexicon choices, not automatic migration instructions
or amendments to the OSIRIS JSON Specification. The source entries
retain the relevant details beside each affected type.

## Source and generated artifacts

We maintain the network vocabulary in these category files. The
[property index](../../README.md#how-to-read-the-property-index) is a
snapshot of their declarations. We plan to generate the combined
registry, indexes and `osiris.lexicon.schema.json` through the OSIRIS
JSON Go SDK. The planned schema describes the combined registry.
The [core schema](../../../../schema/v1.1/osiris.schema.json) defines
the structure of an OSIRIS JSON document.

We reference the following RFCs to explain the protocol concepts,
numeric limits and example values used in the property profiles. They
let contributors check the technical basis of a definition or constraint
when reviewing or extending the lexicon.

| Reference | What it supports in this lexicon |
|---|---|
| [RFC 7348, section 5: VXLAN](https://www.rfc-editor.org/rfc/rfc7348#section-5) | The 24-bit VXLAN Network Identifier used by `network.vxlan.vni`, `network.tunnel.endpoint.vni` and the optional `network.bridge.domain.vni`. |
| [RFC 2181, section 5: DNS record sets](https://www.rfc-editor.org/rfc/rfc2181#section-5) | The distinction between an individual DNS record and a record set with the same owner name, class and type in `network.dns.record`. |
| [RFC 2181, section 8: DNS TTL](https://www.rfc-editor.org/rfc/rfc2181#section-8) | The range of 0 through 2147483647 seconds for `network.dns.record.ttl_seconds`. |
| [RFC 5905, section 7.3: NTP packet fields](https://www.rfc-editor.org/rfc/rfc5905#section-7.3) | The meaning of the reported `stratum` values in `network.ntp`, including the unsynchronized and reserved values. |
| [RFC 9542, section 2.1.4](https://www.rfc-editor.org/rfc/rfc9542.html#section-2.1.4) | Documentation MAC addresses for interface and device examples. |

Use the [approved test data](../../README.md#approved-test-data-by-type)
for all examples. The VXLAN profile omits a `multicast_group` example
because the approved IP prefixes contain no multicast addresses.

Property paths in this table identify a resource type followed by a
property name; they are not additional resource types. These references
do not make optional properties required, add core validation rules or
claim full RFC conformance. The OSIRIS JSON Specification defines how we
represent resources; these RFCs support the networking details used in
the draft profiles.
