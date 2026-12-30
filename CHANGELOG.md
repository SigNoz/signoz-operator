# Changelog

<!-- next version -->
## v0.0.7

### Changed

- `resources`: The operator now looks up an existing `User` by email through `GET /api/v3/users` and ignores deleted users. ([#69](https://github.com/SigNoz/signoz-operator/pull/69))
  `User` now needs Self-Hosted SigNoz v0.157.0 or later.

## v0.0.6

### Fixed

- `controllers`: A custom resource that SigNoz rejects with HTTP 400 now stays `Terminal` instead of reconciling in a tight loop. ([#66](https://github.com/SigNoz/signoz-operator/pull/66))
  When you fix the spec, the operator reconciles the resource again.
- `resources`: On SigNoz v0.152.0 and later, the operator can create and adopt a `ServiceAccount` again. ([#67](https://github.com/SigNoz/signoz-operator/pull/67))
  On Self-Hosted SigNoz before v0.152.0, the operator no longer finds an existing service account to adopt.

## v0.0.5

### Breaking changes

- `resources`: A Jira `NotificationChannel` now takes `email` and `apiToken` under `auth` and requires `deployment`. ([#59](https://github.com/SigNoz/signoz-operator/pull/59))
  To use Jira Server or Data Center, set `deployment: selfhosted` and `auth.pat`.

  **What to do:** In each Jira `NotificationChannel`, move `email` and `apiToken` under `spec.objectTemplate.spec.config.spec.auth`, and set `spec.objectTemplate.spec.config.spec.deployment` to `cloud`.
- `resources`: The `Rule` CRD no longer accepts the anomaly rule field `condition.algorithm`. ([#59](https://github.com/SigNoz/signoz-operator/pull/59))

  **What to do:** Remove `spec.objectTemplate.spec.condition.algorithm` from each typed `Rule`.

### Changed

- `resources`: `Dashboard` supports the scatter plot panel (`axes.x`, `dimensions`, `chartAppearance.points`), the `distribution` query kind, `axes.y.label`, `axes.y.softMin`, `axes.y.softMax` and an `axis` (`x` or `y`) on thresholds. ([#59](https://github.com/SigNoz/signoz-operator/pull/59))
- `resources`: `Role` supports the `llm-pricing-rule` resource. ([#59](https://github.com/SigNoz/signoz-operator/pull/59))
- `resources`: `SavedView` supports the `distribution` request type. ([#59](https://github.com/SigNoz/signoz-operator/pull/59))

### Fixed

- `rule`: `Rule` works again on SigNoz v0.150.0 and later, which removed the `GET /api/v2/rules` list. ([#61](https://github.com/SigNoz/signoz-operator/pull/61))
  `Rule` now needs Self-Hosted SigNoz v0.144.0 or later.
  On newer SigNoz versions, a `Rule` also reaches `Synced` again.

## v0.0.4

### Fixed

- `chart`: `helm lint` no longer fails on the `Rule` CRD in the `signoz-operator` Helm chart. ([#53](https://github.com/SigNoz/signoz-operator/pull/53))
- `resources`: The operator no longer reports drift and rewrites the SigNoz object at each resync when SigNoz returns zero values for unset fields. ([#56](https://github.com/SigNoz/signoz-operator/pull/56))
  The operator still reverts nonzero values, such as UI edits, in fields the spec leaves out.
  If a field's SigNoz default is not a zero value, set it in the spec, or it drifts at each resync.

## v0.0.3

### Added

- `resources`: Manage SigNoz notification channels with the new `NotificationChannel` kind. ([#51](https://github.com/SigNoz/signoz-operator/pull/51))
  Only `config` can change after you create a channel.
  Set `displayName`. SigNoz fills an empty one with `name`, and the operator treats that as a change to an immutable field.

### Changed

- `resources`: `Rule` supports the `AI_TRACES_BASED_ALERT` alert type, `bucketOptions` and `skipStepAlignment`. ([#50](https://github.com/SigNoz/signoz-operator/pull/50))
- `resources`: `Dashboard` supports Area, Text and Heatmap panels, the `AIBuilderQuery` and heatmap query kinds, `headerOptions`, `stack`, `axes.y.scale`, `chartAppearance.colors`, `chartAppearance.fillOpacity`, `bucketOptions` and `skipStepAlignment`. ([#50](https://github.com/SigNoz/signoz-operator/pull/50))
- `resources`: `SavedView` supports the `ai_observability` source, the `heatmap` request type, `bucketOptions` and `skipStepAlignment`. ([#50](https://github.com/SigNoz/signoz-operator/pull/50))
- `resources`: `Role` supports the `deployment-host` and `metrics-field` resources. ([#50](https://github.com/SigNoz/signoz-operator/pull/50))
- `resources`: `Dashboard`, `Rule` and `SavedView` accept `scope` as a `fieldContext` value. ([#50](https://github.com/SigNoz/signoz-operator/pull/50))
- `resources`: `kubectl explain` now shows SigNoz API field descriptions for `Dashboard`, `Rule`, `SavedView` and `AuthDomain`. ([#52](https://github.com/SigNoz/signoz-operator/pull/52))

### Fixed

- `resources`: The operator no longer drops 0 from optional number fields where 0 is a real value, such as `softMin`, `bucketWidth` and `bucketCount` on `Dashboard` and `recoveryTarget` on `Rule`. ([#52](https://github.com/SigNoz/signoz-operator/pull/52))

## v0.0.2

### Fixed

- `dashboard`: A typed `Dashboard` now accepts `"0"` through `"4"` in `formatting.decimalPrecision`, not only `"full"`. ([#46](https://github.com/SigNoz/signoz-operator/pull/46))

## v0.0.1

### Added

- `chart`: Install the operator with the `signoz-operator` Helm chart or the `signoz-operator.yaml` manifest from the release. ([#37](https://github.com/SigNoz/signoz-operator/pull/37), [SigNoz/charts#912](https://github.com/SigNoz/charts/pull/912))
  To install the CRDs on their own, use `signoz-operator.crds.yaml` from the release.
- `providerconfig`: `ProviderConfig` and `ClusterProviderConfig` connect the operator to SigNoz Cloud or Self-Hosted SigNoz with an API key set inline or read from a Secret or ConfigMap. ([#12](https://github.com/SigNoz/signoz-operator/pull/12), [#18](https://github.com/SigNoz/signoz-operator/pull/18))
  Each resource names its provider config, so one operator can manage several SigNoz instances.
- `resources`: Manage 9 kinds of SigNoz objects as Kubernetes custom resources: Dashboard, Rule, User, Role, ServiceAccount, AuthDomain, SavedView, RoutePolicy and PlannedMaintenance. ([#20](https://github.com/SigNoz/signoz-operator/pull/20), [#26](https://github.com/SigNoz/signoz-operator/pull/26), [#30](https://github.com/SigNoz/signoz-operator/pull/30))
  The operator adopts a matching SigNoz object if one exists. At each resync, it reverts outside edits, such as UI edits, to the fields it can update.
  A spec takes typed fields or the raw SigNoz JSON body in `jsonSpec`. `reclaimPolicy` sets whether deleting the custom resource also deletes the SigNoz object.

