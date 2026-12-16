# ADR 0006 · Separate discovery from upload

Status: Accepted
Date: 2026-12-16

## Context

The official Google Photos API can create an item without providing complete discovery of prior imports. A failed lookup cannot establish absence.

## Decision

Use the official uploader independently of discovery. Strict mode holds unknowns. Any fallback that sends unknown files requires validated cross-app behaviour and explicit opt-in.

## Alternatives considered

Assuming an empty catalogue means absence risks duplicates. Depending on an unofficial session for every upload would couple reliability to a private interface.

## Consequences

The initial scan may hold all unseen files. Record the reason and report scope honestly. Revisit after the [integration experiments](../research/google-photos-integration.md).

[Decision index](README.md)
