
# Oauth Token Request Authorization Code

Exchange an authorization code for an access token and a refresh token. Called server-to-server by the third-party application

*This model accepts additional fields of type interface{}.*

## Structure

`OauthTokenRequestAuthorizationCode`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `ClientId` | `string` | Required | Composite `<org_id>.<token_id>` of the API token (`oauth_client_id`) |
| `ClientSecret` | `*string` | Optional | Required if PKCE was not used. The `key` of the API token |
| `Code` | `string` | Required | Authorization code received from the authorize step |
| `CodeVerifier` | `*string` | Optional | Required if PKCE was used. The original random verifier string |
| `GrantType` | `string` | Required, Constant | Must be `authorization_code`. enum: `authorization_code`<br><br>**Value**: `"authorization_code"` |
| `RedirectUri` | `string` | Required | Must match the `redirect_uri` used at the authorize step |
| `AdditionalProperties` | `map[string]interface{}` | Optional | - |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    oauthTokenRequestAuthorizationCode := models.OauthTokenRequestAuthorizationCode{
        ClientId:             "bc411cd9-0d1b-4713-94df-eee8617758ed.7cc917df-630a-1508-1889-e18028052dde",
        ClientSecret:         models.ToPointer("client_secret6"),
        Code:                 "code6",
        CodeVerifier:         models.ToPointer("dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"),
        GrantType:            "authorization_code",
        RedirectUri:          "http://127.0.0.1:3000/callback",
        AdditionalProperties: map[string]interface{}{
            "exampleAdditionalProperty": interface{}("[key1, val1][key2, val2]"),
        },
    }

}
```

