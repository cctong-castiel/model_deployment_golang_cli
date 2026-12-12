# DEPLOY API Templates repository

This repository stores DEPLOY API request templates (JSON payloads) and a Go runner to trigger DEPLOY flows programmatically.

It supports following:
- Create Model Registration (MR)
- Create Model Execution Config (MEC)
- Trigger Pipeline runs (with `model_execution_config_id`)
- Provide Event subscription payload templates

The setting is based on CDT project. It only support the key changes shown in the `mr`, `mec` and `pipeline_params` in the yaml file. If want to support modifying the DEPLOY key-value, further code development is needed. 

### Folder structure

Key folders and files:

- `cmd/deploy-cli/`: installable CLI with subcommands (`mr`, `mec`, `pipeline`, `e2e`, `insight-cal`).
- `cmd/mr`, `cmd/mec`, `cmd/pipeline`, `cmd/e2e`, `cmd/insight_cal`: legacy standalone binaries.
- `internal/cli/`: shared runner logic used by `deploy-cli` and legacy binaries.
- `.env`: storing environment variables such as ACCESS_TOKEN.
- `internal/utils.go`: utilities for YAML config loading and pipeline query param mapping.
- `internal/apiClient/client.go`: reusable HTTP client with headers and query parameter support.
- `internal/deploy/`: DEPLOY API operations (`mr.go`, `mec.go`, `pipeline.go`, `response.go`).
- `config/`: environment-specific JSON bodies and app config.
  - `config/dev`, `config/uat`, `config/prod`: DEPLOY request body templates.
  - `config/<env>/<env>_<region>_config.yaml`: runtime settings such as `project_env`, `business_unit`, and `pipeline_params`.
- `go.mod`: Declare the project as a module, Go version and direct dependencies.
- `go.sum`: Cryptographic checksums for each dependency module.

### Quick start

Install the CLI from the repository root:

```bash
go install ./cmd/deploy-cli
```

Run commands from the repository root (where `config/` and `.env` live):

```bash
deploy-cli login dev asia
deploy-cli mr general dev asia
deploy-cli mec 2103 dev asia
deploy-cli pipeline --mecIDs 29333,29334 dev eu
deploy-cli e2e general dev asia
deploy-cli insight-cal 2222 dev asia
```

See [docs/onboarding.md](docs/onboarding.md) for full setup and legacy binary usage.

### Runtime requirements
- `.env` with `ACCESS_TOKEN` (use `deploy-cli login` or paste manually)
- optional `REFRESH_TOKEN` for automatic token refresh (set by `deploy-cli login`)
- valid JSON body files under the selected environment folder
- `config/<env>/<env>_<region>_config.yaml` aligned with your selected environment and business unit
- For each new DEPLOY config creation
  - MR
    - Make sure unique model_version
  - MEC
    - Select correct MEC template based on BU
    - Select correct MR ID
    - Make sure unique config_name
    - Make sure unique config_description
  - end to end
    - Make sure MR and MEC setting are align