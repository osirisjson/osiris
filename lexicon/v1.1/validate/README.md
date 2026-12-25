# OSIRIS JSON diagnostic codes<!-- omit in toc -->

| Field | Value |
|---|---|
| Author | Tia Zanella ([@skhell](https://github.com/skhell)) |
| Revision | `1.1.0-draft.1` |
| Creation date | 25 December 2026 |
| Last revision date | 25 December 2026 |
| Status | Draft |
| OSIRIS JSON Target Specification | [OSIRIS JSON v1.1 working draft](../../../specification/v1.1/OSIRIS-JSON-v1.1.md) |
| OSIRIS JSON Target Core schema | [OSIRIS JSON v1.1 draft schema](../../../schema/v1.1/osiris.schema.json) |
| License | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) |

Use the prefix of a diagnostic code to find its definition.

| Prefix | Registry | What it checks | Example |
|---|---|---|---|
| `V-*` | [validate.json](validate.json) | An OSIRIS JSON document | `V-REF-001` means a connection source refers to a resource that is missing from the document. |
| `T-*` | [authoring.json](authoring.json) | A source file in the OSIRIS JSON Lexicon | `T-EXM-003` means a resource example fails its own property profile. |
| `L-*` | [log-records.json](log-records.json) | A line or record in a Producer's operational log | `L-EVT-003` means the record includes a registered attribute that the event does not allow. |

Only `V-*` findings concern the validity of an OSIRIS JSON document.
An OSIRIS JSON Producer can write a valid OSIRIS JSON document snapshot
and a malformed log record in the same run.

## Table of Contents<!-- omit in toc -->

- [Look up a diagnostic](#look-up-a-diagnostic)
- [Document validation](#document-validation)
- [Lexicon authoring](#lexicon-authoring)
- [Operational log records](#operational-log-records)
- [Contribute and maintain the validate registries](#contribute-and-maintain-the-validate-registries)

## Look up a diagnostic

Each registry uses the diagnostic identifier as a key in `codes`.
From this directory, look up a code with [jq](https://jqlang.org/).

```sh
jq '.codes["V-REF-001"]' validate.json
jq '.codes["T-NAM-002"]' authoring.json
jq '.codes["L-EVT-003"]' log-records.json
```

Read `title` and `description` to understand the finding. Use
`default_severity` to look up the recommended response in the same
file's `severity_levels`. The `tags` group related diagnostics.

## Document validation

[Chapter 9 of the working draft specification](../../../specification/v1.1/OSIRIS-JSON-v1.1.md#9-validation)
defines three validation levels. Each `V-*` entry has a `stage` that
identifies the level at which the SDK reports the finding.

| Stage | Level | What it checks |
|---|---|---|
| 1 | Structural | Required fields, value types and formats |
| 2 | Semantic | Unique identifiers, references and relationships |
| 3 | Domain | Type and property conventions for the relevant domain |

The `definitions` array preserves the wording and context of the working
draft. The registry records SDK-only diagnostics with `origin` set to
`sdk` and an empty `definitions` array. The top-level
`diagnostic_examples` show how findings appear in reports.

For deprecated identifiers, follow `replaced_by` when writing a new
report. The field `original_code` preserves an identifier used in the
draft when it was assigned to more than one rule. For example,
`V-PROV-005` records the lowercase provider name rule and directs new
reports to `V-PROV-003`.

## Lexicon authoring

Use the reported file path and JSON Pointer to locate the source of a
`T-*` diagnostic. An error fails the source check. A warning calls for
review and allows the check to pass. Authoring codes have no `stage`.

| Family | What it checks |
|---|---|
| `T-SRC-*` | JSON syntax, duplicate keys and required source files |
| `T-SCH-*` | Schema dialect, supported keywords and references |
| `T-META-*` | Metadata fields and consistency across modules |
| `T-MOD-*` | Module structure and directory placement |
| `T-CAT-*` | Entry identifiers, types, domains and related types |
| `T-NAM-*` | Property names, value types, units and proposals |
| `T-EXM-*` | Resource examples and property examples |
| `T-LOG-*` | [Operational log vocabulary](../log/log.json), references and example records |

For example, a profile may propose an array for `management_ip`.
The documented check reports `T-NAM-002` when the array satisfies only
the proposed rule. Follow the [naming guide](../naming/README.md#check-an-example)
to compare the documented and draft checks before changing the example.

## Operational log records

Use [log-records.json](log-records.json) to interpret findings on an
OSIRIS JSON Producer JSON Lines output. Use `T-LOG-*` when checking the
[log vocabulary](../log/log.json) itself. For example, a missing message
in an event definition is an authoring issue. An OSIRIS JSON Producer
that writes different text for that event triggers `L-EVT-004`.

| Family | What it checks |
|---|---|
| `L-LIN-*` | UTF-8 JSON syntax, blank lines, final newline and duplicate member names |
| `L-REC-*` | Object structure, contract version, required fields and attribute values |
| `L-EVT-*` | Event name, permitted and required attributes, message, severity, scope and constraints |

All 16 draft codes have severity `error` and no document validation
stage. This severity describes the finding. The record's own
`severity` describes what happened during the run.

Apply the [Producer log contract](../../../docs/guidelines/v1.1/OSIRIS-JSON-PRODUCER-LOG-CONTRACT.md#8-specification-alignment-and-diagnostics-boundary)
in the following order to avoid reporting the same problem twice.

1. Check the original line before decoding it into a record. Report a
   blank line as `L-LIN-002` and an incomplete JSON value as `L-LIN-001`.
   Use `L-LIN-003` for a complete final value without a newline. Check
   for duplicate names in each object before a decoder drops them.
2. Check the record and its version before applying version-specific
   rules. A missing `log_contract_version` gives `L-REC-003` and a
   malformed value gives `L-REC-005`. For an unsupported version,
   report only `L-REC-002` for the record. Its conformance to the
   declared version remains unknown.
3. Prefer a specific finding over `L-REC-005` for the same problem.
   For an unknown event name, report `L-EVT-001` and skip checks
   that need its definition. Use `L-REC-004` for an unknown key and
   `L-EVT-003` for a registered key the event does not allow.

A record check cannot establish whether a run completed. For example,
severity filtering can omit `run_started` from a log.

## Contribute and maintain the validate registries

The `origin` field identifies the authority for the assignment. In
[authoring.json](authoring.json) and [log-records.json](log-records.json),
`specification` means the OSIRIS JSON Lexicon defines the code.
The log record codes originate here and have no `sdk_baseline`.
The [Lexicon decision](../../../docs/decisions/v1.1/ODR-0003-OSIRIS-JSON-LEXICON.md#5-repository-and-sdk-migration)
explains why the three code families remain separate.

1. Choose the registry by what the rule checks. Preserve existing
   identifiers and give each new rule a unique identifier.
2. Set the default severity, title, description and tags. For a document
   rule, record its stage and the relevant specification definitions.
3. When updating an SDK baseline, compare identifiers, severities and
   meanings with the corresponding SDK file. Record its repository,
   version, path and SHA-256 digest in `metadata.sdk_baseline`. Compute
   the digest from the original SDK file before converting its array of
   entries to the Lexicon's keyed object.
4. Use [approved test data](../README.md#approved-test-data-by-type)
   for new examples. Check that the identifier resolves in the correct
   registry and that the reported severity matches the entry.

The repository checks the three registries independently of the SDK
source checker. A registry change takes effect in the SDK when it
imports that revision. The SDK version pinned in CI may recognize
fewer codes than the Lexicon defines.
