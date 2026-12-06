// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// OauthTokenRequestRefreshToken represents a OauthTokenRequestRefreshToken struct.
// Rotate a refresh token for a new access token and a new refresh token. Refresh tokens are one-time-use: each refresh returns a new `refresh_token` that replaces the previous one, and the old one is invalidated. Reusing an already-rotated refresh token is treated as a compromise and revokes the entire token chain.
// Each refresh re-validates the consenting user: they must still be active and must still hold at least the token's role for every scope it grants (hierarchy-aware, as at authorization time). Otherwise the refresh is rejected, the rotation chain is revoked, and the application must obtain fresh consent.
type OauthTokenRequestRefreshToken struct {
	// Composite `<org_id>.<token_id>` of the API token (`oauth_client_id`)
	ClientId string `json:"client_id"`
	// Must be `refresh_token`. enum: `refresh_token`
	GrantType string `json:"grant_type"`
	// The most recently issued refresh token
	RefreshToken         string                 `json:"refresh_token"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for OauthTokenRequestRefreshToken,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (o OauthTokenRequestRefreshToken) String() string {
	return fmt.Sprintf(
		"OauthTokenRequestRefreshToken[ClientId=%v, GrantType=%v, RefreshToken=%v, AdditionalProperties=%v]",
		o.ClientId, o.GrantType, o.RefreshToken, o.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for OauthTokenRequestRefreshToken.
// It customizes the JSON marshaling process for OauthTokenRequestRefreshToken objects.
func (o OauthTokenRequestRefreshToken) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(o.AdditionalProperties,
		"client_id", "grant_type", "refresh_token"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(o.toMap())
}

// toMap converts the OauthTokenRequestRefreshToken object to a map representation for JSON marshaling.
func (o OauthTokenRequestRefreshToken) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, o.AdditionalProperties)
	structMap["client_id"] = o.ClientId
	structMap["grant_type"] = o.GrantType
	structMap["refresh_token"] = o.RefreshToken
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for OauthTokenRequestRefreshToken.
// It customizes the JSON unmarshaling process for OauthTokenRequestRefreshToken objects.
func (o *OauthTokenRequestRefreshToken) UnmarshalJSON(input []byte) error {
	var temp tempOauthTokenRequestRefreshToken
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	err = temp.validate()
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "client_id", "grant_type", "refresh_token")
	if err != nil {
		return err
	}
	o.AdditionalProperties = additionalProperties

	o.ClientId = *temp.ClientId
	o.GrantType = *temp.GrantType
	o.RefreshToken = *temp.RefreshToken
	return nil
}

// tempOauthTokenRequestRefreshToken is a temporary struct used for validating the fields of OauthTokenRequestRefreshToken.
type tempOauthTokenRequestRefreshToken struct {
	ClientId     *string `json:"client_id"`
	GrantType    *string `json:"grant_type"`
	RefreshToken *string `json:"refresh_token"`
}

func (o *tempOauthTokenRequestRefreshToken) validate() error {
	var errs []string
	if o.ClientId == nil {
		errs = append(errs, "required field `client_id` is missing for type `oauth_token_request_refresh_token`")
	}
	if o.GrantType == nil {
		errs = append(errs, "required field `grant_type` is missing for type `oauth_token_request_refresh_token`")
	}
	if o.RefreshToken == nil {
		errs = append(errs, "required field `refresh_token` is missing for type `oauth_token_request_refresh_token`")
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "\n"))
}
