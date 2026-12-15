// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// ResponseSiteCallMetrics represents a ResponseSiteCallMetrics struct.
// Time series of call counts and call user counts for a site
type ResponseSiteCallMetrics struct {
	// Epoch timestamp for the end of the metric query window
	End int `json:"end"`
	// Aggregation interval in seconds for each metric sample
	Interval int `json:"interval"`
	// Echoes the requested `limit` (default 168). It is not applied to the call metric samples
	Limit *int `json:"limit,omitempty"`
	// Echoes the requested `page` (default 1). It is not applied to the call metric samples
	Page *int `json:"page,omitempty"`
	// Call metric values per aggregation interval
	Results ResponseSiteCallMetricsResults `json:"results"`
	// Unique string values returned or accepted by this schema
	Rt []string `json:"rt"`
	// Epoch timestamp for the start of the metric query window
	Start                int                    `json:"start"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for ResponseSiteCallMetrics,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (r ResponseSiteCallMetrics) String() string {
	return fmt.Sprintf(
		"ResponseSiteCallMetrics[End=%v, Interval=%v, Limit=%v, Page=%v, Results=%v, Rt=%v, Start=%v, AdditionalProperties=%v]",
		r.End, r.Interval, r.Limit, r.Page, r.Results, r.Rt, r.Start, r.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for ResponseSiteCallMetrics.
// It customizes the JSON marshaling process for ResponseSiteCallMetrics objects.
func (r ResponseSiteCallMetrics) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(r.AdditionalProperties,
		"end", "interval", "limit", "page", "results", "rt", "start"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(r.toMap())
}

// toMap converts the ResponseSiteCallMetrics object to a map representation for JSON marshaling.
func (r ResponseSiteCallMetrics) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, r.AdditionalProperties)
	structMap["end"] = r.End
	structMap["interval"] = r.Interval
	if r.Limit != nil {
		structMap["limit"] = r.Limit
	}
	if r.Page != nil {
		structMap["page"] = r.Page
	}
	structMap["results"] = r.Results.toMap()
	structMap["rt"] = r.Rt
	structMap["start"] = r.Start
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for ResponseSiteCallMetrics.
// It customizes the JSON unmarshaling process for ResponseSiteCallMetrics objects.
func (r *ResponseSiteCallMetrics) UnmarshalJSON(input []byte) error {
	var temp tempResponseSiteCallMetrics
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	err = temp.validate()
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "end", "interval", "limit", "page", "results", "rt", "start")
	if err != nil {
		return err
	}
	r.AdditionalProperties = additionalProperties

	r.End = *temp.End
	r.Interval = *temp.Interval
	r.Limit = temp.Limit
	r.Page = temp.Page
	r.Results = *temp.Results
	r.Rt = *temp.Rt
	r.Start = *temp.Start
	return nil
}

// tempResponseSiteCallMetrics is a temporary struct used for validating the fields of ResponseSiteCallMetrics.
type tempResponseSiteCallMetrics struct {
	End      *int                            `json:"end"`
	Interval *int                            `json:"interval"`
	Limit    *int                            `json:"limit,omitempty"`
	Page     *int                            `json:"page,omitempty"`
	Results  *ResponseSiteCallMetricsResults `json:"results"`
	Rt       *[]string                       `json:"rt"`
	Start    *int                            `json:"start"`
}

func (r *tempResponseSiteCallMetrics) validate() error {
	var errs []string
	if r.End == nil {
		errs = append(errs, "required field `end` is missing for type `response_site_call_metrics`")
	}
	if r.Interval == nil {
		errs = append(errs, "required field `interval` is missing for type `response_site_call_metrics`")
	}
	if r.Results == nil {
		errs = append(errs, "required field `results` is missing for type `response_site_call_metrics`")
	}
	if r.Rt == nil {
		errs = append(errs, "required field `rt` is missing for type `response_site_call_metrics`")
	}
	if r.Start == nil {
		errs = append(errs, "required field `start` is missing for type `response_site_call_metrics`")
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "\n"))
}
