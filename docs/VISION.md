# Product vision

People often store the same memories in several places. Phone apps may back up automatically, while a camera import stays on one drive. A holiday can appear in the wrong year after an export. A compressed copy can look like an original until the original disappears.

Pixera should help people answer three questions about a photo or video. **Where are my copies? Which one should I keep? Is it shown at the right time?**

## Who it serves

Photographers, families and self-hosters who use a mix of local folders, network storage and cloud photo services should be able to keep their existing galleries and backup workflows. The first use case is a camera owner who copies a card to a NAS and wants those files in Google Photos without a second manual import.

## Where the product should go

After a trip, an owner can check which originals have a cloud copy, see where the comparison was inconclusive and retry failed transfers. Later, they should be able to compare near-duplicates, inspect conflicting dates and review proposed corrections. In a shared household each person retains control of their own destinations. A shared view alone must never imply ownership.

## Principles

- **Protect originals.** Read only the folders the user selects. Never propagate deletions as a side effect. Any future destructive operation needs a separate design for preview, explicit approval, recovery and audit.
- **Show the evidence.** Distinguish byte identity, visual similarity, a previous upload receipt and a current remote match. Explain uncertainty in everyday language.
- **Keep control local.** Run on modest hardware with local state and no mandatory Pixera account, hosted backend or telemetry. Transfer media only to a destination the user authorises.
- **Work alongside existing tools.** Avoid vendor-specific folder requirements and preserve independent backup workflows. Pixera does not aim to provide a replacement gallery or guarantee disaster recovery.
- **Deliver useful increments.** Each feature needs a documented boundary, measurable outcomes and a safe failure path.

## Signs of success

A user can tell what happened to every eligible import. Repeated scans of unchanged content send no additional media bytes after a recorded success. A partial scan clearly reports its gaps. An operator can identify the next action without revealing private media or credentials in a bug report.

See the [roadmap](ROADMAP.md) for current priorities.
