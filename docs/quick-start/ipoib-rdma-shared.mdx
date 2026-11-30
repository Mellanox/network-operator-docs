---
title: "Deploy IP over InfiniBand with RDMA Shared Device"
---

{/*
  SPDX-FileCopyrightText: Copyright (c) 2024 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
  SPDX-License-Identifier: Apache-2.0
*/}

<Note>
These manifests are the Kubernetes Launch Kit render for preset `GB200-NVL-NVIDIA-GB200` and the Network Operator `${network_operator_version}` release line. East-west adapters on this preset are ConnectX-7 (`nicType` `1021`), which supports InfiniBand. BlueField-3 SuperNIC (`a2dc`) is Ethernet-only. Multirail stays at the Launch Kit default, so each east-west rail is its own document in the pool and network files. Install the Network Operator chart before applying these custom resources. Helm `values.yaml` is omitted.

```bash
l8k generate \
  --for GB200-NVL-NVIDIA-GB200 \
  --node-selector "nvidia.com/gpu.product=NVIDIA-GB200" \
  --network-operator-release <MAJOR.MINOR> \
  --fabric infiniband \
  --deployment-type rdma_shared \
  --skip-network-operator-helm \
  --save-deployment-files ./deployment
```

Replace `<MAJOR.MINOR>` with the release line of Network Operator `${network_operator_version}` (for example, `26.10` for `v26.10.0`).

For the Launch Kit discover, deploy, and validate flow, see [Configuration Assistance with Kubernetes Launch Kit](/k8s-launch-kit/k8s-launch-kit).
</Note>

**Prerequisite**: Label the target nodes

The `--node-selector` of the command above is copied into every manifest of the bundle: the NIC node policy, the IP pools, the NIC configuration template, and the example DaemonSet. Only nodes that carry the label `nvidia.com/gpu.product=NVIDIA-GB200` are selected. A node without it gets no NIC configuration and no example pod. Installing the Network Operator does not add this label; NVIDIA GPU Feature Discovery, which is part of the GPU Operator, does.

Check which of the nodes you want to use have the label:

```bash
kubectl get nodes -L nvidia.com/gpu.product
```

If the column is empty or shows a different value, choose one of these options.

Add the label to the nodes:

```bash
kubectl label node <node-name> nvidia.com/gpu.product=NVIDIA-GB200
```

Or run `l8k generate` again with `--node-selector` set to a `key=value` label that those nodes already carry, for example the value that GPU Feature Discovery reports, or `feature.node.kubernetes.io/pci-15b3.present=true` for every node with an NVIDIA networking device when Node Feature Discovery runs in the cluster. Launch Kit uses the new selector in all the manifests, so the steps below stay the same.

**Prepare the generated files**

The generated files need two corrections before you apply them. The manifests shown on this page already include both.

*Lowercase the preset name.* `l8k generate` writes the preset name, `GB200-NVL-NVIDIA-GB200`, into the names of the policies, IP pools, networks, and DaemonSet. Kubernetes rejects uppercase letters in object names, so lowercase it in the generated files. The file names stay as they are.

```bash
cd deployment/network-operator
sed -i.bak 's/GB200-NVL-NVIDIA-GB200/gb200-nvl-nvidia-gb200/g' [0-9]*-*.yaml
rm -f ./*.bak
grep -n 'GB200-NVL-NVIDIA-GB200' [0-9]*-*.yaml
```

The last command must print nothing. Run the `kubectl apply` commands below from this directory.

*Enable the firmware reset.* The external BMC of GB200 systems keeps the NIC powered through an OS reboot, and the NIC Configuration Operator applies non-volatile NIC settings only when `FW_RESET_AFTER_CONFIG_UPDATE` is `true`. `l8k generate` does not set it, so a `NicConfigurationTemplate` change would drain and reboot nodes without applying the settings. In `10-nicclusterpolicy.yaml`, add the variable under `spec.nicConfigurationOperator`:

```yaml
spec:
  nicConfigurationOperator:
    env:
    - name: "FW_RESET_AFTER_CONFIG_UPDATE"
      value: "true"
```

Keep the other settings of that section. If the file already has an `env:` list there, add the entry to it instead of adding a second `env:` key, and make sure the variable appears only once.

Apply the numbered files under `deployment/network-operator/` in filename order.

**Step 1**: Create NicClusterPolicy

<Code src="../../examples/processed/ipoib-rdma-shared/10-nicclusterpolicy.yaml" language="yaml" title={false} />

```bash
kubectl apply -f 10-nicclusterpolicy.yaml
```

**Step 2**: Create NicNodePolicy

<Code src="../../examples/processed/ipoib-rdma-shared/11-nicnodepolicy-GB200-NVL-NVIDIA-GB200.yaml" language="yaml" title={false} />

```bash
kubectl apply -f 11-nicnodepolicy-GB200-NVL-NVIDIA-GB200.yaml
```

**Step 3**: Create IPPool resources for nv-ipam

<Code src="../../examples/processed/ipoib-rdma-shared/20-ippool-GB200-NVL-NVIDIA-GB200.yaml" language="yaml" title={false} />

```bash
kubectl apply -f 20-ippool-GB200-NVL-NVIDIA-GB200.yaml
```

**Step 4**: Create IPoIBNetwork resources

<Code src="../../examples/processed/ipoib-rdma-shared/30-ipoibnetwork-GB200-NVL-NVIDIA-GB200.yaml" language="yaml" title={false} />

```bash
kubectl apply -f 30-ipoibnetwork-GB200-NVL-NVIDIA-GB200.yaml
```

**Step 5**: Enable the Maintenance Operator

This example applies a `NicConfigurationTemplate`. The [Quick Start Helm install](/quick-start/quick-start-k8s#install-network-operator-helm-chart) leaves `maintenanceOperator.enabled` at its default `false`. Enable it before the template. NIC configuration changes that require node maintenance cannot finish without it.

```bash
helm upgrade network-operator nvidia/network-operator \
  -n nvidia-network-operator \
  --reuse-values \
  --version ${network_operator_version} \
  --set maintenanceOperator.enabled=true
```

**Step 6**: Create the NIC configuration template

<Code src="../../examples/processed/ipoib-rdma-shared/30-nicconfigurationtemplate-GB200-NVL-NVIDIA-GB200.yaml" language="yaml" title={false} />

```bash
kubectl apply -f 30-nicconfigurationtemplate-GB200-NVL-NVIDIA-GB200.yaml
```

**Step 7**: Deploy the example DaemonSet

<Code src="../../examples/processed/ipoib-rdma-shared/40-example-daemonset-GB200-NVL-NVIDIA-GB200.yaml" language="yaml" title={false} />

```bash
kubectl apply -f 40-example-daemonset-GB200-NVL-NVIDIA-GB200.yaml
```

**Step 8**: Verify the deployment

```bash
kubectl -n default get daemonset ipoib-test-gb200-nvl-nvidia-gb200
kubectl -n default get pods -l app=ipoib-test-gb200-nvl-nvidia-gb200
```

Run connectivity checks with the same bundle. You are still in `deployment/network-operator`, so the bundle directory, `deployment`, is the parent directory:

```bash
l8k validate --deployment-files ..
```

**Complete Configuration**

<Code src="../../examples/processed/ipoib-rdma-shared/complete.yaml" language="yaml" title={false} />
