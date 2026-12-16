# Working on Pixera

Read [the overview](README.md), [vision](docs/VISION.md), [architecture](docs/ARCHITECTURE.md) and [contribution rules](CONTRIBUTING.md) before significant changes. Use the [index](docs/README.md) to find the relevant specification, research and decisions. Check the linked issue for current implementation scope.

## Engineering rules

- Preserve the selected read-only source boundary. No destructive operations, implicit fallback uploads or automatic deletion propagation in Sync. Keep unknown evidence explicit.
- Keep provider-specific behaviour out of scanning and planning. Use bounded streaming, durable account-scoped state and tested migrations. Explain compatibility risks and recovery when changing formats.
- Use synthetic fixtures, fake providers and local state. Keep real credentials, media and private paths out of the repository and logs. Live tests require explicit authorisation for a dedicated test account.
- Keep changes focused. Avoid speculative packages, dependencies and endpoints for future milestones.

## Documentation is part of the change

Follow the [update matrix](CONTRIBUTING.md) for every PR and direct commit. Preserve accepted ADRs, record new trade-offs and link superseding records both ways. Date research and distinguish official documentation, inspected source, observed results and open questions. Never present planned commands or provider guarantees as available.

Run the [development checks](docs/guides/development.md) and relevant build, test and lint commands that exist. Report what ran, what could not run and any unresolved risks. A documentation exception needs a specific rationale in the PR or direct commit. Never add unrelated documentation edits to satisfy CI.
