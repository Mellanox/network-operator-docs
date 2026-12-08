.. license-header
  SPDX-FileCopyrightText: Copyright (c) 2024 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
  SPDX-License-Identifier: Apache-2.0

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

  http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.

.. headings # #, * *, =, -, ^, "
.. include:: ../common/vars.rst

.. _container_images_digest:

****************************************
NVIDIA Network Operator Container Images
****************************************



.. list-table::
   :header-rows: 1

   * - Repository
     - Image Name
     - Tag
     - Digest
   * - nvcr.io/nvidia/cloud-native
     - network-operator
     - v26.4.2
     - sha256:768c633126e09d7733864db342467cb72b278796eb527a2052884df39558a2db
   * - nvcr.io/nvidia/mellanox
     - network-operator-init-container
     - network-operator-v26.4.2
     - sha256:a103d3ee0d7ff29c5a86cf5dd7f5da95fc0727e01f3ee47ae03c0f15eced6da9
   * - nvcr.io/nvidia/mellanox
     - k8s-rdma-shared-dev-plugin
     - network-operator-v26.4.2
     - sha256:55eed8a0e083e06f9679d5f4d5ef36373b296fb9256762fc46365e04e7d6e893
   * - nvcr.io/nvidia/mellanox
     - ib-kubernetes
     - network-operator-v26.4.2
     - sha256:c713434d344a08ee5f5134b66e9306ad6cf9f6303bd45767db1eaa634366eb86
   * - nvcr.io/nvidia/mellanox
     - ipoib-cni
     - network-operator-v26.4.2
     - sha256:839d3cd9bffbf723b477e236b22aa6e81450e5a9e0a2d66425dae26c41a2d342
   * - nvcr.io/nvidia/mellanox
     - nvidia-k8s-ipam
     - network-operator-v26.4.2
     - sha256:33e48198010d177396e7825ff3c1855fac2946426f4fe13e1603b76b7d0e3085
   * - nvcr.io/nvidia/mellanox
     - nic-feature-discovery
     - network-operator-v26.4.2
     - sha256:5eb14532855b5969534820ce24b6ed6788dbe5f6acba771c12da45b4b70fde18
   * - nvcr.io/nvidia/doca
     - doca_telemetry
     - 1.25.5-doca3.4.0-host
     - sha256:e728430bdde27bc0f2e57cedb83814f21d23113385328034af9727e900724d09
   * - nvcr.io/nvidia/mellanox
     - sriov-network-operator
     - network-operator-v26.4.2
     - sha256:6c06d44b3db6b1b529b0d929b5d17309ecd03b7910d91c54bc4de5729e4d71c7
   * - nvcr.io/nvidia/mellanox
     - sriov-network-operator-webhook
     - network-operator-v26.4.2
     - sha256:c55997e6b700e205010e703f72476c9589a61eb45dd71a2305c298013b48452a
   * - nvcr.io/nvidia/mellanox
     - sriov-network-operator-config-daemon
     - network-operator-v26.4.2
     - sha256:623d36acc55800676e8c0704ca4b5c7bc2a4bcacd17e78199ffbd21d2e182faa
   * - nvcr.io/nvidia/mellanox
     - sriov-network-device-plugin
     - network-operator-v26.4.2
     - sha256:bbe5d36383ab42a25115364d9c05f0062d0768c6ed11b4923d2e8a71893ce4a7
   * - nvcr.io/nvidia/mellanox
     - sriov-cni
     - network-operator-v26.4.2
     - sha256:337d81b6cd49a238d986964d0b1b3f4ee1462ed9548f3c951d74c63d3848d043
   * - nvcr.io/nvidia/mellanox
     - ib-sriov-cni
     - network-operator-v26.4.2
     - sha256:3863e6baada9e953299859ef365da8d00a4591510895fe1932cb77d4fbe7e13b
   * - nvcr.io/nvidia/mellanox
     - dra-driver-sriov
     - network-operator-v26.4.2
     - sha256:fabb6835e638a521716fd3c719bf91fd9667e396ab410c80a9375c9c9deeb990
   * - nvcr.io/nvidia/mellanox
     - plugins
     - network-operator-v26.4.2
     - sha256:d48a253e4feb2880017acc533e87735c74361bd77be66dabaa35a38968dc8e7e
   * - nvcr.io/nvidia/mellanox
     - multus-cni
     - network-operator-v26.4.2
     - sha256:dc0b176590dc7929ca2d3296fc7f95558f25d3651298239813cfbafaab638cba
   * - nvcr.io/nvidia/mellanox
     - ovs-cni-plugin
     - network-operator-v26.4.2
     - sha256:038396718621a4fc698b964055b9860df9b4c5b4e7d41b15084fb04fd8af5b98
   * - nvcr.io/nvidia/mellanox
     - rdma-cni
     - network-operator-v26.4.2
     - sha256:d0edafbce5b1e91259272a2b1e035bc523940c81e042dbd13b4cf2112e59a9fe
   * - nvcr.io/nvidia/mellanox
     - nic-configuration-operator
     - network-operator-v26.4.2
     - sha256:81bc6a2fbe32163f782ce0b148c63701437886ce32141403c28528214441d2e8
   * - nvcr.io/nvidia/mellanox
     - nic-configuration-operator-daemon
     - network-operator-v26.4.2
     - sha256:4861b95f646dfa95a671595fb24b6b899413b7fb6e6b9c0af3c2cb6a47397dfd
   * - nvcr.io/nvidia/mellanox
     - maintenance-operator
     - network-operator-v26.4.2
     - sha256:8addf8e3b3639007aa06d0525aed90820a680eb6220369a1000399b66ca23cba
   * - nvcr.io/nvidia/mellanox
     - spectrum-x-operator
     - network-operator-v26.4.2
     - sha256:fed1d5cb750961e3a218fac88896dd7a91751c0cb2cd6a7c7fbb41b2ec3dac7b

