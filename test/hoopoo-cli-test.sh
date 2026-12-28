#!/bin/bash

set -euo pipefail

ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
CLI="${HOOPOO_BIN:-$ROOT/bin/hoopoo}"
FIXTURES="$ROOT/test/fixtures/legacy"
TMPDIR=""

export LC_ALL=C

pass() {
  printf 'ok - %s\n' "$1"
}

fail() {
  printf 'not ok - %s\n' "$1" >&2
  exit 1
}

cleanup() {
  [[ -n $TMPDIR && -d $TMPDIR ]] && rm -rf "$TMPDIR"
}
trap cleanup EXIT

[[ -x $CLI ]] || fail "hoopoo binary is executable: $CLI"
pass "hoopoo binary is executable"

update_fixtures_enabled() {
  [[ ${UPDATE_FIXTURES:-0} == "1" ]]
}

compare_fixture() {
  local description="$1"
  local fixture="$2"
  shift 2

  "$CLI" "$@" >"$TMPDIR/output" 2>&1 || true
  if update_fixtures_enabled; then
    mkdir -p "$(dirname "$FIXTURES/$fixture")"
    cp "$TMPDIR/output" "$FIXTURES/$fixture"
    pass "$description (updated)"
    return
  fi
  if ! diff -u "$FIXTURES/$fixture" "$TMPDIR/output"; then
    fail "$description"
  fi
  pass "$description"
}

compare_fixture_with_status() {
  local description="$1"
  local fixture="$2"
  local expected_status="$3"
  shift 3

  set +e
  "$CLI" "$@" >"$TMPDIR/output" 2>&1
  local status=$?
  set -e

  if update_fixtures_enabled; then
    mkdir -p "$(dirname "$FIXTURES/$fixture")"
    cp "$TMPDIR/output" "$FIXTURES/$fixture"
    pass "$description (updated)"
    return
  fi
  if (( status != expected_status )); then
    fail "$description (exit $status, expected $expected_status)"
  fi
  if ! diff -u "$FIXTURES/$fixture" "$TMPDIR/output"; then
    fail "$description"
  fi
  pass "$description"
}

TMPDIR=$(mktemp -d)

compare_fixture "main help matches legacy" main-help.txt --help
compare_fixture "bare main help matches legacy" main-help-bare.txt
compare_fixture "short main help matches legacy" main-help-short.txt -h
compare_fixture "commands listing matches legacy" commands.txt commands
compare_fixture "commands --all matches legacy" commands-all.txt commands --all
compare_fixture "commands --json matches legacy" commands.json commands --json
compare_fixture "commands --all --json matches legacy" commands-all.json commands --json --all
compare_fixture "commands --markdown matches legacy" commands-markdown.txt commands --markdown
compare_fixture "commands --help matches legacy" commands-help.txt commands --help
compare_fixture_with_status "commands --check matches legacy diagnostics" commands-check.txt 0 commands --check
compare_fixture_with_status "unknown command matches legacy" unknown.txt 127 bogus
compare_fixture_with_status "unknown command suggestion matches legacy" unknown-suggestion.txt 127 the

python3 - "$CLI" "$FIXTURES" "$TMPDIR" <<'PY'
import json
import os
import subprocess
import sys

cli, fixtures, out = sys.argv[1:4]
data = json.load(open(f"{fixtures}/commands.json"))
commands = data["commands"]

