
# Ap Esl Config

Electronic shelf label integration settings for an AP

## Structure

`ApEslConfig`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `Cacert` | `*string` | Optional | Only if `type`==`imagotag` or `type`==`native` |
| `Channel` | `*int` | Optional | Only if `type`==`imagotag` or `type`==`native`. Channel selection, 0-10, not needed by default, required for manual channel override only<br><br>**Constraints**: `>= 0`, `<= 10` |
| `Enabled` | `*bool` | Optional | usb_config is ignored if esl_config enabled<br><br>**Default**: `false` |
| `Host` | `*string` | Optional | Only if `type`==`imagotag` or `type`==`native` |
| `Port` | `*int` | Optional | Only if `type`==`imagotag` or `type`==`native`. Defaults to 0<br><br>**Default**: `0` |
| `Type` | [`*models.ApEslTypeEnum`](../../doc/models/ap-esl-type-enum.md) | Optional | note: ble_config will be ignored if esl_config is enabled and with native mode. enum: `hanshow`, `imagotag`, `native`, `solum`, `vusion` |
| `VerifyCert` | `*bool` | Optional | Only if `type`==`imagotag` or `type`==`native` |
| `VlanId` | `*int` | Optional | Only if `type`==`solum`, `type`==`hanshow` or `type`==`vusion`<br><br>**Default**: `1` |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    apEslConfig := models.ApEslConfig{
        Cacert:               models.ToPointer("--BEGIN CERTIFICATE--\nMIIDXTCCAkWgAwIBAgIJAL5b1z4f3k2TMA0GCSqGSIb3DQEBCwUAMIGVMQsw\n"),
        Channel:              models.ToPointer(3),
        Enabled:              models.ToPointer(false),
        Host:                 models.ToPointer("1.1.1.1"),
        Port:                 models.ToPointer(0),
        Type:                 models.ToPointer(models.ApEslTypeEnum_IMAGOTAG),
        VerifyCert:           models.ToPointer(true),
        VlanId:               models.ToPointer(1),
    }

}
```

