
# Inventory Update Model

Intended model for a common-hardware device that has not onboarded yet

## Structure

`InventoryUpdateModel`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `Mac` | `string` | Required | MAC address of the device |
| `Model` | `string` | Required | Intended model of the device. Must be a model supported by the device's current common-hardware chassis |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    inventoryUpdateModel := models.InventoryUpdateModel{
        Mac:                  "aff827549235",
        Model:                "MX304",
    }

}
```

