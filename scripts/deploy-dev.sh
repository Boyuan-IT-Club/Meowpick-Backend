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
ref=${1:?Expected image digest}
[[ "$ref" =~ ^boyuanclub/meowpick-backend@sha256:[0-9a-f]{64}$ ]] || exit 1
digest=${ref##*@}
tag="${ref%@*}:dev-${digest#sha256:}"
# Reject missing or re-encoded images before touching the running stack.
[[ "$(docker image inspect -f '{{.Id}}' "$tag")" == "$digest" ]]
[[ "$(docker image inspect -f '{{.Id}}' "$ref")" == "$digest" ]]
cd -- "${2:?Expected deployment directory}"
service=test-meowpick-backend
override=docker-compose.override.yml
if [[ -e "$override" ]] && ! grep -qx '# Managed by Meowpick development workflow' "$override"; then
  echo 'Unmanaged Compose override exists' >&2
  exit 1
fi
candidate=$(mktemp .deployment.XXXXXX)
trap 'rm -f "$candidate"' EXIT
printf '# Managed by Meowpick development workflow\nservices:\n  %s:\n    image: %s\n    pull_policy: never\n' "$service" "$ref" > "$candidate"
docker compose -p test-meowpick -f docker-compose.yml -f "$candidate" config --images | grep -Fx "$ref"
mv "$candidate" "$override"
compose=(docker compose -p test-meowpick -f docker-compose.yml -f "$override")
"${compose[@]}" up -d --no-deps --pull never --wait --wait-timeout 90 "$service"
container=$("${compose[@]}" ps -q "$service")
[[ "$(docker inspect -f '{{.Image}}' "$container")" == "$digest" ]]
