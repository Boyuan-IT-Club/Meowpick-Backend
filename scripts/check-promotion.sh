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
base=${1:?main SHA}
source_sha=${2:?feature SHA}
fail() { echo "::error::$*" >&2; exit 1; }
git merge-base --is-ancestor "$source_sha" origin/dev || fail "最新提交还没合入 dev，请先合入 dev 并验收"
# A branch cut from main only enters dev as a second parent, so it never contains dev's own
# mainline commits. Rejects dev itself and anything branched from it.
commits=$(git rev-list --first-parent origin/dev "^$base")
for commit in $commits; do
  if git merge-base --is-ancestor "$commit" "$source_sha"; then
    fail "分支包含 dev 主线提交 $commit，请从 main 重建功能分支"
  fi
done
