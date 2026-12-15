// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// ResponseSiteInsightStats represents a ResponseSiteInsightStats struct.
// Site insight metrics for the requested time range. Requested metrics are returned as additional top-level properties, usually named after the metric, e.g. `num_clients`. Some metrics expand to several properties, e.g. `rssi` returns `avg_rssi`, `max_rssi` and `min_rssi`. For time series metrics the values are aligned by position with `rt`, with `null` for intervals without data
type ResponseSiteInsightStats struct {
	// Epoch timestamp for the end of the metric query window
	End int `json:"end"`
	// Aggregation interval in seconds for each metric sample
	Interval int `json:"interval"`
	// Echoes the requested `limit` (default 168)
	Limit *int `json:"limit,omitempty"`
	// Echoes the requested `page` (default 1)
	Page *int `json:"page,omitempty"`
	// Unique string values returned or accepted by this schema
	Rt []string `json:"rt,omitempty"`
	// Epoch timestamp for the start of the metric query window
	Start                int                    `json:"start"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for ResponseSiteInsightStats,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (r ResponseSiteInsightStats) String() string {
	return fmt.Sprintf(
		"ResponseSiteInsightStats[End=%v, Interval=%v, Limit=%v, Page=%v, Rt=%v, Start=%v, AdditionalProperties=%v]",
		r.End, r.Interval, r.Limit, r.Page, r.Rt, r.Start, r.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for ResponseSiteInsightStats.
// It customizes the JSON marshaling process for ResponseSiteInsightStats objects.
func (r ResponseSiteInsightStats) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(r.AdditionalProperties,
		"end", "interval", "limit", "page", "rt", "start"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(r.toMap())
}

// toMap converts the ResponseSiteInsightStats object to a map representation for JSON marshaling.
func (r ResponseSiteInsightStats) toMap() map[string]any {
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
	if r.Rt != nil {
		structMap["rt"] = r.Rt
	}
	structMap["start"] = r.Start
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for ResponseSiteInsightStats.
// It customizes the JSON unmarshaling process for ResponseSiteInsightStats objects.
func (r *ResponseSiteInsightStats) UnmarshalJSON(input []byte) error {
	var temp tempResponseSiteInsightStats
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	err = temp.validate()
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "end", "interval", "limit", "page", "rt", "start")
	if err != nil {
		return err
	}
	r.AdditionalProperties = additionalProperties

	r.End = *temp.End
	r.Interval = *temp.Interval
	r.Limit = temp.Limit
	r.Page = temp.Page
	r.Rt = temp.Rt
	r.Start = *temp.Start
	return nil
}

// tempResponseSiteInsightStats is a temporary struct used for validating the fields of ResponseSiteInsightStats.
type tempResponseSiteInsightStats struct {
	End      *int     `json:"end"`
	Interval *int     `json:"interval"`
	Limit    *int     `json:"limit,omitempty"`
	Page     *int     `json:"page,omitempty"`
	Rt       []string `json:"rt,omitempty"`
	Start    *int     `json:"start"`
}

func (r *tempResponseSiteInsightStats) validate() error {
	var errs []string
	if r.End == nil {
		errs = append(errs, "required field `end` is missing for type `response_site_insight_stats`")
	}
	if r.Interval == nil {
		errs = append(errs, "required field `interval` is missing for type `response_site_insight_stats`")
	}
	if r.Start == nil {
		errs = append(errs, "required field `start` is missing for type `response_site_insight_stats`")
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "\n"))
}
