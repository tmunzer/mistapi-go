// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// OauthTokenResponse represents a OauthTokenResponse struct.
// OAuth2 access token response
type OauthTokenResponse struct {
	// Short-lived JWT access token. Use it in the Authorization header as Bearer <access_token>
	AccessToken string `json:"access_token"`
	// Access token lifetime in seconds (see `oauth_ttl` on the API token)
	ExpiresIn int `json:"expires_in"`
	// One-time-use refresh token that replaces the previous one
	RefreshToken string `json:"refresh_token"`
	// Scope granted to the access token
	Scope string `json:"scope"`
	// Token type. enum: `bearer`
	TokenType            string                 `json:"token_type"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for OauthTokenResponse,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (o OauthTokenResponse) String() string {
	return fmt.Sprintf(
		"OauthTokenResponse[AccessToken=%v, ExpiresIn=%v, RefreshToken=%v, Scope=%v, TokenType=%v, AdditionalProperties=%v]",
		o.AccessToken, o.ExpiresIn, o.RefreshToken, o.Scope, o.TokenType, o.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for OauthTokenResponse.
// It customizes the JSON marshaling process for OauthTokenResponse objects.
func (o OauthTokenResponse) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(o.AdditionalProperties,
		"access_token", "expires_in", "refresh_token", "scope", "token_type"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(o.toMap())
}

// toMap converts the OauthTokenResponse object to a map representation for JSON marshaling.
func (o OauthTokenResponse) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, o.AdditionalProperties)
	structMap["access_token"] = o.AccessToken
	structMap["expires_in"] = o.ExpiresIn
	structMap["refresh_token"] = o.RefreshToken
	structMap["scope"] = o.Scope
	structMap["token_type"] = o.TokenType
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for OauthTokenResponse.
// It customizes the JSON unmarshaling process for OauthTokenResponse objects.
func (o *OauthTokenResponse) UnmarshalJSON(input []byte) error {
	var temp tempOauthTokenResponse
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	err = temp.validate()
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "access_token", "expires_in", "refresh_token", "scope", "token_type")
	if err != nil {
		return err
	}
	o.AdditionalProperties = additionalProperties

	o.AccessToken = *temp.AccessToken
	o.ExpiresIn = *temp.ExpiresIn
	o.RefreshToken = *temp.RefreshToken
	o.Scope = *temp.Scope
	o.TokenType = *temp.TokenType
	return nil
}

// tempOauthTokenResponse is a temporary struct used for validating the fields of OauthTokenResponse.
type tempOauthTokenResponse struct {
	AccessToken  *string `json:"access_token"`
	ExpiresIn    *int    `json:"expires_in"`
	RefreshToken *string `json:"refresh_token"`
	Scope        *string `json:"scope"`
	TokenType    *string `json:"token_type"`
}

func (o *tempOauthTokenResponse) validate() error {
	var errs []string
	if o.AccessToken == nil {
		errs = append(errs, "required field `access_token` is missing for type `oauth_token_response`")
	}
	if o.ExpiresIn == nil {
		errs = append(errs, "required field `expires_in` is missing for type `oauth_token_response`")
	}
	if o.RefreshToken == nil {
		errs = append(errs, "required field `refresh_token` is missing for type `oauth_token_response`")
	}
	if o.Scope == nil {
		errs = append(errs, "required field `scope` is missing for type `oauth_token_response`")
	}
	if o.TokenType == nil {
		errs = append(errs, "required field `token_type` is missing for type `oauth_token_response`")
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "\n"))
}
