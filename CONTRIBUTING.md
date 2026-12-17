# Contributing

Thank you for improving Lago CLI. This is a public-source project even while repository visibility is being prepared; never put a real key, customer, invoice, email, internal hostname, staging URL, or unreleased roadmap detail in a commit, fixture, issue, or CI log.

1. Branch from `main` and use conventional commits.
2. Update `spec/openapi.yaml` only from the public Lago OpenAPI source. Run `make generate` and commit every generated result.
3. Add a regression test for every behavior change.
4. Run `make test coverage lint security generate-check compat-check`. When `compat-check` reports a renamed flag that comes from a spec change, set a `flag_root` in `spec/cli-overrides.yaml` on `main` in its own PR. For a drift PR, the next sync then keeps the flags: a commit pushed to the drift PR is lost at the next sync. When an override no longer applies, the sync drops it with a warning in the drift PR body, and `generate-check` fails until the override is fixed on `main`. A break made on purpose needs the `breaking-change` label and a **Breaking:** entry in `CHANGELOG.md`.
5. Add a user-facing change to `CHANGELOG.md` under `## Unreleased`, ending with a link to its pull request: `([#52](https://github.com/getlago/lago-cli/pull/52))`. Releases are listed newest first. Each one gets a `## X.Y.Z (YYYY-MM-DD)` heading, with the GitHub release date in UTC. At release time, the `Unreleased` entries move under that heading. An entry stays under the release whose tag first contains its commit (`git tag --contains <sha>`).
6. Open a pull request using the template. Maintainers review generated command and JSON-contract changes as breaking-surface changes.

Use obviously fake credentials such as `lago_test_FAKE000000000000000000000000`. Nightly staging credentials exist only in the protected GitHub environment and are unavailable to fork pull requests.

API ambiguity belongs in the upstream OpenAPI repository. Do not guess billing semantics or add local operation/type mappings.
