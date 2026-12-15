
# Response Site Call Metrics Results

Call metric values per aggregation interval

## Structure

`ResponseSiteCallMetricsResults`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `NumCalls` | `[]int` | Required | List of integer values |
| `NumUsers` | `[]int` | Required | List of integer values |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    responseSiteCallMetricsResults := models.ResponseSiteCallMetricsResults{
        NumCalls:             []int{
            116,
            117,
            118,
        },
        NumUsers:             []int{
            5,
            6,
        },
    }

}
```

