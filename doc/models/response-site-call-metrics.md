
# Response Site Call Metrics

Time series of call counts and call user counts for a site

## Structure

`ResponseSiteCallMetrics`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `End` | `int` | Required | Epoch timestamp for the end of the metric query window |
| `Interval` | `int` | Required | Aggregation interval in seconds for each metric sample |
| `Limit` | `*int` | Optional | Echoes the requested `limit` (default 168). It is not applied to the call metric samples |
| `Page` | `*int` | Optional | Echoes the requested `page` (default 1). It is not applied to the call metric samples |
| `Results` | [`models.ResponseSiteCallMetricsResults`](../../doc/models/response-site-call-metrics-results.md) | Required | Call metric values per aggregation interval |
| `Rt` | `[]string` | Required | Unique string values returned or accepted by this schema<br><br>**Constraints**: *Unique Items Required* |
| `Start` | `int` | Required | Epoch timestamp for the start of the metric query window |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    responseSiteCallMetrics := models.ResponseSiteCallMetrics{
        End:                  160,
        Interval:             70,
        Limit:                models.ToPointer(10),
        Page:                 models.ToPointer(124),
        Results:              models.ResponseSiteCallMetricsResults{
            NumCalls:             []int{
                130,
                131,
            },
            NumUsers:             []int{
                247,
                248,
                249,
            },
        },
        Rt:                   []string{
            "rt8",
        },
        Start:                118,
    }

}
```

