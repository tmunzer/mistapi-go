// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// StatsMxedgeOobIpStatLldpNd represents a StatsMxedgeOobIpStatLldpNd struct.
// LLDP neighbor discovered on the out-of-band management interface of a Mist Edge
type StatsMxedgeOobIpStatLldpNd struct {
	// LLDP capabilities advertised by the neighbor
	Capabilities *string `json:"capabilities,omitempty"`
	// LLDP chassis identifier advertised by the neighbor
	ChassisId *string `json:"chassis_id,omitempty"`
	// Local interface on which the neighbor was discovered
	Link *string `json:"link,omitempty"`
	// Port description advertised by the LLDP neighbor
	PortDesc *string `json:"port_desc,omitempty"`
	// Port identifier advertised by the LLDP neighbor
	PortId *string `json:"port_id,omitempty"`
	// System name advertised by the LLDP neighbor
	SystemName           *string                `json:"system_name,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for StatsMxedgeOobIpStatLldpNd,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (s StatsMxedgeOobIpStatLldpNd) String() string {
	return fmt.Sprintf(
		"StatsMxedgeOobIpStatLldpNd[Capabilities=%v, ChassisId=%v, Link=%v, PortDesc=%v, PortId=%v, SystemName=%v, AdditionalProperties=%v]",
		s.Capabilities, s.ChassisId, s.Link, s.PortDesc, s.PortId, s.SystemName, s.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for StatsMxedgeOobIpStatLldpNd.
// It customizes the JSON marshaling process for StatsMxedgeOobIpStatLldpNd objects.
func (s StatsMxedgeOobIpStatLldpNd) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(s.AdditionalProperties,
		"capabilities", "chassis_id", "link", "port_desc", "port_id", "system_name"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(s.toMap())
}

// toMap converts the StatsMxedgeOobIpStatLldpNd object to a map representation for JSON marshaling.
func (s StatsMxedgeOobIpStatLldpNd) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, s.AdditionalProperties)
	if s.Capabilities != nil {
		structMap["capabilities"] = s.Capabilities
	}
	if s.ChassisId != nil {
		structMap["chassis_id"] = s.ChassisId
	}
	if s.Link != nil {
		structMap["link"] = s.Link
	}
	if s.PortDesc != nil {
		structMap["port_desc"] = s.PortDesc
	}
	if s.PortId != nil {
		structMap["port_id"] = s.PortId
	}
	if s.SystemName != nil {
		structMap["system_name"] = s.SystemName
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for StatsMxedgeOobIpStatLldpNd.
// It customizes the JSON unmarshaling process for StatsMxedgeOobIpStatLldpNd objects.
func (s *StatsMxedgeOobIpStatLldpNd) UnmarshalJSON(input []byte) error {
	var temp tempStatsMxedgeOobIpStatLldpNd
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "capabilities", "chassis_id", "link", "port_desc", "port_id", "system_name")
	if err != nil {
		return err
	}
	s.AdditionalProperties = additionalProperties

	s.Capabilities = temp.Capabilities
	s.ChassisId = temp.ChassisId
	s.Link = temp.Link
	s.PortDesc = temp.PortDesc
	s.PortId = temp.PortId
	s.SystemName = temp.SystemName
	return nil
}

// tempStatsMxedgeOobIpStatLldpNd is a temporary struct used for validating the fields of StatsMxedgeOobIpStatLldpNd.
type tempStatsMxedgeOobIpStatLldpNd struct {
	Capabilities *string `json:"capabilities,omitempty"`
	ChassisId    *string `json:"chassis_id,omitempty"`
	Link         *string `json:"link,omitempty"`
	PortDesc     *string `json:"port_desc,omitempty"`
	PortId       *string `json:"port_id,omitempty"`
	SystemName   *string `json:"system_name,omitempty"`
}
