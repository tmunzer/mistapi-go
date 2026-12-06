
# Wxlan Tag Match Enum

required if `type`==`match`. enum: `ap_id`, `app`, `asset_mac`, `client_mac`, `gbp_tag`, `hostname`, `ip_range_subnet`, `port`, `psk_name`, `psk_role`, `radius_attr`, `radius_class`, `radius_group`, `radius_username`, `sdkclient_uuid`, `wlan_id`

## Enumeration

`WxlanTagMatchEnum`

## Fields

| Name |
|  --- |
| `ap_id` |
| `app` |
| `asset_mac` |
| `client_mac` |
| `gbp_tag` |
| `hostname` |
| `ip_range_subnet` |
| `port` |
| `psk_name` |
| `psk_role` |
| `radius_attr` |
| `radius_class` |
| `radius_group` |
| `radius_username` |
| `sdkclient_uuid` |
| `wlan_id` |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    wxlanTagMatch := models.WxlanTagMatchEnum_APID

}
```

