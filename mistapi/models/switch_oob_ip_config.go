// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// SwitchOobIpConfig represents a SwitchOobIpConfig struct.
// Switch OOB IP Config:
// - If HA configuration: key parameter will be nodeX (eg: node1)
// - If there are 2 routing engines, re1 mgmt IP has to be set separately (if desired): key parameter = `re1`
type SwitchOobIpConfig struct {
	// Default gateway for the out-of-band management interface when `type`==`static`
	Gateway *string `json:"gateway,omitempty"`
	// Static IPv4 address for the out-of-band management interface when `type`==`static`
	Ip *string `json:"ip,omitempty"`
	// Used only if `subnet` is not specified in `networks`
	Netmask *string `json:"netmask,omitempty"`
	// Optional, the network to be used for mgmt
	Network *string `json:"network,omitempty"`
	// Node1-specific out-of-band management IP configuration for switch HA clusters
	Node1 *SwitchOobIpConfigNode1 `json:"node1,omitempty"`
	// IP address assignment mode, either DHCP or static. enum: `dhcp`, `static`
	Type *IpTypeEnum `json:"type,omitempty"`
	// If supported on the platform. If enabled, DNS will be using this routing-instance, too. EX/Junos switches, user-configurable (default `false`). AOS-CX, driven by the model's OOB mgmt port (true when present) and this field is ignored
	UseMgmtVrf *bool `json:"use_mgmt_vrf,omitempty"`
	// Whether to use `mgmt_junos` for host-out traffic (NTP/TACPLUS/RADIUS/SYSLOG/SNMP), if alternative source network/ip is desired
	UseMgmtVrfForHostOut *bool                  `json:"use_mgmt_vrf_for_host_out,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for SwitchOobIpConfig,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (s SwitchOobIpConfig) String() string {
	return fmt.Sprintf(
		"SwitchOobIpConfig[Gateway=%v, Ip=%v, Netmask=%v, Network=%v, Node1=%v, Type=%v, UseMgmtVrf=%v, UseMgmtVrfForHostOut=%v, AdditionalProperties=%v]",
		s.Gateway, s.Ip, s.Netmask, s.Network, s.Node1, s.Type, s.UseMgmtVrf, s.UseMgmtVrfForHostOut, s.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for SwitchOobIpConfig.
// It customizes the JSON marshaling process for SwitchOobIpConfig objects.
func (s SwitchOobIpConfig) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(s.AdditionalProperties,
		"gateway", "ip", "netmask", "network", "node1", "type", "use_mgmt_vrf", "use_mgmt_vrf_for_host_out"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(s.toMap())
}

// toMap converts the SwitchOobIpConfig object to a map representation for JSON marshaling.
func (s SwitchOobIpConfig) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, s.AdditionalProperties)
	if s.Gateway != nil {
		structMap["gateway"] = s.Gateway
	}
	if s.Ip != nil {
		structMap["ip"] = s.Ip
	}
	if s.Netmask != nil {
		structMap["netmask"] = s.Netmask
	}
	if s.Network != nil {
		structMap["network"] = s.Network
	}
	if s.Node1 != nil {
		structMap["node1"] = s.Node1.toMap()
	}
	if s.Type != nil {
		structMap["type"] = s.Type
	}
	if s.UseMgmtVrf != nil {
		structMap["use_mgmt_vrf"] = s.UseMgmtVrf
	}
	if s.UseMgmtVrfForHostOut != nil {
		structMap["use_mgmt_vrf_for_host_out"] = s.UseMgmtVrfForHostOut
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for SwitchOobIpConfig.
// It customizes the JSON unmarshaling process for SwitchOobIpConfig objects.
func (s *SwitchOobIpConfig) UnmarshalJSON(input []byte) error {
	var temp tempSwitchOobIpConfig
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "gateway", "ip", "netmask", "network", "node1", "type", "use_mgmt_vrf", "use_mgmt_vrf_for_host_out")
	if err != nil {
		return err
	}
	s.AdditionalProperties = additionalProperties

	s.Gateway = temp.Gateway
	s.Ip = temp.Ip
	s.Netmask = temp.Netmask
	s.Network = temp.Network
	s.Node1 = temp.Node1
	s.Type = temp.Type
	s.UseMgmtVrf = temp.UseMgmtVrf
	s.UseMgmtVrfForHostOut = temp.UseMgmtVrfForHostOut
	return nil
}

// tempSwitchOobIpConfig is a temporary struct used for validating the fields of SwitchOobIpConfig.
type tempSwitchOobIpConfig struct {
	Gateway              *string                 `json:"gateway,omitempty"`
	Ip                   *string                 `json:"ip,omitempty"`
	Netmask              *string                 `json:"netmask,omitempty"`
	Network              *string                 `json:"network,omitempty"`
	Node1                *SwitchOobIpConfigNode1 `json:"node1,omitempty"`
	Type                 *IpTypeEnum             `json:"type,omitempty"`
	UseMgmtVrf           *bool                   `json:"use_mgmt_vrf,omitempty"`
	UseMgmtVrfForHostOut *bool                   `json:"use_mgmt_vrf_for_host_out,omitempty"`
}
