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
[[ "$GITHUB_REF" == refs/heads/main && "$GITHUB_SHA" == "$SOURCE" ]] || exit 1
[[ "$SOURCE" =~ ^[a-f0-9]{40}$ && "$VERSION" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]] || exit 1
[[ "$(git rev-parse HEAD)" == "$SOURCE" ]] || exit 1
repo="repos/$GITHUB_REPOSITORY"
[[ "$(gh api "$repo/commits/main" --jq .sha)" == "$SOURCE" ]] || exit 1
for workflow in go-ci.yml license-check.yml; do
  status=$(gh api "$repo/actions/workflows/$workflow/runs?branch=main&event=push&head_sha=$SOURCE" --jq '.workflow_runs[0].conclusion')
  [[ "$status" == success ]] || { echo "Missing successful main $workflow" >&2; exit 1; }
done
tags=$(gh api "$repo/git/matching-refs/tags/$VERSION" --jq '.[].ref')
if grep -Fxq "refs/tags/$VERSION" <<< "$tags"; then
  echo "Git tag already exists" >&2
  exit 1
fi
[[ "$(curl -sS -o /dev/null -w '%{http_code}' "https://hub.docker.com/v2/repositories/$IMAGE/tags/$VERSION/")" == 404 ]] || exit 1
case "${1:-}" in
  check) exit 0 ;;
  publish) [[ "$DIGEST" =~ ^sha256:[0-9a-f]{64}$ ]] || exit 1 ;;
  *) exit 1 ;;
esac
docker buildx imagetools create --prefer-index=false -t "$IMAGE:$VERSION" "$IMAGE@$DIGEST"
actual=$(docker buildx imagetools inspect "$IMAGE:$VERSION" --format '{{.Manifest.Digest}}')
[[ "$actual" == "$DIGEST" ]] || exit 1
gh release create "$VERSION" --target "$SOURCE" --title "$VERSION" \
  --notes "Manual Kubernetes upgrade: $IMAGE:$VERSION@$DIGEST (main $SOURCE)"
