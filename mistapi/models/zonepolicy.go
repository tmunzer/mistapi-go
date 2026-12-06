// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"strings"
)

// Zonepolicy represents a Zonepolicy struct.
// Org-level zone policy that allows or denies traffic from source zones to destination zones for tenants and services
type Zonepolicy struct {
	// Policy action value that either allows or denies matching traffic. enum: `allow`, `deny`
	Action *AllowDenyEnum `json:"action,omitempty"`
	// When the object has been created, in epoch
	CreatedTime *float64 `json:"created_time,omitempty"`
	// Unique string values returned or accepted by this schema
	FromZones []string `json:"from_zones"`
	// Unique ID of the object instance in the Mist Organization
	Id *uuid.UUID `json:"id,omitempty"`
	// When the object has been modified for the last time, in epoch
	ModifiedTime *float64 `json:"modified_time,omitempty"`
	// Display name of the zone policy
	Name string `json:"name"`
	// Unique identifier of a Mist organization
	OrgId *uuid.UUID `json:"org_id,omitempty"`
	// Unique string values returned or accepted by this schema
	Services []string `json:"services"`
	// Unique string values returned or accepted by this schema
	Tenants []string `json:"tenants,omitempty"`
	// Unique string values returned or accepted by this schema
	ToZones              []string               `json:"to_zones"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for Zonepolicy,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (z Zonepolicy) String() string {
	return fmt.Sprintf(
		"Zonepolicy[Action=%v, CreatedTime=%v, FromZones=%v, Id=%v, ModifiedTime=%v, Name=%v, OrgId=%v, Services=%v, Tenants=%v, ToZones=%v, AdditionalProperties=%v]",
		z.Action, z.CreatedTime, z.FromZones, z.Id, z.ModifiedTime, z.Name, z.OrgId, z.Services, z.Tenants, z.ToZones, z.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for Zonepolicy.
// It customizes the JSON marshaling process for Zonepolicy objects.
func (z Zonepolicy) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(z.AdditionalProperties,
		"action", "created_time", "from_zones", "id", "modified_time", "name", "org_id", "services", "tenants", "to_zones"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(z.toMap())
}

// toMap converts the Zonepolicy object to a map representation for JSON marshaling.
func (z Zonepolicy) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, z.AdditionalProperties)
	if z.Action != nil {
		structMap["action"] = z.Action
	}
	if z.CreatedTime != nil {
		structMap["created_time"] = z.CreatedTime
	}
	structMap["from_zones"] = z.FromZones
	if z.Id != nil {
		structMap["id"] = z.Id
	}
	if z.ModifiedTime != nil {
		structMap["modified_time"] = z.ModifiedTime
	}
	structMap["name"] = z.Name
	if z.OrgId != nil {
		structMap["org_id"] = z.OrgId
	}
	structMap["services"] = z.Services
	if z.Tenants != nil {
		structMap["tenants"] = z.Tenants
	}
	structMap["to_zones"] = z.ToZones
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for Zonepolicy.
// It customizes the JSON unmarshaling process for Zonepolicy objects.
func (z *Zonepolicy) UnmarshalJSON(input []byte) error {
	var temp tempZonepolicy
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	err = temp.validate()
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "action", "created_time", "from_zones", "id", "modified_time", "name", "org_id", "services", "tenants", "to_zones")
	if err != nil {
		return err
	}
	z.AdditionalProperties = additionalProperties

	z.Action = temp.Action
	z.CreatedTime = temp.CreatedTime
	z.FromZones = *temp.FromZones
	z.Id = temp.Id
	z.ModifiedTime = temp.ModifiedTime
	z.Name = *temp.Name
	z.OrgId = temp.OrgId
	z.Services = *temp.Services
	z.Tenants = temp.Tenants
	z.ToZones = *temp.ToZones
	return nil
}

// tempZonepolicy is a temporary struct used for validating the fields of Zonepolicy.
type tempZonepolicy struct {
	Action       *AllowDenyEnum `json:"action,omitempty"`
	CreatedTime  *float64       `json:"created_time,omitempty"`
	FromZones    *[]string      `json:"from_zones"`
	Id           *uuid.UUID     `json:"id,omitempty"`
	ModifiedTime *float64       `json:"modified_time,omitempty"`
	Name         *string        `json:"name"`
	OrgId        *uuid.UUID     `json:"org_id,omitempty"`
	Services     *[]string      `json:"services"`
	Tenants      []string       `json:"tenants,omitempty"`
	ToZones      *[]string      `json:"to_zones"`
}

func (z *tempZonepolicy) validate() error {
	var errs []string
	if z.FromZones == nil {
		errs = append(errs, "required field `from_zones` is missing for type `zonepolicy`")
	}
	if z.Name == nil {
		errs = append(errs, "required field `name` is missing for type `zonepolicy`")
	}
	if z.Services == nil {
		errs = append(errs, "required field `services` is missing for type `zonepolicy`")
	}
	if z.ToZones == nil {
		errs = append(errs, "required field `to_zones` is missing for type `zonepolicy`")
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "\n"))
}
