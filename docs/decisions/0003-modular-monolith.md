# ADR 0003 · Ship a modular monolith

Status: Accepted
Date: 2026-12-16

## Context

Scanning, planning, uploading and reporting share local state and have one operator.

## Decision

Deploy one process with separate internal packages and a common domain model for CLI and scheduled runs.

## Alternatives considered

Separate services and a broker allow independent scaling but add network failure modes and operational cost.

## Consequences

Use package interfaces, cancellation and bounded work queues. Reconsider process boundaries only if measured workloads need them.

[Decision index](README.md)
