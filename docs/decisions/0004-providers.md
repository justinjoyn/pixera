# ADR 0004 · Isolate provider capabilities

Status: Accepted
Date: 2026-12-16

## Context

Different cloud services can support different subsets of media discovery, creation and verification.

## Decision

Define small interfaces at the consuming packages. Keep Google HTTP payloads, OAuth and quota rules in the Google adapter. Expose unknown or unavailable evidence explicitly.

## Alternatives considered

Embedding Google-specific decisions in the scanner would tie local indexing to one provider. A universal provider interface would imply unsupported operations.

## Consequences

Contract tests must include providers with missing capabilities. Add interfaces as new workflows require them.

[Decision index](README.md)
