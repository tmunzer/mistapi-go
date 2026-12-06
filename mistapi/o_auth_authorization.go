// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package mistapi

import (
	"context"
	"github.com/apimatic/go-core-runtime/https"
	"github.com/apimatic/go-core-runtime/utilities"
	"github.com/tmunzer/mistapi-go/mistapi/errors"
	"github.com/tmunzer/mistapi-go/mistapi/models"
)

// OAuthAuthorization represents a controller struct.
type OAuthAuthorization struct {
	baseController
}

// NewOAuthAuthorization creates a new instance of OAuthAuthorization.
// It takes a baseController as a parameter and returns a pointer to the OAuthAuthorization.
func NewOAuthAuthorization(baseController baseController) *OAuthAuthorization {
	oAuthAuthorization := OAuthAuthorization{baseController: baseController}
	return &oAuthAuthorization
}

// RequestTokenOauth2 takes context, authorization, code, redirectUri as parameters and
// returns an models.ApiResponse with models.OAuthToken data and
// an error if there was an issue with the request or response.
// Create a new OAuth 2 token.
func (o *OAuthAuthorization) RequestTokenOauth2(
	ctx context.Context,
	authorization string,
	code string,
	redirectUri string,
	formParams map[string]any) (
	models.ApiResponse[models.OAuthToken],
	error) {
	req := o.prepareRequest(ctx, "POST", "/api/v1/orgs/oauth/token")

	req.BaseUrl("API Host")
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "OAuth 2 provider returned an error.", Unmarshaller: errors.NewOAuthProvider},
		"401": {Message: "OAuth 2 provider says client authentication failed.", Unmarshaller: errors.NewOAuthProvider},
	})
	req.Header("Authorization", authorization)
	req.FormParam("grant_type", "authorization_code")
	req.FormParam("code", code)
	req.FormParam("redirect_uri", redirectUri)
	req.FormParams(formParams)
	var result models.OAuthToken
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.OAuthToken](decoder)
	return models.NewApiResponse(result, resp), err
}

// RefreshTokenOauth2 takes context, authorization, refreshToken, scope as parameters and
// returns an models.ApiResponse with models.OAuthToken data and
// an error if there was an issue with the request or response.
// Obtain a new access token using a refresh token
func (o *OAuthAuthorization) RefreshTokenOauth2(
	ctx context.Context,
	authorization string,
	refreshToken string,
	scope *string,
	formParams map[string]any) (
	models.ApiResponse[models.OAuthToken],
	error) {
	req := o.prepareRequest(ctx, "POST", "/api/v1/orgs/oauth/token")

	req.BaseUrl("API Host")
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "OAuth 2 provider returned an error.", Unmarshaller: errors.NewOAuthProvider},
		"401": {Message: "OAuth 2 provider says client authentication failed.", Unmarshaller: errors.NewOAuthProvider},
	})
	req.Header("Authorization", authorization)
	req.FormParam("grant_type", "refresh_token")
	req.FormParam("refresh_token", refreshToken)
	if scope != nil {
		req.FormParam("scope", *scope)
	}
	req.FormParams(formParams)
	var result models.OAuthToken
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.OAuthToken](decoder)
	return models.NewApiResponse(result, resp), err
}
