# Orgs O Auth 2

```go
orgsOAuth2 := client.OrgsOAuth2()
```

## Class Name

`OrgsOAuth2`

## Methods

* [Exchange Oauth Token](../../doc/controllers/orgs-o-auth-2.md#exchange-oauth-token)
* [Get Oauth Authorization](../../doc/controllers/orgs-o-auth-2.md#get-oauth-authorization)
* [Grant Oauth Authorization](../../doc/controllers/orgs-o-auth-2.md#grant-oauth-authorization)


# Exchange Oauth Token

Exchange an authorization code for an access token and a refresh token (`grant_type`==`authorization_code`), or rotate a refresh token for a new access token and a new refresh token (`grant_type`==`refresh_token`). Called server-to-server by the third-party application.

Refresh tokens are one-time-use: each refresh returns a new `refresh_token` and invalidates the previous one. Reusing an already-rotated refresh token is treated as a compromise and revokes the entire token chain.

Disabling `oauth_enabled` on the API token, or deleting the token, immediately revokes all outstanding refresh tokens. Each refresh re-validates the consenting user (still active, still holding at least the token's role for every scope it grants); otherwise the refresh is rejected and the application must obtain fresh consent.

Access tokens are stateless and remain valid until they expire (bounded by `oauth_ttl`, default 1 hour), so a revoked user loses access within one access-token lifetime.

To use the access token, pass it as a Bearer token: `Authorization: Bearer <access_token>`. It carries the privileges configured on the API token, constrained to what the consenting user has.

:information_source: **Note** This endpoint does not require authentication.

```go
ExchangeOauthToken(
    ctx context.Context,
    body *models.OauthTokenRequest) (
    models.ApiResponse[models.OauthTokenResponse],
    error)
```

## Parameters

| Parameter | Type | Tags | Description |
|  --- | --- | --- | --- |
| `body` | [`*models.OauthTokenRequest`](../../doc/models/containers/oauth-token-request.md) | Body, Optional | OAuth2 token request. The `grant_type` selects between exchanging an authorization code and rotating a refresh token |

## Response Type

**200**: OK

This method returns an [`ApiResponse`](../../doc/api-response.md) instance. The `Data` property of this instance returns the response data which is of type [models.OauthTokenResponse](../../doc/models/oauth-token-response.md).

## Example Usage

```go
ctx := context.Background()

body := models.OauthTokenRequestContainer.FromOauthTokenRequestAuthorizationCode(models.OauthTokenRequestAuthorizationCode{
    ClientId:             "bc411cd9-0d1b-4713-94df-eee8617758ed.7cc917df-630a-1508-1889-e18028052dde",
    Code:                 "7d1b2f4e9a",
    CodeVerifier:         models.ToPointer("dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"),
    GrantType:            "authorization_code",
    RedirectUri:          "http://127.0.0.1:3000/callback",
})

apiResponse, err := orgsOAuth2.ExchangeOauthToken(ctx, &body)
if err != nil {
    switch typedErr := err.(type) {
        case *errors.ResponseHttp400:
            log.Fatalln("ResponseHttp400Exception: ", typedErr)
        case *errors.ResponseHttp401:
            log.Fatalln("ResponseHttp401Exception: ", typedErr)
        case *errors.ResponseHttp403:
            log.Fatalln("ResponseHttp403Exception: ", typedErr)
        case *errors.ResponseHttp404:
            log.Fatalln("ResponseHttp404Exception: ", typedErr)
        case *errors.ResponseHttp429:
            log.Fatalln("ResponseHttp429Exception: ", typedErr)
        default:
            log.Fatalln(err)
    }
} else {
    // Printing the result and response
    fmt.Println(apiResponse.Data)
    fmt.Println(apiResponse.Response.StatusCode)
}
```

## Example Response *(as JSON)*

```json
{
  "access_token": "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJleGFtcGxlIn0.c2lnbmF0dXJl",
  "expires_in": 3600,
  "refresh_token": "2c1f7a4e9b8d4f0a9e6d",
  "scope": "custom-ServiceNow Integration",
  "token_type": "bearer"
}
```

## Errors

| HTTP Status Code | Error Description | Exception Class |
|  --- | --- | --- |
| 400 | Bad Syntax | [`ResponseHttp400Exception`](../../doc/models/response-http-400-exception.md) |
| 401 | Unauthorized | [`ResponseHttp401Exception`](../../doc/models/response-http-401-exception.md) |
| 403 | Permission Denied | [`ResponseHttp403Exception`](../../doc/models/response-http-403-exception.md) |
| 404 | Not found. The API endpoint doesn’t exist or resource doesn’ t exist | [`ResponseHttp404Exception`](../../doc/models/response-http-404-exception.md) |
| 429 | Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold | [`ResponseHttp429Exception`](../../doc/models/response-http-429-exception.md) |


# Get Oauth Authorization

Validate an OAuth2 authorization code request and return the consent page data. The third-party application redirects the user's browser here.

The `client_id` is the composite `<org_id>.<token_id>` returned as `oauth_client_id` by the [Org API Token](../../doc/controllers/orgs-api-tokens.md#get-org-api-token) endpoints. The API token must have `oauth_enabled` set.

If the user is not authenticated, a `401` is returned with an `authorize_url` to resume the flow after login.

```go
GetOauthAuthorization(
    ctx context.Context,
    clientId string,
    redirectUri string,
    responseType models.ResponseTypeEnum,
    state string,
    codeChallenge *string,
    codeChallengeMethod *models.CodeChallengeMethodEnum) (
    models.ApiResponse[models.OauthAuthorizeInfo],
    error)
```

## Authentication

This endpoint requires [csrfToken](../../doc/auth/custom-header-signature-1.md)

## Parameters

| Parameter | Type | Tags | Description |
|  --- | --- | --- | --- |
| `clientId` | `string` | Query, Required | Composite `<org_id>.<token_id>` of the API token (`oauth_client_id`) |
| `redirectUri` | `string` | Query, Required | Must exactly match one of the registered `oauth_redirect_uris` of the API token, or be the loopback URL `http://127.0.0.1[:port]` |
| `responseType` | [`models.ResponseTypeEnum`](../../doc/models/response-type-enum.md) | Query, Required | Must be `code`. enum: `code` |
| `state` | `string` | Query, Required | Opaque value returned unchanged to the client |
| `codeChallenge` | `*string` | Query, Optional | Required for a loopback redirect or when the client has `oauth_pkce_required` set. BASE64URL(SHA256(code_verifier)) |
| `codeChallengeMethod` | [`*models.CodeChallengeMethodEnum`](../../doc/models/code-challenge-method-enum.md) | Query, Optional | Required with `code_challenge`. Must be `S256`. enum: `S256` |

## Response Type

**200**: OK - the authorization request is valid and the user is authenticated

This method returns an [`ApiResponse`](../../doc/api-response.md) instance. The `Data` property of this instance returns the response data which is of type [models.OauthAuthorizeInfo](../../doc/models/oauth-authorize-info.md).

## Example Usage

```go
ctx := context.Background()

clientId := "bc411cd9-0d1b-4713-94df-eee8617758ed.7cc917df-630a-1508-1889-e18028052dde"

redirectUri := "http://127.0.0.1:3000/callback"

responseType := models.ResponseTypeEnum_CODE

state := "abc123"

codeChallenge := "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"

apiResponse, err := orgsOAuth2.GetOauthAuthorization(ctx, clientId, redirectUri, responseType, state, &codeChallenge, nil)
if err != nil {
    switch typedErr := err.(type) {
        case *errors.ResponseHttp400:
            log.Fatalln("ResponseHttp400Exception: ", typedErr)
        case *errors.OauthLoginRequired:
            log.Fatalln("OauthLoginRequiredException: ", typedErr)
        case *errors.ResponseHttp403:
            log.Fatalln("ResponseHttp403Exception: ", typedErr)
        case *errors.ResponseHttp404:
            log.Fatalln("ResponseHttp404Exception: ", typedErr)
        case *errors.ResponseHttp429:
            log.Fatalln("ResponseHttp429Exception: ", typedErr)
        default:
            log.Fatalln(err)
    }
} else {
    // Printing the result and response
    fmt.Println(apiResponse.Data)
    fmt.Println(apiResponse.Response.StatusCode)
}
```

## Example Response *(as JSON)*

```json
{
  "client_name": "ServiceNow Integration",
  "scope": "custom-ServiceNow Integration"
}
```

## Errors

| HTTP Status Code | Error Description | Exception Class |
|  --- | --- | --- |
| 400 | Bad Syntax | [`ResponseHttp400Exception`](../../doc/models/response-http-400-exception.md) |
| 401 | Unauthorized - the user is not authenticated | [`OauthLoginRequiredException`](../../doc/models/oauth-login-required-exception.md) |
| 403 | Permission Denied | [`ResponseHttp403Exception`](../../doc/models/response-http-403-exception.md) |
| 404 | Not found. The API endpoint doesn’t exist or resource doesn’ t exist | [`ResponseHttp404Exception`](../../doc/models/response-http-404-exception.md) |
| 429 | Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold | [`ResponseHttp429Exception`](../../doc/models/response-http-429-exception.md) |


# Grant Oauth Authorization

The user has consented. Generate a single-use authorization code (valid for 60 seconds) and redirect the user to the client `redirect_uri` with `code` and `state` query parameters.

**Privilege coverage**

To prevent privilege escalation, the consenting user must hold **at least** the role the API token grants for every scope the token covers. Otherwise the request is rejected with a `400` and `{"detail": "access_denied: insufficient privileges to authorize this application"}`.

Coverage is hierarchy-aware, mirroring the runtime API permission model: a role at a higher scope covers the scopes beneath it (e.g. an org admin can authorize a site-scoped token, and an MSP admin can authorize an org-scoped token). A user with only a lower-scope privilege cannot authorize a token scoped above it.

```go
GrantOauthAuthorization(
    ctx context.Context,
    body *models.OauthAuthorizeGrant) (
    http.Response,
    error)
```

## Authentication

This endpoint requires [csrfToken](../../doc/auth/custom-header-signature-1.md)

## Parameters

| Parameter | Type | Tags | Description |
|  --- | --- | --- | --- |
| `body` | [`*models.OauthAuthorizeGrant`](../../doc/models/oauth-authorize-grant.md) | Body, Optional | Request Body |

## Response Type

**200**

This method returns an [`ApiResponse`](../../doc/api-response.md) instance.

## Example Usage

```go
ctx := context.Background()

body := models.OauthAuthorizeGrant{
    ClientId:             "bc411cd9-0d1b-4713-94df-eee8617758ed.7cc917df-630a-1508-1889-e18028052dde",
    CodeChallenge:        models.ToPointer("E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"),
    RedirectUri:          "http://127.0.0.1:3000/callback",
    State:                "abc123",
}

resp, err := orgsOAuth2.GrantOauthAuthorization(ctx, &body)
if err != nil {
    switch typedErr := err.(type) {
        case *errors.ResponseHttp400:
            log.Fatalln("ResponseHttp400Exception: ", typedErr)
        case *errors.ResponseHttp401:
            log.Fatalln("ResponseHttp401Exception: ", typedErr)
        case *errors.ResponseHttp403:
            log.Fatalln("ResponseHttp403Exception: ", typedErr)
        case *errors.ResponseHttp404:
            log.Fatalln("ResponseHttp404Exception: ", typedErr)
        case *errors.ResponseHttp429:
            log.Fatalln("ResponseHttp429Exception: ", typedErr)
        default:
            log.Fatalln(err)
    }
} else {
    fmt.Println(resp.StatusCode)
}
```

## Errors

| HTTP Status Code | Error Description | Exception Class |
|  --- | --- | --- |
| 400 | Bad Syntax | [`ResponseHttp400Exception`](../../doc/models/response-http-400-exception.md) |
| 401 | Unauthorized | [`ResponseHttp401Exception`](../../doc/models/response-http-401-exception.md) |
| 403 | Permission Denied | [`ResponseHttp403Exception`](../../doc/models/response-http-403-exception.md) |
| 404 | Not found. The API endpoint doesn’t exist or resource doesn’ t exist | [`ResponseHttp404Exception`](../../doc/models/response-http-404-exception.md) |
| 429 | Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold | [`ResponseHttp429Exception`](../../doc/models/response-http-429-exception.md) |

