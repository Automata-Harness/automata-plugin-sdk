# automata-plugin-sdk

Private repository. Go plugin SDK: manifest schema, handshake, capabilities/host effects and target contract.

## Manifest v1/v2 helpers

`targets.go` defines the closed TUI/Web/GUI targets, the closed runtime
capability set (tools, commands, events/hooks, automations, storage) and UI
capability set (pane, block, theme, control, keys), plus `Manifest`,
`ValidateManifest`, `RuntimeCapabilitiesFor`, `UITargetsFor`,
`UICapabilitiesFor` and `DeclaredCapabilities`. Legacy manifests use
`capabilities` and optional `targets`; version-2 manifests declare
`manifest_version = 2` with a `[runtime]` part and explicit `[ui.tui]` /
`[ui.web]` / `[ui.gui]` contributions. Validation rejects unknown parts,
capabilities or surfaces, empty and duplicate declarations, and legacy/v2
field conflicts atomically.

## Conformance kit, examples and validator

`helpers.go` provides constructors for v2 manifests, UI document nodes,
bindings, commands, event subscriptions, interceptors and automations.
`conformance/` provides a deterministic mock host with fixture snapshot,
surface applicability assertions, timeout/crash harness switches and diagnostic
helpers. `examples/command-plugin/main.go` is a buildable sample plugin and
`examples/documents/` contains UI document fixtures validated by `go test`.
`schema.json` is the versioned schema matrix exported by the Rust host
(`automata plugins schema` or the `print_schema` example) and checked against
the SDK catalogs by `schema_test.go`.

Validate plugins from a workspace with
`automata plugins validate --root <workspace> [--surface tui|web|gui]`
(or `automata extensions plugins validate`). See the umbrella
`docs/plugin-authoring.md` for the quickstart, migration guide and version
matrix.

- Pre-production active/default branch: `main` (direct pushes allowed; single squashed `chore: init v0.1` history). Production branch and release policy activates later.
- Commits: Angular format with DCO sign-off; PR title checked with the same checker.
- Required check: `ci-required` (fail-closed aggregate). Local gate: `bash scripts/ci/gates.sh`; hygiene: `python3 scripts/ci/hygiene.py`; commits: `python3 scripts/ci/check_commits.py`.
- All repositories remain private. No crates.io/PyPI/npm/Pages/public release while private; publishing checks are dry-run only.
- Package/module layout and configuration contract: see `docs/` in the umbrella repository and the root plan in `~/.opencode/plan/automata-private-multirepo-todolist.md`.
