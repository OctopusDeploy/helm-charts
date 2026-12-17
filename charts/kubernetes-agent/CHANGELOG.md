# kubernetes-agent

## [4.2.2](https://github.com/OctopusDeploy/helm-charts/compare/kubernetes-agent/4.2.1...kubernetes-agent/4.2.2) (2026-12-17)


### Bug Fixes

* update Kubernetes Monitor to 0.51.0 ([#829](https://github.com/OctopusDeploy/helm-charts/issues/829)) ([327773c](https://github.com/OctopusDeploy/helm-charts/commit/327773c26459676a73d4a68621ff2cd2db9c30d2))

## [4.2.1](https://github.com/OctopusDeploy/helm-charts/compare/kubernetes-agent/4.2.0...kubernetes-agent/4.2.1) (2026-12-15)


### Bug Fixes

* update Kubernetes Monitor to 0.50.0 ([#825](https://github.com/OctopusDeploy/helm-charts/issues/825)) ([23a5573](https://github.com/OctopusDeploy/helm-charts/commit/23a5573d83a2fcfa2e157b289af398438d0e509d))

## [4.2.0](https://github.com/OctopusDeploy/helm-charts/compare/kubernetes-agent/4.1.0...kubernetes-agent/4.2.0) (2026-12-10)


### Features

* Constrain default Worker script pod permissions ([#823](https://github.com/OctopusDeploy/helm-charts/issues/823)) ([c2355a3](https://github.com/OctopusDeploy/helm-charts/commit/c2355a3a98c4608a4517e81f3bb8ebad20e6b984))

Changes the default Worker script pod permissions to only allow `get namespaces` on the containing/release namespace. The previous permissions were overly broad and allowed for undesirable interactions.

If you require custom permissions, the `scriptPods.workerRoleRules` value overrides these new default permissions.

## [4.1.0](https://github.com/OctopusDeploy/helm-charts/compare/kubernetes-agent/4.0.1...kubernetes-agent/4.1.0) (2026-12-09)


### Features

* Update kubernetes-agent-tentacle to 16.0.5096 ([#818](https://github.com/OctopusDeploy/helm-charts/issues/818)) ([7976563](https://github.com/OctopusDeploy/helm-charts/commit/79765633a27feef154fdfc9696a40178488cf0a4))

## [4.0.1](https://github.com/OctopusDeploy/helm-charts/compare/kubernetes-agent/4.0.0...kubernetes-agent/4.0.1) (2026-12-08)


### Bug Fixes

* Fix NFS validation when no persistence node is found ([#816](https://github.com/OctopusDeploy/helm-charts/issues/816)) ([749def0](https://github.com/OctopusDeploy/helm-charts/commit/749def02d3052b218ff8cba26e6c63eeae7453bb))

## [4.0.0](https://github.com/OctopusDeploy/helm-charts/compare/kubernetes-agent/3.15.9...kubernetes-agent/4.0.0) (2026-12-02)


### ⚠ BREAKING CHANGES

* Remove NFS Server as possible storage option ([#811](https://github.com/OctopusDeploy/helm-charts/issues/811))
* Changed default Worker role permissions to limit what actions can be performed in the host cluster ([#823](https://github.com/OctopusDeploy/helm-charts/issues/823)) ([c2355a3](https://github.com/OctopusDeploy/helm-charts/commit/c2355a3a98c4608a4517e81f3bb8ebad20e6b984))


### Features

* Remove NFS Server as possible storage option ([#811](https://github.com/OctopusDeploy/helm-charts/issues/811)) ([6dd5643](https://github.com/OctopusDeploy/helm-charts/commit/6dd5643c1b21eafdde518ead8d311a911739ef0d))

## [4.0.0-rc.2](https://github.com/OctopusDeploy/helm-charts/compare/kubernetes-agent/4.0.0-rc.1...kubernetes-agent/4.0.0-rc.2) (2026-12-02)


### Bug Fixes

* Add v4 values migration and update migration documentation ([#807](https://github.com/OctopusDeploy/helm-charts/issues/807)) ([af496bb](https://github.com/OctopusDeploy/helm-charts/commit/af496bb56ddc1e8ff1f19b1868a38ca94b68b1c3))

## [4.0.0-rc.1](https://github.com/OctopusDeploy/helm-charts/compare/kubernetes-agent/4.0.0-rc.0...kubernetes-agent/4.0.0-rc.1) (2026-11-27)


### Bug Fixes

* update Kubernetes Monitor to 0.48.0 ([#803](https://github.com/OctopusDeploy/helm-charts/issues/803)) ([941e12a](https://github.com/OctopusDeploy/helm-charts/commit/941e12a7da05a254f5f87fddd59cc16286c9e9e1))

## [4.0.0-rc.0](https://github.com/OctopusDeploy/helm-charts/compare/kubernetes-agent/3.15.8...kubernetes-agent/4.0.0-rc.0) (2026-11-25)


### �  BREAKING CHANGES

* Remove NFS Server as possible storage option ([#790](https://github.com/OctopusDeploy/helm-charts/issues/790))

### Features

* Remove NFS Server as possible storage option ([#790](https://github.com/OctopusDeploy/helm-charts/issues/790)) ([e659dbc](https://github.com/OctopusDeploy/helm-charts/commit/e659dbccdce1df14c1c75c77b72b9942f4812077))

## [3.16.0](https://github.com/OctopusDeploy/helm-charts/compare/kubernetes-agent/3.15.9...kubernetes-agent/3.16.0) (2026-12-09)


### Features

* Update kubernetes-agent-tentacle to 16.0.5096 ([#818](https://github.com/OctopusDeploy/helm-charts/issues/818)) ([7976563](https://github.com/OctopusDeploy/helm-charts/commit/79765633a27feef154fdfc9696a40178488cf0a4))

## [3.15.9](https://github.com/OctopusDeploy/helm-charts/compare/kubernetes-agent/3.15.8...kubernetes-agent/3.15.9) (2026-11-26)


### Bug Fixes

* update Kubernetes Monitor to 0.48.0 ([#803](https://github.com/OctopusDeploy/helm-charts/issues/803)) ([941e12a](https://github.com/OctopusDeploy/helm-charts/commit/941e12a7da05a254f5f87fddd59cc16286c9e9e1))

## 3.15.8

### Patch Changes

- 35983fe: Forward merge from [2.52.1](#2521)

## 3.15.7

### Patch Changes

- 765d294: Update nfs-server to 1.1.4 to remove the compromised emSign ECC Root CA G3 certificate

## 3.15.6

### Patch Changes

- 950c298: Add env var to tentacle deployment indicating what the storage class name is. This is used by Octopus Server.

## 3.15.5

### Patch Changes

- a9c2e96: Update nfs-server to 1.1.3 without compromised CA certificates

## 3.15.4

### Patch Changes

- 2cb5732: Update the Kubernetes monitor chart to [v0.45.0](https://github.com/OctopusDeploy/kubernetes-monitor/releases/tag/kubernetes-monitor-chart-v0.45.0), which contains Kubernetes Monitor [v0.32.1](https://github.com/OctopusDeploy/kubernetes-monitor/releases/tag/v0.32.1).
- 018139d: Update components to versions without compromised CA certificates

## 3.15.3

### Patch Changes

- d59c542: Update nfs-server image tag to 1.1.2
- b92fd06: Update the Kubernetes monitor chart to [v0.44.0](https://github.com/OctopusDeploy/kubernetes-monitor/releases/tag/kubernetes-monitor-chart-v0.44.0), which contains Kubernetes Monitor [v0.32.0](https://github.com/OctopusDeploy/kubernetes-monitor/releases/tag/v0.32.0).

## 3.15.2

### Patch Changes

- b33399a: Default the Kubernetes monitor to schedule on Linux nodes

## 3.15.1

### Patch Changes

- 5da68cd: Use correct service account names in monitor helpers

## 3.15.0

### Minor Changes

- 70d3d75: Forward merge from [2.52.0](#2520)

## 3.14.0

### Minor Changes

- 9b1f616: Add an opt-in `readinessProbe` for polling Tentacles, disabled by default. Polling Tentacles expose no port to check directly, so readiness is determined by an exec check (`ps aux | grep Tentacle`) confirming the Tentacle process is running. Set `agent.readinessProbe.enabled: true` to turn it on; all knobs are exposed under `agent.readinessProbe.*`.

## 3.13.5

### Patch Changes

- 5f3e769: Forward merge from [2.51.4](#2514)

## 3.13.4

### Patch Changes

- 4d0fb35: Bump k8s monitor to v0.39.0

## 3.13.3

### Patch Changes

- 58a1a0a: Update monitor chart to v0.38.0

## 3.13.2

### Patch Changes

- db170e1: Forward merge changes from [2.51.2](#2.51.2)

## 3.13.1

### Patch Changes

- 10c86c1: Forward merge from [2.51.1](#2511)

## 3.13.0

### Minor Changes

- 9e50171: Forward merge from [2.51.0](#2510)

## 3.12.0

### Minor Changes

- b80e5fc: Forward merge from [2.50.0](#2500)

## 3.11.0

### Minor Changes

- 384d6d1: Forward merge from [2.49.0](#2490)

## 3.10.0

### Minor Changes

- Forward merge from [2.48.0](#2480)

## 3.9.0

### Minor Changes

- Forward merge from [2.47.0](#2470)

## 3.8.2

### Patch Changes

- Forward merge from [2.46.2](#2462)

## 3.8.1

### Patch Changes

- Forward merge changes from [2.46.1](#2461)

## 3.8.0

### Minor Changes

- 760faa4: Forward merge changes from [2.46.0](#2460)

## 3.7.0

### Minor Changes

- 717f43a: Forward merge changes from [2.45.0](#2450)

## 3.6.0

### Minor Changes

- Forward merge changes from [2.44.0](#2440)

## 3.5.0

### Minor Changes

- 11a264f: Add support for new Calamari image volume feature. By setting `scriptPods.calamariImageVolume.enabled` to `true`, the Calamari tooling is loaded into the script pod using the Kubernetes Image Volume as a read-only volume mount.

> [!IMPORTANT]
> This feature requires Kubernetes `1.35` or later as it requires the `ImageVolume` feature gate. If enabled on an older cluster, a warning will be written into the task log and the existing Octopus Server-distributed mechanism will be used.
>
> This feature also requires Octopus Server `2026.3.892` or later.

There are two other configuration options for controlling the image being loaded:

- `scriptPods.calamariImageVolume.image.repository` - Sets the repository where the Calamari image is loaded from. See the [documentation](https://oc.to/k8s-agent-calamari-image-volume) for more information about changing this.
- `scriptPods.calamariImageVolume.image.pullPolicy` - Defines the pull policy for the Calamari image

- 6876713: Upgrade kubernetes-agent-monitor to 0.29.0

  Fix CVE-2026-33186 - gRPC-Go has an authorization bypass via missing leading slash in :path

## 3.4.0

### Minor Changes

- 360f9dd: Forward merge changes from [2.42.0](#2420)

## 3.3.0

### Minor Changes

- 86db426: Forward merge changes from [2.41.0](#2410)

## 3.2.0

### Minor Changes

- 523c148: Adding the ability to set nodeSelector for kubernetes-agent

## 3.1.0

### Minor Changes

- 7cb6b9c: Forward merge changes from [2.39.0](#2390)

## 3.0.2

### Patch Changes

- ec19f53: Forward merge changes from [2.38.3](#2383)

## 3.0.1

### Patch Changes

- 668909b: chore: update Kubernetes Monitor subchart to 0.27.0

## 3.0.0

### ⚠️ Breaking Changes

Version 3 has breaking changes and upgrading from Version 2 requires manual migration of some `values.yaml` values. See the [migration notes](./migrations.md) for more information.

### Major Changes

- 2cd1b49: Kubernetes Agent v3: Changes the default storage from NFS to default single node `ReadWriteOnce`. This is being done as we have had increasing reports of the NFS server's stability, performance, and security concerns.

  The primary changes to the default values file are:

  - A new field: `persistence.nfs.enabled`, which is set to `false`
  - Changed values: `persistence.accessModes` which is now set to `["ReadWriteOnce"]`

  Existing v2 agents that use NFS and upgrade via Octopus Server (with the values file migration) will not change to this new storage, however new installations will do this.
  The result of this change is that script pods are now scheduled, by default, on the same node as the tentacle pod. This reduces/removes some of the scalability that NFS provided, but comes with increased performance, reduced footprint and reduced security footprint.

  To enable scaling of the script pods across nodes, a `persistence.storageClassName` should be set to the name of a storage class that provides `ReadWriteMany` access modes, and the `persistence.accessModes` should be set to `["ReadWriteMany"]`.

## 3.0.0-v3.1

### Patch Changes

- 7be3c17: Fix pre-release versioning

## 3.0.0-v3.0

### Major Changes

- 96896c2: Changes the default storage from NFS to default single node `ReadWriteOnce`. This is being done as we have had increasing reports of the NFS server's stability, performance, and security concerns.

  The primary changes to the default values file are:

  - A new field: `persistence.nfs.enabled`, which is set to `false`
  - Changed values: `persistence.accessModes` which is now set to `["ReadWriteOnce"]`

  Existing v2 agents that use NFS and upgrade via Octopus Server (with the values file migration) will not change to this new storage, however new installations will do this.
  The result of this change is that script pods are now scheduled, by default, on the same node as the tentacle pod. This reduces/removes some of the scalability that NFS provided, but comes with increased performance, reduced footprint and reduced security footprint.

  To enable scaling of the script pods across nodes, a `persistence.storageClassName` should be set to the name of a storage class that provides `ReadWriteMany` access modes, and the `persistence.accessModes` should be set to `["ReadWriteMany"]`

## 2.52.1

### Patch Changes

- 81d48ad: Update monitor chart to v0.47.0

## 2.52.0

### Minor Changes

- ec55ccb: Bump Kubernetes Monitor chart to 0.41.0.

  - Allows the monitor to reconnect to a moved Cloud instance with an IP address change

## 2.51.4

### Patch Changes

- 93223a8: Bump Kubernetes Monitor chart to 0.40.0.

  - Fixes a bug where child resources deleted while the monitor is offline linger in live status until the next periodic snapshot
  - Adds a new `ReplaceDesiredResourcesCommand` for Octopus Server to send all desired resources together when monitor connects
  - See https://github.com/OctopusDeploy/helm-charts/issues/731 for more details

## 2.51.3

### Patch Changes

- 7a3e246: Update monitor chart to v0.39.0

## 2.51.2

### Patch Changes

- 3e89462: Upgrade kubernetes-agent-tentacle to 9.2.4285

## 2.51.1

### Patch Changes

- 10c86c1: Update Kubernetes monitor to 0.37.0

## 2.51.0

### Minor Changes

- 8c573b0: Update Kubernetes monitor to 0.36. This changes the gRPC connection to use compression by default.

  Note: If you are using a custom proxy between the monitor and Octopus Server, you may experience issues. Please contact support@octopus.com

## 2.50.0

### Minor Changes

- 2bdd974: Bumped Kubernetes Monitor version to 0.34.0

## 2.49.0

### Minor Changes

- 766cd0f: Bumped Kubernetes Monitor version to 0.33.0

## 2.48.0

### Minor Changes

- f21f00a: Bumped Kubernetes Monitor version to 0.32.0

## 2.47.0

### Minor Changes

- 2d8905c: Update default worker script pod image to `ubuntu.24.04`

## 2.46.2

### Patch Changes

- 37dbd82: Upgrade kubernetes-agent-tentacle to 9.2.4221.

## 2.46.1

### Patch Changes

- f78fce8: Upgrade kubernetes-agent-tentacle to 9.2.4185

## 2.46.0

### Minor Changes

- 1ba1e3b: k8s-monitor (0.31.0) with custom permissions support

## 2.45.0

### Minor Changes

- 28287cf: Upgrade kubernetes-agent-tentacle to 9.2.4125

  - Update golang Docker tag to v1.26
  - CVE-2026-26171 (.NET XML: security bypass + DoS)
  - CVE-2026-33116 (.NET XML: DoS via infinite recursion in

## 2.44.0

### Minor Changes

- e245d70: Upgrade kubernetes-agent-monitor to 0.30.0

  ### Features

  - argo-rollout health status

  ### Bug Fixes

  - CVE-2026-29181 - Allocation of Resources Without Limits or Throttling
  - CVE-2026-39882 - Memory Allocation with Excessive Size Value
  - CVE-2026-33814 - Loop with Unreachable Exit Condition ('Infinite Loop')
  - CVE-2026-39821 - Improper Validation of Unsafe Equivalence in Input

## 2.43.0

### Minor Changes

- 82273d1: Upgrade kubernetes-agent-monitor to 0.29.0

  Fix CVE-2026-33186 - gRPC-Go has an authorization bypass via missing leading slash in :path

## 2.42.0

### Minor Changes

- 57be2f5: Add a `livenessProbe` for polling Kubernetes Agents using the new `tentacle livez` exec command. Detects "pod Running but Tentacle process stuck" — deadlock, GC stall, frozen polling thread — by reading the freshness of a heartbeat file written by the agent. All four knobs are exposed under `agent.livenessProbe.*`.

## 2.41.0

### Minor Changes

- 14838d8: Upgrade kubernetes-agent dependency 'monitor-chart' to 0.28.0

  Includes:

  - Docker image with non-root user by default
  - Strict security context by default

## 2.40.0

### Minor Changes

- 33f8b05: Adding the ability to set nodeSelector for kubernetes-agent

## 2.39.0

### Minor Changes

- fa547c9: Merge imagePullSecrets from script pod template

  Includes:

  - [Merge script pod template ImagePullSecrets](https://github.com/OctopusDeploy/OctopusTentacle/pull/1217)

## 2.38.3

### Patch Changes

- 1af01cc: Upgrade kubernetes-agent-tentacle to 9.1.3852

  Includes:

  - [Tone down the logging when failing to retrieve scriptpodtemplates](https://github.com/OctopusDeploy/OctopusTentacle/pull/1216)

## 2.38.2

### Patch Changes

- 668909b: chore: update Kubernetes Monitor subchart to 0.27.0

## 2.38.1

### Patch Changes

- 8b914bd: Fixed an issue where script pods were being assigned a node affinity of x64, not amd64

## 2.38.0

### Minor Changes

- 39791ce: Updates the `kubernetes-agent-tentacle` image to `9.1.3831`

  Includes 4 relevant changes:

  - Reduce Tentacle memory consumption
  - Update to support 1.35 SDK
  - Enable multi-architecture support between Tentacle & script pods
  - Support 1.36 `kubernetes-agent-tools-base` image

## 2.37.0

### Minor Changes

- b6477d8: Replace RBAC wildcards with explicit rules and add override mechanism for all role types

## 2.36.0

### Minor Changes

- d07fbf4: Add stuck pending script pod monitoring background process. If a script pod has been in the pending state for more than the defined number of minutes (default: 60 minutes), the script pod is terminated.

### Patch Changes

- 8fa4ed7: chore: update Kubernetes Monitor subchart to 0.25.0
- f897c59: Upgrade kubernetes-agent-tentacle to 9.1.3703. This adds extra retry logic when performing filesystem operations.

## 2.35.0

### Minor Changes

- 359e463: Update Tentancle to 8.3.3577

## 2.34.0

### Minor Changes

- c552b96: Add custom settings for specs and envs of deployed resources

## 2.33.0

### Minor Changes

- 9460148: Fix PVM Agent Enablement Version

## 2.32.0

### Minor Changes

- ab7765d: Add explicit cluster role enabled value
- de26b67: Add globals for targetNamespaces

### Patch Changes

- 9111403: Update kubernetes monitor chart to v0.22.0

## 2.31.0

### Minor Changes

- a4f8661: Update kubernetes monitor chart to v0.21.0
  - Improve startup logs

## 2.30.0

### Minor Changes

- 610c30e: Add support for blocking upgrades of Kubernetes Agent versions in Machine Policy

## 2.29.0

### Minor Changes

- 52287e3: Update kubernetes monitor chart to v0.20.0

## 2.28.1

### Patch Changes

- 9d80f54: Update versioning

## 2.28.0

### Minor Changes

- 2532879: Add support for non-crd usage of pod template

### Patch Changes

- 2f75973: Fix issues with pod disruption budget

## 2.27.0

### Minor Changes

- fac96a4: Update Kubernetes monitor to 0.19.1 and allow reading Octopus server certificates from an existing secret
  - Adds explicit namespaces to Kubernetes monitor resources
  - Allows using custom CA certificates to register Kubernetes monitors with Octopus Server

## 2.26.0

### Minor Changes

- 0cbc2b1: Update kubernetes-agent-tentacle to `8.3.3244` to support Kubernetes 1.33 and resolve a vulnerability in a dependent package

## 2.25.1

### Patch Changes

- 8fafee1: Fix an issue where the new `scriptpodtemplates` CRD was not in the special `crds` directory, causing issues when installing/upgradig in a cluster where the CRD already existed.

## 2.25.0

### Minor Changes

- 5e55239: Add new `scriptPods.podTemplate` values node as a new method to modify the dynamically created script pods

## 2.24.1

### Patch Changes

- 34d0ea8: Fix missing mounts in registration pod if running under a ReadOnly root filesystem

## 2.24.0

### Minor Changes

- e1d744f: Add ability to override PV retain policy

### Patch Changes

- e1d744f: Bump Tentacle to 8.3.3164

## 2.23.0

### Minor Changes

- 443d7bc: Adds EmptyDir mounts to the tentacle deployment when running with a read-only root filesystem

## 2.22.0

### Minor Changes

- 0bd6125: Update nfs-server image to 1.10 to address vulnerabilities

### Patch Changes

- ac10673: Fix tentacle version mismatch

## 2.21.0

### Minor Changes

- 2bf9d52: Add ability to install without any clusterroles or clusterrolebindings

## 2.20.0

### Minor Changes

- facc9b6: Add ability to define additional labels to the script pods

## 2.19.1

### Patch Changes

- f963fe5: Added custom access modes (for testing and dev purposes only)

## 2.19.0

### Minor Changes

- 32645b1: Upgrade kubernetes-monitor-chart to v0.18.0

## 2.18.0

### Minor Changes

- eb17bd6: Updated kubernetes monitor chart to v0.17.0

## 2.17.2

### Patch Changes

- b2de557: Updated the Kubernetes Monitor chart to 0.14.0

## 2.17.1

### Patch Changes

- 92df954: Update Tentacle to 8.3.3034 to fix an issue with fallback container tags and newer versions of Kubernetes.

## 2.17.0

### Minor Changes

- ea7d885: Added backing volume support for the NFS server

## 2.16.2

### Patch Changes

- 818d842: Fixed hook delete policy to correctly remove pre-installation resources on success

## 2.16.1

### Patch Changes

- b4718d1: Upgrade kubernetes-monitor chart to v0.13.0

  Kubernetes monitor changes:

  - fix: Invalidate k8s discovery cache more frequently to detect new CRDs

## 2.16.0

### Minor Changes

- 7458377: Upgrade kubernetes-monitor chart to v0.12.0

## 2.15.0

### Minor Changes

- 2c69b27: Forward merge from release/kubernetes-agent/v1 version 1.24.0. Add ability to bind PVC to specific PV via a volumeName

## 2.14.3

### Patch Changes

- b428a40: Update Kubernetes Monitor subchart to 0.11.0

## 2.14.2

### Patch Changes

- f3c8e17: Update Kubernetes Monitor subchart to 0.10.0

## 2.14.1

### Patch Changes

- ff8f144: Update Kubernetes Monitor subchart to 0.9.0

## 2.14.0

### Minor Changes

- cf05e3c: Forward merge from release/kubernetes-agent/v1 version 1.23.0. Adds support for setting annotations on script pods.

## 2.13.0

### Minor Changes

- 0aef448: Update Kubernetes Monitor subchart to 0.8.0

## 2.12.0

### Minor Changes

- 8cdadde: Forward merge from release/kubernetes-agent/v1 version 1.22.0. Includes:
  - Update Kubernetes SDK to support Kubernetes 1.32
  - Updated Tentacle to version 8.3.2757 which adds support for specifying init script pod resource limits.

## 2.11.3

### Patch Changes

- 441a785: Update Kubernetes Monitor subchart to 0.7.0

## 2.11.2

### Patch Changes

- 92dbe73: K8s Agent: Pass through Kubernetes Monitor enabled value for health checks

## 2.11.1

### Patch Changes

- b46689d: Update Kubenetes Monitor subchart to 0.5.0

## 2.11.0

### Minor Changes

- 163f262: Updated tentacle to fix issue with registering agent behind a proxy

## 2.10.1

### Patch Changes

- a47bb4e: Update Kubernetes Monitor subchart to 0.4.1

## 2.10.0

### Minor Changes

- c4b0588: Add kubernetes monitor as a sub-chart

## 2.9.1

### Patch Changes

- b43aef0: Forward merge from release/kubernetes-agent/v1 version `1.20.1`. Includes the increase to the maximum buffer size for the output scanner in the bootstrap runner.

## 2.9.0

### Minor Changes

- 42f1092: Forward merge from release/kubernetes-agent/v1 version `1.20.0`. Includes all changes in `1.20.0`.
  The agent now supports Kubernetes server versions 1.28–1.31.

## 2.8.2

### Patch Changes

- afb6307: Forward merge from release/kubernetes-agent/v1 version `1.19.2`. Includes all changes in `1.19.2`
- 3f5398d: Don't include an empty WorkerPools env var if not a worker

## 2.8.1

### Patch Changes

- d740589: Forward merge from release/kubernetes-agent/v1 version `1.19.1`. Includes all changes in `1.19.1`

## 2.8.0

### Minor Changes

- 3e1c038: Forward merge from release/kubernetes-agent/v1 version `1.19.0`. Includes all changes in `1.19.0`. This resolves [CVE-2024-12226](https://advisories.octopus.com/post/2024/sa2024-10/).

## 2.7.1

### Patch Changes

- 0778065: Update the AppVersion in Chart.yaml to match values file.

## 2.7.0

### Minor Changes

- a3c9dec: Add `agent.upgrade.dockerAuth` to support authenticating the docker calls when performing an automatic upgrade via Octopus Server.

## 2.6.0

### Minor Changes

- fcae25e: Add support for custom HTTP/S proxies in script pods

### Patch Changes

- 158ce99: Forward merge from release/kubernetes-agent/v1 version 1.18.1. Includes all changes in 1.18.1

## 2.5.0

### Minor Changes

- 05adf88: Forward merge from release/kubernetes-agent/v1 version `1.18.0`. Includes all changes in `1.18.0`

## 2.4.0

### Minor Changes

- c716463: Added migration to facilitate automatic upgrades from Kubernetes agent v1 to v2

## 2.3.0

### Minor Changes

- afc20ca: Forward merge from release/kubernetes-agent/v1 version `1.17.0`. Includes all changes in `1.17.0`

## 2.2.1

### Patch Changes

- 175382f: Forward merge from release/kubernetes-agent/v1 version `1.16.1`. Includes all changes in `1.16.1`

## 2.2.0

### Minor Changes

- 250a69d: Forward merge from release/kubernetes-agent/v1 version `1.16.0`. Includes all changes in `1.16.0`

## 2.1.0

### Minor Changes

- f335f7e: Forward merge from release/kubernetes-agent/v1 version `1.15.0`. Includes all changes in `1.15.0`

## 2.0.2

### Patch Changes

- c6d5a7c: Limit worker influence to local namespace

## 2.0.1

### Patch Changes

- 12fd2af: Forward merge from release/kubernetes-agent/v1. Includes changes added in `1.14.2`.

## 2.0.0

### ⚠️ Breaking Changes

Version 2 has breaking changes and upgrading from Version 1 requires manual migration of some `values.yaml` values. See the [migration notes](./migrations.md) for more information.

### Major Changes

- 0e07367: Version 2.0.0 of the Octopus Kubernetes Agent that can be installed as either a deployment target or a worker

## 2.0.0-alpha.6

### Patch Changes

- a304f07: Forward merge 1.14.1 to latest

## 2.0.0-alpha.5

### Patch Changes

- 470f8c0: Forward merge 1.14.0 to latest
- 811e5cb: Forward merge from 1.12.0 to latest

## 2.0.0-alpha.4

### Minor Changes

- e333640: Allow the container used by script pods to be modified for both worker and deployment target

### Patch Changes

- 63badca: Forward merge changes from 1.11.0 to latest

## 2.0.0-alpha.3

### Patch Changes

- 7c683de: Forward merge changes from 1.10.1 - 1.10.3 to latest

## 2.0.0-alpha.2

### Minor Changes

- 76ed7d8: Added role for worker pods

## 2.0.0-alpha.1

### Major Changes

- 0e07367: New values schema to allow installation of the agent as either an Octopus Deployment Target or Worker

### Patch Changes

- 84f7f36: Merge changes from 1.7.1 - 1.10.0 to latest

## 2.0.0-alpha.0

### Major Changes

- 05fa04c: Creating Kubernetes Agent v2 alpha prerelease

## 1.24.0

### Minor Changes

- 9dd2042: Add ability to bind PVC to specific PV via a volumeName

## 1.23.0

### Minor Changes

- 9825818: Add support for setting annotations on script pods

## 1.22.0

### Minor Changes

- d6875bd: Update Kubernetes SDK to support Kubernetes 1.32

### Patch Changes

- d6875bd: Updated Tentacle to version 8.3.2757 which adds support for specifying init script pod resource limits.

## 1.21.0

### Minor Changes

- f183f60: Updated tentacle to fix issue with registering agent behind a proxy

# 1.20.1

### Patch Changes

- 2d38d37: Updated Tentacle to version 8.2.2585, which increases the maximum buffer size for the output scanner in the bootstrap runner. This fix addresses an issue where output lines longer than the previous buffer limit would fail to be written.

## 1.20.0

### Minor Changes

- 38cc3ba: Bump Tentacle version to 8.2.2540 to upgrade the version of the dotnet Kubernetes Client library. The agent now supports Kubernetes server versions 1.28–1.31.

## 1.19.2

### Patch Changes

- 897f59b: Fix scriptPods.image.pullPolicy not working

## 1.19.1

### Patch Changes

- f55beb1: Updated tentacle to resolve errors during calls to 'helm registry login'

## 1.19.0

### Minor Changes

- 248cf57: Script pod logs are now encrypted to avoid leaking sensitive values. This resolves [CVE-2024-12226](https://advisories.octopus.com/post/2024/sa2024-10/).

## 1.18.2

### Patch Changes

- d117535: Add `agent.upgrade.dockerAuth` to support authenticating the docker calls when performing an automatic upgrade via Octopus Server.

## 1.18.1

### Patch Changes

- dc457bf: Fix a quoting issue with agent.pollingProxy.port

## 1.18.0

### Minor Changes

- 5700a03: Bump Tentacle version to 8.2.2264 to include an image pull policy workaround that ensures the agent uses the latest tools image

## 1.17.0

### Minor Changes

- eb21cd0: Updated the Kubernetes Tentacle to version 8.2.2165, featuring an upgrade from .NET 6 to .NET 8

  - This release now uses a Debian 12 base image and features a libssl update from v1 to v3

  Introduced support for an optional tag suffix in the agent image tag configuration within the Helm chart

  - This allows for choosing an alternative base distribution for the Kubernetes Tentacle image based on available options

## 1.16.1

### Patch Changes

- d2f8ec0: Bump kubernetes-agent-nfs-watchdog default tag to 0.2.0

## 1.16.0

### Minor Changes

- ad4867c: Add service account used by Octopus Server to perform automatic upgrades

## 1.15.0

### Minor Changes

- 0392acd: Update kubernetes-agent-tentacle to 8.1.2099. Adds support for writing script pod events to task log and also improves script cancellation performance.

## 1.14.2

### Patch Changes

- c8a7da3: Update kubernetes-agent-tentacle to 8.1.2049. Removes the `KubernetesScriptServiceV1Alpha` service

## 1.14.1

### Patch Changes

- 0759fd8: Update kubernetes-agent-tentacle to 8.1.2007. Fixes an issue executing script pods when running on AWS Bottlerocket nodes

## 1.14.0

### Minor Changes

- ca3bc11: Add support for setting pods securityContext

## 1.13.0

### Minor Changes

- 196860f: Add ability to use existing secrets to provide auth info

## 1.12.0

### Minor Changes

- 083adb9: Backport support for changing script pod image, tag and pullPolicy

## 1.11.0

### Minor Changes

- 957f69f: Add ability to modify agent, nfs and script pod affinity and tolerations

## 1.10.3

### Patch Changes

- 2c2ef66: Update Tentacle to fix an issue with whitespaces not being allowed in target roles

## 1.10.2

### Patch Changes

- d8a1a9f: Fix an issue with imagePullSecrets not being serialized in environment variables correctly

## 1.10.1

### Patch Changes

- d8a61d7: Make v1 agent compatible with the latest changes to Tentacle

## 1.10.0

### Minor Changes

- 7999cbb: Support configuring script pod resource requirements

## 1.9.0

### Minor Changes

- 8536deb: Add support for polling proxy server via new `agent.pollingProxy` values

## 1.8.0

### Minor Changes

- 34ce133: Add support for using imagePullSecrets on script pods

## 1.7.3

### Patch Changes

- 43916a4: Bump the failureThreshold to fix startup probe problems

## 1.7.2

### Patch Changes

- 3a77239: Don't include the Readme.md.gotmpl in the chart

## 1.7.1

### Patch Changes

- 9a97ae5: Update kubernetes-agent-tentacle to 8.1.1858. Includes fix to mkdir failing during container startup

## 1.7.0

### Minor Changes

- f94b12d: Update kubernetes-agent to use a nfs-watchdog v0.1.0 which raises event on nfs timeout
- 2f1c75c: Add support for custom Octopus Server SSL/TLS certificates"

## 1.6.0

### Minor Changes

- b5be5dd: Upgrade kubernetes-agent-tentacle to 8.1.1819 to support more reliable server-driven upgrades

## 1.5.0

### Minor Changes

- 0705c16: Add value to enable/disable scraping of events for agent metrics
- 28417de: Add permission for octopus user to raise kubernetes events

## 1.4.0

### Minor Changes

- 3b236a0: Rename kubernetes-tentacle container image to kubernetes-agent-tentacle.
  - This includes upgrading the Tentacle version to 8.1.1757 which is published with the new container name.
  - The updated Tentacle version also allows Server to verify that the right number of ServerCommsAddresses have been provided to the Agent in scenarios where Octopus Server is running in an High Availability configuration.
- e2546e0: Add Tenant and Tenant Tag support

### Patch Changes

- 54de125: Bump Tentacle version to 8.1.1734 to include a fix for a memory leak when StartScript fails.

## 1.3.0

### Minor Changes

- f311893: Bump Tentacle version to 8.1.1717 to include ability to update ServerCommsAddresses via `helm upgrade` command
- a9bac56: Add startupProbe to Kubernetes tentacle container to ensure helm upgrade command doesn't return successful when the tentacle failed to initialise. This includes a Tentacle version bump to 8.1.1727.

## 1.2.0

### Minor Changes

- e9933f2: Add ConfigMap for agent metrics persistence
- 62d9919: Add HA Server configuration support

## 1.1.1

### Patch Changes

- 1b1d00d: Update Tentacle to 8.1.1682. Adds support for Calamari Package Retention on Kubernetes Agent

## 1.1.0

### Minor Changes

- 673cc6d: Added new optional values to allow configuring a server subscription id and a custom certificate

## 1.0.4

### Patch Changes

- 578d0c7: Update Tentacle to 8.1.1588. Introduces new `KubernetesScriptServiceV1`.

## 1.0.3

### Patch Changes

- 55eeab8: Allow users to specify custom machine policy
- 2b7eebf: Update Tentacle to 8.1.1567. Contains a number of improvements and bug fixes. Fixes a known issue when registering where environment slugs don't match the environment names

## 1.0.2

### Patch Changes

- 35a41d1: Update Tentacle reference to include NullReferenceException fix when finishedAt is null on the container state

## 1.0.1

### Patch Changes

- 45486a4: Tighten affinity rules for NFS and tentacle pods to only run on linux/amd64 and linux/arm64 nodes

## 1.0.0

### Major Changes

- 6350a9a: Version 1.0.0 release of the Octopus Kubernetes Agent helm chart

## 0.10.0

### Minor Changes

- e1c797b: Bump tentacle version for release

## 0.9.1

### Patch Changes

- 6c6e680: Fix test

## 0.9.0

### Minor Changes

- 7ba7548: Update to add required PERSISTENTVOLUMESIZE variable

## 0.8.4

### Patch Changes

- 60ee237: Add the nfs size as a suffix to the nfs pv and pvc name

## 0.8.3

### Patch Changes

- 7af696d: Increased the default NFS volume size to 10Gi from 1Gi
- 6e6eecb: Update Kubernetes Tentacle version to 8.1.1478

## 0.8.2

### Patch Changes

- 7b0196c: Change NFS back to use emptyDir

## 0.8.1

### Patch Changes

- 35481bb: Remove ability to change replica count
- ee2b7b6: Update Tentacle to 8.1.1426

## 0.8.0

### Minor Changes

- cf1cabf: Added an NFS watchdog to remove pods should the NFS mount become stale

## 0.7.2

### Patch Changes

- 8f172c2: Default to 5 polling connections
- 8043244: Support providing test data to ConfigMap

## 0.7.1

### Patch Changes

- c3854b9: Pass pod PVC name, not JSON. Also bump Tentacle to support this.
- 8df264c: Added PDB to script pods to prevent accidental failure of tasks whilst draining nodes
- b1d4c71: Give Tentacle permissions to read Pod logs

## 0.7.0

### Minor Changes

- fbd30ab: Update Tentacle to 8.1.1249 with breaking services change

### Patch Changes

- 3348ca4: Make pods that mount NFS timeout when trying to access an invalid NFS mount rather than making the NFS pod wait for all connections to close before shutting down.
- 7a6fb3b: Change the nfs deployment to be a stateful set because it makes more sense considering only one nfs pod can be run at a time.
- bfa6c53: Use a clusters default storage class for the base nfs directory rather than emptyDir.

## 0.6.3

### Patch Changes

- 584a339: Reduce termination grace period for nfs server deployment
- 4b5ed09: Update nfs server image tag to versioned option
- 18c71ea: Disable lookupcache so Tentacle can discover new files without a long delay
- 1f1134a: Bump Tentacle to 8.1.1079

## 0.6.2

### Patch Changes

- c6dafcd: Add default namespace environment variable to tentacle deployment

## 0.6.1

### Patch Changes

- cf25f61: Fix bug where pod monitoring stops working after a while

## 0.6.0

### Minor Changes

- 5abc402: Change to use NFS CSI driver
- 21c8361: Add support for defining custom storage volume

## 0.5.0

### Minor Changes

- 8e860f9: Update to support change to execute scripts in Pods, not Jobs

## 0.4.5

### Patch Changes

- 4f91e87: Bump tentacle version to test automated updates in server

## 0.4.4

### Patch Changes

- 51f9022: The tentacle now has the information required for automatic updates.

## 0.4.3

### Patch Changes

- 23a869b: Update repo to use pnpm and changesets at the root instead of in the /charts/kubernetes-agent directory

## 0.4.2

### Patch Changes

- fefaa57: Update nfsPort to nfsIpAddress as it's an IP address, not a port
- 38055ca: Add support for defining custom job service account permissions

## 0.4.1

### Patch Changes

- 73c9d72: bump tentacle version to include pod logs in kubernetes tentacle
- 89ecb22: Add Tentacle LogLevel environment variable
- ce18bb5: Delay shutting down the NFS Pod so the Tentacle Pod doesn't hang while umount'ing the fileshare

## 0.4.0

### Minor Changes

- bbf3212: Change to use DockerHub hosted container images

## 0.3.2

### Patch Changes

- 189042a: Add resource requests for NFS & Agent containers

## 0.3.1

### Patch Changes

- 0a30686: Set node OS affinity to Linux nodes

## 0.3.0

### Minor Changes

- 688221c: Update helm chart to use multi-arch tentacle container image
- fd250f1: Update agent to use Octopus managed nfs server container image

### Patch Changes

- 6e08ed3: Bump Tentacle to 8.1.761

## 0.2.2

### Patch Changes

- 131ed17: Update Tentacle to 8.1.671

## 0.2.1

### Patch Changes

- 8914fab: Rename resources to use octopus-agent as default

## 0.2.0

### Minor Changes

- 99ce92b: Rename Kubernetes Tentacle to Kubernetes Agent

## 0.1.6

### Patch Changes

- a9e3e54: Add secret API permissions for tentacle service account
- 014fd14: Adding blank tentacle-secret for storing the tentacle machinekey

## 0.1.5

### Patch Changes

- b642711: Update Tentacle to 8.1.602
- 5851fbd: Add Helm release name and chart version to Tentacle environment variables

## 0.1.4

### Patch Changes

- bb9057a: Add minor changes to support tentacles using configmap for configuration storage

## 0.1.3

### Patch Changes

- fbc9a76: Add support for changeset versioning
- 3704cc2: Allow Tentacle service account to interact with config maps

## 0.1.2

### Patch Changes

- Update Job ClusterRole and ClusterRoleBinding names to be clearer

## 0.1.1

### Patch

- Update appVersion to 8.1.33

## 0.1.0

### Minor

- First pre-release version of the Kubernetes Tentacle Helm Chart
