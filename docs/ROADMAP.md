# Product roadmap

The sequence below expresses priorities and dependencies. Only Sync has a defined release target. The order of later work can change as the evidence improves.

| Stage | Status | Outcome and dependency |
| --- | --- | --- |
| Google Photos feasibility | In progress | [Initial live trials](research/google-photos-integration.md#live-results) cover duplicate submissions and resumable transfers. The [web hash review](research/google-photos-hash-matching.md) found no reliable absence check. The [mode decision](https://github.com/justinjoyn/pixera/issues/4) remains open. |
| v0.1 · [Sync](features/sync.md) | Planned | A self-hosted, scheduled camera-folder uploader with a dry run, receipts, safe retries and explicit limits. [Tracking issue #1](https://github.com/justinjoyn/pixera/issues/1). |
| Cross-library inventory | Proposed | Extend the local catalogue to represent remote observations with provenance, owner, scope and freshness. |
| [Duplicate review](features/deduplication.md) | Proposed | Use the inventory to identify exact copies and separately group similar media for review. |
| [Timeline repair](features/metadata.md) | Proposed | Compare capture evidence and preview corrections separately for each copy. |
| [Reconciliation](features/reconciliation.md) | Proposed | Report coverage gaps and propose repairs using validated provider capabilities. |
| Assisted culling | Proposed | Help users choose among bursts or low-quality captures after review and preservation safeguards exist. |
| Management dashboard | Proposed | Bring job health, evidence and approvals together as feature workflows mature. |

## Release decisions

The first decision is whether pre-upload absence can be reliably established. If it cannot, strict mode may hold all unseen files. A narrower upload mode needs cross-application test evidence and explicit operator consent. Record the scope actually delivered in the [changelog](../CHANGELOG.md).

Update this page when scope, dependencies or milestone status change. Keep task progress in the linked issues and add release links when versions ship.
