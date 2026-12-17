// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// SwitchRadiusConfig represents a SwitchRadiusConfig struct.
// Switch RADIUS authentication and accounting configuration
type SwitchRadiusConfig struct {
	// Whether immediate RADIUS accounting updates are sent
	AcctImmediateUpdate *bool `json:"acct_immediate_update,omitempty"`
	// How frequently should interim accounting be reported, 60-65535. default is 0 (use one specified in Access-Accept request from RADIUS Server). Very frequent messages can affect the performance of the RADIUS server, 600 and up is recommended when enabled
	AcctInterimInterval *int `json:"acct_interim_interval,omitempty"`
	// List of RADIUS accounting servers
	AcctServers []RadiusAcctServer `json:"acct_servers,omitempty"`
	// Selection strategy for RADIUS authentication servers. enum: `ordered`, `unordered`
	AuthServerSelection *SwitchRadiusConfigAuthServerSelectionEnum `json:"auth_server_selection,omitempty"`
	// List of RADIUS authentication servers
	AuthServers []RadiusAuthServer `json:"auth_servers,omitempty"`
	// RADIUS auth session retries
	AuthServersRetries *int `json:"auth_servers_retries,omitempty"`
	// RADIUS auth session timeout
	AuthServersTimeout *int `json:"auth_servers_timeout,omitempty"`
	// Whether RADIUS Change of Authorization (CoA) is enabled
	CoaEnabled *bool `json:"coa_enabled,omitempty"`
	// RADIUS CoA Port, value from 1 to 65535, default is 3799
	CoaPort *RadiusCoaPort `json:"coa_port,omitempty"`
	// Whether port-access RADIUS is enabled
	Enabled *bool `json:"enabled,omitempty"`
	// Whether fast 802.1X timers are enabled for RADIUS authentication
	FastDot1xTimers *bool `json:"fast_dot1x_timers,omitempty"`
	// Use `network`or `source_ip`. Which network the RADIUS server resides, if there's static IP for this network, we'd use it as source-ip
	Network *string `json:"network,omitempty"`
	// By default, when a hostname is used for RADIUS, the hostname is resolved into an IP when generating configs, and failures to resolve prevent the config from being pushed. Set to `true` to not resolve the RADIUS hostname
	NoResolveRadiusHostname *bool `json:"no_resolve_radius_hostname,omitempty"`
	// Use `network` or `source_ip`. Explicit source IP address for RADIUS traffic
	SourceIp             *string                `json:"source_ip,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for SwitchRadiusConfig,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (s SwitchRadiusConfig) String() string {
	return fmt.Sprintf(
		"SwitchRadiusConfig[AcctImmediateUpdate=%v, AcctInterimInterval=%v, AcctServers=%v, AuthServerSelection=%v, AuthServers=%v, AuthServersRetries=%v, AuthServersTimeout=%v, CoaEnabled=%v, CoaPort=%v, Enabled=%v, FastDot1xTimers=%v, Network=%v, NoResolveRadiusHostname=%v, SourceIp=%v, AdditionalProperties=%v]",
		s.AcctImmediateUpdate, s.AcctInterimInterval, s.AcctServers, s.AuthServerSelection, s.AuthServers, s.AuthServersRetries, s.AuthServersTimeout, s.CoaEnabled, s.CoaPort, s.Enabled, s.FastDot1xTimers, s.Network, s.NoResolveRadiusHostname, s.SourceIp, s.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for SwitchRadiusConfig.
// It customizes the JSON marshaling process for SwitchRadiusConfig objects.
func (s SwitchRadiusConfig) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(s.AdditionalProperties,
		"acct_immediate_update", "acct_interim_interval", "acct_servers", "auth_server_selection", "auth_servers", "auth_servers_retries", "auth_servers_timeout", "coa_enabled", "coa_port", "enabled", "fast_dot1x_timers", "network", "no_resolve_radius_hostname", "source_ip"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(s.toMap())
}

// toMap converts the SwitchRadiusConfig object to a map representation for JSON marshaling.
func (s SwitchRadiusConfig) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, s.AdditionalProperties)
	if s.AcctImmediateUpdate != nil {
		structMap["acct_immediate_update"] = s.AcctImmediateUpdate
	}
	if s.AcctInterimInterval != nil {
		structMap["acct_interim_interval"] = s.AcctInterimInterval
	}
	if s.AcctServers != nil {
		structMap["acct_servers"] = s.AcctServers
	}
	if s.AuthServerSelection != nil {
		structMap["auth_server_selection"] = s.AuthServerSelection
	}
	if s.AuthServers != nil {
		structMap["auth_servers"] = s.AuthServers
	}
	if s.AuthServersRetries != nil {
		structMap["auth_servers_retries"] = s.AuthServersRetries
	}
	if s.AuthServersTimeout != nil {
		structMap["auth_servers_timeout"] = s.AuthServersTimeout
	}
	if s.CoaEnabled != nil {
		structMap["coa_enabled"] = s.CoaEnabled
	}
	if s.CoaPort != nil {
		structMap["coa_port"] = s.CoaPort.toMap()
	}
	if s.Enabled != nil {
		structMap["enabled"] = s.Enabled
	}
	if s.FastDot1xTimers != nil {
		structMap["fast_dot1x_timers"] = s.FastDot1xTimers
	}
	if s.Network != nil {
		structMap["network"] = s.Network
	}
	if s.NoResolveRadiusHostname != nil {
		structMap["no_resolve_radius_hostname"] = s.NoResolveRadiusHostname
	}
	if s.SourceIp != nil {
		structMap["source_ip"] = s.SourceIp
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for SwitchRadiusConfig.
// It customizes the JSON unmarshaling process for SwitchRadiusConfig objects.
func (s *SwitchRadiusConfig) UnmarshalJSON(input []byte) error {
	var temp tempSwitchRadiusConfig
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "acct_immediate_update", "acct_interim_interval", "acct_servers", "auth_server_selection", "auth_servers", "auth_servers_retries", "auth_servers_timeout", "coa_enabled", "coa_port", "enabled", "fast_dot1x_timers", "network", "no_resolve_radius_hostname", "source_ip")
	if err != nil {
		return err
	}
	s.AdditionalProperties = additionalProperties

	s.AcctImmediateUpdate = temp.AcctImmediateUpdate
	s.AcctInterimInterval = temp.AcctInterimInterval
	s.AcctServers = temp.AcctServers
	s.AuthServerSelection = temp.AuthServerSelection
	s.AuthServers = temp.AuthServers
	s.AuthServersRetries = temp.AuthServersRetries
	s.AuthServersTimeout = temp.AuthServersTimeout
	s.CoaEnabled = temp.CoaEnabled
	s.CoaPort = temp.CoaPort
	s.Enabled = temp.Enabled
	s.FastDot1xTimers = temp.FastDot1xTimers
	s.Network = temp.Network
	s.NoResolveRadiusHostname = temp.NoResolveRadiusHostname
	s.SourceIp = temp.SourceIp
	return nil
}

// tempSwitchRadiusConfig is a temporary struct used for validating the fields of SwitchRadiusConfig.
type tempSwitchRadiusConfig struct {
	AcctImmediateUpdate     *bool                                      `json:"acct_immediate_update,omitempty"`
	AcctInterimInterval     *int                                       `json:"acct_interim_interval,omitempty"`
	AcctServers             []RadiusAcctServer                         `json:"acct_servers,omitempty"`
	AuthServerSelection     *SwitchRadiusConfigAuthServerSelectionEnum `json:"auth_server_selection,omitempty"`
	AuthServers             []RadiusAuthServer                         `json:"auth_servers,omitempty"`
	AuthServersRetries      *int                                       `json:"auth_servers_retries,omitempty"`
	AuthServersTimeout      *int                                       `json:"auth_servers_timeout,omitempty"`
	CoaEnabled              *bool                                      `json:"coa_enabled,omitempty"`
	CoaPort                 *RadiusCoaPort                             `json:"coa_port,omitempty"`
	Enabled                 *bool                                      `json:"enabled,omitempty"`
	FastDot1xTimers         *bool                                      `json:"fast_dot1x_timers,omitempty"`
	Network                 *string                                    `json:"network,omitempty"`
	NoResolveRadiusHostname *bool                                      `json:"no_resolve_radius_hostname,omitempty"`
	SourceIp                *string                                    `json:"source_ip,omitempty"`
}
