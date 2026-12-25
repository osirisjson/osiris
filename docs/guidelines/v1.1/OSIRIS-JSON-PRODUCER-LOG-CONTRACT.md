# OSIRIS JSON Architecture Producer Log Contract<!-- omit in toc -->
| Field     | Value |
| --------- | ----- |
| Authors   | Tia Zanella [skhell](https://github.com/skhell) |
| Revision  | `1.1.0-DRAFT.1` |
| Creation date      | 12 December 2026 |
| Last revision date | 25 December 2026 |
| Status    | Draft |
| Document ID | OSIRIS-ADG-PR-LOG-1.1 |
| Document URI | [OSIRIS-ADG-PR-LOG-1.1](https://github.com/osirisjson/osiris/tree/feature/osiris-1-1-spec-and-taxonomy/docs/guidelines/v1.1/OSIRIS-JSON-PRODUCER-LOG-CONTRACT.md) |
| Document Name | OSIRIS JSON Architecture Producer Log Contract |
| OSIRIS JSON Target Specification | [OSIRIS JSON Specification v1.1 working draft](../../../specification/v1.1/OSIRIS-JSON-v1.1.md) |
| OSIRIS JSON Target Core schema | [OSIRIS JSON v1.1 schema draft](../../../schema/v1.1/osiris.schema.json) |
| OSIRIS JSON Specification baseline | [OSIRIS JSON Specification v1.0](../../../specification/v1.0/OSIRIS-JSON-v1.0.md#1118-logging-and-telemetry) |
| OSIRIS JSON Core schema | [OSIRIS JSON v1.0 schema](../../../schema/v1.0/osiris.schema.json) |
| Document License | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) |
| Repository | [github.com/osirisjson/osiris](https://github.com/osirisjson/osiris) |

## Table of Contents<!-- omit in toc -->

- [1 Introduction and authority](#1-introduction-and-authority)
  - [1.1 Scope and status](#11-scope-and-status)
  - [1.2 Artifact ownership](#12-artifact-ownership)
  - [1.3 References and baseline review](#13-references-and-baseline-review)
- [2 Output channels and record formats](#2-output-channels-and-record-formats)
  - [2.1 Stream boundary](#21-stream-boundary)
  - [2.2 Configuration and severity filtering](#22-configuration-and-severity-filtering)
  - [2.3 JSON envelope and text rendering](#23-json-envelope-and-text-rendering)
- [3 Execution identity and scope](#3-execution-identity-and-scope)
  - [3.1 Run identity](#31-run-identity)
  - [3.2 Targets and documents](#32-targets-and-documents)
  - [3.3 Scope and provenance](#33-scope-and-provenance)
- [4 Lifecycle and accounting](#4-lifecycle-and-accounting)
  - [4.1 Run and target sequence](#41-run-and-target-sequence)
  - [4.2 Concurrent work and interruption](#42-concurrent-work-and-interruption)
  - [4.3 Counters and outcomes](#43-counters-and-outcomes)
  - [4.4 Exit status](#44-exit-status)
- [5 Severity, progress and extensibility](#5-severity-progress-and-extensibility)
  - [5.1 Severity selection](#51-severity-selection)
  - [5.2 Progress and duration behavior](#52-progress-and-duration-behavior)
  - [5.3 Registry evolution and contribution](#53-registry-evolution-and-contribution)
- [6 Persistent log](#6-persistent-log)
  - [6.1 Retained companion contract](#61-retained-companion-contract)
  - [6.2 No-document and failure cases](#62-no-document-and-failure-cases)
  - [6.3 Persistence trade-offs](#63-persistence-trade-offs)
- [7 Security and data minimization](#7-security-and-data-minimization)
  - [7.1 Central sanitization boundary](#71-central-sanitization-boundary)
  - [7.2 Persistence protection](#72-persistence-protection)
- [8 Specification alignment and diagnostics boundary](#8-specification-alignment-and-diagnostics-boundary)
- [9 Versioning and compatibility](#9-versioning-and-compatibility)
- [10 OSIRIS JSON SDK implementation requirements](#10-osiris-json-sdk-implementation-requirements)
- [11 Conformance and reproducibility](#11-conformance-and-reproducibility)
  - [11.1 Mandatory test requirements](#111-mandatory-test-requirements)
  - [11.2 Illustrative complete records examples](#112-illustrative-complete-records-examples)

# 1 Introduction and authority

## 1.1 Scope and status

This draft defines the operational log contract for first-party
OSIRIS JSON Producers. Its vocabulary and record schema are
language-neutral.
It applies to live discovery, static ingestion and mixed sources across
infrastructure domains. It defines the conformance target for the
OSIRIS JSON SDK; it **does not** claim that the current binaries
already implement that target.

The key words **MUST**, **MUST NOT**, **SHOULD**, **SHOULD NOT** and
**MAY** are interpreted as described in RFC 2119. Requirements outside
explicitly informative sections are normative for this draft. Draft
status identifies an unreleased contract. Runtime conformance requires
implementation and verification of these requirements.

The canonical OSIRIS JSON Specification remains authoritative for the
infrastructure interchange format. This contract does not add mandatory
fields to OSIRIS JSON Specification or redefine its diagnostics.
The first-party prohibition on raw payload log is intentionally
stricter than the optional sanitized-debug exception in OSIRIS JSON
Specification v1.0 section 11.1.8.3.

## 1.2 Artifact ownership

| Artifact | Authoritative responsibility |
|---|---|
| This document | Behavior, semantics, security, lifecycle, compatibility and conformance obligations |
| [Operational log vocabulary](../../../lexicon/v1.1/log/log.json) | Events, families, messages, attribute types and locations, value registries, severity rules and lifecycle metadata |
| [Log record diagnostics](../../../lexicon/v1.1/validate/log-records.json) | Stable identifiers and default severities for findings on individual lines and operational log records |
| `lexicon/v1.1/osiris.log.schema.json` | SDK-generated schema for one operational record of the declared contract version |
| OSIRIS JSON SDK | Will allow OSIRIS JSON Producers to implement these artifacts using Go `log/slog` |
| CI and OSIRIS JSON SDK conformance suite | Verification of structural and runtime behavior |

This guide, the operational log vocabulary and the record schema form
one logical contract. We maintain the log vocabulary in
`lexicon/v1.1/log/log.json`. The SDK generates the schema at the
[OSIRIS JSON Lexicon root](../../../lexicon/v1.1/).
The OSIRIS JSON SDK and CLI requirements remain in this guide.
Repository links identify the intended source locations; these draft
artifacts are not yet a published log release. OSIRIS JSON Producers
**MUST NOT** maintain an independently edited copy of the registry.
Changes to the log vocabulary **MUST** begin in `log/log.json`. The
schema **MUST** be regenerated or checked against the vocabulary by
the tooling described in section 11.1. OSIRIS JSON Producers
**MUST NOT** maintain independent event catalogs or handlers.
Exhaustive vocabulary tables are deliberately absent from this document.
Examples are informative and **MUST** be checked against the schema.

The schema is wholly independent of the core OSIRIS JSON
`osiris.schema.json`: it neither references nor validates OSIRIS JSON
infrastructure documents. Its relative `$id` resolves against the local
schema file URI. No public log schema endpoint is established or
implied. Any software **MUST** load the local file with a base URI and
resolve its internal references offline.

## 1.3 References and baseline review

The following authoritative sources were reviewed when authoring this
draft.

- [OSIRIS JSON Specification](../../../specification/v1.0/OSIRIS-JSON-v1.0.md),
  section 11.1.8 and chapter 13.
- [OSIRIS JSON Core schema](../../../schema/v1.0/osiris.schema.json),
  including extensible metadata and plural scope providers.
- [Architecture Guidelines](../../../docs/guidelines/v1.0/OSIRIS-ARCHITECTURE.md),
  sections 1.2, 2.3-2.4 and 5.
- [Producer Guidelines](../../../docs/guidelines/v1.0/OSIRIS-PRODUCER-GUIDELINES.md),
  ingestion, identity, security and validation boundaries.
- [Validation Levels](../v1.0/OSIRIS-VALIDATION-LEVELS.md)
  and [Versioning and Releases](../../../docs/guidelines/v1.0/OSIRIS-VERSIONING-AND-RELEASES.md).
- [Producer SDK](https://github.com/osirisjson/osiris-producers/tree/main/docs/guidelines/v1.0/OSIRIS-PRODUCER-SDK.md) and [test data policy](https://github.com/osirisjson/osiris-producers/tree/dev/docs/policies/OSIRIS-PRODUCER-TEST-DATA-POLICY.md).

The implementation review covered OSIRIS JSON Producers `pkg/sdk/sdk.go`,
the builder and publication helpers, `pkg/testharness/logs.go`, the
dispatcher and representative Cisco APIC or NX-OS, AWS and Azure
producers.
Current output uses producer-specific text messages and attributes. The
existing JSON test recorder uses standard `slog` keys and nanosecond
durations. Some commands print directly to `stderr`; publication modes
and partial-failure exit behavior vary. These are migration findings,
not changes made by this draft. The existing recorder is not the
complete conformance framework specified in Chapter 11.

# 2 Output channels and record formats

## 2.1 Stream boundary

During an export, `stdout` is reserved for the OSIRIS JSON document when
that destination is selected. Operational diagnostics **MUST** go
through the run logger to `stderr`. File output **MUST NOT** contain
operational logs. This contract does not define multi-document stdout
framing; existing command restrictions on stdout exports remain in force.

In JSON mode, the entire invocation's `stderr` **MUST** contain only
UTF-8 JSON Lines: one complete object and one newline per record, no
blank lines, banners, ANSI controls or pretty printing. Writes from
concurrent tasks **MUST** be serialized without interleaving bytes.
Embedded control characters **MUST** be escaped by the JSON encoder.

JSON exports are non-interactive. Selection prompts, browser/device-code
instructions and credential material **MUST NOT** enter the log stream.
Authentication requiring interaction **MUST** terminate with a safe
`run_failed` record and the registered interaction reason; its hint
directs the user to a separate interactive command. Device codes and
sign-in URLs containing secrets **MUST NOT** appear in that hint. Text
exports retain interactive UI on `stderr`.

Explicit help, version, login/logout, profile setup and template
commands are control commands, not export runs. In JSON mode, public
help/version text or a generated template **MAY** use `stdout` because
no infrastructure document is being exported. Interactive control
commands **MUST** reject JSON mode safely before prompting; users run
them in text mode. Success confirmations **MUST NOT** produce
unstructured `stderr` in JSON mode.

Bootstrap and usage errors are part of this boundary. An SDK and
dispatcher **MUST** resolve log mode before ordinary argument
parsing, initialize the envelope and emit `run_started` followed by
`run_failed` when JSON was selected, even if targets are unknown.
If the format selector itself is invalid and no valid explicit mode can
be resolved, text usage output is permitted; JSON conformance cannot be
claimed for that invocation. A valid explicit flag overrides an invalid
environment value. Failure before the process can initialize log
(for example an OS loader error or abrupt process death) cannot promise
a valid record.

## 2.2 Configuration and severity filtering

| Setting | Flag | Environment | Values | Default |
|---|---|---|---|---|
| Format | `--log-format` | `OSIRISJSON_LOG_FORMAT` | `text`, `json` | `text` |
| Threshold | `--log-level` | `OSIRISJSON_LOG_LEVEL` | `debug`, `info`, `warn`, `error` | `info` |

Flags **MUST** override environment values, which override defaults.
Invalid values are usage errors (the draft retains exit code `2`). The
common flags are not uniformly implemented today; deployment needs an
explicit CLI compatibility review.

Severity is selected before filtering. Every required lifecycle event
**MUST** be constructed and accounted for, even when its severity is
below the output threshold. The threshold applies equally to `stderr`
and companions; no event is silently promoted merely to keep it visible.
Thus a filtered stream is not proof of lifecycle completeness. Tests
**MUST** inspect the unfiltered record stream and separately test each
filtered projection. At INFO, DEBUG phase and per-instance events can
legitimately be absent. At ERROR, successful lifecycle records can all
be absent.

## 2.3 JSON envelope and text rendering

The `record` section of the log vocabulary defines required and
optional envelope attributes. All event attributes are top-level keys.
Only the registered envelope objects `generator` and `scope` are
nested. A key **MUST NOT** occur twice in any object, including
through inherited logger attributes. Unknown, misplaced and prohibited
alias keys are invalid for an OSIRIS JSON Producer claiming this
exact contract version.

The OSIRIS JSON SDK  **MUST** render timestamps in UTC with exactly 
millisecond precision. Duration values retain the names `elapsed` and
`delay` and are non-negative integer milliseconds in JSON.
Measurements **MUST** use a monotonic clock and truncate sub-millisecond
fractions consistently. Text rendering uses Go duration strings. A
switch to `elapsed_ms` or `delay_ms` is deferred: it would rename
existing draft attributes without fixing a remaining unit ambiguity.
Standard `slog` JSON durations are nanoseconds and **MUST** be converted
explicitly by the future handler.

Text output follows the `slog` text layout and uses the same canonical
event, message and attributes. Event identifiers and any descriptive
target context **MUST** remain visible. Repeated run envelope fields
**SHOULD** be limited to run start/end records for readability. JSON
records **MUST** contain the complete envelope every time.

Messages come from the log vocabulary, without interpolated vendor data,
product prefixes or remediation. Variable data belongs in attributes;
remediation belongs in `hint`. OSIRIS JSON Consumers **MUST** key on
`event`, not parse the human-readable message.

# 3 Execution identity and scope

## 3.1 Run identity

Every export execution **MUST** allocate one unique lowercase UUIDv7
`run_id` under [RFC 9562 section 5.7](https://www.rfc-editor.org/info/rfc9562/#section-5.7)
and use it in every record. Every document written by that execution
**MUST** carry the same `metadata.run_id` under this
**first-party producer contract**. The OSIRIS JSON v1.0 Core schema permits
extra metadata fields but does not require `run_id` (which is evaluated
for becoming a required field in OSIRIS JSON v1.1 Core schema) and does not
prescribe UUIDv7. This requirement does not change canonical v1.0
OSIRIS JSON validity and validation mechanism.

UUIDv7 provides approximate creation-time sorting; clock skew and
concurrent generation prevent a global causal ordering guarantee.
Resource identities remain deterministic under the OSIRIS JSON Producer
Guidelines and **MUST NOT** incorporate run randomness.

The OSIRIS JSON SDK  **MUST** allow execution-ID allocation, wall-clock
timestamps and monotonic elapsed-time sources to be injected for tests.
Tests **MUST** use valid fixed UUIDv7 values and controlled execution
contexts. Document reproducibility tests **MUST** control run metadata
as well as resource identity; normal production exports have different
`run_id`.

## 3.2 Targets and documents

An export execution is one logical export operation encompassing all
selected targets, whether collected sequentially or concurrently. All
logs and documents belonging to that execution **MUST** share the same
`run_id` allocated at execution initialization, as defined in section
3.1. Separately initiated export executions receive different run
identifiers.

Example:
a user run OSIRIS JSON Producers for Microsoft azure selecting
all subscriptions in a tenant is a single run process even if collection
could takes several minutes or hours. Each subscription produce its
snapshot at a different time, so the documents have different
`metadata.timestamp` values while sharing the same `metadata.run_id`.

The timestamp component of UUIDv7 records when the execution identifier
was allocated. OSIRIS JSON Producers **MUST NOT** allocate a new run
identifier merely because another target starts or another document is
built. A shared run does not imply simultaneous snapshots.

`run_id` together with `metadata.scope` does not guarantee document
uniqueness. An execution **MAY** produce multiple snapshots or
partitions with identical scope, and separate collection work units
**MAY** address the same source. Scope describes coverage; it is not a
document key.

This version standardizes run-level correlation only. It defines no
`target_id` or `document_id` log attribute or document metadata binding.
Those identifiers remain topics for the OSIRIS JSON v1.1 Specification
draft, outside this contract's current requirements.
Existing resource identifiers describe topology resources and do not
identify export jobs.

The OSIRIS JSON SDK  **MUST** retain internal work-unit and output
context for lifecycle accounting, progress and companion routing. That
context is not a new serialized identifier. Descriptive scope and safe
output paths **MAY** assist troubleshooting, but consumers **MUST NOT**
assume that they uniquely identify a target execution or a document.
Equality of `run_id` across logs and emitted documents requires runtime
testing; an individual-record schema cannot verify it.

## 3.3 Scope and provenance

`scope.providers` is an array in both run and target log contexts,
resolving the invalid equation between a scalar `scope.provider` and
`metadata.scope.providers`. The singular alias is prohibited. Run scope
contains safe aggregate dimensions for the planned execution; target
scope contains typed identifiers for that work unit. The log vocabulary
defines allowed locations in `scope_attributes`. A target logger
**MUST** replace the run scope object rather than merge target values
into aggregate run scope. Run context **MUST NOT** retain an arbitrary
last target's identity.

Provider arrays **MAY** be empty only while provider coverage is unknown.
When known, they describe the providers actually covered by that
context; they are not necessarily equal across targets or document
partitions.
A document scope describes its own coverage. Run scope **MAY** expand
after discovery; immutable generator identity, purpose and run ID do not.
Scope data is descriptive, not a document uniqueness key.

Typed target context supports host/site, account/region, subscription,
project, cluster, system and safe source labels. Optional context
**MAY** be omitted for privacy; a provider-only scope is valid. The
log vocabulary assigns each event a scope class of `run`, `target`,
`document` or `either`. These classes determine which descriptive fields
a record may carry. Document events use the target scope fields to
describe the document's coverage. Events with scope `either` **MAY**
carry one consistent run or target context, without mixing aggregate
run dimensions with singular target dimensions.

# 4 Lifecycle and accounting

## 4.1 Run and target sequence

The following is an informative sequence; the requirements below define
ordering precisely.

```mermaid
flowchart TD
    Start(["run_started"]) --> Config["configuration/session/target-plan events"]
    
    Config --> TargetAStart["target_started(target A)"]
    Config --> TargetBStart["target_started(target B)"]

    subgraph TargetA ["Target A Execution"]
        direction TB
        TargetAStart --> PhasesA["phases and collection"]
        PhasesA --> OutcomeA{"target_collected | target_failed"}
        OutcomeA --> ValidationA["validation/document events"]
    end

    subgraph TargetB ["Target B Execution"]
        direction TB
        TargetBStart --> PhasesB["phases and collection"]
        PhasesB --> OutcomeB{"target_collected | target_failed"}
        OutcomeB --> ValidationB["validation/document events"]
    end

    ValidationA --> End(["run_finished | run_failed"])
    ValidationB --> End
```

A run job **MUST** begin with exactly one `run_started` and, on orderly
termination, end with exactly one terminal run event. A target **MUST**
have one `target_started` before its target-scoped work, and exactly one
collection terminal event. Target-specific preflight/authentication is
work and occurs after `target_started`; shared preflight **MAY** be
run-scoped.
A target's document validation and emission events occur after its
collection terminal event. Each attempted document **MUST** have exactly
one `document_written` or `document_failed` after internal retries end.
Unused planned documents are not falsely reported as attempted writes.

`target_collected` means usable normalized topology exists, with
complete or partial coverage. It does not assert successful publication.
`target_failed` means collection did not yield usable intended coverage.
The OSIRIS JSON SDK  **MUST** resolve or close all internal publication
retries before emitting a document terminal event; that event reports
the final attempt outcome, not each failed retry.

`run_finished` means all planned targets have settled, even if some or
all failed. It does not mean success or exit code zero. `run_failed`
replaces it when authentication, configuration, cancellation or another
fatal condition prevents completion of the plan. Authentication failures
before a target plan exists use an unknown target count; authentication
failures affecting one target use `target_failed` while other targets
**MAY** continue. No new terminal event identifiers are needed.

## 4.2 Concurrent work and interruption

Different targets **MAY** interleave records. Per-target causality
**MUST** be preserved, and all workers **MUST** settle or be cancelled
before the terminal run event. Per-target assertions use the OSIRIS JSON
SDK  execution context; records with identical or omitted descriptive
scope **MAY** not be uniquely assignable to targets by an external
OSIRIS JSON Consumer. Timestamp sorting **MUST NOT** be used to
reconstruct causality when timestamps tie. The serialized stream order
is authoritative within an execution. Separate job processes have
independent `run_id`.

Each started phase **MUST** have a matching `phase_finished` on orderly
completion, including a failed phase with its work counters. Phase
timing is target-scoped; repeated instances of the same phase within a
target **MUST NOT** overlap in this draft. Concurrent phases on
different targets are supported. Finer same-target concurrency uses
transport/item events; a future phase-instance identifier would need a
contract revision.

On cooperative cancellation or a caught interrupt, The OSIRIS JSON SDK
**MUST** stop new job's, settle still-collecting targets with the
appropriate failure reason, close attempted documents where feasible,
and emit `run_failed`. Already settled collection outcomes are not
emitted again; cancellation during emission affects document and final
run accounting. Targets never started remain unprocessed. Abrupt
termination (for example forced kill, power loss or fatal runtime
failure) **MAY** leave no terminal record and an incomplete final line.
OSIRIS JSON Consumers **MUST NOT** infer success from absence of an
error or silently treat an interrupted stream as complete.

Ordinary workload events **MUST NOT** follow the terminal run event.
A bounded `log_write_failed` report to a surviving sink is the sole
exception for failure while flushing/closing the terminal record itself.
It does not create a second terminal run event or retract an already
written document.

## 4.3 Counters and outcomes

The log vocabulary defines units and event-specific meanings. At the
end of a run, `succeeded`, `partial` and `failed` are mutually exclusive
**target** outcomes assessed after planned document emission.
A complete target with all planned documents written succeeds. A partial
target with all planned documents written is partial. Collection failure
or any required document failure makes that target failed, counted once.
A successful empty inventory can produce a valid empty document; zero
resources is not a failure. A collection-only target succeeds if no
documents were planned by its existing command policy.

For `run_finished`, `succeeded + partial + failed == targets`. For an
aborted run with a resolved plan, add `unprocessed` to that sum. All
known target-outcome counters **MUST** be reported on `run_failed`
when available; unknown values **MUST NOT** be fabricated as zero.
`targets_resolved.count` reports the final expanded work-unit count,
including account/region combinations. `run_started.targets` **MAY** be
null before expansion.

`documents_written` and `documents_failed` **SHOULD** be considered as
optional operational log summaries enrichment defined by this log
contract, not fields required by OSIRIS JSON core Schema or
Specification.
When present, they count document outcomes separately from targets and
**MUST** agree with the corresponding unfiltered document events.
Their absence means no summary was supplied, not that the count is zero.

`expired` counts distinct expired authentication profiles and is not
part of the target partition. Phase counters refer to work units;
`api_usage.failed` counts failed request attempts, including recoverable
failures. Each request attempt contributes once to `requests`;
additional attempts contribute to `retries` as well. `request_retried`
announces a scheduled attempt and does not prove it ran.

`discovered` counts distinct source resource candidates before
filtering; `input_objects` also includes non-resource source records.
At collection end, `resources`, `connections` and `groups` count
normalized candidates. At `document_written`, they count elements
actually serialized in that document. These quantities need not be
equal, and summing overlapping partitions does not yield a unique global
resource count.

Skipped-item records **MUST** use disjoint deltas grouped by target,
kind, reason and skip extent. Aggregate kind gaps **SHOULD** be emitted
at collection end so they remain visible at their assigned severity.
An OSIRIS JSON Producer **MUST NOT** emit the same skipped unit both as
a counted instance record and a counted aggregate; uncounted diagnostic
context can use another applicable event. API aggregates likewise cover
disjoint kind/endpoint buckets. Tests **MUST** check all cross-record
arithmetic.

## 4.4 Exit status

Operational severity and process status are different contracts. This
draft does not standardize new exit codes or change existing CLI
behavior. Partial collections **MAY** exit zero under existing OSIRIS
JSON Producers policy; all-target failure can return nonzero even though
the plan ended with `run_finished`. OSIRIS JSON SDK canonical Level 1
validation failure **MUST** fail the affected export under the OSIRIS
JSON Producer Guidelines. Existing strict semantic-validation policies
remain in force. Any later change to partial-failure, cancellation or
persistence exit codes **MUST** be documented and versioned as a CLI
behavior change.

# 5 Severity, progress and extensibility

## 5.1 Severity selection

The log vocabulary defines the default severity and the order of
conditional rules. The first matching rule wins. If no rule matches,
the default applies. Conditions are JSON Schema predicates on the
record. OSIRIS JSON Producers **MUST** supply the attributes that make
selection deterministic, such as fatality, credential verification or
skipped-item extent. The generated record schema checks the resulting
severity; it does not select it at runtime.

Security policy applies at every level. DEBUG never grants permission to
emit credentials, raw payloads or unreviewed vendor data. The old DEBUG
session-ID exception is removed. Sensitive optional tenant context is
DEBUG-only and is omitted from higher-level events, without changing
the event's severity merely to retain it.

## 5.2 Progress and duration behavior

Progress output **MUST** be throttled so that normal collection does not
produce a record for every item. The shared SDK **MUST** apply a bounded,
testable policy consistently across OSIRIS JSON Producers. When progress
is reported, the first and final observations **SHOULD** be included;
one record may serve both purposes for empty or very short work.
Severity filtering still applies.

> [!NOTE]
> OSIRIS JSON SDK recommendation: newly crossed 10-percent boundary or
> 30 seconds since the last progress record **SHOULD** be reported,
> whichever comes first. For an unknown total, time interval only
> **SHOULD** be used. These values are implementation guidance, not
> OSIRIS JSON Specification requirements or fixed conformance thresholds.
> Other bounded policies **MAY** be used consistently by the OSIRIS JSON
> SDK without introducing per OSIRIS JSON Producers conventions.

Progress state is maintained separately for each internal target work
unit, phase and kind. It **MUST NOT** be shared merely because two
targets have equal scope. For unknown totals use `total: null`; for a
known empty collection use `done: 0, total: 0`, with no division by zero.
`done` is monotonic within a work series and **MUST NOT** exceed a
known total. When a total becomes known, update the progress basis
without replaying past percentage thresholds. The final observation need
not reach the total on failure or cancellation. Per-step detail uses
applicable DEBUG item/page events, not severity overrides of `progress`.

Elapsed run time includes initialization through workload completion and
pre-terminal persistence work. Target elapsed time ends at collection
completion; serialization is measured in its phase. Durations use the
units defined in section 2.3. Tests **MUST** inject clocks and verify
the chosen throttling policy, including unknown/zero totals and
cancellation.

## 5.3 Registry evolution and contribution

All existing event identifiers are preserved. New generic events cover
source identification, mapping decisions, identity strategy, actual
canonical validation results and log sink failure. They extend coverage
through generic events rather than vendor-specific exceptions. OSIRIS
JSON Producers **MUST NOT** invent events or arbitrary attributes for
uncovered situations. Propose a revision to the log vocabulary through
the contribution process.

We maintain the log vocabulary in a single file. Attribute entries
define schema fragments, location, sensitivity, unit, lifecycle and
prohibited aliases. Reusable value registries own enumerations. Event
entries own required/optional event attributes and conditional
constraints. Envelope requirements and scope class add to event-specific
requirements; they do not replace them. Document-scoped events use
the owning target's descriptive scope without a document identifier.

No free-form vendor extension object is admitted to strict logs in this
draft. Generic `kind`, safe provenance and typed context support domain
expansion without allowing payload dumps. New scope attributes and
optional metadata **MAY** be registered through compatible revisions.

# 6 Persistent log

## 6.1 Retained companion contract

The existing draft requires a JSON Lines companion for every
successfully written filesystem document when `--log-format json` is
selected. That requirement is retained. The provisional name replaces
the document's `.json` suffix with `-log.jsonl`; other document suffixes
append `-log.jsonl`. The final naming convention remains subject to
shared output naming rules. Companions **MUST NOT** overwrite unrelated
files.

A companion contains the filtered, sanitized run-level records and all
records for its owning target, in original stream order, including
records preceding document creation and the terminal run event. Routing
**MUST** use the OSIRIS JSON SDK internal execution context rather than
infer ownership from serialized scope. This preserves separation even
when two work units address the same source. Other target's records
**MUST NOT** be included. Run-level records **MAY** contain aggregate
run counts.

Multiple documents from one target share that target's history. A safe
filesystem path **MAY** distinguish individual emission events, but this
version does not guarantee unique document correlation within that
history, particularly when paths are omitted or redacted.

Companions are projections, not standalone proof that all targets were
processed. Threshold filtering also applies to them. A companion **MAY**
be empty at a high threshold and **MUST NOT** be padded with fabricated
lifecycle events. Companion completion can only be claimed after run
finalization and successful sink flush/close, not at `document_written`.

## 6.2 No-document and failure cases

Runs producing no filesystem documents, including pre-emission failures
and stdout-only exports, have no derived companion path. This contract
requires no automatically created run log for them. `stderr` remains the
available diagnostic stream; operators **MAY** capture it externally. No
new persistence flag or filename is introduced.

Failure to create, write, flush or close a companion **MUST** be
surfaced to a healthy sink through `log_write_failed`, without recursion.
The OSIRIS JSON SDK  **MUST** record the persistence failure in its
returned result and **MUST NOT** claim successful log conformance.
An already published document remains written: log failure is not
`document_failed`. If `stderr` also fails, an internal error result is
still required; unstructured fallback printing would not repair a broken
stream.

Interrupted runs **MAY** leave partial companions or no finalized
companion. The implementation **MUST** document its
publication/finalization strategy, preserve valid complete lines when
recovery is possible and avoid presenting a partial file as a verified
complete audit trail. Cross-file atomic publication of document plus
companion is not promised.

## 6.3 Persistence trade-offs

> [!NOTE]
> a shared sanitized append-only spool, with bounded memory and secure
> temporary storage, can retain early and run-terminal records once and 
> materialize companion projections at finalization. Per-document
> in-memory copies scale poorly and lose early failures; direct append
> writers require a strategy for records emitted before the output path
> is known. Implementations **MUST NOT** silently drop records when
> buffers fill: backpressure, bounded spill or explicit persistence
> failure is required. Any temporary storage has the same privacy,
> cleanup and access requirements as final logs.

A canonical run-level file would capture zero-document failures and
avoid duplicated target histories, but would introduce a new artifact,
location, retention policy and possibly CLI surface. It is an possible
future design, **not** an additional requirement or a mechanism
implemented by this revision at the moment. Companion
buffering/finalization and the cost of copying target history into
multiple companions remain OSIRIS JSON SDK design requirements for
persistence conformance.

# 7 Security and data minimization

## 7.1 Central sanitization boundary

The OSIRIS JSON SDK  **MUST** sanitize and validate a complete logical
record before it reaches any handler, output destination, retry queue,
buffer or spool.
This includes inherited attributes, errors, strings returned by vendor
libraries, scope, configuration values and remediation hints. OSIRIS
JSON Producers **MUST NOT** bypass the boundary by printing an error or
payload directly.

Passwords, secrets, tokens, private keys, certificates, session cookies
and raw session IDs **MUST NOT** be logged, even at DEBUG. Raw source
payloads **MUST NOT** be logged at any level. Document raw-body options
and document redaction modes, including development scan bypasses, do
not relax this log policy. Redaction events contain counts and/or
safe field paths, never values. Attribute names are not evidence that a
value is safe.

Free-form vendor errors **MUST** be reduced to safe summaries; URLs
**MUST** omit user information, query strings, fragments and sensitive
path components. File paths **SHOULD** be output-root-relative or
logical labels to avoid home directories, account names and confidential
layouts. `path` is a filesystem path; `field_path` is a sanitized
document JSONPath. JSONPath selectors **MAY** themselves contain
sensitive identifiers and need sanitization. Configuration `value` is
allowlisted non-secret text only; it is omitted when safety cannot be
established.

Infrastructure identifiers, profile names, endpoints and resource IDs
are potentially sensitive. The OSIRIS JSON SDK  **MUST** minimize or
pseudonymize them according to deployment policy, preserve run-level
correlation, and omit optional unsafe context. Hints **MUST NOT**
include credentials, authentication URLs, environment dumps or raw
vendor commands. OSIRIS JSON Producers **MUST NOT** attach arbitrary
vendor attributes outside the registry.

Sanitization **MUST NOT** leave a malformed record: required unsafe text
is replaced by a safe static summary, optional unsafe data is omitted,
and count-based redaction is used when a field path cannot be exposed.
Sanitization failures **MUST NOT** echo rejected values or recurse
through the logger. Secret scanning is defense in depth, not a proof of
safety; positive allowlisting and minimization remain necessary.

## 7.2 Persistence protection

Logs and temporary spools **MUST** be owner-readable/writable only on
POSIX (`0600`), with new private directories (`0700`), or equivalent
ACLs on other platforms. They **MUST NOT** become world-readable merely
because a document is `0644`.

Implementations **MUST** prevent unsafe path traversal, symlink
redirection and unintended overwrite. OSIRIS JSON Producers **SHOULD**
apply encryption at rest, retention, deletion and tamper protection
appropriate to the data classification. A local operational log is not
automatically a durable, complete or tamper-evident audit system.
No remote export is mandatory.

# 8 Specification alignment and diagnostics boundary

| Specification recommendation | Contract coverage |
|---|---|
| Section 11.1.8.1 start/end, scope, collector version and input source | Run lifecycle, generator envelope, typed scope, source identification |
| Discovery and emission counts | Distinct discovered/input counts, target candidate counts and document emission counts |
| Skipped objects and reasons | Disjoint skipped-item deltas with registered reason and extent |
| Non-obvious normalization and resource identity | Mapping and identity-strategy events; optional resource/native correlation |
| Schema and semantic validation results | Actual validator summaries with level, result and counts; document field paths where supplied |
| Section 11.1.8.2 runtime and per-phase timing | Millisecond durations, phase lifecycle including redaction |
| API requests, failures, retries and backoff | API aggregates and retry event attributes with explicit attempt semantics |
| Quality counters and document size | Validation errors/warnings, skipped deltas and emitted byte count |
| Optional memory measurements | Not registered in this draft; **MAY** be added when justified |
| Section 11.1.8.3 error classification and remediation | Reason categories, safe error summaries, field paths and hints |
| Section 11.1.8.4 optional observability | Portable local JSON Lines; no OpenTelemetry runtime or remote or third-party dependency |
| Chapter 13 confidentiality and audit guidance | Central sanitization, access restrictions, minimized context and retention guidance |

Canonical OSIRIS JSON snapshot document validation belongs to the [OSIRIS JSON SDK](https://github.com/osirisjson/osiris-sdk), which
provides the reference Go validation engine and the `osirisjson` CLI.
OSIRIS JSON Producers **MUST NOT** duplicate the reference validation
rules or invent, reinterpret or assign severity to `V-*` diagnostics.

Under the existing OSIRIS JSON Producers integration boundary based on
OSIRIS JSON Specification v1.0, canonical validation is invoked through
the CLI as an external process. This log contract introduces no runtime
dependency on the validation engine. Record-schema checks validate
operational logs; they do not establish that an OSIRIS JSON snapshot
document is valid.

`validation_finished` reports an actual canonical invocation's summary,
not an assertion inferred from successful marshaling. If no validation
ran, a successful validation event **MUST NOT** be fabricated. Failure
to start the validator is an operational failure, not a fabricated
schema result. Detailed canonical diagnostics, including rule IDs,
original diagnostic severity and native field locations, remain in the
canonical validator report. The log vocabulary does not redefine or
flatten that report.
The OSIRIS JSON SDK reports diagnostic locations as RFC 6901 JSON
Pointers. They **MUST NOT** be copied into a JSONPath attribute without
an explicit, correct conversion. Detailed diagnostics retain their
native paths in the canonical report; operational logs carry only safe
summaries and any correctly represented, sanitized field context.
Validator subprocess output **MUST** be captured so it cannot
contaminate JSON `stderr`. A OSIRIS JSON Producer **MUST NOT** report a
successful validation unless the reference engine completed the selected
checks and reported conformance.

The [log record registry](../../../lexicon/v1.1/validate/log-records.json)
defines `L-*` diagnostics for individual JSON lines, record attributes
and event rules. These findings do not determine the validity of an
OSIRIS JSON snapshot. The severity of a finding is independent of the
severity of the event. The operational `rule` attribute remains reserved
for Producer redaction rules.

Check line integrity before applying record rules. When a record
declares a well-formed version the validator does not support, report
`L-REC-002` and skip all other record and event checks for that record.
This reports a limit of the validator. It leaves conformance to the
declared version undetermined. See section 9 for compatibility rules.

Report the most specific code for each problem. For example, an
unknown event name gives `L-EVT-001` alone for that field. Skip rules
that depend on the unknown event. The [diagnostic guide](../../../lexicon/v1.1/validate/README.md#operational-log-records)
explains how to distinguish line, record and event findings. Event
ordering and run completeness require separate lifecycle checks.

# 9 Versioning and compatibility

We record the log contract's SemVer version in `metadata.version` in
the log vocabulary and in each JSON record's `log_contract_version`.
The initial draft, `1.1.0-draft.1`, accompanies the OSIRIS JSON
Specification v1.1 draft. There was no v1.0 log contract release.

The source vocabulary and planned schema belong to `lexicon/v1.1/`.
We version the log contract independently of the OSIRIS JSON core
schema. The revision in this guide's header identifies the document.
The OSIRIS JSON document `version`, the producer's `generator.version`
and the SDK module version **MUST NOT** substitute for the log
contract version.

After stabilization, compatible optional attributes, new event
identifiers and additional enum values use MINOR releases, provided
existing values and required behavior retain meaning. Adding required
attributes to an existing event, changing units/types/severity
semantics, renaming or removing identifiers, or imposing stricter
constraints on existing valid records requires MAJOR. PATCH is limited
to clarifications and corrections that do not invalidate conforming
records. A new event **MAY** have its own required attributes without
changing requirements of existing events.

The log vocabulary **MUST** record the status, version, rationale and
replacement guidance for each deprecation. Deprecated entries remain
usable throughout the current MAJOR for at least one full MINOR
transition cycle. Removal occurs only in a subsequent MAJOR.
None of the original event identifiers is deprecated by this
refactoring. Prohibited aliases describe nonconforming historical
spellings, not newly removed stable fields.

Strict OSIRIS JSON Producers **MUST** validate against the exact
artifact version they declare. OSIRIS JSON Consumers **SHOULD** tolerate
unknown events and optional attributes from compatible future versions
and preserve them when forwarding, subject to security and resource
limits. They **SHOULD** dispatch known events and retain unknown records
as opaque operational records.
A strict OSIRIS JSON Producers schema from an older version **MUST NOT**
be used as a forward-compatibility rejection gate. Unsupported MAJOR
versions **MAY** be rejected explicitly; prerelease compatibility
**MUST** be declared, not assumed. Versioned artifact bundles **MUST**
retain the exact log vocabulary and matching schema for reproducible
validation. The directory name alone is insufficient.

# 10 OSIRIS JSON SDK implementation requirements

The OSIRIS JSON SDK **MUST** keep `log/slog` as the implementation
foundation and expose one shared log path. Typed event helpers and
constants **SHOULD** be generated from the log vocabulary. Generated
SDK code is a derived build artifact, never an independently edited
registry. OSIRIS JSON Producer-specific handlers, copied vocabularies
and a new log framework are prohibited.

The OSIRIS JSON SDK **MUST** centralize envelope creation,
run/target/document context internally, without serializing additional
execution identifiers, severity selection, sanitization, duplicate-key
prevention, millisecond conversion, atomic line emission and output
filtering. It **MUST** expose an injectable run-ID allocator and clock
providers, and return sink failures to the execution owner. Replacing a
context **MUST NOT** duplicate inherited keys. Shared session events and
target events **MUST NOT** mutate each other's scope.

Schema validation **MAY** be a development/CI concern; production record
construction can use generated types and small standard-library guards.
This draft introduces no production Go dependency, or runtime, remote
collector or runtime JSON Schema package. A minimal OSIRIS JSON SDK
**SHOULD** first establish safe construction and the unfiltered test
recorder, then migrate OSIRIS JSON Producer calls, CLI streams and
persistence in reviewed changes.

# 11 Conformance and reproducibility

## 11.1 Mandatory test requirements

Every first-party OSIRIS JSON Producer claiming this contract **MUST**
pass a shared SDK conformance suite and OSIRIS JSON Producer integration
tests covering:

- Log vocabulary integrity checks verify that all event attributes
  and registry references exist, scope locations are legal, aliases
  do not collide with canonical keys at the same location, lifecycle
  and other metadata are complete, and conditional requirements and
  severity branches are reachable.
- Draft 2020-12 schema validation with `date-time` format assertions,
  positive examples for every event and conditional branch, and negative
  cases for missing/extra/misplaced attributes, wrong types/enums,
  timestamps, UUID version/variant/case, counters, durations and aliases.
- Byte-level JSON parsing that rejects duplicate keys in every object,
  plus JSON Lines integrity for bootstrap, help/control commands,
  authentication, direct writes and captured subprocess output.
- Full and filtered lifecycle ordering; run-ID equality across logs and
  documents; internal target/output accounting with reused or omitted
  scope, multiple documents per target, parallel targets, isolated runs
  and no cross-context leakage. Wire-level target/document uniqueness is
  not a conformance claim in this version.
- Complete, partial, all-failed, fallback, no-target, unknown-plan,
  authentication, serialization/write and cancellation scenarios;
  truthful final accounting, known/unknown/zero progress totals and
  monotonic duration/throttle behavior.
- Sanitization of inherited values, errors, URLs, paths, configuration,
  hints, raw payloads and authentication data at every severity and sink.
- Companion filtering, early history, zero-document/stdout runs, bounded
  buffering, secure creation, interrupted writes, and create/write/flush/
  close failures without recursion or false success.
- Deterministic fixtures with an injected run ID and clocks and
  compliance with the repository test data policy.

Schema validation cannot prove ordering, lifecycle completeness, run-ID
equality across documents, duplicate keys after decoding, secret absence,
progress rate or counter arithmetic. These require runtime and stream
checks. The requirements here define the conformance target.

A development build of the [OSIRIS JSON SDK](https://github.com/osirisjson/osiris-sdk)
derives `osiris.log.schema.json` from `log/log.json`. From the
specification repository root, regenerate the [Lexicon outputs](../../../lexicon/v1.1/README.md#planned-osiris-json-sdk-outputs)
after a vocabulary edit. Use `--check` to detect missing, changed or
unexpected outputs without writing files.

```bash
osirisjson lexicon generate lexicon/v1.1
osirisjson lexicon generate --check lexicon/v1.1
```

The following command is planned for SDK v0.3.0. It checks individual
lines and records in an OSIRIS JSON Producer JSON Lines log and reports
`L-*` diagnostics. A filtered log can legitimately omit lifecycle events.

```bash
osirisjson log validate run.jsonl
```

CI **MUST** also validate complete record examples and negative
fixtures with a JSON Schema Draft 2020-12 validator, including checks
for calendar-valid timestamps. OSIRIS JSON Consumer builds and CI
**MUST** pin the canonical artifact revision and validate offline.
They **MUST NOT** fetch a mutable registry during a OSIRIS JSON Producer
run.

## 11.2 Illustrative complete records examples

These records illustrate different parts of a run; they are not a
complete lifecycle fixture. Every JSON block below is a complete valid
record. The identifiers and infrastructure values are synthetic.

A target collection summary distinguishes discovered candidates from
OSIRIS JSON normalized resources; document emission is a later event:

```json
{"timestamp":"2026-12-12T09:30:00.000Z","severity":"info","event":"target_collected","message":"target collected","log_contract_version":"1.1.0-draft.1","run_id":"01a26470-21c0-7d3e-9f1a-2c4b6d8e0f12","generator":{"name":"osirisjson-producer-example","version":"0.7.0"},"scope":{"providers":["example"],"host":"192.0.2.10"},"purpose":"documentation","discovered":130,"resources":128,"connections":240,"groups":12,"outcome":"complete","elapsed":21524}
```

A document emitted to stdout shares the run identity and has no
filesystem path; its element counts refer to that emission, without a
unique document identifier:

```json
{"timestamp":"2026-12-12T09:30:01.000Z","severity":"info","event":"document_written","message":"OSIRIS JSON document written","log_contract_version":"1.1.0-draft.1","run_id":"01a26470-21c0-7d3e-9f1a-2c4b6d8e0f12","generator":{"name":"osirisjson-producer-example","version":"0.7.0"},"scope":{"providers":["example"],"host":"192.0.2.10"},"purpose":"documentation","destination":"stdout","bytes":4096,"resources":128,"connections":240,"groups":12}
```

Static ingestion **MAY** report progress before its total is known:

```json
{"timestamp":"2026-12-12T09:29:30.000Z","severity":"info","event":"progress","message":"collecting","log_contract_version":"1.1.0-draft.1","run_id":"01a26470-21c0-7d3e-9f1a-2c4b6d8e0f12","generator":{"name":"osirisjson-producer-example","version":"0.7.0"},"scope":{"providers":["example"],"source":"inventory.example.json"},"purpose":"documentation","done":42,"total":null,"phase":"discovery"}
```

A preflight failure still has a complete envelope, safe remediation and
an explicit terminal event, without inventing target scope:

```json
{"timestamp":"2026-12-12T09:28:00.000Z","severity":"error","event":"run_failed","message":"run failed","log_contract_version":"1.1.0-draft.1","run_id":"01a26470-21c0-7d3e-9f1a-2c4b6d8e0f12","generator":{"name":"osirisjson-producer-example","version":"0.7.0"},"scope":{"providers":[]},"purpose":"documentation","targets":null,"reason":"interaction_required","error":"interactive authentication required","hint":"run the separate sign-in command in text mode","elapsed":12}
```
