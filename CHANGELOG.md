# Changelog

All notable changes to the OSIRIS JSON project repository are
documented in this file. It summarizes each release of the OSIRIS JSON
Specification and points to the component changelogs for details.

The format follows:

- [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)

Specification and contract versioning follows:

- [Semantic Versioning](https://semver.org/spec/v2.0.0.html)

To maintain a consistent line width across `CHANGELOG.md` and all
documents (excluding links, code examples, and tables), we adhere to:

- [RFC 7994](https://datatracker.ietf.org/doc/html/rfc7994#section-4.3)

## Component changelogs

| Component | Version | Changelog |
|---|---|---|
| OSIRIS JSON Specification | v1.0 | [`specification/v1.0/CHANGELOG.md`](specification/v1.0/CHANGELOG.md) |
| OSIRIS JSON Specification | v1.1 (draft) | [`specification/v1.1/CHANGELOG.md`](specification/v1.1/CHANGELOG.md) |
| OSIRIS JSON Guidelines | v1.0 | [`docs/guidelines/v1.0/CHANGELOG.md`](docs/guidelines/v1.0/CHANGELOG.md) |
| OSIRIS JSON Guidelines | v1.1 (draft) | [`docs/guidelines/v1.1/CHANGELOG.md`](docs/guidelines/v1.1/CHANGELOG.md) |
| The OSIRIS JSON Lexicon | v1.1 (draft) | [`lexicon/v1.1/CHANGELOG.md`](lexicon/v1.1/CHANGELOG.md) |

Each component records its own changes, this file lists only the
project-level summary of each release.

---

## [Unreleased]

Development of OSIRIS JSON Specification v1.1 with its core schema and
The OSIRIS JSON Lexicon.

### Added

- OSIRIS JSON Specification v1.1 working draft, based on OSIRIS JSON
  Specification v1.0.0
- OSIRIS JSON v1.1 draft core schema, based on the v1.0 core schema
- [OSIRIS JSON Decision Records](docs/decisions/v1.1/README.md) for v1.1
  resource type reconciliation (ODR-0001), the operational log
  contract (ODR-0002) and the adoption of The OSIRIS JSON Lexicon
  (ODR-0003)
- OSIRIS JSON Producer log contract `1.1.0-draft.1` and its
  machine-readable operational log vocabulary
- OSIRIS JSON Lexicon v1.1 naming conventions for resource, connection
  and group types, shared properties and family-specific properties.

### Changed

- Standardized the project name from “OSIRIS” to “OSIRIS JSON” in the
  v1.1 documentation, including the Decision Records and guidelines.
- README with a specification overview and a Cisco ACI example
- Maintainers page and contribution channels, with questions and
  feedback routed to GitHub Discussions

### Fixed

- osirisjson.org URI references in the v1.0 guidelines

## [1.0.0] - 2026-02-01

### Added

- OSIRIS JSON Specification v1.0.0 stable release, with the v1.0 core
  schema and examples. See the [specification changelog](specification/v1.0/CHANGELOG.md)
  for the draft history.
