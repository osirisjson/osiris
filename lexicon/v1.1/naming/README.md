# OSIRIS JSON Naming Conventions<!-- omit in toc -->

| Field | Value |
|---|---|
| Author | Tia Zanella ([@skhell](https://github.com/skhell)) |
| Revision | `1.1.0-draft.1` |
| Creation date | 16 December 2026 |
| Last revision date | 24 December 2026 |
| Status | Draft |
| OSIRIS JSON Target Specification | [OSIRIS JSON v1.1 working draft](../../../specification/v1.1/OSIRIS-JSON-v1.1.md) |
| OSIRIS JSON Target Core schema | [OSIRIS JSON v1.1 draft schema](../../../schema/v1.1/osiris.schema.json) |
| License | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) |

We use the same name for the same concept across resource families.
For example, servers and access points both report a hardware serial
number as `serial_number`. We define it once in the [shared property schema](properties.json).
The [network property schema](resources.properties.network.json)
inherits the shared rules and defines network properties such as
`routing_protocol`.

## Table of Contents<!-- omit in toc -->

- [Choose a naming schema](#choose-a-naming-schema)
- [Choose a type](#choose-a-type)
- [Choose a property](#choose-a-property)
- [Distinguish documented names from proposals](#distinguish-documented-names-from-proposals)
- [Check network coverage](#check-network-coverage)
- [Contribute proposing a change](#contribute-proposing-a-change)
- [Check an example](#check-an-example)

## Choose a naming schema

Each file is a JSON Schema Draft 2020-12 schema. Give it the value
shown in the last column when checking a contribution.

| File | What it checks | Example input |
|---|---|---|
| [resources.json](resources.json) | A resource's `type` string | `"network.router.port"` |
| [properties.json](properties.json) | Shared property names and nested key spelling | `{"serial_number":"TST0000001"}` |
| [resources.properties.network.json](resources.properties.network.json) | A network resource's `properties` object, including the shared checks | `{"routing_protocol":["bgp","ospf"]}` |
| [connections.json](connections.json) | A connection's `type` string | `"network"` |
| [groups.json](groups.json) | A group's `type` string | `"physical.rack"` |

These are authoring checks. The [OSIRIS JSON v1.1 draft schema](../../../schema/v1.1/osiris.schema.json)
and [OSIRIS JSON v1.1 working draft](../../../specification/v1.1/OSIRIS-JSON-v1.1.md)
govern document validity. An unfamiliar type or property can still be
valid in an OSIRIS JSON document snapshot.

## Choose a type

Start with what the entry describes. An OSIRIS JSON resource represents
an item, an OSIRIS JSON connection describes a relationship and an
OSIRIS JSON group organizes members.

We identify a type by both `kind` and `type`. For example, a resource
and a group can both use `network.vpc` with different meanings.

Use lowercase letters and digits, with dots between segments. Resource
and group types have at least two segments. A connection can use one,
such as `contains`, or several, such as `physical.ethernet`.

## Choose a property

| What do I need to know? | Where to look |
|---|---|
| Which spellings and value types do families share? | [Shared properties](properties.json) |
| Which names and value types do network resources use? | [Network properties](resources.properties.network.json) |

We follow the [OSIRIS JSON v1.1 working draft](../../../specification/v1.1/OSIRIS-JSON-v1.1.md).
Use lowercase `snake_case`, include units where appropriate and keep
names stable across exports. The shared schema checks key spelling
inside nested objects and arrays. Family rules apply to the top-level
keys of the resource's `properties` object.

Check the meaning in the resource profile. For example, `vlan_id`
can be a numeric tag on a VLAN or a string reference on an SSID.
Keep provider-specific payloads in namespaced `extensions`.

## Distinguish documented names from proposals

Read `description` for the meaning of a property and `$comment` for
guidance on using it. For example, `admin_status` records the configured
state of a port, while `oper_status` records the observed link state.

| Source | Where to look in the network schema | Example |
|---|---|---|
| Working specification | `properties` and `$defs.network.properties`, plus the shared schema via `$ref` | An endpoint uses `private_ip`. |
| Additional names seen in examples | `$defs.specificationExamples.properties` | The VPN example uses `local_ip_address`. The table uses `local_gateway_ip`. |
| Draft network profiles | `$defs.proposals.properties` | Some profiles use `private_ip_address` and separate a primary address from the full list. |

An example can show a name before the specification defines its
value type. We keep that example for reference. If a profile proposes
a type, we check it only in proposal mode. For example, `band` holds
one string on a radio and an array on an SSID.

**All network properties are optional.** The JSON Schema keyword
`properties` checks a key only when it appears. Neither check has a
`required` list, so an empty object (`{}`) passes both.

The four keys at the top of the network schema have different rules
in the two modes. The documented check accepts a single value for
`management_ip`, `ip_address`, `subnet_id` and `vlan_id`. The draft
check selects `#/$defs/proposals`, which also accepts arrays for these
keys. Both checks inherit `$defs.network` and the shared property rules.

| Example | Documented check | Draft check |
|---|---|---|
| `{"management_ip":"192.0.2.52"}` | Pass | Pass |
| `{"management_ips":["192.0.2.52"]}` | Pass | Pass |
| `{"management_ip":["192.0.2.52"]}` | Proposal warning in the SDK | Pass |

When related keys appear in different checks, follow their `$ref`
links to the definitions grouped by topic. For example,
`$defs.management.$defs` keeps `management_ip`, `management_ips`, the
draft array form and `primary_management_ip` together. The same layout
keeps `dns_server` beside `dns_servers` and `band` beside `bands`.
Edit the definition in its topic and reference it from the applicable
check. Keep names that appear only in examples under
`$defs.specificationExamples`.

An unfamiliar key can pass the spelling check without having a
documented definition. The SDK's draft mode checks both the category
and shared proposals.
An `x_osiris_replacement` suggests a spelling for review. Check the
meaning before renaming any OSIRIS JSON Producer field.

From this directory, use [jq](https://jqlang.org/) to list shared names,
network-specific names and proposals separately.

```sh
# Shared names
jq -r '.properties | keys[]' properties.json

# Documented network names in addition to the shared names
jq -r '.properties + ."$defs".network.properties | keys[]' resources.properties.network.json

# Network proposals, including new value types for existing names
jq -r '."$defs".proposals.properties | keys[]' resources.properties.network.json
```

## Check network coverage

We include every top-level network profile key in the shared or network
naming schema. The profile defines the exact constraints for its
resource type. For example, `dns_fqdn` holds a hostname on a load
balancer and a boolean on a VPC. We keep both forms under review.
Nested fields such as `routes[].next_hop` stay with their parent profile.

If your checkout includes `../resources/network/*.json`, run this
from `naming/`. An empty list (`[]`) means every top-level profile key
has a naming definition. This check excludes names found only in
examples. It checks coverage, leaving value types and units to the SDK.

```sh
jq -s '
  (.[0].properties + .[1].properties + .[1]."$defs".network.properties
   + .[1]."$defs".proposals.properties | keys) as $known
  | [.[2:][] | .resources[] | .properties_schema.properties | keys[]]
  | unique - $known
' properties.json resources.properties.network.json ../resources/network/*.json
```

## Contribute proposing a change

1. Search the [existing issues](https://github.com/osirisjson/osiris/issues)
   and the schemas above. Reuse an existing key when its meaning and
   unit match. If a new resource type follows the existing naming rules,
   propose its definition and example in the resource module.
2. Open a [Lexicon naming proposal](https://github.com/osirisjson/osiris/issues/new?template=naming.yml)
   for a new convention or a change to an existing one. Include the
   version, affected types, proposed spelling, JSON value type and unit
   where relevant. Show how an OSIRIS JSON Producer would export the
   value and how OSIRIS JSON Consumers would read older data.
   Use the [approved test data](../README.md#approved-test-data-by-type)
   for all examples.
3. Choose the narrowest scope that covers the proposal. Put a type
   spelling rule in the appropriate [type schema](#choose-a-naming-schema).
   Define a shared property once in `properties.json`. Use
   `resources.properties.<category>.json` for category-specific
   properties. Keep per-type limits, nested fields and suggested values
   in the resource profile.
4. For a proposed property or value type, use `$defs.proposals` and
   preserve the documented form. Explain the meaning in `description`
   and any mapping or unit conversion in `$comment`. For a rename,
   show both spellings and explain when the replacement is safe.
5. Update the affected profile and its example together. Link the
   proposal and include your [check results](#check-an-example) in
   the [pull request](../../../CONTRIBUTING.md). Small editorial fixes
   can go straight to a pull request.

## Check an example

For a naming schema, add a representative value to the definition's
`examples` array. Storing a serial number such as `"TST0000001"` as a
string preserves its prefix and leading zeros. The pull request check
validates these examples with the [OSIRIS JSON SDK](https://github.com/osirisjson/osiris-sdk).

For a resource module, the SDK checks `osiris_example_resource` against
the core resource schema, the type's property profile and the applicable
naming rules. Use a development build that lists `taxonomy check` in
`osirisjson --help`. [ODR-0003](../../../docs/decisions/v1.1/ODR-0003-OSIRIS-JSON-LEXICON.md#5-repository-and-sdk-migration)
records the planned rename to `lexicon check`.

From the repository root, with the network modules present, run both
modes on the same sources. Include the category path to see findings
in resource examples as well as in the naming schemas.

```sh
osirisjson taxonomy check --mode documented lexicon/v1.1/naming lexicon/v1.1/resources/network
osirisjson taxonomy check --mode draft lexicon/v1.1/naming lexicon/v1.1/resources/network
```

For example, find `network.interface` in `resources/network/interfaces.json`
under `lexicon/v1.1/`. Its `osiris_example_resource.properties` includes
an address list such as `{"ip_address":["192.0.2.10"]}`.

| Mode | Expected result for the address list |
|---|---|
| `documented` | The documented form is a string. The SDK reports `T-NAM-002` because the list matches the proposal. |
| `draft` | The proposed array passes. The profile still checks the individual items. |

Follow the file path and JSON Pointer in each diagnostic. Exit status
`0` allows warnings, `1` indicates errors and `2` means the check could
not run. A naming warning alone does not invalidate a snapshot.

On a pull request, open **Checks -> SDK validation** for the automated
results. Errors fail the check. The log lists proposal warnings such
as `T-NAM-002` for review. You can use these results even if your local
SDK lacks the source checker.
