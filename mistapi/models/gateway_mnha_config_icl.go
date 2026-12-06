// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// GatewayMnhaConfigIcl represents a GatewayMnhaConfigIcl struct.
// Inter-Chassis Link (ICL) settings for MNHA
type GatewayMnhaConfigIcl struct {
	// Whether the ICL is directly wired between the two nodes
	BackToBack *bool `json:"back_to_back,omitempty"`
	// Whether the ICL is encrypted (IPsec)
	Encrypted            *bool                  `json:"encrypted,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for GatewayMnhaConfigIcl,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (g GatewayMnhaConfigIcl) String() string {
	return fmt.Sprintf(
		"GatewayMnhaConfigIcl[BackToBack=%v, Encrypted=%v, AdditionalProperties=%v]",
		g.BackToBack, g.Encrypted, g.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for GatewayMnhaConfigIcl.
// It customizes the JSON marshaling process for GatewayMnhaConfigIcl objects.
func (g GatewayMnhaConfigIcl) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(g.AdditionalProperties,
		"back_to_back", "encrypted"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(g.toMap())
}

// toMap converts the GatewayMnhaConfigIcl object to a map representation for JSON marshaling.
func (g GatewayMnhaConfigIcl) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, g.AdditionalProperties)
	if g.BackToBack != nil {
		structMap["back_to_back"] = g.BackToBack
	}
	if g.Encrypted != nil {
		structMap["encrypted"] = g.Encrypted
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for GatewayMnhaConfigIcl.
// It customizes the JSON unmarshaling process for GatewayMnhaConfigIcl objects.
func (g *GatewayMnhaConfigIcl) UnmarshalJSON(input []byte) error {
	var temp tempGatewayMnhaConfigIcl
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "back_to_back", "encrypted")
	if err != nil {
		return err
	}
	g.AdditionalProperties = additionalProperties

	g.BackToBack = temp.BackToBack
	g.Encrypted = temp.Encrypted
	return nil
}

// tempGatewayMnhaConfigIcl is a temporary struct used for validating the fields of GatewayMnhaConfigIcl.
type tempGatewayMnhaConfigIcl struct {
	BackToBack *bool `json:"back_to_back,omitempty"`
	Encrypted  *bool `json:"encrypted,omitempty"`
}
