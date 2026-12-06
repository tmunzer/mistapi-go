
# Org Scep Events Search Type Enum

Filter by event type. enum:

* `failure`: PKI operation failed, e.g. invalid CN, invalid/expired challenge, CA rejection
* `success`: PKI operation succeeded, certificate issued successfully

## Enumeration

`OrgScepEventsSearchTypeEnum`

## Fields

| Name |
|  --- |
| `failure` |
| `success` |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    orgScepEventsSearchType := models.OrgScepEventsSearchTypeEnum_FAILURE

}
```

