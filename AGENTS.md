# AGENTS.md

> This file is for **AI coding agents** (and humans) working in this repository.
> Think of it as a *README for agents*: it contains project-specific context and rules to follow.
>
> Keep this document **up to date**. If you change build steps, dependencies, code layout, conventions, tests, CI, scripts, or security posture, update `AGENTS.md` in the same change.

## Quick start (agent checklist)

Before making changes:

1. **Clarify intent**
   - If requirements are ambiguous, ask questions before coding.
   - Confirm expected behavior, scope, and acceptance criteria.

2. **Inspect relevant repository guidance and code**
   - Read `README.md`, this file, `LICENSE`, `Makefile`, `go.mod`, and `.circleci/config.yml`.
   - Read the applicable files under `cmd/bashgpt/` before changing behavior.

3. **Safety and minimalism**
   - Prefer small, focused changes and existing project conventions.
   - Do not delete or broadly rewrite files unless requested.
   - Do not commit API keys, tokens, credentials, or generated local configuration.

4. **Prove changes work**
   - Run formatting and relevant tests.
   - Add or update tests for behavior changes, especially command parsing and API interactions.

5. **Document and summarize**
   - Update this file when agent-relevant guidance changes.
   - Summarize what changed and how it was verified.

## Project overview

- **Purpose:** BashGPT is a command-line Bash autocompletion utility that converts natural-language prompts to shell commands through OpenAI's GPT API.
- **Primary users:** Bash users who want AI-assisted command generation directly from the terminal.
- **Key functionality:**
  - `bashgpt config` securely saves an OpenAI API key and installs the completion script into the user's config directory.
  - `bashgpt sh <prompt>` generates a shell command.
  - The `?` Bash alias invokes `bashgpt sh`; tab completion inserts the generated command for review and execution.
  - `upgrade` checks GitHub releases and replaces the executable; `version` and `help` provide CLI metadata.
- **License:** GNU AGPL v3; preserve applicable copyright and license notices.

### Architecture (high level)

- **Entry point:** `cmd/bashgpt/main.go` implements the entire Go CLI.
- The **LLM integration** uses `google.golang.org/adk/v2/model/openaimodel` to send `POST https://api.openai.com/v1/responses`. GPT-6 Luna uses Fast mode (`service_tier=priority`), `reasoning.effort=none`, and `text.verbosity=low`. The client sets `store=false` for each one-shot request.
- The **prompt contract** in `SystemMsgHdr` asks the model for strict shell syntax. `systemMessage` appends the local `/etc/os-release` contents and `uname -a` output as system-specific context and marks each unavailable source individually. `generateCommand` rejects incomplete responses and skips reasoning parts. `parseResponse` extracts commands from Markdown code fences and rejects empty output.
- **Completion flow:** `cmd/bashgpt/bashgpt_autocomplete.sh` invokes `bashgpt sh`, and `argsToPromptAndCmd` recognizes `--` as the delimiter between the natural-language prompt and an accepted command to execute.
- **Configuration:** The OpenAI key and copied completion script are stored outside the repository at `~/.config/bashgpt/`; the key file is `.openai.key` with mode `0600`.
- **Updates:** Release metadata and binaries are retrieved from the `mikeb26/bashgpt` GitHub repository.

## Repository layout

- `cmd/bashgpt/main.go` – CLI implementation, API client, configuration, update logic, and embedded assets.
- `cmd/bashgpt/main_test.go` – tests for the OpenAI request/response integration and command parsing behavior.
- `cmd/bashgpt/bashgpt_autocomplete.sh` – Bash completion function and `?` alias; embedded into the binary.
- `cmd/bashgpt/help.txt` – embedded command help text.
- `cmd/bashgpt/version.txt` – embedded version string; overwritten for tagged release builds.
- `Makefile` – build, test, dependency vendoring, cleanup, version, and dependency-reset targets.
- `go.mod`, `go.sum` – Go module and dependency definitions.
- `.circleci/config.yml` – CircleCI build and tagged-release pipeline.
- `README.md` – user-facing installation and usage instructions.
- `images/` – documentation imagery.

## Setup commands

### Requirements

- Go **1.27.4**, as declared in `go.mod`.
- GNU Make.
- Bash for completion-script changes or manual testing.
- Network access only when downloading Go modules, calling the OpenAI API, checking GitHub releases, or producing release artifacts.

> Note: `.circleci/config.yml` currently uses the `cimg/go:1.21` image, which does not match the Go version declared in `go.mod`. Treat the module declaration as the local development requirement; update CI and this document together if resolving the mismatch.

### Install dependencies / vendor

```bash
make vendor
```

