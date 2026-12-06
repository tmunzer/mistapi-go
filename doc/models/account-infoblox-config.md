
# Account Infoblox Config

Infoblox CSP account credentials for OAuth application linking. Returns a `400` with `Missing infoblox credentials` when `api_key` is missing, `Invalid cloud_name`, `Account already added` when the Infoblox account is already linked, `Invalid API Key`, or `infoblox integration disabled`

## Structure

`AccountInfobloxConfig`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `ApiKey` | `string` | Required | The API key used to query this Infoblox CSP account |
| `CloudName` | [`*models.AccountInfobloxCloudNameEnum`](../../doc/models/account-infoblox-cloud-name-enum.md) | Optional | Region keyword of the Infoblox CSP console the account lives in. enum: `eu`, `us` (default)<br><br>**Default**: `"us"` |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    accountInfobloxConfig := models.AccountInfobloxConfig{
        ApiKey:               "dasvn9784ty309qijds184f1445",
        CloudName:            models.ToPointer(models.AccountInfobloxCloudNameEnum_US),
    }

}
```

