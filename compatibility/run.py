"""Compare the same locked PHP projects under PHP CLI and gphp."""

import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

from metrics import Summary, regressions
from suites import arguments, root, runners, suites

tools = root / "tools"
laravel = root.parent / "laravel"
logs = root / "logs"
logs.mkdir(exist_ok=True)
gphp = shutil.which(os.environ.get("GPHP", "gphp"))
if not gphp:
    sys.exit("Install gphp or set GPHP to its executable path")
gphp = str(Path(gphp).resolve())
versions = {}
for directory in [tools, root, laravel, root / "phpunit9", root / "phpunit11"]:
    lock = json.loads((directory / "composer.lock").read_text())
    versions[directory] = {p["name"]: p["version"] for p in lock["packages"]}

report = [
    "# Compatibility results",
    "",
    "Each row runs in a new process. See [the methodology](README.md) for scope and flags.",
    "",
]
failures = []
baseline = json.loads((root / "baseline.json").read_text())
if missing := baseline.keys() - suites.keys():
    sys.exit(f"Missing baseline suites: {sorted(missing)}")



def section(title):
    report.extend(
        [
            "## " + title,
            "",
            "| Package | Check | PHP CLI | gphp |",
            "| --- | --- | --- | --- |",
        ]
    )


def compare(directory, package, label, args, expected, *, suite=False):
    results = []
    for guest in [False, True]:
        engine = "gphp" if guest else "php"
        cmd = [gphp, "run", "-root", ".", "-timeout", "120s"] if guest else ["php"]
        if guest and package == "laravel/framework" and suite:
            cmd.append("-collation")
        env = os.environ.copy()
        if guest and package == "phpstan/phpstan":
            env["USE_ZEND_ALLOC"] = "0"
        with tempfile.TemporaryDirectory(dir=directory) as tmp:
            scratch = "/" + Path(tmp).name if guest else tmp
            env.update(TMPDIR=scratch, COMPOSER_HOME=scratch)
            if guest and package == "symfony/filesystem":
                env.pop("TMPDIR")  # Exercise the interpreter's default scratch directory.
            try:
                p = subprocess.run(
                    cmd + args,
                    check=False,
                    cwd=directory,
                    env=env,
                    stdin=subprocess.DEVNULL,
                    capture_output=True,
                    timeout=150,
                )
                output = (p.stdout + p.stderr).decode(errors="replace")
                code = p.returncode
            except subprocess.TimeoutExpired:
                output, code = "Timed out", 124
        slug = re.sub("[^a-zA-Z0-9]+", "-", package + "-" + label)
        (logs / (slug + "-" + engine + ".txt")).write_text(output)
        match = re.search(expected, output)
        if code == 0 and match:
            result = match.group(0) if suite else "OK"
        else:
            result = "Failed"
            failures.append((package, engine))
            print(output[:500], file=sys.stderr)
        results.append(result)
    owner = (
        (laravel if package == "laravel/framework" else root) if suite else directory
    )
    if suite and all(result != "Failed" for result in results):
        native, guest = map(Summary.parse, results)
        if package in baseline:
            for reason in regressions(native, guest, baseline[package]):
                failures.append((package, reason))
        elif native != guest:
            failures.append((package, "review new suite differences"))
    row = (
        f"| {package} {versions[owner][package]} | {label} | "
        + " | ".join(results)
        + " |"
    )
    print(row, flush=True)
    report.append(row)


section("Upstream tests")
for name, files in suites.items():
    version = versions[root / runners.get(name, "tools")]["phpunit/phpunit"]
    compare(
        root.parent,
        name,
        f"{len(files.split())} files on PHPUnit {version}",
        arguments(name),
        r"Tests: [0-9]+, Assertions: [^\n]+|OK \([0-9]+ tests, [0-9]+ assertions\)",
        suite=True,
    )

section("Library operations")
cases = json.loads(subprocess.check_output(["php", "check.php"], cwd=root))
for name, label in cases.items():
    compare(root, name, label, ["check.php", name], r"\APASS\n\Z")

section("Command-line tools")
for name, label, command, expected in [
    ("phpunit/phpunit", "Version", "phpunit --version", "PHPUnit 13"),
    (
        "phpstan/phpstan",
        "Level 0 analysis",
        "phpstan analyse --no-progress --debug --level=0 fixtures/example.php",
        "No errors",
    ),
    (
        "rector/rector",
        "One rule, dry run",
        "rector process --config fixtures/rector.php --dry-run --debug --no-progress-bar fixtures/example.php",
        "Rector is done",
    ),
    (
        "squizlabs/php_codesniffer",
        "PSR-12",
        "phpcs --report-width=100 --standard=PSR12 fixtures/example.php",
        "Time:",
    ),
    (
        "friendsofphp/php-cs-fixer",
        "Single quote rule, dry run",
        "php-cs-fixer fix --dry-run --using-cache=no --allow-unsupported-php-version=yes --rules=single_quote fixtures/example.php",
        "Found 0 of 1 files",
    ),
    ("composer/composer", "Version", "composer --version", "Composer version"),
    (
        "composer/composer",
        "Validate project",
        "composer validate --no-check-publish --no-interaction",
        "is valid",
    ),
    ("nikic/php-parser", "Dump AST", "php-parse fixtures/example.php", "Stmt_Echo"),
    ("seld/jsonlint", "Validate JSON", "jsonlint fixtures/valid.json", "Valid JSON"),
]:
    compare(tools, name, label, ("vendor/bin/" + command).split(), expected)
compare(
    root,
    "symfony/yaml",
    "Validate YAML",
    ["vendor/bin/yaml-lint", "tools/fixtures/valid.yaml"],
    "valid syntax",
)
compare(
    laravel,
    "laravel/framework",
    "Artisan route list",
    ["artisan", "route:list", "--json"],
    "WalkController",
)
(root / "RESULTS.md").write_text("\n".join(report) + "\n")
if failures:
    sys.exit(f"Unexpected failures: {failures}")
