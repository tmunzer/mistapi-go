// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// GatewayMatchingRule represents a GatewayMatchingRule struct.
// Gateway matching rule that applies settings when its match keys select a gateway
type GatewayMatchingRule struct {
	// additional CLI commands to append to the generated Junos config. **Note**: no check is done
	AdditionalConfigCmds []string `json:"additional_config_cmds,omitempty"`
	// Property key is the network name
	IpConfigs map[string]GatewayIpConfigProperty `json:"ip_configs,omitempty"`
	// HA cluster node selector. enum: `node0`, `node1`
	MatchNode *HaClusterNodeEnum `json:"match_node,omitempty"`
	// Display name for the gateway matching rule
	Name *string `json:"name,omitempty"`
	// Property key is the port(s) name or range (e.g. "ge-0/0/0-10").
	PortConfig           map[string]GatewayPortConfig `json:"port_config,omitempty"`
	AdditionalProperties map[string]string            `json:"_"`
}

// String implements the fmt.Stringer interface for GatewayMatchingRule,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (g GatewayMatchingRule) String() string {
	return fmt.Sprintf(
		"GatewayMatchingRule[AdditionalConfigCmds=%v, IpConfigs=%v, MatchNode=%v, Name=%v, PortConfig=%v, AdditionalProperties=%v]",
		g.AdditionalConfigCmds, g.IpConfigs, g.MatchNode, g.Name, g.PortConfig, g.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for GatewayMatchingRule.
// It customizes the JSON marshaling process for GatewayMatchingRule objects.
func (g GatewayMatchingRule) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(g.AdditionalProperties,
		"additional_config_cmds", "ip_configs", "match_node", "name", "port_config"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(g.toMap())
}

// toMap converts the GatewayMatchingRule object to a map representation for JSON marshaling.
func (g GatewayMatchingRule) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, g.AdditionalProperties)
	if g.AdditionalConfigCmds != nil {
		structMap["additional_config_cmds"] = g.AdditionalConfigCmds
	}
	if g.IpConfigs != nil {
		structMap["ip_configs"] = g.IpConfigs
	}
	if g.MatchNode != nil {
		structMap["match_node"] = g.MatchNode
	}
	if g.Name != nil {
		structMap["name"] = g.Name
	}
	if g.PortConfig != nil {
		structMap["port_config"] = g.PortConfig
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for GatewayMatchingRule.
// It customizes the JSON unmarshaling process for GatewayMatchingRule objects.
func (g *GatewayMatchingRule) UnmarshalJSON(input []byte) error {
	var temp tempGatewayMatchingRule
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[string](input, "additional_config_cmds", "ip_configs", "match_node", "name", "port_config")
	if err != nil {
		return err
	}
	g.AdditionalProperties = additionalProperties

	g.AdditionalConfigCmds = temp.AdditionalConfigCmds
	g.IpConfigs = temp.IpConfigs
	g.MatchNode = temp.MatchNode
	g.Name = temp.Name
	g.PortConfig = temp.PortConfig
	return nil
}

// tempGatewayMatchingRule is a temporary struct used for validating the fields of GatewayMatchingRule.
type tempGatewayMatchingRule struct {
	AdditionalConfigCmds []string                           `json:"additional_config_cmds,omitempty"`
	IpConfigs            map[string]GatewayIpConfigProperty `json:"ip_configs,omitempty"`
	MatchNode            *HaClusterNodeEnum                 `json:"match_node,omitempty"`
	Name                 *string                            `json:"name,omitempty"`
	PortConfig           map[string]GatewayPortConfig       `json:"port_config,omitempty"`
}