with open(f"{out}/command-help.txt", "w") as f:
    for c in sorted(commands, key=lambda c: c["binary"]):
        args = c["route"].split()[1:] + ["--help"]
        p = subprocess.run([cli] + args, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
        f.write(f"=== {c['binary']} ===\n")
        f.write(p.stdout)
        f.write(f"--- exit {p.returncode} ---\n")

with open(f"{out}/command-json.txt", "w") as f:
    for c in sorted(commands, key=lambda c: c["binary"]):
        args = c["route"].split()[1:] + ["--help", "--json"]
        p = subprocess.run([cli] + args, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
        f.write(f"=== {c['binary']} ===\n")
        f.write(p.stdout)
        f.write(f"--- exit {p.returncode} ---\n")

aliases = []
for c in commands:
    for a in c["aliases"]:
        aliases.append((c["binary"], a))
with open(f"{out}/alias-help.txt", "w") as f:
    for binary, a in sorted(aliases):
        args = a.split()[1:] + ["--help"]
        p = subprocess.run([cli] + args, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
        f.write(f"=== {a} ({binary}) ===\n")
        f.write(p.stdout)
        f.write(f"--- exit {p.returncode} ---\n")

os.makedirs(f"{out}/group-help", exist_ok=True)
groups = set()
for c in commands:
    groups.add(c["group"])
for g in sorted(groups):
    p = subprocess.run([cli, g, "--help"], text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    open(f"{out}/group-help/{g}.txt", "w").write(p.stdout + f"--- exit {p.returncode} ---\n")
PY

for fixture in command-help.txt command-json.txt alias-help.txt; do
  if update_fixtures_enabled; then
    cp "$TMPDIR/$fixture" "$FIXTURES/$fixture"
    pass "legacy parity: $fixture (updated)"
    continue
  fi
  if ! diff -u "$FIXTURES/$fixture" "$TMPDIR/$fixture"; then
    fail "legacy parity: $fixture"
  fi
  pass "legacy parity: $fixture"
done

if update_fixtures_enabled; then
  rm -rf "$FIXTURES/group-help"
  cp -r "$TMPDIR/group-help" "$FIXTURES/group-help"
  pass "legacy parity: group help (updated)"
else
  if ! diff -ru "$FIXTURES/group-help" "$TMPDIR/group-help"; then
    fail "legacy parity: group help"
  fi
  pass "legacy parity: group help"
fi

output=$(CLI="$CLI" python3 - <<'PY'
import json
import os
import subprocess

cli = os.environ["CLI"]
commands = json.loads(subprocess.check_output([cli, "commands", "--json"], text=True))["commands"]
assert len(commands) >= 200, len(commands)
assert all(c["summary"] != "undocumented" for c in commands)
assert all(
  hasattr(c, "__getitem__")
  for c in commands
)
assert all(
  "binary" in c and "filename_route" in c and "routes" in c
  and "legacy" not in c and "usage" not in c and "visibility" not in c
  and "mutates" not in c and "interactive" not in c
  for c in commands
)
assert any(c["binary"] == "hoopoo-capture-screenshot" and "hoopoo screenshot" in c["aliases"] for c in commands)
assert any(c["binary"] == "hoopoo-refresh-pacman" and c["requires_sudo"] for c in commands)
assert any(c["binary"] == "hoopoo-pkg-add" and c["route"] == "hoopoo pkg add" for c in commands)
print("ok")
PY
)
[[ $output == "ok" ]] || fail "commands --json metadata checks"
pass "commands --json metadata checks"

output=$(HOOPOO_PATH="$ROOT" "$CLI" version version)
[[ -n $output ]] || fail "safe command dispatch"
pass "safe command dispatch"

ln -s "$CLI" "$TMPDIR/hoopoo-chromium-ytdlp-host"
"$TMPDIR/hoopoo-chromium-ytdlp-host" </dev/null
pass "argv[0] binary routing"

python3 - "$ROOT" "$FIXTURES" <<'PY'
import json
import os
import re
import sys

root, fixtures = sys.argv[1:3]
keys = sorted({c["binary"] for c in json.load(open(f"{fixtures}/commands-all.json"))["commands"]}, key=len, reverse=True)
token = re.compile(
  r"(?<![A-Za-z0-9-])(" + "|".join(map(re.escape, keys)) + r")"
  r"(?![A-Za-z0-9-])(?!\.(?:service|timer|so|conf|desktop|json|log))"
)
skip_patterns = ["node_modules/", ".git/", "test/fixtures/", "__pycache__/", ".local/", "test/hoopoo-cli-test.sh"]
skip_files = {"AGENTS.md"}
# ONLY skip valid file extensions, registry Key field, test file, and file path construction
skip_line_patterns = [
    r'\bKey:\s*"hoopoo-',          # Registry Key field definition ONLY
    r'case\s+"hoopoo-qt"',         # hoopoo-qt exception in Makefile
    r'hoopoo-qt',                  # Qt binary (separate)
    r'hoopoo-waybar-taskbar\.so',  # CFFI module
    r'c\["binary"\]\s*==\s*"hoopoo-',  # Test assertions checking binary field
    r'ln -s.*"\$TMPDIR/hoopoo-',   # Test symlink creation in temp dir
    r'"\$TMPDIR/hoopoo-',          # Test executing temp symlink
    r'filepath\.Join.*"hoopoo-chromium-ytdlp-host"',  # Actual file path to native host binary
]
skip_line_re = re.compile("|".join(skip_line_patterns))

hits = []
for current, dirs, files in os.walk(root):
    # Filter out skip patterns
    dirs[:] = [d for d in dirs if not any(d.startswith(skip.rstrip('/')) for skip in skip_patterns)]
    rel_current = os.path.relpath(current, root)
    if any(rel_current.startswith(skip.rstrip('/')) for skip in skip_patterns):
        continue
    
    for name in files:
        if name in skip_files or name.endswith(".md") or name == "hoopoo-cli-test.sh":
            continue
        path = os.path.join(current, name)
        try:
            text = open(path, errors="replace").read()
        except OSError:
            continue
        for number, line in enumerate(text.splitlines(), 1):
            # Skip lines with legitimate dashed names
            if skip_line_re.search(line):
                continue
            match = token.search(line)
            if match:
                hits.append(f"{os.path.relpath(path, root)}:{number}: {match.group(1)}")
if hits:
    print("\n".join(hits), file=sys.stderr)
    sys.exit(1)
PY
pass "no dashed command references remain"

(cd "$ROOT" && go run ./tools/gengoregistry -check)
pass "generated command registry is in sync"

(cd "$ROOT" && go run ./tools/genqtregistry -check)
pass "generated Qt command registry is in sync"
