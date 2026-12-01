# octopus-deploy

## [1.20.0](https://github.com/OctopusDeploy/helm-charts/compare/octopus-deploy/1.19.0...octopus-deploy/1.20.0) (2026-12-01)


### Features

* update Octopus Server to 2027.0 ([00158a7](https://github.com/OctopusDeploy/helm-charts/commit/00158a7e55eac78f91add93e61feb325d88cf301))
* update Octopus Server to 2027.0 ([#808](https://github.com/OctopusDeploy/helm-charts/issues/808)) ([4ba2c0b](https://github.com/OctopusDeploy/helm-charts/commit/4ba2c0b24fa8123763f3909721e6f90b88890d4d))

## 1.19.0

### Minor Changes

- ef3c18b: Add `octopus.customCertificateAuthorities` so Octopus Server can trust certificate authorities whose certificates are stored in a Secret or ConfigMap.

## 1.18.0

### Minor Changes

- 6ee064c: Add opt-in support for configuring cluster shared storage (`octopus.clusterShared`) and multi-node support for polling tentacles (`octopus.multiNodePollingTentacles`), including an optional in-cluster Redis.

## 1.17.0

### Minor Changes

- 6e5ef07: Allow the Octopus Server startup probe failure threshold to be configured with `octopus.startupProbe.failureThreshold`, so long-running database upgrades are not interrupted by a container restart

## 1.16.0

### Minor Changes

- 3820e00: Update Octopus Server to 2026.3

## 1.15.0

### Minor Changes

- 89d2719: Update Octopus Server to 2026.2

## 1.14.1

### Patch Changes

- 2dc7e30: Fix username and password environment variables when using external secrets

## 1.14.0

### Minor Changes

- 6207a77: added openshift 'nonroot-v2' SCC support

## 1.13.0

### Minor Changes

- e035d19: Fix unstable selector labels in mssql and octopus statefulsets

## 1.12.0

### Minor Changes

- 81c605a: Update AppVersion to 2026.1

## 1.11.1

### Patch Changes

- 25b4132: Update grpc port name to stop istio interception

## 1.11.0

### Minor Changes

- ceeda72: Make username and password optional

### Patch Changes

- 80757b2: Add mssql pod constraints (nodeSelector/tolerations/affinity)

## 1.10.1

### Patch Changes

- 149cd89: Add support for RORFS/extra volume mounts

## 1.10.0

### Minor Changes

- Add `extraVolumes` support to mount additional volumes (emptyDir or PersistentVolumeClaim) into the Octopus container, enabling use of `readOnlyRootFilesystem`
- Add `extraPvcs.yaml` template to provision PVCs for `persistentVolumeClaim`-type extra volumes
- Add `values-rorfsexample.yaml` as a reference values file for running Octopus with a read-only root filesystem

### Patch Changes

- Fix template helper name for `persistentVolumeClaim` extra volume claimName in statefulset

## 1.9.0

### Minor Changes

- c552b96: Add custom settings for specs and envs of deployed resources

## 1.8.1

### Patch Changes

- 5d7a73f: Update appVersion to 2025.4

## 1.8.0

### Minor Changes

- 30b282f: Add gRPC configuration

## 1.7.0

### Minor Changes

- e17782e: Fix server-log-volume to use global storage class name

  Previously the server-log PVC omitted storageClassName when no explicit
  octopus.serverLogVolume.storageClassName was provided, ignoring the
  global override.

- d5acf18: Update AppVersion to 2025.3

## 1.6.0

### Minor Changes

- 497e288: Add extraEnv to add environment variables to the container

## 1.5.0

### Minor Changes

- b7b8475: Update AppVersion to 2025.2

## 1.4.0

### Minor Changes

- 8c9085f: Update AppVersion to 2025.1

### Patch Changes

- f59bfbf: Fix ingress indentation

## 1.3.2

### Patch Changes

- 07c4a67: Fixed conditions logic for when createSecrets is false.

## 1.3.1

### Patch Changes

- 5a936e3: Fix indentation when using multiple annotations or labels

## 1.3.0

### Minor Changes

- 1a009d8: Updated installed Octopus Server version to 2024.4
- 5b2edaf: Add security context and server configuration directory values

## 1.2.0

### Minor Changes

- 8a5779f: Added audit log PVC

## 1.1.0

### Minor Changes

- 5f87e5b: Add topology spread constraints

## 1.0.1

### Patch Changes

- 0c6d4c9: Fix notes not rendering when specifying master key

## 1.0.0

### Major Changes

- 35f079b: Release v1 of Octopus Deploy helm chart

## 0.1.0

### Minor Changes

- 72dcbb8: Add polling tentacle ingress support
- 72dcbb8: Initial changeset for versioning Octopus Deploy chart
