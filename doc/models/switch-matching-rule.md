
# Switch Matching Rule

Property key defines the type of matching, value is the string to match. e.g:

* `match_name[0:3]`: switch name must match the first 3 letters of the property value
* `match_name[2:6]`: switch name must match the property value from the 2nd to the 6th letter
* `match_model[0-8]`: switch model must match the first 8 letters of the property value
* `match_role`: switch role must match the property value

*This model accepts additional fields of type string.*

## Structure

`SwitchMatchingRule`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `AdditionalConfigCmds` | `[]string` | Optional | additional CLI commands to append to the generated Junos config. **Note**: no check is done |
| `AoscxInternalVlanRange` | `*string` | Optional | AOS-CX only. VLAN IDs reserved for routed-only ports/L3 LAGs; set when no range exists or to avoid data-VLAN conflicts. Format `N-M` (empty string means unset) with 2 <= N < M <= 4094 (M <= 4090 for 10000). Inclusive range size limits: at most 256 IDs for 8320, and at most 1280 IDs for 8325/8325H/10000. When unset/invalid, 6200 silently emits `4041-4094`; the `4041-4094` defaults of 8320/8325/8325H and `4019-4090` of 10000 are factory-only<br><br>**Constraints**: *Pattern*: `^(\d{1,4}-\d{1,4})?$` |
| `DefaultPortUsage` | `*string` | Optional | Port usage to assign to switch ports without any port usage assigned. Default: `default` to preserve default behavior<br><br>**Default**: `"default"` |
| `IpConfig` | [`*models.SwitchMatchingRuleIpConfig`](../../doc/models/switch-matching-rule-ip-config.md) | Optional | In-Band Management interface configuration |
| `Name` | `*string` | Optional | Rule name. WARNING: the name `default` is reserved and can only be used for the last rule in the list<br><br>**Constraints**: *Minimum Length*: `1`, *Maximum Length*: `32` |
| `OobIpConfig` | [`*models.SwitchMatchingRuleOobIpConfig`](../../doc/models/switch-matching-rule-oob-ip-config.md) | Optional | Out-of-Band Management interface configuration |
| `PortConfig` | [`map[string]models.JunosPortConfig`](../../doc/models/junos-port-config.md) | Optional | Property key is the port name or range (e.g. "ge-0/0/0-10") |
| `PortMirroring` | [`map[string]models.SwitchPortMirroringProperty`](../../doc/models/switch-port-mirroring-property.md) | Optional | Property key is the port mirroring instance name. `port_mirroring` can be added under device/site settings. It takes interface and ports as input for ingress, interface as input for egress and can take interface and port as output. A maximum 4 mirroring ports is allowed |
| `StpConfig` | [`*models.SwitchStpConfig`](../../doc/models/switch-stp-config.md) | Optional | Switch spanning-tree protocol configuration |
| `SwitchMgmt` | [`*models.SwitchMgmt`](../../doc/models/switch-mgmt.md) | Optional | Switch management-plane access and proxy settings |
| `AdditionalProperties` | `map[string]string` | Optional | - |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    switchMatchingRule := models.SwitchMatchingRule{
        AdditionalProperties:   map[string]string{
            "match_model": "EX4300",
            "match_name[0:3]": "abc",
        },
    }

}
```

