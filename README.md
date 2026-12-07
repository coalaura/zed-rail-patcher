# Zed activity bar patcher

A single offline Go executable moves Zed’s left-dock buttons into a vertical rail. Project, Git, Debugger, Terminal, Outline, and other left-docked panels keep their native actions, tooltips, badges, and context menus. The rail remains accessible when the dock is closed. Search is a separate Zed status item and stays in its original location.

## Run a release

1. Quit Zed. Download the patcher matching the exact **official stable Zed version**, OS, and CPU architecture of your installation. On an Apple Silicon machine running Intel Zed under Rosetta, choose the Intel asset.
2. Run the file. On Linux and macOS, a raw executable downloaded by a browser may need the executable bit set first, e.g. `chmod +x ./zed-rail-1.31.0-linux-amd64`. Windows assets end in `.exe`.
3. The window shows detection, verification, staging, backup, installation, and completion. A nonstandard location can be selected in the file picker. Reopen Zed after completion.

The patcher contains its payload. It needs write access to the install directory. The normal path never downloads anything, starts Zed, or modifies your settings. Windows uses Win32, macOS uses AppKit, and Linux uses GTK 3 on X11 or Wayland. Linux builds from the default CI runners target Ubuntu 22.04 or compatible distributions with GTK 3. Package-manager rebuilds, Flatpak and Snap images may differ from the official binaries; their hashes or filesystem permissions can prevent installation.

Upstream updates can replace the patched editor. Run the matching patcher for the new version. Run the same patcher with `--restore` to put back the original backup. Running it twice in either mode is safe. The backup sits alongside the target with a `.rail-original-<hash>` suffix. The small lock file can remain there between runs; the OS releases its lock when the process exits.

## Button order

Add this field to your Zed user settings. Existing panel settings control docking and visibility. Only visible left-docked panels appear. Keys omitted from the order follow in their original order. Unknown keys are ignored. Omitting the field keeps Zed’s dock order.

```json
{
  "activity_bar": {
    "button_order": [
      "ProjectPanel",
      "GitPanel",
      "DebugPanel",
      "TerminalPanel",
      "OutlinePanel",
      "CollaborationPanel"
    ]
  }
}
```

## Try the GUI without changing an installation

Install Go 1.23 or later. Linux builds require a C compiler, glibc development files and GTK 3 development libraries (for example, `libgtk-3-dev` on Ubuntu). macOS builds require Xcode Command Line Tools. The Windows patcher uses the Go standard library and needs no C compiler. From the root of the extracted repository, run:

```sh
go test ./...
go run ./cmd/railpatch --demo
```

`--headless` prints the same progress and exit status to the terminal. `--target PATH` selects a specific target. The target is the actual `Zed.exe` on Windows, `libexec/zed-editor` on Linux, or the whole `Zed.app` on macOS. The CLI shim in a `bin` directory is a different executable.

## Build a patcher locally

Install Python 3.9+, Git, Go and the dependencies for the pinned Zed release. Use rustup so Cargo honors upstream’s `rust-toolchain.toml`. Zed is a large native build. Allow substantial free disk space, memory and time. Use a native host of the target architecture. macOS 1.31 builds require the macOS 26 SDK. Windows needs MSVC for the target, its Spectre libraries, the Windows SDK and PowerShell 7.

```sh
# Exercise the actual GPUI renderer, order, and clicks on two test panels.
python ci/build.py --tag v1.31.0 --ui-test-only

# Build a Linux release executable.
python ci/build.py --tag v1.31.0 --stock ~/.local/zed.app/libexec/zed-editor

# Build on macOS.
python ci/build.py --tag v1.31.0 --stock /Applications/Zed.app
```

On Windows, run this from a Visual Studio developer shell:

```powershell
python ci/build.py --tag v1.31.0 --stock "$env:LOCALAPPDATA\Programs\Zed\Zed.exe"
```

