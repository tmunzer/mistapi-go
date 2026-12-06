// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// GatewayMnhaConfigRedundancyGroup represents a GatewayMnhaConfigRedundancyGroup struct.
// MNHA redundancy group (SRG) override
type GatewayMnhaConfigRedundancyGroup struct {
	// HA cluster node selector. enum: `node0`, `node1`
	PrimaryNode *HaClusterNodeEnum `json:"primary_node,omitempty"`
	// SRG activeness-probe destination IP, the same for all nodes. Defaults to the port's gateway. The source IP is automatically the node loopback router-id
	ProbeHost            *string                `json:"probe_host,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for GatewayMnhaConfigRedundancyGroup,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (g GatewayMnhaConfigRedundancyGroup) String() string {
	return fmt.Sprintf(
		"GatewayMnhaConfigRedundancyGroup[PrimaryNode=%v, ProbeHost=%v, AdditionalProperties=%v]",
		g.PrimaryNode, g.ProbeHost, g.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for GatewayMnhaConfigRedundancyGroup.
// It customizes the JSON marshaling process for GatewayMnhaConfigRedundancyGroup objects.
func (g GatewayMnhaConfigRedundancyGroup) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(g.AdditionalProperties,
		"primary_node", "probe_host"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(g.toMap())
}

// toMap converts the GatewayMnhaConfigRedundancyGroup object to a map representation for JSON marshaling.
func (g GatewayMnhaConfigRedundancyGroup) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, g.AdditionalProperties)
	if g.PrimaryNode != nil {
		structMap["primary_node"] = g.PrimaryNode
	}
	if g.ProbeHost != nil {
		structMap["probe_host"] = g.ProbeHost
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for GatewayMnhaConfigRedundancyGroup.
// It customizes the JSON unmarshaling process for GatewayMnhaConfigRedundancyGroup objects.
func (g *GatewayMnhaConfigRedundancyGroup) UnmarshalJSON(input []byte) error {
	var temp tempGatewayMnhaConfigRedundancyGroup
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "primary_node", "probe_host")
	if err != nil {
		return err
	}
	g.AdditionalProperties = additionalProperties

	g.PrimaryNode = temp.PrimaryNode
	g.ProbeHost = temp.ProbeHost
	return nil
}

// tempGatewayMnhaConfigRedundancyGroup is a temporary struct used for validating the fields of GatewayMnhaConfigRedundancyGroup.
type tempGatewayMnhaConfigRedundancyGroup struct {
	PrimaryNode *HaClusterNodeEnum `json:"primary_node,omitempty"`
	ProbeHost   *string            `json:"probe_host,omitempty"`
}
