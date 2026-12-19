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
export GH_REPO=Boyuan-IT-Club/Meowpick-Backend
export VERSION=${1:?Usage: bash scripts/create-release.sh vX.Y.Z accepted-dev-sha}
git fetch origin dev main --tags
SOURCE=$(git rev-parse --verify "${2:?Specify accepted commit}^{commit}")
export SOURCE
digest=$(bash scripts/release.sh)
remote_tag=$(git ls-remote --tags origin "refs/tags/$VERSION")
if [[ -n "$remote_tag" ]]; then
  echo 'Version already exists' >&2
  exit 1
fi
branch=release/$VERSION
gh api -X POST "repos/$GH_REPO/git/refs" -f ref="refs/heads/$branch" -f sha="$SOURCE" >/dev/null
gh pr create --base main --head "$branch" --title "Release $VERSION" \
  --body "验收提交 ${SOURCE}，镜像 boyuanclub/meowpick-backend@$digest 。请核对开发环境验收结果后批准。生产由管理员手动升级。"
