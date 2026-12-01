#!/usr/bin/env python3
# SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0

"""Make a NicClusterPolicy set FW_RESET_AFTER_CONFIG_UPDATE=true.

Usage: enable_firmware_reset.py <policy.yaml>

Used by hack/render-quick-start-examples.sh for the GB200 quick-start bundles.
The file is edited as text, not parsed, so that every other line of the
Kubernetes Launch Kit output stays exactly as it was. The result has one
`env:` list under `nicConfigurationOperator` with a single
FW_RESET_AFTER_CONFIG_UPDATE entry set to "true"; other entries are kept, and
the script exits with an error for a layout it does not recognize.

Tests: hack/test_enable_firmware_reset.py (make docs-script-test).
"""

import re
import sys
from pathlib import Path

RESET = "FW_RESET_AFTER_CONFIG_UPDATE"
ENV = r"env:\s*(?:\[\]|null|~)?\s*(?:#.*)?"
NAME = re.compile(r"^(\s*)-\s+name:\s*(.*?)\s*$")
VALUE = re.compile(r"^(\s*)value:\s*(.*?)\s*$")


def pad(line):
    return len(line) - len(line.lstrip(" "))


def unquote(raw):
    raw = raw.strip()
    return raw[1:-1] if len(raw) >= 2 and raw[0] == raw[-1] and raw[0] in "'\"" else raw


def section(lines):
    for start, line in enumerate(lines):
        match = re.match(r"^(\s*)nicConfigurationOperator:\s*(?:#.*)?$", line)
        if match:
            width = len(match.group(1))
            break
    else:
        raise SystemExit("nicConfigurationOperator section not found")
    end = next((i for i in range(start + 1, len(lines))
                if lines[i].strip() and not lines[i].strip().startswith("#") and pad(lines[i]) <= width), len(lines))
    return start, end, width


def block_end(lines, begin, limit, width):
    child, index = width + 2, begin + 1
    while index < limit:
        text = lines[index].strip()
        if text and not text.startswith("#") and (
            pad(lines[index]) <= width or (pad(lines[index]) == child and not text.startswith("-"))
        ):
            break
        index += 1
    while index > begin + 1 and (not lines[index - 1].strip() or lines[index - 1].strip().startswith("#")):
        index -= 1
    return index


def env_blocks(lines, start, end, width):
    blocks, index = [], start + 1
    while index < end:
        if pad(lines[index]) != width + 2 or not re.match("^" + ENV + "$", lines[index].strip()):
            index += 1
            continue
        finish = block_end(lines, index, end, width)
        match = re.match(r"^(\s*)" + ENV + "$", lines[index])
        if not match:
            raise SystemExit("unrecognized nicConfigurationOperator env line: %r" % lines[index])
        preamble, entries = [], []
        for line in lines[index + 1:finish]:
            name = NAME.match(line)
            if name:
                entries.append([unquote(name.group(2)), [line]])
            elif re.match(r"^\s*-\s+", line):
                raise SystemExit("unrecognized env entry: %r" % line)
            elif entries:
                entries[-1][1].append(line)
            else:
                preamble.append(line)
        blocks.append({"start": index, "end": finish, "indent": len(match.group(1)), "preamble": preamble, "entries": entries})
        index = finish
    return blocks


def value_of(entry):
    return next((unquote(m.group(2)) for line in entry[1] if (m := VALUE.match(line))), None)


def indents(entries, env_indent):
    for _, entry_lines in entries:
        match = NAME.match(entry_lines[0])
        if match:
            return len(match.group(1)), len(match.group(1)) + 2
    return env_indent, env_indent + 2


def reset_lines(item, value):
    return ['%s- name: "%s"' % (" " * item, RESET), '%svalue: "true"' % (" " * value)]


def force_true(entry, item, value):
    out, done = [], False
    for line in entry[1]:
        match = VALUE.match(line)
        if match and not done:
            out.append('%svalue: "true"' % match.group(1))
            done = True
        else:
            out.append(line)
    return out if done else reset_lines(item, value)


def good(block):
    names = [entry[0] for entry in block["entries"]]
    reset = [entry for entry in block["entries"] if entry[0] == RESET]
    return len(reset) == 1 and len(names) == len(set(names)) and value_of(reset[0]) == "true"


def normalize(blocks):
    existing = [entry for block in blocks for entry in block["entries"]]
    item, value = indents(existing, blocks[0]["indent"])
    order, chosen = [], {}
    for entry in existing:
        if entry[0] not in chosen:
            order.append(entry[0])
        chosen[entry[0]] = entry
    if RESET not in chosen:
        order.append(RESET)
        chosen[RESET] = [RESET, reset_lines(item, value)]
    elif value_of(chosen[RESET]) != "true":
        chosen[RESET] = [RESET, force_true(chosen[RESET], item, value)]
    return [chosen[name] for name in order]


def main(path):
    original = path.read_text()
    lines = original.splitlines()
    start, end, width = section(lines)
    blocks = env_blocks(lines, start, end, width)
    changed = not blocks or not (len(blocks) == 1 and good(blocks[0]))
    if not blocks:
        item = width + 2
        at = next((i for i in range(start + 1, end) if pad(lines[i]) == item and lines[i].strip().startswith("logLevel:")), end)
        lines[at:at] = [" " * item + "env:", *reset_lines(item, item + 2)]
    elif changed:
        rendered = [" " * blocks[0]["indent"] + "env:", *blocks[0]["preamble"]]
        for entry in normalize(blocks):
            rendered.extend(entry[1])
        for block in reversed(blocks[1:]):
            del lines[block["start"]:block["end"]]
        lines[blocks[0]["start"]:blocks[0]["end"]] = rendered
    start, end, width = section(lines)
    if len(checked := env_blocks(lines, start, end, width)) != 1 or not good(checked[0]):
        raise SystemExit("nicConfigurationOperator.env must contain one %s=true entry" % RESET)
    if changed:
        path.write_text("\n".join(lines) + "\n")


if __name__ == "__main__":
    if len(sys.argv) != 2:
        raise SystemExit("usage: enable_firmware_reset <policy.yaml>")
    main(Path(sys.argv[1]))
