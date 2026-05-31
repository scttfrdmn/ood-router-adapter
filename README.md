# ood-router-adapter

[![CI](https://github.com/scttfrdmn/ood-router-adapter/actions/workflows/ci.yml/badge.svg)](https://github.com/scttfrdmn/ood-router-adapter/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/scttfrdmn/ood-router-adapter)](https://goreportcard.com/report/github.com/scttfrdmn/ood-router-adapter)
[![codecov](https://codecov.io/gh/scttfrdmn/ood-router-adapter/branch/main/graph/badge.svg)](https://codecov.io/gh/scttfrdmn/ood-router-adapter)
[![Go Reference](https://pkg.go.dev/badge/github.com/scttfrdmn/ood-router-adapter.svg)](https://pkg.go.dev/github.com/scttfrdmn/ood-router-adapter)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A single OOD compute adapter that **inspects the job spec and routes it to the right AWS
backend** — so researchers describe their workload and the router picks the service. Part of
the [aws-openondemand](https://github.com/scttfrdmn/aws-openondemand) ecosystem.

The router is a **thin dispatcher**: it shells out to the appropriate `ood-<backend>-adapter`
binary rather than reimplementing any AWS API logic, and it holds no AWS credentials of its
own (the backend adapters it calls do). It returns a backend-prefixed job ID so `status`,
`delete`, and `info` route back to the same backend.

## Routing rules

Evaluated in order; first match wins. Overridable per job with an explicit `"adapter"` field.

| Job-spec signal | Backend |
| --- | --- |
| `workflow_id` | HealthOmics (`omics`) |
| `state_machine_arn` | Step Functions (`stepfunctions`) |
| `entry_point` ends in `.py`, or `spark_submit_parameters` present | EMR Serverless (`emr`) |
| `algorithm_image` + `instance_type` starts `ml.p`/`ml.g` | SageMaker Training (`sagemaker-training`) |
| `task_definition` | Fargate (`fargate`) |
| *(default)* | Batch (`batch`) |

## Usage

```bash
# submit — reads the job spec on stdin, prints e.g. "omics:1234567"
ood-router-adapter submit --region us-west-2 < job.json

# status / delete / info — decode the backend prefix and route automatically
ood-router-adapter status omics:1234567 --region us-west-2
```

## Flags

`--region` (passed through), `--policy` (JSON routing-policy file; default built-in rules),
`--adapters-dir` (where the `ood-<backend>-adapter` binaries live, default
`/usr/local/lib/ood-adapters`).

### Custom policy file (`--policy`)

```json
{
  "default": "batch",
  "rules": [
    {"backend": "omics", "when": "workflow_id"},
    {"backend": "fargate", "when": "task_definition"}
  ]
}
```

Each rule fires when the named spec field is present (non-empty). For the richer built-in
matching (suffix/prefix checks), omit `--policy`.

## Installation note

The router shells out to the backend adapters, so the ones it may route to must be installed
alongside it under `--adapters-dir` (e.g. `ood-batch-adapter`, `ood-omics-adapter`, …).

## License

MIT — see [LICENSE](LICENSE).
