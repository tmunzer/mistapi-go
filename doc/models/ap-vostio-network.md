
# Ap Vostio Network

Vostio network (building) broker and mTLS credential

## Structure

`ApVostioNetwork`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `BrokerEndpoint` | `*string` | Optional | Vostio MQTT broker endpoint |
| `ClientCert` | `*string` | Optional | Network certificate (mTLS client certificate) |
| `ClientKey` | `*string` | Optional | Network key (mTLS client key). Secret, write-only |
| `Name` | `*string` | Optional | Human label for the building/network |
| `Port` | `*int` | Optional | MQTT/mTLS broker port |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    apVostioNetwork := models.ApVostioNetwork{
        BrokerEndpoint:       models.ToPointer("iot.eu.vostio.api.assaabloy.com"),
        ClientCert:           models.ToPointer("-----BEGIN CERTIFICATE-----\n..."),
        ClientKey:            models.ToPointer("-----BEGIN PRIVATE KEY-----\n..."),
        Name:                 models.ToPointer("bldg-A"),
        Port:                 models.ToPointer(8883),
    }

}
```

