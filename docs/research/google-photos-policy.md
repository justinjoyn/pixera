# Google Photos policy review for Pixera Sync

**22 December 2026 · Preliminary assessment for [issue #4](https://github.com/justinjoyn/pixera/issues/4).** Exclude the private web lookup. Continue evaluating the official Library API for an explicitly authorised personal import. Keep production uploads on hold. [ADR 0007](../decisions/0007-remote-hash-evidence.md) remains proposed.

## Evidence and limits

The workspace proxy blocked direct access to Google's policy sites. The sources below distinguish text reviewed in archives from excerpts reported by other projects. The linked Google pages are the references to check before release. This assessment establishes no current Google approval. No private requests or live account tests were made for this review.

| Google reference | Evidence reviewed | Relevance |
| --- | --- | --- |
| [Google APIs Terms of Service](https://developers.google.com/terms) | [Archived text, 9 November 2021](https://github.com/OpenTermsArchive/contrib-versions/blob/de80c3566f133dc8b52a4db8adbeb5f7728f3171/Google%20APIs/Terms%20of%20Service.md) | Sections 2(c–d) require documented access and respect for limits. Sections 3(b,d), 4(a–b) and 5(b,e) cover security, privacy, reverse engineering, credentials, rights to submit media and restrictions on returned content. Product-specific terms control conflicts. |
| [Google API Services User Data Policy](https://developers.google.com/terms/api-services-user-data-policy) | [Archived text, 15 February 2024](https://github.com/OpenTermsArchive/contrib-versions/blob/de80c3566f133dc8b52a4db8adbeb5f7728f3171/Google%20APIs/Developer%20Terms.md#L26-L48) | “Do not use undocumented APIs without express permission.” It also requires accurate disclosures, minimal access and [secure handling](https://github.com/OpenTermsArchive/contrib-versions/blob/de80c3566f133dc8b52a4db8adbeb5f7728f3171/Google%20APIs/Developer%20Terms.md#L61-L102). Limited Use obligations for covered scopes extend to derived data. |
| [Photos API User Data and Developer Policy](https://developers.google.com/photos/support/api-policy) | [Excerpts attributed to the 28 August 2025 policy](https://github.com/Robbes/Ownpace/blob/bd735532d7baa3d02e32b8e1e2ef03ac97877e72/docs/workplans/0112-google-photos-through-takeout.md#L205-L226) and [corroborating quotations](https://github.com/MikalaiKryvusha/KPOT/blob/03858019632521651248c52b54f0a71d72913ee3/researches/10_google_photos_optimizer_prior_art.md#L170-L175) | The excerpts include storing images and videos among permitted uses, restrict broad library permissions to user-initiated exports and prohibit building a Photos substitute. They do not settle unattended NAS imports. |

## Decisions for the two paths

### Remote hash matching

The [Toolkit review](google-photos-hash-matching.md) found an undocumented Photos website method that relies on a browser session. No express permission from Google or documented OAuth route was established. **Do not call it in a trial or ship it**, including behind an opt-in switch or through a browser helper. The operator controls their media but cannot grant Google’s permission to use a private interface. The clients' MIT licences cover code reuse only.

The [Library API scopes](https://developers.google.com/photos/overview/authorization) limit reads to app-created data. The [Picker](https://developers.google.com/photos/picker/guides/media-items) lets a person select items. Neither provides an authoritative account-wide negative. A user-initiated export is a different operation from a periodic lookup. Even a local comparison against an export establishes historical matches only. Keep SHA-256 grouping local and hold unknowns in strict mode.

### Opt-in upload with server deduplication

The narrower proposal is to import unchanged, user-owned camera files from a selected folder into the user's Google Photos account. The added value is local selection, a preview and restart-safe transfer history. This fits the storage category in the excerpts more closely than a replacement gallery or a cross-library index. It does not require broad read access. **A user-started import is a candidate for further validation.** Confirm the separate recurring use case before enabling a schedule.

The [documented upload flow](https://developers.google.com/photos/library/guides/upload-media) transfers bytes and requests media creation. Google may reuse an item. Pixera would be requesting a real import every time. Never use creation as a lookup probe or infer a new item from a successful response.

In the [official API trials](google-photos-integration.md#duplicate-and-variant-trials), D04 returned the same ID across two projects after both sent the whole file. One project then received a 404. D06 and D07 produced separate items for changed bytes. D09 showed a change in displayed quality and D10 left content visible in both the bin and library. A receipt can suppress a repeat transfer without establishing current access. An operator must be willing to accept these effects for **every** authorised file.

## Conditions for revisiting release

1. **Verify the current rules.** Check the Google pages above, [Photos UX guidelines](https://developers.google.com/photos/support/ux-guidelines) and [OAuth policies](https://developers.google.com/identity/protocols/oauth2/policies). Confirm applicable verification and distribution requirements for a self-hosted CLI. Resolve whether consent to one folder and account can cover future files on a schedule. Seek Google clarification if ambiguous. Do not assume a personal OAuth project waives policy.
2. **Limit access.** Request `photoslibrary.appendonly` for creation. Justify `photoslibrary.readonly.appcreateddata` separately for post-upload checks if needed. Bind receipts to a verified destination. Use no browser cookies, bundled credentials or speculative permissions. Respect quotas and stop on revocation.
3. **Make consent specific.** Publish a privacy notice and explain data use before authorisation. Separately preview the account, folder, file count and bytes, and disclose duplicates, storage charges, quality changes and possible reappearance of binned media. Default to holding unknowns. Require a deliberate opt-in to transfer them. Never switch modes on an error, a 404 or an uncertain create. Hold known intentional removals.
4. **Protect local state.** Minimise retained API data and separate it from locally calculated hashes. Document purpose, retention, disconnect and deletion. Protect tokens and receipts in transit and at rest. Avoid a permanent remote metadata cache. Explain that clearing receipts can cause repeat transfers. Any future schedule needs clear pause, revocation and scope-change controls.
5. **Complete [issue #3](https://github.com/justinjoyn/pixera/issues/3) validation.** Repeat cross-source tests, quality and bin controls, and recovery after expiry or revocation before deciding on production uploads. If only a manual import qualifies, that still leaves the scheduled requirement in [issue #1](https://github.com/justinjoyn/pixera/issues/1) unresolved.
