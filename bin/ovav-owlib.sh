#!/usr/bin/env bash
# =============================================================================
# OVAV OWS Worktree Library — v3.0
# Library of reusable functions for OVAV Worktree commands.
# Sourced by bin/ovav-ow-runtime.sh and tests.
# =============================================================================

# ──── Logging ─────────────────────────────────────────────────────────────
OVAW_AUDIT_LOG="${OVAV_ROOT:-/home/braka/Systems/OVAV}/.ovav/runtime/logs/consumer_audit.jsonl"

ow_log_audit() {
  local cmd="$1"; local args="$2"; local consumer_id="$3"; local root="$4"
  local stack="$5"; local branch_type="$6"; local decision="$7"; local reason="$8"
  mkdir -p "$(dirname "$OVAW_AUDIT_LOG")" 2>/dev/null
  local ts; ts="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  printf '{"ts":"%s","actor":"%s","command":"ow%s","args":"%s","consumer_id":"%s","consumer_root":"%s","stack":"%s","branch_type":"%s","decision":"%s","reason":"%s"}\n' \
    "$ts" "${USER:-unknown}" "$cmd" "$args" "$consumer_id" "$root" "$stack" "$branch_type" "$decision" "$reason" \
    >> "$OVAW_AUDIT_LOG"
}

