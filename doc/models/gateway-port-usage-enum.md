
# Gateway Port Usage Enum

port usage name. enum: `ha_control`, `ha_data`, `ha_link`, `lan`, `wan`

## Enumeration

`GatewayPortUsageEnum`

## Fields

| Name |
|  --- |
| `ha_control` |
| `ha_data` |
| `ha_link` |
| `lan` |
| `wan` |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    gatewayPortUsage := models.GatewayPortUsageEnum_WAN

}
```

