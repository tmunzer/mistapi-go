
# Oauth Token Request

OAuth2 token request. The `grant_type` selects between exchanging an authorization code and rotating a refresh token

## Class Name

`OauthTokenRequest`

## Cases

| Type | Factory Method |
|  --- | --- |
| [`models.OauthTokenRequestAuthorizationCode`](../../../doc/models/oauth-token-request-authorization-code.md) | models.OauthTokenRequestContainer.FromOauthTokenRequestAuthorizationCode(models.OauthTokenRequestAuthorizationCode oauthTokenRequestAuthorizationCode) |
| [`models.OauthTokenRequestRefreshToken`](../../../doc/models/oauth-token-request-refresh-token.md) | models.OauthTokenRequestContainer.FromOauthTokenRequestRefreshToken(models.OauthTokenRequestRefreshToken oauthTokenRequestRefreshToken) |

## models.OauthTokenRequestAuthorizationCode

### Initialization Code

#### Example

```go
value := models.OauthTokenRequestContainer.FromOauthTokenRequestAuthorizationCode(models.OauthTokenRequestAuthorizationCode{
    ClientId:             "bc411cd9-0d1b-4713-94df-eee8617758ed.7cc917df-630a-1508-1889-e18028052dde",
    Code:                 "code4",
    CodeVerifier:         models.ToPointer("dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"),
    GrantType:            "authorization_code",
    RedirectUri:          "http://127.0.0.1:3000/callback",
})
```

## models.OauthTokenRequestRefreshToken

### Initialization Code

#### Example

```go
value := models.OauthTokenRequestContainer.FromOauthTokenRequestRefreshToken(models.OauthTokenRequestRefreshToken{
    ClientId:             "bc411cd9-0d1b-4713-94df-eee8617758ed.7cc917df-630a-1508-1889-e18028052dde",
    GrantType:            "refresh_token",
    RefreshToken:         "refresh_token8",
})
```

