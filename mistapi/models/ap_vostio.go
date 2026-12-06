// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// ApVostio represents a ApVostio struct.
// Vostio (ASSA ABLOY) ZigBee networks. Only relevant when `zigbee_config.type`==`vostio`. After registering a network/building in the ASSA ABLOY Vostio portal, the admin provides its netId, broker and Network (mTLS) credential here, one entry per building
type ApVostio struct {
	// Property key is the network_id (netId, Vostio network/building id)
	Networks             map[string]ApVostioNetwork `json:"networks,omitempty"`
	AdditionalProperties map[string]interface{}     `json:"_"`
}

// String implements the fmt.Stringer interface for ApVostio,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (a ApVostio) String() string {
	return fmt.Sprintf(
		"ApVostio[Networks=%v, AdditionalProperties=%v]",
		a.Networks, a.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for ApVostio.
// It customizes the JSON marshaling process for ApVostio objects.
func (a ApVostio) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(a.AdditionalProperties,
		"networks"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(a.toMap())
}

// toMap converts the ApVostio object to a map representation for JSON marshaling.
func (a ApVostio) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, a.AdditionalProperties)
	if a.Networks != nil {
		structMap["networks"] = a.Networks
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for ApVostio.
// It customizes the JSON unmarshaling process for ApVostio objects.
func (a *ApVostio) UnmarshalJSON(input []byte) error {
	var temp tempApVostio
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "networks")
	if err != nil {
		return err
	}
	a.AdditionalProperties = additionalProperties

	a.Networks = temp.Networks
	return nil
}

// tempApVostio is a temporary struct used for validating the fields of ApVostio.
type tempApVostio struct {
	Networks map[string]ApVostioNetwork `json:"networks,omitempty"`
}
