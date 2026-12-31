# automata-plugin-sdk

Go SDK for building Automata UI plugins: manifest v1/v2 validation, closed TUI/Web/GUI target and capability sets, the JSON-RPC plugin loop, typed helpers, a conformance kit and the schema matrix.

## Status

Pre-1.0, source-only. No Go module registry publication is configured. `dev` is the default integration branch and `main` is release-only. Feature and fix PRs target `dev` and are squash-merged; release PRs target `main` from `dev` with a merge commit. GitHub Actions workflows are currently disabled; run the local gates.

## Build and test

Prerequisites: Go 1.22. No sibling checkout is required for this module.

```sh
go vet ./...
go test ./...
gofmt -l .
```

The local gate also runs shell lint, format checks and builds every main package:

```sh
bash scripts/ci/gates.sh
```

## Package layout

| Package or file            | Contents                                                                                                                                                            |
| -------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `.` (`sdk`)                | Manifest v1/v2 types and validation, closed targets and capabilities, helpers, commands, events, interceptors, automations, `Serve` and the JSON-RPC protocol types |
| `conformance/`             | Deterministic mock host, fixture snapshot, surface applicability assertions, timeout/crash harness switches and diagnostics                                         |
| `examples/command-plugin/` | Buildable sample plugin using the typed SDK registration and command helpers                                                                                        |
| `examples/documents/`      | UI document fixtures validated by `go test`                                                                                                                         |
| `schema.json`              | Versioned schema matrix exported by the Rust host and checked against SDK catalogs by `schema_test.go`                                                              |

## Quickstart

```sh
go test ./...
go build -o /tmp/example-command ./examples/command-plugin
```

Validate plugins in a workspace with the Automata CLI:

```sh
automata extensions plugins validate --root <workspace>
automata extensions plugins validate --root <workspace> --surface tui
```

## Documentation

- Reference: [targets.go](targets.go), [helpers.go](helpers.go), [intercept.go](intercept.go), [commands.go](commands.go), [automation.go](automation.go), [schema.json](schema.json)
- Conformance kit and sample: [conformance/conformance.go](conformance/conformance.go), [examples/command-plugin/main.go](examples/command-plugin/main.go)
- Umbrella docs: [plugin authoring](../automata/docs/plugin-authoring.md), [extensions](../automata/docs/extensions.md), [architecture](../automata/docs/architecture.md), [install](../automata/docs/install.md)

## Contributing

Use Angular commit messages with a DCO `Signed-off-by:` trailer (`git commit -s`), and open PRs against `dev`. See [CONTRIBUTING.md](CONTRIBUTING.md), [GOVERNANCE.md](GOVERNANCE.md) and [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

Install hooks with `bash scripts/install-hooks.sh`. Run `bash scripts/ci/gates.sh`, `bash scripts/gates/config.sh` and `python3 scripts/ci/hygiene.py` before review; a missing tool is exit 2, never green. GitHub Actions workflows are currently disabled.

## Security

Follow [SECURITY.md](SECURITY.md) to report vulnerabilities; do not open a public issue for an exploitable defect.

## License

Licensed under MIT OR Apache-2.0. See [LICENSE-MIT](LICENSE-MIT) and [LICENSE-APACHE](LICENSE-APACHE).
