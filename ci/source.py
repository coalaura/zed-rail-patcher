"""Archive the complete patched upstream source, including initialized submodules."""

import os
import subprocess
import tarfile


def archive(tree, output):
    output.parent.mkdir(exist_ok=True)
    files = subprocess.check_output(
        ["git", "ls-files", "--recurse-submodules", "-z"], cwd=tree
    ).split(b"\0")
    with tarfile.open(output, "w:gz", compresslevel=3) as tar:
        for name in [os.fsdecode(x) for x in files if x] + [
            "crates/workspace/src/rail_test.rs"
        ]:
            p = tree / name
            if not p.is_dir() or p.is_symlink():
                tar.add(p, arcname="zed/" + name, recursive=False)
