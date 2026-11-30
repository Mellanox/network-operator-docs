#!/usr/bin/env python3
# SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0

"""Tests for hack/enable_firmware_reset.py.

The helper edits YAML as text, so the tests compare whole files: the expected
output is written out in full, which also proves that no unrelated setting
changed. Run with `make docs-script-test` (standard library only).
"""

import difflib
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))

import enable_firmware_reset as efr  # noqa: E402

try:
    import yaml
except ImportError:  # PyYAML is optional; the text comparisons are the main check.
    yaml = None

RESET = efr.RESET

HEAD = """\
apiVersion: mellanox.com/v1alpha1
kind: NicClusterPolicy
metadata:
  name: nic-cluster-policy
  annotations:
    nvidia.kubernetes-launch-kit.version: "v26.10.0"
spec:
  nicConfigurationOperator:
    operator:
      image: nic-configuration-operator
      repository: "nvcr.io/nvidia/mellanox"
      version: "network-operator-v26.10.0"
    configurationDaemon:
      image: nic-configuration-operator-daemon
      repository: "nvcr.io/nvidia/mellanox"
      version: "network-operator-v26.10.0"
"""

# Another component with its own env list. It must never be touched.
TAIL = """\
    logLevel: info
  nvIpam:
    image: nvidia-k8s-ipam
    env:
    - name: OTHER_COMPONENT_SETTING
      value: "keep"
    enableWebhook: false
  secondaryNetwork:
    multus:
      image: multus-cni
"""


def policy(env_lines=""):
    """A NicClusterPolicy whose nicConfigurationOperator holds env_lines."""
    return HEAD + env_lines + TAIL


class Base(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)

    def run_on(self, text):
        path = Path(self.tmp.name) / "10-nicclusterpolicy.yaml"
        path.write_text(text)
        efr.main(path)
        return path.read_text()

    def assertOnlyAdded(self, before, after, added):
        """after is before plus exactly the lines in added: nothing else moved."""
        diff = [d for d in difflib.ndiff(before.splitlines(), after.splitlines()) if d[0] in "+-"]
        self.assertEqual(diff, ["+ " + line for line in added])

    def assertValidYaml(self, text):
        if yaml is None:
            return
        docs = yaml.safe_load(text)
        env = docs["spec"]["nicConfigurationOperator"]["env"]
        names = [item["name"] for item in env]
        self.assertEqual(names.count(RESET), 1)
        self.assertEqual(env[names.index(RESET)]["value"], "true")
        self.assertEqual(
            docs["spec"]["nvIpam"]["env"],
            [{"name": "OTHER_COMPONENT_SETTING", "value": "keep"}],
        )


class AbsentEnv(Base):
    def test_adds_env_before_log_level(self):
        before = policy()
        after = self.run_on(before)
        self.assertEqual(
            after,
            policy('    env:\n    - name: "FW_RESET_AFTER_CONFIG_UPDATE"\n      value: "true"\n'),
        )
        self.assertOnlyAdded(
            before, after, ["    env:", '    - name: "FW_RESET_AFTER_CONFIG_UPDATE"', '      value: "true"']
        )
        self.assertValidYaml(after)

    def test_appends_to_the_section_without_log_level(self):
        before = (HEAD + TAIL).replace("    logLevel: info\n", "")
        after = self.run_on(before)
        self.assertOnlyAdded(
            before, after, ["    env:", '    - name: "FW_RESET_AFTER_CONFIG_UPDATE"', '      value: "true"']
        )
        self.assertValidYaml(after)

    def test_second_run_changes_nothing(self):
        once = self.run_on(policy())
        self.assertEqual(self.run_on(once), once)


class EmptyEnv(Base):
    def check(self, empty):
        before = policy(empty)
        after = self.run_on(before)
        self.assertEqual(
            after,
            policy('    env:\n    - name: "FW_RESET_AFTER_CONFIG_UPDATE"\n      value: "true"\n'),
        )
        self.assertValidYaml(after)

    def test_empty_flow_list(self):
        self.check("    env: []\n")

    def test_null_and_bare_key(self):
        self.check("    env:\n")
        self.check("    env: null\n")
        self.check("    env: ~\n")


class ListIndentStyles(Base):
    OTHER_FLUSH = '    env:\n    - name: HTTP_PROXY\n      value: "http://proxy:3128"\n'
    OTHER_INDENTED = '    env:\n      - name: HTTP_PROXY\n        value: "http://proxy:3128"\n'

    def test_dash_level_with_key(self):
        before = policy(self.OTHER_FLUSH)
        after = self.run_on(before)
        self.assertOnlyAdded(
            before, after, ['    - name: "FW_RESET_AFTER_CONFIG_UPDATE"', '      value: "true"']
        )
        self.assertIn(self.OTHER_FLUSH + '    - name: "FW_RESET_AFTER_CONFIG_UPDATE"\n', after)
        self.assertValidYaml(after)

    def test_dash_indented_under_key(self):
        before = policy(self.OTHER_INDENTED)
        after = self.run_on(before)
        self.assertOnlyAdded(
            before, after, ['      - name: "FW_RESET_AFTER_CONFIG_UPDATE"', '        value: "true"']
        )
        self.assertIn(self.OTHER_INDENTED + '      - name: "FW_RESET_AFTER_CONFIG_UPDATE"\n', after)
        self.assertValidYaml(after)

    def test_existing_false_value_is_set_in_place(self):
        for env in (
            '    env:\n    - name: "FW_RESET_AFTER_CONFIG_UPDATE"\n      value: "false"\n',
            '    env:\n      - name: FW_RESET_AFTER_CONFIG_UPDATE\n        value: \'false\'\n',
        ):
            before = policy(env)
            after = self.run_on(before)
            self.assertEqual(len(after.splitlines()), len(before.splitlines()))
            self.assertEqual(after.count(RESET), 1)
            self.assertIn('value: "true"', after)
            self.assertNotIn("false", after.split("nvIpam")[0])
            self.assertValidYaml(after)

    def test_correct_entry_is_left_alone(self):
        for env in (
            '    env:\n    - name: "FW_RESET_AFTER_CONFIG_UPDATE"\n      value: "true"\n',
            '    env:\n      - name: FW_RESET_AFTER_CONFIG_UPDATE\n        value: "true"\n',
            '    env:\n    - name: HTTP_PROXY\n      value: "x"\n'
            '    - name: FW_RESET_AFTER_CONFIG_UPDATE\n      value: "true"\n',
        ):
            before = policy(env)
            self.assertEqual(self.run_on(before), before)


