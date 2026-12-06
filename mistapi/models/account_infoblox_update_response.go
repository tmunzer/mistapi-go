// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// AccountInfobloxUpdateResponse represents a AccountInfobloxUpdateResponse struct.
// The Infoblox CSP account that was updated (not the full list, use the linked accounts `GET` for all linked accounts)
type AccountInfobloxUpdateResponse struct {
	// PAPI-generated ID (uuid) for the linked account
	AccountId *string `json:"account_id,omitempty"`
	// Region keyword of the Infoblox CSP console the account lives in. enum: `eu`, `us` (default)
	CloudName *AccountInfobloxCloudNameEnum `json:"cloud_name,omitempty"`
	// Numeric CSP ID associated with the linked account
	CspId Optional[string] `json:"csp_id"`
	// Epoch timestamp when the API key will expire
	ExpiresAt *int `json:"expires_at,omitempty"`
	// Infoblox's own account UUID; a link is rejected if this account is already linked
	InfobloxAccountId *string `json:"infoblox_account_id,omitempty"`
	// Always `true` for a successful update
	Linked *bool `json:"linked,omitempty"`
	// Email address of the user who linked the account
	LinkedBy *string `json:"linked_by,omitempty"`
	// Epoch timestamp when the account was linked
	LinkedTimestamp *int `json:"linked_timestamp,omitempty"`
	// Name associated with the linked account
	Name                 Optional[string]       `json:"name"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for AccountInfobloxUpdateResponse,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (a AccountInfobloxUpdateResponse) String() string {
	return fmt.Sprintf(
		"AccountInfobloxUpdateResponse[AccountId=%v, CloudName=%v, CspId=%v, ExpiresAt=%v, InfobloxAccountId=%v, Linked=%v, LinkedBy=%v, LinkedTimestamp=%v, Name=%v, AdditionalProperties=%v]",
		a.AccountId, a.CloudName, a.CspId, a.ExpiresAt, a.InfobloxAccountId, a.Linked, a.LinkedBy, a.LinkedTimestamp, a.Name, a.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for AccountInfobloxUpdateResponse.
// It customizes the JSON marshaling process for AccountInfobloxUpdateResponse objects.
func (a AccountInfobloxUpdateResponse) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(a.AdditionalProperties,
		"account_id", "cloud_name", "csp_id", "expires_at", "infoblox_account_id", "linked", "linked_by", "linked_timestamp", "name"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(a.toMap())
}

// toMap converts the AccountInfobloxUpdateResponse object to a map representation for JSON marshaling.
func (a AccountInfobloxUpdateResponse) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, a.AdditionalProperties)
	if a.AccountId != nil {
		structMap["account_id"] = a.AccountId
	}
	if a.CloudName != nil {
		structMap["cloud_name"] = a.CloudName
	}
	if a.CspId.IsValueSet() {
		if a.CspId.Value() != nil {
			structMap["csp_id"] = a.CspId.Value()
		} else {
			structMap["csp_id"] = nil
		}
	}
	if a.ExpiresAt != nil {
		structMap["expires_at"] = a.ExpiresAt
	}
	if a.InfobloxAccountId != nil {
		structMap["infoblox_account_id"] = a.InfobloxAccountId
	}
	if a.Linked != nil {
		structMap["linked"] = a.Linked
	}
	if a.LinkedBy != nil {
		structMap["linked_by"] = a.LinkedBy
	}
	if a.LinkedTimestamp != nil {
		structMap["linked_timestamp"] = a.LinkedTimestamp
	}
	if a.Name.IsValueSet() {
		if a.Name.Value() != nil {
			structMap["name"] = a.Name.Value()
		} else {
			structMap["name"] = nil
		}
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for AccountInfobloxUpdateResponse.
// It customizes the JSON unmarshaling process for AccountInfobloxUpdateResponse objects.
func (a *AccountInfobloxUpdateResponse) UnmarshalJSON(input []byte) error {
	var temp tempAccountInfobloxUpdateResponse
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "account_id", "cloud_name", "csp_id", "expires_at", "infoblox_account_id", "linked", "linked_by", "linked_timestamp", "name")
	if err != nil {
		return err
	}
	a.AdditionalProperties = additionalProperties

	a.AccountId = temp.AccountId
	a.CloudName = temp.CloudName
	a.CspId = temp.CspId
	a.ExpiresAt = temp.ExpiresAt
	a.InfobloxAccountId = temp.InfobloxAccountId
	a.Linked = temp.Linked
	a.LinkedBy = temp.LinkedBy
	a.LinkedTimestamp = temp.LinkedTimestamp
	a.Name = temp.Name
	return nil
}

// tempAccountInfobloxUpdateResponse is a temporary struct used for validating the fields of AccountInfobloxUpdateResponse.
type tempAccountInfobloxUpdateResponse struct {
	AccountId         *string                       `json:"account_id,omitempty"`
	CloudName         *AccountInfobloxCloudNameEnum `json:"cloud_name,omitempty"`
	CspId             Optional[string]              `json:"csp_id"`
	ExpiresAt         *int                          `json:"expires_at,omitempty"`
	InfobloxAccountId *string                       `json:"infoblox_account_id,omitempty"`
	Linked            *bool                         `json:"linked,omitempty"`
	LinkedBy          *string                       `json:"linked_by,omitempty"`
	LinkedTimestamp   *int                          `json:"linked_timestamp,omitempty"`
	Name              Optional[string]              `json:"name"`
}
