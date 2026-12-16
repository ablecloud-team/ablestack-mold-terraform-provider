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

"""Refresh the versioned schema tables and validate every standalone HCL example."""
import argparse
import concurrent.futures
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
ADDRESS = "registry.terraform.io/ablecloud-team/ablestack"
START = "<!-- BEGIN generated schema -->"
END = "<!-- END generated schema -->"
PROVIDER = """terraform {
  required_providers {
    cloudstack = {
      source  = "ablecloud-team/ablestack"
      version = "~> 0.2.0"
    }
  }
}
"""


def type_label(t):
    if isinstance(t, str):
        return t
    return t[0] if t[0] in ("object", "tuple") else f"{t[0]}({type_label(t[1])})"


def schema_rows(block, prefix=""):
    for key, entry in sorted(block.get("attributes", {}).items()):
        nested = entry.get("nested_type")
        label = nested["nesting_mode"] + " object" if nested else type_label(entry["type"])
        mode = "Required" if entry.get("required") else "Optional" if entry.get("optional") else "Read-only"
        if entry.get("sensitive"):
            mode += ", sensitive"
        yield f"| `{prefix}{key}` | {label} | {mode} |"
        if nested:
            yield from schema_rows(nested, prefix + key + ".")
    for key, entry in sorted(block.get("block_types", {}).items()):
        mode = "Required" if entry.get("min_items") else "Optional"
        yield f"| `{prefix}{key}` | {entry['nesting_mode']} block | {mode} |"
        yield from schema_rows(entry["block"], prefix + key + ".")


def reference(page, block, write):
    text = page.read_text()
    table = "\n".join([START, "## Schema", "", "| Field | Type | Usage |",
                       "|---|---|---|", *schema_rows(block), END])
    if START not in text:
        result = text.rstrip() + "\n\n" + table + "\n"
    else:
        before, tail = text.split(START)
        result = before + table + tail.split(END)[1]
    if result != text:
        if not write:
            raise SystemExit(f"Stale schema in {page}. Run scripts/docs.py --write.")
        page.write_text(result)


def run(cwd, *args):
    return subprocess.check_output(["terraform", *args], cwd=cwd, text=True,
                                   stderr=subprocess.STDOUT, timeout=90)


def validate(item):
    label, directory, text = item
    directory.mkdir()
    (directory / "main.tf").write_text(text if "required_providers" in text else PROVIDER + "\n" + text)
    (directory / ".terraform.lock.hcl").symlink_to(directory.parent / ".terraform.lock.hcl")
    try:
        run(directory, "fmt", "-check", "-diff")
        run(directory, "validate", "-no-color")
    except subprocess.CalledProcessError as e:
        return f"{label}\n{e.output}"
    return ""


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--write", action="store_true")
    parser.add_argument("--binary", required=True, type=Path)
    args = parser.parse_args()
    docs = ROOT / "docs"
    with tempfile.TemporaryDirectory() as tmp:
        work = Path(tmp)
        plugin = work / "plugins" / ADDRESS / "0.2.0" / "linux_amd64"
        plugin.mkdir(parents=True)
        (plugin / "terraform-provider-ablestack_v0.2.0").symlink_to(args.binary.resolve(strict=True))
        (work / "main.tf").write_text(PROVIDER)
        os.environ.update(TF_DATA_DIR=str(work / ".terraform"), CHECKPOINT_DISABLE="1")
        run(work, "init", "-backend=false", "-input=false", "-plugin-dir=./plugins")
        schema = json.loads(run(work, "providers", "schema", "-json"))["provider_schemas"][ADDRESS]
        reference(docs / "index.md", schema["provider"]["block"], args.write)
        for folder, group in [("resources", "resource_schemas"), ("data-sources", "data_source_schemas")]:
            expected = {name.removeprefix("cloudstack_") for name in schema[group]}
            actual = {p.stem for p in (docs / folder).glob("*.md")}
            if expected != actual:
                raise SystemExit(f"{folder} coverage mismatch: {expected ^ actual}")
            for name in sorted(expected):
                page = docs / folder / (name + ".md")
                if "subcategory:" not in page.read_text():
                    raise SystemExit(f"Missing category in {page}")
                reference(page, schema[group]["cloudstack_" + name]["block"], args.write)
            print(folder, len(expected))
        example = (ROOT / "examples/guides/mold-vm/main.tf").read_text().strip()
        guide = docs / "guides/deploying-virtual-machines.md"
        if example not in guide.read_text():
            raise SystemExit("VM guide and tested example differ")
        tests = []
        for page in sorted(docs.rglob("*.md")):
            text = page.read_text()
            if re.search(r'(?im)^page_title:.*cloudstack:|cloudstack_userdata\b|/docs/providers/cloudstack/', text):
                raise SystemExit(f"Obsolete identifier or link in {page}")
            if re.search(r'(?m)^\s*(api_key|secret_key|password)\s*=\s*"[^"]+"', text):
                raise SystemExit(f"Literal credential in {page}")
            for target in re.findall(r"\]\(([^)]+)\)", text):
                if target.startswith(("./", "../")) and not (page.parent / target.split("#")[0]).with_suffix(".md").is_file():
                    raise SystemExit(f"Broken relative link in {page}: {target}")
            for i, code in enumerate(re.findall(r"(?ms)^\x60{3}hcl\n(.*?)^\x60{3}", text), 1):
                tests.append((f"{page.relative_to(docs)} #{i}", work / str(len(tests)), code))
        for example in sorted((ROOT / "examples").rglob("main.tf")):
            tests.append((str(example), work / str(len(tests)), example.read_text()))
        with concurrent.futures.ThreadPoolExecutor(4) as pool:
            errors = list(filter(bool, pool.map(validate, tests)))
        print(f"{len(tests) - len(errors)}/{len(tests)} examples passed")
        if errors:
            raise SystemExit("\n".join(errors))


if __name__ == "__main__":
    main()
