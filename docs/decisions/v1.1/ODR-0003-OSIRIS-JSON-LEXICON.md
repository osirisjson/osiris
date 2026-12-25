# ODR-0003 The OSIRIS JSON Lexicon<!-- omit in toc -->

| Field | Value |
|---|---|
| Authors | Tia Zanella [@skhell](https://github.com/skhell) |
| Revision | `1.0.0` |
| Creation date | 22 December 2026 |
| Last revision date | 25 December 2026 |
| Status | Accepted |
| Record ID | `ODR-0003` |
| OSIRIS JSON Target Specification | [OSIRIS JSON v1.1 working draft](../../../specification/v1.1/OSIRIS-JSON-v1.1.md) |
| OSIRIS JSON Target Core schema | [OSIRIS JSON v1.1 draft schema](../../../schema/v1.1/osiris.schema.json) |
| OSIRIS JSON Specification baseline | [OSIRIS JSON v1.0](../../../specification/v1.0/OSIRIS-JSON-v1.0.md) |
| OSIRIS JSON Core schema | [OSIRIS JSON v1.0 schema](../../../schema/v1.0/osiris.schema.json) |
| License | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) |

We adopt **The OSIRIS JSON Lexicon** as the collective name for the shared
vocabularies, taxonomies, naming conventions, property profiles and
registries maintained by the OSIRIS JSON community.

We record this decision in accordance with our decision-record process.
Implementation and publication follow separately.

## Table of Contents<!-- omit in toc -->

