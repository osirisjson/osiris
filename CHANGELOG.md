# Changelog

All notable changes to the OSIRIS JSON project repository are
documented in this file. It summarizes each release of the OSIRIS JSON
Specification and points to the component changelogs for details.

We follow [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and use [Semantic Versioning](https://semver.org/spec/v2.0.0.html)
for the specification and its contracts. We follow the
[RFC 7994 line width guidance](https://datatracker.ietf.org/doc/html/rfc7994#section-4.3)
for prose, with exceptions for links, code examples and tables.

## Component changelogs

| Component | Version | Changelog |
|---|---|---|
| OSIRIS JSON Specification | v1.0 | [`specification/v1.0/CHANGELOG.md`](specification/v1.0/CHANGELOG.md) |
| OSIRIS JSON Specification | v1.1 (draft) | [`specification/v1.1/CHANGELOG.md`](specification/v1.1/CHANGELOG.md) |
| OSIRIS JSON Guidelines | v1.0 | [`docs/guidelines/v1.0/CHANGELOG.md`](docs/guidelines/v1.0/CHANGELOG.md) |
| OSIRIS JSON Guidelines | v1.1 (draft) | [`docs/guidelines/v1.1/CHANGELOG.md`](docs/guidelines/v1.1/CHANGELOG.md) |
| The OSIRIS JSON Lexicon | v1.1 (draft) | [`lexicon/v1.1/CHANGELOG.md`](lexicon/v1.1/CHANGELOG.md) |

The component changelogs record the details behind each release.

---

## [Unreleased]

The [OSIRIS JSON Specification v1.1](specification/v1.1/OSIRIS-JSON-v1.1.md),
its core schema and the [OSIRIS JSON Lexicon](lexicon/v1.1/README.md)
are in development.

### Added

- [OSIRIS JSON Specification v1.1 working draft](specification/v1.1/OSIRIS-JSON-v1.1.md)
  and [draft core schema](schema/v1.1/osiris.schema.json), based on v1.0.
- [OSIRIS JSON Decision Records](docs/decisions/v1.1/README.md) for
  resource type reconciliation (ODR-0001), the operational log
  contract (ODR-0002) and the Lexicon (ODR-0003).
- [OSIRIS JSON Producer log contract](docs/guidelines/v1.1/OSIRIS-JSON-PRODUCER-LOG-CONTRACT.md)
  `1.1.0-draft.1` and its [OSIRIS JSON operational log vocabulary](lexicon/v1.1/log/log.json).
- [OSIRIS JSON Lexicon naming conventions](lexicon/v1.1/naming/README.md)
  for resource, connection and group types, shared properties and
  category-specific properties.
- [48 draft OSIRIS JSON network resource types](lexicon/v1.1/resources/network/README.md)
  with selection guidance, optional property profiles and examples.
- [OSIRIS JSON Diagnostic registries](lexicon/v1.1/validate/README.md)
  for document validation (`V-*`), Lexicon authoring (`T-*`) and
  operational log records (`L-*`). The [log record registry](lexicon/v1.1/validate/log-records.json)
  defines 16 codes. Repository CI checks all three registries.
- [Issue forms](.github/ISSUE_TEMPLATE/), a [pull request template](.github/PULL_REQUEST_TEMPLATE.md)
  and [automated SDK checks](.github/workflows/schema-lexicon.yml)
  for the draft core schema and OSIRIS JSON Lexicon sources.

### Changed

- Standardized the project name from “OSIRIS” to “OSIRIS JSON” in the
  v1.1 documentation, including the Decision Records and guidelines.
- Moved the v1.1 vocabulary sources from `taxonomy/v1.1/` to
  `lexicon/v1.1/` under [ODR-0003](docs/decisions/v1.1/ODR-0003-OSIRIS-JSON-LEXICON.md).
- Updated the [repository overview](README.md) with an OSIRIS JSON
  document snapshot walkthrough of a Cisco ACI example.
- Updated the [maintainer contacts](MAINTAINERS.md) and
  [contribution guide](CONTRIBUTING.md). Questions and early feedback
  go to GitHub Discussions.

### Fixed

- osirisjson.org URI references in the v1.0 guidelines

## [1.0.0] - 2026-02-01

### Added

- OSIRIS JSON Specification v1.0.0 stable release, with the v1.0 core
  schema and examples. See the [specification changelog](specification/v1.0/CHANGELOG.md)
  for the draft history.
