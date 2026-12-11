# Implementation Order

Working plan for two changes:

1. Replace the user-facing `links.json` with TOML links embedded in `dot.toml`.
2. Add declarative updaters for rustup, Cargo, Go, and similar tools.

Internal machine-written files stay JSON:

- `.dot/state.json`
- `.dot/links.json`

Status key:

- `[ ]` not started
- `[~]` in progress
- `[x]` done

---

## Decisions

### Links

- User-facing links live in `dot.toml` as `[[links]]`.
- `type` is kept: `file`, `dir`, or `auto` when omitted.
- `src`, `dst`, `root`, and `glob` are supported.
- `*` wildcards are supported.
- `*` in `src` expands relative to the dotfiles root.
- `*` in `dst` is replaced by captured `src` segments in order.
- `*` does not cross `/`.
- Multiple `*` are substituted in order.
- If `dst` has no `*`:
  - one match links to `dst`
  - multiple matches treat `dst` as a directory and append each basename
- No matches produce a warning, not a failure.
- `**` is not supported initially.
- Legacy `links.json` remains supported temporarily.
- Resolution order:
  1. `[[links]]` in `dot.toml`
  2. `[settings] links = "links.toml"`
  3. `<root>/links.json`
  4. no links configured

### Updaters

- Explicit `[updaters.<name>]` entries, not built-in booleans.
- Fields: `check`, `run`, `shell`, `hint`, `required`.
- Missing updater:
  - warning and skip by default
  - failure only when `required = true`
- `hint` is plain text and is never executed.
- Missing tools are installed through `[installers.*]`.
- `doctor` stays read-only.
- No `doctor --fix`.
- New flag: `dot update --no-updaters`.
- Update order:

```text
system → AUR → packages → installers → updaters → repos → builds → bootstrap
```

---

## Phase 0 — Baseline

- [x] Confirm clean working tree or note unrelated changes.
- [x] Run baseline checks:

```bash
gofmt -l .
go vet ./...
go test ./...
make build
GOOS=windows GOARCH=amd64 go build ./...
GOOS=windows GOARCH=arm64 go build ./...
```

- [x] Record current link deployment with `dot link --dry-run`.
- [x] Record current status with `dot status --json`.

---

## Phase 1 — Config foundations

Files:

- `internal/config/config.go`
- `internal/config/validate.go`
- `internal/config/config_test.go`

### Links config

- [x] Add `LinkConfig`:

```go
type LinkConfig struct {
	Type string `toml:"type"`
	Src  string `toml:"src"`
	Dst  string `toml:"dst"`
	Root string `toml:"root"`
	Glob string `toml:"glob"`
}
```

- [x] Add `Links []LinkConfig` to `Config` with tag `toml:"links"`.
- [x] Validate link entries:
  - `src` is required
  - `dst` is required
  - `root` is empty or `home`
  - `type` is empty, `auto`, `file`, or `dir`
- [x] Keep unknown-key rejection.

### Updater config

- [x] Add `UpdaterConfig`:

```go
type UpdaterConfig struct {
	Check    string `toml:"check"`
	Run      string `toml:"run"`
	Shell    string `toml:"shell"`
	Hint     string `toml:"hint"`
	Required bool   `toml:"required"`
}
```

- [x] Add `Updaters map[string]UpdaterConfig` with tag `toml:"updaters"`.
- [x] Initialize nil maps in `Load`.
- [x] Add `UpdaterNames() []string` in stable sorted order.
- [x] Validate:
  - `run` is required
  - `shell` is valid when set
  - `hint` is optional
- [x] Tests for valid and invalid link/updater config.

---

## Phase 2 — Link loading

Files:

- `internal/link/link.go`
- `internal/link/load.go` if a separate loader is cleaner
- `internal/cli/root.go`
- `internal/cli/install.go` (link command)
- `internal/cli/prune.go`

Tasks:

- [x] Make `link.Deploy` and `link.Prune` accept entries directly through `Options`.
- [x] Keep file loading as a fallback helper.
- [x] Add TOML link-file parsing for `[settings] links`.
- [x] Keep JSON link-file parsing for legacy `links.json`.
- [x] In the CLI, resolve entries with this precedence:
  1. `dot.toml` `[[links]]`
  2. `[settings] links` TOML/JSON file
  3. default `<root>/links.json`
  4. empty list
