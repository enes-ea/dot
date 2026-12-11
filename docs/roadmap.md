# Roadmap

A short, practical list. Check items off as they land.

## Current

Done:

- [x] `dot link` with TOML `[[links]]`, legacy `links.json`, and host profiles
- [x] TOML links embedded in `dot.toml` with `*` wildcards
- [x] `dot prune` for links no longer in the manifest
- [x] Link modes: `auto`, `symlink`, `copy`; Windows junctions/hardlinks
- [x] Arch packages via pacman + paru (AUR)
- [x] Ubuntu 24.04+ packages via apt
- [x] Windows terminal packages via Scoop
- [x] Distro, OS, and desktop/server edition detection
- [x] Portable locking, signals, and root checks
- [x] Shell abstraction (`sh`, bash, zsh, PowerShell, cmd)
- [x] Managed Git repositories
- [x] Cached builds with commit + definition hashes
- [x] `dot update` pipeline
- [x] `dot status` and `dot doctor`
- [x] `dot status --json` and `dot status --exit-code`
- [x] `dot config check` validation
- [x] Package groups: `deps`, `tools`, `dev`, `desktop`, `server`
- [x] `dot install --only <group>`
- [x] Declarative third-party installers
- [x] Declarative toolchain and tool updaters
- [x] Colored, aligned terminal output with `--no-color`
- [x] Shell completion command with fish and PowerShell install helpers
- [x] Repo/build `depends_on` ordering with cycle detection
- [x] CLI integration tests for link, prune, config check, and status JSON
- [x] Snap intentionally not supported

## Next

Release and integration:

- [x] Push `main` and tag `v0.1.0`
- [x] GitHub Actions workflow: test, vet, build
- [x] Tagged release workflow for Linux
- [x] Verify CI passes on GitHub
- [x] Publish the first release
- [x] Add a real `dot.toml` to `.files`
- [x] Replace `bin/dot` with the installed binary or a shim
- [x] Verify `dot doctor`, `dot status`, and `dot install --dry-run` on a real Arch install
- [ ] Verify on Ubuntu 24.04 desktop VM
- [ ] Verify on Ubuntu 24.04 server VM
- [ ] Verify native Windows (Scoop, junctions, PowerShell completion) on a real machine

## Hardening

- [ ] Package name preflight before invoking pacman/apt/scoop
- [ ] CLI integration tests for `install`, `update`, and `doctor`
- [x] `dot prune` to remove stale links no longer in `links.json`
- [x] Build/repo `depends_on` ordering
- [ ] More apt controls: update-only, upgrade strategy, noninteractive policy
- [ ] Installer preflight: detect interactive commands or missing dependencies
- [ ] Doctor checks for writable `.dot/` state and log directories
- [ ] Port `dot-bootstrap` vendor logic (fish, mpv, yazi) into Go
- [x] Config validation command (`dot config check`)

## Later

- [ ] Separate Ubuntu config branch/profile for `.files`
- [ ] Remove legacy `links.json` support after migration
- [ ] Windows-specific link manifest selection
- [ ] Optional package manifests per project or role
- [ ] Document a full fresh-machine bootstrap walkthrough

## Non-goals

- Snap support
- Flatpak support
- Automatic PPA or third-party apt repository management
- Windows desktop/session management
- Uninstall/rollback of packages
- Reimplementing `pacman`, `apt`, `scoop`, or `libalpm`
