// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package mistapi

import (
	"context"
	"github.com/apimatic/go-core-runtime/https"
	"github.com/apimatic/go-core-runtime/utilities"
	"github.com/tmunzer/mistapi-go/mistapi/errors"
	"github.com/tmunzer/mistapi-go/mistapi/models"
	"net/http"
)

// OrgsOAuth2 represents a controller struct.
type OrgsOAuth2 struct {
	baseController
}

// NewOrgsOAuth2 creates a new instance of OrgsOAuth2.
// It takes a baseController as a parameter and returns a pointer to the OrgsOAuth2.
func NewOrgsOAuth2(baseController baseController) *OrgsOAuth2 {
	orgsOAuth2 := OrgsOAuth2{baseController: baseController}
	return &orgsOAuth2
}

// GetOauthAuthorization takes context, clientId, redirectUri, responseType, state, codeChallenge, codeChallengeMethod as parameters and
// returns an models.ApiResponse with models.OauthAuthorizeInfo data and
// an error if there was an issue with the request or response.
// Validate an OAuth2 authorization code request and return the consent page data. The third-party application redirects the user's browser here.
// The `client_id` is the composite `<org_id>.<token_id>` returned as `oauth_client_id` by the [Org API Token]($e/Orgs%20API%20Tokens/getOrgApiToken) endpoints. The API token must have `oauth_enabled` set.
// If the user is not authenticated, a `401` is returned with an `authorize_url` to resume the flow after login.
func (o *OrgsOAuth2) GetOauthAuthorization(
	ctx context.Context,
	clientId string,
	redirectUri string,
	responseType models.ResponseTypeEnum,
	state string,
	codeChallenge *string,
	codeChallengeMethod *models.CodeChallengeMethodEnum) (
	models.ApiResponse[models.OauthAuthorizeInfo],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/oauth/authorize")

	req.Authenticate(NewAuth("csrfToken"))
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "Bad Syntax", Unmarshaller: errors.NewResponseHttp400},
		"401": {Message: "Unauthorized - the user is not authenticated", Unmarshaller: errors.NewOauthLoginRequired},
		"403": {Message: "Permission Denied", Unmarshaller: errors.NewResponseHttp403},
		"404": {Message: "Not found. The API endpoint doesn’t exist or resource doesn’ t exist", Unmarshaller: errors.NewResponseHttp404},
		"429": {Message: "Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold", Unmarshaller: errors.NewResponseHttp429},
	})
	req.QueryParam("client_id", clientId)
	req.QueryParam("redirect_uri", redirectUri)
	req.QueryParam("response_type", responseType)
	req.QueryParam("state", state)
	if codeChallenge != nil {
		req.QueryParam("code_challenge", *codeChallenge)
	}
	if codeChallengeMethod != nil {
		req.QueryParam("code_challenge_method", *codeChallengeMethod)
	}
	var result models.OauthAuthorizeInfo
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.OauthAuthorizeInfo](decoder)
	return models.NewApiResponse(result, resp), err
}

// GrantOauthAuthorization takes context, body as parameters and
// returns an *Response and
// an error if there was an issue with the request or response.
// The user has consented. Generate a single-use authorization code (valid for 60 seconds) and redirect the user to the client `redirect_uri` with `code` and `state` query parameters.
// **Privilege coverage**
// To prevent privilege escalation, the consenting user must hold **at least** the role the API token grants for every scope the token covers. Otherwise the request is rejected with a `400` and `{"detail": "access_denied: insufficient privileges to authorize this application"}`.
// Coverage is hierarchy-aware, mirroring the runtime API permission model: a role at a higher scope covers the scopes beneath it (e.g. an org admin can authorize a site-scoped token, and an MSP admin can authorize an org-scoped token). A user with only a lower-scope privilege cannot authorize a token scoped above it.
func (o *OrgsOAuth2) GrantOauthAuthorization(
	ctx context.Context,
	body *models.OauthAuthorizeGrant) (
	*http.Response,
	error) {
	req := o.prepareRequest(ctx, "POST", "/api/v1/orgs/oauth/authorize")

	req.Authenticate(NewAuth("csrfToken"))
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "Bad Syntax", Unmarshaller: errors.NewResponseHttp400},
		"401": {Message: "Unauthorized", Unmarshaller: errors.NewResponseHttp401},
		"403": {Message: "Permission Denied", Unmarshaller: errors.NewResponseHttp403},
		"404": {Message: "Not found. The API endpoint doesn’t exist or resource doesn’ t exist", Unmarshaller: errors.NewResponseHttp404},
		"429": {Message: "Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold", Unmarshaller: errors.NewResponseHttp429},
	})
	req.Header("Content-Type", "application/json")
	if body != nil {
		req.Json(body)
	}
	httpCtx, err := req.Call()
	if err != nil {
		return httpCtx.Response, err
	}
	return httpCtx.Response, err
}

// ExchangeOauthToken takes context, body as parameters and
// returns an models.ApiResponse with models.OauthTokenResponse data and
// an error if there was an issue with the request or response.
// Exchange an authorization code for an access token and a refresh token (`grant_type`==`authorization_code`), or rotate a refresh token for a new access token and a new refresh token (`grant_type`==`refresh_token`). Called server-to-server by the third-party application.
// Refresh tokens are one-time-use: each refresh returns a new `refresh_token` and invalidates the previous one. Reusing an already-rotated refresh token is treated as a compromise and revokes the entire token chain.
// Disabling `oauth_enabled` on the API token, or deleting the token, immediately revokes all outstanding refresh tokens. Each refresh re-validates the consenting user (still active, still holding at least the token's role for every scope it grants); otherwise the refresh is rejected and the application must obtain fresh consent.
// Access tokens are stateless and remain valid until they expire (bounded by `oauth_ttl`, default 1 hour), so a revoked user loses access within one access-token lifetime.
// To use the access token, pass it as a Bearer token: `Authorization: Bearer <access_token>`. It carries the privileges configured on the API token, constrained to what the consenting user has.
func (o *OrgsOAuth2) ExchangeOauthToken(
	ctx context.Context,
	body *models.OauthTokenRequest) (
	models.ApiResponse[models.OauthTokenResponse],
	error) {
	req := o.prepareRequest(ctx, "POST", "/api/v1/orgs/oauth/token")

	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "Bad Syntax", Unmarshaller: errors.NewResponseHttp400},
		"401": {Message: "Unauthorized", Unmarshaller: errors.NewResponseHttp401},
		"403": {Message: "Permission Denied", Unmarshaller: errors.NewResponseHttp403},
		"404": {Message: "Not found. The API endpoint doesn’t exist or resource doesn’ t exist", Unmarshaller: errors.NewResponseHttp404},
		"429": {Message: "Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold", Unmarshaller: errors.NewResponseHttp429},
	})
	req.Header("Content-Type", "application/json")
	if body != nil {
		req.Json(body)
	}
	var result models.OauthTokenResponse
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.OauthTokenResponse](decoder)
	return models.NewApiResponse(result, resp), err
}
