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

set -euo pipefail
export RELEASE_VERSION=${1:?expected version without v}
scripts/check-version.sh "$RELEASE_VERSION"
goreleaser check
goreleaser release --snapshot --clean --parallelism 3
mkdir -p dist/assets
cp dist/*.zip dist/*_SHA256SUMS dist/assets/
cp terraform-registry-manifest.json "dist/assets/terraform-provider-ablestack_${RELEASE_VERSION}_manifest.json"
python3 scripts/verify-assets.py dist/assets "$RELEASE_VERSION"
scripts/smoke.sh "$RELEASE_VERSION" dist/assets
