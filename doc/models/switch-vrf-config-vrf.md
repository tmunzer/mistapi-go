
# Switch Vrf Config Vrf

Per-device settings of a VRF instance

## Structure

`SwitchVrfConfigVrf`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `LoopbackIp` | `*string` | Optional | Per-device, per-VRF loopback (`lo0.<vrf_idx>`) IP address in the VRF routing-instance (non-EVPN; in EVPN these are auto-assigned via `evpn_auto_loopback_subnet`). The master VRF uses `router_id` |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    switchVrfConfigVrf := models.SwitchVrfConfigVrf{
        LoopbackIp:           models.ToPointer("10.255.1.1"),
    }

}
```

