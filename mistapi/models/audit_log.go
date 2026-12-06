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

// AuditLog represents a AuditLog struct.
// Administrative audit log entry
type AuditLog struct {
	// ID of the administrator
	ActingAdminId *uuid.UUID `json:"acting_admin_id,omitempty"`
	// ID of the administrator
	AdminId uuid.UUID `json:"admin_id"`
	// Name or email of the administrator associated with the audited action
	AdminName string `json:"admin_name"`
	// Field values after the change
	After *interface{} `json:"after,omitempty"`
	// Field values prior to the change
	Before *interface{} `json:"before,omitempty"`
	// Category of a configuration change. enum: `device_config_change`, `nac_change`, `wan_config_change`, `wired_config_change`, `wireless_config_change`
	Category *AuditLogCategoryEnum `json:"category,omitempty"`
	// Whether this audit log entry is scoped to a site
	ForSite *bool `json:"for_site,omitempty"`
	// Unique ID of the object instance in the Mist Organization
	Id uuid.UUID `json:"id"`
	// Human-readable audit message describing the action
	Message string `json:"message"`
	// Unique identifier of a Mist organization
	OrgId uuid.UUID `json:"org_id"`
	// Unique identifier of a Mist site
	SiteId uuid.UUID `json:"site_id"`
	// Epoch timestamp, in seconds
	Timestamp            float64                `json:"timestamp"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for AuditLog,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (a AuditLog) String() string {
	return fmt.Sprintf(
		"AuditLog[ActingAdminId=%v, AdminId=%v, AdminName=%v, After=%v, Before=%v, Category=%v, ForSite=%v, Id=%v, Message=%v, OrgId=%v, SiteId=%v, Timestamp=%v, AdditionalProperties=%v]",
		a.ActingAdminId, a.AdminId, a.AdminName, a.After, a.Before, a.Category, a.ForSite, a.Id, a.Message, a.OrgId, a.SiteId, a.Timestamp, a.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for AuditLog.
// It customizes the JSON marshaling process for AuditLog objects.
func (a AuditLog) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(a.AdditionalProperties,
		"acting_admin_id", "admin_id", "admin_name", "after", "before", "category", "for_site", "id", "message", "org_id", "site_id", "timestamp"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(a.toMap())
}

// toMap converts the AuditLog object to a map representation for JSON marshaling.
func (a AuditLog) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, a.AdditionalProperties)
	if a.ActingAdminId != nil {
		structMap["acting_admin_id"] = a.ActingAdminId
	}
	structMap["admin_id"] = a.AdminId
	structMap["admin_name"] = a.AdminName
	if a.After != nil {
		structMap["after"] = a.After
	}
	if a.Before != nil {
		structMap["before"] = a.Before
	}
	if a.Category != nil {
		structMap["category"] = a.Category
	}
	if a.ForSite != nil {
		structMap["for_site"] = a.ForSite
	}
	structMap["id"] = a.Id
	structMap["message"] = a.Message
	structMap["org_id"] = a.OrgId
	structMap["site_id"] = a.SiteId
	structMap["timestamp"] = a.Timestamp
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for AuditLog.
// It customizes the JSON unmarshaling process for AuditLog objects.
func (a *AuditLog) UnmarshalJSON(input []byte) error {
	var temp tempAuditLog
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	err = temp.validate()
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "acting_admin_id", "admin_id", "admin_name", "after", "before", "category", "for_site", "id", "message", "org_id", "site_id", "timestamp")
	if err != nil {
		return err
	}
	a.AdditionalProperties = additionalProperties

	a.ActingAdminId = temp.ActingAdminId
	a.AdminId = *temp.AdminId
	a.AdminName = *temp.AdminName
	a.After = temp.After
	a.Before = temp.Before
	a.Category = temp.Category
	a.ForSite = temp.ForSite
	a.Id = *temp.Id
	a.Message = *temp.Message
	a.OrgId = *temp.OrgId
	a.SiteId = *temp.SiteId
	a.Timestamp = *temp.Timestamp
	return nil
}

// tempAuditLog is a temporary struct used for validating the fields of AuditLog.
type tempAuditLog struct {
	ActingAdminId *uuid.UUID            `json:"acting_admin_id,omitempty"`
	AdminId       *uuid.UUID            `json:"admin_id"`
	AdminName     *string               `json:"admin_name"`
	After         *interface{}          `json:"after,omitempty"`
	Before        *interface{}          `json:"before,omitempty"`
	Category      *AuditLogCategoryEnum `json:"category,omitempty"`
	ForSite       *bool                 `json:"for_site,omitempty"`
	Id            *uuid.UUID            `json:"id"`
	Message       *string               `json:"message"`
	OrgId         *uuid.UUID            `json:"org_id"`
	SiteId        *uuid.UUID            `json:"site_id"`
	Timestamp     *float64              `json:"timestamp"`
}

func (a *tempAuditLog) validate() error {
	var errs []string
	if a.AdminId == nil {
		errs = append(errs, "required field `admin_id` is missing for type `audit_log`")
	}
	if a.AdminName == nil {
		errs = append(errs, "required field `admin_name` is missing for type `audit_log`")
	}
	if a.Id == nil {
		errs = append(errs, "required field `id` is missing for type `audit_log`")
	}
	if a.Message == nil {
		errs = append(errs, "required field `message` is missing for type `audit_log`")
	}
	if a.OrgId == nil {
		errs = append(errs, "required field `org_id` is missing for type `audit_log`")
	}
	if a.SiteId == nil {
		errs = append(errs, "required field `site_id` is missing for type `audit_log`")
	}
	if a.Timestamp == nil {
		errs = append(errs, "required field `timestamp` is missing for type `audit_log`")
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "\n"))
}
