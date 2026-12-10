# dot

A small bootstrapping and maintenance tool for Linux dotfiles.

It keeps a machine converged to a declarative manifest: symlinked configs,
installed packages, managed Git repositories, builds, and vendor files.

Supported platforms:

| Platform | Native packages | Extra | Editions |
|----------|-----------------|-------|----------|
| Arch Linux | `pacman` | `paru` (AUR) | any |
| Ubuntu 24.04+ | `apt` | `snap` | `desktop`, `server` |

This is a rewrite of the Bash `bin/dot` / `bin/dot-bootstrap` scripts in the
[enes-ea/.files](https://github.com/enes-ea/.files) repository.

## Commands

```text
dot                     Link configs (same as `dot link`)
dot link                Link links.json entries and host profiles
dot install             Install missing native, AUR, and snap packages
dot repos               Clone missing repos and fast-forward managed ones
dot build [name...]     Build/install repos whose commit or build changed
dot update              System update, packages, repos, builds, vendor files
dot status              Show platform, missing packages, and stale builds
dot doctor              Check dependencies, config, and deployed links
dot version             Print version information
```

Global flags:

| Flag | Meaning |
|------|---------|
| `--root` | Dotfiles root (default `$DOTFILES_DIR` or `~/.files`) |
| `--config` | Manifest path (default `<root>/dot.toml`) |
| `--links` | Link manifest (default `<root>/links.json`) |
| `--distro` | Override detection (`arch`, `ubuntu`) |
| `--edition` | Override detection (`desktop`, `server`) |
| `--dry-run` | Print the plan without changing anything |
| `--yes` / `-y` | Non-interactive package manager mode |
| `--force` / `-f` | Rebuild even when cached; sync dirty repos |
| `--keep-going` | Continue after failures and report at the end |
| `--backup` | Move existing link targets into `.backups/` |
| `--verbose` / `-v` | Print every executed command |

Update flags: `--no-system`, `--no-aur`, `--no-snap`, `--no-packages`,
`--no-repos`, `--no-build`, `--no-bootstrap`.

## Platform detection

`dot` reads `/etc/os-release` and selects `pacman` for Arch or `apt` for
Ubuntu/Debian-family systems. The desktop/server edition is detected from the
systemd default target, the graphical session, or Ubuntu metapackages.

Override either value when detection is wrong:

```bash
dot status --distro ubuntu --edition server
dot update --distro arch
```

On Ubuntu, AUR packages are ignored automatically so a shared manifest stays
valid. `snap` packages are installed and updated with `snap`.

## Install

```bash
make build          # ./bin/dot
make install        # installs to ~/.local/bin/dot
```

Or directly:

```bash
go build -trimpath -o bin/dot ./cmd/dot
```

## Manifest

Copy one of the platform examples to the dotfiles root as `dot.toml`:

- [`examples/dot.arch.toml`](examples/dot.arch.toml)
- [`examples/dot.ubuntu-desktop.toml`](examples/dot.ubuntu-desktop.toml)
- [`examples/dot.ubuntu-server.toml`](examples/dot.ubuntu-server.toml)

Package resolution order:

1. Generic `[packages]` entries.
2. The selected distro overlay (`[packages.arch]` or `[packages.ubuntu]`).
3. A group named after the edition (`desktop` or `server`) when present.
4. The host overlay (`[host.<name>]`, selected by `DOT_PROFILE` or hostname).

```toml
[packages]
official = ["git", "curl"]
aur = ["paru"]                 # Arch only
snap = ["core"]                # Ubuntu/Snap

[packages.arch]
official = ["pacman"]
[packages.arch.groups]
desktop = ["mango", "fuzzel"]

[packages.ubuntu]
official = ["apt"]
snap = ["snapd"]
[packages.ubuntu.groups]
desktop = ["ubuntu-desktop"]
server = ["openssh-server"]

[host.laptop]
groups = ["desktop"]           # appended, not exclusive
official = ["tlp"]

[repos.mango]
url = "https://github.com/enes-ea/mango"
dest = "~/Code/mango"
branch = "main"

[build.mango]
repo = "mango"
cmd = "make"
install = "sudo make install"

[update]
system = true
aur = true
snap = true
bootstrap = true
```

Notes:

- `packages = [...]` inside a host section is accepted as an alias for
  `official`.
- A group referenced by a host must exist in the generic or distro groups.
- Package names differ between distributions; put distro-specific names in the
  matching overlay rather than the generic list.

### Paths and settings

```toml
[settings]
links     = "~/.files/links.json"    # optional
state_dir = "~/.files/.dot"          # optional
bootstrap = "~/.files/bin/dot-bootstrap"
```

Defaults are `<root>/links.json`, `<root>/.dot`, and
`<root>/bin/dot-bootstrap`.

## Update pipeline

`dot update` runs, in order:

1. Native system upgrade: `pacman -Syu`, or `apt-get update && apt-get upgrade`.
2. AUR upgrade with `paru -Sua` on Arch.
3. `snap refresh` when snap packages are declared.
4. Install missing declared packages.
5. Clone/fetch/fast-forward managed repositories.
6. Rebuild repositories whose commit or build definition changed.
7. Run the vendor bootstrap script.

Use the `--no-*` flags or the `[update]` section to skip stages.

Package commands use `sudo` when not running as root. `--yes` adds
`--noconfirm` for pacman/paru, `-y` for apt, and
`DEBIAN_FRONTEND=noninteractive` for apt. `apt-get update` is run
automatically before installs and upgrades.

## State and logs

- `.dot/state.json` records the last successfully built commit and build
  definition hash per repository.
- `.dot/logs/` contains a log per run.
- `.dot/dot.lock` prevents concurrent mutating runs.

Builds are skipped when both the Git commit and the build definition (command,
install command, directory, env) are unchanged. Use `--force` to rebuild.

## Safety

- `--dry-run` prints the full plan before anything changes.
- Link targets are backed up only with `--backup`; otherwise they are replaced,
  matching the previous behavior.
- The recursive-symlink guard from the Bash deployer is preserved.
- Repositories with uncommitted changes are not pulled unless `--force`.
- Package operations shell out to `pacman`/`paru` or `apt`/`snap`; `libalpm` and
  `apt` libraries are not reimplemented.

## Ubuntu caveat

The tooling supports Ubuntu 24.04+ desktop and server, but the reference
dotfiles in `enes-ea/.files` target an Arch + Wayland setup. On Ubuntu, expect
to adjust package names, skip Arch-only configs, or maintain a separate branch
of configs while sharing this bootstrap tool.

## Development

```bash
make test
make fmt
make vet
```
