"""Build one self-contained patcher on its target OS. Build-time dependencies only."""

import argparse
import contextlib
import hashlib
import json
import os
import platform
import re
import shutil
import subprocess
import tarfile
import tempfile
import urllib.request
from pathlib import Path

from source import archive as archive_source

ROOT = Path(__file__).resolve().parents[1]
SYSTEM = {"Linux": "linux", "Windows": "windows", "Darwin": "darwin"}[platform.system()]
# Match the Go compiler selected by the matrix, including on ARM Windows
# where the available Python interpreter can run under x64 emulation.
ARCH = (
    os.getenv("RAIL_NATIVE_ARCH")
    or {
        "AMD64": "amd64",
        "x86_64": "amd64",
        "aarch64": "arm64",
        "arm64": "arm64",
        "ARM64": "arm64",
    }[platform.machine()]
)
CPU = {"amd64": "x86_64", "arm64": "aarch64"}[ARCH]
TRIPLE = (
    CPU
    + {
        "linux": "-unknown-linux-gnu",
        "darwin": "-apple-darwin",
        "windows": "-pc-windows-msvc",
    }[SYSTEM]
)
SUFFIX = ".exe" if SYSTEM == "windows" else ""
UPSTREAM = "https://github.com/zed-industries/zed"


def run(*args, cwd=ROOT, env=None, check=True, **kw):
    return subprocess.run([str(x) for x in args], cwd=cwd, env=env, check=check, **kw)


def digest(p):
    with p.open("rb") as f:
        h = hashlib.sha256()
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def editor(p):
    return p / "Contents/MacOS/zed" if SYSTEM == "darwin" else p


def obtain_source(path, tag):
    if not path.exists():
        run(
            "git",
            "clone",
            "--depth",
            "1",
            "--branch",
            tag,
            "--recurse-submodules",
            "--shallow-submodules",
            UPSTREAM,
            path,
        )
    run("git", "diff", "--quiet", cwd=path)
    run("git", "diff", "--cached", "--quiet", cwd=path)
    head = run(
        "git", "rev-parse", "HEAD", cwd=path, capture_output=True, text=True
    ).stdout
    ref = run(
        "git", "rev-parse", tag + "^{commit}", cwd=path, capture_output=True, text=True
    ).stdout
    if head != ref:
        raise SystemExit(f"{path} must point at {tag}")
    if (path / "crates/zed/RELEASE_CHANNEL").read_text().strip() != "stable":
        raise SystemExit("Expected a stable upstream tag")
    # Change only the throwaway worktree. An interrupted build can be retried.
    if (path / "crates/workspace/src/rail_test.rs").exists():
        raise SystemExit("Unexpected untracked rail_test.rs in upstream checkout")


@contextlib.contextmanager
def patched_checkout(source, tag, scratch):
    obtain_source(source, tag)
    # Each Actions job has its own workspace. Reuse its source path across runs
    # so compiler inputs don't change just because the scratch directory did.
    parent = scratch.parent if os.getenv("GITHUB_ACTIONS") == "true" else scratch
    tree = parent / "zed"
    run("git", "worktree", "add", "--detach", tree, tag, cwd=source)
    try:
        run("git", "submodule", "update", "--init", "--recursive", cwd=tree)
        patch = ROOT / "patches/rail.patch"
        run("git", "apply", "--check", patch, cwd=tree)
        run("git", "apply", patch, cwd=tree)
        yield tree
    finally:
        # A generated working tree may contain initialized submodules.
        run("git", "worktree", "remove", "--force", "--force", tree, cwd=source)


def download(tag, name, dest):
    req = urllib.request.Request(
        "https://api.github.com/repos/zed-industries/zed/releases/tags/" + tag,
        headers={"User-Agent": "zed-rail-build"},
    )
    if os.getenv("GH_TOKEN"):
        req.add_header("Authorization", "Bearer " + os.environ["GH_TOKEN"])
    with urllib.request.urlopen(req, timeout=60) as response:
        release = json.load(response)
    asset = next(a for a in release["assets"] if a["name"] == name)
    file = dest / name
    with (
        urllib.request.urlopen(asset["browser_download_url"], timeout=120) as src,
        file.open("wb") as out,
    ):
        shutil.copyfileobj(src, out)
    if file.stat().st_size != asset["size"] or (
        asset.get("digest") and "sha256:" + digest(file) != asset["digest"]
    ):
        raise SystemExit("Official release asset failed verification")
    return file


