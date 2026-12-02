# AGENTS.md

Guidance for AI coding agents (and humans) working in this repository. This file is the single place for AI-relevant context; do not add separate docs that exist only for AI context.

## Repository Overview

Go-based Terraform provider for Dynatrace (`github.com/dynatrace-oss/terraform-provider-dynatrace`). It maps Dynatrace configuration APIs (Settings 2.0, Config v1, platform/IAM, synthetic, etc.) to Terraform resources and data sources. The same binary doubles as an export tool that turns an existing environment into HCL (`dynatrace/export`).

## Stack

- Go (version pinned in `go.mod`), Terraform Plugin SDK v2.
- API clients from `dynatrace-configuration-as-code-core` for newer APIs; the in-repo `dynatrace/rest` client for older ones.
- Docs generated with `terraform-plugin-docs` from `templates/` into `docs/`.
- CI: GitHub Actions (`.github/workflows/`), golangci-lint, SonarQube.

## Code Structure

```
.
├── main.go                  # Entry point (provider server and export CLI)
├── provider/                # Provider schema, configuration, resource/data source registration
├── resources/               # Hand-written resources (generic wrapper in generic.go)
├── datasources/             # Data sources
├── dynatrace/
│   ├── api/                 # One package per API area: service.go + settings/ (+ testdata/)
│   │   ├── builtin/         # Settings 2.0 schemas (dynatrace_* built-in settings)
│   │   ├── v1/, v2/         # Config v1 / v2 APIs
│   │   ├── iam/, platform/, grail/, automation/, synthetic/, ...
│   ├── settings/            # Settings framework: Settings interface, services, schema helpers
│   ├── export/              # Export: ResourceTypes enum, descriptors, dependency handling
│   ├── rest/                # HTTP client, credentials, retries
│   └── testing/             # Acceptance/integration test harness (api.TestAcc, ...)
├── templates/               # Doc templates (resources/, data-sources/, guides/)
├── docs/                    # GENERATED documentation, do not edit by hand
├── documentation/           # supported-resources.md and schema history
├── tools/                   # schemasupport, schemaingest, testresults
└── tests/                   # Cross-cutting tests (e.g. admin access)
```

## Conventions

### Non-negotiable rules

- Prefer the boring, obvious solution. Touch only what you were asked to touch.
- Follow the patterns of the nearest existing resource; do not introduce a new pattern when one exists.
- Every change must build, pass unit tests, and be lint-free (`golangci-lint`, `go fix`).
- Do not add new external dependencies without explicit approval from the maintainers.
- Never commit secrets, tokens, environment URLs or customer data. Test configs use placeholders and environment variables only.
- Do not edit generated files (`docs/**`) by hand; edit `templates/` or the schema and regenerate.
- Do not break existing users: renaming/removing attributes or changing defaults is a breaking change. Deprecate first (see `dynatrace_synthetic_location` -> `dynatrace_synthetic_v2_location`).

### Go

- Go uses tabs for indentation; run `gofmt`/`goimports`.
- Use modern idioms supported by the Go version in `go.mod` (e.g. `slices`, `maps`, `min`/`max`).
- New Go files carry the Apache-2.0 license header used in existing files (see e.g. `dynatrace/api/synthetic/location/service.go`), with the current year.
- Wrap errors with context; return early on error. Do not swallow errors.
- Build and test packages, not single files.

### Comments & documentation

- No unnecessary comments: code should be self-explanatory through well-named identifiers. Default to no comment.
- Only add a comment when the *why* is non-obvious: a hidden constraint, a subtle invariant, a workaround for a known issue, or a `TODO` scoped to a tracked task. Never describe *what* the code does unless the logic itself is non-obvious enough that a brief note aids understanding.
- Keep every comment short. If an explanation would be longer than the code it annotates, trim it or omit it. Ignore surrounding comment density; keep comments short regardless of how neighboring code is commented.
- Don't add trade-off/rationale prose unless asked.

### Build tags

Tests are separated by build tag. Put a new test under the correct one:

