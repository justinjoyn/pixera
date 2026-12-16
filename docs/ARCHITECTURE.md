# Architecture

**Status — Planned.** This is the target design for [Sync](features/sync.md). [Decision records](decisions/README.md) explain the choices.

## Deployment boundary

One Go executable runs on the machine that can read the selected folder. Docker exposes that folder read-only. A separate writable local volume holds SQLite state. OAuth secrets and resumable session details require restricted permissions. No public listener is required for the scheduled worker.

```mermaid
flowchart LR
  CLI[CLI or scheduler] --> Run[Run coordinator]
  Run --> Scan[Scanner]
  NAS[Read-only media] --> Scan
  Scan --> Plan[Sync planner]
  Plan --> Discovery[Optional discovery]
  Plan --> Queue[Eligible jobs]
  Queue --> Upload[Google Photos uploader]
  Upload --> API[Official Library API]
  Scan --> DB[(Local SQLite)]
  Plan <--> DB
  Upload --> DB
  DB --> Report[Status and reports]
```

## Responsibilities

| Proposed package | Responsibility |
| --- | --- |
| `cmd/pixera`, `internal/config` | Cobra entry point, YAML/environment validation and dependency wiring |
| `internal/scanner` | Bounded directory walks, stability checks and streaming hashes |
| `internal/catalog` | SQLite schema migrations, sqlc queries, transactions and recovery |
| `internal/sync` | Classify evidence, plan work, claim jobs and record outcomes |
| `internal/provider/googlephotos` | OAuth, optional lookup and official upload transports behind separate interfaces |
| `internal/scheduler`, `internal/observability` | robfig/cron, non-overlapping runs, structured slog events, status and health |

Use standard-library HTTP and context cancellation. Keep network requests outside database transactions. The planner consumes provider capabilities and explicit outcomes so it can be tested with a fake provider.

## State and recovery

Give each path observation a source, relative path, size, modification time and last scan. Group observations by streaming SHA-256. Record evidence, remote ID when available, attempts and receipts against **destination account plus content identity**. Enforce one active job per pair. Different accounts must never share a success decision.

A worker claims work transactionally, streams stable bytes, creates the media item and persists the individual result. Save processing state for videos. If the service crashes after remote creation but before a local commit, the outcome is uncertain. Reconcile or hold it before another create attempt. An interrupted scan cannot invalidate old observations.

Limit concurrent disk reads and uploads independently. Serialise media creation per account. Use bounded backoff for transient failures. Make expired credentials and unavailable mounts visible in status. Keep credentials, filenames, paths and signed URLs out of ordinary logs.

Future interfaces can reuse these services. A dashboard, if built, can use React, TypeScript and Vite with embedded assets. Update this overview as component boundaries or data flows change.
