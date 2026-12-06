
# Vtep Peer Stats Search Results Items

VTEP peer statistic record reported by a device

## Structure

`VtepPeerStatsSearchResultsItems`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `Ip` | `*string` | Optional | Local device source VTEP IP (SVTEP-IP) |
| `Mac` | `*string` | Optional | Device MAC address |
| `OrgId` | `*uuid.UUID` | Optional, Read-only | Unique identifier of a Mist organization |
| `PeerIp` | `*string` | Optional | Remote VTEP (peer) endpoint IP |
| `PeerMac` | `*string` | Optional | Remote VTEP device MAC address, when the peer is another device in the same org |
| `RxBytes` | `*int` | Optional | Received bytes |
| `RxPkts` | `*int` | Optional | Received packets |
| `SiteId` | `*uuid.UUID` | Optional, Read-only | Unique identifier of a Mist site |
| `Timestamp` | `*float64` | Optional, Read-only | Epoch timestamp, in seconds |
| `TxBytes` | `*int` | Optional | Transmitted bytes |
| `TxPkts` | `*int` | Optional | Transmitted packets |

## Example

```go
package main

import (
    "mistapi/models"
    "github.com/google/uuid"
)

func main() {
    vtepPeerStatsSearchResultsItems := models.VtepPeerStatsSearchResultsItems{
        Ip:                   models.ToPointer("15.8.3.1"),
        Mac:                  models.ToPointer("020001c04668"),
        OrgId:                models.ToPointer(uuid.MustParse("a97c1b22-a4e9-411e-9bfd-d8695a0f9e61")),
        PeerIp:               models.ToPointer("15.8.3.5"),
        PeerMac:              models.ToPointer("020001e53153"),
        RxBytes:              models.ToPointer(633660),
        RxPkts:               models.ToPointer(63366),
        SiteId:               models.ToPointer(uuid.MustParse("441a1214-6928-442a-8e92-e1d34b8ec6a6")),
        TxBytes:              models.ToPointer(17350),
        TxPkts:               models.ToPointer(1735),
    }

}
```

