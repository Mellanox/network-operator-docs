---
title: "DOCA Telemetry Service for Spectrum-X"
---

{/*
  SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
  SPDX-License-Identifier: Apache-2.0
*/}

When `spec.docaTelemetryService` is enabled in `NicClusterPolicy`, NVIDIA Network Operator deploys [DOCA Telemetry Service (DTS)](https://docs.nvidia.com/doca/sdk/doca+telemetry+service+guide/index.html) with a default ConfigMap. For Spectrum-X deployments — including both **GB (Spectrum-X RA 2.x)** and **VR (Spectrum-X RA 3.x)** — you can replace the default configuration with a custom `ConfigMap` referenced by `spec.docaTelemetryService.config.fromConfigMap`.

<Note>
When `spec.docaTelemetryService.config.fromConfigMap` is set, Network Operator does not deploy its default DTS ConfigMap and mounts the specified ConfigMap instead.
</Note>

## When to use a custom DTS ConfigMap

Create a custom DTS ConfigMap in the following cases:

- **Spectrum-X telemetry providers**: Enable Spectrum-X telemetry providers such as `sysfs`, `ethtool`, `amber`, `ppcc_eth`, and embedded `dcgm`. You can also disable noisy sub-providers such as `sysfs.rate` and `sysfs.ib_mr_cache`.
- **Node-specific topology labels**: Attach per-node topology metadata (such as `node`, `rack`, and scalable unit `su`) via `level_labels.ini` using `k8s_node(...)` expressions. These Kubernetes node labels can be derived from the Spectrum-X topology file (for example, via Kubernetes Launch Kit). `k8s_node(...)` requires **DTS 1.28.2 or later** and **Network Operator v27.1 or later** (which renders the `NODE_NAME` environment variable and node `get` RBAC on the DTS pod; v26.10.1 has neither, and on older versions the labels are silently omitted). You can also enable `add-pci-address-label=true` for hardware identification on exported Prometheus metrics.
- **High-density node tuning**: Increase file-descriptor limits (`nofile-limit`, since container defaults of `1024` are often too low for dense Spectrum-X `sysfs` collection) or adjust sampling intervals (`update`), buffer sizes, and log verbosity.
- **Custom Prometheus or output settings**: Customize Prometheus logging intervals or data output paths while keeping port `9189` so existing scrape configurations continue to work.

## Supported providers and prerequisites

The table below summarizes the providers commonly enabled in a custom Spectrum-X DTS ConfigMap and any host or DaemonSet prerequisites they require. Different Spectrum-X RA versions might suggest different providers, so check the provider set against the RA version your deployment uses.

| Provider | What it collects | Prerequisites and notes |
| --- | --- | --- |
| `sysfs` | RDMA, InfiniBand, and network interface `sysfs` counters. | Disable `sysfs.rate` and `sysfs.ib_mr_cache` if not needed; raise `nofile-limit` on dense nodes. |
| `ethtool` | NIC driver and hardware statistics via `ethtool`. | No extra DaemonSet mounts required. |
| `amber` | Link diagnostics and transceiver/port health telemetry. | Requires `mlx5_fwctl` (used by default since DTS 1.27.1 via `amber_use_fwctl_device=1`; Network Operator mounts `/dev/fwctl`). `/dev/mst` is only needed with `amber_use_fwctl_device=0`. |
| `ppcc_eth` | Programmable Packet Congestion Control (PPCC) Ethernet telemetry. | Requires `mlx5_fwctl` (used by default since DTS 1.27.1 via the DOCA `fwctl` backend). `/dev/mst` is only needed with `ppcc_eth_device_name_type=mst`. |
| `dcgm` | Embedded NVIDIA DCGM GPU telemetry. | Runs embedded in `clx` and requires GPU access in the DTS pod (`runtimeClassName: nvidia`, `NVIDIA_VISIBLE_DEVICES=all`, `NVIDIA_DRIVER_CAPABILITIES=utility`, and `LD_LIBRARY_PATH=/lib/x86_64-linux-gnu:/usr/lib/x86_64-linux-gnu` to avoid host library conflicts). Network Operator does not render these pod settings automatically; this provider is commented out in the example below. |

<Note>
**OVS-DOCA / xPlane telemetry:** DTS has no `ovs` provider (`enable-provider=ovs` does nothing). Instead, OVS-DOCA acts as an IPC client (`clx_api`) and pushes its metrics to DTS when configured with `other_config:doca-telemetry=true` and `other_config:doca-telemetry-ipc=true`. OVS-DOCA reaches DTS through two channels, and both must line up:

- **Shared memory:** set `spec.docaTelemetryService.shareHostSharedMemory: true` in `NicClusterPolicy` (available in Network Operator v26.10.1 or later; see the policy example below). DTS then mounts the host's whole `/dev/shm`, which matches the default shared-memory path OVS-DOCA uses on the node. No DaemonSet change is needed.
- **Sockets:** OVS-DOCA must use the socket directory that Network Operator mounts for DTS. See [OVS-DOCA IPC socket path](#ovs-doca-ipc-socket-path).
</Note>

## Example custom ConfigMap

The following ConfigMap is provided as an example for Spectrum-X telemetry. Adjust the enabled providers and label selectors to match your cluster environment before applying it.

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: dts-spectrum-x
  namespace: nvidia-network-operator
data:
  dts_config_map.ini: |
    ############################ GENERAL CONFIGURATION ############################
    # Maximum time (in seconds) before collected data is synced/flushed.
    sync-time-limit=10000

    # Sizes (in bytes) of the internal buffers used by counter and event providers.
    counter-buffer-size=65536
    event-buffer-size=65536

    # Verbosity levels: error=3, info=6, debug=7
    verbose=6

    # Sampling interval for providers (in milliseconds).
    update=1000

    standalone=true

    # The operator backs /config with a host path, so the runtime cache survives
    # a pod restart and does not have to be rebuilt on every reschedule.
    runtime-configuration-folder=/config/clx_last_runtime_conf
    idle-time-limit=0

    # Container defaults are usually 1024, which is too low for dense Spectrum-X
    # sysfs runs.
    nofile-limit=8192

    ################################### PROVIDERS #################################
    # Use providers only when explicitly enabled
    enable-explicitly=true

    enable-provider=sysfs
    # The sysfs.rate component calculates rate of sysfs counters and is usually unnecessary
    disable-provider=sysfs.rate
    # The sysfs.ib_mr_cache component is usually unnecessary
    disable-provider=sysfs.ib_mr_cache

    enable-provider=ethtool

    # Uses mlx5_fwctl by default since DTS 1.27.1. /dev/mst is only needed with ppcc_eth_device_name_type=mst.
    enable-provider=ppcc_eth

    # PPCC optional parameters
    #ppcc_eth_devices=mlx5_0,mlx5_1
    #ppcc_algo_slot=0
    #ppcc_eth_pf_sibling_sharing=true

    # Uses mlx5_fwctl by default since DTS 1.27.1 (amber_use_fwctl_device=1).
    # /dev/mst is only needed with amber_use_fwctl_device=0.
    enable-provider=amber
    amber_update_interval_sec=30

    # DCGM runs embedded in clx (no nv-hostengine needed). Requires GPU access
    # in the DTS pod (see Provider prerequisites and limitations).
    #enable-provider=dcgm
    dcgm_events_enable_common_fields=1
    dcgm_events_enable_prof_fields=0
    dcgm_events_enable_ecc_fields=0
    dcgm_events_enable_nvlink_fields=0
    dcgm_events_enable_nvswitch_fields=0
    dcgm_events_enable_vgpu_fields=0
    dcgm_events_enable_uuid_label=0
    dcgm_events_enable_platform_labels=0
    dcgm_events_profile_period=1000
    dcgm_events_monitor_period=5000
    dcgm_events_static_period=120000

    ################################ DATA OUTPUTS #################################
    # Even if the data writer is disabled, save schemas to the default path
    schema-path=/data/schema

    ################################ Prometheus ###################################
    # 9189 is the default port used by Network Operator's DTS ConfigMap; keeping it
    # preserves compatibility with existing scrape configurations.
    prometheus=http://0.0.0.0:9189

    prometheus-statistics-log-interval-sec=300

    # Adds PCI address as a label to metrics for hardware identification
    add-pci-address-label=true

    ################################ Labels #######################################
    level-labels-file=/config/level_labels.ini

    ################################ Ad Hoc File ##################################
    ad-hoc-runner-file=/config/clx_ad_hoc_runner_config.ini
  level_labels.ini: |
    [global_labels]
    node=k8s_node(.metadata.name)
    rack=k8s_node(.metadata.labels["example.com/rack"])
    su=k8s_node(.metadata.labels["example.com/su"])
```

## OVS-DOCA IPC socket path

DTS listens for short IPC messages on the host directory `/var/opt/doca-telemetry/ipc_sockets`, which Network Operator mounts into the DTS container (there is no operator setting to change this path). OVS-DOCA uses the DOCA default `/opt/mellanox/doca/services/telemetry/ipc_sockets`, so the two paths differ by default.

Configure OVS-DOCA on each node to use `/var/opt/doca-telemetry/ipc_sockets` as its telemetry IPC socket directory. Do not change the DTS DaemonSet to match the DOCA default: the operator renders and reconciles that DaemonSet, so manual edits are reverted.

## Apply the ConfigMap and reference it in NicClusterPolicy

1. Create the ConfigMap in the `nvidia-network-operator` namespace:

   ```bash
   kubectl apply -f dts-spectrum-x-configmap.yaml
   ```

2. Reference the ConfigMap in `NicClusterPolicy` under `spec.docaTelemetryService.config.fromConfigMap`:

   ```yaml
   apiVersion: mellanox.com/v1alpha1
   kind: NicClusterPolicy
   metadata:
     name: nic-cluster-policy
   spec:
     docaTelemetryService:
       image: doca_telemetry
       repository: nvcr.io/nvidia/doca
       version: <dts-image-version>
       # Mounts the host's whole /dev/shm for OVS-DOCA IPC clients running on the node.
       shareHostSharedMemory: true
       config:
         fromConfigMap: dts-spectrum-x
   ```