- [1. Problem and evidence](#1-problem-and-evidence)
- [2. Decision and scope](#2-decision-and-scope)
- [3. Specification and validation](#3-specification-and-validation)
- [4. Draft types and publication](#4-draft-types-and-publication)
- [5. Repository and SDK migration](#5-repository-and-sdk-migration)

## 1. Problem and evidence

For example, the resource taxonomy classifies a network router as
`network.router`. A property profile explains how to represent its
`serial_number`. An operational log entry describes what happened when
an [OSIRIS JSON Producer](https://github.com/osirisjson/osiris-producers)
exported it. Calling all three a taxonomy makes it hard to tell which
rules apply to the document and which apply to the software that
produced it.

Keeping *taxonomy* as the collective name would preserve the current
paths but leave that ambiguity in place. Replacing every occurrence
would lose a useful term for classification and change identifiers that
SDK tooling already recognizes.

## 2. Decision and scope

**The OSIRIS JSON Lexicon** is the versioned collection of terms,
definitions, naming conventions and property profiles used to describe
infrastructure in OSIRIS JSON. It also hosts the vocabularies of
associated contracts for producer logging and validation diagnostics.

We use **The OSIRIS JSON Lexicon for OSIRIS JSON v1.1** as the reference
title. We use **the OSIRIS JSON Lexicon** in context and **taxonomy**
for classification.

| Component | What it describes | Where the rules come from |
|---|---|---|
| Resource taxonomy | Standard resource types and their meanings | [Chapter 7](../../../specification/v1.1/OSIRIS-JSON-v1.1.md#7-resource-type-taxonomy) |
| Connection and group vocabularies | Relationships and collections | [Section 5.2](../../../specification/v1.1/OSIRIS-JSON-v1.1.md#52-connection-types) and [Section 6.2](../../../specification/v1.1/OSIRIS-JSON-v1.1.md#62-group-types) |
| Naming conventions and property profiles | Type spelling, common keys, value shapes and units | The specification and core schema define requirements. Profiles provide guidance. |
| Operational log vocabulary | OSIRIS JSON Producer events, attributes and severity | The [OSIRIS JSON Producer log contract](../../guidelines/v1.1/OSIRIS-JSON-PRODUCER-LOG-CONTRACT.md) governs log records and has its own version. |
| [Diagnostic registries](../../../lexicon/v1.1/validate/README.md) | Document, Lexicon authoring and log record diagnostics | [Chapter 9](../../../specification/v1.1/OSIRIS-JSON-v1.1.md#9-validation) defines document checks. The Lexicon defines authoring and log record codes. |

A registry indexes definitions for lookup. Hosting a registry or
vocabulary in the Lexicon gives it no additional authority over OSIRIS
JSON documents. Log records and diagnostic reports remain separate from
OSIRIS JSON snapshot documents.

## 3. Specification and validation

We introduce The OSIRIS JSON Lexicon in the OSIRIS JSON Specification
v1.1. We **MAY** reorganize the existing resource type taxonomy and
related sections as the OSIRIS JSON Specification v1.1 evolves.

> [!NOTE]
> The absence of a type or property from the OSIRIS JSON Lexicon
> **MUST NOT** by itself make an OSIRIS JSON document non-conformant.
> OSIRIS JSON Consumers **MUST NOT** require access to a remote Lexicon
> service to process a document. OSIRIS JSON Consumers **MAY** use the
> Lexicon for type recognition and property profile checks during Level
> 3 domain validation.

Level 1 structural checks and Level 2 semantic checks still apply as
specified. For example, an unrecognized type can satisfy the type
grammar. An identifier such as `network..router` violates that grammar
regardless of any registry entry. The identifier `network.routers`
satisfies the grammar but does not follow the recommended singular
naming convention. A diagnostic code can describe a failure at any
level. Looking up its description does not determine conformance.

## 4. Draft types and publication

The released specification determines which types are standard for that
version. Contributors **MAY** propose types in source modules before
their inclusion in the specification. A successful SDK source check does
not approve a type.

Before publication, we **MUST** reconcile the standard resource type
definitions in the specification, the informative resource type registry
and the generated machine-readable registry by (`kind`, `type`).

We **MUST** resolve missing or extra entries and conflicting definitions
and review legacy identifiers separately under [ODR-0001](ODR-0001-RESOURCE-TYPE-RECONCILIATION.md).

An entry's review status is distinct from its lifecycle. A missing entry
does not deprecate an identifier or authorize an OSIRIS JSON Consumer
to rewrite it.

## 5. Repository and SDK migration

We move the v1.1 sources from `taxonomy/v1.1/` to `lexicon/v1.1/` at the
same depth. We keep the relative OSIRIS JSON Core Schema path to `../../schema/v1.1/osiris.schema.json`.
We update active links, examples and module descriptions and preserve
the v1.0 baseline and the historical rationale in earlier decisions.

We keep the existing contract identifiers and the planned schema
filenames that will be generated by the [OSIRIS JSON SDK](https://github.com/osirisjson/osiris-sdk)
`osiris.lexicon.schema.json`, `osiris.properties.schema.json` and
`osiris.log.schema.json`. The last validates an individual operational
record as proposed in [ODR-0002](ODR-0002-OPERATIONAL-LOG-CONTRACT.md).
We reserve `osiris.lexicon.schema.json` for a future collection manifest
if needed. This decision introduces no manifest or new generation format.

We maintain definitions in subdirectories and reserve root JSON files
for outputs generated by the OSIRIS JSON SDK. We leave the `registry.json`
prototype and the `resources.json`, `connections.json` and `groups.json`
placeholders out of the release until the OSIRIS JSON SDK can generate
them from reviewed sources.

We rename the draft OSIRIS JSON SDK command `osirisjson taxonomy check`
to `osirisjson lexicon check` for offline source checks. The checker
reads `resources/<family>/*.json`, `naming/*.json` and `log/log.json`.
We **MUST** document this scope in OSIRIS JSON SDK CLI help.

We keep three [diagnostic registries](../../../lexicon/v1.1/validate/README.md)
because the checks apply to different inputs. Only `V-*` diagnostics
apply to OSIRIS JSON documents. Lexicon authors use `T-*` for source
files, including the operational log vocabulary. An OSIRIS JSON Producer
emitted log records use `L-*`. Repository CI checks the three registries
separately from the SDK source checker.

The SDK command `osirisjson lexicon generate` derives the operational
log schema with the other Lexicon outputs. Its `--check` option detects
drift. The planned `osirisjson log validate` command checks records
against the declared log contract version.

We verify the directory move with the same SDK build and source contents
on both paths and compare exit status and diagnostics after normalizing
the root path. We check JSON syntax and relative links separately and
record the source revision and SDK build used to generate release
artifacts.
