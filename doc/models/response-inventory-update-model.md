
# Response Inventory Update Model

Result of an inventory model update. `reason` is parallel to `error` and gives the failure reason for each failed MAC address

## Structure

`ResponseInventoryUpdateModel`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `Error` | `[]string` | Required | MAC addresses of the devices whose model could not be updated |
| `Reason` | `[]string` | Required | Failure reason for each entry of `error`, in the same order. Possible values: `does not exist`, `model already resolved` (device already onboarded), `invalid model for <chassis>`, `model is required`, `invalid or missing mac` |
| `Success` | `[]string` | Required | MAC addresses of the devices whose model was updated |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    responseInventoryUpdateModel := models.ResponseInventoryUpdateModel{
        Error:                []string{
            "8396cd006c8c",
        },
        Reason:               []string{
            "invalid model for JNP10004-CHAS",
        },
        Success:              []string{
            "aff827549235",
        },
    }

}
```

