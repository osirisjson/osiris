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

See the root [`CHANGELOG.md`](../../../CHANGELOG.md) for the OSIRIS JSON
Specification release history and the [OSIRIS JSON Lexicon changelog](../../../lexicon/v1.1/CHANGELOG.md)
for changes to vocabularies and machine-readable contracts.

---

## [Unreleased]

### Added

- [OSIRIS JSON Producer log contract](OSIRIS-JSON-PRODUCER-LOG-CONTRACT.md)
  version `1.1.0-draft.1` in the v1.1 guidelines.
- Normative logging requirements for OSIRIS JSON Producers output
  streams, text and JSON formats, severity, lifecycle, sensitive data
  handling and persistence, with references to the canonical log
  vocabulary and the SDK-generated record schema.
- Run-level correlation using one UUIDv7 `run_id` per export execution,
  independent snapshot timestamps and descriptive scope. Target and
  document identifiers remain deferred to the v1.1 discussion notes.
- Optional `documents_written` and `documents_failed` operational
  summaries, required progress throttling and recommended progress
  cadence.
- [Operational log record diagnostics](../../../lexicon/v1.1/validate/log-records.json)
  for individual lines and records, including how to report unsupported
  contract versions separately from document validation.
- Instructions for generating and checking the log schema with
  `osirisjson lexicon generate`, plus record examples and requirements
  for runtime conformance tests.

These additions document an unreleased contract; they do not declare
OSIRIS JSON SDK implementation, OSIRIS JSON Producer adoption or a
stable OSIRIS JSON v1.1 Specification release.