- [x] Convert `config.LinkConfig` to `link.Entry` in one place.
- [x] Ensure `dot link --dry-run` and `dot prune --dry-run` report the same entries.

Tests:

- [x] Embedded `[[links]]` are used.
- [x] `[settings] links = "links.toml"` is used.
- [x] Legacy `links.json` still works.
- [x] Embedded links take precedence over legacy JSON.

---

## Phase 3 — Wildcard expansion

Files:

- `internal/link/link.go`
- `internal/link/link_test.go`

Tasks:

- [x] Expand `src` with `filepath.Glob(filepath.Join(root, src))`.
- [x] Implement capture substitution for `*` in `dst`:
  - split patterns and matches by path separator
  - match one `*` per segment with `path.Match`
  - capture the matched substring
  - substitute captures into `dst` in order
- [x] Reject `dst` with more `*` than captured `src` segments.
- [x] If `dst` has no `*`:
  - one match → use `dst`
  - multiple matches → join `dst` with each basename
- [x] If `src` has no wildcard, preserve current behavior.
- [x] Enforce `type` after expansion:
  - `file` → skip directory matches with a warning
  - `dir` → skip file matches with a warning
  - `auto`/empty → infer
- [x] Warn when a wildcard matches nothing.
- [x] Keep the recursive-symlink guard.
- [x] Keep the existing `glob` behavior for compatibility.

Tests:

- [x] Single `*` in `src` and `dst`.
- [x] Multiple `*` in `src` and `dst`.
- [x] `dst` without `*`, one match.
- [x] `dst` without `*`, multiple matches.
- [x] Type mismatch is skipped.
- [x] No matches warns and does not fail.
- [x] Wildcard does not cross directory separators.

---

## Phase 4 — Link validation and diagnostics

Files:

- `internal/config/validate.go`
- `internal/cli/doctor.go`
- `internal/cli/config.go`

Tasks:

- [x] Check duplicate literal `dst` targets.
- [x] Check invalid `root` values.
- [x] Check empty `src`/`dst`.
- [x] Add `doctor` warnings for:
  - missing link source
  - wildcard matching nothing
  - invalid `type`
- [x] Keep `doctor` read-only.
- [x] Do not run wildcard expansion more than necessary.

Tests:

- [x] `dot config check` catches duplicate destinations.
- [x] `dot config check` catches invalid roots.
- [x] `dot doctor` reports missing sources.

---

## Phase 5 — Migrate the live link manifest

Files outside this repo:

- `~/.files/dot.toml`
- `~/.files/links.json`

Tasks:

- [x] Convert every `links.json` entry to `[[links]]` in `dot.toml`.
- [x] Preserve `type`, `src`, `dst`, `root`, and `glob` values.
- [x] Keep `links.json` temporarily.
- [x] Run:

```bash
dot link --dry-run
dot link
dot prune --dry-run
dot doctor
```

- [x] Compare deployed links before and after.
- [ ] Remove `links.json` only after verification.
- [x] Commit the `.files` migration separately from the `dot` code.

---

## Phase 6 — Updater manager

New package:

- `internal/updater/updater.go`
- `internal/updater/updater_test.go`

Tasks:

- [x] Add `Manager{Runner *runner.Runner}`.
- [x] Add `Available(ctx, cfg) (bool, error)`:
  - empty `check` → true
  - run check through the configured shell
  - check must be side-effect free
- [x] Add `Run(ctx, name, cfg) error`:
  - skip when unavailable
  - run through the configured shell
  - wrap errors with the updater name
- [x] Use existing `runner.OutputShell` and `runner.RunShellIn`.
- [x] Respect dry-run and verbose behavior through `Runner`.

Tests:

- [x] Check succeeds.
- [x] Check fails → unavailable, no error.
- [x] Missing binary reports a useful error.
- [x] Explicit shell is honored.
- [x] `run` receives the expected command.

---

## Phase 7 — Update pipeline

Files:

- `internal/cli/update.go`
- `internal/cli/root.go` if flag help is affected

Tasks:

- [x] Add `--no-updaters`.
- [x] Instantiate `updater.Manager`.
- [x] Resolve `a.Config.UpdaterNames()`.
- [x] Add the updater stage after installers and before repos.
- [x] For each updater:
  - available and run succeeds → success line
  - unavailable and optional → one warning with hint, skip
  - unavailable and required → add to `collect`
  - run fails → existing `--keep-going` behavior
