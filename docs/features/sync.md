# Pixera Sync

**Status — Planned for v0.1.** [Issue #1](https://github.com/justinjoyn/pixera/issues/1) tracks implementation. The [research record](../research/google-photos-integration.md) explains the unresolved discovery requirement.

## User workflow

An operator selects one mounted camera folder, authorises one destination account and previews the initial scan. After reviewing the report they enable one-way uploads and a schedule. Future camera imports enter the same process automatically. Mobile backups outside this tree carry on independently.

### Scan and identify

1. Validate configuration, destination identity and source availability. Report missing mounts and unreadable subtrees as incomplete. Never infer deletions from a scan.
2. Recursively inspect regular files within the selected root. Exclude temporary files, thumbnails, `@eaDir`, sidecars and symlinks by default. Report unsupported formats and sizes. Distinguish an unsupported file from a failed upload.
3. Defer files still being copied. Stream SHA-256 for new or changed content. Recheck stability before committing an upload. Cache unchanged observations and support explicit revalidation.
4. Group exact copies by content and destination. A renamed copy of a successful import needs no new upload. Changed bytes under a reused name need a new decision.

### Decide what to upload

Apply these rules in order. Every report should explain the decision for each candidate.

| Evidence | Default action |
| --- | --- |
| Previous successful receipt for these bytes and account | Skip as previously uploaded. Current cloud presence remains unverified. |
| Uncertain previous create outcome | Try safe reconciliation or hold for review. |
| Verified usable remote match | Record the evidence and skip without sending media bytes. |
| Absence confirmed by validated discovery covering the target library | Queue a stable, eligible file. |
| No discovery, stale or partial results, unresolved ownership, lookup failure or ambiguous match | Hold as unknown and explain why. |

**Strict mode may hold every new file** if the provider lacks reliable discovery. Absence from Pixera's catalogue or its app-created media list is insufficient. A separate mode may allow uploading unknown items only after cross-app tests support same-byte deduplication and the operator explicitly accepts extra bandwidth and possible duplicates. Authentication errors, failed requests and uncertain commits must never silently trigger fallback.

The [live trials](../research/google-photos-integration.md#live-results) show why the preview must explain the limits of a receipt. An acknowledged item can return HTTP 404 to the submitting client. Keep the receipt, report current accessibility as unknown and never schedule another upload solely because of that response. Track verified byte identity separately from the displayed quality label.

Before any opt-in transfer, explain that submitting an original may affect an existing Storage Saver item and storage use. A file previously moved to the bin may reappear in the library, particularly on a first scan with no receipt. Treat known intentional removals as a reason to hold. A lower-quality or visually similar copy alone cannot establish coverage of the original.

The [remote hash review](../research/google-photos-hash-matching.md) found no supported way to establish absence with the website lookup. A web hash hit alone leaves ownership, availability and original quality unresolved. The [proposed decision](../decisions/0007-remote-hash-evidence.md) keeps this lookup out of v0.1.

The [policy review](../research/google-photos-policy.md) identifies personal imports through the official API as a candidate for further validation. Production uploads remain on hold. Authorising one import must never implicitly enable future scheduled transfers.

### Transfer and recover

- A dry run may perform authorised reads. It must send zero media bytes, create no remote items and leave no jobs eligible for automatic upload.
- Stream original bytes and filename. Never transcode or edit metadata. Check capture-time behaviour on representative media.
- Use resumable transfers for large media, bounded concurrency and serial per-account creation batches. Inspect each result, including partial success. Keep processing videos separate from ready items.
- On retryable failures preserve progress and back off with limits. Stop for authentication or quota intervention where needed. Recover safely after restart. Prevent concurrent runs for the same destination.
- Report scanned, skipped, matched, held, pending, uploaded, processing and failed counts, bytes transferred, incomplete scans and next steps. Expose last and next scheduled times.

## Acceptance examples

| Scenario | Expected result |
| --- | --- |
| One verified existing photo and one confirmed missing video | Only the video transfers. Its processing outcome stays visible. |
| Same file renamed after restart | Zero repeat transfer for the recorded account. |
| A second account uses the same directory in a separate deployment | No success inferred from the first account. |
| Local file removed or cloud item intentionally binned | No propagated deletion or automatic restoration from an existing receipt. |
| Acknowledged creation followed by HTTP 404 | Retain the receipt, report verification unavailable and send no further bytes for that account and content. |
| Lost response after creation | No blind retry and no false success. |
| NAS disconnects mid-scan | Report incomplete coverage, preserve receipts and retry safely. |

No reverse sync, album edits, original-file changes, culling or destructive operations belong in this release. See [architecture](../ARCHITECTURE.md) and [configuration](../guides/configuration.md).
