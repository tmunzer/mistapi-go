
# Gateway Matching Rule

Gateway matching rule that applies settings when its match keys select a gateway

*This model accepts additional fields of type string.*

## Structure

`GatewayMatchingRule`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `AdditionalConfigCmds` | `[]string` | Optional | additional CLI commands to append to the generated Junos config. **Note**: no check is done |
| `IpConfigs` | [`map[string]models.GatewayIpConfigProperty`](../../doc/models/gateway-ip-config-property.md) | Optional | Property key is the network name |
| `MatchNode` | [`*models.HaClusterNodeEnum`](../../doc/models/ha-cluster-node-enum.md) | Optional | HA cluster node selector. enum: `node0`, `node1` |
| `Name` | `*string` | Optional | Display name for the gateway matching rule |
| `PortConfig` | [`map[string]models.GatewayPortConfig`](../../doc/models/gateway-port-config.md) | Optional | Property key is the port(s) name or range (e.g. "ge-0/0/0-10"). |
| `AdditionalProperties` | `map[string]string` | Optional | Property key defines the type of matching. e.g: `match_name[0:3]`, `match_model[0-6]` or `match_role` |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    gatewayMatchingRule := models.GatewayMatchingRule{
        AdditionalConfigCmds: []string{
            "additional_config_cmds2",
            "additional_config_cmds1",
            "additional_config_cmds0",
        },
        IpConfigs:            map[string]models.GatewayIpConfigProperty{
            "key0": models.GatewayIpConfigProperty{
                Ip:                   models.ToPointer("ip6"),
                Ip6:                  models.ToPointer("ip62"),
                Netmask:              models.ToPointer("netmask2"),
                Netmask6:             models.ToPointer("netmask68"),
                SecondaryIps:         []string{
                    "secondary_ips0",
                },
            },
            "key1": models.GatewayIpConfigProperty{
                Ip:                   models.ToPointer("ip6"),
                Ip6:                  models.ToPointer("ip62"),
                Netmask:              models.ToPointer("netmask2"),
                Netmask6:             models.ToPointer("netmask68"),
                SecondaryIps:         []string{
                    "secondary_ips0",
                },
            },
            "key2": models.GatewayIpConfigProperty{
                Ip:                   models.ToPointer("ip6"),
                Ip6:                  models.ToPointer("ip62"),
                Netmask:              models.ToPointer("netmask2"),
                Netmask6:             models.ToPointer("netmask68"),
                SecondaryIps:         []string{
                    "secondary_ips0",
                },
            },
        },
        MatchNode:            models.ToPointer(models.HaClusterNodeEnum_NODE0),
        Name:                 models.ToPointer("name8"),
        PortConfig:           map[string]models.GatewayPortConfig{
            "key0": models.GatewayPortConfig{
                AeDisableLacp:          models.ToPointer(false),
                AeIdx:                  models.NewOptional(models.ToPointer("ae_idx8")),
                AeLacpForceUp:          models.ToPointer(false),
                Aggregated:             models.ToPointer(false),
                Critical:               models.ToPointer(false),
                Usage:                  models.GatewayPortUsageEnum_HADATA,
            },
        },
        AdditionalProperties: map[string]string{
            "exampleAdditionalProperty": "gateway_matching_rule_additionalProperties8",
        },
    }

}
```

