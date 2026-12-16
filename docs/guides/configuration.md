# Configuration

**Planned.** No configuration schema or CLI flags have shipped. This guide records operator choices for [Sync](../features/sync.md). Use the tested example configuration once it exists.

| Setting | Planned behaviour |
| --- | --- |
| Source | One explicit container-visible path with recursive filtering. Reject missing or unreadable roots. |
| Destination | One explicitly authorised account. Keep tokens in restricted local storage. |
| Timing | Configurable schedule and timezone. Hourly is proposed. Prevent overlap. |
| Stability and limits | Defer active copies, bound simultaneous reads and uploads and cap retries. |
| Matching | Hold unknowns by default. Show uncertainty in the dry run. |
| Reporting | Human-readable and JSON status, redacted logs and last/next run details. |

Document the actual YAML keys, environment overrides, precedence, defaults, units, accepted ranges and error handling alongside the parser. Include sample values with synthetic paths and no credentials. Test invalid settings as well as the documented example. See [installation](installation.md).
