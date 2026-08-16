# pcopy

`pcopy` copies a project directory while leaving behind dependencies, build output,
caches, local environments, VCS metadata, logs, and common secret files.

It is useful for creating clean project snapshots, sharing source trees, preparing
AI coding context, and copying work between machines without hauling generated
files along. It is written in Go and ships as a single binary with no runtime
dependencies.

## Features

- Sensible exclusions for Node.js, Python, Go, Rust, Java, .NET, mobile, and common build tools
- Project-specific rules from `.pcopyignore`
- Repeatable `--exclude` patterns
- Dry-run and verbose modes
- Live terminal progress with file counts, data volume, throughput, and current path
- Interactive external-drive selection with capacity details and target-folder prompting
- Safe by default: existing files are not overwritten
- Symlinks are preserved rather than followed
- Refuses destinations inside the source tree
- No third-party Go dependencies

## Install

With Go 1.22 or later:

```sh
go install github.com/devlabs/pcopy/cmd/pcopy@latest
```

You can also download a binary from the GitHub Releases page or build locally:

```sh
git clone https://github.com/devlabs/pcopy.git
cd pcopy
make build
```

## Usage

```text
pcopy [options] <source> <destination>
```

Copy the current project into a clean sibling directory:

```sh
pcopy . ../my-project-clean
```

Preview every decision without changing the filesystem:

```sh
pcopy --dry-run --verbose . ../my-project-clean
```

During an interactive copy, `pcopy` displays a live progress line:

```text
[============--------]  60%  312/520 files  18.4 MB/30.7 MB  7.2 MB/s  src/api/client.go
```

Progress is enabled automatically for terminals and disabled when output is
redirected. Use `--progress` to force it or `--progress=false` for quiet output.
Verbose mode prints each decision instead of drawing the progress line.

Add exclusions or permit replacement of existing destination files:

```sh
pcopy --exclude '*.sqlite' --exclude 'fixtures/large/' --overwrite . ../snapshot
```

### Copy to an external drive

Use external mode when the destination is a mounted USB SSD or other external
volume:

```sh
pcopy --external .
```

`pcopy` lists the mounted destinations it can discover, including available
capacity where supported, and asks where the project should be placed:

```text
Available external drives:
  1. Work SSD
     /Volumes/Work SSD  |  412.6 GB free of 1.0 TB
  2. Backup
     /Volumes/Backup  |  82.3 GB free of 500.1 GB
Select drive [1-2]: 1
Target folder on Work SSD [my-project]: snapshots/my-project
Destination: /Volumes/Work SSD/snapshots/my-project
```

The target folder is always resolved inside the selected drive; absolute paths
and `..` traversal are rejected. Existing files still require `--overwrite`.
Mounted-volume discovery uses `/Volumes` on macOS, `/media`, `/run/media`, and
`/mnt` on Linux, and available non-system drive letters on Windows. Some systems
cannot reliably distinguish SSDs from external hard drives, so all discovered
external volumes are shown accurately without assuming their hardware type.

Options:

```text
  --dry-run              show what would be copied without writing files
  --exclude pattern      exclude a glob pattern (repeatable)
  --external             select a mounted external drive and target folder
  --ignore-file path     ignore file relative to source (default .pcopyignore)
  --no-defaults          disable built-in exclusions
  --overwrite            replace files that already exist
  --progress             show copy progress (use --progress=false to disable)
  --verbose              print every copied and skipped path
  --version              print version and exit
```

The contents of the source directory are copied directly into the destination.
An existing destination directory is allowed. Existing files are skipped unless
`--overwrite` is supplied.

## Ignore rules

`.pcopyignore` and `--exclude` accept one glob per line. Empty lines and lines
starting with `#` are ignored.

```gitignore
# Match a directory with this name at any depth
fixtures/

# Match a file name at any depth
*.sqlite

# Match a path relative to the source
docs/private/*
```

Patterns use Go's [`path.Match`](https://pkg.go.dev/path#Match) syntax. Unlike
`.gitignore`, negation rules (`!pattern`) and recursive `**` patterns are not
supported. Use `--no-defaults` when you need full control over exclusions.

Built-in rules cover entries such as `node_modules`, `.venv`, `venv`,
`__pycache__`, `target`, `bin`, `dist`, `build`, `coverage`, `.next`, `.cache`, `.git`,
compiled objects, logs, `.env` files, and private-key files. Run
`pcopy --no-defaults` to copy these entries.

## Development

```sh
make test
make check
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for contribution details.

## License

MIT
