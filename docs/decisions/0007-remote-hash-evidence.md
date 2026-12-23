# ADR 0007 · Treat unofficial Google Photos hash matches as candidates

Status: Proposed
Date: 2026-12-17

## Context

[ADR 0006](0006-discovery-and-upload.md) separates discovery from uploads. The [source review](../research/google-photos-hash-matching.md) found a private Photos web lookup that takes file digests. The clients depend on browser sessions and cannot establish complete coverage. A hit lacks evidence about ownership and the quality of the current copy. The [22 December policy review](../research/google-photos-policy.md) found an express permission requirement for undocumented APIs. No such permission or service limits were established for this method.

## Decision

Propose excluding the private lookup from v0.1. Keep the scanner and account-scoped receipts on SHA-256. Add no browser credential handling or second digest to the worker. Any future lookup belongs behind a separate [provider capability](0004-providers.md).

| Proposed release choice | Recommendation |
| --- | --- |
| Strict planning and dry run | Proceed with holding unknowns. Skip a prior receipt or a verified usable match under the existing rules. |
| Strict upload based on a hash miss | Do not allow. Neither the web lookup nor an empty app-created inventory proves absence. |
| Explicit upload of unseen items through the official API | Defer approval pending [issue #3](https://github.com/justinjoyn/pixera/issues/3) and verification of current policy. Assess user-started imports and recurring uploads separately. If approved, require informed consent covering full transfer costs, duplicates, possible quality or storage changes and reappearance of binned media. Failed requests and uncertain commits cannot trigger this mode. |

This proposal records the discovery recommendation for [issue #4](https://github.com/justinjoyn/pixera/issues/4). The production release decision remains open.

## Alternatives considered

- Port the web client into the scheduled worker. This would depend on sensitive session credentials, mutable account selection and an undocumented protocol.
- Collect candidates through a browser-assisted report. This could isolate sessions from the worker but leaves policy, identity, freshness and coverage unresolved.
- Compare a local export with the selected folder. This can identify exact historical matches without remote access. An incomplete or stale export cannot establish current absence.

## Consequences

A first strict scan may hold every new item. The [upload trials](../research/google-photos-integration.md#live-results) demonstrated reuse after full transfer. They provide no bandwidth-saving remote lookup. A repeat scan can still avoid sending bytes for existing account-specific receipts.

Revisit if a permitted method supports safe authentication, verifiable ownership and current quality, and documented scope. Require separate evidence for positive and negative claims. Passing known examples alone cannot certify every future miss.
