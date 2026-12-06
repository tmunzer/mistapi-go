
# Stats Mxedge Oob Ip Stat Lldp Nd

LLDP neighbor discovered on the out-of-band management interface of a Mist Edge

## Structure

`StatsMxedgeOobIpStatLldpNd`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `Capabilities` | `*string` | Optional | LLDP capabilities advertised by the neighbor |
| `ChassisId` | `*string` | Optional | LLDP chassis identifier advertised by the neighbor |
| `Link` | `*string` | Optional | Local interface on which the neighbor was discovered |
| `PortDesc` | `*string` | Optional | Port description advertised by the LLDP neighbor |
| `PortId` | `*string` | Optional | Port identifier advertised by the LLDP neighbor |
| `SystemName` | `*string` | Optional | System name advertised by the LLDP neighbor |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    statsMxedgeOobIpStatLldpNd := models.StatsMxedgeOobIpStatLldpNd{
        Capabilities:         models.ToPointer("..b.r......"),
        ChassisId:            models.ToPointer("a4:51:5e:47:5a:80"),
        Link:                 models.ToPointer("eno1"),
        PortDesc:             models.ToPointer("mge-0/0/45"),
        PortId:               models.ToPointer("mge-0/0/45"),
        SystemName:           models.ToPointer("Klakkewar_EX4400_01"),
    }

}
```

