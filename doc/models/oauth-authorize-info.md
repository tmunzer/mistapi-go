
# Oauth Authorize Info

Consent page data for a valid OAuth2 authorization request

## Structure

`OauthAuthorizeInfo`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `ClientName` | `*string` | Optional | Name of the API token acting as the OAuth2 client |
| `Scope` | `*string` | Optional | Scope that will be granted to the client |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    oauthAuthorizeInfo := models.OauthAuthorizeInfo{
        ClientName:           models.ToPointer("ServiceNow Integration"),
        Scope:                models.ToPointer("custom-ServiceNow Integration"),
    }

}
```

