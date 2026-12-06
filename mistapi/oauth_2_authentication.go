// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package mistapi

import (
	"context"
	"encoding/base64"
	"errors"
	"github.com/apimatic/go-core-runtime/https"
	"github.com/tmunzer/mistapi-go/mistapi/models"
	"net/http"
	"net/url"
	"time"
)

// Oauth2Credentials represents the credentials required for `oauth2` authentication.
type Oauth2Credentials struct {
	oAuthClientId     string
	oAuthClientSecret string
	oAuthRedirectUri  string
	oAuthToken        models.OAuthToken
}

// NewOauth2Credentials creates a new instance of Oauth2Credentials with provided parameters.
func NewOauth2Credentials(
	oAuthClientId string,
	oAuthClientSecret string,
	oAuthRedirectUri string) Oauth2Credentials {
	return Oauth2Credentials{
		oAuthClientId:     oAuthClientId,
		oAuthClientSecret: oAuthClientSecret,
		oAuthRedirectUri:  oAuthRedirectUri,
	}
}

// WithOAuthClientId sets oAuthClientId in Oauth2Credentials.
func (o Oauth2Credentials) WithOAuthClientId(oAuthClientId string) Oauth2Credentials {
	o.oAuthClientId = oAuthClientId
	return o
}

// WithOAuthClientSecret sets oAuthClientSecret in Oauth2Credentials.
func (o Oauth2Credentials) WithOAuthClientSecret(oAuthClientSecret string) Oauth2Credentials {
	o.oAuthClientSecret = oAuthClientSecret
	return o
}

// WithOAuthRedirectUri sets oAuthRedirectUri in Oauth2Credentials.
func (o Oauth2Credentials) WithOAuthRedirectUri(oAuthRedirectUri string) Oauth2Credentials {
	o.oAuthRedirectUri = oAuthRedirectUri
	return o
}

// WithOAuthToken sets oAuthToken in Oauth2Credentials.
func (o Oauth2Credentials) WithOAuthToken(oAuthToken models.OAuthToken) Oauth2Credentials {
	o.oAuthToken = oAuthToken
	return o
}

// OAuthClientId returns the oAuthClientId associated with the Oauth2Credentials.
func (o Oauth2Credentials) OAuthClientId() string {
	return o.oAuthClientId
}

// OAuthClientSecret returns the oAuthClientSecret associated with the Oauth2Credentials.
func (o Oauth2Credentials) OAuthClientSecret() string {
	return o.oAuthClientSecret
}

// OAuthRedirectUri returns the oAuthRedirectUri associated with the Oauth2Credentials.
func (o Oauth2Credentials) OAuthRedirectUri() string {
	return o.oAuthRedirectUri
}

// OAuthToken returns the oAuthToken associated with the Oauth2Credentials.
func (o Oauth2Credentials) OAuthToken() models.OAuthToken {
	return o.oAuthToken
}

// Validate function returns validation error associated with the Oauth2Credentials.
func (o Oauth2Credentials) Validate() error {
	if o.oAuthClientId == "" || o.oAuthClientSecret == "" || o.oAuthRedirectUri == "" {
		return errors.New("oauth2 : missing auth credentials -> OAuthClientId && OAuthClientSecret && OAuthRedirectUri.")
	}
	if !o.isTokenValid() {
		return errors.New("oauth2 : Client is not authorized. An OAuth token is needed to make API calls.")
	}
	if o.isTokenExpired() {
		return errors.New("oauth2 : OAuth token is expired. A valid token is needed to make API calls.")
	}
	return nil
}

// Authenticator function returns HttpInterceptor function that provides authentication for API calls.
func (o Oauth2Credentials) Authenticator() https.HttpInterceptor {
	return func(req *http.Request,
		next https.HttpCallExecutor,
	) https.HttpContext {
		req.Header.Set(https.AUTHORIZATION_HEADER, "Bearer "+o.OAuthToken().AccessToken)
		return next(req)
	}
}

// isTokenValid checks if the provided OAuthToken is valid.
func (o Oauth2Credentials) isTokenValid() bool {
	return o.OAuthToken().AccessToken != ""
}