=================================
DOCA-OFED Driver Container Images
=================================


.. list-table::
   :header-rows: 1

   * - Repository
     - Image Name
     - Version
   * - nvcr.io/nvidia/mellanox
     - doca-driver
     - doca3.4.1-26.04-1.1.0.0-1


The followings tags are available for the above DOCA-OFED Driver container version:

------
Ubuntu
------

.. list-table::
   :header-rows: 1

   * - Tags
     - Digest
   * -
       | doca3.4.1-26.04-1.1.0.0-1-ubuntu22.04-amd64
     - sha256:015ae0c39d5fe8ced57f66e369f0d1c0ba77e6f83817489b3d15a2697f5a9ebe
   * -
       | doca3.4.1-26.04-1.1.0.0-1-ubuntu22.04-arm64
     - sha256:f0a16e01d47cd928692092b500ce8b2e5401a73884bca8b4a8b841b7e5acd04c
   * -
       | doca3.4.1-26.04-1.1.0.0-1-ubuntu24.04-amd64
     - sha256:edce1f95a5778cd6a36c13ebb4b87fc43b61ede5d4dc0489e56cfa9ae37fa0c3
   * -
       | doca3.4.1-26.04-1.1.0.0-1-ubuntu24.04-arm64
     - sha256:c802335d23793c12347fae05adcadc4de5bff556d7c1d9f3eb1fa2fce1ad1061

-----
RHCOS
-----

.. list-table::
   :header-rows: 1

   * - Tags
     - Digest
   * -
       | doca3.4.1-26.04-1.1.0.0-1-rhcos4.17-amd64
       | doca3.4.1-26.04-1.1.0.0-1-rhcos4.18-amd64
     - sha256:8c21373355eebfb0127fb6c19efb5a59ce878e636afddeaf186f238b68b394ea
   * -
       | doca3.4.1-26.04-1.1.0.0-1-rhcos4.17-arm64
       | doca3.4.1-26.04-1.1.0.0-1-rhcos4.18-arm64
     - sha256:087d6ca78ff0ff1ca0446e80c093185cdf06976df757db74ff9f3453c8e3a7fd

----
RHEL
----