- [x] Avoid duplicate warnings.
- [x] Confirm `--dry-run` prints commands without failing on missing tools.

Suggested output:

```text
updaters
  ✓ rustup
  ✓ cargo
  ! gup: missing — install gup: dot install
```

Tests:

- [x] Updaters run in sorted order.
- [x] `--no-updaters` skips the stage.
- [x] Missing optional updater warns and does not fail.
- [x] Missing required updater fails.
- [x] Failing updater fails unless `--keep-going`.
- [x] Updaters run after installers and before repos/builds.

---

## Phase 8 — Doctor and status

Files:

- `internal/cli/doctor.go`
- `internal/cli/status.go` (optional)

Tasks:

- [x] Add an `updaters` section to `doctor`.
- [x] Show available and missing updaters.
- [x] Show `hint` when missing.
- [ ] Show check/run commands with `--verbose`.
- [x] Mark required missing updaters as problems.
- [x] Never execute `run` from `doctor`.
- [ ] Optionally include configured updater names in `status --json`.
- [x] Do not execute updater checks in normal `status`.

Tests:

- [x] `doctor` reports a missing updater without running it.
- [x] `doctor` respects `required`.
- [x] `status --json` remains valid.

---

## Phase 9 — Documentation

Files:

- `README.md`
- `docs/packages.md`
- new `docs/updaters.md` if the section grows
- `examples/dot.arch.toml`
- `examples/dot.ubuntu-desktop.toml`
- `examples/dot.ubuntu-server.toml`
- `examples/dot.windows.toml`
- `docs/roadmap.md`
- `docs/index.html`
- `docs/capabilities.html`

Tasks:

- [x] Document `[[links]]` with `type`, `src`, `dst`, `root`, `glob`.
- [x] Document wildcard rules and examples.
- [x] Document JSON fallback and removal plan.
- [x] Document `[updaters.<name>]`.
- [x] Document installers as the installation path for missing updater tools.
- [x] Document `--no-updaters`.
- [x] Document update order.
- [x] Add rustup/cargo/go examples.
- [x] Add `dot config check` notes for links and updaters.
- [x] Update roadmap and HTML overview pages.

Example updater pairing:

```toml
[installers.gup]
check = "command -v gup"
run = "go install github.com/nao1215/gup@latest"

[updaters.go]
check = "command -v gup"
run = "gup update"
hint = "install gup: dot install"

[installers.cargo-update]
check = "command -v cargo-install-update"
run = "cargo install cargo-update"

[updaters.cargo]
check = "command -v cargo-install-update"
run = "cargo install-update -a"
hint = "install cargo-update: dot install"

[updaters.rustup]
check = "rustup --version"
run = "rustup update"
hint = "install rustup: https://rustup.rs"
```

---

## Phase 10 — Verification

- [x] `gofmt -w .`
- [x] `gofmt -l .` is empty
- [x] `go vet ./...`
- [x] `go test ./...`
- [x] `make build`
- [x] `GOOS=windows GOARCH=amd64 go build ./...`
- [x] `GOOS=windows GOARCH=arm64 go build ./...`
- [x] `dot config check` on the live manifest
- [x] `dot link --dry-run` on the live manifest
- [x] `dot prune --dry-run` on the live manifest
- [x] `dot doctor` on the live machine
- [x] `dot status --json`
- [x] `dot update --dry-run` with updater entries
- [x] Missing updater warning behavior
- [x] `--no-updaters` behavior

---

## Phase 11 — Commits and release

Suggested atomic commits:

1. `Add TOML link config and parsing`
2. `Add link wildcard expansion and type checks`
3. `Add updater config and manager`
4. `Add updater stage to update pipeline`
5. `Report updaters in doctor`
6. `Add links and updater tests`
7. `Document TOML links and updaters`
8. `.files`: `Move links to dot.toml`

Then:

- [ ] Push `main`.
- [ ] Confirm CI including Windows.
- [ ] Tag the release.
- [ ] Verify release assets and checksums.
- [ ] Install the new binary.
- [ ] Regenerate fish completion if the generated script changed.
- [ ] Add updater entries to the live `.files/dot.toml`.
- [ ] Remove legacy `links.json` after one verified release.
