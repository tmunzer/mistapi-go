// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// SwitchMatchingRule represents a SwitchMatchingRule struct.
// Property key defines the type of matching, value is the string to match. e.g:
// * `match_name[0:3]`: switch name must match the first 3 letters of the property value
// * `match_name[2:6]`: switch name must match the property value from the 2nd to the 6th letter
// * `match_model[0-8]`: switch model must match the first 8 letters of the property value
// * `match_role`: switch role must match the property value
type SwitchMatchingRule struct {
	// additional CLI commands to append to the generated Junos config. **Note**: no check is done
	AdditionalConfigCmds []string `json:"additional_config_cmds,omitempty"`
	// AOS-CX only. VLAN IDs reserved for routed-only ports/L3 LAGs; set when no range exists or to avoid data-VLAN conflicts. Format `N-M` (empty string means unset) with 2 <= N < M <= 4094 (M <= 4090 for 10000). Inclusive range size limits: at most 256 IDs for 8320, and at most 1280 IDs for 8325/8325H/10000. When unset/invalid, 6200 silently emits `4041-4094`; the `4041-4094` defaults of 8320/8325/8325H and `4019-4090` of 10000 are factory-only
	AoscxInternalVlanRange *string `json:"aoscx_internal_vlan_range,omitempty"`
	// Port usage to assign to switch ports without any port usage assigned. Default: `default` to preserve default behavior
	DefaultPortUsage *string `json:"default_port_usage,omitempty"`
	// In-Band Management interface configuration
	IpConfig *SwitchMatchingRuleIpConfig `json:"ip_config,omitempty"`
	// Rule name. WARNING: the name `default` is reserved and can only be used for the last rule in the list
	Name *string `json:"name,omitempty"`
	// Out-of-Band Management interface configuration
	OobIpConfig *SwitchMatchingRuleOobIpConfig `json:"oob_ip_config,omitempty"`
	// Property key is the port name or range (e.g. "ge-0/0/0-10")
	PortConfig map[string]JunosPortConfig `json:"port_config,omitempty"`
	// Property key is the port mirroring instance name. `port_mirroring` can be added under device/site settings. It takes interface and ports as input for ingress, interface as input for egress and can take interface and port as output. A maximum 4 mirroring ports is allowed
	PortMirroring map[string]SwitchPortMirroringProperty `json:"port_mirroring,omitempty"`
	// Switch spanning-tree protocol configuration
	StpConfig *SwitchStpConfig `json:"stp_config,omitempty"`
	// Switch management-plane access and proxy settings
	SwitchMgmt           *SwitchMgmt       `json:"switch_mgmt,omitempty"`
	AdditionalProperties map[string]string `json:"_"`
}

// String implements the fmt.Stringer interface for SwitchMatchingRule,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (s SwitchMatchingRule) String() string {
	return fmt.Sprintf(
		"SwitchMatchingRule[AdditionalConfigCmds=%v, AoscxInternalVlanRange=%v, DefaultPortUsage=%v, IpConfig=%v, Name=%v, OobIpConfig=%v, PortConfig=%v, PortMirroring=%v, StpConfig=%v, SwitchMgmt=%v, AdditionalProperties=%v]",
		s.AdditionalConfigCmds, s.AoscxInternalVlanRange, s.DefaultPortUsage, s.IpConfig, s.Name, s.OobIpConfig, s.PortConfig, s.PortMirroring, s.StpConfig, s.SwitchMgmt, s.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for SwitchMatchingRule.
// It customizes the JSON marshaling process for SwitchMatchingRule objects.
func (s SwitchMatchingRule) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(s.AdditionalProperties,
		"additional_config_cmds", "aoscx_internal_vlan_range", "default_port_usage", "ip_config", "name", "oob_ip_config", "port_config", "port_mirroring", "stp_config", "switch_mgmt"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(s.toMap())
}

// toMap converts the SwitchMatchingRule object to a map representation for JSON marshaling.
func (s SwitchMatchingRule) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, s.AdditionalProperties)
	if s.AdditionalConfigCmds != nil {
		structMap["additional_config_cmds"] = s.AdditionalConfigCmds
	}
	if s.AoscxInternalVlanRange != nil {
		structMap["aoscx_internal_vlan_range"] = s.AoscxInternalVlanRange
	}
	if s.DefaultPortUsage != nil {
		structMap["default_port_usage"] = s.DefaultPortUsage
	}
	if s.IpConfig != nil {
		structMap["ip_config"] = s.IpConfig.toMap()
	}
	if s.Name != nil {
		structMap["name"] = s.Name
	}
	if s.OobIpConfig != nil {
		structMap["oob_ip_config"] = s.OobIpConfig.toMap()
	}
	if s.PortConfig != nil {
		structMap["port_config"] = s.PortConfig
	}
	if s.PortMirroring != nil {
		structMap["port_mirroring"] = s.PortMirroring
	}
	if s.StpConfig != nil {
		structMap["stp_config"] = s.StpConfig.toMap()
	}
	if s.SwitchMgmt != nil {
		structMap["switch_mgmt"] = s.SwitchMgmt.toMap()
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for SwitchMatchingRule.
// It customizes the JSON unmarshaling process for SwitchMatchingRule objects.
func (s *SwitchMatchingRule) UnmarshalJSON(input []byte) error {
	var temp tempSwitchMatchingRule
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[string](input, "additional_config_cmds", "aoscx_internal_vlan_range", "default_port_usage", "ip_config", "name", "oob_ip_config", "port_config", "port_mirroring", "stp_config", "switch_mgmt")
	if err != nil {
		return err
	}
	s.AdditionalProperties = additionalProperties

	s.AdditionalConfigCmds = temp.AdditionalConfigCmds
	s.AoscxInternalVlanRange = temp.AoscxInternalVlanRange
	s.DefaultPortUsage = temp.DefaultPortUsage
	s.IpConfig = temp.IpConfig
	s.Name = temp.Name
	s.OobIpConfig = temp.OobIpConfig
	s.PortConfig = temp.PortConfig
	s.PortMirroring = temp.PortMirroring
	s.StpConfig = temp.StpConfig
	s.SwitchMgmt = temp.SwitchMgmt
	return nil
}

// tempSwitchMatchingRule is a temporary struct used for validating the fields of SwitchMatchingRule.
type tempSwitchMatchingRule struct {
	AdditionalConfigCmds   []string                               `json:"additional_config_cmds,omitempty"`
	AoscxInternalVlanRange *string                                `json:"aoscx_internal_vlan_range,omitempty"`
	DefaultPortUsage       *string                                `json:"default_port_usage,omitempty"`
	IpConfig               *SwitchMatchingRuleIpConfig            `json:"ip_config,omitempty"`
	Name                   *string                                `json:"name,omitempty"`
	OobIpConfig            *SwitchMatchingRuleOobIpConfig         `json:"oob_ip_config,omitempty"`
	PortConfig             map[string]JunosPortConfig             `json:"port_config,omitempty"`
	PortMirroring          map[string]SwitchPortMirroringProperty `json:"port_mirroring,omitempty"`
	StpConfig              *SwitchStpConfig                       `json:"stp_config,omitempty"`
	SwitchMgmt             *SwitchMgmt                            `json:"switch_mgmt,omitempty"`
}
