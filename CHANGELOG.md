# Changelog

[中文](./CHANGELOG.zh-CN.md)

All notable changes to nano-agent will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v0.1.2] - 2026-12-17

### Fixed

- Load `--config` from the Cobra instance that is actually executing, return a nonzero exit status for invalid `config validate` results, and load the user-level `~/.nano/.env` written by ACP setup.
- Emit a standard `tool_result` and cancelled tool-use event when a V2 approval handler rejects a call.
- Update cron E2E fixtures to use valid schedules while exercising immediate execution through `RunTaskNow`.

## [v0.1.1] - 2026-12-13

### Security

- Route explicit and timeout-converted background shell commands through the same sandbox and filtered environment as foreground commands, with sandbox cleanup on completion, kill, and shutdown.
- Always block sensitive directories under the normalized user HOME, including symlink-resolved paths, while respecting path-segment boundaries.
- Recursively redact secrets from configuration output by default; require `--show-secrets` for unredacted `config show` output and stop echoing secrets from set commands and the ACP setup wizard.
