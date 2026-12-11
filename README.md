# dot

[![CI](https://github.com/enes-ea/dot/actions/workflows/ci.yml/badge.svg)](https://github.com/enes-ea/dot/actions/workflows/ci.yml)

A small bootstrapping and maintenance tool for Linux and Windows dotfiles.

It keeps a machine converged to a declarative manifest: symlinked configs,
installed packages, managed Git repositories, builds, installers, and vendor
files.

Supported platforms:

| Platform | Native packages | Extra | Editions |
|----------|-----------------|-------|----------|
| Arch Linux | `pacman` | `paru` (AUR) | any |
| Ubuntu 24.04+ | `apt` | installers | `desktop`, `server` |
| Windows | `scoop` | installers | terminal tools only |

Snap and Flatpak are intentionally not supported.

This is a rewrite of the Bash `bin/dot` / `bin/dot-bootstrap` scripts in the
[enes-ea/.files](https://github.com/enes-ea/.files) repository.

## Commands

```text
dot                     Link configs (same as `dot link`)
dot link                Link dot.toml [[links]] entries and host profiles
dot prune               Remove deployed links no longer in the manifest
dot install             Install missing native, AUR, and installer packages
dot repos               Clone missing repos and fast-forward managed ones
dot build [name...]     Build/install repos whose commit or build changed
dot update              System update, packages, installers, updaters, repos, builds
dot status              Show platform, packages, installers, updaters, and stale builds
dot config check        Validate dot.toml cross-references
dot doctor              Check dependencies, config, and deployed links
dot completion          Generate or install shell completion
dot version             Print version information
```

`dot build <name>` also runs that build's `depends_on` builds first.

`dot status --json` prints machine-readable state, and
`dot status --exit-code` exits 1 when packages, installers, repositories, or
builds are out of date. Combine them for scripted drift checks.

Package groups can be installed selectively:

```bash
dot install --only deps
dot install --only tools
dot install --only dev
dot install --only tools dev
dot install --group desktop      # add a group to the normal install set
```

See [docs/packages.md](docs/packages.md) for the group model and installer
rules.

Global flags:

| Flag | Meaning |
|------|---------|
| `--root` | Dotfiles root (default `$DOTFILES_DIR` or `~/.files`) |
| `--config` | Manifest path (default `<root>/dot.toml`) |
| `--links` | Legacy link manifest (default `<root>/links.json`) |
| `--distro` | Override detection (`arch`, `ubuntu`, `windows`) |
| `--edition` | Override detection (`desktop`, `server`) |
| `--link-mode` | Link strategy: `auto`, `symlink`, or `copy` |
| `--dry-run` | Print the plan without changing anything |
| `--yes` / `-y` | Non-interactive package manager mode |
| `--force` / `-f` | Rebuild even when cached; rerun installers; sync dirty repos |
| `--keep-going` | Continue after failures and report at the end |
| `--backup` | Move existing link targets into `.backups/` |
| `--verbose` / `-v` | Print every executed command |
| `--no-color` | Disable colors and text styling (also honors `NO_COLOR`) |

Update flags: `--no-system`, `--no-aur`, `--no-packages`, `--no-installers`,
`--no-updaters`, `--no-repos`, `--no-build`, `--no-bootstrap`.

Output is colorized and aligned on interactive terminals. Colors are dropped
automatically when output is piped, and `--no-color` or `NO_COLOR=1` disables
styling entirely.

## Platform detection

`dot` reads `/etc/os-release` and selects `pacman` for Arch or `apt` for
Ubuntu/Debian-family systems. On Windows it selects `scoop`. The desktop/server
edition is detected from the systemd default target, the graphical session, or
Ubuntu metapackages.

Override either value when detection is wrong:

```bash
dot status --distro ubuntu --edition server
dot status --distro windows
dot update --distro arch
```

On Ubuntu and Windows, AUR packages are ignored automatically so a shared
manifest stays valid.

### Windows

Native Windows support is terminal-only:

- Packages come from [Scoop](https://scoop.sh) (`scoop`).
- `dot link` uses directory junctions and file hard links by default, which do
  not require Developer Mode or elevation. `--link-mode copy` copies instead,
  and `--link-mode symlink` uses true symlinks.
- Installers and builds use PowerShell by default. Set `shell = "cmd"`,
  `shell = "sh"`, or another shell per installer/build.
- `dot completion install powershell` writes the script and dot-sources it
  from the user profile.
- Repositories, builds, state, logs, locking, and completion are supported.
- There is no AUR, systemd, pacman, or apt support.

See [`examples/dot.windows.toml`](examples/dot.windows.toml).

## Install

```bash
make build          # ./bin/dot
make install        # installs to ~/.local/bin/dot
```

Or directly:

```bash
go build -trimpath -o bin/dot ./cmd/dot
```

Prebuilt release binaries are published for `linux/amd64`, `linux/arm64`,
`windows/amd64`, and `windows/arm64`:

```bash
curl -fLO https://github.com/enes-ea/dot/releases/latest/download/dot_linux_amd64
curl -fLO https://github.com/enes-ea/dot/releases/latest/download/SHA256SUMS
sha256sum --check --ignore-missing SHA256SUMS
sudo install -Dm755 dot_linux_amd64 /usr/local/bin/dot
dot version
```

## Shell completion

Install completion into the standard per-user directory:

```bash
dot completion install fish   # ~/.config/fish/completions/dot.fish
dot completion install bash   # ~/.local/share/bash-completion/completions/dot
dot completion install zsh    # ~/.local/share/zsh/site-functions/_dot
dot completion install powershell  # script + profile dot-source
dot completion install        # detect from $SHELL
```

Or print a script and place it yourself:

```bash
dot completion fish > ~/.config/fish/completions/dot.fish
dot completion bash > /etc/bash_completion.d/dot
```

Fish picks up `~/.config/fish/completions/dot.fish` automatically on the next
shell start.

## Manifest

Copy one of the platform examples to the dotfiles root as `dot.toml`:

- [`examples/dot.arch.toml`](examples/dot.arch.toml)
- [`examples/dot.ubuntu-desktop.toml`](examples/dot.ubuntu-desktop.toml)
- [`examples/dot.ubuntu-server.toml`](examples/dot.ubuntu-server.toml)
- [`examples/dot.windows.toml`](examples/dot.windows.toml)

Package resolution order:

1. Base `[packages]` entries.
2. The selected distro overlay (`[packages.arch]`, `[packages.ubuntu]`, or
   `[packages.windows]`).
3. A group named after the edition (`desktop` or `server`) when present.
4. The host overlay (`[host.<name>]`, selected by `DOT_PROFILE` or hostname).

```toml
[packages]
official = ["git", "curl"]
aur = ["paru"]                     # Arch only

[packages.arch.groups]
deps = ["base-devel", "pkgconf", "jq"]
tools = ["fish", "neovim", "fzf", "bat"]
dev = ["go", "rustup", "nodejs", "npm"]
desktop = ["fuzzel", "mako"]

[packages.arch.aur_groups]
desktop = ["mango", "mangobar"]

[packages.ubuntu.groups]
deps = ["build-essential", "pkg-config", "jq"]
tools = ["fish", "neovim", "fzf", "bat"]
dev = ["golang-go", "nodejs", "npm"]
desktop = ["kitty", "ubuntu-desktop"]

[host.laptop]
groups = ["deps", "tools", "dev"]   # appended, not exclusive
official = ["tlp"]

[installers.tailscale]
check = "command -v tailscale"
run = "curl -fsSL https://tailscale.com/install.sh | sh"

[repos.mango]
url = "https://github.com/enes-ea/mango"
dest = "~/Code/mango"
branch = "main"

[repos.mangobar]
url = "https://github.com/enes-ea/mangobar"
dest = "~/Code/mangobar"
branch = "main"

[build.mango]
repo = "mango"
cmd = "make"
install = "sudo make install"

[build.mangobar]
repo = "mangobar"
depends_on = ["mango"]
cmd = "make"
install = "sudo make install"
shell = "sh"

[updaters.rustup]
check = "rustup --version"
run = "rustup update"
hint = "install rustup: https://rustup.rs"

[[links]]
type = "dir"
src = "fish"
dst = "fish"

[[links]]
type = "file"
src = "npmrc"
dst = ".npmrc"
root = "home"

[[links]]
type = "file"
src = "themes/*"
dst = "themes/*"

[update]
system = true
aur = true
bootstrap = true
```

Notes:

- AUR groups live in `[packages.aur_groups]` or
  `[packages.arch.aur_groups]` so AUR names are never passed to `pacman`.
- `packages = [...]` inside a host section is accepted as an alias for
  `official`.
- A group referenced by a host must exist in the generic or distro groups.
- Package names differ between distributions; put distro-specific names in the
  matching overlay rather than the generic list.
- `depends_on` on repos or builds controls order; cycles and unknown names are
  reported by `dot config check`.
- Installers and builds accept `shell = "sh" | "bash" | "zsh" | "powershell" |
  "pwsh" | "cmd"`. The platform default is `sh` on Linux and PowerShell on
  Windows.
- Links live in `dot.toml` as `[[links]]`; legacy `links.json` is still read.
- `src` and `dst` support `*`. A `*` in `dst` is replaced by the matching
  segment from `src`, so `themes/*` → `themes/*` preserves filenames.
- `type` is `file`, `dir`, or `auto`. It is checked after wildcard expansion.

### Paths and settings

```toml
[settings]
links     = "~/.files/links.toml"    # optional external link manifest
state_dir = "~/.files/.dot"          # optional
bootstrap = "~/.files/bin/dot-bootstrap"
```

Links are read from `dot.toml` first, then `[settings] links`, then the legacy
`<root>/links.json`. Defaults are `<root>/.dot` and
`<root>/bin/dot-bootstrap`.

## Update pipeline

`dot update` runs, in order:

1. Native system upgrade: `pacman -Syu`, `apt-get update && apt-get upgrade`,
   or `scoop update --all`.
2. AUR upgrade with `paru -Sua` on Arch.
3. Install missing declared packages.
4. Reconcile third-party installers whose check fails.
5. Run configured toolchain and tool updaters.
6. Clone/fetch/fast-forward managed repositories in `depends_on` order.
7. Rebuild repositories whose commit or build definition changed.
8. Run the vendor bootstrap script.

Use the `--no-*` flags or the `[update]` section to skip stages.

Package commands use `sudo` when not running as root on Linux. `--yes` adds
`--noconfirm` for pacman/paru, `-y` for apt, and
`DEBIAN_FRONTEND=noninteractive` for apt. `apt-get update` is run
automatically before installs and upgrades. On Windows, Scoop installs
user-level packages and no elevation is used.

## Installers

Third-party software that is not in apt/pacman uses a tiny declarative
installer:

```toml
[installers.tailscale]
check = "command -v tailscale"
run = "curl -fsSL https://tailscale.com/install.sh | sh"
```

`dot install` runs it only when the check fails. The check must be read-only.
Use `--force` to rerun. See [docs/packages.md](docs/packages.md).

## Updaters

Language toolchains and globally installed tools use declarative updaters:

```toml
[updaters.rustup]
check = "rustup --version"
run = "rustup update"
hint = "install rustup: https://rustup.rs"

[updaters.cargo]
check = "command -v cargo-install-update"
run = "cargo install-update -a"
hint = "install cargo-update: dot install"

[updaters.go]
check = "command -v gup"
run = "gup update"
hint = "install gup: dot install"
```

- `check` is a side-effect-free availability test. If it fails, the updater is
  skipped with a warning.
- `hint` is shown only when the tool is missing. It is never executed.
- `required = true` turns a missing tool into an error.
- `shell` selects the interpreter.
- Pair an updater with an installer so `dot update` installs the missing tool
  before running it.

```toml
[installers.gup]
check = "command -v gup"
run = "go install github.com/nao1215/gup@latest"
```

Use `--no-updaters` to skip the stage.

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
- `dot prune` only removes symlinks recorded in `.dot/links.json` that point
  back inside the dotfiles root.
- The recursive-symlink guard from the Bash deployer is preserved.
- Repositories with uncommitted changes are not pulled unless `--force`.
- Package operations shell out to `pacman`/`paru`, `apt`, or `scoop`; no
  package manager libraries are reimplemented.

## Ubuntu caveat

The tooling supports Ubuntu 24.04+ desktop and server, but the reference
dotfiles in `enes-ea/.files` target an Arch + Wayland setup. On Ubuntu, expect
to adjust package names, skip Arch-only configs, or maintain a separate branch
of configs while sharing this bootstrap tool.

## Documentation

- [Packages and groups](docs/packages.md)
- [Simple overview](docs/index.html)
- [Capabilities overview](docs/capabilities.html)
- [Roadmap and TODO](docs/roadmap.md)

## Development

```bash
make test
make fmt
make vet
```
