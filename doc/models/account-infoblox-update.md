
# Account Infoblox Update

Infoblox CSP account settings to update. Omitted fields keep their stored value. Returns a `400` with `Account id not found to update the app settings`, `No updatable fields provided`, `Invalid cloud_name`, `Invalid API Key`, or `infoblox integration disabled`

## Structure

`AccountInfobloxUpdate`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `ApiKey` | `*string` | Optional | The updated API key. Omit to keep the stored value |
| `CloudName` | [`*models.AccountInfobloxCloudNameEnum`](../../doc/models/account-infoblox-cloud-name-enum.md) | Optional | Region keyword of the Infoblox CSP console the account lives in. enum: `eu`, `us` (default)<br><br>**Default**: `"us"` |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    accountInfobloxUpdate := models.AccountInfobloxUpdate{
        ApiKey:               models.ToPointer("7825934ti32u2d389ue1092u128ye"),
        CloudName:            models.ToPointer(models.AccountInfobloxCloudNameEnum_US),
    }

}
```

