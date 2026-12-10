# dot

A small bootstrapping and maintenance tool for Arch Linux dotfiles.

It keeps a machine converged to a declarative manifest: symlinked configs,
installed packages, managed Git repositories, builds, and vendor files.

This is a rewrite of the Bash `bin/dot` / `bin/dot-bootstrap` scripts in the
[enes-ea/.files](https://github.com/enes-ea/.files) repository.

## Commands

```text
dot                     Link configs (same as `dot link`)
dot link                Link links.json entries and host profiles
dot install             Install missing official and AUR packages
dot repos               Clone missing repos and fast-forward managed ones
dot build [name...]     Build/install repos whose commit or build changed
dot update              System + AUR update, packages, repos, builds, vendor files
dot status              Show missing packages, repo state, and stale builds
dot doctor              Check dependencies, config, and deployed links
dot version             Print version information
```

Global flags:

| Flag | Meaning |
|------|---------|
| `--root` | Dotfiles root (default `$DOTFILES_DIR` or `~/.files`) |
| `--config` | Manifest path (default `<root>/dot.toml`) |
| `--links` | Link manifest (default `<root>/links.json`) |
| `--dry-run` | Print the plan without changing anything |
| `--yes` / `-y` | Pass `--noconfirm` to pacman/paru |
| `--force` / `-f` | Rebuild even when cached; sync dirty repos |
| `--keep-going` | Continue after failures and report at the end |
| `--backup` | Move existing link targets into `.backups/` |
| `--verbose` / `-v` | Print every executed command |

Update flags: `--no-system`, `--no-aur`, `--no-packages`, `--no-repos`,
`--no-build`, `--no-bootstrap`.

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

Copy [`dot.toml.example`](dot.toml.example) to `dot.toml` in the dotfiles root
and adjust it.

```toml
[packages]
official = ["fish", "kitty", "neovim", "git", "jq", "yazi"]
aur      = ["mango", "mangobar"]

[packages.groups]
dev = ["go", "rustup", "nodejs", "npm"]

[host.laptop]
groups   = ["dev"]
official = ["tlp"]

[repos.mango]
url    = "https://github.com/enes-ea/mango"
dest   = "~/Code/mango"
branch = "main"

[build.mango]
repo    = "mango"
cmd     = "make"
install = "sudo make install"

[update]
system    = true
aur       = true
bootstrap = true
```

The host overlay is selected by `DOT_PROFILE`, then the machine hostname.
`packages` is accepted as an alias for `official` inside host sections.

### Paths and settings

```toml
[settings]
links     = "~/.files/links.json"    # optional
state_dir = "~/.files/.dot"          # optional
bootstrap = "~/.files/bin/dot-bootstrap"
```

Defaults are `<root>/links.json`, `<root>/.dot`, and
`<root>/bin/dot-bootstrap`.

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
- Package operations shell out to `pacman`/`paru`; `libalpm` is not reimplemented.

## Development

```bash
make test
make fmt
make vet
```
