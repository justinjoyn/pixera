# ADR 0002 · Keep the catalogue in local SQLite

Status: Accepted
Date: 2026-12-16

## Context

A restart must preserve destination-specific receipts and work in progress without requiring an operator to run a database service.

## Decision

Use SQLite in WAL mode on a local persistent volume with modernc.org/sqlite, migrations and sqlc. Keep media on a separate read-only mount.

## Alternatives considered

Flat files complicate transactional recovery. PostgreSQL adds deployment overhead for a single worker.

## Consequences

Keep writes short and handle contention. Use SQLite-aware backups. Revisit storage before supporting multiple writers on separate hosts.

[Decision index](README.md)
