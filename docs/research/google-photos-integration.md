# Google Photos integration evidence

**Reviewed 16 December 2026 · Live validation pending.** This records provider evidence for [Sync](../features/sync.md). No personal library was tested. Recheck when provider behaviour, scopes or integration dependencies change.

## What the sources establish

| Evidence | Implication |
| --- | --- |
| [Library API access](https://developers.google.com/photos/library/guides/get-started-library) and [2025 changes](https://developers.google.com/photos/support/updates) limit library-wide access to app-created media. | An empty result cannot prove that a camera file was never imported through a phone or browser. |
| [Upload guide](https://developers.google.com/photos/library/guides/upload-media) describes same-byte identity, byte transfer followed by media creation, and serial creation batches of up to 50 items per account. | Deduplication after transfer does not save upload bandwidth. Check cross-app outcomes before offering an opt-in fallback. |
| [Resumable uploads](https://developers.google.com/photos/library/guides/resumable-uploads) support recovery of interrupted transfers. | Test session expiry separately from ambiguous media creation. |
| [OAuth guidance](https://developers.google.com/identity/protocols/oauth2) and [Photos authorisation](https://developers.google.com/photos/overview/authorization) describe consent and scopes. | External OAuth projects in Testing can have seven-day refresh tokens for Photos access. Verify unattended operation. |
| [Google Photos Toolkit v3.3.0 source](https://github.com/xob0t/Google-Photos-Toolkit/blob/v3.3.0/src/api/api.ts) implements `getRemoteMatchesByHash`. | Source inspection confirms a method exists. The input encoding, result coverage and reliability of a negative remain unverified. |

[Google Photos Web Client](https://github.com/xob0t/google_photos_web_client) is another unofficial lead. No parity or support guarantee is assumed. Review [provider policy](https://developers.google.com/photos/support/api-policy), licences, authentication risks and maintenance costs before considering any optional adapter. Do not ask operators to export browser credentials. No unofficial integration is enabled by this design.

## Experiment status · 16 December 2026

The [standalone Go tool and trial matrix](../../experiments/google-photos/README.md) cover [issue #3](https://github.com/justinjoyn/pixera/issues/3). The production feasibility decision in [issue #4](https://github.com/justinjoyn/pixera/issues/4) remains blocked on live evidence.

**Offline observations.** Local tests with Go 1.26.12 and a fake HTTP transport exercised a 9 MiB synthetic upload. The mock accepted 8 MiB before interruption and 1 MiB after an offset query. A lost creation response left the job held across subsequent attempts. Mock tests also exercised quota and service errors, expiry, account mismatch and video processing states. These outcomes describe the harness only.

**Live trials outstanding.** OAuth consent, refresh longevity and revocation, actual session recovery, web, mobile and independent app imports, media fidelity, capture times, video readiness and visible duplicate counts remain untested. Record dated trials with the guide's reporting template. Never infer server behaviour from the mock.

## Experiment plan

Use a dedicated account and disposable fixtures. Record date, client version, account setup without identifiers, sample type, expected and observed outcomes, repeat count and any limitations. Keep credentials, real photos and private identifiers out of the repository.

1. Upload identical bytes through Pixera twice and then test separate fixtures first imported by web, mobile and another app. Compare visible item counts and available IDs before and after. Distinguish a skipped transfer from a server-side duplicate.
2. Compare small JPEG, HEIC, supported RAW and MOV/MP4 files. Check timestamps with offsets, filename preservation, processing state and the effect of metadata-only edits or Storage Saver variants.
3. Validate any permitted discovery method with known positive and negative controls. Include archived, shared, binned and wrong-account items, malformed results, interrupted pagination and throttling. A negative with unknown coverage stays unknown.
4. Interrupt a large upload and simulate a lost creation response. Check recovery after restart, revoked access, refresh-token expiry and partial batches.
5. Publish sanitised outcomes and limitations here. Link a new [decision record](../decisions/README.md) and update the feature specification if supported behaviour changes.

**Current conclusion.** Official uploads are documented. Pixera has yet to demonstrate cross-app duplicate handling or reliable pre-upload absence checks. See [ADR 0006](../decisions/0006-discovery-and-upload.md).
