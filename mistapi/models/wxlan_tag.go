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

// WxlanTag represents a WxlanTag struct.
// WxLAN Tag
// * type:
// * client: created manually (e.g. on wireless client table, when they spot a device of interest, they can create a wxlan tag for it
// * resource: created automatically when we discover a network resource
// * subnet: create automatically when a subnet is discovered
// * gbp_resource: a GBP-tagged local wireless peer, used only in `dst_allow_wxtags` / `dst_deny_wxtags` for local-peer segmentation on the AP. `gbp_tags` lists the peer tags (1-65535), empty/omitted matches any local peer. Optional `specs` narrow the peer flow by protocol / subnet / port (same form as the `spec` type)
// * match:
// * wlan_id, ap_id: values are a list of Wlan / Device ids
// * client_mac: values are a list of MAC addresses
// * gbp_tag: matches the Group Based Policy tag assigned to the client (received from RADIUS), values are a list of GBP tag numbers (1-65535). Used as a source match (in `src_wxtags`) for local-peer segmentation on the AP, it matches the client's own tag. To match a local wireless peer on the resource side, use a `gbp_resource` tag in `dst_allow_wxtags` / `dst_deny_wxtags`
// * radius_group: this is a smart tag that matches RADIUS-Filter-ID, Airespace-ACL-Name (VendorID=14179, VendorType=6) / Aruba-User-Role (VendorID=14823, VendorType=1)
// * radius_username: this matches the ATTR-User-Name(1)
// * radius_class: the matches the ATTR-Class(25)
// * radius_attr: the values are [ "6=1" , "26=10.2.3.4" ], this support other RADIUS attributes where we know the type
// * radius_vendor: the values are [ "14179.10=1" , "14178.16=1.2.3.4" ], this matches vendor attributes and will be dynamically evaluated
type WxlanTag struct {
	// When the object has been created, in epoch
	CreatedTime *float64 `json:"created_time,omitempty"`
	// Whether this WxLAN tag is scoped to a site
	ForSite *bool `json:"for_site,omitempty"`
	// GBP tag numbers (1-65535) of the peer to match when `type`==`gbp_resource`. Empty/omitted matches any local peer
	GbpTags []int `json:"gbp_tags,omitempty"`
	// Unique ID of the object instance in the Mist Organization
	Id *uuid.UUID `json:"id,omitempty"`
	// Most recent IP addresses observed for a WxLAN tag
	LastIps []string `json:"last_ips,omitempty"`
	// If `type`==`client`, Client MAC address
	Mac Optional[string] `json:"mac"`
	// required if `type`==`match`. enum: `ap_id`, `app`, `asset_mac`, `client_mac`, `gbp_tag`, `hostname`, `ip_range_subnet`, `port`, `psk_name`, `psk_role`, `radius_attr`, `radius_class`, `radius_group`, `radius_username`, `sdkclient_uuid`, `wlan_id`
	Match *WxlanTagMatchEnum `json:"match,omitempty"`
	// When the object has been modified for the last time, in epoch
	ModifiedTime *float64 `json:"modified_time,omitempty"`
	// Display name of the WxLAN tag
	Name string `json:"name"`
	// required if `type`==`match`, type of tag (inclusive/exclusive). enum: `in`, `not_in`
	Op *WxlanTagOperationEnum `json:"op,omitempty"`
	// Unique identifier of a Mist organization
	OrgId *uuid.UUID `json:"org_id,omitempty"`
	// MAC address of the discovered resource associated with this tag, when applicable
	ResourceMac Optional[string] `json:"resource_mac"`
	// Unique string values returned or accepted by this schema
	Services []string `json:"services,omitempty"`
	// Unique identifier of a Mist site
	SiteId *uuid.UUID `json:"site_id,omitempty"`
	// Traffic match specifications used when `type`==`spec` or `type`==`gbp_resource`. For `gbp_resource`, optional, narrows the peer flow (empty means any protocol / peer subnet / port)
	Specs []WxlanTagSpec `json:"specs,omitempty"`
	// CIDR subnet associated with this WxLAN tag when `type`==`subnet`
	Subnet *string `json:"subnet,omitempty"`
	// enum: `client`, `gbp_resource`, `match`, `resource`, `spec`, `subnet`, `vlan`
	Type WxlanTagTypeEnum `json:"type"`
	// Required if `type`==`match` and
	// * `match`==`ap_id`: list of AP IDs
	// * `match`==`app`: list of Application Names
	// * `match`==`asset_mac`: list of Asset MAC addresses
	// * `match`==`client_mac`: list of Client MAC addresses
	// * `match`==`gbp_tag`: list of GBP tag numbers (1-65535) assigned to the client (received from RADIUS)
	// * `match`==`hostname`: list of Resources Hostnames
	// * `match`==`ip_range_subnet`: list of IP addresses and/or CIDRs
	// * `match`==`psk_name`: list of PSK Names
	// * `match`==`psk_role`: list of PSK Roles
	// * `match`==`port`: list of Ports or Port Ranges
	// * `match`==`radius_attr`: list of RADIUS Attributes. The values are [ "6=1", "26=10.2.3.4" ], this support other RADIUS attributes where we know the type
	// * `match`==`radius_class`: list of RADIUS Classes. This matches the ATTR-Class(25)
	// * `match`==`radius_group`: list of RADIUS Groups. This is a smart tag that matches RADIUS-Filter-ID, Airespace-ACL-Name (VendorID=14179, VendorType=6) / Aruba-User-Role (VendorID=14823, VendorType=1)
	// * `match`==`radius_username`: list of RADIUS Usernames. This matches the ATTR-User-Name(1)
	// * `match`==`sdkclient_uuid`: list of SDK UUIDs
	// * `match`==`wlan_id`: list of WLAN IDs
	// **Notes**:
	// Variables are not allowed
	Values []string `json:"values,omitempty"`
	// If `type`==`vlan_id`, VLAN ID or variable
	VlanId               *WxlanTagVlanId        `json:"vlan_id,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for WxlanTag,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (w WxlanTag) String() string {
	return fmt.Sprintf(
		"WxlanTag[CreatedTime=%v, ForSite=%v, GbpTags=%v, Id=%v, LastIps=%v, Mac=%v, Match=%v, ModifiedTime=%v, Name=%v, Op=%v, OrgId=%v, ResourceMac=%v, Services=%v, SiteId=%v, Specs=%v, Subnet=%v, Type=%v, Values=%v, VlanId=%v, AdditionalProperties=%v]",
		w.CreatedTime, w.ForSite, w.GbpTags, w.Id, w.LastIps, w.Mac, w.Match, w.ModifiedTime, w.Name, w.Op, w.OrgId, w.ResourceMac, w.Services, w.SiteId, w.Specs, w.Subnet, w.Type, w.Values, w.VlanId, w.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for WxlanTag.
// It customizes the JSON marshaling process for WxlanTag objects.
func (w WxlanTag) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(w.AdditionalProperties,
		"created_time", "for_site", "gbp_tags", "id", "last_ips", "mac", "match", "modified_time", "name", "op", "org_id", "resource_mac", "services", "site_id", "specs", "subnet", "type", "values", "vlan_id"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(w.toMap())
}

// toMap converts the WxlanTag object to a map representation for JSON marshaling.
func (w WxlanTag) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, w.AdditionalProperties)
	if w.CreatedTime != nil {
		structMap["created_time"] = w.CreatedTime
	}
	if w.ForSite != nil {
		structMap["for_site"] = w.ForSite
	}
	if w.GbpTags != nil {
		structMap["gbp_tags"] = w.GbpTags
	}
	if w.Id != nil {
		structMap["id"] = w.Id
	}
	if w.LastIps != nil {
		structMap["last_ips"] = w.LastIps
	}
	if w.Mac.IsValueSet() {
		if w.Mac.Value() != nil {
			structMap["mac"] = w.Mac.Value()
		} else {
			structMap["mac"] = nil
		}
	}
	if w.Match != nil {
		structMap["match"] = w.Match
	}
	if w.ModifiedTime != nil {
		structMap["modified_time"] = w.ModifiedTime
	}
	structMap["name"] = w.Name
	if w.Op != nil {
		structMap["op"] = w.Op
	}
	if w.OrgId != nil {
		structMap["org_id"] = w.OrgId
	}
	if w.ResourceMac.IsValueSet() {
		if w.ResourceMac.Value() != nil {
			structMap["resource_mac"] = w.ResourceMac.Value()
		} else {
			structMap["resource_mac"] = nil
		}
	}
	if w.Services != nil {
		structMap["services"] = w.Services
	}
	if w.SiteId != nil {
		structMap["site_id"] = w.SiteId
	}
	if w.Specs != nil {
		structMap["specs"] = w.Specs
	}
	if w.Subnet != nil {
		structMap["subnet"] = w.Subnet
	}
	structMap["type"] = w.Type
	if w.Values != nil {
		structMap["values"] = w.Values
	}
	if w.VlanId != nil {
		structMap["vlan_id"] = w.VlanId.toMap()
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for WxlanTag.
// It customizes the JSON unmarshaling process for WxlanTag objects.
func (w *WxlanTag) UnmarshalJSON(input []byte) error {
	var temp tempWxlanTag
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	err = temp.validate()
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "created_time", "for_site", "gbp_tags", "id", "last_ips", "mac", "match", "modified_time", "name", "op", "org_id", "resource_mac", "services", "site_id", "specs", "subnet", "type", "values", "vlan_id")
	if err != nil {
		return err
	}
	w.AdditionalProperties = additionalProperties

	w.CreatedTime = temp.CreatedTime
	w.ForSite = temp.ForSite
	w.GbpTags = temp.GbpTags
	w.Id = temp.Id
	w.LastIps = temp.LastIps
	w.Mac = temp.Mac
	w.Match = temp.Match
	w.ModifiedTime = temp.ModifiedTime
	w.Name = *temp.Name
	w.Op = temp.Op
	w.OrgId = temp.OrgId
	w.ResourceMac = temp.ResourceMac
	w.Services = temp.Services
	w.SiteId = temp.SiteId
	w.Specs = temp.Specs
	w.Subnet = temp.Subnet
	w.Type = *temp.Type
	w.Values = temp.Values
	w.VlanId = temp.VlanId
	return nil
}

// tempWxlanTag is a temporary struct used for validating the fields of WxlanTag.
type tempWxlanTag struct {
	CreatedTime  *float64               `json:"created_time,omitempty"`
	ForSite      *bool                  `json:"for_site,omitempty"`
	GbpTags      []int                  `json:"gbp_tags,omitempty"`
	Id           *uuid.UUID             `json:"id,omitempty"`
	LastIps      []string               `json:"last_ips,omitempty"`
	Mac          Optional[string]       `json:"mac"`
	Match        *WxlanTagMatchEnum     `json:"match,omitempty"`
	ModifiedTime *float64               `json:"modified_time,omitempty"`
	Name         *string                `json:"name"`
	Op           *WxlanTagOperationEnum `json:"op,omitempty"`
	OrgId        *uuid.UUID             `json:"org_id,omitempty"`
	ResourceMac  Optional[string]       `json:"resource_mac"`
	Services     []string               `json:"services,omitempty"`
	SiteId       *uuid.UUID             `json:"site_id,omitempty"`
	Specs        []WxlanTagSpec         `json:"specs,omitempty"`
	Subnet       *string                `json:"subnet,omitempty"`
	Type         *WxlanTagTypeEnum      `json:"type"`
	Values       []string               `json:"values,omitempty"`
	VlanId       *WxlanTagVlanId        `json:"vlan_id,omitempty"`
}

func (w *tempWxlanTag) validate() error {
	var errs []string
	if w.Name == nil {
		errs = append(errs, "required field `name` is missing for type `wxlan_tag`")
	}
	if w.Type == nil {
		errs = append(errs, "required field `type` is missing for type `wxlan_tag`")
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "\n"))
}
