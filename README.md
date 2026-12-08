# Zed Rail

A vertical activity bar for [Zed](https://zed.dev). Switch between Project, Git, Debugger, and other left-docked panels, even with the dock closed. The buttons keep Zed’s actions, menus, tooltips, and badges. Set their order and icon size in your existing Zed settings.

## Install

1. Quit Zed. Open [Releases](https://github.com/coalaura/zed-rail-patcher/releases) and choose the release matching your **exact official stable Zed version**.
2. Download the executable for your editor’s OS and architecture. Use `amd64` for Intel/AMD x64 or `arm64` for ARM64, including native Apple Silicon. macOS assets use `darwin`. On Linux and macOS, make the downloaded file executable first, e.g. `chmod +x ./zed-rail-1.31.0-linux-amd64`.
3. Run the patcher. Check the version and installation path in the confirmation dialog, then approve. If detection is ambiguous, select the editor in the file picker. Reopen Zed when the installer finishes.

The patcher runs offline and backs up the original beside the installation. It needs write access to that directory. Linux requires GTK 3. Package-manager rebuilds can have different hashes from the official release. Use the release’s `SHA256SUMS` to verify your download.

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

Run the **same executable** with `--restore` to put back its verified backup. Keep the patcher and the adjacent `.rail-original-…` backup while using a patched installation.

- **When changing patch revisions for the same Zed version**, restore with the old patcher first, then run the new one. If the old patcher or backup is unavailable, reinstall the exact official Zed build before applying the new patch.
- **After Zed updates the stock editor**, use the patcher for the new version.

`--target PATH` selects `Zed.exe` on Windows, `libexec/zed-editor` on Linux, or the whole `Zed.app` on macOS. `--headless` skips the confirmation and prints progress for unattended installs and restores. `--demo` previews the GUI without changing files.

## Build and release

For the installer alone, use Go 1.23+, a C compiler and GTK 3 development libraries on Linux, or the Xcode Command Line Tools on macOS. Windows uses native Win32 controls and embeds its icon at link time. Run `go test ./...` and `go run ./cmd/railpatch --demo`. If you change the Windows icon or application manifest, run `go generate ./cmd/railpatch` and include both generated resource objects.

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
