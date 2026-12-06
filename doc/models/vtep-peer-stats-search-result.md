
# Vtep Peer Stats Search Result

Paginated VTEP peer statistics search result

## Structure

`VtepPeerStatsSearchResult`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `End` | `*float64` | Optional | Query end timestamp for the VTEP peer statistics search, in epoch seconds |
| `Limit` | `*int` | Optional | Maximum number of VTEP peer statistics returned per page |
| `Next` | `*string` | Optional | URL for the next page of VTEP peer statistics, when available |
| `Results` | [`[]models.VtepPeerStatsSearchResultsItems`](../../doc/models/vtep-peer-stats-search-results-items.md) | Optional | List of VTEP peer statistic records |
| `Start` | `*float64` | Optional | Query start timestamp for the VTEP peer statistics search, in epoch seconds |
| `Total` | `*int` | Optional | Number of VTEP peer statistic records matching the search |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    vtepPeerStatsSearchResult := models.VtepPeerStatsSearchResult{
        End:                  models.ToPointer(float64(1619518989.4989712)),
        Limit:                models.ToPointer(10),
        Next:                 models.ToPointer("next4"),
        Results:              []models.VtepPeerStatsSearchResultsItems{
            models.VtepPeerStatsSearchResultsItems{
                Ip:                   models.ToPointer("ip0"),
                Mac:                  models.ToPointer("mac0"),
                PeerIp:               models.ToPointer("peer_ip4"),
                PeerMac:              models.ToPointer("peer_mac6"),
            },
            models.VtepPeerStatsSearchResultsItems{
                Ip:                   models.ToPointer("ip0"),
                Mac:                  models.ToPointer("mac0"),
                PeerIp:               models.ToPointer("peer_ip4"),
                PeerMac:              models.ToPointer("peer_mac6"),
            },
            models.VtepPeerStatsSearchResultsItems{
                Ip:                   models.ToPointer("ip0"),
                Mac:                  models.ToPointer("mac0"),
                PeerIp:               models.ToPointer("peer_ip4"),
                PeerMac:              models.ToPointer("peer_mac6"),
            },
        },
        Start:                models.ToPointer(float64(1619518689.4989705)),
        Total:                models.ToPointer(1),
    }

}
```

