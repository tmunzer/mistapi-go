
# Zonepolicy

Org-level zone policy that allows or denies traffic from source zones to destination zones for tenants and services

## Structure

`Zonepolicy`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `Action` | [`*models.AllowDenyEnum`](../../doc/models/allow-deny-enum.md) | Optional | Policy action value that either allows or denies matching traffic. enum: `allow`, `deny` |
| `CreatedTime` | `*float64` | Optional, Read-only | When the object has been created, in epoch |
| `FromZones` | `[]string` | Required | Unique string values returned or accepted by this schema<br><br>**Constraints**: *Unique Items Required* |
| `Id` | `*uuid.UUID` | Optional, Read-only | Unique ID of the object instance in the Mist Organization |
| `ModifiedTime` | `*float64` | Optional, Read-only | When the object has been modified for the last time, in epoch |
| `Name` | `string` | Required | Display name of the zone policy |
| `OrgId` | `*uuid.UUID` | Optional, Read-only | Unique identifier of a Mist organization |
| `Services` | `[]string` | Required | Unique string values returned or accepted by this schema<br><br>**Constraints**: *Unique Items Required* |
| `Tenants` | `[]string` | Optional | Unique string values returned or accepted by this schema<br><br>**Constraints**: *Unique Items Required* |
| `ToZones` | `[]string` | Required | Unique string values returned or accepted by this schema<br><br>**Constraints**: *Unique Items Required* |

## Example

```go
package main

import (
    "mistapi/models"
    "github.com/google/uuid"
)

func main() {
    zonepolicy := models.Zonepolicy{
        Action:               models.ToPointer(models.AllowDenyEnum_ALLOW),
        FromZones:            []string{
            "from_zones4",
            "from_zones3",
        },
        Id:                   models.ToPointer(uuid.MustParse("53f10664-3ce8-4c27-b382-0ef66432349f")),
        Name:                 "DC-APPs",
        OrgId:                models.ToPointer(uuid.MustParse("a97c1b22-a4e9-411e-9bfd-d8695a0f9e61")),
        Services:             []string{
            "services6",
        },
        ToZones:              []string{
            "to_zones5",
            "to_zones4",
            "to_zones3",
        },
    }

}
```

