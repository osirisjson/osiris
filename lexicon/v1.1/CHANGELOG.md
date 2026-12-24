# Changelog

We record notable changes to the OSIRIS JSON Lexicon for OSIRIS JSON
v1.1 here, including taxonomies, vocabularies, registry schemas,
generated artifacts and the operational log contract.

The format follows:

- [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)

We follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html)
and version each Lexicon contract independently of the specification.

To maintain a consistent line width across `CHANGELOG.md` and all
documents (excluding links, code examples, and tables), we adhere to:

- [RFC 7994](https://datatracker.ietf.org/doc/html/rfc7994#section-4.3)

See the root [`CHANGELOG.md`](../../CHANGELOG.md) for the OSIRIS JSON
Specification release history.

---

## [Unreleased]

### Added

- Draft [naming conventions](naming/README.md) for OSIRIS JSON v1.1
  using JSON Schema Draft 2020-12.
- Naming schemas for [resource](naming/resources.json),
  [connection](naming/connections.json) and [group](naming/groups.json)
  types.
- [Shared property definitions](naming/properties.json) covering key
  spelling, value types, measurement units and recursive checks for
  nested objects and arrays.
- [Specific Network property definitions](naming/resources.properties.network.json)
  that reuse the shared conventions through JSON Schema references.
- Separate checks for documented and proposed conventions so reviewers
  can evaluate new properties, alternative spellings and value types.
- Contributor guidance for naming proposals, property coverage and
  offline validation using the OSIRIS JSON SDK.
- Draft operational log vocabulary for contract `1.1.0-draft.1` in
  [`log/log.json`](log/log.json).
- Log: canonical event families, attribute definitions, value
  registries, ordered conditional severity, scope profiles and lifecycle
  metadata.
- Log: generic source, normalization, identity, validation-summary
  and log-write failure events; existing event identifiers retained.
- Log: explicit draft version and run-level correlation, plural
  provider scope, collection versus emission counts, nullable unknown
  totals and distinct filesystem and document field paths. Durations
  retain their existing names with integer millisecond JSON units.
- Log: closed event attribute sets and deterministic severity
  predicates; raw session identifiers and arbitrary vendor payloads are
  prohibited.
- Log: deferred target/document identifiers and their metadata
  bindings to OSIRIS JSON Specification v1.1 proposals. Scope describes
  coverage, not unique document identity.
- Document outcome totals are optional operational summaries. They add
  no fields to the OSIRIS JSON core schema. The proposal to require
  `run_id` in v1.1 snapshot metadata remains under review.

The operational log contract remains unreleased. The OSIRIS JSON SDK
will generate `osiris.log.schema.json` at the OSIRIS JSON Lexicon root
(`lexicon/v1.1/`). SDK implementation, runtime conformance testing and
adoption by OSIRIS JSON Producers remain pending.
