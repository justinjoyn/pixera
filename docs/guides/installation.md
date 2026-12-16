# Installation

**Planned.** No executable, Compose file or container image is released yet. This page describes deployment requirements for [Sync](../features/sync.md). See the [changelog](../../CHANGELOG.md) before attempting installation.

## Prepare the host

- Choose a Linux amd64 or arm64 host with read access to the camera import folder. Mount the NAS share on the host first. Keep unrelated libraries outside the selected root.
- Plan a read-only media mount at `/media` and separate persistent, writable local storage for SQLite. Keep credentials outside the image and source tree.
- Use a non-root process. No privileged mode or Docker socket should be needed.

## First-run validation

The intended sequence is to verify mount access, authorise the selected test account, run a dry run and inspect held items. Enable uploads explicitly on disposable fixtures first. Recreate the container with persistent state and verify that the second scan sends zero completed items again.

Before marking installation available, supply tested versioned image and binary instructions, Compose example, OAuth walkthrough, upgrade and rollback steps, and tested state backup/restore procedures. See [configuration](configuration.md).
