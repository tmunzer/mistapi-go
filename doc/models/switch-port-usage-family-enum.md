
# Switch Port Usage Family Enum

Switch platform(s) this port usage is applied to. enum: `aos`, `aoscx`, `all`, `junos`, `junos+aoscx`

## Enumeration

`SwitchPortUsageFamilyEnum`

## Fields

| Name |
|  --- |
| `aos` |
| `aoscx` |
| `all` |
| `junos` |
| `junos+aoscx` |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    switchPortUsageFamily := models.SwitchPortUsageFamilyEnum_AOS

}
```

