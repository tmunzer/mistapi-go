// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// SwitchOobIpConfigNode1 represents a SwitchOobIpConfigNode1 struct.
// Node1-specific out-of-band management IP configuration for switch HA clusters
type SwitchOobIpConfigNode1 struct {
	// Default gateway for the node1 out-of-band management interface when `type`==`static`
	Gateway *string `json:"gateway,omitempty"`
	// Static IPv4 address for the node1 out-of-band management interface when `type`==`static`
	Ip *string `json:"ip,omitempty"`
	// Used only if `subnet` is not specified in `networks`
	Netmask *string `json:"netmask,omitempty"`
	// Optional, the network to be used for mgmt
	Network *string `json:"network,omitempty"`
	// IP address assignment mode, either DHCP or static. enum: `dhcp`, `static`
	Type *IpTypeEnum `json:"type,omitempty"`
	// If supported on the platform. If enabled, DNS will be using this routing-instance, too. Ignored on AOS-CX
	UseMgmtVrf *bool `json:"use_mgmt_vrf,omitempty"`
	// Whether to use `mgmt_junos` for host-out traffic (NTP/TACPLUS/RADIUS/SYSLOG/SNMP), if alternative source network/ip is desired
	UseMgmtVrfForHostOut *bool                  `json:"use_mgmt_vrf_for_host_out,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for SwitchOobIpConfigNode1,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (s SwitchOobIpConfigNode1) String() string {
	return fmt.Sprintf(
		"SwitchOobIpConfigNode1[Gateway=%v, Ip=%v, Netmask=%v, Network=%v, Type=%v, UseMgmtVrf=%v, UseMgmtVrfForHostOut=%v, AdditionalProperties=%v]",
		s.Gateway, s.Ip, s.Netmask, s.Network, s.Type, s.UseMgmtVrf, s.UseMgmtVrfForHostOut, s.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for SwitchOobIpConfigNode1.
// It customizes the JSON marshaling process for SwitchOobIpConfigNode1 objects.
func (s SwitchOobIpConfigNode1) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(s.AdditionalProperties,
		"gateway", "ip", "netmask", "network", "type", "use_mgmt_vrf", "use_mgmt_vrf_for_host_out"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(s.toMap())
}

// toMap converts the SwitchOobIpConfigNode1 object to a map representation for JSON marshaling.
func (s SwitchOobIpConfigNode1) toMap() map[string]any {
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

// UnmarshalJSON implements the json.Unmarshaler interface for SwitchOobIpConfigNode1.
// It customizes the JSON unmarshaling process for SwitchOobIpConfigNode1 objects.
func (s *SwitchOobIpConfigNode1) UnmarshalJSON(input []byte) error {
	var temp tempSwitchOobIpConfigNode1
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "gateway", "ip", "netmask", "network", "type", "use_mgmt_vrf", "use_mgmt_vrf_for_host_out")
	if err != nil {
		return err
	}
	s.AdditionalProperties = additionalProperties

	s.Gateway = temp.Gateway
	s.Ip = temp.Ip
	s.Netmask = temp.Netmask
	s.Network = temp.Network
	s.Type = temp.Type
	s.UseMgmtVrf = temp.UseMgmtVrf
	s.UseMgmtVrfForHostOut = temp.UseMgmtVrfForHostOut
	return nil
}

// tempSwitchOobIpConfigNode1 is a temporary struct used for validating the fields of SwitchOobIpConfigNode1.
type tempSwitchOobIpConfigNode1 struct {
	Gateway              *string     `json:"gateway,omitempty"`
	Ip                   *string     `json:"ip,omitempty"`
	Netmask              *string     `json:"netmask,omitempty"`
	Network              *string     `json:"network,omitempty"`
	Type                 *IpTypeEnum `json:"type,omitempty"`
	UseMgmtVrf           *bool       `json:"use_mgmt_vrf,omitempty"`
	UseMgmtVrfForHostOut *bool       `json:"use_mgmt_vrf_for_host_out,omitempty"`
}
