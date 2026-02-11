# Docker Build Environment

Lightweight Docker-based build environment for entireio-cli.

## Fork Changes

This fork removes phone-home functionality from the upstream `entireio/cli`:

### Removed: Telemetry

The upstream CLI sends anonymous usage statistics to PostHog (EU endpoint). This fork replaces all telemetry functions with no-ops and removes the consent prompt.

**Files changed:**
- `cmd/entire/cli/telemetry/detached.go`
- `cmd/entire/cli/telemetry/detached_unix.go`
- `cmd/entire/cli/telemetry/detached_other.go`
- `cmd/entire/cli/telemetry/detached_test.go`
- `cmd/entire/cli/setup.go` (consent prompt removed)

### Removed: Version Check

The upstream CLI checks GitHub API every 24 hours for new versions and prompts to update. This fork replaces the version check with a no-op.

**Files changed:**
- `cmd/entire/cli/versioncheck/versioncheck.go`
- `cmd/entire/cli/versioncheck/types.go`
- `cmd/entire/cli/versioncheck/versioncheck_test.go`

### Modified: Version String

The version output now indicates removed features:

```
Entire CLI dev (removed telemetry, version check)
```

**Files changed:**
- `cmd/entire/cli/buildinfo/buildinfo.go`

## Quick Start

```bash
# Build the binary
./build/build.sh build

# Run tests
./build/build.sh test

# Run linter
./build/build.sh lint
```

## Commands

| Command | Description |
|---------|-------------|
| `build` | Build the `entire` binary |
| `test` | Run unit tests |
| `lint` | Run golangci-lint |
| `fmt` | Format code with gofmt |
| `shell` | Interactive shell in container |
| `clean` | Remove binary and Docker image |
| `rebuild` | Force rebuild Docker image |

## Using Make

```bash
make -f build/Makefile build
make -f build/Makefile test
make -f build/Makefile lint
make -f build/Makefile shell
```

## Image Contents

- Go 1.25.6
- golangci-lint 2.8.0
- shellcheck
- git, make, bash
