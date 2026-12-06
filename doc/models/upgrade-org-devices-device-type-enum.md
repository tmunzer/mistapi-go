
# Upgrade Org Devices Device Type Enum

Device family selected for the organization upgrade. `router` is for Junos MX devices. enum: `ap`, `gateway`, `router`, `switch`

## Enumeration

`UpgradeOrgDevicesDeviceTypeEnum`

## Fields

| Name |
|  --- |
| `ap` |
| `gateway` |
| `router` |
| `switch` |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    upgradeOrgDevicesDeviceType := models.UpgradeOrgDevicesDeviceTypeEnum_ROUTER

}
```

