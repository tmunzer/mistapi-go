
# Switch Vrf Config

Device-level VRF settings for a switch

## Structure

`SwitchVrfConfig`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `Enabled` | `*bool` | Optional | Whether to enable VRF (when supported on the device) |
| `Vrfs` | [`map[string]models.SwitchVrfConfigVrf`](../../doc/models/switch-vrf-config-vrf.md) | Optional | Property key is the VRF instance name |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    switchVrfConfig := models.SwitchVrfConfig{
        Enabled:              models.ToPointer(false),
        Vrfs:                 map[string]models.SwitchVrfConfigVrf{
            "iot": models.SwitchVrfConfigVrf{
                LoopbackIp:           models.ToPointer("10.255.1.1"),
            },
        },
    }

}
```

