# ADR 0005 · Protect originals and independent backups

Status: Accepted
Date: 2026-12-16

## Context

An unavailable mount, an incomplete inventory or an accidental delete can make valid media appear absent.

## Decision

Sync reads sources without writes and adds eligible media only. Never propagate removals or silently restore previously uploaded files. Restrict scans to explicit roots.

## Alternatives considered

Mirroring could propagate accidental deletions. In-place repair would change the identity of the source during sync.

## Consequences

Track historical receipts separately from current evidence. Future repair or removal needs distinct user approval and recovery design.

[Decision index](README.md)
