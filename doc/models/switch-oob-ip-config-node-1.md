
# Switch Oob Ip Config Node 1

Node1-specific out-of-band management IP configuration for switch HA clusters

## Structure

`SwitchOobIpConfigNode1`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `Gateway` | `*string` | Optional | Default gateway for the node1 out-of-band management interface when `type`==`static` |
| `Ip` | `*string` | Optional | Static IPv4 address for the node1 out-of-band management interface when `type`==`static` |
| `Netmask` | `*string` | Optional | Used only if `subnet` is not specified in `networks` |
| `Network` | `*string` | Optional | Optional, the network to be used for mgmt |
| `Type` | [`*models.IpTypeEnum`](../../doc/models/ip-type-enum.md) | Optional | IP address assignment mode, either DHCP or static. enum: `dhcp`, `static`<br><br>**Default**: `"dhcp"` |
| `UseMgmtVrf` | `*bool` | Optional | If supported on the platform. If enabled, DNS will be using this routing-instance, too. Ignored on AOS-CX<br><br>**Default**: `false` |
| `UseMgmtVrfForHostOut` | `*bool` | Optional | Whether to use `mgmt_junos` for host-out traffic (NTP/TACPLUS/RADIUS/SYSLOG/SNMP), if alternative source network/ip is desired<br><br>**Default**: `false` |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    switchOobIpConfigNode1 := models.SwitchOobIpConfigNode1{
        Gateway:              models.ToPointer("gateway4"),
        Ip:                   models.ToPointer("ip8"),
        Netmask:              models.ToPointer("netmask4"),
        Network:              models.ToPointer("network0"),
        Type:                 models.ToPointer(models.IpTypeEnum_STATIC),
        UseMgmtVrf:           models.ToPointer(false),
        UseMgmtVrfForHostOut: models.ToPointer(false),
    }

}
```

