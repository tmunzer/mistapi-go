// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// OauthTokenRequestAuthorizationCode represents a OauthTokenRequestAuthorizationCode struct.
// Exchange an authorization code for an access token and a refresh token. Called server-to-server by the third-party application
type OauthTokenRequestAuthorizationCode struct {
	// Composite `<org_id>.<token_id>` of the API token (`oauth_client_id`)
	ClientId string `json:"client_id"`
	// Required if PKCE was not used. The `key` of the API token
	ClientSecret *string `json:"client_secret,omitempty"`
	// Authorization code received from the authorize step
	Code string `json:"code"`
	// Required if PKCE was used. The original random verifier string
	CodeVerifier *string `json:"code_verifier,omitempty"`
	// Must be `authorization_code`. enum: `authorization_code`
	GrantType string `json:"grant_type"`
	// Must match the `redirect_uri` used at the authorize step
	RedirectUri          string                 `json:"redirect_uri"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for OauthTokenRequestAuthorizationCode,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (o OauthTokenRequestAuthorizationCode) String() string {
	return fmt.Sprintf(
		"OauthTokenRequestAuthorizationCode[ClientId=%v, ClientSecret=%v, Code=%v, CodeVerifier=%v, GrantType=%v, RedirectUri=%v, AdditionalProperties=%v]",
		o.ClientId, o.ClientSecret, o.Code, o.CodeVerifier, o.GrantType, o.RedirectUri, o.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for OauthTokenRequestAuthorizationCode.
// It customizes the JSON marshaling process for OauthTokenRequestAuthorizationCode objects.
func (o OauthTokenRequestAuthorizationCode) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(o.AdditionalProperties,
		"client_id", "client_secret", "code", "code_verifier", "grant_type", "redirect_uri"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(o.toMap())
}

// toMap converts the OauthTokenRequestAuthorizationCode object to a map representation for JSON marshaling.
func (o OauthTokenRequestAuthorizationCode) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, o.AdditionalProperties)
	structMap["client_id"] = o.ClientId
	if o.ClientSecret != nil {
		structMap["client_secret"] = o.ClientSecret
	}
	structMap["code"] = o.Code
	if o.CodeVerifier != nil {
		structMap["code_verifier"] = o.CodeVerifier
	}
	structMap["grant_type"] = o.GrantType
	structMap["redirect_uri"] = o.RedirectUri
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for OauthTokenRequestAuthorizationCode.
// It customizes the JSON unmarshaling process for OauthTokenRequestAuthorizationCode objects.
func (o *OauthTokenRequestAuthorizationCode) UnmarshalJSON(input []byte) error {
	var temp tempOauthTokenRequestAuthorizationCode
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	err = temp.validate()
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "client_id", "client_secret", "code", "code_verifier", "grant_type", "redirect_uri")
	if err != nil {
		return err
	}
	o.AdditionalProperties = additionalProperties

	o.ClientId = *temp.ClientId
	o.ClientSecret = temp.ClientSecret
	o.Code = *temp.Code
	o.CodeVerifier = temp.CodeVerifier
	o.GrantType = *temp.GrantType
	o.RedirectUri = *temp.RedirectUri
	return nil
}

// tempOauthTokenRequestAuthorizationCode is a temporary struct used for validating the fields of OauthTokenRequestAuthorizationCode.
type tempOauthTokenRequestAuthorizationCode struct {
	ClientId     *string `json:"client_id"`
	ClientSecret *string `json:"client_secret,omitempty"`
	Code         *string `json:"code"`
	CodeVerifier *string `json:"code_verifier,omitempty"`
	GrantType    *string `json:"grant_type"`
	RedirectUri  *string `json:"redirect_uri"`
}

func (o *tempOauthTokenRequestAuthorizationCode) validate() error {
	var errs []string
	if o.ClientId == nil {
		errs = append(errs, "required field `client_id` is missing for type `oauth_token_request_authorization_code`")
	}
	if o.Code == nil {
		errs = append(errs, "required field `code` is missing for type `oauth_token_request_authorization_code`")
	}
	if o.GrantType == nil {
		errs = append(errs, "required field `grant_type` is missing for type `oauth_token_request_authorization_code`")
	}
	if o.RedirectUri == nil {
		errs = append(errs, "required field `redirect_uri` is missing for type `oauth_token_request_authorization_code`")
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "\n"))
}
