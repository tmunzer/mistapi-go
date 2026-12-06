// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// VtepPeerStatsSearchResult represents a VtepPeerStatsSearchResult struct.
// Paginated VTEP peer statistics search result
type VtepPeerStatsSearchResult struct {
	// Query end timestamp for the VTEP peer statistics search, in epoch seconds
	End *float64 `json:"end,omitempty"`
	// Maximum number of VTEP peer statistics returned per page
	Limit *int `json:"limit,omitempty"`
	// URL for the next page of VTEP peer statistics, when available
	Next *string `json:"next,omitempty"`
	// List of VTEP peer statistic records
	Results []VtepPeerStatsSearchResultsItems `json:"results,omitempty"`
	// Query start timestamp for the VTEP peer statistics search, in epoch seconds
	Start *float64 `json:"start,omitempty"`
	// Number of VTEP peer statistic records matching the search
	Total                *int                   `json:"total,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for VtepPeerStatsSearchResult,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (v VtepPeerStatsSearchResult) String() string {
	return fmt.Sprintf(
		"VtepPeerStatsSearchResult[End=%v, Limit=%v, Next=%v, Results=%v, Start=%v, Total=%v, AdditionalProperties=%v]",
		v.End, v.Limit, v.Next, v.Results, v.Start, v.Total, v.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for VtepPeerStatsSearchResult.
// It customizes the JSON marshaling process for VtepPeerStatsSearchResult objects.
func (v VtepPeerStatsSearchResult) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(v.AdditionalProperties,
		"end", "limit", "next", "results", "start", "total"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(v.toMap())
}

// toMap converts the VtepPeerStatsSearchResult object to a map representation for JSON marshaling.
func (v VtepPeerStatsSearchResult) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, v.AdditionalProperties)
	if v.End != nil {
		structMap["end"] = v.End
	}
	if v.Limit != nil {
		structMap["limit"] = v.Limit
	}
	if v.Next != nil {
		structMap["next"] = v.Next
	}
	if v.Results != nil {
		structMap["results"] = v.Results
	}
	if v.Start != nil {
		structMap["start"] = v.Start
	}
	if v.Total != nil {
		structMap["total"] = v.Total
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for VtepPeerStatsSearchResult.
// It customizes the JSON unmarshaling process for VtepPeerStatsSearchResult objects.
func (v *VtepPeerStatsSearchResult) UnmarshalJSON(input []byte) error {
	var temp tempVtepPeerStatsSearchResult
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "end", "limit", "next", "results", "start", "total")
	if err != nil {
		return err
	}
	v.AdditionalProperties = additionalProperties

	v.End = temp.End
	v.Limit = temp.Limit
	v.Next = temp.Next
	v.Results = temp.Results
	v.Start = temp.Start
	v.Total = temp.Total
	return nil
}

// tempVtepPeerStatsSearchResult is a temporary struct used for validating the fields of VtepPeerStatsSearchResult.
type tempVtepPeerStatsSearchResult struct {
	End     *float64                          `json:"end,omitempty"`
	Limit   *int                              `json:"limit,omitempty"`
	Next    *string                           `json:"next,omitempty"`
	Results []VtepPeerStatsSearchResultsItems `json:"results,omitempty"`
	Start   *float64                          `json:"start,omitempty"`
	Total   *int                              `json:"total,omitempty"`
}
