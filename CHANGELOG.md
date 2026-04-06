# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed
- Updated the Go module path to match the public GitHub repository.
- Reworked the Docker and Make workflows to avoid private infrastructure assumptions.
- Improved the README with clearer local, Docker, and contribution guidance.
- Allowed the service to start without a local `.env` file when environment variables are provided.

### Added
- Public GitHub Actions CI workflow for linting and tests on pushes and pull requests.

## [1.0.0] - 2026-03-30

### Added
- Initial open-source baseline documentation and community files.
- Public contribution, security, and conduct policies.
- GitHub issue templates and code ownership file.

### Changed
- Sanitized sample environment configuration for public release.
- Replaced hardcoded exchange-rate API key with environment variable support.

### Security
- Removed hardcoded secrets from source defaults and examples.