def official(tag, scratch):
    if SYSTEM == "linux":
        archive = download(tag, "zed-linux-" + CPU + ".tar.gz", scratch)
        target = scratch / "stock-editor"
        with tarfile.open(archive, "r:gz") as tar:
            members = [
                m
                for m in tar
                if m.isfile() and m.name.lstrip("./") == "zed.app/libexec/zed-editor"
            ]
            if len(members) != 1:
                raise SystemExit("Unexpected official Linux bundle layout")
            with tar.extractfile(members[0]) as src, target.open("wb") as out:
                shutil.copyfileobj(src, out)
        target.chmod(0o755)
        return target
    if SYSTEM == "windows":
        if os.getenv("GITHUB_ACTIONS") != "true":
            raise SystemExit(
                "For local Windows builds, pass --stock C:\\path\\to\\Zed.exe"
            )
        setup = download(tag, "Zed-" + CPU + ".exe", scratch)
        folder = scratch / "stock-install"
        run(
            setup,
            "/VERYSILENT",
            "/SUPPRESSMSGBOXES",
            "/SP-",
            "/NORESTART",
            "/CURRENTUSER",
            "/NOICONS",
            "/TASKS=",
            "/DIR=" + str(folder),
        )
        return folder / "Zed.exe"
    dmg = download(tag, "Zed-" + CPU + ".dmg", scratch)
    mount = scratch / "mount"
    mount.mkdir()
    run("hdiutil", "attach", "-readonly", "-nobrowse", "-mountpoint", mount, dmg)
    try:
        app = scratch / "stock" / "Zed.app"
        app.parent.mkdir()
        run("ditto", mount / "Zed.app", app)
    finally:
        run("hdiutil", "detach", mount)
    return app


def build_editor(tree, env, target):
    if SYSTEM == "windows":
        run(
            "pwsh",
            "-NoProfile",
            "-File",
            "script/generate-licenses.ps1",
            cwd=tree,
            env=env,
        )
    else:
        run("bash", "script/generate-licenses", cwd=tree, env=env)
    args = [
        "cargo",
        "--config",
        ".cargo/bundle-config.toml",
        "rustc" if SYSTEM == "linux" else "build",
        "--locked",
        "--release",
        "--target",
        TRIPLE,
        "--package",
        "zed",
        "--bin",
        "zed",
    ]
    if SYSTEM == "linux":
        # Follow the upstream Linux bundler on the final, memory-intensive link.
        args.extend(["--", "-C", "linker=clang", "-C", "link-arg=-fuse-ld=lld"])
    run(*args, cwd=tree, env=env)
    binary = target / TRIPLE / "release" / ("zed" + SUFFIX)
    if SYSTEM == "darwin":
        run("strip", "-S", "-x", binary)
    return binary


def notarize(path, scratch):
    profile = os.getenv("MAC_NOTARY_PROFILE")
    if not profile:
        return
    if not os.getenv("MAC_SIGN_IDENTITY"):
        raise ValueError("Notarization needs a Developer ID identity")
    archive = scratch / "notary.zip"
    archive.unlink(missing_ok=True)
    run("ditto", "-c", "-k", "--keepParent", path, archive)
    result = run(
        "xcrun",
        "notarytool",
        "submit",
        archive,
        "--keychain-profile",
        profile,
        "--wait",
        "--output-format",
        "json",
        capture_output=True,
        text=True,
    )
    receipt = json.loads(result.stdout)
    if receipt.get("status") != "Accepted":
        raise RuntimeError(f"Notarization failed: {receipt}")
    if path.is_dir():
        run("xcrun", "stapler", "staple", path)


def sign_windows(path):
    cert = os.getenv("WINDOWS_CERT_SHA1")
    if cert:
        run(
            "signtool",
            "sign",
            "/sha1",
            cert,
            "/fd",
            "SHA256",
            "/tr",
            "http://timestamp.digicert.com",
            "/td",
            "SHA256",
            path,
        )


