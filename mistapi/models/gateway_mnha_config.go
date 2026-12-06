// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// GatewayMnhaConfig represents a GatewayMnhaConfig struct.
// Multi-Node High Availability (MNHA) configuration, supported on SRX devices only. When enabled, the device operates in MNHA mode instead of chassis-cluster mode.
type GatewayMnhaConfig struct {
	// Whether MNHA mode is enabled
	Enabled *bool `json:"enabled,omitempty"`
	// Inter-Chassis Link (ICL) settings for MNHA
	Icl *GatewayMnhaConfigIcl `json:"icl,omitempty"`
	// Cluster membership, positional. Index 0 is `node0`, index 1 is `node1`
	NodeMacs []string `json:"node_macs,omitempty"`
	// Property key is the redundancy group (SRG) number
	RedundancyGroups     map[string]GatewayMnhaConfigRedundancyGroup `json:"redundancy_groups,omitempty"`
	AdditionalProperties map[string]interface{}                      `json:"_"`
}

// String implements the fmt.Stringer interface for GatewayMnhaConfig,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (g GatewayMnhaConfig) String() string {
	return fmt.Sprintf(
		"GatewayMnhaConfig[Enabled=%v, Icl=%v, NodeMacs=%v, RedundancyGroups=%v, AdditionalProperties=%v]",
		g.Enabled, g.Icl, g.NodeMacs, g.RedundancyGroups, g.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for GatewayMnhaConfig.
// It customizes the JSON marshaling process for GatewayMnhaConfig objects.
func (g GatewayMnhaConfig) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(g.AdditionalProperties,
		"enabled", "icl", "node_macs", "redundancy_groups"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(g.toMap())
}

// toMap converts the GatewayMnhaConfig object to a map representation for JSON marshaling.
func (g GatewayMnhaConfig) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, g.AdditionalProperties)
	if g.Enabled != nil {
		structMap["enabled"] = g.Enabled
	}
	if g.Icl != nil {
		structMap["icl"] = g.Icl.toMap()
	}
	if g.NodeMacs != nil {
		structMap["node_macs"] = g.NodeMacs
	}
	if g.RedundancyGroups != nil {
		structMap["redundancy_groups"] = g.RedundancyGroups
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for GatewayMnhaConfig.
// It customizes the JSON unmarshaling process for GatewayMnhaConfig objects.
func (g *GatewayMnhaConfig) UnmarshalJSON(input []byte) error {
	var temp tempGatewayMnhaConfig
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "enabled", "icl", "node_macs", "redundancy_groups")
	if err != nil {
		return err
	}
	g.AdditionalProperties = additionalProperties

	g.Enabled = temp.Enabled
	g.Icl = temp.Icl
	g.NodeMacs = temp.NodeMacs
	g.RedundancyGroups = temp.RedundancyGroups
	return nil
}

// tempGatewayMnhaConfig is a temporary struct used for validating the fields of GatewayMnhaConfig.
type tempGatewayMnhaConfig struct {
	Enabled          *bool                                       `json:"enabled,omitempty"`
	Icl              *GatewayMnhaConfigIcl                       `json:"icl,omitempty"`
	NodeMacs         []string                                    `json:"node_macs,omitempty"`
	RedundancyGroups map[string]GatewayMnhaConfigRedundancyGroup `json:"redundancy_groups,omitempty"`
}
