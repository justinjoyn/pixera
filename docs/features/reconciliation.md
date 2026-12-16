# Library reconciliation

**Status — Proposed.** Depends on provider discovery, content identity and explicit ownership.

A user should be able to compare selected libraries and ask which originals have usable copies at their intended destinations. Define scope per account and source. Track observation time, completeness, evidence and deliberate exclusions.

| Observation | Suggested result |
| --- | --- |
| Original and verified destination copy | Covered within the recorded scope and time |
| Only a compressed variant | Show the quality difference and retain the original |
| NAS-only or cloud-only media | Propose an appropriate transfer if coverage is complete and the owner permits it |
| Shared item or intentional exclusion | Explain ownership or exclusion before suggesting any action |
| Partial inventory, stale receipt or failed lookup | Display unknown coverage and a way to investigate |

## Acceptance boundary

A partial export must never produce a confident missing-file count for the entire account. Re-running a comparison should preserve exclusions. Review reports must separate [duplicate candidates](deduplication.md) from desired copies. Any future reverse transfers need their own approval and collision policy.
