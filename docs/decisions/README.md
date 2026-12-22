# Architecture decision records

Each record captures one consequential choice. Acceptance records intent. See the [architecture](../ARCHITECTURE.md) for the design and the [changelog](../../CHANGELOG.md) for shipped behaviour.

- [0001 · Use Go for the core](0001-go.md)
- [0002 · Keep the catalogue in local SQLite](0002-sqlite.md)
- [0003 · Ship a modular monolith](0003-modular-monolith.md)
- [0004 · Isolate provider capabilities](0004-providers.md)
- [0005 · Protect originals and independent backups](0005-originals.md)
- [0006 · Separate discovery from upload](0006-discovery-and-upload.md)
- [0007 · Treat unofficial Google Photos hash matches as candidates](0007-remote-hash-evidence.md) (proposed)

## Adding a decision

Use the next unused four-digit number and a lowercase hyphenated title. Link it here. Start with a descriptive heading, a `Status: Proposed` line and an ISO date. Include these headings in order.

- **Context** identifies the constraint or problem.
- **Decision** states the choice and scope.
- **Alternatives considered** compares credible options.
- **Consequences** identifies trade-offs, validation and when to revisit.

Use Proposed, Accepted, Rejected or Superseded. Preserve accepted reasoning. When reversing a decision, create a new record, mark the old one Superseded and link both ways. Update the affected design and feature docs in the same change.
