# Contributing to OSIRIS JSON

Thank you for considering helping improve the OSIRIS JSON Specification.
We are working on the [v1.1 draft](specification/v1.1/OSIRIS-JSON-v1.1.md).
You can help by pointing out an unclear term, improving an example
or proposing a change to the format. No coding experience is needed.

## Make your first contribution

Read the [Cisco APIC example snapshot](README.md#an-osiris-json-document-at-a-glance)
in your browser. If a detail is unclear, tell us what you saw and
what you expected. A question like this can help us improve the guide.

The group records which devices belong to the pod. The `connections`
list shows a link from each leaf switch to `LAB-SPINE-01`.

| I want to | Where to start |
|---|---|
| Ask a question, share an idea or get help | [GitHub Discussions](https://github.com/orgs/osirisjson/discussions) |
| Report a specific problem or propose a change to the format | [Search or open an issue](https://github.com/osirisjson/osiris/issues) |
| Fix a typo, clarify a paragraph or add an example | [Open a pull request](#open-a-pull-request) |
| Help review a proposal | [Read an open pull request](https://github.com/osirisjson/osiris/pulls) and share what you tried |

Use [approved test data](lexicon/v1.1/README.md#approved-test-data-by-type)
in examples and fixtures. Remove credentials, tokens and identifying
details from screenshots and reports. If you replace an ID, update its
references too.

## Find the right file

| What you want to improve | Where to look |
|---|---|
| How we explain vendor-neutral resources, connections and groups | [OSIRIS JSON Core concepts](specification/v1.1/OSIRIS-JSON-v1.1.md#2-core-concepts) |
| The sample snapshot | [Cisco APIC example in the README](README.md#an-osiris-json-document-at-a-glance) |
| Rules for document structure | [OSIRIS JSON Core schema](schema/v1.1/osiris.schema.json) and [OSIRIS JSON validation rules](specification/v1.1/OSIRIS-JSON-v1.1.md#9-validation) |
| A shared naming rule | [OSIRIS JSON Lexicon Naming conventions](lexicon/v1.1/naming/README.md) and the [OSIRIS JSON Lexicon naming proposal form](https://github.com/osirisjson/osiris/issues/new?template=naming.yml) |
| A resource type, property profile or example | [OSIRIS JSON v1.1 Lexicon](lexicon/v1.1/README.md) and the [OSIRIS JSON network resource guide](lexicon/v1.1/resources/network/README.md) |
| A document, authoring or log record diagnostic | [OSIRIS JSON Diagnostic code guide](lexicon/v1.1/validate/README.md) |
| A Producer log event | [OSIRIS JSON Operational log contract](docs/guidelines/v1.1/OSIRIS-JSON-PRODUCER-LOG-CONTRACT.md) and [OSIRIS JSON log vocabulary](lexicon/v1.1/log/log.json) |
| The reasoning behind a proposal | [OSIRIS JSON Decision Records](docs/decisions/v1.1/README.md) |
| A tool that creates, checks or reads snapshots | [Related projects](README.md#build-on-osiris-json) |

## Open a pull request

A pull request (PR) lets you share a change for review. Small editorial
fixes can go straight to a PR. For changes to requirements or the core
schema, please [open an issue](https://github.com/osirisjson/osiris/issues)
first so we can discuss the impact together.

1. Open the file on GitHub and choose **Edit this file**. GitHub can
   guide you through creating a fork, your own copy of the repository.
   If you prefer working locally, clone your fork and create a branch.
2. Make one focused change and [check it](#check-your-change). Use a
   short commit message such as `docs: explain group membership`.
3. For notable changes, update the relevant [component changelog](CHANGELOG.md#component-changelogs).
   Use the root changelog for project-level highlights.
4. Open a PR using the [pull request template](.github/PULL_REQUEST_TEMPLATE.md).
   Describe what changed, why it helps and what you checked. Link any
   related issue or discussion. Include compatibility considerations
   for existing documents and implementations.

You can open a draft PR for early feedback. We maintain OSIRIS JSON
alongside other commitments, so reviews may take some time. Thank you
for your patience.

## Check your change

### Wording and examples

For a wording fix, preview the Markdown, follow any links you changed
and check that the original meaning is intact.

For a snapshot, match connection endpoints (`source` and `target`) and
group `members` to resource IDs. Group `children` refer to group IDs.

To check the [Cisco APIC example](README.md#an-osiris-json-document-at-a-glance),
copy the JSON block into a temporary file named `apic.json` in the
repository root. From there, run the [OSIRIS JSON SDK](https://github.com/osirisjson/osiris-sdk/blob/main/INSTALL.md)
with the local draft schema.

```sh
osirisjson validate --schema schema/v1.1/osiris.schema.json apic.json
```

The example should report `valid` and `checked against local schema`.
If you also see `V-DOC-005`, the document version is newer than the
SDK’s built-in support. Include the warning and SDK version in your
check results. Leave the temporary file out of your pull request.

### Types and properties

The [OSIRIS JSON Lexicon](lexicon/v1.1/README.md) defines the naming
conventions and property profiles used in the v1.1 draft. For example,
to add a hardware serial number to a device profile, follow these steps.

1. Look up `serial_number` in the [shared properties](lexicon/v1.1/naming/properties.json).
   [Search the source modules](lexicon/v1.1/README.md#find-a-property-in-the-source-modules)
   to see where it already appears.
2. Update the profile and its example together. In
   [devices.json](lexicon/v1.1/resources/network/devices.json), the
   `network.modem` example stores `"TST-MODEM-0001"` as a string.
3. Reuse an existing definition when its meaning and units fit.
   For a new convention, follow the [naming proposal guide](lexicon/v1.1/naming/README.md#contribute-proposing-a-change).
   For a rename, explain how to read older data.
4. [Check the naming schemas and examples](lexicon/v1.1/naming/README.md#check-an-example)
   and include the results in your PR.

Edit the [source modules](lexicon/v1.1/README.md#source-files-and-generated-schemas)
under `lexicon/v1.1/`. The SDK generates the JSON files at the Lexicon
root. You can contribute without generating them locally.

### Lexicon checks and diagnostics

With a development build of the [OSIRIS JSON SDK](https://github.com/osirisjson/osiris-sdk)
that lists `lexicon check` in its help, run both checks from the
repository root.

```sh
osirisjson lexicon check --mode documented lexicon/v1.1
osirisjson lexicon check --mode draft lexicon/v1.1
```

These commands check naming schemas, resource modules and the log
vocabulary. Documented mode flags values that match only a proposal.
Draft mode also accepts the proposed forms. For example, `T-NAM-002`
is a warning to review the mapping.

For a diagnostic change, follow the [registry guide](lexicon/v1.1/validate/README.md).
Use `V-*` for document validation, `T-*` for Lexicon authoring and
`L-*` for individual lines and records in an OSIRIS JSON Producer
operational log.
For example, use `T-LOG-*` for a problem in the vocabulary and
`L-EVT-*` for an OSIRIS JSON Producer record that violates an event rule.

The repository checks all three registries in `validate/` separately
from `osirisjson lexicon check`. Check the identifier, default severity
and meaning of each new code. Only document codes have a `stage`.

On your pull request, look for **OSIRIS JSON SDK validation** under
**Checks**. The [workflow](.github/workflows/schema-lexicon.yml) pins an
OSIRIS JSON SDK revision that can differ from your local build. If the
results differ, include the SDK version and the affected file in your PR.

### Specification and schema proposals

A **normative** change alters the rules. Making an optional field
required, for example, would invalidate some existing documents.

Link the relevant section, explain the effect on existing documents
and tools, and use [MUST, SHOULD and MAY](specification/v1.1/OSIRIS-JSON-v1.1.md#151-normative-keywords)
with their specification meanings. For a validation rule, include
one example that should pass and one that should fail.

Every v1.1 schema, including each Lexicon `properties_schema`, uses
`"$schema": "https://json-schema.org/draft/2020-12/schema"` at its root.
Check the schema against Draft 2020-12, then validate the examples
against the schema. See [source files and generated schemas](lexicon/v1.1/README.md#source-files-and-generated-schemas).

## Working together

AI assistance is welcome. Please review the result, verify claims and
examples, and make sure you can explain the change.

Our [Code of Conduct](CODE_OF_CONDUCT.md) applies in all project spaces.
See [MAINTAINERS.md](MAINTAINERS.md) for contacts and the
[community guide](https://docs.osirisjson.org/community/contributing/)
for how we review specification changes.

By contributing, you agree to share your work under the [repository license](LICENSE).
