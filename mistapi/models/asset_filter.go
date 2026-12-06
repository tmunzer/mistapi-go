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

// AssetFilter represents a AssetFilter struct.
// BLE asset filter definition; all specified criteria must match
type AssetFilter struct {
	// Whether matching BLE advertisements are forwarded to AES when aeroscout is enabled on the device
	AeroscoutForwarding *bool `json:"aeroscout_forwarding,omitempty"`
	// AltBeacon major value used to filter assets
	AltbeaconMajor *int `json:"altbeacon_major,omitempty"`
	// AltBeacon 16-byte beacon id (UUID) used to filter assets
	AltbeaconUuid *string `json:"altbeacon_uuid,omitempty"`
	// Access point MAC address that must observe the BLE asset
	ApMac *string `json:"ap_mac,omitempty"`
	// BLE beam number used to filter asset observations
	Beam *int `json:"beam,omitempty"`
	// When the object has been created, in epoch
	CreatedTime *float64 `json:"created_time,omitempty"`
	// Whether the asset filter is disabled
	Disabled *bool `json:"disabled,omitempty"`
	// Eddystone uid namespace used to filter assets
	EddystoneUidNamespace *string `json:"eddystone_uid_namespace,omitempty"`
	// Eddystone url used to filter assets
	EddystoneUrl *string `json:"eddystone_url,omitempty"`
	// Whether this asset filter is scoped directly to a site
	ForSite *bool `json:"for_site,omitempty"`
	// Major number for iBeacon
	IbeaconMajor Optional[int] `json:"ibeacon_major"`
	// iBeacon UUID value, or null when no iBeacon UUID is configured
	IbeaconUuid Optional[uuid.UUID] `json:"ibeacon_uuid"`
	// Unique ID of the object instance in the Mist Organization
	Id *uuid.UUID `json:"id,omitempty"`
	// BLE manufacturing-specific company-id used to filter assets
	MfgCompanyId *int `json:"mfg_company_id,omitempty"`
	// When the object has been modified for the last time, in epoch
	ModifiedTime *float64 `json:"modified_time,omitempty"`
	// If set, matching BLE advertisements are forwarded to this MQTT topic when MQTT publishing is enabled
	MqttTopic *string `json:"mqtt_topic,omitempty"`
	// Display name for this BLE asset filter
	Name string `json:"name"`
	// Unique identifier of a Mist organization
	OrgId *uuid.UUID `json:"org_id,omitempty"`
	// Signal strength threshold used to filter BLE asset observations
	Rssi *int `json:"rssi,omitempty"`
	// BLE service data uuid used to filter assets
	ServiceUuid *uuid.UUID `json:"service_uuid,omitempty"`
	// Unique identifier of a Mist site
	SiteId               *uuid.UUID             `json:"site_id,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for AssetFilter,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (a AssetFilter) String() string {
	return fmt.Sprintf(
		"AssetFilter[AeroscoutForwarding=%v, AltbeaconMajor=%v, AltbeaconUuid=%v, ApMac=%v, Beam=%v, CreatedTime=%v, Disabled=%v, EddystoneUidNamespace=%v, EddystoneUrl=%v, ForSite=%v, IbeaconMajor=%v, IbeaconUuid=%v, Id=%v, MfgCompanyId=%v, ModifiedTime=%v, MqttTopic=%v, Name=%v, OrgId=%v, Rssi=%v, ServiceUuid=%v, SiteId=%v, AdditionalProperties=%v]",
		a.AeroscoutForwarding, a.AltbeaconMajor, a.AltbeaconUuid, a.ApMac, a.Beam, a.CreatedTime, a.Disabled, a.EddystoneUidNamespace, a.EddystoneUrl, a.ForSite, a.IbeaconMajor, a.IbeaconUuid, a.Id, a.MfgCompanyId, a.ModifiedTime, a.MqttTopic, a.Name, a.OrgId, a.Rssi, a.ServiceUuid, a.SiteId, a.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for AssetFilter.
// It customizes the JSON marshaling process for AssetFilter objects.
func (a AssetFilter) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(a.AdditionalProperties,
		"aeroscout_forwarding", "altbeacon_major", "altbeacon_uuid", "ap_mac", "beam", "created_time", "disabled", "eddystone_uid_namespace", "eddystone_url", "for_site", "ibeacon_major", "ibeacon_uuid", "id", "mfg_company_id", "modified_time", "mqtt_topic", "name", "org_id", "rssi", "service_uuid", "site_id"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(a.toMap())
}

// toMap converts the AssetFilter object to a map representation for JSON marshaling.
func (a AssetFilter) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, a.AdditionalProperties)
	if a.AeroscoutForwarding != nil {
		structMap["aeroscout_forwarding"] = a.AeroscoutForwarding
	}
	if a.AltbeaconMajor != nil {
		structMap["altbeacon_major"] = a.AltbeaconMajor
	}
	if a.AltbeaconUuid != nil {
		structMap["altbeacon_uuid"] = a.AltbeaconUuid
	}
	if a.ApMac != nil {
		structMap["ap_mac"] = a.ApMac
	}
	if a.Beam != nil {
		structMap["beam"] = a.Beam
	}
	if a.CreatedTime != nil {
		structMap["created_time"] = a.CreatedTime
	}
	if a.Disabled != nil {
		structMap["disabled"] = a.Disabled
	}
	if a.EddystoneUidNamespace != nil {
		structMap["eddystone_uid_namespace"] = a.EddystoneUidNamespace
	}
	if a.EddystoneUrl != nil {
		structMap["eddystone_url"] = a.EddystoneUrl
	}
	if a.ForSite != nil {
		structMap["for_site"] = a.ForSite
	}
	if a.IbeaconMajor.IsValueSet() {
		if a.IbeaconMajor.Value() != nil {
			structMap["ibeacon_major"] = a.IbeaconMajor.Value()
		} else {
			structMap["ibeacon_major"] = nil
		}
	}
	if a.IbeaconUuid.IsValueSet() {
		if a.IbeaconUuid.Value() != nil {
			structMap["ibeacon_uuid"] = a.IbeaconUuid.Value()
		} else {
			structMap["ibeacon_uuid"] = nil
		}
	}
	if a.Id != nil {
		structMap["id"] = a.Id
	}
	if a.MfgCompanyId != nil {
		structMap["mfg_company_id"] = a.MfgCompanyId
	}
	if a.ModifiedTime != nil {
		structMap["modified_time"] = a.ModifiedTime
	}
	if a.MqttTopic != nil {
		structMap["mqtt_topic"] = a.MqttTopic
	}
	structMap["name"] = a.Name
	if a.OrgId != nil {
		structMap["org_id"] = a.OrgId
	}
	if a.Rssi != nil {
		structMap["rssi"] = a.Rssi
	}
	if a.ServiceUuid != nil {
		structMap["service_uuid"] = a.ServiceUuid
	}
	if a.SiteId != nil {
		structMap["site_id"] = a.SiteId
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for AssetFilter.
// It customizes the JSON unmarshaling process for AssetFilter objects.
func (a *AssetFilter) UnmarshalJSON(input []byte) error {
	var temp tempAssetFilter
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	err = temp.validate()
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "aeroscout_forwarding", "altbeacon_major", "altbeacon_uuid", "ap_mac", "beam", "created_time", "disabled", "eddystone_uid_namespace", "eddystone_url", "for_site", "ibeacon_major", "ibeacon_uuid", "id", "mfg_company_id", "modified_time", "mqtt_topic", "name", "org_id", "rssi", "service_uuid", "site_id")
	if err != nil {
		return err
	}
	a.AdditionalProperties = additionalProperties

	a.AeroscoutForwarding = temp.AeroscoutForwarding
	a.AltbeaconMajor = temp.AltbeaconMajor
	a.AltbeaconUuid = temp.AltbeaconUuid
	a.ApMac = temp.ApMac
	a.Beam = temp.Beam
	a.CreatedTime = temp.CreatedTime
	a.Disabled = temp.Disabled
	a.EddystoneUidNamespace = temp.EddystoneUidNamespace
	a.EddystoneUrl = temp.EddystoneUrl
	a.ForSite = temp.ForSite
	a.IbeaconMajor = temp.IbeaconMajor
	a.IbeaconUuid = temp.IbeaconUuid
	a.Id = temp.Id
	a.MfgCompanyId = temp.MfgCompanyId
	a.ModifiedTime = temp.ModifiedTime
	a.MqttTopic = temp.MqttTopic
	a.Name = *temp.Name
	a.OrgId = temp.OrgId
	a.Rssi = temp.Rssi
	a.ServiceUuid = temp.ServiceUuid
	a.SiteId = temp.SiteId
	return nil
}

// tempAssetFilter is a temporary struct used for validating the fields of AssetFilter.
type tempAssetFilter struct {
	AeroscoutForwarding   *bool               `json:"aeroscout_forwarding,omitempty"`
	AltbeaconMajor        *int                `json:"altbeacon_major,omitempty"`
	AltbeaconUuid         *string             `json:"altbeacon_uuid,omitempty"`
	ApMac                 *string             `json:"ap_mac,omitempty"`
	Beam                  *int                `json:"beam,omitempty"`
	CreatedTime           *float64            `json:"created_time,omitempty"`
	Disabled              *bool               `json:"disabled,omitempty"`
	EddystoneUidNamespace *string             `json:"eddystone_uid_namespace,omitempty"`
	EddystoneUrl          *string             `json:"eddystone_url,omitempty"`
	ForSite               *bool               `json:"for_site,omitempty"`
	IbeaconMajor          Optional[int]       `json:"ibeacon_major"`
	IbeaconUuid           Optional[uuid.UUID] `json:"ibeacon_uuid"`
	Id                    *uuid.UUID          `json:"id,omitempty"`
	MfgCompanyId          *int                `json:"mfg_company_id,omitempty"`
	ModifiedTime          *float64            `json:"modified_time,omitempty"`
	MqttTopic             *string             `json:"mqtt_topic,omitempty"`
	Name                  *string             `json:"name"`
	OrgId                 *uuid.UUID          `json:"org_id,omitempty"`
	Rssi                  *int                `json:"rssi,omitempty"`
	ServiceUuid           *uuid.UUID          `json:"service_uuid,omitempty"`
	SiteId                *uuid.UUID          `json:"site_id,omitempty"`
}

func (a *tempAssetFilter) validate() error {
	var errs []string
	if a.Name == nil {
		errs = append(errs, "required field `name` is missing for type `asset_filter`")
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "\n"))
}
