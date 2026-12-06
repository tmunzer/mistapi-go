// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
)

// DiscoveredSwitch represents a DiscoveredSwitch struct.
// Switch discovered from AP uplink LLDP data and site switch discovery
type DiscoveredSwitch struct {
	// Whether the discovered switch has been adopted into Mist management
	Adopted *bool `json:"adopted,omitempty"`
	// AP switch redundancy coverage summary
	ApRedundancy *ApRedundancy `json:"ap_redundancy,omitempty"`
	// AP attachments observed on a discovered switch
	Aps []DiscoveredSwitchAp `json:"aps,omitempty"`
	// Unique string values returned or accepted by this schema
	ChassisId []string `json:"chassis_id,omitempty"`
	// Type of the discovered device. enum: `ap`, `camera`, `digital_signage`, `endpoint`, `gateway`, `switch`, `unknown`, `voip`
	DeviceType *DiscoveredDeviceTypeEnum `json:"device_type,omitempty"`
	// Whether the discovered switch is associated with the requested site
	ForSite *bool `json:"for_site,omitempty"`
	// Hostname reported by the discovered device
	Hostname *string `json:"hostname,omitempty"`
	// Management IP address advertised by the discovered switch
	MgmtAddr *string `json:"mgmt_addr,omitempty"`
	// Switch model reported for the discovered switch
	Model *string `json:"model,omitempty"`
	// Unique identifier of a Mist organization
	OrgId *uuid.UUID `json:"org_id,omitempty"`
	// Unique identifier of a Mist site
	SiteId *uuid.UUID `json:"site_id,omitempty"`
	// LLDP system description advertised by the discovered switch
	SystemDesc *string `json:"system_desc,omitempty"`
	// LLDP system name advertised by the discovered switch
	SystemName *string `json:"system_name,omitempty"`
	// Epoch timestamp, in seconds
	Timestamp *float64 `json:"timestamp,omitempty"`
	// Switch vendor reported for the discovered switch
	Vendor *string `json:"vendor,omitempty"`
	// Software version reported for the discovered switch
	Version              *string                `json:"version,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for DiscoveredSwitch,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (d DiscoveredSwitch) String() string {
	return fmt.Sprintf(
		"DiscoveredSwitch[Adopted=%v, ApRedundancy=%v, Aps=%v, ChassisId=%v, DeviceType=%v, ForSite=%v, Hostname=%v, MgmtAddr=%v, Model=%v, OrgId=%v, SiteId=%v, SystemDesc=%v, SystemName=%v, Timestamp=%v, Vendor=%v, Version=%v, AdditionalProperties=%v]",
		d.Adopted, d.ApRedundancy, d.Aps, d.ChassisId, d.DeviceType, d.ForSite, d.Hostname, d.MgmtAddr, d.Model, d.OrgId, d.SiteId, d.SystemDesc, d.SystemName, d.Timestamp, d.Vendor, d.Version, d.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for DiscoveredSwitch.
// It customizes the JSON marshaling process for DiscoveredSwitch objects.
func (d DiscoveredSwitch) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(d.AdditionalProperties,
		"adopted", "ap_redundancy", "aps", "chassis_id", "device_type", "for_site", "hostname", "mgmt_addr", "model", "org_id", "site_id", "system_desc", "system_name", "timestamp", "vendor", "version"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(d.toMap())
}

// toMap converts the DiscoveredSwitch object to a map representation for JSON marshaling.
func (d DiscoveredSwitch) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, d.AdditionalProperties)
	if d.Adopted != nil {
		structMap["adopted"] = d.Adopted
	}
	if d.ApRedundancy != nil {
		structMap["ap_redundancy"] = d.ApRedundancy.toMap()
	}
	if d.Aps != nil {
		structMap["aps"] = d.Aps
	}
	if d.ChassisId != nil {
		structMap["chassis_id"] = d.ChassisId
	}
	if d.DeviceType != nil {
		structMap["device_type"] = d.DeviceType
	}
	if d.ForSite != nil {
		structMap["for_site"] = d.ForSite
	}
	if d.Hostname != nil {
		structMap["hostname"] = d.Hostname
	}
	if d.MgmtAddr != nil {
		structMap["mgmt_addr"] = d.MgmtAddr
	}
	if d.Model != nil {
		structMap["model"] = d.Model
	}
	if d.OrgId != nil {
		structMap["org_id"] = d.OrgId
	}
	if d.SiteId != nil {
		structMap["site_id"] = d.SiteId
	}
	if d.SystemDesc != nil {
		structMap["system_desc"] = d.SystemDesc
	}
	if d.SystemName != nil {
		structMap["system_name"] = d.SystemName
	}
	if d.Timestamp != nil {
		structMap["timestamp"] = d.Timestamp
	}
	if d.Vendor != nil {
		structMap["vendor"] = d.Vendor
	}
	if d.Version != nil {
		structMap["version"] = d.Version
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for DiscoveredSwitch.
// It customizes the JSON unmarshaling process for DiscoveredSwitch objects.
func (d *DiscoveredSwitch) UnmarshalJSON(input []byte) error {
	var temp tempDiscoveredSwitch
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "adopted", "ap_redundancy", "aps", "chassis_id", "device_type", "for_site", "hostname", "mgmt_addr", "model", "org_id", "site_id", "system_desc", "system_name", "timestamp", "vendor", "version")
	if err != nil {
		return err
	}
	d.AdditionalProperties = additionalProperties

	d.Adopted = temp.Adopted
	d.ApRedundancy = temp.ApRedundancy
	d.Aps = temp.Aps
	d.ChassisId = temp.ChassisId
	d.DeviceType = temp.DeviceType
	d.ForSite = temp.ForSite
	d.Hostname = temp.Hostname
	d.MgmtAddr = temp.MgmtAddr
	d.Model = temp.Model
	d.OrgId = temp.OrgId
	d.SiteId = temp.SiteId
	d.SystemDesc = temp.SystemDesc
	d.SystemName = temp.SystemName
	d.Timestamp = temp.Timestamp
	d.Vendor = temp.Vendor
	d.Version = temp.Version
	return nil
}

// tempDiscoveredSwitch is a temporary struct used for validating the fields of DiscoveredSwitch.
type tempDiscoveredSwitch struct {
	Adopted      *bool                     `json:"adopted,omitempty"`
	ApRedundancy *ApRedundancy             `json:"ap_redundancy,omitempty"`
	Aps          []DiscoveredSwitchAp      `json:"aps,omitempty"`
	ChassisId    []string                  `json:"chassis_id,omitempty"`
	DeviceType   *DiscoveredDeviceTypeEnum `json:"device_type,omitempty"`
	ForSite      *bool                     `json:"for_site,omitempty"`
	Hostname     *string                   `json:"hostname,omitempty"`
	MgmtAddr     *string                   `json:"mgmt_addr,omitempty"`
	Model        *string                   `json:"model,omitempty"`
	OrgId        *uuid.UUID                `json:"org_id,omitempty"`
	SiteId       *uuid.UUID                `json:"site_id,omitempty"`
	SystemDesc   *string                   `json:"system_desc,omitempty"`
	SystemName   *string                   `json:"system_name,omitempty"`
	Timestamp    *float64                  `json:"timestamp,omitempty"`
	Vendor       *string                   `json:"vendor,omitempty"`
	Version      *string                   `json:"version,omitempty"`
}
