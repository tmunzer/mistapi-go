
# Ap Vostio

Vostio (ASSA ABLOY) ZigBee networks. Only relevant when `zigbee_config.type`==`vostio`. After registering a network/building in the ASSA ABLOY Vostio portal, the admin provides its netId, broker and Network (mTLS) credential here, one entry per building

## Structure

`ApVostio`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `Networks` | [`map[string]models.ApVostioNetwork`](../../doc/models/ap-vostio-network.md) | Optional | Property key is the network_id (netId, Vostio network/building id) |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    apVostio := models.ApVostio{
        Networks:             map[string]models.ApVostioNetwork{
            "key0": models.ApVostioNetwork{
                BrokerEndpoint:       models.ToPointer("broker_endpoint2"),
                ClientCert:           models.ToPointer("client_cert8"),
                ClientKey:            models.ToPointer("client_key4"),
                Name:                 models.ToPointer("name8"),
                Port:                 models.ToPointer(156),
            },
            "key1": models.ApVostioNetwork{
                BrokerEndpoint:       models.ToPointer("broker_endpoint2"),
                ClientCert:           models.ToPointer("client_cert8"),
                ClientKey:            models.ToPointer("client_key4"),
                Name:                 models.ToPointer("name8"),
                Port:                 models.ToPointer(156),
            },
            "key2": models.ApVostioNetwork{
                BrokerEndpoint:       models.ToPointer("broker_endpoint2"),
                ClientCert:           models.ToPointer("client_cert8"),
                ClientKey:            models.ToPointer("client_key4"),
                Name:                 models.ToPointer("name8"),
                Port:                 models.ToPointer(156),
            },
        },
    }

}
```

