# The OSIRIS JSON Lexicon<!-- omit in toc -->

| Field | Value |
|---|---|
| Author | Tia Zanella ([@skhell](https://github.com/skhell)) |
| Revision | `1.1.0-draft.1` |
| Creation date | 16 December 2026 |
| Last revision date | 25 December 2026 |
| Status | Draft |
| OSIRIS JSON Target Specification | [OSIRIS JSON v1.1 working draft](../../specification/v1.1/OSIRIS-JSON-v1.1.md) |
| OSIRIS JSON Target Core schema | [OSIRIS JSON v1.1 draft schema](../../schema/v1.1/osiris.schema.json) |
| License | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) |

The OSIRIS JSON Lexicon describes infrastructure types and their
properties. The v1.1 draft includes 48 network resource types,
naming conventions for resources, connections and groups, and
registries for operational logging and diagnostics. Log records and
diagnostic reports are separate from OSIRIS JSON snapshots.

Start with the source modules below. The [OSIRIS JSON SDK](https://github.com/osirisjson/osiris-sdk)
development build can generate [indexes and schemas](#planned-osiris-json-sdk-outputs)
from those sources.

## Table of Contents<!-- omit in toc -->

- [Where to start](#where-to-start)
- [Validation codes](#validation-codes)
- [Property naming](#property-naming)
  - [Common properties](#common-properties)
- [How to read the property index](#how-to-read-the-property-index)
  - [Find a property in the source modules](#find-a-property-in-the-source-modules)
- [Source files and generated schemas](#source-files-and-generated-schemas)
  - [Planned OSIRIS JSON SDK outputs](#planned-osiris-json-sdk-outputs)
- [How to contribute](#how-to-contribute)
  - [Approved test data by type](#approved-test-data-by-type)

## Where to start

| I want to | Start here |
|---|---|
| Choose a network resource type | [Network type index](resources/network/README.md#osiris-json-network-type-index) |
| Choose a name for a type or property | [Naming conventions](naming/README.md) |
| Compare documented network properties with proposals | [Network property schema](naming/resources.properties.network.json) and [how to read it](naming/README.md#distinguish-documented-names-from-proposals) |
| Check how a property is used | [Search the source modules](#find-a-property-in-the-source-modules) |
| Compare network addresses and VLAN identifiers | [Network property guidance](resources/network/README.md#choosing-property-names) |
| Choose sample values for examples or fixtures | [Approved test data by type](#approved-test-data-by-type) |
| Find out which files to edit | [Source files and generated schemas](#source-files-and-generated-schemas) |
| Look up a document, authoring or log record diagnostic | [Diagnostic code guide](validate/README.md) |
| Work with OSIRIS JSON Producer execution events | [Operational log vocabulary](log/log.json) and [OSIRIS JSON Producer log contract](../../docs/guidelines/v1.1/OSIRIS-JSON-PRODUCER-LOG-CONTRACT.md) |
| Review changes and design decisions | [Changelog](CHANGELOG.md) and [decision records](../../docs/decisions/v1.1/README.md) |

> [!NOTE]
> A missing type or property in the Lexicon does not by itself make
> a document non-conformant. Consumers may use the profiles for Level 3
> domain validation. They must be able to process documents without
> access to a remote Lexicon service.
> See [ODR-0003](../../docs/decisions/v1.1/ODR-0003-OSIRIS-JSON-LEXICON.md#3-specification-and-validation).

## Validation codes

For `T-*` findings from a Lexicon source check, use
[authoring.json](validate/authoring.json). The [diagnostic code guide](validate/README.md)
explains how to locate the source of a finding.

For `L-*` findings on a Producer's operational log, use
[log-records.json](validate/log-records.json). These codes cover JSON
lines, record fields and event rules. Findings about the log vocabulary
itself use `T-LOG-*`. Neither check establishes snapshot validity.

For `V-*` findings from document validation, use
[validate.json](validate/validate.json). To check a code from this
directory, run

```sh
jq '.codes["V-PROV-005"]' validate/validate.json
```

- For document diagnostics, read `stage`, `default_severity`, `title`,
  `description` and `tags`. If a code is deprecated, use `replaced_by`
  for new reports. We identify the SDK registry in `metadata.sdk_baseline`.
- For the [working specification](../../specification/v1.1/OSIRIS-JSON-v1.1.md),
  read `definitions`. These entries preserve the original
  descriptions, examples and validation levels, even where they differ
  from the SDK. Sample reports appear in `diagnostic_examples`.
- Three diagnostics come from the SDK alone. `V-DOC-005`, `V-DOC-006`
  and `V-DIAG-001` have `origin: "sdk"` and an empty `definitions` list.

The draft uses four identifiers twice. We keep `V-PROV-001` through
`V-PROV-004` for the rules under “Provider required fields”. For the
rules under “Provider validation rules”, we keep the draft identifier
in `original_code` and follow the SDK assignments below.

| Provider validation rule | Draft identifier | Registry identifier | Use for new reports |
|---|---|---|---|
| Lowercase name | `V-PROV-001` | `V-PROV-005` | `V-PROV-003` |
| Name format | `V-PROV-002` | `V-PROV-006` | `V-PROV-003` |
| Well-known name | `V-PROV-003` | `V-PROV-007` | `V-PROV-004` |
| Recommended provider fields | `V-PROV-004` | `V-PROV-008` | `V-PROV-008` |

## Property naming

**We use the same name and unit for the same concept across categories.**
The [shared property schema](naming/properties.json) covers names we
use across categories. For example, a switch and a server both use
`serial_number`. Storing `"TST0000001"` as a string preserves the
prefix and leading zeros.

The [specific network property schema](naming/resources.properties.network.json)
reuses the shared checks and covers [network profile keys](naming/README.md#check-network-coverage).
We keep names from examples and proposed changes
[separate from documented definitions](naming/README.md#distinguish-documented-names-from-proposals).
Read `$comment` for practical guidance on how to map a value.

These conventions apply to keys inside `properties`, including nested
objects. They build on the [working draft specification](../../specification/v1.1/OSIRIS-JSON-v1.1.md).
Operational log attributes follow their own contract.

- Use a standard field when it fits. For example, `provider.name`
  identifies the source system and `properties.manufacturer` identifies
  the organization that made the device.
- Use lowercase `snake_case` for keys, including abbreviations such as
  `mac_address`. We use dots for type names such as `network.router`.
- Give the role of a value when known. A private IP address and an
  address used for management describe different roles. Preserve that
  distinction even when the addresses happen to be equal.
- Keep the key stable across exports. Check the type profile for
  whether it accepts a single value, a collection or both.
- Include the unit in measured quantities, such as `speed_mbps`.
  Record the same unit in the profile with `x_osiris_unit`.
- Use namespaced `extensions` for provider-specific data that would
  lose meaning in a shared property.

### Common properties

| Property | Scope | JSON type | Description | Example |
|---|---|---|---|---|
| `manufacturer` | Shared | string | Device manufacturer | `"Example Networks"` |
| `model` | Shared | string | Device model | `"TEST-EDGE-01"` |
| `serial_number` | Shared | string | Hardware serial number | `"TST0000001"` |
| `mac_address` | Network | string | MAC address of a device or interface | `"00:00:5e:00:53:01"` |
| `private_ip` | Network | string or array | Private addresses of an endpoint | `"192.0.2.45"` |
| `routing_protocol` | Network | array | Routing protocols enabled on a router | `["bgp", "ospf"]` |

Use these names where the meaning fits. For example, a provider's
inventory identifier belongs in `provider.native_id`. It can differ
from the serial number printed on the device.

Some network profiles propose `private_ip_address` for `private_ip`
and `primary_ip_address` alongside an address list. See the
[network mappings under review](resources/network/README.md#choosing-property-names)
before changing an existing OSIRIS JSON Producer.

## How to read the property index
### Find a property in the source modules

To find resource types that declare `serial_number` as a top-level
property, run this [jq](https://jqlang.org/) query from `lexicon/v1.1/`.
Each line gives the source file and the resource type.

```sh
jq -r --arg key serial_number '
  .resources[]
  | select(.properties_schema.properties | has($key))
  | [input_filename, .type] | @tsv
' resources/*/*.json
```

For example, open [devices.json](resources/network/devices.json) and
find `network.modem`. Its `properties_schema` describes the value and
`osiris_example_resource` shows how to export it. Compare the profile
with the [shared definition](naming/properties.json) before reusing the
key. For nested properties, follow the enclosing object's `properties`
or the array's `items` in the profile.

## Source files and generated schemas

Edit the Markdown guides and the JSON sources listed below. For each
new resource category, place its modules under `resources/<category>/`.

| Source | What to edit |
|---|---|
| [README.md](README.md) and [CHANGELOG.md](CHANGELOG.md) | Shared guidance and change history |
| [naming/resources.json](naming/resources.json), [naming/connections.json](naming/connections.json) and [naming/groups.json](naming/groups.json) | Spelling of resource, connection and group types |
| [naming/properties.json](naming/properties.json) | Shared property names, value types, units and nested key spelling |
| [naming/resources.properties.network.json](naming/resources.properties.network.json) | Network property names, examples and proposals |
| [`resources/network/*.json`](resources/network/README.md) | Network types, property profiles and examples |
| [log/log.json](log/log.json) | Operational log vocabulary |
| [validate/validate.json](validate/validate.json) | Document validation codes, rule definitions, severities and diagnostic examples |
| [validate/authoring.json](validate/authoring.json) | Lexicon authoring codes, default severities and guidance for contributors |
| [validate/log-records.json](validate/log-records.json) | Diagnostic codes for individual lines and operational log records |

### Planned OSIRIS JSON SDK outputs

The repository keeps the source modules under version control.
A development build of the [OSIRIS JSON SDK](https://github.com/osirisjson/osiris-sdk)
with `osirisjson lexicon generate` can produce the following six files
locally. Edit the source modules and leave the generated files out of
your contribution. For example, change shared definitions in
`naming/properties.json`. The SDK builds the root `properties.json`
index from those definitions and the profiles.

| Generated file | Purpose |
|---|---|
| `resources.json` | Index of resource types |
| `registry.json` | Type definitions, property profiles and source locations |
| `properties.json` | Property definitions and declarations across profiles |
| `osiris.lexicon.schema.json` | Schema for `registry.json` |
| `osiris.properties.schema.json` | Schema for the property index |
| `osiris.log.schema.json` | Schema for an individual operational log record |

The files `naming/connections.json` and `naming/groups.json` check type
spelling. The current sources contain no connection or group type
definitions, so the SDK does not generate indexes for them.

We use [JSON Schema Draft 2020-12](https://json-schema.org/draft/2020-12/schema)
for the naming schemas, each `properties_schema` in a source module and
the generated schemas. Each schema declares
`"$schema": "https://json-schema.org/draft/2020-12/schema"` at its root.

See [ODR-0003](../../docs/decisions/v1.1/ODR-0003-OSIRIS-JSON-LEXICON.md#5-repository-and-sdk-migration)
for the repository and SDK migration.

## How to contribute

1. Check the [naming rules](naming/README.md) for a shared or
   category-specific definition, then [find existing uses](#find-a-property-in-the-source-modules).
   Read the relevant category README before choosing a mapping.
2. Edit the relevant source profile and include a realistic example
   using [approved test data](#approved-test-data-by-type).
   For a network resource, add the definition to `properties_schema`
   and show its use in `osiris_example_resource`.
3. Keep local guidance in the category README. Propose shared or
   category-specific rules in [`naming/`](naming/README.md#contribute-proposing-a-change).
   For a rename, show both mappings and how to handle existing data.
4. [Check your examples](naming/README.md#check-an-example) and include
   the results in your pull request.

We welcome questions and proposals in [GitHub Discussions](https://github.com/orgs/osirisjson/discussions).
See [CONTRIBUTING.md](../../CONTRIBUTING.md) for pull request guidance.

### Approved test data by type

Use these values in examples, test fixtures and documentation across
all OSIRIS JSON Lexicon v1.1 modules. These conventions apply only to
sample data. If no approved value fits a field, omit its example.

| Data type | Approved values |
|---|---|
| IPv4 (RFC 5737) | `192.0.2.0/24`, `198.51.100.0/24`, `203.0.113.0/24` |
| IPv6 (RFC 3849) | `2001:db8::/32`, for example `2001:db8::1` |
| MAC addresses ([RFC 9542, section 2.1.4](https://www.rfc-editor.org/rfc/rfc9542.html#section-2.1.4)) | Unicast `00:00:5E:00:53:00` through `00:00:5E:00:53:FF` or multicast `01:00:5E:90:10:00` through `01:00:5E:90:10:FF`. |
| Other synthetic MAC addresses | Locally administered unicast addresses starting with `02:` or obvious sequences such as `AA:BB:CC:DD:00:01` and `AA:BB:CC:DD:00:02`. Avoid vendor prefixes. |
| DNS names (RFC 2606) | `example.com`, `example.net`, `example.org` and their subdomains |
| Device names | Start with `LAB-`, `TEST-`, `FAKE-` or `STUB-`, such as `LAB-RTR01`. |
| Coordinates | Latitude `45.5433411`, longitude `10.2241237` |
| Sites and locations | `MXP`, `BRANCH-00`, `OFFICE-00`, `FACTORY-00` |
| Autonomous system numbers | `64496–64511` (RFC 5398), `64512–65534` or `4200000000–4294967294` (RFC 6996) |
| Serial numbers and asset tags | Start with `TST`, such as `TST0000001` or `TST-CHASSIS-01`. |
| Credentials | Use obvious placeholders such as `admin`, `test`, `password`, `secret` or `changeme`. Never include real credentials or realistic tokens. |
