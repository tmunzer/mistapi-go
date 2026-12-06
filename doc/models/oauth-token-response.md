
# Oauth Token Response

OAuth2 access token response

## Structure

`OauthTokenResponse`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `AccessToken` | `string` | Required | Short-lived JWT access token. Use it in the Authorization header as Bearer <access_token> |
| `ExpiresIn` | `int` | Required | Access token lifetime in seconds (see `oauth_ttl` on the API token) |
| `RefreshToken` | `string` | Required | One-time-use refresh token that replaces the previous one |
| `Scope` | `string` | Required | Scope granted to the access token |
| `TokenType` | `string` | Required, Constant | Token type. enum: `bearer`<br><br>**Value**: `"bearer"` |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    oauthTokenResponse := models.OauthTokenResponse{
        AccessToken:          "access_token2",
        ExpiresIn:            3600,
        RefreshToken:         "refresh_token4",
        Scope:                "custom-ServiceNow Integration",
        TokenType:            "bearer",
    }

}
```