| Tag | Purpose |
|---|---|
| `unit` | Pure unit tests, no environment needed. Run in CI via `go test -tags=unit ./...` |
| `integration` | Acceptance tests against a real environment (`api.TestAcc`) |
| `sequential_integration` | Integration tests that must not run in parallel |
| `monitored`, `connector` | Additional markers combined with the above in CI |

## Adding or Changing a Resource

Use a recent resource as a template, e.g. `dynatrace/api/synthetic/location` (commit `feat: dynatrace_synthetic_v2_location resource`). A new resource typically touches:

1. `dynatrace/api/<area>/<name>/service.go`: service implementation (CRUD/list/validate).
2. `dynatrace/api/<area>/<name>/settings/`: settings struct, schema, enums, `MarshalHCL`/`UnmarshalHCL`/JSON handling.
3. `dynatrace/api/<area>/<name>/service_test.go` + `testdata/terraform/example.tf`: acceptance test and example config.
4. `dynatrace/export/enums.go`: add the `ResourceType` and its `dynatrace_*` name.
5. `dynatrace/export/resource_descriptor.go`: register the descriptor (and dependencies, if any).
6. `provider/provider.go`: register in `ResourcesMap` (e.g. `resources.NewGeneric(export.ResourceTypes.X).Resource()`).
7. `templates/resources/<name>.md.tmpl`: documentation template; regenerate `docs/`.
8. `documentation/supported-resources.md`: add the entry (CI runs `go run ./tools/schemasupport/` to verify coverage).

For Settings 2.0 based resources, check the schema ID against `documentation/supported-resources.md` and `dynatrace/api/builtin/`.

Sensitive attributes (tokens, passwords, certificates) must be marked `Sensitive` and must not be written to logs. The provider is based on the Terraform Plugin SDK, which does not support `WriteOnly` attributes, so `Sensitive` values are still saved to the state.

## Development Workflow

### Plan first

For anything beyond a trivial fix, write a short plan before implementing: goal, affected packages, API/schema impact, breaking-change assessment, test approach. Share it for team review before implementation starts. Do not start a large implementation without an agreed plan.

### Commands

```
go build ./...                                   # build everything
go test -tags=unit ./...                         # unit tests
go test -tags=unit ./dynatrace/api/synthetic/... # scoped to one package (preferred)
go fix -tags "unit integration" ./...            # CI fails if this produces a diff
golangci-lint run                                # lint (same as CI)
go run ./tools/schemasupport/                    # verify supported-resources.md coverage
go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs   # regenerate docs (see gendoc.cmd)
```

- Integration/acceptance tests (`-tags=integration`) create real objects in a Dynatrace environment and need credentials (`DYNATRACE_ENV_URL`, `DYNATRACE_API_TOKEN`, `DT_CLIENT_ID`, `DT_CLIENT_SECRET`, ...). **Get explicit approval before running them.** Never run them against a production environment.
- Scope commands to the package you changed; the repository is large.

### Commits and PRs

- Conventional Commits: `feat:`, `fix:`, `refactor:`, `docs:`, `test:`, `chore(deps):`. The message describes the change and why.
- Keep commits small, atomic and single-purpose.
- Fill in `.github/PULL_REQUEST_TEMPLATE.md` (Why / What / How / Tested / User impact / Issue).
- Humans are fully responsible for every change, regardless of how it was produced.

## Boundaries

- Never edit `docs/**` directly, and never hand-edit generated schema/export tables if a generator exists.
- Do not modify `go.mod`/`go.sum` without running `go mod tidy`.
- Do not change CI workflows, `CODEOWNERS` or release configuration unless asked.
- Do not disclose internal information (internal URLs, environment IDs, tickets contents, customer data) in code, comments, docs, commit messages or PR descriptions.
- Do not mention which AI tool or model was used in code, comments, docs, commit messages or PR descriptions.
- Only agent files such as this one belong in the repository. Tool-specific configuration (settings, skills, local permissions) must stay out of version control.
