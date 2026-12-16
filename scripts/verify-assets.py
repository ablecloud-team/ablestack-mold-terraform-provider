#!/usr/bin/env python3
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

"""Require the complete Registry bundle, including the manifest in SHA256SUMS."""
import hashlib
import json
import re
import sys
from pathlib import Path
from zipfile import ZipFile

root = Path(sys.argv[1])
version = sys.argv[2]
base = f"terraform-provider-ablestack_{version}"
manifest = f"{base}_manifest.json"
sums = f"{base}_SHA256SUMS"
targets = ("linux_amd64", "linux_arm64", "darwin_amd64", "darwin_arm64", "windows_amd64")
archives = {f"{base}_{target}.zip" for target in targets}
payload = archives | {manifest}
expected = payload | {sums}
if sys.argv[3:] == ["--signed"]:
    expected.add(sums + ".sig")
actual = {p.name for p in root.iterdir()}
if actual != expected:
    sys.exit(f"Unexpected or missing assets: {actual ^ expected}")
if json.loads((root / manifest).read_text()) != {"version": 1, "metadata": {"protocol_versions": ["6.0"]}}:
    sys.exit("Wrong Registry manifest")
seen = set()
for line in (root / sums).read_text().splitlines():
    match = re.fullmatch(r"([a-f0-9]{64})  (.+)", line)
    if not match or match[2] not in payload or match[2] in seen:
        sys.exit("Invalid checksum entry")
    filename = match[2]
    seen.add(filename)
    if hashlib.sha256((root / filename).read_bytes()).hexdigest() != match[1]:
        sys.exit(f"Checksum mismatch: {filename}")
if seen != payload:
    sys.exit(f"Missing checksums: {payload - seen}")
for filename in sorted(archives):
    binary = f"terraform-provider-ablestack_v{version}"
    if filename.endswith("_windows_amd64.zip"):
        binary += ".exe"
    with ZipFile(root / filename) as archive:
        if sorted(archive.namelist()) != ["LICENSE", binary] or archive.testzip():
            sys.exit(f"Invalid ZIP: {filename}")
        if not binary.endswith(".exe") and not (archive.getinfo(binary).external_attr >> 16 & 0o111):
            sys.exit(f"Not executable: {binary}")
print(f"Verified {len(archives)} packages and Protocol 6 manifest")
