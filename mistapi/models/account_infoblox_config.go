// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// AccountInfobloxConfig represents a AccountInfobloxConfig struct.
// Infoblox CSP account credentials for OAuth application linking. Returns a `400` with `Missing infoblox credentials` when `api_key` is missing, `Invalid cloud_name`, `Account already added` when the Infoblox account is already linked, `Invalid API Key`, or `infoblox integration disabled`
type AccountInfobloxConfig struct {
	// The API key used to query this Infoblox CSP account
	ApiKey string `json:"api_key"`
	// Region keyword of the Infoblox CSP console the account lives in. enum: `eu`, `us` (default)
	CloudName            *AccountInfobloxCloudNameEnum `json:"cloud_name,omitempty"`
	AdditionalProperties map[string]interface{}        `json:"_"`
}

// String implements the fmt.Stringer interface for AccountInfobloxConfig,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (a AccountInfobloxConfig) String() string {
	return fmt.Sprintf(
		"AccountInfobloxConfig[ApiKey=%v, CloudName=%v, AdditionalProperties=%v]",
		a.ApiKey, a.CloudName, a.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for AccountInfobloxConfig.
// It customizes the JSON marshaling process for AccountInfobloxConfig objects.
func (a AccountInfobloxConfig) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(a.AdditionalProperties,
		"api_key", "cloud_name"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(a.toMap())
}

// toMap converts the AccountInfobloxConfig object to a map representation for JSON marshaling.
func (a AccountInfobloxConfig) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, a.AdditionalProperties)
	structMap["api_key"] = a.ApiKey
	if a.CloudName != nil {
		structMap["cloud_name"] = a.CloudName
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for AccountInfobloxConfig.
// It customizes the JSON unmarshaling process for AccountInfobloxConfig objects.
func (a *AccountInfobloxConfig) UnmarshalJSON(input []byte) error {
	var temp tempAccountInfobloxConfig
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	err = temp.validate()
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "api_key", "cloud_name")
	if err != nil {
		return err
	}
	a.AdditionalProperties = additionalProperties

	a.ApiKey = *temp.ApiKey
	a.CloudName = temp.CloudName
	return nil
}

// tempAccountInfobloxConfig is a temporary struct used for validating the fields of AccountInfobloxConfig.
type tempAccountInfobloxConfig struct {
	ApiKey    *string                       `json:"api_key"`
	CloudName *AccountInfobloxCloudNameEnum `json:"cloud_name,omitempty"`
}

func (a *tempAccountInfobloxConfig) validate() error {
	var errs []string
	if a.ApiKey == nil {
		errs = append(errs, "required field `api_key` is missing for type `account_infoblox_config`")
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "\n"))
}
