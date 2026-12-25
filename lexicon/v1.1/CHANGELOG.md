# Changelog

This file records changes to the OSIRIS JSON Lexicon for v1.1.
Each Lexicon contract has its own version and release status.

We follow [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
We follow the [RFC 7994 line width guidance](https://datatracker.ietf.org/doc/html/rfc7994#section-4.3)
for prose, with exceptions for links, code examples and tables.

See the root [`CHANGELOG.md`](../../CHANGELOG.md) for the OSIRIS JSON
Specification release history.

---

## [Unreleased]

### Added

- [Lexicon guide](README.md) with a source file map, a property lookup
  example and [approved test data](README.md#approved-test-data-by-type)
  for all v1.1 modules.
- [48 draft network resource types](resources/network/README.md#osiris-json-network-type-index)
  across eight modules covering connectivity, devices, interfaces,
  logical networks, security, services, virtual networks and wireless
  networks. Each entry explains when to use the type, points to
  related types and includes an optional property profile and example.
- [Document validation registry](validate/validate.json) with 74
  `V-*` codes, validation stages, severities, rule definitions and
  diagnostic examples.
- [Lexicon authoring registry](validate/authoring.json) with 37 `T-*`
  codes for source checks.
- [Operational log record registry](validate/log-records.json) with
  16 `L-*` codes for JSON lines, record attributes and event rules.
  The [diagnostic guide](validate/README.md#operational-log-records)
  explains which code to report when checks overlap.
- CI checks for code identifiers, duplicate keys, required fields and
  severities across all three diagnostic registries.
- Draft [naming conventions](naming/README.md) for OSIRIS JSON v1.1
  using JSON Schema Draft 2020-12.
- Naming schemas for [resource](naming/resources.json),
  [connection](naming/connections.json) and [group](naming/groups.json)
  types.
- [Shared property definitions](naming/properties.json) covering key
  spelling, value types, measurement units and recursive checks for
  nested objects and arrays.
- [Network property definitions](naming/resources.properties.network.json)
  that reuse the shared conventions through JSON Schema references.
- Separate checks for documented and proposed conventions so reviewers
  can evaluate new properties, alternative spellings and value types.
- Contributor guidance for naming proposals, property coverage and
  offline validation using the OSIRIS JSON SDK.
- [Operational log vocabulary](log/log.json) for the draft
  [OSIRIS JSON Producer log contract](../../docs/guidelines/v1.1/OSIRIS-JSON-PRODUCER-LOG-CONTRACT.md)
  `1.1.0-draft.1`. It defines event families, attributes, value
  registries, severity rules, scope profiles and lifecycle metadata.
- Events for source access, normalization, identity, validation
  summaries and log write failures. Existing event identifiers remain
  available.
- Explicit contract version, run-level correlation, multiple providers
  per run, separate collection and emission counts, nullable unknown
  totals and distinct paths for files and document fields. Durations
  remain integer milliseconds.
- Closed event attribute sets and deterministic severity rules. Logs
  exclude raw session identifiers and arbitrary provider payloads.
- Optional document outcome summaries. These add no fields to the
  core schema. Document and target identifiers remain deferred.
  The proposal to require `run_id` in v1.1 snapshot metadata remains
  under review.

### Changed

- Moved the v1.1 sources to `lexicon/v1.1/` and reserved JSON files at
  the Lexicon root for [SDK-generated outputs](README.md#planned-osiris-json-sdk-outputs).
- Updated the draft network modules to reference
  `osiris.lexicon.schema.json` and the naming guide to use
  `osirisjson lexicon check` with a development build of the SDK.
