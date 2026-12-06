
# Gateway Mnha Config

Multi-Node High Availability (MNHA) configuration, supported on SRX devices only. When enabled, the device operates in MNHA mode instead of chassis-cluster mode.

## Structure

`GatewayMnhaConfig`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `Enabled` | `*bool` | Optional | Whether MNHA mode is enabled<br><br>**Default**: `false` |
| `Icl` | [`*models.GatewayMnhaConfigIcl`](../../doc/models/gateway-mnha-config-icl.md) | Optional | Inter-Chassis Link (ICL) settings for MNHA |
| `NodeMacs` | `[]string` | Optional | Cluster membership, positional. Index 0 is `node0`, index 1 is `node1`<br><br>**Constraints**: *Minimum Items*: `2`, *Maximum Items*: `2` |
| `RedundancyGroups` | [`map[string]models.GatewayMnhaConfigRedundancyGroup`](../../doc/models/gateway-mnha-config-redundancy-group.md) | Optional | Property key is the redundancy group (SRG) number |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    gatewayMnhaConfig := models.GatewayMnhaConfig{
        Enabled:              models.ToPointer(false),
        Icl:                  models.ToPointer(models.GatewayMnhaConfigIcl{
            BackToBack:           models.ToPointer(false),
            Encrypted:            models.ToPointer(false),
        }),
        NodeMacs:             []string{
            "2c:6b:f5:00:00:00",
            "2c:6b:f5:00:00:01",
        },
        RedundancyGroups:     map[string]models.GatewayMnhaConfigRedundancyGroup{
            "1": models.GatewayMnhaConfigRedundancyGroup{
                PrimaryNode:          models.ToPointer(models.HaClusterNodeEnum_NODE0),
                ProbeHost:            models.ToPointer("8.8.8.8"),
            },
        },
    }

}
```

