# Changelog

All notable changes to this project are documented here.
Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Versioning: [SemVer](https://semver.org/).
The library is v0: the API can change in a minor version.

## [Unreleased]

## [0.1.0] - 2026-12-19

First release. The code comes from the applications omnistat and gpu-price-aggregator.

### Added
- Package `settle`: wait until a write is visible to reads.
- Package `schema`: the additive schema reconciler (desired schema, diff, plan, apply, and
  text and JSON rendering). An optional `Component` label on an attribute shows in plans,
  conflicts, and logs.
- Package `omni`: a client for the Omnismith API on top of the official SDK, with a retry
  transport, typed errors, and operations for schema, records by key, batch upsert, search,
  metrics, and read-back.
- Package `omni/omnitest`: a fake Omnismith HTTP server for tests.
- Documentation: a README, runnable examples, and notes about the API and the SDK in
  `docs/omnismith-api-notes.md`.