// isTokenExpired checks if the provided OAuthToken is expired based on the expiry timestamp.
func (o Oauth2Credentials) isTokenExpired() bool {
	return *o.OAuthToken().Expiry <= int64(time.Now().Second())
}

// Oauth2Manager is a manager responsible for handling authorization related operations.
type Oauth2Manager struct {
	oauth2Credentials  Oauth2Credentials
	oAuthAuthorization OAuthAuthorization
	configuration      Configuration
}

// newOauth2Manager creates a new instance of Oauth2Manager with the given oauth2Credentials and OAuthAuthorization.
func newOauth2Manager(
	oauth2Credentials Oauth2Credentials,
	oAuthAuthorization OAuthAuthorization,
	configuration Configuration) *Oauth2Manager {
	oauth2Manager := &Oauth2Manager{
		oauth2Credentials:  oauth2Credentials,
		oAuthAuthorization: oAuthAuthorization,
		configuration:      configuration,
	}

	return oauth2Manager
}

// FetchToken fetches the token. It makes a request to the OAuthAuthorization
// to obtain the token and returns the token and any error occurred during the request.
func (o *Oauth2Manager) FetchToken(
	ctx context.Context,
	authCode string) (
	models.OAuthToken,
	error) {
	authorization := o.getEncodedString()
	redirectUri := o.oauth2Credentials.OAuthRedirectUri()
	result, err := o.oAuthAuthorization.RequestTokenOauth2(ctx, authorization, authCode, redirectUri, nil)
	if result.Data.ExpiresIn != nil && *result.Data.ExpiresIn != 0 {
		result.Data.Expiry = models.ToPointer(int64(time.Now().Second() + int(*result.Data.ExpiresIn)))
	}

	return result.Data, err
}

// getEncodedString encodes the provided credentials (OAuthClientId and OAuthClientSecret) to a Basic Auth string.
func (o *Oauth2Manager) getEncodedString() string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(o.oauth2Credentials.OAuthClientId()+":"+o.oauth2Credentials.OAuthClientSecret()))
}

// BuildAuthorizationURL creates an authorization URL for users to be redirected.
func (o *Oauth2Manager) BuildAuthorizationURL(state *string) string {
	req := http.Request{}
	url, err := url.Parse(getBaseUri(Server("API Host"), o.configuration) + "/api/v1/orgs/oauth/authorize")
	if err != nil {
		return ""
	}
	req.URL = url
	https.AddQuery(&req, "response_type", "code")
	https.AddQuery(&req, "client_id", o.oauth2Credentials.OAuthClientId())
	https.AddQuery(&req, "redirect_uri", o.oauth2Credentials.OAuthRedirectUri())
	if state != nil {
		https.AddQuery(&req, "state", *state)
	}
	return req.URL.String()
}

// RefreshToken refreshes the OAuthToken using the provided refresh token.
func (o *Oauth2Manager) RefreshToken(ctx context.Context) (
	models.OAuthToken,
	error) {
	if !o.oauth2Credentials.isTokenValid() {
		return models.OAuthToken{}, errors.New("oauth2 : Client is not authorized. An OAuth token is needed to make API calls.")
	}
	authorization := o.getEncodedString()
	refreshToken := ""
	if token := o.oauth2Credentials.OAuthToken().RefreshToken; token != nil {
		refreshToken = *token
	}
	if refreshToken != "" {
		return models.OAuthToken{}, errors.New("oauth2 : Refresh token is invalid. A valid refresh token is needed to make API calls.")
	}
	result, err := o.oAuthAuthorization.RefreshTokenOauth2(ctx, authorization, refreshToken, nil, nil)

	if result.Data.ExpiresIn != nil && *result.Data.ExpiresIn != 0 {
		result.Data.Expiry = models.ToPointer(int64(time.Now().Second() + int(*result.Data.ExpiresIn)))
	}

	return result.Data, err
}

// OAuthTokenIsExpired checks the expiry of OAuth Token.
func (o *Oauth2Manager) OAuthTokenIsExpired() bool {
	return o.oauth2Credentials.isTokenExpired()
}
