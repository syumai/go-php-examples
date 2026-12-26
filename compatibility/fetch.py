"""Extract upstream tests from the source commits recorded by Composer."""

import json
import shutil
import subprocess
import tempfile
from pathlib import Path

from suites import root, suites

dest = root / "upstream"
dest.mkdir(exist_ok=True)
for directory in [root.parent / "laravel", root]:
    names = [
        name for name in suites if (name == "laravel/framework") == (directory != root)
    ]
    packages = {
        p["name"]: p
        for p in json.loads((directory / "composer.lock").read_text())["packages"]
    }
    for name in names:
        package = packages[name]
        sha = package["source"]["reference"]
        target = dest / name / sha
        if name.startswith("slim/") or name == "monolog/monolog":
            (target / "vendor").mkdir(exist_ok=True, parents=True)
            (target / "vendor/autoload.php").write_text(
                "<?php return require dirname(__DIR__, 5).'/vendor/autoload.php';\n"
            )
        if (target / ".ready").is_file():
            continue
        print(name, package["version"], sha, flush=True)
        with tempfile.TemporaryDirectory() as tmp:

            def git(*args):
                subprocess.run(["git", "-C", tmp, *args], check=True)

            # Release archives often exclude the upstream test suites.
            git("init", "-q")
            git("remote", "add", "origin", package["source"]["url"])
            git("fetch", "-q", "--depth=1", "--no-tags", "origin", sha)
            git("checkout", "-q", "--detach", sha)
            for folder in ("tests", "Tests"):
                src = Path(tmp) / folder
                if src.is_dir():
                    shutil.copytree(
                        src, target / "tests", dirs_exist_ok=True, symlinks=True
                    )
                    break
        if not any(target.rglob("*Test.php")):
            raise ValueError(f"No tests for {name}")
        (target / ".ready").touch()
