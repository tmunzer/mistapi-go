// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// ApVostioNetwork represents a ApVostioNetwork struct.
// Vostio network (building) broker and mTLS credential
type ApVostioNetwork struct {
	// Vostio MQTT broker endpoint
	BrokerEndpoint *string `json:"broker_endpoint,omitempty"`
	// Network certificate (mTLS client certificate)
	ClientCert *string `json:"client_cert,omitempty"`
	// Network key (mTLS client key). Secret, write-only
	ClientKey *string `json:"client_key,omitempty"`
	// Human label for the building/network
	Name *string `json:"name,omitempty"`
	// MQTT/mTLS broker port
	Port                 *int                   `json:"port,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for ApVostioNetwork,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (a ApVostioNetwork) String() string {
	return fmt.Sprintf(
		"ApVostioNetwork[BrokerEndpoint=%v, ClientCert=%v, ClientKey=%v, Name=%v, Port=%v, AdditionalProperties=%v]",
		a.BrokerEndpoint, a.ClientCert, a.ClientKey, a.Name, a.Port, a.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for ApVostioNetwork.
// It customizes the JSON marshaling process for ApVostioNetwork objects.
func (a ApVostioNetwork) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(a.AdditionalProperties,
		"broker_endpoint", "client_cert", "client_key", "name", "port"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(a.toMap())
}

// toMap converts the ApVostioNetwork object to a map representation for JSON marshaling.
func (a ApVostioNetwork) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, a.AdditionalProperties)
	if a.BrokerEndpoint != nil {
		structMap["broker_endpoint"] = a.BrokerEndpoint
	}
	if a.ClientCert != nil {
		structMap["client_cert"] = a.ClientCert
	}
	if a.ClientKey != nil {
		structMap["client_key"] = a.ClientKey
	}
	if a.Name != nil {
		structMap["name"] = a.Name
	}
	if a.Port != nil {
		structMap["port"] = a.Port
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for ApVostioNetwork.
// It customizes the JSON unmarshaling process for ApVostioNetwork objects.
func (a *ApVostioNetwork) UnmarshalJSON(input []byte) error {
	var temp tempApVostioNetwork
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "broker_endpoint", "client_cert", "client_key", "name", "port")
	if err != nil {
		return err
	}
	a.AdditionalProperties = additionalProperties

	a.BrokerEndpoint = temp.BrokerEndpoint
	a.ClientCert = temp.ClientCert
	a.ClientKey = temp.ClientKey
	a.Name = temp.Name
	a.Port = temp.Port
	return nil
}

// tempApVostioNetwork is a temporary struct used for validating the fields of ApVostioNetwork.
type tempApVostioNetwork struct {
	BrokerEndpoint *string `json:"broker_endpoint,omitempty"`
	ClientCert     *string `json:"client_cert,omitempty"`
	ClientKey      *string `json:"client_key,omitempty"`
	Name           *string `json:"name,omitempty"`
	Port           *int    `json:"port,omitempty"`
}
