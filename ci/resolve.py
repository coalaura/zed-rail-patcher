"""Select the oldest unbuilt stable release, or a manually requested tag."""

import json
import os
import re
import urllib.request
from pathlib import Path


def releases(repo):
    page = 1
    while True:
        req = urllib.request.Request(
            f"https://api.github.com/repos/{repo}/releases?per_page=100&page={page}",
            headers={
                "User-Agent": "rail-release",
                "Authorization": "Bearer " + os.environ["GH_TOKEN"],
            },
        )
        with urllib.request.urlopen(req, timeout=60) as r:
            items = json.load(r)
        yield from items
        if len(items) < 100:
            return
        page += 1


def version(tag):
    if re.fullmatch(r"v\d+\.\d+\.\d+", tag):
        return tuple(map(int, tag[1:].split(".")))
    return None


def choose(upstream, published, floor, rev, requested, test_only=False):
    if requested:
        if version(requested) is None:
            raise ValueError("Expected a stable vX.Y.Z tag")
        return requested, test_only or f"{requested}-rail.{rev}" not in published
    candidates = []
    for item in upstream:
        tag = item["tag_name"]
        v = version(tag)
        if item["prerelease"] or item["draft"] or v is None:
            continue
        if v < floor:
            continue
        candidates.append((v, tag))
    if test_only:
        return (max(candidates)[1], True) if candidates else ("", False)
    for _, tag in sorted(candidates):
        if f"{tag}-rail.{rev}" not in published:
            return tag, True
    return "", False


if __name__ == "__main__":
    requested = os.getenv("REQUESTED_TAG", "").strip()
    test_only = os.getenv("TEST_ONLY", "false").lower() == "true"
    verify_release = os.getenv("VERIFY_RELEASE", "false").lower() == "true"
    if test_only and verify_release:
        raise ValueError("Choose either test_only or verify_release")
    rev = Path("ci/revision").read_text().strip()
    if not rev.isdigit():
        raise ValueError("Invalid patch revision")
    published = set()
    if not (test_only or verify_release):
        published = {
            item["tag_name"]
            for item in releases(os.environ["GITHUB_REPOSITORY"])
            if not item["draft"]
        }
    tag, needed = choose(
        releases("zed-industries/zed"),
        published,
        version("v1.31.0"),
        rev,
        requested,
        test_only or verify_release,
    )
    with open(os.environ["GITHUB_OUTPUT"], "a") as f:
        print(
            f"tag={tag}\nrelease={tag}-rail.{rev}\nneeded={str(needed).lower()}\n"
            f"test_only={str(test_only).lower()}",
            file=f,
        )
