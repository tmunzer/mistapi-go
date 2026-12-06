// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"errors"
	"fmt"
)

// SwitchNetworkMulticastDisablePim represents a SwitchNetworkMulticastDisablePim struct.
// This is a container for one-of cases.
type SwitchNetworkMulticastDisablePim struct {
	value     any
	isBoolean bool
	isString  bool
}

// String implements the fmt.Stringer interface for SwitchNetworkMulticastDisablePim,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (s SwitchNetworkMulticastDisablePim) String() string {
	return fmt.Sprintf("%v", s.value)
}

// MarshalJSON implements the json.Marshaler interface for SwitchNetworkMulticastDisablePim.
// It customizes the JSON marshaling process for SwitchNetworkMulticastDisablePim objects.
func (s SwitchNetworkMulticastDisablePim) MarshalJSON() (
	[]byte,
	error) {
	if s.value == nil {
		return nil, errors.New("No underlying type is set. Please use any of the `models.SwitchNetworkMulticastDisablePimContainer.From*` functions to initialize the SwitchNetworkMulticastDisablePim object.")
	}
	return json.Marshal(s.toMap())
}

// toMap converts the SwitchNetworkMulticastDisablePim object to a map representation for JSON marshaling.
func (s *SwitchNetworkMulticastDisablePim) toMap() any {
	switch obj := s.value.(type) {
	case *bool:
		return *obj
	case *string:
		return *obj
	}
	return nil
}

// UnmarshalJSON implements the json.Unmarshaler interface for SwitchNetworkMulticastDisablePim.
// It customizes the JSON unmarshaling process for SwitchNetworkMulticastDisablePim objects.
func (s *SwitchNetworkMulticastDisablePim) UnmarshalJSON(input []byte) error {
	result, err := UnmarshallOneOf(input,
		NewTypeHolder(new(bool), false, &s.isBoolean),
		NewTypeHolder(new(string), false, &s.isString),
	)

	s.value = result
	return err
}

func (s *SwitchNetworkMulticastDisablePim) AsBoolean() (
	*bool,
	bool) {
	if !s.isBoolean {
		return nil, false
	}
	return s.value.(*bool), true
}

func (s *SwitchNetworkMulticastDisablePim) AsString() (
	*string,
	bool) {
	if !s.isString {
		return nil, false
	}
	return s.value.(*string), true
}

// internalSwitchNetworkMulticastDisablePim represents a switchNetworkMulticastDisablePim struct.
// This is a container for one-of cases.
type internalSwitchNetworkMulticastDisablePim struct{}

var SwitchNetworkMulticastDisablePimContainer internalSwitchNetworkMulticastDisablePim

// The internalSwitchNetworkMulticastDisablePim instance, wrapping the provided bool value.
func (s *internalSwitchNetworkMulticastDisablePim) FromBoolean(val bool) SwitchNetworkMulticastDisablePim {
	return SwitchNetworkMulticastDisablePim{value: &val}
}

// The internalSwitchNetworkMulticastDisablePim instance, wrapping the provided string value.
func (s *internalSwitchNetworkMulticastDisablePim) FromString(val string) SwitchNetworkMulticastDisablePim {
	return SwitchNetworkMulticastDisablePim{value: &val}
}
