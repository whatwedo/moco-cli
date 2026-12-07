# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.3.1] - 2026-12-07

### Added

- `--data @file.json` reads the request body from a file and `--data @-` from
  stdin, on every command with a request body. Payloads such as base64-encoded
  uploads no longer hit the argument size limit of the shell.

### Fixed

- `--data null` is rejected as an invalid JSON object; combined with a body
  flag it crashed.

## [0.3.0] - 2026-12-07

### Added

- `--date-from` and `--date-to` on `moco purchases list`.
- `--include-disregarded` on `moco invoices list` and `moco invoices locked-list`.
- `--payment-account-id` on `moco invoices create` and the `moco invoice-payments`
  write commands, `--payment-means` on `moco invoices create`.
- `--person-id` on `moco deals list` and `--revenue-category-id` on the
  `moco account-catalog-services` item commands.

### Changed

- Flag help texts follow the current MOCO API v1 spec.

### Removed

- `--with-direct-online-submission` on `moco invoice-bookkeeping-exports create`
  and `moco purchase-bookkeeping-exports create` — use `--trigger-submission`.

### Fixed

- Repeated `--kinds` flags on the `moco reports` commands all take effect; only
  the last value was applied.
- Homebrew no longer warns about the deprecated `postflight` stanza on every
  update.

## [0.2.0] - 2026-08-13

### Added

- Command groups for approvals, offer confirmations, planned purchases, revenue
  categories, todos and user absence requests.

### Changed

- Flags and German help texts across the existing command groups now follow the
  current MOCO API v1 spec.

### Removed

- `moco purchase-orders` — MOCO dropped the endpoint.

## [0.1.1] - 2026-06-07

### Added

- Homebrew installation via the `whatwedo/homebrew-moco` tap
  (`brew install whatwedo/moco`).

### Changed

- `--version` and help now show the program as `moco-cli`.
- Binaries installed with `go install` report the module version via build info.

## [0.1.0] - 2026-06-07

### Added

- Initial release: a command-line client covering all MOCO API v1 endpoints.
- Commands generated from the OpenAPI spec, grouped by tag with verb subcommands
  (`moco projects list`, `moco projects get <id>`, …).
- Authentication via `--endpoint`/`--token` flags or `MOCO_ENDPOINT`/`MOCO_TOKEN`
  environment variables.
- JSON output (`--output json|raw`), suitable for piping into `jq`.
- German command help texts.

[Unreleased]: https://github.com/whatwedo/moco-cli/compare/v0.3.1...HEAD
[0.3.1]: https://github.com/whatwedo/moco-cli/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/whatwedo/moco-cli/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/whatwedo/moco-cli/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/whatwedo/moco-cli/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/whatwedo/moco-cli/releases/tag/v0.1.0
