
# Const Device Switch

Switch model capability definition returned by the constants API

*This model accepts additional fields of type interface{}.*

## Structure

`ConstDeviceSwitch`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `Alias` | `*string` | Optional | Alternate model identifier for chassis-based switch definitions |
| `AoscxDevice` | `*bool` | Optional | Whether this switch model is an AOS-CX (Aruba) device<br><br>**Default**: `false` |
| `CxL2Only` | `*bool` | Optional | CX-only. `true` marks an AOS-CX access switch that supports Layer 2 plus **only** static routes and SVIs, not full Layer 3. Mist suppresses routed (inet) interfaces/sub-interfaces/LAGs, loopbacks, custom VRFs, OSPF, BGP, VRRP, routing policies, aggregate routes and DHCP server/relay for the model. `false` marks a full Layer 3 switch (no suppression). Set explicitly on every AOS-CX switch model. When absent (non-CX models, or any model that predates the field) it defaults to `false` (full Layer 3), consumers must never interpret absence as `true`. Does not apply to non-CX models<br><br>**Default**: `false` |
| `Defaults` | [`*models.ConstDeviceSwitchDefault`](../../doc/models/const-device-switch-default.md) | Optional | Default switch port ranges for a model |
| `Description` | `*string` | Optional | Product description for the switch model |
| `Display` | `*string` | Optional | User-facing model name shown for the switch |
| `EvolvedOs` | `*bool` | Optional | Whether the switch model runs Junos Evolved<br><br>**Default**: `false` |
| `EvpnRiType` | `*string` | Optional | EVPN routing-instance type used by this switch model |
| `Experimental` | `*bool` | Optional | Whether this switch model is marked experimental in the constants catalog<br><br>**Default**: `false` |
| `FansPluggable` | `*bool` | Optional | Whether the switch model has field-replaceable fans<br><br>**Default**: `false` |
| `HasBgp` | `*bool` | Optional | Whether the switch model supports BGP<br><br>**Default**: `false` |
| `HasEts` | `*bool` | Optional | Whether the switch model supports Enhanced Transmission Selection (ETS)<br><br>**Default**: `false` |
| `HasEvpn` | `*bool` | Optional | Whether the switch model supports EVPN<br><br>**Default**: `false` |
| `HasIrb` | `*bool` | Optional | Whether the switch model supports IRB interfaces<br><br>**Default**: `false` |
| `HasOob` | `*bool` | Optional | Optional (switch/gateway models, e.g. AOS-CX). Whether the model has a dedicated out-of-band (OOB) management port. Omitted on models without one and treated as `false` when absent |
| `HasPoeOut` | `*bool` | Optional | Whether the switch model supports PoE output<br><br>**Default**: `false` |
| `HasQosDwrr` | `*bool` | Optional | CX-only. Whether the Aruba CX switch model supports deficit weighted round robin (DWRR) QoS scheduling. `true` indicates support, `false` indicates no support. If absent, DWRR support is not advertised, consumers should not assume support. Does not describe QoS scheduling capabilities for non-CX models |
| `HasSnapshot` | `*bool` | Optional | Whether the switch model supports configuration snapshots<br><br>**Default**: `true` |
| `HasVc` | `*bool` | Optional | Whether the switch model supports Virtual Chassis<br><br>**Default**: `true` |
| `MaxSlots` | `*int` | Optional | Maximum number of line card slots for a modular switch model |
| `Model` | `*string` | Optional | Switch model identifier for this capability definition |
| `Modular` | `*bool` | Optional | Whether the switch model has modular hardware<br><br>**Default**: `false` |
| `NoShapingRate` | `*bool` | Optional | Whether the switch model omits shaping-rate support<br><br>**Default**: `false` |
| `NumberFans` | `*int` | Optional | Number of fans in the switch model |
| `OcDevice` | `*bool` | Optional | Whether this switch model is identified as an OpenConfig-managed device<br><br>**Default**: `false` |
| `OobInterface` | `*string` | Optional | Out-of-band management interface names for this switch model |
| `PacketActionDropOnly` | `*bool` | Optional | Whether packet action support is limited to drop-only behavior<br><br>**Default**: `false` |
| `Pic` | `map[string]string` | Optional | Object Key is the PIC number |
| `Skus` | `[]string` | Optional | Orderable SKUs for this switch model |
| `SubRequired` | `*string` | Optional | Subscription type required for this switch model |
| `Type` | `string` | Required, Constant, Read-only | Device Type. enum: `switch`<br><br>**Value**: `"switch"` |
| `AdditionalProperties` | `map[string]interface{}` | Optional | - |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    constDeviceSwitch := models.ConstDeviceSwitch{
        Alias:                models.ToPointer("EX4100-48P-CHAS"),
        AoscxDevice:          models.ToPointer(true),
        CxL2Only:             models.ToPointer(false),
        Defaults:             models.ToPointer(models.ConstDeviceSwitchDefault{
            Ports:                models.ToPointer("_ports6"),
        }),
        Description:          models.ToPointer("Juniper EX4100 Series"),
        Display:              models.ToPointer("EX4100-48P"),
        EvolvedOs:            models.ToPointer(false),
        EvpnRiType:           models.ToPointer("mac-vrf"),
        Experimental:         models.ToPointer(false),
        FansPluggable:        models.ToPointer(true),
        HasBgp:               models.ToPointer(true),
        HasEts:               models.ToPointer(false),
        HasEvpn:              models.ToPointer(true),
        HasIrb:               models.ToPointer(true),
        HasPoeOut:            models.ToPointer(true),
        HasSnapshot:          models.ToPointer(true),
        HasVc:                models.ToPointer(true),
        MaxSlots:             models.ToPointer(5),
        Model:                models.ToPointer("EX4100-48P"),
        Modular:              models.ToPointer(false),
        NoShapingRate:        models.ToPointer(false),
        NumberFans:           models.ToPointer(2),
        OcDevice:             models.ToPointer(true),
        OobInterface:         models.ToPointer("re0:mgmt-0, re1:mgmt-0"),
        PacketActionDropOnly: models.ToPointer(false),
        Pic:                  map[string]string{
            "0": "ge*48",
            "1": "qsfp+*4",
            "2": "sfp+*4 (uplink)",
        },
        Skus:                 []string{
            "R0X24A",
            "R0X24C",
        },
        Type:                 "switch",
        AdditionalProperties: map[string]interface{}{
            "exampleAdditionalProperty": interface{}("[key1, val1][key2, val2]"),
        },
    }

}
```

