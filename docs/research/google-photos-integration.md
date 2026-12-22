# Google Photos integration evidence

**16 December 2026 · Partial live validation for [Sync](../features/sync.md).** Google returned the same media ID to two independent OAuth projects after both transferred identical bytes. Only the first project could then read that item. The second project's HTTP 404 illustrates why a failed lookup cannot prove absence.

[Live results](#live-results) · [Recovery and integrity](#recovery-and-integrity) · [Open questions](#open-questions) · [Release tracker](https://github.com/justinjoyn/pixera/issues/2)

## What the sources establish

| Evidence | Implication |
| --- | --- |
| [Library API access](https://developers.google.com/photos/library/guides/get-started-library) and [2025 changes](https://developers.google.com/photos/support/updates) restrict Library API reads to app-created content. | An empty result cannot prove that a camera file was never imported through a phone or browser. |
| [Upload guide](https://developers.google.com/photos/library/guides/upload-media) describes same-byte identity, byte transfer followed by media creation, and serial creation batches of up to 50 items per account. | Deduplication after transfer does not save upload bandwidth. Check cross-app outcomes before offering an opt-in fallback. |
| [Resumable uploads](https://developers.google.com/photos/library/guides/resumable-uploads) support recovery of interrupted transfers. | Test session expiry separately from ambiguous media creation. |
| [OAuth guidance](https://developers.google.com/identity/protocols/oauth2) and [Photos authorisation](https://developers.google.com/photos/overview/authorization) describe consent and scopes. | External OAuth projects in Testing can have seven-day refresh tokens for Photos access. Verify unattended operation. |
| [Google Photos Toolkit v3.3.0 source](https://github.com/xob0t/Google-Photos-Toolkit/blob/v3.3.0/src/api/api.ts) implements `getRemoteMatchesByHash`. | The [17 December source review](google-photos-hash-matching.md) identifies the intended SHA-1 encoding and checks parser fixtures. Live coverage and negative semantics remain unverified. |

[Google Photos Web Client](https://github.com/xob0t/google_photos_web_client) is another unofficial lead. No parity or support guarantee is assumed. Review [provider policy](https://developers.google.com/photos/support/api-policy), licences, authentication risks and maintenance costs before considering any optional adapter. Do not ask operators to export browser credentials. No unofficial integration is enabled by this design.

## Live results

The operator supplied local command results, UI observations and download comparisons for [issue #3](https://github.com/justinjoyn/pixera/issues/3). These are single-account observations from 16 December 2026. Revalidate when scopes, clients or provider behaviour change.

### Method and limits

- One dedicated test account, disposable synthetic fixtures, two Desktop OAuth clients in separate Google Cloud projects (A and B), the Photos website and Android backup. The operator ran the [Go experiment](../../experiments/google-photos/README.md) in Ubuntu on WSL. [Experiment source](https://github.com/justinjoyn/pixera/tree/68fd45c85c739fb83f5d571f22a33a03bb71415a/experiments/google-photos) identifies the harness. The exact live binary build, Go toolchain, browser, Android app and ExifTool versions were not recorded. The recompression log identified FFmpeg 8.0.1-3ubuntu2.
- One trial per row. D01 used two submissions, D04 used one per project, and the rename controls reused earlier fixtures. Other rows used one tool submission after the stated preparation. The baseline JPEGs were 800 × 600 unless specified. The anticipated outcome for identical active content was no extra visible copy. Changed bytes, Storage Saver and bin handling were separate questions.
- **Bytes** are media bytes read by the tool's HTTP client, excluding protocol overhead and external imports. Every completed submission consumed the full fixture, even when Google reused an ID. A read check sent zero media bytes. No trial established a way to skip transfer before upload.
- All completed creation calls returned HTTP 200 and a media ID. The read column reports subsequent Library API lookups using that ID. The operator compared locally hashed media IDs. Acknowledgement, API readability, visible copy count and downloaded byte identity are separate observations. No account identifiers, hashes, signed URLs, screenshots or raw receipts are required to reproduce the comparisons.

### Duplicate and variant trials

| Case and first import | Bytes submitted by the tool | Read | Observed outcome |
| --- | ---: | --- | --- |
| D01 · A twice | 2 × 48,950 | 200 | Both responses returned the same ID and creation time. One visible JPEG after both submissions. |
| D02 · Web then A | 47,441 | 404 | One visible copy before and after. The earlier creation time and web attribution remained. Reads still failed after a successful token refresh. |
| D03 · Android then A | 47,770 | 404 | The visible item retained Android attribution, Original quality, filename and an earlier timestamp. Consistent with reuse. The phone-side hash and a separate final count for D03 were not recorded. |
| D04 · B then A | 2 × 50,597 | B 200, A 404, B 200 | One visible copy. Both projects received the same ID and creation time. B retained read access after A's submission. |
| D05 · Renamed JPEG after intended web import | 46,422 | 200 | **Inconclusive.** Local hashes matched. Only the new name was visible and the returned time was close to submission. The original web item was not independently established before the second step. |
| D05-B (F05) · Renamed D01 via A | 48,950 | 200 for both receipts | Same ID and timestamp as D01. The returned name differed from the submitted rename and still matched D01 on recheck. |
| D05-C (F06) · Renamed D02 via A | 47,441 | 404 for both receipts | Same ID and timestamp as D02's earlier response. The UI retained the original filename and web attribution. One item was confirmed before this control. There was no independent final recount. |
| D06 · Web JPEG then EXIF edit | 48,237 | 200 | Two visible items with the same name and dimensions. Adding capture time and offset changed the file hash. Each item displayed its own date. |
| D07 · Web JPEG then recompression | 8,861 | 200 | Two visible items with the same name and dimensions. FFmpeg re-encoded the second at quality setting 18. Both were labelled Original quality despite sizes of 47.7 and 8.9 kB. |
| D08 · Web MP4 then A | 10,628,587 | 404 twice | One playable 10-second H.264/AAC video, 1920 × 1080. Original filename, browser attribution and capture instant remained. |
| D09 · Web Storage Saver then original via A | 1,318,765 | 404 | One visible item after submission. Its displayed resolution changed from 16 MP to 24 MP. The final download matched the source byte for byte. |
| D10 · Web item moved to bin before A's submission | 49,678 | 200 | The operator observed the photo in both the library and the bin. A could read the acknowledged item. No paired original and new IDs were established. |

### What changed in the library

**D09 — Storage Saver.** The web UI first showed 4898 × 3265 and Storage Saver. After the original 6000 × 4000 JPEG was submitted, the same web item URL showed 6000 × 4000 and Original quality. Browser attribution and displayed time remained unchanged. The final download had the same SHA-256 as the local original. This is consistent with an upgrade in place. There was no setting-only control or intermediate download to isolate the contribution of the quality setting, processing delay and API submission. The effect on billed storage was not measured.

**D10 — Bin.** The trial started with a browser upload and a deliberate move to the bin. The API returned a time near the second upload and a readable item. The original and bin views shared a web identifier. The operator's report of simultaneous visibility establishes a risk of reappearance. It does not establish whether Google created a distinct asset or how it handles all binned items. A first scan may lack any receipt for an earlier removal.

**Timestamps.** In D06 the tool submitted a JPEG with EXIF capture time 5 April 2025, 08:34:05 at UTC+05:30. The API returned 03:04:05 UTC and the UI displayed 08:34 at the embedded offset. In D08 the MP4 timestamp and API both gave 15 June 2025, 12:30 UTC. The UI displayed 13:30 at UTC+01:00. These represent the same instants. Creation time alone cannot identify an asset or reliably date an upload.

## Recovery and integrity

### Live OAuth and R01

The operator completed both consent flows and an immediate forced refresh for A. The harness requested OpenID and email for account verification, append-only Photos access and app-created read access. A mistyped confirmation email stopped an attempt before transfer. This tested the local guard. No cross-account live request was made.

R01 used a fresh 60-second H.264/AAC MP4 first submitted through A. The aim was to resume at Google's acknowledged offset after a controlled pause between chunks, with one local receipt and no repeated media bytes.

| Stage | Observed evidence |
| --- | --- |
| Pause | The first process submitted 8,388,608 bytes, received HTTP 200 and left a private checkpoint with mode 0600. |
| Restart | A new invocation queried the active session and resumed at 8,388,608. It submitted 52,708,661 more bytes. The sum equals the 61,097,269-byte source. |
| Creation | Google acknowledged creation with the original name and 20 August 2025, 14:45 UTC. The initial response omitted video readiness. The tool cleared the checkpoint. |
| Verification | A later read returned HTTP 200, the same ID, 1920 × 1080 and READY. The UI showed 61.1 MB at Original quality. The downloaded MP4 matched the source SHA-256. The exact processing duration and end-to-end playback were not recorded. |

This demonstrates a clean stop and restart in one session. It leaves sudden network loss, session expiry and an ambiguous remote commit as separate cases.

### Offline evidence

Local tests with Go 1.26.12 and a fake HTTP transport simulated a 9 MiB transfer split into 8 MiB and 1 MiB. A lost creation response held the job and prevented another create. Tests also exercised invalid callbacks, refresh and revocation, account mismatch, changed fixtures, expired sessions, HTTP 401/429/503, individual item rejection, video states and redaction. These checks describe harness behaviour only.

## Implications for Sync

[ADR 0006](../decisions/0006-discovery-and-upload.md) remains in force. Strict mode holds unknown candidates. A 404, an empty app-created list or an absent local receipt cannot establish that a library lacks an item. D04 gives a direct counterexample. Preserve acknowledgements by destination and content across renames and restarts. Do not retry creation on a failed verification read or claim current coverage from a receipt.

A narrower opt-in mode remains under consideration. Warn about full transfers, separate metadata or recompressed variants, possible quality and storage changes, and the possibility of reintroducing binned content. The trial provides no guarantee of universal deduplication, original fidelity or protection against reappearance. No production mode has been approved by these experiments.

## Open questions

[Issue #3](https://github.com/justinjoyn/pixera/issues/3) tracks replication and remaining live validation. Priorities include independent repeat fixtures, resolving D05, a D09 control, D10 identity evidence, HEIC, supported RAW and MOV, session and token expiry, and revoked access. Keep live work explicitly authorised, limited to dedicated test accounts and separate from CI.

[Issue #4](https://github.com/justinjoyn/pixera/issues/4) tracks discovery coverage and the decision on each mode. Any permitted method needs positive and negative controls across ownership, scope, freshness and failure conditions. [Proposed ADR 0007](../decisions/0007-remote-hash-evidence.md) records the recommendation pending validation.
