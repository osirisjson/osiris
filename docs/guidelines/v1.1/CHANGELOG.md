# Changelog

All notable changes to the OSIRIS JSON v1.1 guidelines are documented
in this file.

The format follows:

- [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)

Log contract versioning follows:

- [Semantic Versioning](https://semver.org/spec/v2.0.0.html)

To maintain a consistent line width across `CHANGELOG.md` and all
documents (excluding links, code examples, and tables), we adhere to:

- [RFC 7994](https://datatracker.ietf.org/doc/html/rfc7994#section-4.3)

See the root [`CHANGELOG.md`](../../../CHANGELOG.md) for OSIRIS
Specification release history and the [taxonomy changelog](../../../taxonomy/v1.1/CHANGELOG.md)
for taxonomy and machine-readable contract changes.

---

## [Unreleased]

### Added

- [OSIRIS-PRODUCER-LOG-CONTRACT](OSIRIS-PRODUCER-LOG-CONTRACT.md), draft
  `1.1.0-DRAFT.1`, as v1.1 guidelines.
- Normative logging requirements for OSIRIS JSON Producers output
  streams, text and JSON formats, severity, lifecycle, sensitive data
  handling and persistence, with references to the canonical taxonomy
  and generated record schema.
- Run-level correlation using one UUIDv7 `run_id` per export execution,
  independent snapshot timestamps and descriptive scope. Target and
  document identifiers remain deferred to the v1.1 discussion notes.
- Optional `documents_written` and `documents_failed` operational
  summaries, required progress throttling and recommended progress
  cadence.
- Separation of operational logging from OSIRIS SDK validation
  diagnostics, with record examples and future runtime conformance test
  requirements.

These additions document an unreleased contract; they do not declare
OSIRIS JSON SDK implementation, OSIRIS JSON Producer adoption or a
stable OSIRIS v1.1 Specification release.
