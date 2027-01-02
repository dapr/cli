# Running end-to-end (E2E) tests

The CLI E2E tests build and exercise the Dapr CLI against real runtime
installations. All commands below are run from the repository root and use
Bash syntax (for example, Git Bash on Windows).

## Prerequisites

- Follow the [development guide](../../docs/development/development.md) for the
  Go and Make setup. Use the Go version specified in [go.mod](../../go.mod),
  as the E2E workflows do. On Windows with MinGW, use
  `mingw32-make.exe` instead of `make` as described in that guide.
- Make sure Go's binary installation directory is on your PATH (`GOBIN`, or
  the `bin` directory under `GOPATH` when `GOBIN` is unset). The Makefile's
  test targets install and invoke `gotestsum`.
- Allow downloads of Go modules, runtime releases and, for container-based
  tests, container images.
- Use a dedicated, disposable test environment. The self-hosted suite
  uninstalls Dapr (including local runtime files and containers) before and
  after the tests. The Kubernetes suites install and remove Dapr and
  cluster-wide resources, including CRDs. Do not run them against an installation or cluster you use for
  other work.

The E2E targets use the locally built CLI in
`dist/{os}_{arch}/release/` rather than a CLI installed on PATH. Use the normal
release build for your current OS and architecture; do not cross-compile or
use a debug build for these tests.

## Runtime version

Before running the self-hosted or Kubernetes installation tests, set
`DAPR_RUNTIME_PINNED_VERSION` to a Dapr runtime release version (without the
leading `v`). For example:

```bash
export DAPR_RUNTIME_PINNED_VERSION=1.19.1
```

Look up the pinned version in the
[self-hosted E2E workflow](../../.github/workflows/self_hosted_e2e.yaml) and
[KinD E2E workflow](../../.github/workflows/kind_e2e.yaml) for the branch you
are testing. Both workflows currently use the example above as their fallback
and may select a newer release or pre-release for pull requests targeting
`master`. Some tests intentionally exercise the latest stable runtime instead.
A separate `DAPR_DASHBOARD_PINNED_VERSION` is not needed by the current tests.

## Self-hosted tests

The self-hosted suite supports both a slim runtime without containers and a
complete installation. Complete mode requires a working container runtime
that can run Linux containers, such as Docker or Podman. For Podman, ensure
the Docker-compatible API used by the tests is also available. Slim mode
does not require a container runtime. Tests that require containers may be skipped
in slim mode.

To run all self-hosted tests in slim mode, set the runtime version as above
and run:

```bash
export DAPR_E2E_INIT_SLIM=true
export GOLANG_PROTOBUF_REGISTRATION_CONFLICT=warn
make e2e-build-run-sh
```

The protobuf setting matches the self-hosted CI workflow. To run with a
complete installation, unset `DAPR_E2E_INIT_SLIM` (or set it to `false`)
and ensure the container runtime is available. To use Podman, additionally
set `CONTAINER_RUNTIME=podman`; if unset, the CLI uses its default container
runtime. See the self-hosted workflow for platform-specific setup and the
current test matrix. The regular Windows CI leg runs slim mode only; a
separate job covers Docker Desktop on WSL2.

The test suite initializes Dapr itself, so there is no need to run
`dapr init` separately.

To run only the [standalone version test](../e2e/standalone/version_test.go),
keep the same environment variables, build the CLI and select the test by
name:

```bash
make build
go test -tags=e2e -count=1 -timeout 40m -v -run '^TestStandaloneVersion$' ./tests/e2e/standalone
```

Even when selecting one test, the standalone package's
[TestMain](../e2e/standalone/main_test.go) performs installation and cleanup.

## Kubernetes tests

Use a fresh local [KinD cluster](https://kind.sigs.k8s.io/) with a working
container runtime and `kubectl` on PATH. Follow the
[KinD E2E workflow](../../.github/workflows/kind_e2e.yaml) for the node
configuration and supported Kubernetes versions. Make sure the current
Kubernetes context points to the disposable cluster; if you set `KUBECONFIG`,
use a single kubeconfig file. Confirm the context with
`kubectl config current-context` before running tests.

Set the runtime version as described above. To run the non-HA tests:

```bash
export TEST_DAPR_HA_MODE=non-ha
make e2e-build-run-k8s
```

Use `TEST_DAPR_HA_MODE=ha` for high-availability tests, or unset it to allow
both modes.

For upgrade and downgrade tests:

```bash
make e2e-build-run-upgrade
```

These tests select their runtime versions from the constants in
[upgrade_test.go](../e2e/upgrade/upgrade_test.go), rather than
`DAPR_RUNTIME_PINNED_VERSION`. The HA mode setting also applies to this suite.
See the [upgrade E2E workflow](../../.github/workflows/upgrade_e2e.yaml) for
the corresponding CI setup.

## Makefile targets and output

| Build and run | Run tests with an existing build |
| --- | --- |
| `make e2e-build-run-sh` | `make test-e2e-sh` |
| `make e2e-build-run-k8s` | `make test-e2e-k8s` |
| `make e2e-build-run-upgrade` | `make test-e2e-upgrade` |

To run the template-tagged test suites, build first, then use
`make test-e2e-sh-template` for self-hosted mode or
`make test-e2e-k8s-template` for Kubernetes (non-HA mode).
Do not run multiple E2E suites concurrently in the same test environment.

The Makefile writes JSON test results to `test_output.json` by default.
Set `TEST_OUTPUT_FILE` to select a different output file. Set
`E2E_SH_TEST_TIMEOUT` to override the default 40-minute self-hosted timeout
(for example, `E2E_SH_TEST_TIMEOUT=60m`). The Kubernetes and upgrade targets
use 25-minute and 60-minute timeouts respectively.

The CI workflows also test against GitHub Container Registry when
`DAPR_DEFAULT_IMAGE_REGISTRY=ghcr` is set. Leave it unset for Docker Hub.

See the [Makefile](../../Makefile) for the current targets and options.
