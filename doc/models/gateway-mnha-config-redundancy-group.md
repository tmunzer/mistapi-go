
# Gateway Mnha Config Redundancy Group

MNHA redundancy group (SRG) override

## Structure

`GatewayMnhaConfigRedundancyGroup`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `PrimaryNode` | [`*models.HaClusterNodeEnum`](../../doc/models/ha-cluster-node-enum.md) | Optional | HA cluster node selector. enum: `node0`, `node1` |
| `ProbeHost` | `*string` | Optional | SRG activeness-probe destination IP, the same for all nodes. Defaults to the port's gateway. The source IP is automatically the node loopback router-id |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    gatewayMnhaConfigRedundancyGroup := models.GatewayMnhaConfigRedundancyGroup{
        PrimaryNode:          models.ToPointer(models.HaClusterNodeEnum_NODE0),
        ProbeHost:            models.ToPointer("8.8.8.8"),
    }

}
```

