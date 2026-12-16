#!/usr/bin/env bash
# Licensed to the Apache Software Foundation (ASF) under one
# or more contributor license agreements.  See the NOTICE file
# distributed with this work for additional information
# regarding copyright ownership.  The ASF licenses this file
# to you under the Apache License, Version 2.0 (the
# "License"); you may not use this file except in compliance
# with the License.  You may obtain a copy of the License at
#
#   http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing,
# software distributed under the License is distributed on an
# "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
# KIND, either express or implied.  See the License for the
# specific language governing permissions and limitations
# under the License.

# Run only from the protected release job after signing.
set -euo pipefail
version=$1
scripts/check-version.sh "$version"
tag="v$version"
repo=ablecloud-team/terraform-provider-ablestack
[[ $GITHUB_REPOSITORY == "$repo" ]]
[[ $(git rev-parse HEAD) == "$GITHUB_SHA" ]]
[[ $(gh api "repos/$repo/commits/main" --jq .sha) == "$GITHUB_SHA" ]]
python3 scripts/verify-assets.py dist/assets "$version" --signed
# Refuse duplicate releases, including drafts. A failed API call must stop publication.
tags=$(gh api --paginate "repos/$repo/releases?per_page=100" --jq '.[].tag_name')
if grep -Fxq "$tag" <<< "$tags"; then
  echo "A release already exists for $tag" >&2
  exit 1
fi
branches=$(gh api "repos/$repo/git/matching-refs/heads/$tag" --jq '.[].ref')
if grep -Fxq "refs/heads/$tag" <<< "$branches"; then
  echo "A branch already uses $tag" >&2
  exit 1
fi
if [[ $GITHUB_EVENT_NAME == workflow_dispatch && $GITHUB_REF == refs/heads/main ]]; then
  gh api -X POST "repos/$repo/git/refs" -f ref="refs/tags/$tag" -f sha="$GITHUB_SHA" --silent
else
  [[ $GITHUB_EVENT_NAME == push && $GITHUB_REF == "refs/tags/$tag" ]]
fi
[[ $(gh api "repos/$repo/commits/$tag" --jq .sha) == "$GITHUB_SHA" ]]
flags=()
if [[ $version == *-* ]]; then flags+=(--prerelease --latest=false); fi
gh release create "$tag" --repo "$repo" --verify-tag --draft --generate-notes \
  --title "ABLESTACK Terraform Provider $tag" "${flags[@]}" dist/assets/*
verify_download() {
  local dir
  dir=$(mktemp -d)
  gh release download "$tag" --repo "$repo" --dir "$dir"
  python3 scripts/verify-assets.py "$dir" "$version" --signed
  for file in dist/assets/*; do cmp "$file" "$dir/${file##*/}"; done
  rm -rf "$dir"
}
verify_download
gh release edit "$tag" --repo "$repo" --draft=false
verify_download
