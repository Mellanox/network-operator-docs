---
title: Configuration Details
---

{/*
  SPDX-FileCopyrightText: Copyright (c) 2024 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
  SPDX-License-Identifier: Apache-2.0
*/}

## Configuration details

* `numVFs`: if provided, configure SR-IOV VFs via nvconfig.
  * This is a mandatory parameter.
  * E.g: if `numVFs=2` then `SRIOV_EN=1` and `SRIOV_NUM_OF_VFS=2`.
  * If `numVFs=0` then `SRIOV_EN=0` and `SRIOV_NUM_OF_VFS=0`.
* `linkType`: if provided configure `linkType` for the NIC for all NIC ports.
  * This is a mandatory parameter.
  * E.g `linkType = Infiniband` then set `LINK_TYPE_P1=IB` and `LINK_TYPE_P2=IB` if second PCI function is present
* `pciPerformanceOptimized`: performs PCI performance optimizations. If enabled then by default the following will happen:
  * Set PCI max read request size for each PF to `4096` (note: this is a runtime config and is not persistent)
  * Users can override the runtime value via `maxReadRequest`
* `roceOptimized`: performs RoCE related optimizations. If enabled performs the following by default:
  * Nvconfig set for both ports (can be applied from PF0)
    * Conditionally applied for second port if present
      * `ROCE_CC_PRIO_MASK_P1=255`, `ROCE_CC_PRIO_MASK_P2=255`
      * `CNP_DSCP_P1=48`, `CNP_DSCP_P2=48`
      * `CNP_802P_PRIO_P1=6`, `CNP_802P_PRIO_P2=6`
  * Configure pfc (Priority Flow Control) for priority 3, set trust to dscp on each PF, set ToS (Type of Service) to 0.
    * Non-persistent (need to be applied after each boot)
    * Users can override values via `trust`, `pfc` and `tos` parameters
  * Can only be enabled with `linkType=Ethernet`
* `gpuDirectOptimized`: performs gpu direct optimizations. ATM only optimizations for Baremetal environment are supported. If enabled perform the following:
  * Set nvconfig `ATS_ENABLED=0`
  * Can only be enabled when `pciPerformanceOptimized` is enabled
  * Both the numeric values and their string aliases, supported by NVConfig, are allowed (e.g. `REAL_TIME_CLOCK_ENABLE=False`, `REAL_TIME_CLOCK_ENABLE=0`).
  * For per port parameters (suffix `_P1`, `_P2`) parameters with `_P2` suffix are ignored if the device is single port.
* `planRef`: names a shared DMSPlanParams in the same namespace. Template settings become explicit overrides on the compiled plan.

For ordinary templates without `planRef`, omitted non-volatile configuration settings retain the existing policy of restoring device defaults. Omitted settings in a plan-backed template do not override the plan.

## Spectrum-X Configuration

Spectrum-X uses DMSPlanParams and a structured `spcx-blueprint` ConfigMap containing
`data["blueprint.yaml"]`. Spectrum-X Operator resolves host target bindings; NCO
uses dms-lib to compile the selected plan and configure the selected ASICs. When
software CC is requested, dms-lib runs one process on each selected NIC's main
PF and applies CC settings per port. NCO coordinates maintenance and reboots
and reconciles again when a running CC process exits.
The obsolete `spectrumXOptimized` section and duplicate NCO planner are removed.

See [shared DMS plan configuration](https://github.com/Mellanox/nic-configuration-operator/blob/network-operator-v27.1.0-beta.2/docs/dms-plan-configuration.md), the
[single-plane example](https://github.com/Mellanox/nic-configuration-operator/blob/network-operator-v27.1.0-beta.2/docs/examples/spectrum-x/example-nicconfigurationtemplate-spectrum-x.yaml)
and the [multiplane example](https://github.com/Mellanox/nic-configuration-operator/blob/network-operator-v27.1.0-beta.2/docs/examples/spectrum-x/example-nicconfigurationtemplate-spectrum-x-multiplane.yaml).
The authored blueprint determines supported profiles, platform types and hardware
or software plane-load-balancing recipes.

