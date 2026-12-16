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
assets=$1
version=$2
scripts/check-version.sh "$version"
python3 scripts/verify-assets.py "$assets" "$version"
: "${GPG_PRIVATE_KEY:?}" "${PASSPHRASE:?}" "${GPG_FINGERPRINT:?}"
[[ $GPG_FINGERPRINT =~ ^[0-9A-F]{40}$ ]]
GNUPGHOME=$(mktemp -d)
export GNUPGHOME
trap 'gpgconf --kill gpg-agent || true; rm -rf "$GNUPGHOME"' EXIT
printf '%s\n' "$GPG_PRIVATE_KEY" | gpg --batch --import
unset GPG_PRIVATE_KEY
gpg --batch --export "$GPG_FINGERPRINT" > "$GNUPGHOME/trusted.gpg"
test -s "$GNUPGHOME/trusted.gpg"
sums="$assets/terraform-provider-ablestack_${version}_SHA256SUMS"
printf '%s\n' "$PASSPHRASE" | gpg --batch --pinentry-mode loopback --passphrase-fd 0 \
  --local-user "$GPG_FINGERPRINT" --detach-sign "$sums"
unset PASSPHRASE
gpgv --keyring "$GNUPGHOME/trusted.gpg" "$sums.sig" "$sums"
python3 scripts/verify-assets.py "$assets" "$version" --signed
