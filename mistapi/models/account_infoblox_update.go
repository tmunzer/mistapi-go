// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// AccountInfobloxUpdate represents a AccountInfobloxUpdate struct.
// Infoblox CSP account settings to update. Omitted fields keep their stored value. Returns a `400` with `Account id not found to update the app settings`, `No updatable fields provided`, `Invalid cloud_name`, `Invalid API Key`, or `infoblox integration disabled`
type AccountInfobloxUpdate struct {
	// The updated API key. Omit to keep the stored value
	ApiKey *string `json:"api_key,omitempty"`
	// Region keyword of the Infoblox CSP console the account lives in. enum: `eu`, `us` (default)
	CloudName            *AccountInfobloxCloudNameEnum `json:"cloud_name,omitempty"`
	AdditionalProperties map[string]interface{}        `json:"_"`
}

// String implements the fmt.Stringer interface for AccountInfobloxUpdate,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (a AccountInfobloxUpdate) String() string {
	return fmt.Sprintf(
		"AccountInfobloxUpdate[ApiKey=%v, CloudName=%v, AdditionalProperties=%v]",
		a.ApiKey, a.CloudName, a.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for AccountInfobloxUpdate.
// It customizes the JSON marshaling process for AccountInfobloxUpdate objects.
func (a AccountInfobloxUpdate) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(a.AdditionalProperties,
		"api_key", "cloud_name"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(a.toMap())
}

// toMap converts the AccountInfobloxUpdate object to a map representation for JSON marshaling.
func (a AccountInfobloxUpdate) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, a.AdditionalProperties)
	if a.ApiKey != nil {
		structMap["api_key"] = a.ApiKey
	}
	if a.CloudName != nil {
		structMap["cloud_name"] = a.CloudName
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for AccountInfobloxUpdate.
// It customizes the JSON unmarshaling process for AccountInfobloxUpdate objects.
func (a *AccountInfobloxUpdate) UnmarshalJSON(input []byte) error {
	var temp tempAccountInfobloxUpdate
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "api_key", "cloud_name")
	if err != nil {
		return err
	}
	a.AdditionalProperties = additionalProperties

	a.ApiKey = temp.ApiKey
	a.CloudName = temp.CloudName
	return nil
}

// tempAccountInfobloxUpdate is a temporary struct used for validating the fields of AccountInfobloxUpdate.
type tempAccountInfobloxUpdate struct {
	ApiKey    *string                       `json:"api_key,omitempty"`
	CloudName *AccountInfobloxCloudNameEnum `json:"cloud_name,omitempty"`
}
