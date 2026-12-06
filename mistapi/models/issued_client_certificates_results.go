// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// IssuedClientCertificatesResults represents a IssuedClientCertificatesResults struct.
// Issued client certificate search results wrapper
type IssuedClientCertificatesResults struct {
	// End of the query time range, in epoch seconds
	End *int `json:"end,omitempty"`
	// Maximum number of results requested
	Limit *int `json:"limit,omitempty"`
	// Current page number
	Page *int `json:"page,omitempty"`
	// Issued client certificates returned by a SCEP certificate query
	Results []IssuedClientCertificate `json:"results,omitempty"`
	// Start of the query time range, in epoch seconds
	Start *int `json:"start,omitempty"`
	// Number of issued client certificates matching the query
	Total                *int                   `json:"total,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for IssuedClientCertificatesResults,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (i IssuedClientCertificatesResults) String() string {
	return fmt.Sprintf(
		"IssuedClientCertificatesResults[End=%v, Limit=%v, Page=%v, Results=%v, Start=%v, Total=%v, AdditionalProperties=%v]",
		i.End, i.Limit, i.Page, i.Results, i.Start, i.Total, i.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for IssuedClientCertificatesResults.
// It customizes the JSON marshaling process for IssuedClientCertificatesResults objects.
func (i IssuedClientCertificatesResults) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(i.AdditionalProperties,
		"end", "limit", "page", "results", "start", "total"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(i.toMap())
}

// toMap converts the IssuedClientCertificatesResults object to a map representation for JSON marshaling.
func (i IssuedClientCertificatesResults) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, i.AdditionalProperties)
	if i.End != nil {
		structMap["end"] = i.End
	}
	if i.Limit != nil {
		structMap["limit"] = i.Limit
	}
	if i.Page != nil {
		structMap["page"] = i.Page
	}
	if i.Results != nil {
		structMap["results"] = i.Results
	}
	if i.Start != nil {
		structMap["start"] = i.Start
	}
	if i.Total != nil {
		structMap["total"] = i.Total
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for IssuedClientCertificatesResults.
// It customizes the JSON unmarshaling process for IssuedClientCertificatesResults objects.
func (i *IssuedClientCertificatesResults) UnmarshalJSON(input []byte) error {
	var temp tempIssuedClientCertificatesResults
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "end", "limit", "page", "results", "start", "total")
	if err != nil {
		return err
	}
	i.AdditionalProperties = additionalProperties

	i.End = temp.End
	i.Limit = temp.Limit
	i.Page = temp.Page
	i.Results = temp.Results
	i.Start = temp.Start
	i.Total = temp.Total
	return nil
}

// tempIssuedClientCertificatesResults is a temporary struct used for validating the fields of IssuedClientCertificatesResults.
type tempIssuedClientCertificatesResults struct {
	End     *int                      `json:"end,omitempty"`
	Limit   *int                      `json:"limit,omitempty"`
	Page    *int                      `json:"page,omitempty"`
	Results []IssuedClientCertificate `json:"results,omitempty"`
	Start   *int                      `json:"start,omitempty"`
	Total   *int                      `json:"total,omitempty"`
}
