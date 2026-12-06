
# Upgrade Org Devices

Organization-wide device upgrade request

*This model accepts additional fields of type interface{}.*

## Structure

`UpgradeOrgDevices`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `AllSites` | `*bool` | Optional | If `true`, will upgrade all sites in this org; overrides `site_ids`<br><br>**Default**: `false` |
| `CanaryPhases` | `[]int` | Optional | Only if `strategy`==`canary`. Phases for canary deployment. Each phase represents percentage of devices that need to be upgraded in that phase. default is [1, 10, 50, 100] |
| `DeviceType` | [`*models.UpgradeOrgDevicesDeviceTypeEnum`](../../doc/models/upgrade-org-devices-device-type-enum.md) | Optional | Device family selected for the organization upgrade. `router` is for Junos MX devices. enum: `ap`, `gateway`, `router`, `switch` |
| `DownloadStrategy` | [`*models.UpgradeOrgDevicesDownloadStrategyEnum`](../../doc/models/upgrade-org-devices-download-strategy-enum.md) | Optional | enum:<br><br>* `big_bang`: download all at once, no orchestration<br>* `serial`: one at a time'<br>* `canary`: upgrade in phases<br><br>**Default**: `"big_bang"` |
| `EnableP2p` | `*bool` | Optional | For APs only. Whether to allow local AP-to-AP firmware upgrade |
| `MaxFailurePercentage` | `*int` | Optional | If `strategy`!=`big_bang`. percentage of failures allowed across the entire upgrade<br><br>**Default**: `5`<br><br>**Constraints**: `>= 0`, `<= 100` |
| `MaxFailures` | `[]int` | Optional | If `strategy`==`canary`. Number of failures allowed within each phase. Only applicable for `canary`. Array length should be same as `canary_phases`. Will be used if provided, else `max_failure_percentage` will be used |
| `Models` | `[][]string` | Optional | Only devices of these model types will be selected for upgrade |
| `P2pClusterSize` | `*int` | Optional | For APs only. Size to split devices for peer-to-peer download batches; default 10<br><br>**Default**: `10`<br><br>**Constraints**: `>= 0` |
| `P2pParallelism` | `*int` | Optional | For APs only. Number of parallel peer-to-peer download batches to create. If not set, automatically determined based on device count (<=50 uses 1, 51-100 uses 3, >100 uses 10) |
| `RebootAt` | `*int` | Optional | Reboot start time in epoch seconds, default is `start_time`; deprecated, use `reboot_datetime` instead |
| `RebootDatetime` | `*string` | Optional | Reboot start time in ISO 8601 format; default is `start_datetime`. Exclude timezone component to use site local timezone |
| `RebootStrategy` | [`*models.UpgradeDeviceStrategyEnum`](../../doc/models/upgrade-device-strategy-enum.md) | Optional | enum: `big_bang` (upgrade all at once), `canary`, `rrm` (APs only), `serial` (one at a time)<br><br>**Default**: `"big_bang"` |
| `RrmFirstBatchPercentage` | `*int` | Optional | For APs only and if `strategy`==`rrm`. Percentage of APs that need to be present in the first RRM batch |
| `RrmMaxBatchPercentage` | `*int` | Optional | For APs only and if `strategy`==`rrm`. Max percentage of APs that need to be present in each RRM batch |
| `RrmMeshUpgrade` | [`*models.UpgradeDeviceRrmMeshUpgradeEnum`](../../doc/models/upgrade-device-rrm-mesh-upgrade-enum.md) | Optional | For APs only and if `strategy`==`rrm`. Whether to upgrade mesh AP’s parallelly or sequentially at the end of the upgrade. enum: `parallel`, `sequential`<br><br>**Default**: `"sequential"` |
| `RrmNodeOrder` | [`*models.UpgradeDeviceRrmNodeOrderEnum`](../../doc/models/upgrade-device-rrm-node-order-enum.md) | Optional | For APs only and if `strategy`==`rrm`. Used in rrm to determine whether to start upgrade from fringe or center AP’s. enum: `center_to_fringe`, `fringe_to_center`<br><br>**Default**: `"fringe_to_center"` |
| `RrmSlowRamp` | `*bool` | Optional | For APs only and if `strategy`==`rrm`. True will make rrm batch sizes slowly ramp up |
| `Rules` | `[]map[string]string` | Optional | Rules used to identify devices which will be selected for upgrade. Device will be selected as long as it satisfies any one rule  <br>Property key defines the type of matching, value is the string to match. e.g:<br><br>* `match_name`: Device name must match the property value<br>* `match_name[0:3]`: Device name must match the first 3 letters of the property value<br>* `match_name[2:6]`: Device name must match the property value from the 2nd to the 6th letter<br>* `match_model`: Device model must match the property value<br>* `match_model[1:3]`: Device model must match the property value from the 1st to the 3rd letter<br>* `match_role`: Device role must match the property value<br>* `match_role[0:3]`: Device role must match the property value from the 1st to the 3rd letter<br>* `match_evpn_role`: Device EVPN topology role must match the property value<br>* `match_evpn_role[0:3]`: Device EVPN topology role must match the property value from the 1st to the 3rd letter |
| `SiteIds` | `[]uuid.UUID` | Optional | Only devices belonging to these sites will be selected for upgrade. Will be ignored if `all_sites`==`true` |
| `Snapshot` | `*bool` | Optional | For Junos devices only. Perform recovery snapshot after device is rebooted<br><br>**Default**: `false` |
| `StartDatetime` | `*string` | Optional | Firmware download start time in ISO 8601 format; default is now. Exclude timezone component to use site local timezone |
| `StartTime` | `*int` | Optional | Firmware download start time in epoch seconds, default is now; deprecated, use `start_datetime` instead |
| `Strategy` | [`*models.UpgradeDeviceStrategyDeprecatedEnum`](../../doc/models/upgrade-device-strategy-deprecated-enum.md) | Optional | Deprecated; use `download_strategy` and `reboot_strategy` instead. `big_bang` (upgrade all at once, no orchestration), `serial` (one at a time), `canary`, or `rrm` (AP only); default is big_bang<br><br>**Default**: `"big_bang"` |
| `Version` | `*string` | Optional | Deprecated; use `versions` instead. Specific firmware version, `suggested`, or `alpha`; default is latest |
| `Versions` | [`[]models.UpgradeOrgDevicesVersion`](../../doc/models/upgrade-org-devices-version.md) | Optional | Target firmware version entries for an organization upgrade request |
| `AdditionalProperties` | `map[string]interface{}` | Optional | - |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    upgradeOrgDevices := models.UpgradeOrgDevices{
        AllSites:                models.ToPointer(false),
        CanaryPhases:            nil,
        DeviceType:              models.ToPointer(models.UpgradeOrgDevicesDeviceTypeEnum_AP),
        DownloadStrategy:        models.ToPointer(models.UpgradeOrgDevicesDownloadStrategyEnum_BIGBANG),
        EnableP2p:               models.ToPointer(false),
        MaxFailurePercentage:    models.ToPointer(5),
        P2pClusterSize:          models.ToPointer(10),
        RebootAt:                models.ToPointer(1624399840),
        RebootDatetime:          models.ToPointer("2024-06-13 15:00:00-07:00"),
        RebootStrategy:          models.ToPointer(models.UpgradeDeviceStrategyEnum_BIGBANG),
        RrmFirstBatchPercentage: models.ToPointer(2),
        RrmMaxBatchPercentage:   models.ToPointer(10),
        RrmMeshUpgrade:          models.ToPointer(models.UpgradeDeviceRrmMeshUpgradeEnum_SEQUENTIAL),
        RrmNodeOrder:            models.ToPointer(models.UpgradeDeviceRrmNodeOrderEnum_FRINGETOCENTER),
        Rules:                   []map[string]string{
            []map[string]string{
                []map[string]string{
                },
                []map[string]string{
                },
            },
            []map[string]string{
                []map[string]string{
                },
            },
        },
        Snapshot:                models.ToPointer(false),
        StartDatetime:           models.ToPointer("2024-06-13 15:00:00-07:00"),
        StartTime:               models.ToPointer(1624399840),
        Strategy:                models.ToPointer(models.UpgradeDeviceStrategyDeprecatedEnum_BIGBANG),
        AdditionalProperties:    map[string]interface{}{
            "exampleAdditionalProperty": interface{}("[key1, val1][key2, val2]"),
        },
    }

}
```

