# serker

A package manager using github as a source. Serker fetches packages from github and builds them locally. It puts the packages in a custom directory (default = ~/.serk/install/)

Serker was inspired by an old package manager called `serk`. Serk used to have github registries, but still required manifest files. Serker does not require manifest files, making it really flexible (albeit slower).

## Prerequisites

Serker shells out to your local toolchain, and checks for all of these on every run:

- `git` — to clone repositories
- `cmake`, `zig`, and `make` — the supported build systems
- `go` — only needed to build serker itself

If any are missing, serker exits with a `fatal: <tool> not found!` message.

## Install

It's not very hard to install.
```sh
cd serker
go build
sudo mv serker /usr/local/bin/serker
```

## Usage

Serker has a few commands available.
(repo is formatted as `owner/repo`)

| Command | Aliases | Description |
| --- | --- | --- |
| `serker fetch <repo>...` | | Fetches and builds one or more packages from github (concurrently) |
| `serker list` | | Lists all installed packages |
| `serker trash <repo>...` | `remove`, `rm` | Removes one or more packages and their files |
| `serker clean` | `purge` | Purges serker's temporary files |
| `serker env` | | Prints the `export` lines for any install dirs not already on your environment paths |
| `serker help` | | Prints usage information |

Example of installing raylib & enet (built in parallel):
```sh
serker fetch raysan5/raylib lsalzman/enet
```

To remove:
```sh
serker remove raysan5/raylib lsalzman/enet
```

## How it works

When you `fetch owner/repo`, serker:

1. Confirms the repo exists on github.
2. Clones it into a temporary directory.
3. Detects the build system by looking for a build file, in this priority order:
   - CMake — `CMakeLists.txt`
   - Zig — `build.zig`
   - Make — `Makefile`
4. Compiles the project, then installs it into a per-package staging prefix so serker knows exactly which files it produced.
5. Copies those files into the install directory and records them.

When fetching several packages at once, the clone and build steps run concurrently. Re-fetching a package you already have performs a clean reinstall: the old files are removed (only after the new build succeeds) and replaced with the freshly built ones.

### Where things live

| Path | Purpose |
| --- | --- |
| `~/.serk/config.json` | Configuration |
| `~/.serk/install/` | Install root (`bin`, `lib`, `include`, `lib/pkgconfig`) |
| `~/.serk/install/package_list.json` | Tracks which files belong to which package |

## Environment setup

Serker installs into `~/.serk/install/`, which isn't on your shell's search paths by default, so installed binaries, libraries, and headers won't be found until you add them. When any install dirs are missing from your environment, serker reminds you after a fetch and suggests:

```sh
eval "$(serker env)"
```

`serker env` prints the `export` lines for whichever install dirs aren't already on your paths, for example:

```sh
export PATH="$HOME/.serk/install/bin:$PATH"
export PKG_CONFIG_PATH="$HOME/.serk/install/lib/pkgconfig:$PKG_CONFIG_PATH"
export LIBRARY_PATH="$HOME/.serk/install/lib:$LIBRARY_PATH"
export CPATH="$HOME/.serk/install/include:$CPATH"
```

To make them permanent, add the relevant lines (or `eval "$(serker env)"`) to your shell profile (e.g. `~/.zshrc` or `~/.bashrc`).

## Limitations

- No version or tag pinning so  serker builds whatever the default branch currently has.
- The repository must use one of the supported build systems (CMake, Zig, or Make).
- Because everything is built from source, it's slower than manifest-based package managers.
