
# Oauth Token Request Refresh Token

Rotate a refresh token for a new access token and a new refresh token. Refresh tokens are one-time-use: each refresh returns a new `refresh_token` that replaces the previous one, and the old one is invalidated. Reusing an already-rotated refresh token is treated as a compromise and revokes the entire token chain.

Each refresh re-validates the consenting user: they must still be active and must still hold at least the token's role for every scope it grants (hierarchy-aware, as at authorization time). Otherwise the refresh is rejected, the rotation chain is revoked, and the application must obtain fresh consent.

*This model accepts additional fields of type interface{}.*

## Structure

`OauthTokenRequestRefreshToken`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `ClientId` | `string` | Required | Composite `<org_id>.<token_id>` of the API token (`oauth_client_id`) |
| `GrantType` | `string` | Required, Constant | Must be `refresh_token`. enum: `refresh_token`<br><br>**Value**: `"refresh_token"` |
| `RefreshToken` | `string` | Required | The most recently issued refresh token |
| `AdditionalProperties` | `map[string]interface{}` | Optional | - |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    oauthTokenRequestRefreshToken := models.OauthTokenRequestRefreshToken{
        ClientId:             "bc411cd9-0d1b-4713-94df-eee8617758ed.7cc917df-630a-1508-1889-e18028052dde",
        GrantType:            "refresh_token",
        RefreshToken:         "refresh_token6",
        AdditionalProperties: map[string]interface{}{
            "exampleAdditionalProperty": interface{}("[key1, val1][key2, val2]"),
        },
    }

}
```

