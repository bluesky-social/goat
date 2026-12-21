
# CHANGELOG

All notable changes to this project will be documented in this file. The format
is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

## [UNRELEASED]

### Changed

- updated `go-didplc` dependency

## [0.2.11] - 2026-12-14

Note: this release does not include spaces sub-command.

### Fixed

- pds admin account create: use pre-configured non-SSRF client
- explicit `--pds-host` (or `PDS_HOST`) overrides SSRF protections for other commands

### Changed

- updated indigo dependency
- by default handle DNS TXT resolution will not attempt authoritative DNS fallback

## [0.3.0-beta] - 2026-12-06

This release adds basic spaces support (`goat space ...`). See SPACES.md for details.

There are a few known issues that need to be addressed:

- Some HTTP Message Signatures are constructed and compared as bare strings, without flexibility to order and formatting. This means `goat` will not interoperate with some valid space host and repo host implementations.
- Some gaps in integrity and limit validation.

## [0.2.10] - 2026-11-25

### Added

- syntax: space-ref and space-uri parse commands

### Updated

- bump indigo dependency, bringing basic spaces support

### Fixed

- firehose: include repo DID in `--ops` output
- don't ignore provided username if password is empty

## [0.2.9] - 2026-11-05

### Fixed

- xrpc sub-command argument parsing with multiple separators in the same arg string

### Added

- star sub-command for DRISL STAR files
- car sub-command for DRISL CAR files

## [0.2.8] - 2026-10-26

### Fixed

- bump indigo dependency, bringing patches for working with untrusted firehose and CAR files

## [0.2.7] - 2026-10-20

### Fixed

- `xrpc` streams non-JSON responses unchanged to redirected stdout instead of attempting to decode them as JSON; warns with the MIME type before refusing non-JSON output to terminals unless explicitly allowed
- updated go toolchain to v1.27.3 for [CVE-2026-111943](https://emudhra.we-have-a-problem.com/)

### Added

- `xrpc -o/--output FILE` saves the raw response body; `-o -` writes raw output to stdout, including terminals

## [0.2.6] - 2026-10-12

### Fixed

- `plc dump` HTTP response cleanup in loop
- corrected multiple error and warning messages
- consistent PLC configuration with `lex` commands
- `resolve` works correctly with un-normalized handles
- `blob export` reports partial failure
- resumed login sessions have new tokens persisted to disk
- corner-case error handling with account migration
- reject unsafe `blob export` file paths
- `lex pull` wasn't passing through file write errors
- exit when directory creation fails

### Added

- visual legend for `lex status` icons

### Changed

- tweaked API timeouts, now defaulting to 30 seconds
- updated indigo dependency (several bugfixes)
- updated urfave/cli/v3 dependency

## [0.2.5] - 2026-09-22

### Changed

- improve SSRF protections for identity resolution and API calls
- update indigo dependency
- require Go v1.27

## [0.2.4] - 2026-08-28

### Added

- 'lex lint' filtering by lint name and level
- command to compute blob metadata for local files
- flag to resolve handles when listing PDS accounts

### Changed

- switch capitalization of 'main.version' config value
- require Go v1.26.1
- update indigo dependency

## [0.2.3] - 2026-03-07

### Added

- first version of new 'xrpc' sub-command for calling API endpoints

### Fixed

- resolved a crash with checking lexicon schema changes

## [0.2.2] - 2026-01-28

### Fixed

- resolved a panic with failed account login attempts
- login to inactive accounts is possible (eg, deactivated)
- consistent use of HTTP proxy env vars (via indigo SDK change)

### Added

- PDS admin account creation command (thanks @axfelix)

### Changed

- updated indigo SDK dependency

## [0.2.1] - 2025-12-05

### Added

- ability to specify version string with ldflags ("main.Version=...")

### Changed

- update indigo dependency

## [0.2.0] - 2025-11-30

### Added

- more commands for lexicon management (`goat lex ...`): `lint`, `new`, `check-dns`, `pull`, `breaking`, etc. there were merged from the `glot` command

### Changed

- require Go v1.25
- update indigo dependency
- finish migration from `indigo:xrpc` to `indigo:atproto/atclient` for all HTTP API requests

## [0.1.2] - 2025-10-21

### Changed

- updated `indigo` dependency, for permission-set lexicon parsing and package renames
- start using `indigo:atproto/client` package for some API requests
- update `account` subcommands: `status` renamed to `check-auth`, and `lookup` renamed to `status`
- `pds admin` commands

## [0.1.1] - 2025-08-12

### Changed

- updated to `urfav/cli/v3`, which (finally) makes CLI argument ordering more flexible
- tweaked release build process

## [0.1.0] - 2025-08-12

First tagged release of `goat`.

## [init] - 2025-08-12

Forked this repo from [indigo](https://github.com/bluesky-social/indigo).
