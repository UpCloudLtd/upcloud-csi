# Changelog

All notable changes to this project will be documented in this file.
See updating [Changelog example here](https://keepachangelog.com/en/1.0.0/)

## [Unreleased]

### Added
- helm: `extraArgs` for additional arguments of the provisioner and the controller plugin
- helm: `controller.logLevel` and `node.logLevel` for the driver and `sidecarVerbosity` for the sidecars
- helm: `storageClasses.tiers` and `storageClasses.encryptedTiers` to choose plain and encrypted StorageClasses per tier

### Changed
- helm: rendering fails if `controller.replicas` is greater than 1, because the controller has no leader election

### Fixed
- helm: default driver image is v1.5.2, taken from the chart's `appVersion`
- helm: migration guide deletes the controller StatefulSet of installations up to v1.5.1, so that only one controller runs, and describes migration with Helm 4
- helm: README now matches the chart default `snapshotController.enabled: true`

## [1.5.2]

### Changed
- service: allow disk detach from stopped server

### Added
- helm: chart for the Kubernetes CSI driver deployment

## [1.5.1]

### Changed
- set Go patch version to 1.26.10
- bump `golang.org/x/net` to v0.62.0

## [1.5.0]

### Added
- plugin: add new cli flag `--delete-resize-backup` that can be used to automatically delete storage backup taken before resize operation

### Changed
- bump Go from 1.24 to 1.26
- migrate `golangci-lint` from v1 to v2.

## [1.4.0]

### Added
- service: support for UpCloud API tokens

### Changed
- update upcloud-go-api to v8.36.1

## [1.3.1]

### Added

- dependencies: updated grpc and logrus versions

## [1.3.0]

### Added
- controller: allow any snapshot as volume data source for encrypted volume

## [1.2.0]

### Added
- controller: support for standard storage tier

### Changed
- update upcloud-go-api to v8.6.1
- update Go to 1.22
- update Docker image to Alpine 3.20

## [1.1.0]

### Added

- controller: support for data at rest encryption (using encrypted snapshots as volume source is not supported yet)

## [1.0.1]

### Fixed
- controller: regard volume as unpublished from the node, if node is not found

## [1.0.0]

First stable release

[Unreleased]: https://github.com/UpCloudLtd/upcloud-csi/compare/v1.5.2...HEAD
[1.5.2]: https://github.com/UpCloudLtd/upcloud-csi/compare/v1.5.1...v1.5.2
[1.5.1]: https://github.com/UpCloudLtd/upcloud-csi/compare/v1.5.0...v1.5.1
[1.5.0]: https://github.com/UpCloudLtd/upcloud-csi/compare/v1.4.0...v1.5.0
[1.4.0]: https://github.com/UpCloudLtd/upcloud-csi/compare/v1.3.1...v1.4.0
[1.3.1]: https://github.com/UpCloudLtd/upcloud-csi/compare/v1.3.0...v1.3.1
[1.3.0]: https://github.com/UpCloudLtd/upcloud-csi/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/UpCloudLtd/upcloud-csi/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/UpCloudLtd/upcloud-csi/compare/v1.0.1...v1.1.0
[1.0.1]: https://github.com/UpCloudLtd/upcloud-csi/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/UpCloudLtd/upcloud-csi/releases/tag/1.0.0
