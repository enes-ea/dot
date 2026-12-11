# Packages and Groups

`dot` keeps package declarations in `dot.toml` at the dotfiles root. Packages
are grouped so you can install only the scope you need.

## Group model

Recommended groups:

| Group | Purpose | Examples |
|-------|---------|----------|
| `deps` | Build/runtime dependencies | `build-essential`, `pkg-config`, `base-devel`, `jq` |
| `tools` | Everyday CLI and desktop tools | `fish`, `neovim`, `fzf`, `bat`, `btop`, `mpv` |
| `dev` | Language toolchains | `go`, `rustup`, `nodejs`, `python3` |
| `desktop` | Desktop/session packages | `kitty`, `ubuntu-desktop`, `mango`, `fuzzel` |
| `server` | Server services | `openssh-server`, `ufw`, `fail2ban`, `chrony` |

The names are conventions, not hard-coded. Use whatever groups fit your setup.

## Resolution order

A normal `dot install` resolves packages in this order:

1. Base `[packages] official` and `[packages] aur`.
2. The distro overlay: `[packages.arch]`, `[packages.ubuntu]`, or
   `[packages.windows]`.
3. The edition group named after the detected edition (`desktop` or `server`).
4. The host overlay groups in `[host.<name>]`.

Groups are looked up in both the generic and distro-specific group tables:

```toml
[packages.groups]          # generic groups for every distro
[packages.arch.groups]     # Arch-only groups
[packages.ubuntu.groups]   # Ubuntu-only groups
[packages.windows.groups]  # Windows (Scoop) groups
```

AUR packages in groups use a separate table so they are not passed to `pacman`
as official packages:

```toml
[packages.arch.aur_groups]
desktop = ["mango", "mangobar", "helium-browser"]
```

## Installing a subset

```bash
dot install --only deps       # only the deps group
dot install --only tools      # only the tools group
dot install --only dev        # only the dev group
dot install --only tools dev  # multiple groups
dot install --only desktop    # force the desktop group
```

`--only` is exclusive: base packages, edition groups, and host groups are not
included. This is useful on a fresh machine or when adding one scope later.

`--group` is additive:

```bash
dot install --group dev       # normal install set plus dev
```

`--only` and `--group` are mutually exclusive.

Inspect before changing anything:

```bash
dot install --only dev --dry-run
dot status
```

## Adding packages

1. Pick the group and distro section.
2. Add the package name there.
3. Run `dot install --only <group> --dry-run`.
4. Run `dot install --only <group>`.

Example:

```toml
[packages.ubuntu.groups]
tools = ["fish", "neovim", "ripgrep", "fzf"]
dev = ["golang-go", "nodejs", "npm"]
```

Keep generic `[packages.groups]` only for names that are identical on every
supported distro. When names differ, use the distro section.

## Installers

Third-party software that is not in apt/pacman is handled by a small installer
section rather than another package manager:

```toml
[installers.tailscale]
check = "command -v tailscale"
run = "curl -fsSL https://tailscale.com/install.sh | sh"
```

Rules:

- `check` is required and must be side-effect free.
- `run` executes only when `check` fails.
- Both run through `sh -c` from the dotfiles root.
- `dot install` reconciles installers after packages.
- `dot update` reconciles installers as a pipeline step.
- `--force` reruns installers even when the check passes.
- `--dry-run` shows the check result and the command without running it.
- `dot status` reports `ok` or `missing`.

A script checked into the repo works too:

```toml
[installers.tailscale]
check = "command -v tailscale"
run = "sh ~/.files/install/tailscale.sh"
```

Prefer official install commands and keep `check` reliable. Avoid installers
that prompt interactively; if one does, run it manually.

`shell` selects the interpreter. It defaults to `sh` on Linux and PowerShell on
Windows:

```toml
[installers.winget-tool]
check = "Get-Command tool"
run = "winget install Example.Tool"
shell = "powershell"
```

## Repository and build order

Repositories and builds may declare `depends_on`. Dependencies always run
first, and ties are ordered alphabetically for reproducibility:

```toml
[repos.lib]
url = "https://github.com/enes-ea/lib"
dest = "~/Code/lib"

[repos.app]
url = "https://github.com/enes-ea/app"
dest = "~/Code/app"
depends_on = ["lib"]

[build.app]
repo = "app"
depends_on = ["lib"]
cmd = "cargo build --release"
shell = "sh"
```

`dot config check` reports unknown dependencies and cycles.

## Links

Links are declared directly in `dot.toml`:

```toml
[[links]]
type = "dir"
src = "fish"
dst = "fish"

[[links]]
type = "file"
src = "npmrc"
dst = ".npmrc"
root = "home"
```

- `type` is `file`, `dir`, or `auto`
- `root` is omitted for the config directory or set to `home`
- `glob` is supported for profile-style links
- legacy `links.json` is still read

Wildcards are supported:

```toml
[[links]]
type = "file"
src = "themes/*"
dst = "themes/*"
```

`themes/nord.toml` links to `themes/nord.toml` under the config directory. A
`*` in `dst` is replaced by the matching `src` segment. If `dst` has no `*`
and multiple files match, `dst` is treated as a directory.

A standalone `links.toml` can be selected with:

```toml
[settings]
links = "links.toml"
```

Precedence: embedded `[[links]]`, then `[settings] links`, then legacy
`links.json`.

## Updaters

Updaters run after installers in `dot update`:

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

Missing tools are skipped with a warning. `required = true` makes a missing
tool fatal. `hint` is plain text and is never executed. Pair an updater with an
installer so the tool is installed before it is updated:

```toml
[installers.gup]
check = "command -v gup"
run = "go install github.com/nao1215/gup@latest"
```

Use `dot update --no-updaters` to skip the stage.

## Windows packages

Windows uses [Scoop](https://scoop.sh). Package names are Scoop manifests, not
winget IDs:

```toml
[packages.windows.groups]
tools = ["fzf", "fd", "ripgrep", "bat", "eza", "zoxide", "neovim"]
dev = ["go", "rustup", "nodejs-lts", "uv", "python"]
```

AUR sections are ignored on Windows. See
[`examples/dot.windows.toml`](../examples/dot.windows.toml).

## Related

- [Roadmap](roadmap.md)
- [README](../README.md)
- Example manifests: [`examples/`](../examples)
