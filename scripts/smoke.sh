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

# With no second argument, install from the public Registry.
set -euo pipefail
version=$1
scripts/check-version.sh "$version"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
args=()
if [[ -n ${2:-} ]]; then
  target="$tmp/plugins/registry.terraform.io/ablecloud-team/ablestack"
  mkdir -p "$target"
  cp "$2/terraform-provider-ablestack_${version}_linux_amd64.zip" "$target/"
  args+=("-plugin-dir=$tmp/plugins")
fi
cd "$tmp"
cat > main.tf <<EOF
terraform {
  required_providers {
    cloudstack = {
      source  = "ablecloud-team/ablestack"
      version = "= $version"
    }
  }
}
provider "cloudstack" {}
EOF
terraform init -backend=false -input=false "${args[@]}"
terraform validate
terraform providers schema -json | jq -e '
  .provider_schemas["registry.terraform.io/ablecloud-team/ablestack"]
  | .resource_schemas.cloudstack_instance != null and .data_source_schemas.cloudstack_zone != null'
