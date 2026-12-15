
# Response Site Insight Stats

Site insight metrics for the requested time range. Requested metrics are returned as additional top-level properties, usually named after the metric, e.g. `num_clients`. Some metrics expand to several properties, e.g. `rssi` returns `avg_rssi`, `max_rssi` and `min_rssi`. For time series metrics the values are aligned by position with `rt`, with `null` for intervals without data

*This model accepts additional fields of type interface{}.*

## Structure

`ResponseSiteInsightStats`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `End` | `int` | Required | Epoch timestamp for the end of the metric query window |
| `Interval` | `int` | Required | Aggregation interval in seconds for each metric sample |
| `Limit` | `*int` | Optional | Echoes the requested `limit` (default 168) |
| `Page` | `*int` | Optional | Echoes the requested `page` (default 1) |
| `Rt` | `[]string` | Optional | Unique string values returned or accepted by this schema<br><br>**Constraints**: *Unique Items Required* |
| `Start` | `int` | Required | Epoch timestamp for the start of the metric query window |
| `AdditionalProperties` | `map[string]interface{}` | Optional | - |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    responseSiteInsightStats := models.ResponseSiteInsightStats{
        End:                  88,
        Interval:             254,
        Limit:                models.ToPointer(82),
        Page:                 models.ToPointer(196),
        Rt:                   []string{
            "rt4",
        },
        Start:                46,
        AdditionalProperties: map[string]interface{}{
            "exampleAdditionalProperty": interface{}("[key1, val1][key2, val2]"),
        },
    }

}
```

