# Development

The repository includes a Python 3.10+ standard-library documentation checker and an isolated Go 1.26 [Google Photos experiment](../../experiments/google-photos/README.md). There is no Sync application build yet.

## Verify the standalone experiment

Run these checks from the repository root. The race detector needs a supported host and C compiler. The first build downloads dependencies. All tests use local fixtures and fake HTTP responses.

```sh
cd experiments/google-photos
go mod download
go mod verify
gofmt -l .
go vet ./...
go test -race ./...
go build -o /dev/null .
cd ../..
```

Expect no filenames from gofmt. Follow the experiment guide for an explicitly authorised live trial on a dedicated account. Keep OAuth client files, account state and test media outside the checkout. CI only runs the offline checks.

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
