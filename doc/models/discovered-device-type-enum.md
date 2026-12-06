
# Discovered Device Type Enum

Type of the discovered device. enum: `ap`, `camera`, `digital_signage`, `endpoint`, `gateway`, `switch`, `unknown`, `voip`

## Enumeration

`DiscoveredDeviceTypeEnum`

## Fields

| Name |
|  --- |
| `ap` |
| `camera` |
| `digital_signage` |
| `endpoint` |
| `gateway` |
| `switch` |
| `unknown` |
| `voip` |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    discoveredDeviceType := models.DiscoveredDeviceTypeEnum_GATEWAY

}
```

