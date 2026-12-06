
# Stats Mxedge Oob Ip Stat

Observed out-of-band management IP settings for a Mist Edge

## Structure

`StatsMxedgeOobIpStat`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `Dns` | `[]string` | Optional | Unique string values returned or accepted by this schema<br><br>**Constraints**: *Unique Items Required* |
| `FullDuplex` | `*bool` | Optional | Whether the out-of-band management interface is operating in full-duplex mode |
| `Gateway` | `*string` | Optional | IPv4 default gateway for out-of-band management |
| `Gateway6` | `*string` | Optional | IPv6 default gateway for out-of-band management |
| `Ifname` | `*string` | Optional | Name of the out-of-band management interface |
| `Ip` | `*string` | Optional | Out-of-band management IPv4 address |
| `Ip6` | `*string` | Optional | Out-of-band management IPv6 address |
| `LldpNd` | [`[]models.StatsMxedgeOobIpStatLldpNd`](../../doc/models/stats-mxedge-oob-ip-stat-lldp-nd.md) | Optional | LLDP neighbors discovered on the out-of-band management interface |
| `Mac` | `*string` | Optional | MAC address of the out-of-band management interface |
| `Mtu` | `*int` | Optional | MTU of the out-of-band management interface |
| `Netmask` | `*string` | Optional | IPv4 netmask for the out-of-band management interface |
| `Netmask6` | `*string` | Optional | IPv6 prefix length for the out-of-band management interface |
| `RxBytes` | `models.Optional[int64]` | Optional, Read-only | Amount of traffic received since connection |
| `RxDropped` | `*int` | Optional | Number of received packets dropped on the out-of-band management interface |
| `RxErrors` | `*int` | Optional | Number of receive errors observed on the out-of-band management interface |
| `RxMulticast` | `*int` | Optional | Number of multicast packets received on the out-of-band management interface |
| `RxPkts` | `models.Optional[int64]` | Optional, Read-only | Amount of packets received since connection |
| `Speed` | `*int` | Optional | Current link speed of the out-of-band management interface, in Mbps |
| `TxBytes` | `models.Optional[int64]` | Optional, Read-only | Amount of traffic sent since connection |
| `TxDropped` | `*int` | Optional | Number of transmitted packets dropped on the out-of-band management interface |
| `TxErrors` | `*int` | Optional | Number of transmit errors observed on the out-of-band management interface |
| `TxPkts` | `models.Optional[int64]` | Optional, Read-only | Amount of packets sent since connection |
| `Type` | [`*models.MxedgeMgmtOobIpTypeEnum`](../../doc/models/mxedge-mgmt-oob-ip-type-enum.md) | Optional | enum: `dhcp`, `disabled`, `static`<br><br>**Default**: `"dhcp"` |
| `Type6` | [`*models.MxedgeMgmtOobIpType6Enum`](../../doc/models/mxedge-mgmt-oob-ip-type-6-enum.md) | Optional | enum: `autoconf`, `dhcp`, `disabled`, `static`<br><br>**Default**: `"autoconf"` |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    statsMxedgeOobIpStat := models.StatsMxedgeOobIpStat{
        Dns:                  []string{
            "dns7",
            "dns8",
        },
        FullDuplex:           models.ToPointer(false),
        Gateway:              models.ToPointer("gateway0"),
        Gateway6:             models.ToPointer("gateway66"),
        Ifname:               models.ToPointer("eno1"),
        Mac:                  models.ToPointer("b8cb29d659a5"),
        Mtu:                  models.ToPointer(1500),
        RxBytes:              models.NewOptional(models.ToPointer(int64(8515104416))),
        RxPkts:               models.NewOptional(models.ToPointer(int64(57770567))),
        Speed:                models.ToPointer(1000),
        TxBytes:              models.NewOptional(models.ToPointer(int64(211217389682))),
        TxPkts:               models.NewOptional(models.ToPointer(int64(812204062))),
        Type:                 models.ToPointer(models.MxedgeMgmtOobIpTypeEnum_DHCP),
        Type6:                models.ToPointer(models.MxedgeMgmtOobIpType6Enum_AUTOCONF),
    }

}
```

