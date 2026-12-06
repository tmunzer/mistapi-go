// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// MapMazeMap represents a MapMazeMap struct.
// MazeMap map import configuration. Either `config` or `campus_id` is required, the request is rejected if both are absent
type MapMazeMap struct {
	// Optional. Identifier for a specific building within the campus
	BuildingId *string `json:"building_id,omitempty"`
	// Required if `config` is not provided. Identifier used to load the corresponding campus map
	CampusId *string `json:"campus_id,omitempty"`
	// Required if `campus_id` is not provided. The Web App Configuration identifier used to load the map's settings
	Config *string `json:"config,omitempty"`
	// Identifier for the floor to display when MazeMap loads
	FloorId string `json:"floor_id"`
	// Base URL of the MazeMap
	Url string `json:"url"`
	// The vendor ‘maze_map’. enum: `maze_map`
	VendorName string `json:"vendor_name"`
	// Optional. Access token required to load a private MazeMap
	ViewAccessToken      *string                `json:"view_access_token,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for MapMazeMap,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (m MapMazeMap) String() string {
	return fmt.Sprintf(
		"MapMazeMap[BuildingId=%v, CampusId=%v, Config=%v, FloorId=%v, Url=%v, VendorName=%v, ViewAccessToken=%v, AdditionalProperties=%v]",
		m.BuildingId, m.CampusId, m.Config, m.FloorId, m.Url, m.VendorName, m.ViewAccessToken, m.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for MapMazeMap.
// It customizes the JSON marshaling process for MapMazeMap objects.
func (m MapMazeMap) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(m.AdditionalProperties,
		"building_id", "campus_id", "config", "floor_id", "url", "vendor_name", "view_access_token"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(m.toMap())
}

// toMap converts the MapMazeMap object to a map representation for JSON marshaling.
func (m MapMazeMap) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, m.AdditionalProperties)
	if m.BuildingId != nil {
		structMap["building_id"] = m.BuildingId
	}
	if m.CampusId != nil {
		structMap["campus_id"] = m.CampusId
	}
	if m.Config != nil {
		structMap["config"] = m.Config
	}
	structMap["floor_id"] = m.FloorId
	structMap["url"] = m.Url
	structMap["vendor_name"] = m.VendorName
	if m.ViewAccessToken != nil {
		structMap["view_access_token"] = m.ViewAccessToken
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for MapMazeMap.
// It customizes the JSON unmarshaling process for MapMazeMap objects.
func (m *MapMazeMap) UnmarshalJSON(input []byte) error {
	var temp tempMapMazeMap
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	err = temp.validate()
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "building_id", "campus_id", "config", "floor_id", "url", "vendor_name", "view_access_token")
	if err != nil {
		return err
	}
	m.AdditionalProperties = additionalProperties

	m.BuildingId = temp.BuildingId
	m.CampusId = temp.CampusId
	m.Config = temp.Config
	m.FloorId = *temp.FloorId
	m.Url = *temp.Url
	m.VendorName = *temp.VendorName
	m.ViewAccessToken = temp.ViewAccessToken
	return nil
}

// tempMapMazeMap is a temporary struct used for validating the fields of MapMazeMap.
type tempMapMazeMap struct {
	BuildingId      *string `json:"building_id,omitempty"`
	CampusId        *string `json:"campus_id,omitempty"`
	Config          *string `json:"config,omitempty"`
	FloorId         *string `json:"floor_id"`
	Url             *string `json:"url"`
	VendorName      *string `json:"vendor_name"`
	ViewAccessToken *string `json:"view_access_token,omitempty"`
}

func (m *tempMapMazeMap) validate() error {
	var errs []string
	if m.FloorId == nil {
		errs = append(errs, "required field `floor_id` is missing for type `map_maze_map`")
	}
	if m.Url == nil {
		errs = append(errs, "required field `url` is missing for type `map_maze_map`")
	}
	if m.VendorName == nil {
		errs = append(errs, "required field `vendor_name` is missing for type `map_maze_map`")
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "\n"))
}
