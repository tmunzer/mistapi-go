// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// ExtraRoute represents a ExtraRoute struct.
// IPv4 static route settings for a destination prefix
type ExtraRoute struct {
	// Whether to install a discard route; this takes precedence over next-hop settings
	Discard *bool `json:"discard,omitempty"`
	// Route metric for the IPv4 static route
	Metric Optional[int] `json:"metric"`
	// Qualified next-hop settings keyed by IPv4 next-hop address
	NextQualified map[string]ExtraRouteNextQualifiedProperties `json:"next_qualified,omitempty"`
	// Whether to prevent recursive next-hop resolution for the IPv4 static route
	NoResolve *bool `json:"no_resolve,omitempty"`
	// Route preference for the IPv4 static route
	Preference Optional[int] `json:"preference"`
	// Optional route tag usable by routing policy. AOS-CX supports `1-4294967295`
	Tag Optional[int] `json:"tag"`
	// Next-hop IP address. Can be a single IP address or an array of IP addresses for ECMP (Equal-Cost Multi-Path) load balancing across multiple next-hops.
	Via                  *NextHopVia            `json:"via,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for ExtraRoute,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (e ExtraRoute) String() string {
	return fmt.Sprintf(
		"ExtraRoute[Discard=%v, Metric=%v, NextQualified=%v, NoResolve=%v, Preference=%v, Tag=%v, Via=%v, AdditionalProperties=%v]",
		e.Discard, e.Metric, e.NextQualified, e.NoResolve, e.Preference, e.Tag, e.Via, e.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for ExtraRoute.
// It customizes the JSON marshaling process for ExtraRoute objects.
func (e ExtraRoute) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(e.AdditionalProperties,
		"discard", "metric", "next_qualified", "no_resolve", "preference", "tag", "via"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(e.toMap())
}

// toMap converts the ExtraRoute object to a map representation for JSON marshaling.
func (e ExtraRoute) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, e.AdditionalProperties)
	if e.Discard != nil {
		structMap["discard"] = e.Discard
	}
	if e.Metric.IsValueSet() {
		if e.Metric.Value() != nil {
			structMap["metric"] = e.Metric.Value()
		} else {
			structMap["metric"] = nil
		}
	}
	if e.NextQualified != nil {
		structMap["next_qualified"] = e.NextQualified
	}
	if e.NoResolve != nil {
		structMap["no_resolve"] = e.NoResolve
	}
	if e.Preference.IsValueSet() {
		if e.Preference.Value() != nil {
			structMap["preference"] = e.Preference.Value()
		} else {
			structMap["preference"] = nil
		}
	}
	if e.Tag.IsValueSet() {
		if e.Tag.Value() != nil {
			structMap["tag"] = e.Tag.Value()
		} else {
			structMap["tag"] = nil
		}
	}
	if e.Via != nil {
		structMap["via"] = e.Via.toMap()
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for ExtraRoute.
// It customizes the JSON unmarshaling process for ExtraRoute objects.
func (e *ExtraRoute) UnmarshalJSON(input []byte) error {
	var temp tempExtraRoute
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "discard", "metric", "next_qualified", "no_resolve", "preference", "tag", "via")
	if err != nil {
		return err
	}
	e.AdditionalProperties = additionalProperties

	e.Discard = temp.Discard
	e.Metric = temp.Metric
	e.NextQualified = temp.NextQualified
	e.NoResolve = temp.NoResolve
	e.Preference = temp.Preference
	e.Tag = temp.Tag
	e.Via = temp.Via
	return nil
}

// tempExtraRoute is a temporary struct used for validating the fields of ExtraRoute.
type tempExtraRoute struct {
	Discard       *bool                                        `json:"discard,omitempty"`
	Metric        Optional[int]                                `json:"metric"`
	NextQualified map[string]ExtraRouteNextQualifiedProperties `json:"next_qualified,omitempty"`
	NoResolve     *bool                                        `json:"no_resolve,omitempty"`
	Preference    Optional[int]                                `json:"preference"`
	Tag           Optional[int]                                `json:"tag"`
	Via           *NextHopVia                                  `json:"via,omitempty"`
}