This creates the ignored `vendor/` directory. The Makefile sets `GOFLAGS=-mod=vendor`, so vendor dependencies before building or testing with Make targets.

### Build

```bash
make build
```

This creates the ignored `./bashgpt` executable with `CGO_ENABLED=0`.

### Test

```bash
make test
```

Equivalent test scope:

```bash
go test ./...
```

Use the Make target after vendoring so its `-mod=vendor` setting is satisfied.

### Format

```bash
gofmt -w cmd/bashgpt/*.go
```

Run `gofmt` on all changed Go files before testing. No separate linter is configured.

### Other Make targets

- `make clean` – removes `bashgpt` and `unit-tests.xml`.
- `make cmd/bashgpt/version.txt` – writes the current Git tag into the embedded version file; used by tagged CI builds.
- `make deps` – destructively recreates module metadata and vendor dependencies. Do **not** run it for ordinary dependency updates or unrelated changes without explicit intent, because it deletes `go.mod`, `go.sum`, and `vendor/` first.

## Code style and conventions

- Use `gofmt`; follow idiomatic Go naming and error-handling conventions.
- Keep this small CLI in the `main` package unless a requested change justifies a new package.
- Wrap errors with contextual messages using `%w` when callers should retain the underlying cause.
- Preserve the command name (`bashgpt`), subcommand map, prompt delimiter (`--`), and Bash completion protocol unless changing the feature end-to-end.
- When changing `argsToPromptAndCmd`, also review and update the documentation/comments and `bashgpt_autocomplete.sh`; the components depend on the same delimiter behavior.
- Keep user-facing help (`help.txt`), README usage examples, and implementation synchronized whenever commands or flags change.
- Test HTTP/LLM behavior with `httptest` rather than real network calls or real API keys.

## Testing guidelines

- Keep tests deterministic and offline.
- For OpenAI API changes, use an `httptest.Server` and assert method, path, request payload, successful responses, and failure responses, as `TestGenerateCommand` does.
- For changes to shell response parsing, add table-driven cases covering fenced commands, plain commands, and malformed/empty content.
- For changes to completion or command execution behavior, test parsing helpers where possible and manually verify the Bash script when needed.
- Before finalizing, run `gofmt` and `make test`; run `make build` for changes affecting the CLI or embedded assets.

## Security and privacy

- Never add OpenAI keys or other secrets to repository files, test fixtures, logs, or documentation examples.
- The key belongs only in `~/.config/bashgpt/.openai.key`, written with `0600` permissions. Maintain restrictive permissions if changing configuration handling.
- Do not make tests depend on an actual OpenAI key or external API call.
- Treat generated model output as untrusted text. Changes that alter the path from generated text to command execution require particular scrutiny and focused tests.
- Preserve the configured production OpenAI base URL behavior unless the user specifically requests an endpoint/configuration change.
- The upgrade mechanism downloads and replaces the running binary. Changes in this area must preserve clear error handling, safe rollback behavior, and cross-filesystem handling.

## Tooling and CI

- **CI location:** `.circleci/config.yml`.
- **Pipeline:** CircleCI checks out the repository, runs `make vendor`, builds with `make build`, stores `bashgpt` as an artifact, and publishes tagged releases with `ghr`.
- **Trigger rules:** The pipeline runs for the `main` branch and tags matching `v.*`; publishing occurs only for tags.
- **Required local validation:** No explicit lint job is configured. At minimum, format changed Go files and run `make test`; build when relevant.
- **CI maintenance:** Keep its Go version aligned with `go.mod` when modifying toolchain requirements.

## Change-management rules (for agents)

### Keep AGENTS.md current

Update this file whenever changes affect how future work should be done, including:

- build steps, Makefile targets, Go version, or vendoring workflow;
- repository layout or package/module boundaries;
- testing strategy or CI/release configuration;
- the command protocol between `main.go` and `bashgpt_autocomplete.sh`;
- configuration, credential storage, update behavior, or other safety constraints.

### Prefer repository-local guidance

- Follow the user's instructions first.
- If a nested `AGENTS.md` is introduced later, the closest applicable one governs files in that directory.
- Keep user-facing documentation aligned with implementation changes.

### Avoid unrequested scope creep

- Do not refactor unrelated code.
- Do not change dependency versions unless necessary for the requested work; explain and validate the reason.
- Do not regenerate module metadata or vendor dependencies unless the change requires it.
- Do not modify release automation or the binary self-update path unless it is in scope.

## PR / commit guidance

- Keep commits logically scoped and messages descriptive.
- In the change description, include what changed, why, and verification performed.
- Mention test limitations explicitly when normal validation cannot run.
- Update tests and documentation alongside externally visible behavior changes.
