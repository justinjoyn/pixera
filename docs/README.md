# Pixera documentation

Start with the [project overview](../README.md). Each question below has one primary document. Link to it when the same information matters elsewhere.

| Question | Authoritative document |
| --- | --- |
| Who is Pixera for and what should it protect? | [Vision](VISION.md) |
| What is planned, and in what order? | [Roadmap](ROADMAP.md) |
| What behaviour should a feature provide? | [Sync](features/sync.md), [deduplication](features/deduplication.md), [metadata](features/metadata.md), [reconciliation](features/reconciliation.md) |
| How do components fit together? | [Architecture](ARCHITECTURE.md) |
| Why was a technical choice made? | [Decision records](decisions/README.md) |
| What evidence supports Google Photos integration? | [Upload trials](research/google-photos-integration.md), [remote hash matching](research/google-photos-hash-matching.md) and [policy review](research/google-photos-policy.md) |
| How do I test the Google Photos assumptions? | [Standalone experiment and local setup](../experiments/google-photos/README.md) |
| How will I run it? | [Installation](guides/installation.md) and [configuration](guides/configuration.md) |
| How do I contribute? | [Development](guides/development.md), [contributor rules](../CONTRIBUTING.md) and [agent instructions](../AGENTS.md) |
| What shipped? | [Changelog](../CHANGELOG.md) |

## Reading status labels

**Proposed** describes a possible direction. **Planned** records intended scope. **Implemented** means the behaviour is on main and has been tested. **Released** requires a published version. An accepted design decision does not imply working software. Research records distinguish documentation, source inspection and live tests.

Use [GitHub issues](https://github.com/justinjoyn/pixera/issues) for tasks and open questions. Keep lasting conclusions here. Follow the [maintenance rules](../CONTRIBUTING.md) when a decision, release or experiment changes the answer.
