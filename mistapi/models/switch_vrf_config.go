// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// SwitchVrfConfig represents a SwitchVrfConfig struct.
// Device-level VRF settings for a switch
type SwitchVrfConfig struct {
	// Whether to enable VRF (when supported on the device)
	Enabled *bool `json:"enabled,omitempty"`
	// Property key is the VRF instance name
	Vrfs                 map[string]SwitchVrfConfigVrf `json:"vrfs,omitempty"`
	AdditionalProperties map[string]interface{}        `json:"_"`
}

// String implements the fmt.Stringer interface for SwitchVrfConfig,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (s SwitchVrfConfig) String() string {
	return fmt.Sprintf(
		"SwitchVrfConfig[Enabled=%v, Vrfs=%v, AdditionalProperties=%v]",
		s.Enabled, s.Vrfs, s.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for SwitchVrfConfig.
// It customizes the JSON marshaling process for SwitchVrfConfig objects.
func (s SwitchVrfConfig) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(s.AdditionalProperties,
		"enabled", "vrfs"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(s.toMap())
}

// toMap converts the SwitchVrfConfig object to a map representation for JSON marshaling.
func (s SwitchVrfConfig) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, s.AdditionalProperties)
	if s.Enabled != nil {
		structMap["enabled"] = s.Enabled
	}
	if s.Vrfs != nil {
		structMap["vrfs"] = s.Vrfs
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for SwitchVrfConfig.
// It customizes the JSON unmarshaling process for SwitchVrfConfig objects.
func (s *SwitchVrfConfig) UnmarshalJSON(input []byte) error {
	var temp tempSwitchVrfConfig
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "enabled", "vrfs")
	if err != nil {
		return err
	}
	s.AdditionalProperties = additionalProperties

	s.Enabled = temp.Enabled
	s.Vrfs = temp.Vrfs
	return nil
}

// tempSwitchVrfConfig is a temporary struct used for validating the fields of SwitchVrfConfig.
type tempSwitchVrfConfig struct {
	Enabled *bool                         `json:"enabled,omitempty"`
	Vrfs    map[string]SwitchVrfConfigVrf `json:"vrfs,omitempty"`
}
