
# Issued Client Certificates Results

Issued client certificate search results wrapper

## Structure

`IssuedClientCertificatesResults`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `End` | `*int` | Optional | End of the query time range, in epoch seconds |
| `Limit` | `*int` | Optional | Maximum number of results requested |
| `Page` | `*int` | Optional | Current page number |
| `Results` | [`[]models.IssuedClientCertificate`](../../doc/models/issued-client-certificate.md) | Optional | Issued client certificates returned by a SCEP certificate query |
| `Start` | `*int` | Optional | Start of the query time range, in epoch seconds |
| `Total` | `*int` | Optional | Number of issued client certificates matching the query |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    issuedClientCertificatesResults := models.IssuedClientCertificatesResults{
        End:                  models.ToPointer(1748314800),
        Limit:                models.ToPointer(84),
        Page:                 models.ToPointer(198),
        Results:              []models.IssuedClientCertificate{
            models.IssuedClientCertificate{
                CertProvider:         models.ToPointer("cert_provider6"),
                CommonName:           models.ToPointer("common_name4"),
                CreatedTime:          models.ToPointer(208),
                ExpireTime:           models.ToPointer(238),
            },
            models.IssuedClientCertificate{
                CertProvider:         models.ToPointer("cert_provider6"),
                CommonName:           models.ToPointer("common_name4"),
                CreatedTime:          models.ToPointer(208),
                ExpireTime:           models.ToPointer(238),
            },
            models.IssuedClientCertificate{
                CertProvider:         models.ToPointer("cert_provider6"),
                CommonName:           models.ToPointer("common_name4"),
                CreatedTime:          models.ToPointer(208),
                ExpireTime:           models.ToPointer(238),
            },
        },
        Start:                models.ToPointer(1748228400),
        Total:                models.ToPointer(1),
    }

}
```

