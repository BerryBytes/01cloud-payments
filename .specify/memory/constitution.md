<!--
Sync Impact Report
- Version change: template → 1.0.0
- Added principles: I. Layered Service Structure, II. Tested Data Access, III. Secure & Current Dependencies,
  IV. Lint-Clean Go, V. Documented HTTP API
- Added sections: Technology Constraints, Development Workflow, Governance
- Templates requiring updates: none (plan/spec/tasks templates are generic and compatible)
-->

# 01cloud-payments Constitution

## Core Principles

### I. Layered Service Structure

The service keeps its existing layout and dependency direction:

- `cmd/server` is the entrypoint (plus generated Swagger docs in `cmd/server/docs`).
- `internal/controllers` holds HTTP handlers and routes (gorilla/mux `Router`).
- `internal/models` holds persistence and domain types behind the `Store` interface (`internal/models/store.go`).
- `internal/middleware`, `internal/util` and `internal/pdfGenerator` hold supporting code.
- `pkg/` holds small reusable helpers (`responses`, `formaterror`).

Controllers MUST NOT bypass models to talk to the database directly. New code goes into the existing
package that owns the concern. A new top-level package needs a justification in the plan.

### II. Tested Data Access (NON-NEGOTIABLE)

Every change to a model or controller ships with tests in the same package:

- Model tests use `github.com/DATA-DOG/go-sqlmock` with `github.com/stretchr/testify`.
- Controller tests use the gomock store mock in `internal/controllers/mock`, regenerated with
  `make mock-dev` whenever `internal/models/store.go` changes.
- Tests are table-driven, and each case is copied into a local before `t.Run`.

`go test ./...` MUST pass with no skipped tests before a change is merged.

### III. Secure & Current Dependencies

This is a payments service:

- `govulncheck ./...` MUST report no vulnerabilities before release. A new finding is fixed by
  upgrading the affected module, not by suppressing it.
- Service configuration and secrets (`DB_*`, `SMTP_*`, `API_SECRET`, `EXCHANGE_RATES_API_KEY`) come
  from environment variables (`.env` locally; see `.env.sample`).
- These secrets and payment-gateway credentials MUST NOT be committed, logged, or returned in API
  responses.
- Monetary amounts and payment state changes MUST be validated server-side.

### IV. Lint-Clean Go

- Code MUST be `gofmt`-formatted and pass `go vet ./...` and `golangci-lint` v2 (configured by
  `.golangci.yml`, run through `make lint` and CI).
- Deprecated APIs (for example `io/ioutil`) are not introduced.
- Errors are checked, or explicitly discarded with `_ =` when there is a reason.
- A `//nolint` directive MUST name the linter and give a reason.

### V. Documented HTTP API

- Every HTTP endpoint carries swaggo annotations.
- `cmd/server/docs` is regenerated with `swag`, never edited by hand.
- The Swagger UI is served under `/payment/swagger/`.
- A change to a response shape or a user-facing error message is a breaking API change: call it out
  in the spec and the changelog.

## Technology Constraints

- Go 1.27 (`go.mod`: `go 1.27`, `toolchain go1.27.4`). The Dockerfile's `golang` image and CI follow
  `go.mod`.
- PostgreSQL via `github.com/jinzhu/gorm`. Payments go through Stripe (`stripe-go/v74`) and PayU.
- Logging uses `github.com/sirupsen/logrus`.
- Container images are built from the multi-stage `Dockerfile`: `lint`, `test`, `builder` and `final`
  stages. The final image runs as a non-root user.

## Development Workflow

- Feature work follows Spec Kit: `/speckit-constitution` → `/speckit-specify` → (`/speckit-clarify`)
  → `/speckit-plan` → `/speckit-tasks` → (`/speckit-analyze`) → `/speckit-implement`. Specs live under
  `specs/NNN-feature/` and are committed with the code.
- Commits follow Conventional Commits as enforced by `commitlint.config.js`:
  - allowed types are `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`,
    `chore` and `revert`;
  - type and scope are lower-case;
  - the header is at most 72 characters, with no trailing full stop.
- Branches use the prefixes CI watches (`feature/`, `feat/`, `fix/`, `hotfix/`, `refactor/`, `enhance/`,
  `test/`). Changes reach `main` through pull requests.
- Before opening a PR run `make ci` (fmtcheck, tests, vet, lint) and `govulncheck ./...`.

## Governance

- This constitution overrides conflicting conventions in specs and plans. Every plan's Constitution
  Check MUST evaluate the principles above. A violation needs a written justification in the plan's
  Complexity Tracking table.
- Amendments are made via `/speckit-constitution` in a pull request, with a version bump:
  - MAJOR when a principle is removed or redefined;
  - MINOR when a principle or section is added;
  - PATCH for clarifications.

**Version**: 1.0.0 | **Ratified**: 2026-12-04 | **Last Amended**: 2026-12-04
