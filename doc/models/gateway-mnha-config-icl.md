
# Gateway Mnha Config Icl

Inter-Chassis Link (ICL) settings for MNHA

## Structure

`GatewayMnhaConfigIcl`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `BackToBack` | `*bool` | Optional | Whether the ICL is directly wired between the two nodes |
| `Encrypted` | `*bool` | Optional | Whether the ICL is encrypted (IPsec)<br><br>**Default**: `false` |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    gatewayMnhaConfigIcl := models.GatewayMnhaConfigIcl{
        BackToBack:           models.ToPointer(false),
        Encrypted:            models.ToPointer(false),
    }

}
```