.. list-table::
   :header-rows: 1

   * - Tags
     - Digest
   * -
       | doca3.4.1-26.04-1.1.0.0-1-rhel10.0-amd64
     - sha256:b15772d84e982ba4e83e772405d9ea71c80dc92bee7064fdc5725e88ff046fef
   * -
       | doca3.4.1-26.04-1.1.0.0-1-rhel10.0-arm64
     - sha256:4bbb1726299e9df97fa43c2a067670f30ca9e13f301b78d426b1910b51b9a825
   * -
       | doca3.4.1-26.04-1.1.0.0-1-rhel10.2-amd64
     - sha256:6bd61a20b45e22ceacac6da16fb04512c494ecf37878505d8cbd67a6ea178dae
   * -
       | doca3.4.1-26.04-1.1.0.0-1-rhel10.2-arm64
     - sha256:092424661028fd9c1d8fcdc5fab79136952211a66d7f096c574f97973216e034
   * -
       | doca3.4.1-26.04-1.1.0.0-1-rhel8.10-amd64
     - sha256:df9d3e99ca8ef8cb9188ae9c858d5eb32a480733f6b70d0fba1cb813cbc10f25
   * -
       | doca3.4.1-26.04-1.1.0.0-1-rhel8.10-arm64
     - sha256:32e2855ade034b7be6b04de7033c1c6764e5e6afb665a7e6ffa786b90c1f53d0
   * -
       | doca3.4.1-26.04-1.1.0.0-1-rhel9.4-amd64
       | doca3.4.1-26.04-1.1.0.0-1-rhel9.6-amd64
     - sha256:73e37500c6224b9807b3f7814b72d81ec2b5708cdb9e6264007910c8f409c0bd
   * -
       | doca3.4.1-26.04-1.1.0.0-1-rhel9.4-arm64
       | doca3.4.1-26.04-1.1.0.0-1-rhel9.6-arm64
     - sha256:559ff08d3f0fbf72bb300f87e7782aacd1e90ab8b1d80c78235f6478d8d8e77a
   * -
       | doca3.4.1-26.04-1.1.0.0-1-rhel9.8-amd64
     - sha256:08946c3bc681506f5b08557bed9b19683d225569aa835dd6f2dace7461e30e61
   * -
       | doca3.4.1-26.04-1.1.0.0-1-rhel9.8-arm64
     - sha256:0c5d7f07d8aa8331745739be21563e3faa67bd914bc055c63cc5aeb8577b4aaa

----
SLES
----

.. list-table::
   :header-rows: 1

   * - Tags
     - Digest
   * -
       | doca3.4.1-26.04-1.1.0.0-1-sles15.7-amd64
     - sha256:721656effacc772748693fd7087e5d313a1707d35c9b9ca14782ff748cff9d66
   * -
       | doca3.4.1-26.04-1.1.0.0-1-sles15.7-arm64
     - sha256:048468221ba0664e1e8fba9daf0d9be0dca00952a80cc3dd3dbc022b11112d58


=====================================================
STIG FIPS Compliant DOCA-OFED Driver Container Images
=====================================================

.. list-table::
   :header-rows: 1

   * - Repository
     - Image Name
     - Version
   * - nvcr.io/nvidia/mellanox
     - doca-driver-stig-fips
     - doca3.4.1-26.04-1.1.0.0-3

The followings tags are available for the above STIG FIPS Compliant DOCA-OFED Driver container version:

------
Ubuntu
------

.. list-table::
   :header-rows: 1

   * - Tags
     - Digest
   * -
       | doca3.4.1-26.04-1.1.0.0-3-ubuntu24.04-amd64
     - sha256:875cc2b13090f3eb0ce03b3b5d66c9bc645960cb18733f9711d71527dff012e7

----
RHEL
----

.. list-table::
   :header-rows: 1

   * - Tags
     - Digest
   * -
       | doca3.4.1-26.04-1.1.0.0-3-rhel9.6-amd64
     - sha256:e714542a8e573730134e5546251e696a4798eff8569c55b1c37bd5708705bebe