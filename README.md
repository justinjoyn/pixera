# Pixera

Pixera is a self-hosted toolkit for keeping personal photo and video libraries complete, organised and consistent across local storage and cloud services.

**Planning stage.** The repository contains the project design, documentation checks and an isolated [Google Photos test tool](experiments/google-photos/README.md). There is no installable Sync release yet.

## The first workflow

Copy a camera card into a folder on your NAS. Pixera Sync will periodically scan that folder and upload missing photos and videos to one Google Photos account. You can keep your existing mobile backup apps and leave their folders outside the scan.

Sync will read originals without changing them. Removing a file from disk will never delete its cloud copy. If Pixera cannot establish whether an item is already in Google Photos, the default plan holds it for review. [Remote matching is still under investigation](docs/research/google-photos-integration.md).

## Explore the project

- [Vision](docs/VISION.md) and [roadmap](docs/ROADMAP.md) describe the wider product.
- [Sync specification](docs/features/sync.md) defines the first release. [Issue #1](https://github.com/justinjoyn/pixera/issues/1) tracks delivery.
- [Documentation index](docs/README.md) links to designs, decisions, research and guides.
- [Contributing](CONTRIBUTING.md) explains how to propose and validate changes. See [security reporting](SECURITY.md) for sensitive reports.

[MIT licence](LICENSE) · [Changelog](CHANGELOG.md)
