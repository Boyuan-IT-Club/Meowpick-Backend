#!/usr/bin/env bash
# Copyright 2025 Boyuan-IT-Club
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

set -euo pipefail
# Resolve the exact successful dev run, never the current branch tip.
[[ "$VERSION" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]] || exit 1
[[ "$SOURCE" =~ ^[a-f0-9]{40}$ ]] || exit 1
git merge-base --is-ancestor "$SOURCE" origin/dev
if [[ -n "${TARGET:-}" ]]; then
  git diff --exit-code --quiet "$SOURCE" "$TARGET" || {
    echo 'Merge changes the tested tree. Reconcile on dev and retest.' >&2
    exit 1
  }
fi
run=$(gh api "repos/$GH_REPO/actions/workflows/dev-deploy.yml/runs?event=push&branch=dev&head_sha=$SOURCE&status=success" \
  --jq '.workflow_runs[0] | select(.id != null) | "\(.id) \(.run_attempt)"')
[[ -n "$run" ]] || { echo 'No successful deployment' >&2; exit 1; }
read -r id attempt <<< "$run"
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
gh run download "$id" -n "deployed-$SOURCE-$attempt" -D "$dir"
digest=$(cat "$dir/digest")
[[ "$digest" =~ ^sha256:[a-f0-9]{64}$ ]] || exit 1
if [[ -n "${TARGET:-}" ]]; then
  [[ "$ACCEPTANCE" == "验收提交 ${SOURCE}，镜像 boyuanclub/meowpick-backend@$digest 。"* ]] || { echo "PR digest mismatch" >&2; exit 1; }
fi
printf '%s\n' "$digest"