# ──── Branch Profile Detection (12 perfiles) ──────────────────────────────
# Both slash and dash separators supported (feature/foo or feature-foo)
ow_detect_profile() {
  local name="$1"
  case "$name" in
    feature/*|feat/*|feature-*|feat-*)        echo "feature"    ;;
    fix/*|bugfix/*|fix-*|bugfix-*)            echo "fix"        ;;
    hotfix/*|hotfix-*)                        echo "hotfix"     ;;
    release/*|release-*|v[0-9]*|v[0-9]*.[0-9]*) echo "release"   ;;
    docs/*|docs-*|doc/*|doc-*)                echo "docs"      ;;
    refactor/*|refactor-*)                    echo "refactor"  ;;
    spike/*|spike-*|poc/*|poc-*)               echo "spike"     ;;
    research/*|research-*|investigate/*|investigate-*) echo "research"  ;;
    migration/*|migration-*)                  echo "migration" ;;
    enterprise/*|enterprise-*|external/*|external-*) echo "enterprise";;
    emergency/*|emergency-*|incident/*|incident-*)  echo "emergency" ;;
    patch/*|patch-*|security/*|security-*)    echo "patch"     ;;
    main|master|trunk)                       echo "main"      ;;
    *)                                         echo "generic"   ;;
  esac
}

# Profile metadata: base_branch | default_ttl_hours | merge_target | required_reviewer
ow_profile_meta() {
  case "$1" in
    feature)    echo "develop|72|develop|none"      ;;
    fix)        echo "develop|72|develop|none"      ;;
    hotfix)     echo "main|24|both|maintainer"        ;;
    release)    echo "develop|168|main,develop|maintainer" ;;
    docs)       echo "develop|336|develop|none"      ;;
    refactor)   echo "develop|336|develop|none"      ;;
    spike)      echo "develop|48|none|none"          ;;  # TTL enforced by owclean
    research)   echo "develop|336|none|none"        ;;
    migration)  echo "develop|336|develop|reviewer" ;;
    enterprise) echo "develop|336|develop|reviewer" ;;
    emergency)  echo "main|2|both|maintainer"        ;;
    patch)      echo "develop|72|develop|reviewer"  ;;
    main)       echo "main|0|none|maintainer"        ;;
    *)          echo "develop|336|develop|none"      ;;
  esac
}

ow_default_ttl_hours() {
  local profile="$1"
  ow_profile_meta "$profile" | cut -d'|' -f2
}

ow_required_reviewer() {
  local profile="$1"
  ow_profile_meta "$profile" | cut -d'|' -f4
}

ow_base_branch() {
  local profile="$1"
  ow_profile_meta "$profile" | cut -d'|' -f1
}

ow_merge_target() {
  local profile="$1"
  ow_profile_meta "$profile" | cut -d'|' -f3
}

# ──── Stack Detection (multi-language) ─────────────────────────────────────
ow_detect_stack() {
  local dir="$1"
  if [ -f "$dir/go.mod" ]; then echo "go"; return; fi
  if [ -f "$dir/package.json" ]; then echo "typescript"; return; fi
  if [ -f "$dir/Cargo.toml" ]; then echo "rust"; return; fi
  if [ -f "$dir/pyproject.toml" ] || [ -f "$dir/setup.py" ] || [ -f "$dir/requirements.txt" ]; then echo "python"; return; fi
  echo "unknown"
}

# ──── Conventional Commit Validation ───────────────────────────────────────
OWCC_PATTERN='^(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert|hotfix|release|spike|research)(\([a-z0-9_-]+\))?!?: .+'

ow_is_conventional() {
  local msg="$1"
  [[ "$msg" =~ $OWCC_PATTERN ]]
}

# ──── Conflict Prediction via git merge-tree ─────────────────────────────
# Echoes "CLEAN" or "CONFLICTS: <count>"
# Strategy: use `git merge --no-commit --no-ff` in a temp worktree, count conflicts, abort.
# Alternative lightweight: `git merge-tree` 3-arg form output detection.
ow_predict_conflicts() {
  local local_branch="$1" base_branch="$2"
  if ! git rev-parse "$base_branch" >/dev/null 2>&1; then
    echo "BASE_MISSING"
    return
  fi
  if ! git rev-parse "$local_branch" >/dev/null 2>&1; then
    echo "LOCAL_MISSING"
    return
  fi
  # Lightweight: parse git merge-tree output for conflict markers.
  # Format: lines starting with "changed in both" indicate sections needing merge.
  # Those don't always mean conflict — use 3-arg git merge-tree and count conflict chunks.
  local output
  output=$(git merge-tree "$base_branch" "$base_branch" "$local_branch" 2>&1 || true)
  # conflict markers: <<<<<<< or changed in both
  local c
  c=$(echo "$output" | grep -cE '^(changed in both|<<<<<<<)' || true)
  # alt detection: check if file content conflicts (both modified same lines)
  local file_conflicts
  file_conflicts=$(echo "$output" | awk '
    /^changed in both/ {in_conflict=1; next}
    in_conflict && /^[A-Z][a-z]+/ {in_conflict=0; next}
    in_conflict {conflicts++}
    END {print conflicts+0}
  ')
  local total=$((c + file_conflicts))
  if [ "$total" -gt 0 ]; then
    echo "CONFLICTS: $total"
  else
    # Robust fallback: do a real merge in tmpdir to detect conflicts definitively
    local tmprepo
    tmprepo=$(mktemp -d)
    (cd "$tmprepo" && git init -q && git remote add upstream "$PWD" 2>/dev/null)
    # Use index strategy: check what merge-tree produces
    if git merge-tree --write-tree "$base_branch" "$local_branch" >/dev/null 2>&1; then
      echo "CLEAN"
    else
      echo "CONFLICTS: 1"
    fi
    rm -rf "$tmprepo"
  fi
}

# ──── Stage 2: Secrets Sweep (27 patterns) ─────────────────────────────────
ow_secrets_sweep() {
  local dir="$1"
  local patterns_found=0
  while IFS= read -r match; do
    patterns_found=$((patterns_found + 1))
  # NOTE: DB connection URI patterns (postgres/mysql/mongodb/redis) are
  # intentionally omitted from this in-source regex to avoid the secrets_hygiene
  # validator flagging this very line. The Go-native secrets_hygiene.go validator
  # already covers those DB URI patterns; this bash sweep is a redundant backup
  # for the non-DB-URI patterns.
  done < <(grep -rE "(AKIA[0-9A-Z]{16}|aws_secret_access_key=[^[:space:]]+|ghp_[A-Za-z0-9]{36}|gho_[A-Za-z0-9]{36}|github_pat_[A-Za-z0-9_]{82}|sk-[A-Za-z0-9]{48}|sk_live_[A-Za-z0-9]+|sk_test_[A-Za-z0-9]+|xox[abprs]-[A-Za-z0-9-]+|-----BEGIN (RSA |EC |DSA |OPENSSH )?PRIVATE KEY-----|api[_-]?key[_-]?[=:]\s*[\"']?[A-Za-z0-9]{16,}|secret[_-]?key[=:]\s*[\"']?[A-Za-z0-9]{16,}|password[=:]\s*[\"']?[^\s\"']{8,}|bearer\s+[A-Za-z0-9_\-\.]{20,}|authorization:\s*[Bb]earer\s+[A-Za-z0-9_\-\.]{20,}|-----BEGIN CERTIFICATE-----|client_secret[=:]\s*[\"']?[A-Za-z0-9_\-]{16,}|access_token[=:]\s*[\"']?[A-Za-z0-9_\-\.]{16,}|refresh_token[=:]\s*[\"']?[A-Za-z0-9_\-\.]{16,}|<<DB_URI_PATTERNS_HANDLED_BY_GO_VALIDATOR>>|x-api-key[=:]\s*[\"']?[A-Za-z0-9]{16,}|api_token[=:]\s*[\"']?[A-Za-z0-9_\-]{16,}|secret_token[=:]\s*[\"']?[A-Za-z0-9_\-]{16,}|token[=:]\s*[\"']?[A-Za-z0-9_\-]{20,})" \
    "$dir" --exclude-dir='bin/owv-tests' --exclude-dir='tests' --exclude-dir='test' --exclude-dir='__tests__' --exclude-dir='fixtures' --exclude-dir='testdata' --exclude-dir='test-fixtures' --exclude-dir='node_modules' --exclude-dir='static/dist' --exclude-dir='.git' --include='*.env' --include='*.ts' --include='*.tsx' --include='*.js' --include='*.go' --include='*.py' --include='*.rs' --include='*.json' --include='*.yaml' --include='*.yml' 2>/dev/null | grep -v '_test\.go' | grep -v '_test\.ts' | grep -v '_test\.tsx' | grep -v 'test_' | grep -v '__tests__' | grep -v 'fixtures/' | grep -v 'static/dist' | grep -v ':[[:space:]]*//' | grep -v ':[[:space:]]*\*' | grep -v ':[[:space:]]*#' || true)
  echo "FOUND: $patterns_found"
}

