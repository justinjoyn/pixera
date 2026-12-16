# Metadata and timeline repair

**Status — Proposed.** Requires original-file evidence and provider-specific read and write capabilities.

A user should be able to investigate a photo shown in the wrong month, compare evidence and preview the effect of a correction on each library.

## Evidence and uncertainty

Retain observed values and their provenance. Compare EXIF capture time and offset, video timestamp conventions, known camera clock errors, cloud overrides, export sidecars and trustworthy filename dates. Filesystem times can reflect a copy or export. Never invent midnight, a timezone or a location when evidence is missing.

Show the original value, proposed value, timezone interpretation, reason and affected copy. Preserve deliberate edits. Cloud display time and embedded file metadata require separate verification.

## Acceptance boundary

An ambiguous daylight-saving transition or a date-only filename must produce a review item. A proposed correction requires preview, explicit approval, a recoverable original and post-change verification. [Sync](sync.md) only transfers original bytes.
