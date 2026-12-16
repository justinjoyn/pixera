# Contributing to Pixera

Start with the [documentation index](docs/README.md) and the issue for your change. Open a focused pull request with the intended outcome, relevant tests and remaining risks. Use synthetic media and sanitised logs. Follow the [security guidance](SECURITY.md) for sensitive reports.

## Keep documentation current

The author updates the relevant documents in the same change. The reviewer checks that examples, limitations and status match the actual behaviour. Apply the same rules to a direct commit on main.

| Change | Update |
| --- | --- |
| Product purpose, audience or safety principles | Vision and affected feature specifications |
| Milestone scope, dependencies or delivery status | Roadmap and linked tracking issue |
| User-visible behaviour or changed defaults | Feature specification, applicable guides and Unreleased changelog |
| CLI, configuration, authentication or deployment | Tested examples and corresponding guides |
| Component boundary, persistence or data flow | Architecture and an ADR for a consequential choice |
| New provider evidence or limitations | Dated research, relevant feature and any changed decision |
| Contributor workflow or verification commands | Development guide, agent instructions and checks as applicable |
| Release | Dated changelog, release link, roadmap, README and affected feature status |

Keep task checklists in issues. Link to the authoritative document instead of copying a second version. Label proposed and unverified work. Preserve decision history using the [ADR process](docs/decisions/README.md). Link every new document from an existing page.

## Automated checks and review

Run the [local checks](docs/guides/development.md) before submission. GitHub Actions runs them on pull requests and pushes to main. The structural check validates required pages, relative links, document reachability and ADR format. The impact check expects a relevant documentation change when application or deployment files change.

For a change with no documentation impact, explain why in a standalone PR description line, for example:

```text
Docs-Impact: none — Refactored internal buffering without changing output or configuration.
```

For a direct commit, put the same line in the commit message. Retain it in the merge commit if merging a code-only PR. Re-run the check after editing a PR description. Test-only and tooling changes outside the checked paths still need human review.

CI cannot determine whether prose is accurate. Reviewers should ask what a user would observe, check examples against tests and ask for corrections before merging. A push check reports problems after a direct commit. Branch protection is managed separately in GitHub.
