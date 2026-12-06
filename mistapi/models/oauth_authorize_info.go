// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// OauthAuthorizeInfo represents a OauthAuthorizeInfo struct.
// Consent page data for a valid OAuth2 authorization request
type OauthAuthorizeInfo struct {
	// Name of the API token acting as the OAuth2 client
	ClientName *string `json:"client_name,omitempty"`
	// Scope that will be granted to the client
	Scope                *string                `json:"scope,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for OauthAuthorizeInfo,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (o OauthAuthorizeInfo) String() string {
	return fmt.Sprintf(
		"OauthAuthorizeInfo[ClientName=%v, Scope=%v, AdditionalProperties=%v]",
		o.ClientName, o.Scope, o.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for OauthAuthorizeInfo.
// It customizes the JSON marshaling process for OauthAuthorizeInfo objects.
func (o OauthAuthorizeInfo) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(o.AdditionalProperties,
		"client_name", "scope"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(o.toMap())
}

// toMap converts the OauthAuthorizeInfo object to a map representation for JSON marshaling.
func (o OauthAuthorizeInfo) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, o.AdditionalProperties)
	if o.ClientName != nil {
		structMap["client_name"] = o.ClientName
	}
	if o.Scope != nil {
		structMap["scope"] = o.Scope
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for OauthAuthorizeInfo.
// It customizes the JSON unmarshaling process for OauthAuthorizeInfo objects.
func (o *OauthAuthorizeInfo) UnmarshalJSON(input []byte) error {
	var temp tempOauthAuthorizeInfo
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "client_name", "scope")
	if err != nil {
		return err
	}
	o.AdditionalProperties = additionalProperties

	o.ClientName = temp.ClientName
	o.Scope = temp.Scope
	return nil
}

// tempOauthAuthorizeInfo is a temporary struct used for validating the fields of OauthAuthorizeInfo.
type tempOauthAuthorizeInfo struct {
	ClientName *string `json:"client_name,omitempty"`
	Scope      *string `json:"scope,omitempty"`
}
