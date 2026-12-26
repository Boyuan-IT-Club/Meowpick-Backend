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
check="$PWD/scripts/check-promotion.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
git init -q -b main
git config user.email test@example.org
git config user.name Test
git commit -qm base --allow-empty
base=$(git rev-parse HEAD)
git checkout -qb feat/a
echo A > a
git add a
git commit -qm A
feature=$(git rev-parse HEAD)
git checkout -qb dev main
echo B > b
git add b
git commit -qm B
git merge --no-ff -qm integrate feat/a
tested=$(git rev-parse HEAD)
git update-ref refs/remotes/origin/dev "$tested"
reject() {
  if bash "$check" "$@" >"$tmp/output" 2>&1; then
    echo "Unexpected promotion: $*" >&2
    exit 1
  fi
}
git checkout -q feat/a
bash "$check" "$base" "$feature" "$tested"
reject "$base" "$feature" "$base"
reject "$base" "$tested" "$tested"
reject "$base" "$feature" null
git checkout -q dev
reject "$base" "$feature" "$tested"
# A branch cut from dev carries squashed experiments even without a merge commit.
git checkout -qb feat/from-dev "$tested~1"
echo C > c
git add c
git commit -qm C
polluted=$(git rev-parse HEAD)
git checkout -q dev
git merge --no-ff -qm integrate-c feat/from-dev
tested=$(git rev-parse HEAD)
git update-ref refs/remotes/origin/dev "$tested"
git checkout -q feat/from-dev
reject "$base" "$polluted" "$tested"
grep -q "dev 主线提交" "$tmp/output"
