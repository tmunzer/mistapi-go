// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// ResponseInventoryUpdateModel represents a ResponseInventoryUpdateModel struct.
// Result of an inventory model update. `reason` is parallel to `error` and gives the failure reason for each failed MAC address
type ResponseInventoryUpdateModel struct {
	// MAC addresses of the devices whose model could not be updated
	Error []string `json:"error"`
	// Failure reason for each entry of `error`, in the same order. Possible values: `does not exist`, `model already resolved` (device already onboarded), `invalid model for <chassis>`, `model is required`, `invalid or missing mac`
	Reason []string `json:"reason"`
	// MAC addresses of the devices whose model was updated
	Success              []string               `json:"success"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for ResponseInventoryUpdateModel,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (r ResponseInventoryUpdateModel) String() string {
	return fmt.Sprintf(
		"ResponseInventoryUpdateModel[Error=%v, Reason=%v, Success=%v, AdditionalProperties=%v]",
		r.Error, r.Reason, r.Success, r.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for ResponseInventoryUpdateModel.
// It customizes the JSON marshaling process for ResponseInventoryUpdateModel objects.
func (r ResponseInventoryUpdateModel) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(r.AdditionalProperties,
		"error", "reason", "success"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(r.toMap())
}

// toMap converts the ResponseInventoryUpdateModel object to a map representation for JSON marshaling.
func (r ResponseInventoryUpdateModel) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, r.AdditionalProperties)
	structMap["error"] = r.Error
	structMap["reason"] = r.Reason
	structMap["success"] = r.Success
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for ResponseInventoryUpdateModel.
// It customizes the JSON unmarshaling process for ResponseInventoryUpdateModel objects.
func (r *ResponseInventoryUpdateModel) UnmarshalJSON(input []byte) error {
	var temp tempResponseInventoryUpdateModel
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	err = temp.validate()
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "error", "reason", "success")
	if err != nil {
		return err
	}
	r.AdditionalProperties = additionalProperties

	r.Error = *temp.Error
	r.Reason = *temp.Reason
	r.Success = *temp.Success
	return nil
}

// tempResponseInventoryUpdateModel is a temporary struct used for validating the fields of ResponseInventoryUpdateModel.
type tempResponseInventoryUpdateModel struct {
	Error   *[]string `json:"error"`
	Reason  *[]string `json:"reason"`
	Success *[]string `json:"success"`
}

func (r *tempResponseInventoryUpdateModel) validate() error {
	var errs []string
	if r.Error == nil {
		errs = append(errs, "required field `error` is missing for type `response_inventory_update_model`")
	}
	if r.Reason == nil {
		errs = append(errs, "required field `reason` is missing for type `response_inventory_update_model`")
	}
	if r.Success == nil {
		errs = append(errs, "required field `success` is missing for type `response_inventory_update_model`")
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "\n"))
}
