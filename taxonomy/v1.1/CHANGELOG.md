# Changelog

All notable changes to the OSIRIS JSON v1.1 taxonomies, registry schemas
and generated artifacts are documented in this file, including the
operational logging contract.

The format follows:

- [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)

Versioned taxonomy contracts follow:

- [Semantic Versioning](https://semver.org/spec/v2.0.0.html)

To maintain a consistent line width across `CHANGELOG.md` and all
documents (excluding links, code examples, and tables), we adhere to:

- [RFC 7994](https://datatracker.ietf.org/doc/html/rfc7994#section-4.3)

See the root [`CHANGELOG.md`](../../CHANGELOG.md) for OSIRIS
Specification release history. Each entry identifies the affected
taxonomy or contract; its version is distinct from the specification
versions.

---

## [Unreleased]

### Added

- Log: draft `1.1.0-draft.1` machine-readable contract in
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
  bindings to OSIRIS Specification v1.1 proposals. Scope describes
  coverage, not unique document identity.
- Log: document outcome totals are optional operational summaries;
  they introduce no new fields into the OSIRIS core Schema rather then
  proposing to set `run_id` as a required metadata field into OSIRIS
  core Schema v1.1.

The logging contract remains unreleased. Generation of
`log/osiris.log.schema.json` is planned through OSIRIS JSON SDK; these
entries do not claim a delivered generator, runtime implementation or
authorize still an OSIRIS JSON Producer adoption.
