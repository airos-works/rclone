# rclone for air/OS (Haiku)

This branch (`airos`) carries the port of rclone to air/OS, a fork of
Haiku. It cross-compiles from Linux for `haiku/amd64`, `haiku/arm64` and
`haiku/riscv64` with a Go toolchain that has Haiku support, without cgo.

## Building

```sh
GOROOT=/path/to/go-haiku GOARCH=amd64 airos/build.sh /path/to/output/rclone
```

`airos/build.sh OUTPUT [PACKAGE]`:

1. runs `go mod vendor` (`vendor/` is not committed and is ignored by git),
2. copies the files under `airos/shims/` into `vendor/`,
3. applies `airos/patches/*.patch` to `vendor/`,
4. builds with `CGO_ENABLED=0 GOOS=haiku -mod=vendor -trimpath
   -tags noselfupdate -ldflags "-s -w -X
   github.com/rclone/rclone/fs.Version=<version>"`.

It is re-runnable (`vendor/` is recreated each time) and stops at the first
error.

Environment:

| Variable | Meaning |
| --- | --- |
| `GOROOT` | Go toolchain with Haiku support. If unset, `go` from `PATH` is used. |
| `GOARCH` | `amd64` (default), `arm64` or `riscv64`. |
| `GOPATH`, `GOCACHE`, `GOMODCACHE`, `GOPROXY`, `GOFLAGS` | Passed through to `go`. |
| `RCLONE_VERSION` | Version to embed. Default: the `VERSION` file plus `-airos`, e.g. `v1.76.0-airos`. |
| `RCLONE_BUILD_TAGS` | Go build tags. Default: `noselfupdate`. |
| `AIROS_SKIP_VENDOR=1` | Reuse the existing patched `vendor/` (to build a second architecture quickly). |

Only `go mod vendor` needs the network, to download modules into
`GOMODCACHE`. It needs the modules of every platform, not only the ones a
Haiku build compiles. With a populated module cache the script works with
`GOPROXY=off`.

## What the fork changes

### Third-party modules (`airos/shims`, `airos/patches`)

`airos/shims/<import path>/` holds Haiku-only files that are added to the
vendored module of that import path. `airos/patches/` holds the few edits
to existing vendored files: build constraints, and one fix that is not
about Haiku (Proton Drive, below).
`airos/shims/go.mod` only keeps the shims out of rclone's own package list
(`./...`); it is not copied.

| Module | Change |
| --- | --- |
| `golang.org/x/sys/unix` | `haiku.go`, `haiku.s`: the subset of the package rclone and its dependencies use, on top of the toolchain's `syscall` package. Adds `Statvfs`/`Fstatvfs`, bound to libroot. |
| `golang.org/x/term` | Terminal state, size and password input through termios (patch + shim). |
| `github.com/gdamore/tcell/v3` | Unix tty driver enabled for Haiku (patch + shim), used by `rclone ncdu`. |
| `github.com/skratchdot/open-golang` | Opens URLs with `/bin/open` instead of `xdg-open` (patch + shim). |
| `github.com/atotto/clipboard` | Uses the `clipboard` command. |
| `github.com/adrg/xdg` | Base directories mapped to the Haiku directory layout. |
| `go.etcd.io/bbolt` | Haiku `mmap` backend: grows the file before mapping it and maps it writable (patch + shim). |
| `github.com/gofrs/flock` | `flock(2)` implementation enabled (patch). |
| `github.com/sirupsen/logrus` | Terminal detection. |
| `github.com/pkg/sftp` | uid/gid/link count from `stat`. |
| `github.com/spf13/afero` | `BADFD` (patch + shim). |
| `github.com/diskfs/go-diskfs` | squashfs file properties from `stat`. |
| `github.com/rclone/Proton-API-Bridge` | Not about Haiku: how the main share of a Proton Drive account is found (patch + shim). An account that has never used Proton Drive has no volume; upstream then asked for a share without an ID, and the sign-in failed with "refusing to follow HTTPS to HTTP redirect". It now fails with an error that says to open drive.proton.me once. An account with more than one volume (photos have their own) gets the volume whose share is of type main. Test: `GOFLAGS=-mod=vendor go test github.com/rclone/Proton-API-Bridge -run TestFindMainShare` in a tree `airos/build.sh` has vendored. |
| `github.com/Azure/azure-sdk-for-go` (`azblob`, `azfile`) | Transfer buffers are plain allocations instead of anonymous memory maps. |

### rclone itself

- `fs/config`: the config file defaults to
  `~/config/settings/rclone/rclone.conf` and the cache directory to
  `~/config/cache/rclone`. `$XDG_CONFIG_HOME` and `$XDG_CACHE_HOME` still
  take precedence when set, and an existing `~/.config/rclone/rclone.conf`
  or `~/.rclone.conf` is still found.
- `backend/local`: `about` (through `statvfs`), metadata including the
  creation time as `btime`, device numbers for `--one-file-system`.
- `lib/diskusage`: disk usage through `statvfs`.
- `lib/buildinfo`: OS version and revision from `uname` for `rclone version`.
- `fs/log`: `--log-file` also captures panics (stderr is redirected).
- `cmd/mount`, `cmd/nfsmount`: stubs, see below.

## Not supported on Haiku

| Feature | Behaviour |
| --- | --- |
| `rclone mount`, `rclone nfsmount` (and with them `--daemon`) | Fail with `mount is not supported on Haiku`. `cmount` and `mount2` are not built, as on other platforms without FUSE. The rc `mount/types` list is empty. |
| `rclone selfupdate` | Not built (`noselfupdate` tag): there are no upstream Haiku binaries. |
| Extended attributes in the local backend (user metadata with `--metadata`) | Not read or written. BFS attributes are not mapped. |
| `atime` in local backend metadata | Not read: BFS does not store an access time. |
| `--syslog` | Fails with `Failed to start syslog: Unix syslog delivery error`. Use `--log-file`. |
| Mount points in the rc `core/disks` list | Only the home directory, `/` and the user directories are listed. |
| Memory mapped transfer buffers in the Azure SDK | Plain allocations are used instead. `--use-mmap` itself works. |

Everything else builds and no backend is left out.

## Notes for users of the binary

- BFS stores modification times in steps of about 0.26 ms. The local
  backend detects this and reports a precision of 1 s, so time comparisons
  ignore differences below one second.
- `bisync` keeps its listings and lock file in
  `~/config/cache/rclone/bisync` regardless of `--cache-dir`; use
  `--workdir` to move them.
- On a volume mounted through the `write_overlay` file system (a live
  system booted from read-only media) removing a directory tree fails with
  `directory not empty`: unlinking a directory returns that error rather
  than `is a directory`, which Go's `os.RemoveAll` does not expect. BFS
  volumes are not affected.
