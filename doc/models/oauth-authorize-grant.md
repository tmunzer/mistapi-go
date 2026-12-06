
# Oauth Authorize Grant

Consent granted by the user for an OAuth2 authorization request. The user must hold at least the role the API token grants for every scope it covers (hierarchy-aware, e.g. an org admin can authorize a site-scoped token and an MSP admin can authorize an org-scoped token)

## Structure

`OauthAuthorizeGrant`

## Fields

| Name | Type | Tags | Description |
|  --- | --- | --- | --- |
| `ClientId` | `string` | Required | Composite `<org_id>.<token_id>` of the API token (`oauth_client_id`) |
| `CodeChallenge` | `*string` | Optional | Required for a loopback redirect or when the client has `oauth_pkce_required` set. BASE64URL(SHA256(code_verifier)) |
| `RedirectUri` | `string` | Required | Must exactly match one of the registered `oauth_redirect_uris` of the API token, or be the loopback URL `http://127.0.0.1[:port]` |
| `State` | `string` | Required | Opaque value returned unchanged to the client |

## Example

```go
package main

import (
    "mistapi/models"
)

func main() {
    oauthAuthorizeGrant := models.OauthAuthorizeGrant{
        ClientId:             "bc411cd9-0d1b-4713-94df-eee8617758ed.7cc917df-630a-1508-1889-e18028052dde",
        CodeChallenge:        models.ToPointer("E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"),
        RedirectUri:          "http://127.0.0.1:3000/callback",
        State:                "abc123",
    }

}
```

