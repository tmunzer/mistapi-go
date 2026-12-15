// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// ResponseSiteCallMetricsResults represents a ResponseSiteCallMetricsResults struct.
// Call metric values per aggregation interval
type ResponseSiteCallMetricsResults struct {
	// List of integer values
	NumCalls []int `json:"num_calls"`
	// List of integer values
	NumUsers             []int                  `json:"num_users"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for ResponseSiteCallMetricsResults,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (r ResponseSiteCallMetricsResults) String() string {
	return fmt.Sprintf(
		"ResponseSiteCallMetricsResults[NumCalls=%v, NumUsers=%v, AdditionalProperties=%v]",
		r.NumCalls, r.NumUsers, r.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for ResponseSiteCallMetricsResults.
// It customizes the JSON marshaling process for ResponseSiteCallMetricsResults objects.
func (r ResponseSiteCallMetricsResults) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(r.AdditionalProperties,
		"num_calls", "num_users"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(r.toMap())
}

// toMap converts the ResponseSiteCallMetricsResults object to a map representation for JSON marshaling.
func (r ResponseSiteCallMetricsResults) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, r.AdditionalProperties)
	structMap["num_calls"] = r.NumCalls
	structMap["num_users"] = r.NumUsers
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for ResponseSiteCallMetricsResults.
// It customizes the JSON unmarshaling process for ResponseSiteCallMetricsResults objects.
func (r *ResponseSiteCallMetricsResults) UnmarshalJSON(input []byte) error {
	var temp tempResponseSiteCallMetricsResults
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	err = temp.validate()
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "num_calls", "num_users")
	if err != nil {
		return err
	}
	r.AdditionalProperties = additionalProperties

	r.NumCalls = *temp.NumCalls
	r.NumUsers = *temp.NumUsers
	return nil
}

// tempResponseSiteCallMetricsResults is a temporary struct used for validating the fields of ResponseSiteCallMetricsResults.
type tempResponseSiteCallMetricsResults struct {
	NumCalls *[]int `json:"num_calls"`
	NumUsers *[]int `json:"num_users"`
}

func (r *tempResponseSiteCallMetricsResults) validate() error {
	var errs []string
	if r.NumCalls == nil {
		errs = append(errs, "required field `num_calls` is missing for type `response_site_call_metrics_results`")
	}
	if r.NumUsers == nil {
		errs = append(errs, "required field `num_users` is missing for type `response_site_call_metrics_results`")
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "\n"))
}
