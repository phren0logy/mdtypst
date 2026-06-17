#!/bin/bash
# Minimal assertion helpers for mdtypst tests.
set -u
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MDTYPST="$ROOT/mdtypst"
_pass=0; _fail=0

assert_file()     { if [ -f "$1" ]; then _pass=$((_pass+1)); else echo "  FAIL: missing file $1 ($2)"; _fail=$((_fail+1)); fi; }
assert_no_file()  { if [ ! -e "$1" ]; then _pass=$((_pass+1)); else echo "  FAIL: file should not exist $1 ($2)"; _fail=$((_fail+1)); fi; }
assert_contains() { if grep -qF -- "$2" "$1"; then _pass=$((_pass+1)); else echo "  FAIL: $1 missing [$2] ($3)"; _fail=$((_fail+1)); fi; }
assert_success()  { if "$@" >/dev/null 2>&1; then _pass=$((_pass+1)); else echo "  FAIL: command failed: $*"; _fail=$((_fail+1)); fi; }
assert_failure()  { if "$@" >/dev/null 2>&1; then echo "  FAIL: command unexpectedly succeeded: $*"; _fail=$((_fail+1)); else _pass=$((_pass+1)); fi; }
finish()          { echo "  passed=$_pass failed=$_fail"; [ "$_fail" -eq 0 ]; }

# Create a stub `typst` (and `pdfinfo`) on PATH that logs args to $STUB_LOG.
# Usage: make_stub_typst <dir>; export PATH="<dir>:$PATH"
make_stub_typst() {
  local dir="$1"
  mkdir -p "$dir"
  cat > "$dir/typst" <<'STUB'
#!/bin/bash
echo "$@" >> "${STUB_LOG:-/dev/null}"
case "$1" in
  fonts) printf '%s\n' ${STUB_FONTS:-} ;;
  *) : ;;
esac
exit 0
STUB
  chmod +x "$dir/typst"
}
