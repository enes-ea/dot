# Roadmap

A short, practical list. Check items off as they land.

## Current

Done:

- [x] `dot link` with `links.json` and host profiles
- [x] Arch packages via pacman + paru (AUR)
- [x] Ubuntu 24.04+ packages via apt
- [x] Distro and desktop/server edition detection
- [x] Managed Git repositories
- [x] Cached builds with commit + definition hashes
- [x] `dot update` pipeline
- [x] `dot status` and `dot doctor`
- [x] Package groups: `deps`, `tools`, `dev`, `desktop`, `server`
- [x] `dot install --only <group>`
- [x] Declarative third-party installers
- [x] Colored, aligned terminal output with `--no-color`
- [x] Shell completion command with fish install helper
- [x] Snap intentionally not supported

## Next

Release and integration:

- [x] Push `main` and tag `v0.1.0`
- [x] GitHub Actions workflow: test, vet, build
- [x] Tagged release workflow for `linux/amd64` and `linux/arm64`
- [x] Verify CI passes on GitHub
- [x] Publish the first release
- [x] Add a real `dot.toml` to `.files`
- [x] Replace `bin/dot` with the installed binary or a shim
- [x] Verify `dot doctor`, `dot status`, and `dot install --dry-run` on a real Arch install
- [ ] Verify on Ubuntu 24.04 desktop VM
- [ ] Verify on Ubuntu 24.04 server VM

## Hardening

- [ ] CLI integration tests for `install`, `update`, `status`, and `doctor`
- [ ] `dot prune` to remove stale links no longer in `links.json`
- [ ] Build/repo `depends_on` ordering
- [ ] More apt controls: update-only, upgrade strategy, noninteractive policy
- [ ] Installer preflight: detect interactive commands or missing dependencies
- [ ] Doctor checks for writable `.dot/` state and log directories
- [ ] Port `dot-bootstrap` vendor logic (fish, mpv, yazi) into Go
- [ ] Config validation command (`dot config check`)

## Later

- [ ] Separate Ubuntu config branch/profile for `.files`
- [ ] Optional package manifests per project or role
- [ ] Document a full fresh-machine bootstrap walkthrough

## Non-goals

- Snap support
- Flatpak support
- Automatic PPA or third-party apt repository management
- Uninstall/rollback of packages
- Reimplementing `pacman`, `apt`, or `libalpm`