The builder fetches upstream into `upstream/`, or accepts an existing clean checkout at the exact tag with `--upstream PATH`. It applies `patches/rail.patch` in a temporary worktree. It only reads the stock installation supplied through `--stock`. The builder packages a single file in `dist/` and exercises it against a disposable copy of the stock install, including reapplication and restoration. On macOS, supply a complete original app bundle. For Linux and macOS, omitting `--stock` downloads the official release package at **build time**. On Windows that operation is restricted to disposable GitHub Actions jobs because the official release asset is an installer.

[Upstream Linux build instructions](https://zed.dev/docs/development/linux) · [macOS](https://zed.dev/docs/development/macos) · [Windows](https://zed.dev/docs/development/windows)

## Publish from your GitHub repo

Push the extracted repository, including `.github/`, to your default branch. Enable GitHub Actions and allow the release workflow’s `contents: write` permission. The checks workflow tests the Go code on all three operating systems. The stable workflow runs on pushes to main/master, manual dispatch, and a six-hour schedule on the default branch.

The first supported tag is `v1.31.0`. Each scheduled run selects the oldest unpublished stable tag at or above that baseline. A manual run can target a particular tag. A release revision lives in `ci/revision`. Bump it to publish revised assets under fresh release tags. Once all checks pass, CI publishes six standalone executables for amd64 and arm64 on Windows, Linux and macOS, plus an optional corresponding-source archive.

The release gate includes a GPUI interaction test, native compilation, and a real install / repeat / restore round trip on each platform. Conflicting source patches, unrecognized package layouts, failed tests, and failed builds stop publication. Rerun failed jobs for infrastructure errors. For an upstream code change, update the patch against the failing tag and rerun the workflow.

The defaults use public GitHub-hosted runner labels. Available minutes, memory and disk vary by plan. For larger or preconfigured native runners, set repository variables `RAIL_RUNNER_LINUX_AMD64`, `RAIL_RUNNER_LINUX_ARM64`, `RAIL_RUNNER_WINDOWS_AMD64`, `RAIL_RUNNER_WINDOWS_ARM64`, `RAIL_RUNNER_MAC_AMD64`, or `RAIL_RUNNER_MAC_ARM64` to a runner label. The test job accepts `RAIL_TEST_RUNNER`. `RAIL_CARGO_JOBS` controls build parallelism. Windows release CI installs the upstream package into a temporary directory on the runner; use a disposable Windows runner. The tag resolver only builds public stable release tags.

## Payloads and signatures

Windows and Linux payloads contain a deflated stream of literal bytes and references to unchanged stock blocks. Different compilers can change most blocks, so a small Rust patch can still produce a large download. The patcher verifies SHA-256 for both input and staged output. Replacement occurs on the installation’s own filesystem after verification and backup. Only the main editor executable is replaced.

macOS bundles are signed as a unit. CI puts the modified editor into a copy of the official bundle, signs and verifies it, then embeds the compressed bundle. The patcher uses the system’s ditto and codesign tools, verifies the staged bundle, and atomically exchanges directories. Allow space for staging and backup. Signing identity changes can affect macOS permission prompts and Keychain access.

Without publisher credentials, Windows releases are unsigned and macOS releases are ad-hoc signed. For public distribution with your identity, configure a signing runner. Set `RAIL_MAC_SIGN_IDENTITY` to an installed Developer ID Application identity and optionally `RAIL_MAC_NOTARY_PROFILE` to a notarytool keychain profile. CI submits both the application and the patcher when notarization is enabled. Windows accepts `RAIL_WINDOWS_CERT_SHA1` for an installed Authenticode certificate accessible to signtool. Configure credentials in the runner’s protected signing environment. Private keys do not belong in the repository.

The patcher and upstream patch are distributed under GPL-3.0-or-later. Zed retains its upstream copyright and third-party notices. Every published release includes the patched Zed source. GitHub’s tag source also includes the installer and build scripts. This is an independent modification of Zed.
