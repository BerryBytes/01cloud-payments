# Contributing to 01cloud Payments

Thanks for contributing. We welcome bug fixes, features, docs improvements, and tests.

## How to Report Bugs

Open a GitHub issue and include:

- Clear title and short summary
- Steps to reproduce
- Expected behavior
- Actual behavior
- Logs/error output (sanitized)
- Environment details (Go version, OS, DB)

## How to Suggest Features

Open a GitHub issue with:

- Problem statement
- Proposed solution
- API/behavior changes (if any)
- Alternatives considered
- Backward compatibility notes

## Development Environment Setup

1. Fork and clone the repository.
2. Create your branch from main.
3. Copy environment configuration:

   ```bash
   cp .env.sample .env
   ```

4. Configure PostgreSQL values in .env.
5. Run locally:

   ```bash
   make run-dev
   ```

6. Run tests and checks:

   ```bash
   make format
   make fmtcheck
   make test-dev
   ```

## Branch Naming Conventions

Use descriptive branch names:

- feat/<short-description>
- fix/<short-description>
- docs/<short-description>
- refactor/<short-description>
- test/<short-description>
- chore/<short-description>

Examples:

- feat/invoice-discount-summary
- fix/stripe-nil-config

## Pull Request Process

1. Keep PRs focused and small.
2. Link the related issue in the PR description.
3. Add/update tests for behavior changes.
4. Ensure formatting and tests pass.
5. Update docs if behavior/config changed.
6. Request review from maintainers.

### PR Checklist

- [ ] Linked issue (if applicable)
- [ ] Tests added or updated
- [ ] make format and make fmtcheck passed
- [ ] make test-dev passed
- [ ] Docs updated (README/Swagger/changelog when needed)

## Coding Standards

- Follow idiomatic Go and existing package structure.
- Keep controllers thin; move business logic to models/services/util.
- Avoid unrelated refactors in feature/fix PRs.
- Use clear naming and explicit error handling.
- Write table-driven tests where practical.

## Commit Messages

This repository uses Conventional Commits.

Examples:

- feat(invoice): add tax summary field
- fix(payment): handle nil gateway config
