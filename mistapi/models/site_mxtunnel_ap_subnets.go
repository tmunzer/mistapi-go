// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"errors"
	"fmt"
)

// SiteMxtunnelApSubnets represents a SiteMxtunnelApSubnets struct.
// List of subnets where we allow AP to establish Mist Tunnels from. Also accepts an empty string when the Mist UI leaves the field unset (it writes "" instead of null).
type SiteMxtunnelApSubnets struct {
	value           any
	isArrayOfString bool
	isString        bool
}

// String implements the fmt.Stringer interface for SiteMxtunnelApSubnets,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (s SiteMxtunnelApSubnets) String() string {
	return fmt.Sprintf("%v", s.value)
}

// MarshalJSON implements the json.Marshaler interface for SiteMxtunnelApSubnets.
// It customizes the JSON marshaling process for SiteMxtunnelApSubnets objects.
func (s SiteMxtunnelApSubnets) MarshalJSON() (
	[]byte,
	error) {
	if s.value == nil {
		return nil, errors.New("No underlying type is set. Please use any of the `models.SiteMxtunnelApSubnetsContainer.From*` functions to initialize the SiteMxtunnelApSubnets object.")
	}
	return json.Marshal(s.toMap())
}

// toMap converts the SiteMxtunnelApSubnets object to a map representation for JSON marshaling.
func (s *SiteMxtunnelApSubnets) toMap() any {
	switch obj := s.value.(type) {
	case *[]string:
		return *obj
	case *string:
		return *obj
	}
	return nil
}

// UnmarshalJSON implements the json.Unmarshaler interface for SiteMxtunnelApSubnets.
// It customizes the JSON unmarshaling process for SiteMxtunnelApSubnets objects.
func (s *SiteMxtunnelApSubnets) UnmarshalJSON(input []byte) error {
	result, err := UnmarshallAnyOf(input,
		NewTypeHolder(new([]string), false, &s.isArrayOfString),
		NewTypeHolder(new(string), false, &s.isString),
	)

	s.value = result
	return err
}

func (s *SiteMxtunnelApSubnets) AsArrayOfString() (
	*[]string,
	bool) {
	if !s.isArrayOfString {
		return nil, false
	}
	return s.value.(*[]string), true
}

func (s *SiteMxtunnelApSubnets) AsString() (
	*string,
	bool) {
	if !s.isString {
		return nil, false
	}
	return s.value.(*string), true
}

// internalSiteMxtunnelApSubnets represents a siteMxtunnelApSubnets struct.
// List of subnets where we allow AP to establish Mist Tunnels from. Also accepts an empty string when the Mist UI leaves the field unset (it writes "" instead of null).
type internalSiteMxtunnelApSubnets struct{}

var SiteMxtunnelApSubnetsContainer internalSiteMxtunnelApSubnets

// The internalSiteMxtunnelApSubnets instance, wrapping the provided []string value.
func (s *internalSiteMxtunnelApSubnets) FromArrayOfString(val []string) SiteMxtunnelApSubnets {
	return SiteMxtunnelApSubnets{value: &val}
}

// The internalSiteMxtunnelApSubnets instance, wrapping the provided string value.
func (s *internalSiteMxtunnelApSubnets) FromString(val string) SiteMxtunnelApSubnets {
	return SiteMxtunnelApSubnets{value: &val}
}