def package(tree, version, stock, binary, scratch):
    out = ROOT / "dist"
    out.mkdir(exist_ok=True)
    executable = out / f"zed-rail-{version}-{SYSTEM}-{ARCH}{SUFFIX}"
    embedded = ROOT / "cmd/railpatch/bundle.dat"
    args = []
    if SYSTEM == "windows":
        sign_windows(binary)
    if SYSTEM == "darwin":
        app = scratch / "modified" / "Zed.app"
        app.parent.mkdir()
        run("ditto", stock, app)
        dst = editor(app)
        dst.unlink()
        shutil.copy2(binary, dst)
        identity = os.getenv("MAC_SIGN_IDENTITY") or "-"
        options = ["--timestamp", "--options", "runtime"] if identity != "-" else []
        run(
            "codesign",
            "--force",
            "--sign",
            identity,
            *options,
            "--entitlements",
            tree / "crates/zed/resources/zed.entitlements",
            app,
        )
        run("codesign", "--verify", "--strict", "--deep", app)
        notarize(app, scratch)
        zipped = scratch / "modified.zip"
        run("ditto", "-c", "-k", "--keepParent", app, zipped)
        args = ["-app", zipped]
        binary = dst
    run(
        "go",
        "run",
        "-buildvcs=false",
        "./cmd/pack",
        "-version",
        version,
        "-base",
        editor(stock),
        "-editor",
        binary,
        "-os",
        SYSTEM,
        "-arch",
        ARCH,
        "-out",
        embedded,
        *args,
    )
    try:
        ldflags = "-s -w" + (" -H=windowsgui" if SYSTEM == "windows" else "")
        run(
            "go",
            "build",
            "-buildvcs=false",
            "-trimpath",
            "-tags",
            "bundled",
            "-ldflags",
            ldflags,
            "-o",
            executable,
            "./cmd/railpatch",
        )
    finally:
        embedded.unlink(missing_ok=True)
    if SYSTEM == "darwin":
        run("codesign", "--force", "--sign", identity, *options, executable)
        notarize(executable, scratch)
    if SYSTEM == "windows":
        sign_windows(executable)
    # Exercise the exact released executable on a disposable copy of the official target.
    trial = scratch / "trial"
    trial.mkdir()
    test = trial / stock.name
    if SYSTEM == "darwin":
        run("ditto", stock, test)
    else:
        shutil.copy2(stock, test)
    for flags, expected in [
        ([], digest(binary)),
        ([], digest(binary)),
        (["--restore"], digest(editor(stock))),
    ]:
        run(executable, "--headless", "--target", test, *flags)
        if digest(editor(test)) != expected:
            raise SystemExit("Installer round-trip hash mismatch")
    return executable


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--tag", required=True)
    p.add_argument("--upstream", type=Path, default=ROOT / "upstream")
    p.add_argument(
        "--stock", type=Path, help="official editor file, or original Zed.app on macOS"
    )
    p.add_argument("--ui-test-only", action="store_true")
    p.add_argument(
        "--skip-source-archive", action="store_true", help="For UI checks outside a release"
    )
    args = p.parse_args()
    if not re.fullmatch(r"v[0-9]+\.[0-9]+\.[0-9]+", args.tag):
        p.error("expected a stable vX.Y.Z tag")
    version = args.tag[1:]
    build = ROOT / "build"
    build.mkdir(exist_ok=True)
    env = os.environ.copy()
    target = Path(env.get("CARGO_TARGET_DIR", build / "cargo-target")).resolve()
    env.update(
        CARGO_TARGET_DIR=str(target),
        RELEASE_VERSION=version,
        ZED_RELEASE_CHANNEL="stable",
        RELEASE_CHANNEL="stable",
        CARGO_INCREMENTAL="0",
        MACOSX_DEPLOYMENT_TARGET="12.0",
    )
    env.setdefault("CARGO_PROFILE_RELEASE_DEBUG", "0")
    env.setdefault("CARGO_PROFILE_RELEASE_LTO", "false")
    if SYSTEM == "linux":
        env.setdefault("CC", "clang")
        env.setdefault("CXX", "clang++")
    with tempfile.TemporaryDirectory(prefix="rail-", dir=build) as d:
        scratch = Path(d)
        with patched_checkout(args.upstream.resolve(), args.tag, scratch) as tree:
            if args.ui_test_only:
                result = run(
                    "cargo",
                    "test",
                    # Zed's debug asset loader finds the checkout from the test executable.
                    "--target-dir",
                    tree / "target",
                    "--locked",
                    "-p",
                    "workspace",
                    "--lib",
                    "test_rail_order_and_clicks",
                    cwd=tree,
                    env=env,
                    stdout=subprocess.PIPE,
                    text=True,
                    check=False,
                )
                print(result.stdout, end="", flush=True)
                result.check_returncode()
                if not re.search(r"test result: ok\. 1 passed;", result.stdout):
                    raise SystemExit("Rail UI test did not run")
                if not args.skip_source_archive:
                    archive_source(
                        tree, ROOT / "dist" / f"zed-{version}-rail-source.tar.gz"
                    )
                return
            stock = args.stock.resolve() if args.stock else official(args.tag, scratch)
            if not editor(stock).is_file():
                raise SystemExit(f"Could not find official editor at {stock}")
            env["ZED_BUNDLE"] = "true"
            if SYSTEM == "linux":
                env["CARGO_PROFILE_RELEASE_STRIP"] = "symbols"
            binary = build_editor(tree, env, target)
            print(package(tree, version, stock, binary, scratch))


if __name__ == "__main__":
    main()
