
# Account Infoblox Update Response

The Infoblox CSP account that was updated (not the full list, use the linked accounts `GET` for all linked accounts)

## Structure

`AccountInfobloxUpdateResponse`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `AccountId` | `*string` | Optional, Read-only | PAPI-generated ID (uuid) for the linked account |
| `CloudName` | [`*models.AccountInfobloxCloudNameEnum`](../../doc/models/account-infoblox-cloud-name-enum.md) | Optional | Region keyword of the Infoblox CSP console the account lives in. enum: `eu`, `us` (default)<br><br>**Default**: `"us"` |
| `CspId` | `models.Optional[string]` | Optional, Read-only | Numeric CSP ID associated with the linked account |
| `ExpiresAt` | `*int` | Optional, Read-only | Epoch timestamp when the API key will expire |
| `InfobloxAccountId` | `*string` | Optional, Read-only | Infoblox's own account UUID; a link is rejected if this account is already linked |
| `Linked` | `*bool` | Optional, Read-only | Always `true` for a successful update |
| `LinkedBy` | `*string` | Optional, Read-only | Email address of the user who linked the account |
| `LinkedTimestamp` | `*int` | Optional, Read-only | Epoch timestamp when the account was linked |
| `Name` | `models.Optional[string]` | Optional, Read-only | Name associated with the linked account |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    accountInfobloxUpdateResponse := models.AccountInfobloxUpdateResponse{
        AccountId:            models.ToPointer("1c9f2e5a-0b6d-4e7f-9a10-2b3c4d5e6f70"),
        CloudName:            models.ToPointer(models.AccountInfobloxCloudNameEnum_US),
        CspId:                models.NewOptional(models.ToPointer("2033122")),
        ExpiresAt:            models.ToPointer(1789768800),
        InfobloxAccountId:    models.ToPointer("ef5740cc-63db-4c3f-a348-43fa55d159c0"),
        LinkedBy:             models.ToPointer("admin@acme.com"),
        LinkedTimestamp:      models.ToPointer(1789765200),
        Name:                 models.NewOptional(models.ToPointer("Juniper-1")),
    }

}
```

