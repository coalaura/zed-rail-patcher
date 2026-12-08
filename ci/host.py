"""Prepare release-only platform dependencies on a disposable hosted runner."""

import os
import subprocess
import sys
from pathlib import Path


def run(*args):
    subprocess.run(args, check=True)


if sys.platform.startswith("linux"):
    if os.getenv("RUNNER_ENVIRONMENT") == "github-hosted":
        # Reclaim preloaded mobile and Haskell SDKs on the disposable hosted image.
        run(
            "sudo",
            "rm",
            "-rf",
            "/usr/local/lib/android",
            "/opt/ghc",
            "/usr/local/.ghcup",
        )
    run("bash", "upstream/script/linux")
    run("sudo", "apt-get", "install", "-y", "libgtk-3-dev", "libwayland-dev", "libx11-xcb-dev", "libxkbcommon-x11-dev", "libegl1-mesa-dev", "libgles2-mesa-dev", "libvulkan-dev")
elif sys.platform == "darwin":
    apps = sorted(
        Path("/Applications").glob("Xcode_26*.app"),
        key=lambda p: [int(n) for n in __import__("re").findall(r"\d+", p.name)],
        reverse=True,
    )
    if apps:
        run("sudo", "xcode-select", "--switch", str(apps[0] / "Contents/Developer"))
    if (
        int(
            subprocess.check_output(
                ["xcrun", "--sdk", "macosx", "--show-sdk-version"], text=True
            ).split(".")[0]
        )
        < 26
    ):
        raise SystemExit("Use a runner with the macOS 26 SDK")
    if subprocess.run(
        ["xcrun", "metal", "-v"], capture_output=True, check=False
    ).returncode:
        run("xcodebuild", "-downloadComponent", "MetalToolchain")