class DuplicateEntries(Base):
    def test_duplicate_reset_entries_in_one_list(self):
        before = policy(
            "    env:\n"
            '    - name: "FW_RESET_AFTER_CONFIG_UPDATE"\n      value: "false"\n'
            '    - name: HTTP_PROXY\n      value: "x"\n'
            '    - name: "FW_RESET_AFTER_CONFIG_UPDATE"\n      value: "false"\n'
        )
        after = self.run_on(before)
        self.assertEqual(after.count(RESET), 1)
        self.assertEqual(after.count("HTTP_PROXY"), 1)
        self.assertLess(after.index(RESET), after.index("HTTP_PROXY"))
        self.assertValidYaml(after)

    def test_two_env_keys_merge_into_one_list(self):
        before = policy(
            "    env:\n"
            '    - name: A\n      value: "1"\n'
            "    env:\n"
            '    - name: "FW_RESET_AFTER_CONFIG_UPDATE"\n      value: "false"\n'
            '    - name: B\n      value: "2"\n'
        )
        after = self.run_on(before)
        section = after.split("    logLevel: info")[0]
        self.assertEqual(section.count("    env:"), 1)
        self.assertEqual(section.count(RESET), 1)
        for name in ("A", "B"):
            self.assertEqual(section.count("- name: %s\n" % name), 1)
        self.assertEqual(self.run_on(after), after)
        self.assertValidYaml(after)


class UnrelatedSettings(Base):
    def test_only_the_env_lines_change(self):
        env = (
            "    # keep the proxy for image pulls\n"
            '    env:\n    - name: HTTP_PROXY\n      value: "http://proxy:3128"\n'
            '    - name: NO_PROXY\n      value: "10.0.0.0/8"\n'
        )
        before = policy(env)
        after = self.run_on(before)
        self.assertOnlyAdded(
            before, after, ['    - name: "FW_RESET_AFTER_CONFIG_UPDATE"', '      value: "true"']
        )
        self.assertIn("# keep the proxy for image pulls", after)

    def test_other_components_env_is_never_touched(self):
        after = self.run_on(policy())
        self.assertIn(
            "  nvIpam:\n    image: nvidia-k8s-ipam\n    env:\n"
            '    - name: OTHER_COMPONENT_SETTING\n      value: "keep"\n    enableWebhook: false\n',
            after,
        )

    def test_nic_settings_keep_their_values(self):
        before = policy('    env:\n    - name: "FW_RESET_AFTER_CONFIG_UPDATE"\n      value: "false"\n')
        after = self.run_on(before)
        for line in HEAD.splitlines() + TAIL.splitlines():
            self.assertIn(line, after.splitlines())

    def test_file_without_the_section_is_rejected_and_unchanged(self):
        text = "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: x\n"
        path = Path(self.tmp.name) / "other.yaml"
        path.write_text(text)
        with self.assertRaises(SystemExit):
            efr.main(path)
        self.assertEqual(path.read_text(), text)

    def test_unrecognized_env_entry_is_rejected_and_unchanged(self):
        text = policy("    env:\n    - {name: A, value: b}\n")
        path = Path(self.tmp.name) / "10-nicclusterpolicy.yaml"
        path.write_text(text)
        with self.assertRaises(SystemExit):
            efr.main(path)
        self.assertEqual(path.read_text(), text)


class CommittedExamples(unittest.TestCase):
    """The generated GB200 policies already carry the reset, so the helper is a no-op."""

    def test_committed_infiniband_policies_are_stable(self):
        root = HERE.parent / "examples" / "processed"
        files = [root / name / "10-nicclusterpolicy.yaml" for name in ("sriov-ib-rdma", "ipoib-rdma-shared")]
        for path in files:
            if not path.exists():
                self.skipTest("%s is not rendered" % path)
            with tempfile.TemporaryDirectory() as tmp:
                copy = Path(tmp) / path.name
                copy.write_text(path.read_text())
                efr.main(copy)
                self.assertEqual(copy.read_text(), path.read_text(), path)


class CommandLine(unittest.TestCase):
    def test_usage_error(self):
        result = subprocess.run(
            [sys.executable, str(HERE / "enable_firmware_reset.py")], capture_output=True, text=True
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("usage", result.stderr)

    def test_edits_the_file_it_is_given(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "10-nicclusterpolicy.yaml"
            path.write_text(policy())
            result = subprocess.run(
                [sys.executable, str(HERE / "enable_firmware_reset.py"), str(path)],
                capture_output=True,
                text=True,
            )
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertIn(RESET, path.read_text())


if __name__ == "__main__":
    unittest.main()
