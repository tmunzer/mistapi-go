// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// SwitchNetworkMulticast represents a SwitchNetworkMulticast struct.
// Multicast settings for a switch network (VLAN)
type SwitchNetworkMulticast struct {
	// Non-EVPN only. When `true` the IRB does IGMP/snooping but forms no PIM adjacency (stays intra-VLAN), ignored in EVPN/eOISM. Default is `false`. Accepts a var, e.g. `{{mcast_no_pim}}`, for per-device control
	DisablePim *SwitchNetworkMulticastDisablePim `json:"disable_pim,omitempty"`
	// Whether to enable IGMP snooping on this VLAN
	Enabled *bool `json:"enabled,omitempty"`
	// IGMP version. '2' (default, ASM/IGMPv2) / '3' (SSM/IGMPv3)
	IgmpVersion          *SwitchNetworkMulticastIgmpVersionEnum `json:"igmp_version,omitempty"`
	AdditionalProperties map[string]interface{}                 `json:"_"`
}

// String implements the fmt.Stringer interface for SwitchNetworkMulticast,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (s SwitchNetworkMulticast) String() string {
	return fmt.Sprintf(
		"SwitchNetworkMulticast[DisablePim=%v, Enabled=%v, IgmpVersion=%v, AdditionalProperties=%v]",
		s.DisablePim, s.Enabled, s.IgmpVersion, s.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for SwitchNetworkMulticast.
// It customizes the JSON marshaling process for SwitchNetworkMulticast objects.
func (s SwitchNetworkMulticast) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(s.AdditionalProperties,
		"disable_pim", "enabled", "igmp_version"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(s.toMap())
}

// toMap converts the SwitchNetworkMulticast object to a map representation for JSON marshaling.
func (s SwitchNetworkMulticast) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, s.AdditionalProperties)
	if s.DisablePim != nil {
		structMap["disable_pim"] = s.DisablePim.toMap()
	}
	if s.Enabled != nil {
		structMap["enabled"] = s.Enabled
	}
	if s.IgmpVersion != nil {
		structMap["igmp_version"] = s.IgmpVersion
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for SwitchNetworkMulticast.
// It customizes the JSON unmarshaling process for SwitchNetworkMulticast objects.
func (s *SwitchNetworkMulticast) UnmarshalJSON(input []byte) error {
	var temp tempSwitchNetworkMulticast
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "disable_pim", "enabled", "igmp_version")
	if err != nil {
		return err
	}
	s.AdditionalProperties = additionalProperties

	s.DisablePim = temp.DisablePim
	s.Enabled = temp.Enabled
	s.IgmpVersion = temp.IgmpVersion
	return nil
}

// tempSwitchNetworkMulticast is a temporary struct used for validating the fields of SwitchNetworkMulticast.
type tempSwitchNetworkMulticast struct {
	DisablePim  *SwitchNetworkMulticastDisablePim      `json:"disable_pim,omitempty"`
	Enabled     *bool                                  `json:"enabled,omitempty"`
	IgmpVersion *SwitchNetworkMulticastIgmpVersionEnum `json:"igmp_version,omitempty"`
}
