# Can Pixera check Google Photos by file hash?

**17 December 2026 · Source review and offline checks for [issue #4](https://github.com/justinjoyn/pixera/issues/4).** The lookup is technically plausible as a source of candidates. Neither reviewed client establishes a supported way to make that request with Pixera's existing OAuth credentials or to prove a file is absent. [Proposed ADR 0007](../decisions/0007-remote-hash-evidence.md) describes the consequences for v0.1.

## How the lookup works

1. **The caller hashes the original file.** The [Toolkit maintainer's example, 20 October 2024](https://github.com/xob0t/Google-Photos-Toolkit/issues/36#issuecomment-2424657275) uses standard padded Base64 of the raw 20-byte SHA-1 digest of the entire file. Encoding the printable hex string gives a different value. The lookup method accepts strings and does no hashing or format validation itself. Keep Pixera's SHA-256 identity independent.
2. **The userscript queries the signed-in Photos website.** [Toolkit 3.3.2](https://github.com/xob0t/Google-Photos-Toolkit/blob/34c8dbad4c16de839856b2c210528268a17c195c/src/api/api.ts#L285-L299) passes a list of hashes to the undocumented web RPC `swbisb` with two fixed numeric parameters whose meanings are unspecified. [Version 3.3.0](https://github.com/xob0t/Google-Photos-Toolkit/blob/v3.3.0/src/api/api.ts#L171-L185) used the same call. A list permits a batch of candidates without sending the files. Neither version documents a safe batch size, quota or pagination contract.
3. **The client decodes returned rows.** The [parser](https://github.com/xob0t/Google-Photos-Toolkit/blob/34c8dbad4c16de839856b2c210528268a17c195c/src/api/parser.ts#L350-L368) reads an echoed hash, media key, thumbnail, dimensions, timestamps, timezone offset, deduplication key and sometimes duration and camera information. The hash and deduplication key are separate fields. The [type](https://github.com/xob0t/Google-Photos-Toolkit/blob/34c8dbad4c16de839856b2c210528268a17c195c/src/types/index.ts#L216-L228) makes the fields optional. It has no explicit ownership, bin, archive, original-quality or coverage guarantee. Do not assume web keys are Library API IDs.
4. **Thumbnail similarity is separate.** The [similarity filter](https://github.com/xob0t/Google-Photos-Toolkit/blob/34c8dbad4c16de839856b2c210528268a17c195c/src/filters.ts#L247-L315) compares neighbouring pixel brightness in resized images and uses Hamming distance. Its perceptual hash is unrelated to the input for this RPC. A similar thumbnail cannot prove original-file coverage.

### What was verified offline

The [Toolkit parser test](https://github.com/xob0t/Google-Photos-Toolkit/blob/34c8dbad4c16de839856b2c210528268a17c195c/tests/parser.test.ts#L630-L662) checks four positive rows. All four hash fields in its [fixture](https://github.com/xob0t/Google-Photos-Toolkit/blob/34c8dbad4c16de839856b2c210528268a17c195c/tests/fixtures/parser/swbisb.json) round-tripped through strict standard Base64, each as 28 characters decoding to 20 bytes. The fixture includes characters from the standard alphabet. Python's hashlib and OpenSSL agreed on this synthetic input without a trailing newline.

```sh
printf abc | openssl dgst -sha1 -binary | openssl base64 -A
# qZk+NkcGgWq6PiVxeFDCbJzQ2J0=
```

The [Python client's example](https://github.com/xob0t/google_photos_web_client/blob/3ad4336b7c28b0562a473291b3eb0226ec82cd76/tests/client_test.py#L304-L311) instead supplies 27 characters and prints the result. Adding padding locally yields 20 bytes. There is no assertion that the server accepted the unpadded spelling. Its [payload](https://github.com/xob0t/google_photos_web_client/blob/3ad4336b7c28b0562a473291b3eb0226ec82cd76/gpwc/payloads.py#L85-L100) and [result model](https://github.com/xob0t/google_photos_web_client/blob/3ad4336b7c28b0562a473291b3eb0226ec82cd76/gpwc/parser.py#L137-L164) agree with the Toolkit. Both projects share an author. Agreement on the wire format does not independently validate server behaviour.

These checks establish the maintainer's intended representation and the shape of sample responses. No private RPC was called. The reviewed fixtures do not pair known original files with live results, prove how Google indexes media or establish a false-negative rate. SHA-1 is unsuitable as proof of identity. Treat even a correctly encoded hit as a lead.

## Why an empty response is unsafe

The [Toolkit transport](https://github.com/xob0t/Google-Photos-Toolkit/blob/34c8dbad4c16de839856b2c210528268a17c195c/src/api/api.ts#L144-L225) rejects many malformed envelopes and HTTP errors. For a payload that reaches the [parser](https://github.com/xob0t/Google-Photos-Toolkit/blob/34c8dbad4c16de839856b2c210528268a17c195c/src/api/parser.ts#L366-L368), however, `[null]` and `[[]]` both map to an empty match list. The [dispatcher](https://github.com/xob0t/Google-Photos-Toolkit/blob/34c8dbad4c16de839856b2c210528268a17c195c/src/api/parser.ts#L404-L412) can also return null. The [Python dispatcher](https://github.com/xob0t/google_photos_web_client/blob/3ad4336b7c28b0562a473291b3eb0226ec82cd76/gpwc/parser.py#L628-L633) defaults a missing first element to an empty list. Partial rows can lack a key. The positive fixture tests do not cover these cases.

For example, if a request contains hashes A and B and the response contains a row only for A, the only evidence is a candidate for A. B could be outside the scope, unindexed, omitted by a partial response or absent. A successful HTTP request does not resolve those alternatives.

| Evidence | Safe interpretation in Pixera |
| --- | --- |
| Hash hit alone | Candidate only. Strict mode holds it pending independent verification. |
| Fresh, usable copy independently verified for the intended account, ownership, content and quality | Record provenance, scope and observation time. Skip that transfer. |
| No row, missing fields, ambiguous duplicates, stale data, wrong account, throttling or lookup failure | Unknown. Explain the gap. Do not queue a strict upload. |
| Authoritative negative with proven account scope, complete coverage, current indexing and a validated per-input negative | Could support confirmed absence. Neither reviewed method provides this evidence. |
| Prior success for this account and SHA-256, followed by an unreadable item | Retain the historical receipt and suppress a repeat transfer. Current availability remains unverified. |

The [live upload trials](google-photos-integration.md#live-results) used the official uploader only. D04 showed a 404 for one project while another could read the same item. D09 showed different quality states for one web item. D10 showed reappearance in the library while a copy remained in the bin. These are reasons to test scope, quality and deletion intent. They do not tell us what the hash RPC would return.

## Authentication, stability and permission

| Question | Finding |
| --- | --- |
| Can the scheduled worker use its existing OAuth grant? | Neither implementation demonstrates this. The [userscript](https://github.com/xob0t/Google-Photos-Toolkit/blob/34c8dbad4c16de839856b2c210528268a17c195c/src/api/api.ts#L121-L164) uses [page state](https://github.com/xob0t/Google-Photos-Toolkit/blob/34c8dbad4c16de839856b2c210528268a17c195c/src/windowGlobalData.ts) and ambient browser credentials. The [Python client](https://github.com/xob0t/google_photos_web_client/blob/3ad4336b7c28b0562a473291b3eb0226ec82cd76/gpwc/client.py#L20-L71) loads browser cookies and selects a session account by index. An account slot can change and cannot bind a result to the worker's authorised identity. Pixera must not request browser credentials. |
| Are the limits known? | No published limits for this private method were established. Toolkit sets [three attempts and a 60-second timeout](https://github.com/xob0t/Google-Photos-Toolkit/blob/34c8dbad4c16de839856b2c210528268a17c195c/src/api/api.ts#L73-L76). The [Python HTTP helper](https://github.com/xob0t/google_photos_web_client/blob/3ad4336b7c28b0562a473291b3eb0226ec82cd76/gpwc/utils.py#L35-L47) configures retries for selected statuses including 429. These are client choices. Official API quotas do not establish private RPC limits. |
| How stable is it? | Both clients rely on page globals, private method IDs and positional nested fields. An upstream change can silently drop evidence. No version negotiation or completeness marker was identified for this method. |
| Can we reuse the source? | [Toolkit](https://github.com/xob0t/Google-Photos-Toolkit/blob/34c8dbad4c16de839856b2c210528268a17c195c/LICENSE) and [Web Client](https://github.com/xob0t/google_photos_web_client/blob/3ad4336b7c28b0562a473291b3eb0226ec82cd76/LICENCE) both carry MIT licences. Retain copyright and licence notices in copies or substantial portions. Neither licence grants access to Google services. No upstream code or dependency was added. |
| Is a deployment permitted? | Unresolved. This environment returned HTTP 403 when retrieving the current [Google API terms](https://developers.google.com/terms), [Photos API policy](https://developers.google.com/photos/support/api-policy), [authorisation guide](https://developers.google.com/photos/overview/authorization) and [quotas](https://developers.google.com/photos/overview/api-limits-quotas). Review current terms, the intended backup use case, approved access methods and data handling before any trial. Do not infer permission from source availability or a user's consent alone. |

The [22 December policy review](google-photos-policy.md) found an explicit restriction on undocumented access in archived Google policy. Exclude live web lookups unless Google expressly permits this access.

## What could change the recommendation?

Start with an offline comparison against an operator-supplied export containing originals. Stream SHA-256 locally, record export date, destination and scope, and label exact matches as historical evidence. Missing entries and transformed exports leave coverage unknown. This can help review a first import without collecting browser credentials.

Only consider a provider experiment after establishing permission, safe authentication and explicit approval for a dedicated account. A browser-assisted report would still need verified account binding and provenance. Protect hashes and returned metadata as sensitive library information. Never persist cookie jars, signed links or raw payloads in research records.

| Control | Evidence to collect |
| --- | --- |
| Fresh synthetic JPEG and video pairs, one known present and one withheld, then reverse the roles | Repeat after indexing delays. Compare singles with mixed batches, reordered inputs and repeated hashes. Match by echoed digest, never position. |
| Web, Android, another OAuth project, renamed bytes, EXIF edits, recompression and Storage Saver | Compare actual downloaded quality and ownership with each lookup. Determine whether the index describes original input bytes or the currently usable copy. |
| Archived, shared-only, binned, deliberately excluded and wrong-account controls | Record scope and provenance. Confirm an account mismatch fails closed. A hidden or inaccessible item must not become a new automatic upload. |
| Offline injected missing rows, duplicate keys, malformed envelopes, interrupted pagination, stale observations and 429/5xx errors | Each affected input remains unknown. No fallback or remote creation. Avoid deliberate live throttling. |

Even a perfect finite test run cannot establish complete negative coverage without a reliable provider contract. Record results and unresolved limitations separately in [issue #4](https://github.com/justinjoyn/pixera/issues/4).
