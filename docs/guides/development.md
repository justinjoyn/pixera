# Development

The current repository has documentation and a Python 3.10+ standard-library checker. Go is the planned application language. There is no application build yet.

## Verify a change

From the repository root, run the following commands.

```sh
python3 scripts/check_docs.py
git diff --check
```

For the impact check, compare a committed branch with its merge base.

```sh
git fetch origin main
python3 scripts/check_docs.py --base "$(git merge-base HEAD origin/main)"
```

The structural check reads files on disk. Use inline relative Markdown links with exact file names. Include an explicit file for directory indexes. Same-page and cross-page heading fragments should use simple GitHub-style slugs. The checker ignores fenced examples, external URLs and reference-style links. Review these manually. Fix broken links at the referring page. Refresh the index when adding docs.

The impact check inspects committed changes to Go application files, SQL, container definitions and configuration examples. It accepts docs updates or the explained exception in [contributor rules](../../CONTRIBUTING.md). On a PR it reads the description, on a push it reads the head commit message.

## As the implementation lands

Add tested setup, Go toolchain, sqlc generation, lint, race tests and Docker smoke commands here with their respective tooling. Keep the CI test suite independent of a real photo library. Use temporary directories and mock provider responses for error cases. Record live validation separately under [research](../research/google-photos-integration.md).
