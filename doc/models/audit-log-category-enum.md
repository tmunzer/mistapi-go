
# Audit Log Category Enum

Category of a configuration change. enum: `device_config_change`, `nac_change`, `wan_config_change`, `wired_config_change`, `wireless_config_change`

## Enumeration

`AuditLogCategoryEnum`

## Fields

| Name |
|  --- |
| `device_config_change` |
| `nac_change` |
| `wan_config_change` |
| `wired_config_change` |
| `wireless_config_change` |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    auditLogCategory := models.AuditLogCategoryEnum_DEVICECONFIGCHANGE

}
```

