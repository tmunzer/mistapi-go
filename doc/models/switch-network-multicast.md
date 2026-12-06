
# Switch Network Multicast

Multicast settings for a switch network (VLAN)

## Structure

`SwitchNetworkMulticast`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `DisablePim` | [`*models.SwitchNetworkMulticastDisablePim`](../../doc/models/containers/switch-network-multicast-disable-pim.md) | Optional | This is a container for one-of cases. |
| `Enabled` | `*bool` | Optional | Whether to enable IGMP snooping on this VLAN<br><br>**Default**: `false` |
| `IgmpVersion` | [`*models.SwitchNetworkMulticastIgmpVersionEnum`](../../doc/models/switch-network-multicast-igmp-version-enum.md) | Optional | IGMP version. '2' (default, ASM/IGMPv2) / '3' (SSM/IGMPv3)<br><br>**Default**: `"2"` |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    switchNetworkMulticast := models.SwitchNetworkMulticast{
        DisablePim:           models.ToPointer(models.SwitchNetworkMulticastDisablePimContainer.FromBoolean(true)),
        Enabled:              models.ToPointer(false),
        IgmpVersion:          models.ToPointer(models.SwitchNetworkMulticastIgmpVersionEnum_ENUM2),
    }

}
```