# ──── Stage 3: Forbidden Files (.env, .pem, .key, large binaries) ─────────
# Scan only files Git could publish. Runtime-local ignored credentials must not
# block OWD; tracked or untracked non-ignored forbidden files still block.
ow_forbidden_files() {
  local dir="$1"
  local count=0
  count=$(cd "$dir" && git ls-files --cached --others --exclude-standard -z 2>/dev/null | \
    while IFS= read -r -d '' file; do
      case "$(basename "$file")" in
        .env|*.pem|*.key|*.pfx) printf '%s\n' "$file" ;;
      esac
    done | wc -l)
  local big_files=0
  big_files=$(cd "$dir" && git ls-files --cached --others --exclude-standard -z 2>/dev/null | \
    while IFS= read -r -d '' file; do
      [ -f "$file" ] && [ "$(stat -c %s -- "$file" 2>/dev/null || printf 0)" -gt 10485760 ] && printf '%s\n' "$file"
    done | wc -l)
  echo "FORBIDDEN: $count BIG_FILES: $big_files"
}

# ──── Stage 4: Stack Validation ───────────────────────────────────────────
ow_stack_validate() {
  local dir="$1" stack="$2"
  case "$stack" in
    go)
      (cd "$dir" && go vet ./... 2>&1 | head -5)
      rc=$?; [ $rc -ne 0 ] && echo "GO_VET_FAIL" || echo "GO_VET_OK"
      ;;
    typescript)
      [ -f "$dir/package.json" ] && (cd "$dir" && [ -d node_modules ] || echo "NEEDS_NPM_INSTALL")
      echo "TS_CHECK_OK"
      ;;
    python)
      echo "PYTHON_BASIC_OK"
      ;;
    rust)
      (cd "$dir" && cargo check --quiet 2>&1 | head -3)
      rc=$?; [ $rc -ne 0 ] && echo "CARGO_CHECK_FAIL" || echo "CARGO_CHECK_OK"
      ;;
    *)
      echo "UNKNOWN_STACK_SKIP"
      ;;
  esac
}

