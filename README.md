# Zed Rail

A vertical activity bar for [Zed](https://zed.dev). Switch between Project, Git, Debugger, and other left-docked panels, even with the dock closed. The buttons keep Zed’s actions, menus, tooltips, and badges. Set their order and icon size in your existing Zed settings.

## Install

1. Quit Zed. Open [Releases](https://github.com/coalaura/zed-rail-patcher/releases) and choose the release matching your **exact official stable Zed version**.
2. Download the executable for your editor’s OS and architecture. Use `amd64` for Intel/AMD x64 or `arm64` for ARM64, including native Apple Silicon. macOS assets use `darwin`. On Linux and macOS, make the downloaded file executable first, e.g. `chmod +x ./zed-rail-1.31.0-linux-amd64`.
3. Open the installer. It checks the editor and its backups before showing the review page. A stock editor offers **Install activity bar**. A patched or unrecognized editor with a verified backup offers **Restore original**. Check the paths and version, then confirm. Use **Change…** to select another installation.

The patcher runs offline and backs up the original beside the installation. It needs write access to that directory. The Gio interface runs on Windows, macOS, and Linux. On Linux it uses X11 or Wayland, a graphics driver, and GTK 3 for the file picker. Package-manager rebuilds can have different hashes from the official release. Use the release’s `SHA256SUMS` to verify your download.

## Configure the activity bar

Open **Zed: Open Settings File** from the command palette and merge these fields into your settings.

```json
{
  "activity_bar": {
    "icon_size": 22,
    "button_order": ["ProjectPanel", "GitPanel", "DebugPanel", "TerminalPanel"]
  },
  "git_panel": { "dock": "left" }
}
```

`icon_size` defaults to **16** and accepts whole numbers from **12 to 32**, in logical pixels at the default UI scale. The button hit areas and rail width grow with the icons. Changes take effect when you save. This setting is available from **rail.2**.

Only visible left-docked panels appear. Listed panels come first. Other panels keep their relative order, and unknown keys are ignored. `OutlinePanel` and `CollaborationPanel` are also valid keys. Search remains in Zed’s status bar.

## Restore or upgrade

Open the installer again to restore the original editor. Keep the adjacent `.rail-original-…` backup. New installs also save its full SHA-256, Zed version, OS, and architecture in a companion JSON file. The wizard rechecks the backup bytes and verifies macOS bundle signing before replacement.

- **Moving from rail.2 to rail.3 on the same Zed build** — run the new installer, choose **Restore original**, then **Review installation** and **Install activity bar**. Both changes require confirmation.
- **An unknown or missing editor** can be restored from a verified backup. The review shows the installation being replaced and the backup’s Zed version. If several versions are available, select the one you want. Installing Rail requires an exact stock match.
- **After an upstream Zed update**, use the matching installer. A restore point from a different upstream version restores that version. Legacy rail.2 backups can be identified without a companion record.

`--target PATH` selects `Zed.exe` on Windows, `libexec/zed-editor` on Linux, or the whole `Zed.app` on macOS. `--restore` requests recovery only. `--headless` performs the explicit install or restore operation without a GUI. In headless recovery, the installer prefers its own stock version and asks you to use the wizard if the remaining choices are ambiguous. `--demo` previews an install and `--demo --restore` previews a restore.

## Build and release

For the installer alone, use Go 1.24 or newer. Windows supports a pure Go build on both x64 and ARM64. macOS requires the Xcode Command Line Tools. Linux requires the [Gio build dependencies](https://gioui.org/doc/install/linux) and GTK 3 development headers. Run `go test ./...` and `go run ./cmd/railpatch --demo`. After changing the Windows icon or application manifest, run `go generate ./cmd/railpatch` and include both generated resource objects.

To build a complete patcher locally, install [Zed’s native build dependencies](https://zed.dev/docs/development) for the target platform. On Linux, this example uses the official editor in its default user installation.

```sh
python3 ci/build.py --tag v1.31.0 --stock ~/.local/zed.app/libexec/zed-editor
```

For a release, push your changes and dispatch **Stable Zed rail** with the exact upstream tag and **test_only** unchecked. The following command targets Zed 1.31.0.

```sh
gh workflow run release.yml --ref master -f tag=v1.31.0 -f test_only=false
```

Pushes affecting the rail or release workflow run the UI test. A full dispatch or scheduled run tests the rail, builds six native installers, and checks installation, reapplication, and restoration on disposable copies before publication. Releases include the patched Zed source and SHA-256 checksums. `ci/revision` controls the `-rail.N` suffix. The scheduler checks for missing releases every six hours.

Linux and Windows replace the editor executable. macOS replaces the signed app bundle as a unit. Windows builds are unsigned and macOS builds are ad-hoc signed unless the runner has publisher credentials. The release workflow accepts `RAIL_WINDOWS_CERT_SHA1`, `RAIL_MAC_SIGN_IDENTITY`, and `RAIL_MAC_NOTARY_PROFILE` for signing and notarization.

Independent project. The installer and patch are distributed under [GPL-3.0-or-later](LICENSE). Zed retains its upstream notices.

### Release builders

The UI test and license generation start together. The release generates notices from the patched tag once per OS. Apple Silicon also compiles the Intel editor. An x64 Windows builder with the ARM64 MSVC tools compiles the ARM64 editor. The native Intel Mac and Windows ARM64 runners then verify the editor handoff, sign where configured, and build and exercise the installer. The other four targets compile and package on the same runner.

To try a new tag or builder configuration, dispatch a full verification run. This builds all six installers, regenerates the notices on each native target, compares them byte for byte with the shared files, and skips publication. The installers and source are available as workflow artifacts.

```sh
gh workflow run release.yml --ref master -f tag=v1.32.0 -f verify_release=true
```

`RAIL_BUILD_RUNNER_MAC_AMD64` and `RAIL_BUILD_RUNNER_WINDOWS_ARM64` select the cross-build machines. They default to the configured native Mac ARM64 and Windows AMD64 runners. `RAIL_RUNNER_<KEY>` continues to select the native packaging runner. Set `RAIL_CARGO_JOBS_<KEY>` per release target to override `RAIL_CARGO_JOBS`. The shipped defaults use six jobs on the eight-core Mac builder and three elsewhere.

To compare Intel editor compilation on both Mac hosts, supply two distinct stable tags that the current rail patch supports.

```sh
gh workflow run benchmark-mac.yml --ref master -f tag=v1.32.0 -f previous_tag=v1.31.0
```

Each host runs two builds with a fresh Cargo target directory. One starts with an empty local compiler cache. The other seeds its own cache with the previous release, then removes the seed's Cargo outputs. Download the four Cargo timing reports and compare the build totals alongside the cache statistics in the job summaries.
