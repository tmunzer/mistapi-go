// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// SwitchVrfConfigVrf represents a SwitchVrfConfigVrf struct.
// Per-device settings of a VRF instance
type SwitchVrfConfigVrf struct {
	// Per-device, per-VRF loopback (`lo0.<vrf_idx>`) IP address in the VRF routing-instance (non-EVPN; in EVPN these are auto-assigned via `evpn_auto_loopback_subnet`). The master VRF uses `router_id`
	LoopbackIp           *string                `json:"loopback_ip,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for SwitchVrfConfigVrf,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (s SwitchVrfConfigVrf) String() string {
	return fmt.Sprintf(
		"SwitchVrfConfigVrf[LoopbackIp=%v, AdditionalProperties=%v]",
		s.LoopbackIp, s.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for SwitchVrfConfigVrf.
// It customizes the JSON marshaling process for SwitchVrfConfigVrf objects.
func (s SwitchVrfConfigVrf) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(s.AdditionalProperties,
		"loopback_ip"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(s.toMap())
}

// toMap converts the SwitchVrfConfigVrf object to a map representation for JSON marshaling.
func (s SwitchVrfConfigVrf) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, s.AdditionalProperties)
	if s.LoopbackIp != nil {
		structMap["loopback_ip"] = s.LoopbackIp
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for SwitchVrfConfigVrf.
// It customizes the JSON unmarshaling process for SwitchVrfConfigVrf objects.
func (s *SwitchVrfConfigVrf) UnmarshalJSON(input []byte) error {
	var temp tempSwitchVrfConfigVrf
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "loopback_ip")
	if err != nil {
		return err
	}
	s.AdditionalProperties = additionalProperties

	s.LoopbackIp = temp.LoopbackIp
	return nil
}

// tempSwitchVrfConfigVrf is a temporary struct used for validating the fields of SwitchVrfConfigVrf.
type tempSwitchVrfConfigVrf struct {
	LoopbackIp *string `json:"loopback_ip,omitempty"`
}