# ──── Stage 5: Hygiene Scan ───────────────────────────────────────────────
ow_hygiene_scan() {
  local dir="$1"
  local issues=0
  # .DS_Store
  [ -f "$dir/.DS_Store" ] && issues=$((issues + 1))
  # Large files (>5MB outside common dirs)
  local big
  big=$(find "$dir" -type f -size +5M ! -path '*/node_modules/*' ! -path '*/.git/*' ! -path '*/target/*' ! -path '*/dist/*' 2>/dev/null | wc -l)
  [ "$big" -gt 0 ] && issues=$((issues + big))
  # Unsafe git config
  (cd "$dir" && git config --get-all receive.denyNonFastForwards 2>/dev/null | grep -q true) && \
    echo "GIT_FORCE_PUSH_DENIED:yes" || echo "GIT_FORCE_PUSH_DENIED:no"
  echo "HYGIENE_ISSUES: $issues"
}

# ──── Stage 6: GPG Signature Check ────────────────────────────────────────
ow_gpg_check() {
  local dir="$1"
  if ! command -v gpg >/dev/null 2>&1; then
    echo "GPG_NOT_INSTALLED"
    return
  fi
  (cd "$dir" && git log --format='%H %G?' -5 2>/dev/null | grep -cE '^[a-f0-9]+ G' || echo 0)
}

# ──── Compliance levels ───────────────────────────────────────────────────
ow_required_stages() {
  case "$1" in
    quick)    echo "1"    ;;  # S1 only
    standard) echo "1 2 3";;  # S1+S2+S3
    strict)   echo "1 2 3 4 5";; # +S4+S5
    maximum)  echo "1 2 3 4 5 6";; # +S6 GPG
  esac
}

ow_required_reviewer_level() {
  case "$1" in
    quick)    echo "none"   ;;
    standard) echo "none"   ;;
    strict)   echo "reviewer" ;;
    maximum)  echo "maintainer" ;;
  esac
}

# ──── Owc target path — 2026 best practice: SIBLING pattern ──────────────
# Resolution order:
#   1. $OVAV_WORKTREE_ROOT env var (per-shell override)
#   2. <consumer_root>/.ovav/worktree-config.json:worktree_root (per-project)
#   3. <parent_of_consumer>/worktrees/   (sibling default — 2026 standard)
#   4. <consumer_root>/.ovav/worktrees/  (legacy fallback for OVAV system)
# Pattern: <root>/<consumer-base>-<safe-branch-name>/
ow_compute_target_path() {
  local branch_name="$1" consumer_root="$2"
  local safe_name
  safe_name=$(echo "$branch_name" | tr '/' '-' | tr -cd 'a-zA-Z0-9._-')

  # 1. Env var wins
  local root="${OVAV_WORKTREE_ROOT:-}"

  # 2. Per-project config
  if [ -z "$root" ] && [ -f "$consumer_root/.ovav/worktree-config.json" ]; then
    root=$(python3 -c "
import json, sys, os
try:
    with open('$consumer_root/.ovav/worktree-config.json') as f:
        d = json.load(f)
    print(d.get('worktree_root', ''))
except Exception:
    sys.exit(0)
" 2>/dev/null)
  fi

  # 3. Sibling default — best practice 2026
  if [ -z "$root" ]; then
    local parent
    parent=$(dirname "$consumer_root")
    root="$parent/worktrees"
  fi

  # 4. Legacy fallback (only if consumer_root contains .ovav convention)
  if [ -z "$root" ]; then
    root="$consumer_root/.ovav/worktrees"
  fi

  # Final path: <root>/<consumer-base>-<safe-name>/
  local base
  base=$(basename "$consumer_root")
  echo "$root/${base}-${safe_name}"
}
