---
title: "Deploy SR-IOV Network with RDMA"
---

{/*
  SPDX-FileCopyrightText: Copyright (c) 2024 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
  SPDX-License-Identifier: Apache-2.0
*/}

<Note>
These manifests are the Kubernetes Launch Kit render for preset `PowerEdge-XE9680-H200` and the Network Operator `${network_operator_version}` release line. Multirail stays at the Launch Kit default, so each east-west rail is its own document in the pool, policy, and network files. Install the Network Operator chart before applying these custom resources. Helm `values.yaml` is omitted.

```bash
l8k generate \
  --for PowerEdge-XE9680-H200 \
  --node-selector "nvidia.com/gpu.product=NVIDIA-H200" \
  --network-operator-release <MAJOR.MINOR> \
  --fabric ethernet \
  --deployment-type sriov \
  --skip-network-operator-helm \
  --save-deployment-files ./deployment
```

Replace `<MAJOR.MINOR>` with the release line of Network Operator `${network_operator_version}` (for example, `26.10` for `v26.10.0`).

For the Launch Kit discover, deploy, and validate flow, see [Configuration Assistance with Kubernetes Launch Kit](/k8s-launch-kit/k8s-launch-kit).
</Note>

**Prerequisite**: Label the target nodes

The `--node-selector` of the command above is copied into every manifest of the bundle: the NIC node policy, the IP pools, the NIC configuration template, and the example DaemonSet. Only nodes that carry the label `nvidia.com/gpu.product=NVIDIA-H200` are selected. A node without it gets no NIC configuration and no example pod. Installing the Network Operator does not add this label; NVIDIA GPU Feature Discovery, which is part of the GPU Operator, does.

Check which of the nodes you want to use have the label:

```bash
kubectl get nodes -L nvidia.com/gpu.product
```

If the column is empty or shows a different value, choose one of these options.

Add the label to the nodes:

```bash
kubectl label node <node-name> nvidia.com/gpu.product=NVIDIA-H200
```

Or run `l8k generate` again with `--node-selector` set to a `key=value` label that those nodes already carry, for example the value that GPU Feature Discovery reports, or `feature.node.kubernetes.io/pci-15b3.present=true` for every node with an NVIDIA networking device when Node Feature Discovery runs in the cluster. Launch Kit uses the new selector in all the manifests, so the steps below stay the same.

**Prepare the generated files**

`l8k generate` writes the preset name, `PowerEdge-XE9680-H200`, into the names of the policies, IP pools, networks, and DaemonSet. Kubernetes rejects uppercase letters in object names, so lowercase it in the generated files before you apply them. The file names stay as they are. The manifests shown on this page already have this change.

```bash
cd deployment/network-operator
sed -i.bak 's/PowerEdge-XE9680-H200/poweredge-xe9680-h200/g' [0-9]*-*.yaml
rm -f ./*.bak
grep -n 'PowerEdge-XE9680-H200' [0-9]*-*.yaml
```

The last command must print nothing. Run the `kubectl apply` commands below from this directory.

Apply the numbered files under `deployment/network-operator/` in filename order.

**Step 1**: Create NicClusterPolicy

<Code src="../../examples/processed/sriov-network-rdma/10-nicclusterpolicy.yaml" language="yaml" title={false} />

```bash
kubectl apply -f 10-nicclusterpolicy.yaml
```

**Step 2**: Create NicNodePolicy

<Code src="../../examples/processed/sriov-network-rdma/11-nicnodepolicy-PowerEdge-XE9680-H200.yaml" language="yaml" title={false} />

```bash
kubectl apply -f 11-nicnodepolicy-PowerEdge-XE9680-H200.yaml
```

**Step 3**: Create IPPool resources for nv-ipam

<Code src="../../examples/processed/sriov-network-rdma/20-ippool-PowerEdge-XE9680-H200.yaml" language="yaml" title={false} />

```bash
kubectl apply -f 20-ippool-PowerEdge-XE9680-H200.yaml
```

**Step 4**: Prepare the SR-IOV operator for NIC configuration

This example applies a `NicConfigurationTemplate` and a `SriovNetworkNodePolicy`. The [Quick Start Helm install](/quick-start/quick-start-k8s#install-network-operator-helm-chart) only enables the SR-IOV operator. Apply both settings below before the template. Otherwise the SR-IOV config daemon and the NIC Configuration Operator change the same NIC at the same time.

Upgrade the chart so the config daemon waits until NIC configuration finishes, and enable the Maintenance Operator that the NIC Configuration Operator uses:

```bash
helm upgrade network-operator nvidia/network-operator \
  -n nvidia-network-operator \
  --reuse-values \
  --version ${network_operator_version} \
  --set maintenanceOperator.enabled=true \
  --set-json 'sriov-network-operator.sriovOperatorConfig.configDaemonNodeSelector={"beta.kubernetes.io/os":"linux","network.nvidia.com/operator.mofed.wait":"false","network.nvidia.com/operator.nic-configuration.wait":"false"}'
```

Disable the SR-IOV Network Operator `mellanox` plugin:

```bash
kubectl patch sriovoperatorconfigs.sriovnetwork.openshift.io -n nvidia-network-operator default --patch '{ "spec": { "disablePlugins": ["mellanox"]} }' --type='merge'
```

The full requirements are in [Use of NIC Configuration Operator together with SR-IOV Network Operator](/nic-conf-operator/nic-fw-configuration#use-of-nic-configuration-operator-together-with-sr-iov-network-operator).

**Step 5**: Create the NIC configuration template

<Code src="../../examples/processed/sriov-network-rdma/30-nicconfigurationtemplate-PowerEdge-XE9680-H200.yaml" language="yaml" title={false} />

```bash
kubectl apply -f 30-nicconfigurationtemplate-PowerEdge-XE9680-H200.yaml
```

**Step 6**: Configure SR-IOV

<Code src="../../examples/processed/sriov-network-rdma/40-sriovnetworknodepolicy-PowerEdge-XE9680-H200.yaml" language="yaml" title={false} />

```bash
kubectl apply -f 40-sriovnetworknodepolicy-PowerEdge-XE9680-H200.yaml
```

**Step 7**: Create the SR-IOV networks

<Code src="../../examples/processed/sriov-network-rdma/50-sriovnetwork-PowerEdge-XE9680-H200.yaml" language="yaml" title={false} />

```bash
kubectl apply -f 50-sriovnetwork-PowerEdge-XE9680-H200.yaml
```

**Step 8**: Deploy the example DaemonSet

<Code src="../../examples/processed/sriov-network-rdma/60-example-daemonset-PowerEdge-XE9680-H200.yaml" language="yaml" title={false} />

```bash
kubectl apply -f 60-example-daemonset-PowerEdge-XE9680-H200.yaml
```

**Step 9**: Verify the deployment

```bash
kubectl -n default get daemonset sriov-test-poweredge-xe9680-h200
kubectl -n default get pods -l app=sriov-test-poweredge-xe9680-h200
```

Run connectivity checks with the same bundle. You are still in `deployment/network-operator`, so the bundle directory, `deployment`, is the parent directory:

```bash
l8k validate --deployment-files ..
```

**Complete Configuration**

<Code src="../../examples/processed/sriov-network-rdma/complete.yaml" language="yaml" title={false} />
