# ODR-0002 Operational Log Contract<!-- omit in toc -->

| Field | Value |
|---|---|
| Authors | Tia Zanella [@skhell](https://github.com/skhell) |
| Revision | `1.0.0-DRAFT` |
| Creation date | 12 December 2026 |
| Last revision date | 22 December 2026 |
| Status | Draft |
| Record ID | `ODR-0002` |
| OSIRIS Target Specification | [OSIRIS Specification v1.1 working draft](../../../specification/v1.1/OSIRIS-JSON-v1.1.md) |
| OSIRIS Target Core schema | [OSIRIS v1.1 schema draft](../../../schema/v1.1/osiris.schema.json) |
| OSIRIS Specification baseline | [OSIRIS Specification v1.0](../../../specification/v1.0/OSIRIS-JSON-v1.0.md#1118-logging-and-telemetry) |
| OSIRIS Core schema | [OSIRIS v1.0 schema](../../../schema/v1.0/osiris.schema.json) |
| License | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) |

The log contract remains a draft; this decision does not declare a
release or completed OSIRIS JSON SDK implementation.
See the [decision-record process](README.md).

## Table of Contents<!-- omit in toc -->

- [1. Problem and evidence](#1-problem-and-evidence)
- [2. Proposed decision and rationale](#2-proposed-decision-and-rationale)
- [3. Implementation plan](#3-implementation-plan)
- [4. Compatibility and deferred work](#4-compatibility-and-deferred-work)
- [5. Notes](#5-notes)

## 1. Problem and evidence

OSIRIS Specification v1.0 defines log expectations, but OSIRIS JSON
Producers need a shared operational vocabulary and enforceable record
structure that make life easy for developers without need to parse every
time the specification to find or understand the taxonomy. Maintaining
a separate event definitions in prose, schemas and SDK code would allow
them to diverge. The contract also needs to distinguish an export
execution from the individual OSIRIS document snapshots produced during
job runs.

## 2. Proposed decision and rationale

- Keep the language-neutral artifacts in the OSIRIS specification
  repository under [`taxonomy/v1.1/`](../../../taxonomy/v1.1/README.md#source-files-and-generated-schemas).
  This gives implementations a canonical contract without duplicate
  OSIRIS JSON Producer copies.
- We use [`log/log.json`](../../../taxonomy/v1.1/log/log.json) as the
  maintained vocabulary source. The OSIRIS JSON SDK will generate
  `taxonomy/v1.1/osiris.log.schema.json` from it. We make vocabulary
  changes in the source file. The OSIRIS JSON Producer
  [Contract guideline](../../guidelines/v1.1/OSIRIS-PRODUCER-LOG-CONTRACT.md)
  owns normative behavior and OSIRIS JSON SDK/CLI requirements.
- Introduce log as `1.1.0-draft.1`, aligned with work in progress
  OSIRIS Specification v1.1 development. This is the initial log
  contract, without an implied earlier v1.0 release. Later log
  versions evolve independently; `log_contract_version`, OSIRIS JSON
  document snapshot `version` and software versions remain separate
  identities.
- Standardize execution correlation through one UUIDv7 `run_id`, is
  allocated as run identification once at OSIRIS JSON Producer run
  execution start and reused across its logs and snapshots. Its embedded
  timestamp records allocation time. Snapshot `metadata.timestamp`
  records each snapshot's own generation time, including when a single
  OSIRIS JSON Producer run job spans many targets over minutes or hours
  of execution. Neither `run_id` alone nor `run_id` with scope
  guarantees document uniqueness. Scope describes coverage.
- Keep `documents_written` and `documents_failed` as optional
  operational summaries. Require bounded progress output; recommend the
  10-percent/30-second cadence as OSIRIS JSON SDK guidance. These
  choices do not add fields to generated OSIRIS JSON document snapshots.

## 3. Implementation plan

1. Maintain the draft taxonomy, derived schema, examples and
   [taxonomy changelog](../../../taxonomy/v1.1/CHANGELOG.md)
   together. Develop the OSIRIS JSON SDK implementation for read the
   taxonomy and autogenerate `osiris.log.schema.json`; Validate complete
   record examples and rejection cases alongside the tests.
2. During OSIRIS v1.1 Specification editing, reference the canonical
   log artifacts from the log guidance and preserve the
   distinction between operational records and infrastructure-document
   validation. This record does not itself amend the OSIRIS
   Specification or OSIRIS core Schema.
3. Implement the contract in the OSIRIS JSON SDK repository, then
   upgrade OSIRIS JSON Producers and enforce the documented runtime
   conformance requirements.

## 4. Compatibility and deferred work

The log schema `osiris.log.schema.json` validates operational records
independently of the OSIRIS core schema `osiris.schema.json`. This
decision imposes no new required fields on current OSIRIS JSON document
snapshots that follow OSIRIS v1.0 Specification and changes no existing
CLI behavior. OSIRIS JSON Producers claiming the log contract follow
its run-correlation requirements.
Validation diagnostics remain owned by the OSIRIS JSON SDK; the log
contract does not redefine `V-*` codes.

## 5. Notes 
`target_id`, `document_id` fields and their metadata bindings will be
explored during authoring of OSIRIS Specification v1.1 and OSIRIS JSON
Producers tests.
Additional components will be explored such as tamper-evident auditor
evidence, including detached signatures, OpenPGP/GPG and other portable
approaches. A UUID does not represent an integrity proof. No signing
format, cryptographic dependency or method is selected by this decision;
portable, vendor-neutral OSIRIS document snapshots remain the objective
and main goal of the project and direction.
