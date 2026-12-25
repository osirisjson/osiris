# OSIRIS JSON Specification

[![GitHub License](https://img.shields.io/github/license/osirisjson/osiris?style=flat-square&color=142C49&labelColor=23355F)](LICENSE)
[![Listed on JSON Schema Landscape](https://img.shields.io/badge/JSON%20Schema%20Landscape-Listed-142C49?style=flat-square&labelColor=23355F)](https://landscape.json-schema.org/)

OSIRIS *Open Specification for Infrastructure Resource Interchange Schema*
is an open, vendor-neutral format for describing infrastructure at a
point in time. An OSIRIS JSON portable snapshot document lists resources,
the connections between them and the groups they belong to. You can use
it offline to build accurate infrastructure documentation, generate a
topology diagram or build an inventory without additional access to the
original systems.

We are developing **OSIRIS JSON v1.1** in this repository. The
specification, core schema and Lexicon are working drafts and may
change before release.

- [Read the OSIRIS JSON Cisco APIC snapshot](#an-osiris-json-document-at-a-glance)
- [Read the OSIRIS JSON v1.1 Specification](specification/v1.1/OSIRIS-JSON-v1.1.md)
- [Explore the OSIRIS JSON v1.1 Lexicon](lexicon/v1.1/README.md)
- [Make your first contribution](CONTRIBUTING.md)
- [Ask a question](https://github.com/orgs/osirisjson/discussions)

## An OSIRIS JSON document at a glance

This v1.1 example shows a Cisco Application Policy Infrastructure
Controller (APIC), two leaf switches and a spine switch in one pod.
We adapted a snapshot collected in the [Cisco DevNet ACI sandbox](https://developer.cisco.com/sandbox/detail/aci-simulator-always-on)
with the [OSIRIS JSON Producer for Cisco APIC](https://github.com/osirisjson/osiris-producers)
v0.4.0. We kept the four resource IDs, connections and group, and
used sample names, addresses and a test serial number.

Find `LAB-LEAF-01` in `resources`. Its ID ends in `node-101`. Look
for that ID as the `source` of a connection and follow the `target`
back to `resources`. It identifies `LAB-SPINE-01`. The `provider`
object identifies the source system, and the `osiris.cisco` extension
preserves Cisco-specific details.

```json
{
  "version": "1.1.0",
  "metadata": {
    "timestamp": "2026-11-24T12:16:57Z",
    "generator": {
      "name": "osirisjson-producer-cisco-apic",
      "version": "0.4.0",
      "url": "https://docs.osirisjson.org/osiris-producers/network/cisco"
    },
    "scope": {
      "name": "lab-apic.example.com",
      "description": "Sample topology from a Cisco ACI fabric.",
      "purpose": "documentation",
      "providers": ["cisco.apic"]
    }
  },
  "topology": {
    "resources": [
      {
        "id": "cisco.apic::topology/pod-1/node-1",
        "type": "network.controller",
        "name": "LAB-APIC-01",
        "provider": {
          "name": "cisco.apic",
          "native_id": "topology/pod-1/node-1",
          "type": "fabricNode",
          "version": "6.1(4h)"
        },
        "status": "active",
        "properties": {
          "controller_type": "sdn",
          "manufacturer": "Cisco",
          "serial_number": "TST-APIC-01"
        },
        "extensions": {
          "osiris.cisco": {
            "address": "192.0.2.1",
            "fabric_domain": "ACI Fabric1",
            "inb_mgmt_addr": "192.0.2.11",
            "node_id": "1",
            "oob_mgmt_addr": "192.0.2.14",
            "pod": "1",
            "role": "controller",
            "system_state": "in-service",
            "uptime": "01:02:20:19.000"
          }
        }
      },
      {
        "id": "cisco.apic::topology/pod-1/node-101",
        "type": "network.switch",
        "name": "LAB-LEAF-01",
        "provider": {
          "name": "cisco.apic",
          "native_id": "topology/pod-1/node-101",
          "type": "fabricNode",
          "version": "simsw-6.1(4h)"
        },
        "status": "active",
        "properties": {
          "manufacturer": "Cisco",
          "model": "N9K-C9396PX",
          "role": "leaf"
        },
        "extensions": {
          "osiris.cisco": {
            "fabric_id": 1
          }
        }
      },
      {
        "id": "cisco.apic::topology/pod-1/node-102",
        "type": "network.switch",
        "name": "LAB-LEAF-02",
        "provider": {
          "name": "cisco.apic",
          "native_id": "topology/pod-1/node-102",
          "type": "fabricNode",
          "version": "simsw-6.1(4h)"
        },
        "status": "active",
        "properties": {
          "manufacturer": "Cisco",
          "model": "N9K-C9396PX",
          "role": "leaf"
        }
      },
      {
        "id": "cisco.apic::topology/pod-1/node-201",
        "type": "network.switch",
        "name": "LAB-SPINE-01",
        "provider": {
          "name": "cisco.apic",
          "native_id": "topology/pod-1/node-201",
          "type": "fabricNode",
          "version": "simsw-6.1(4h)"
        },
        "status": "active",
        "properties": {
          "manufacturer": "Cisco",
          "model": "N9K-C9508",
          "role": "spine"
        }
      }
    ],
    "connections": [
      {
        "id": "conn-physical.ethernet-node-1-to-node-101-17900110216ffe24",
        "type": "physical.ethernet",
        "source": "cisco.apic::topology/pod-1/node-1",
        "target": "cisco.apic::topology/pod-1/node-101",
        "direction": "bidirectional",
        "properties": {
          "discovered_by": "fabricLink,lldp",
          "link_state": "ok",
          "source_port": "eth1/2",
          "target_port": "eth1/41"
        }
      },
      {
        "id": "conn-physical.ethernet-node-101-to-node-201-8884842b6db9def5",
        "type": "physical.ethernet",
        "source": "cisco.apic::topology/pod-1/node-101",
        "target": "cisco.apic::topology/pod-1/node-201",
        "direction": "bidirectional",
        "properties": {
          "discovered_by": "fabricLink,lldp",
          "link_state": "ok",
          "source_port": "eth1/49",
          "target_port": "eth5/1"
        }
      },
      {
        "id": "conn-physical.ethernet-node-102-to-node-201-a3fdf9460be4531a",
        "type": "physical.ethernet",
        "source": "cisco.apic::topology/pod-1/node-102",
        "target": "cisco.apic::topology/pod-1/node-201",
        "direction": "bidirectional",
        "properties": {
          "discovered_by": "fabricLink,lldp",
          "link_state": "ok",
          "source_port": "eth1/49",
          "target_port": "eth5/2"
        }
      }
    ],
    "groups": [
      {
        "id": "group-physical.pod-pod-1-24727155ff28b9b8",
        "type": "physical.pod",
        "name": "pod-1",
        "members": [
          "cisco.apic::topology/pod-1/node-1",
          "cisco.apic::topology/pod-1/node-101",
          "cisco.apic::topology/pod-1/node-102",
          "cisco.apic::topology/pod-1/node-201"
        ],
        "properties": {
          "pod_id": "1",
          "pod_type": "physical"
        }
      }
    ]
  }
}
```

[Check this snapshot against the OSIRIS JSON v1.1 core schema](CONTRIBUTING.md#wording-and-examples).

## Specification and developer references

| I want to | Start here |
|---|---|
| Understand the format | [OSIRIS JSON Core concepts](specification/v1.1/OSIRIS-JSON-v1.1.md#2-core-concepts) and [terminology](specification/v1.1/OSIRIS-JSON-v1.1.md#15-terminology) |
| Check a snapshot | [OSIRIS JSON Core schema](schema/v1.1/osiris.schema.json) and [validation rules](specification/v1.1/OSIRIS-JSON-v1.1.md#9-validation) |
| Describe relationships | [OSIRIS JSON Connection types](specification/v1.1/OSIRIS-JSON-v1.1.md#52-connection-types) and [group types](specification/v1.1/OSIRIS-JSON-v1.1.md#62-group-types) |
| Choose a network resource type | [OSIRIS JSON Network type index](lexicon/v1.1/resources/network/README.md#osiris-json-network-type-index) |
| Understand a design decision | [OSIRIS JSON Decision records](docs/decisions/v1.1/README.md) |
| Propose a type or property | [OSIRIS JSON Naming conventions](lexicon/v1.1/naming/README.md) and [how to contribute a definition](CONTRIBUTING.md#types-and-properties) |
| Understand a diagnostic | [OSIRIS JSON Document validation and Lexicon authoring codes](lexicon/v1.1/validate/README.md) |

The **OSIRIS JSON Lexicon** describes types and properties. A type or
property generated by an [OSIRIS JSON Producer](https://github.com/osirisjson/osiris-producers)
can be valid even if the Lexicon does not list it.

## Build on OSIRIS JSON

An [OSIRIS JSON Producer](https://github.com/osirisjson/osiris-producers)
writes an OSIRIS JSON snapshot document. An [OSIRIS JSON Consumer](https://github.com/osirisjson/osiris-consumers)
reads it to generate an inventory, draw a diagram or document
infrastructure offline. You can also use an OSIRIS JSON snapshot
document as input to an AI assistant without giving it credentials for
the live infrastructure systems.

| Project | What you can work on |
|---|---|
| [OSIRIS JSON SDK](https://github.com/osirisjson/osiris-sdk) | Validate OSIRIS JSON snapshots documents with the Go package or the `osirisjson` command. |
| [OSIRIS JSON Producers](https://github.com/osirisjson/osiris-producers) | Export data from a device or a provider. |
| [OSIRIS JSON Consumers](https://github.com/osirisjson/osiris-consumers) | Turn OSIRIS JSON snapshots documents into documentation and diagrams. |

The [Lexicon guide](lexicon/v1.1/README.md#source-files-and-generated-schemas)
explains which source files to edit and which indexes and schemas
the SDK generates.

## Contributing and governance

If a term was unclear or an example left you with a question, please
[tell us where you got stuck](https://github.com/orgs/osirisjson/discussions).
That feedback helps us improve the specification for the next reader.

To add a type or property, check the [OSIRIS JSON naming conventions](lexicon/v1.1/naming/README.md)
and [search the source modules](lexicon/v1.1/README.md#find-a-property-in-the-source-modules).
The APIC example uses the [shared definition](lexicon/v1.1/naming/properties.json)
of `serial_number` and the [network definition](lexicon/v1.1/naming/resources.properties.network.json)
of `controller_type`. Edit the profile and its example together.

Our [contribution guide](CONTRIBUTING.md) walks you through a first
change. You can also [report a specific problem](https://github.com/osirisjson/osiris/issues),
[meet the maintainer](MAINTAINERS.md) or read our [Code of Conduct](CODE_OF_CONDUCT.md).

We publish the OSIRIS JSON Specification under [CC BY 4.0](LICENSE).
