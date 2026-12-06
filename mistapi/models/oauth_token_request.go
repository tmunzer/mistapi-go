// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"errors"
	"fmt"
)

// OauthTokenRequest represents a OauthTokenRequest struct.
// OAuth2 token request. The `grant_type` selects between exchanging an authorization code and rotating a refresh token
type OauthTokenRequest struct {
	value                                any
	isOauthTokenRequestAuthorizationCode bool
	isOauthTokenRequestRefreshToken      bool
}

// String implements the fmt.Stringer interface for OauthTokenRequest,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (o OauthTokenRequest) String() string {
	return fmt.Sprintf("%v", o.value)
}

// MarshalJSON implements the json.Marshaler interface for OauthTokenRequest.
// It customizes the JSON marshaling process for OauthTokenRequest objects.
func (o OauthTokenRequest) MarshalJSON() (
	[]byte,
	error) {
	if o.value == nil {
		return nil, errors.New("No underlying type is set. Please use any of the `models.OauthTokenRequestContainer.From*` functions to initialize the OauthTokenRequest object.")
	}
	return json.Marshal(o.toMap())
}

// toMap converts the OauthTokenRequest object to a map representation for JSON marshaling.
func (o *OauthTokenRequest) toMap() any {
	switch obj := o.value.(type) {
	case *OauthTokenRequestAuthorizationCode:
		return obj.toMap()
	case *OauthTokenRequestRefreshToken:
		return obj.toMap()
	}
	return nil
}

// UnmarshalJSON implements the json.Unmarshaler interface for OauthTokenRequest.
// It customizes the JSON unmarshaling process for OauthTokenRequest objects.
func (o *OauthTokenRequest) UnmarshalJSON(input []byte) error {
	result, err := UnmarshallOneOfWithDiscriminator(input, "grant_type",
		NewTypeHolderDiscriminator(&OauthTokenRequestAuthorizationCode{}, false, &o.isOauthTokenRequestAuthorizationCode, "authorization_code"),
		NewTypeHolderDiscriminator(&OauthTokenRequestRefreshToken{}, false, &o.isOauthTokenRequestRefreshToken, "refresh_token"),
	)

	o.value = result
	return err
}

func (o *OauthTokenRequest) AsOauthTokenRequestAuthorizationCode() (
	*OauthTokenRequestAuthorizationCode,
	bool) {
	if !o.isOauthTokenRequestAuthorizationCode {
		return nil, false
	}
	return o.value.(*OauthTokenRequestAuthorizationCode), true
}

func (o *OauthTokenRequest) AsOauthTokenRequestRefreshToken() (
	*OauthTokenRequestRefreshToken,
	bool) {
	if !o.isOauthTokenRequestRefreshToken {
		return nil, false
	}
	return o.value.(*OauthTokenRequestRefreshToken), true
}

// internalOauthTokenRequest represents a oauthTokenRequest struct.
// OAuth2 token request. The `grant_type` selects between exchanging an authorization code and rotating a refresh token
type internalOauthTokenRequest struct{}

var OauthTokenRequestContainer internalOauthTokenRequest

// The internalOauthTokenRequest instance, wrapping the provided OauthTokenRequestAuthorizationCode value.
func (o *internalOauthTokenRequest) FromOauthTokenRequestAuthorizationCode(val OauthTokenRequestAuthorizationCode) OauthTokenRequest {
	return OauthTokenRequest{value: &val}
}

// The internalOauthTokenRequest instance, wrapping the provided OauthTokenRequestRefreshToken value.
func (o *internalOauthTokenRequest) FromOauthTokenRequestRefreshToken(val OauthTokenRequestRefreshToken) OauthTokenRequest {
	return OauthTokenRequest{value: &val}
}
