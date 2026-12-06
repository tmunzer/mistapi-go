// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// InventoryUpdateModel represents a InventoryUpdateModel struct.
// Intended model for a common-hardware device that has not onboarded yet
type InventoryUpdateModel struct {
	// MAC address of the device
	Mac string `json:"mac"`
	// Intended model of the device. Must be a model supported by the device's current common-hardware chassis
	Model                string                 `json:"model"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for InventoryUpdateModel,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (i InventoryUpdateModel) String() string {
	return fmt.Sprintf(
		"InventoryUpdateModel[Mac=%v, Model=%v, AdditionalProperties=%v]",
		i.Mac, i.Model, i.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for InventoryUpdateModel.
// It customizes the JSON marshaling process for InventoryUpdateModel objects.
func (i InventoryUpdateModel) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(i.AdditionalProperties,
		"mac", "model"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(i.toMap())
}

// toMap converts the InventoryUpdateModel object to a map representation for JSON marshaling.
func (i InventoryUpdateModel) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, i.AdditionalProperties)
	structMap["mac"] = i.Mac
	structMap["model"] = i.Model
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for InventoryUpdateModel.
// It customizes the JSON unmarshaling process for InventoryUpdateModel objects.
func (i *InventoryUpdateModel) UnmarshalJSON(input []byte) error {
	var temp tempInventoryUpdateModel
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	err = temp.validate()
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "mac", "model")
	if err != nil {
		return err
	}
	i.AdditionalProperties = additionalProperties

	i.Mac = *temp.Mac
	i.Model = *temp.Model
	return nil
}

// tempInventoryUpdateModel is a temporary struct used for validating the fields of InventoryUpdateModel.
type tempInventoryUpdateModel struct {
	Mac   *string `json:"mac"`
	Model *string `json:"model"`
}

func (i *tempInventoryUpdateModel) validate() error {
	var errs []string
	if i.Mac == nil {
		errs = append(errs, "required field `mac` is missing for type `inventory_update_model`")
	}
	if i.Model == nil {
		errs = append(errs, "required field `model` is missing for type `inventory_update_model`")
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "\n"))
}
