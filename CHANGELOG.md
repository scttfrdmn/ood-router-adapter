# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-05-30

### Added
- Initial release — a content-based routing dispatcher for the aws-openondemand ecosystem
  (aws-openondemand#6). Inspects an OOD job spec and routes it to the appropriate AWS
  backend adapter (HealthOmics, Step Functions, EMR Serverless, SageMaker Training, Fargate,
  or Batch).
- `submit` reads the JSON job spec on stdin, decides the backend via an ordered rule set
  (overridable per job with an explicit `adapter` field, or per deployment with `--policy`),
  shells out to the chosen `ood-<backend>-adapter`, and returns a backend-prefixed job ID
  (`<backend>:<inner-id>`).
- `status`/`delete`/`info` decode the prefix and route back to the owning backend adapter.
- Pure, table-driven routing-decision tests (every rule + explicit override + rule order +
  default) and job-ID codec tests (including inner IDs that contain colons, e.g. ARNs).
- Flags `--region`, `--policy`, `--adapters-dir`. Holds no AWS credentials itself.
- CI with pinned action SHAs; tag-triggered goreleaser release (cosign-signed multi-arch).
