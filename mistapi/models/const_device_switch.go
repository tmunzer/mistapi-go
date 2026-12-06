// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// ConstDeviceSwitch represents a ConstDeviceSwitch struct.
// Switch model capability definition returned by the constants API
type ConstDeviceSwitch struct {
	// Alternate model identifier for chassis-based switch definitions
	Alias *string `json:"alias,omitempty"`
	// Whether this switch model is an AOS-CX (Aruba) device
	AoscxDevice *bool `json:"aoscx_device,omitempty"`
	// CX-only. `true` marks an AOS-CX access switch that supports Layer 2 plus **only** static routes and SVIs, not full Layer 3. Mist suppresses routed (inet) interfaces/sub-interfaces/LAGs, loopbacks, custom VRFs, OSPF, BGP, VRRP, routing policies, aggregate routes and DHCP server/relay for the model. `false` marks a full Layer 3 switch (no suppression). Set explicitly on every AOS-CX switch model. When absent (non-CX models, or any model that predates the field) it defaults to `false` (full Layer 3), consumers must never interpret absence as `true`. Does not apply to non-CX models
	CxL2Only *bool `json:"cx_l2_only,omitempty"`
	// Default switch port ranges for a model
	Defaults *ConstDeviceSwitchDefault `json:"defaults,omitempty"`
	// Product description for the switch model
	Description *string `json:"description,omitempty"`
	// User-facing model name shown for the switch
	Display *string `json:"display,omitempty"`
	// Whether the switch model runs Junos Evolved
	EvolvedOs *bool `json:"evolved_os,omitempty"`
	// EVPN routing-instance type used by this switch model
	EvpnRiType *string `json:"evpn_ri_type,omitempty"`
	// Whether this switch model is marked experimental in the constants catalog
	Experimental *bool `json:"experimental,omitempty"`
	// Whether the switch model has field-replaceable fans
	FansPluggable *bool `json:"fans_pluggable,omitempty"`
	// Whether the switch model supports BGP
	HasBgp *bool `json:"has_bgp,omitempty"`
	// Whether the switch model supports Enhanced Transmission Selection (ETS)
	HasEts *bool `json:"has_ets,omitempty"`
	// Whether the switch model supports EVPN
	HasEvpn *bool `json:"has_evpn,omitempty"`
	// Whether the switch model supports IRB interfaces
	HasIrb *bool `json:"has_irb,omitempty"`
	// Optional (switch/gateway models, e.g. AOS-CX). Whether the model has a dedicated out-of-band (OOB) management port. Omitted on models without one and treated as `false` when absent
	HasOob *bool `json:"has_oob,omitempty"`
	// Whether the switch model supports PoE output
	HasPoeOut *bool `json:"has_poe_out,omitempty"`
	// CX-only. Whether the Aruba CX switch model supports deficit weighted round robin (DWRR) QoS scheduling. `true` indicates support, `false` indicates no support. If absent, DWRR support is not advertised, consumers should not assume support. Does not describe QoS scheduling capabilities for non-CX models
	HasQosDwrr *bool `json:"has_qos_dwrr,omitempty"`
	// Whether the switch model supports configuration snapshots
	HasSnapshot *bool `json:"has_snapshot,omitempty"`
	// Whether the switch model supports Virtual Chassis
	HasVc *bool `json:"has_vc,omitempty"`
	// Maximum number of line card slots for a modular switch model
	MaxSlots *int `json:"max_slots,omitempty"`
	// Switch model identifier for this capability definition
	Model *string `json:"model,omitempty"`
	// Whether the switch model has modular hardware
	Modular *bool `json:"modular,omitempty"`
	// Whether the switch model omits shaping-rate support
	NoShapingRate *bool `json:"no_shaping_rate,omitempty"`
	// Number of fans in the switch model
	NumberFans *int `json:"number_fans,omitempty"`
	// Whether this switch model is identified as an OpenConfig-managed device
	OcDevice *bool `json:"oc_device,omitempty"`
	// Out-of-band management interface names for this switch model
	OobInterface *string `json:"oob_interface,omitempty"`
	// Whether packet action support is limited to drop-only behavior
	PacketActionDropOnly *bool `json:"packet_action_drop_only,omitempty"`
	// Object Key is the PIC number
	Pic map[string]string `json:"pic,omitempty"`
	// Orderable SKUs for this switch model
	Skus []string `json:"skus,omitempty"`
	// Subscription type required for this switch model
	SubRequired *string `json:"sub_required,omitempty"`
	// Device Type. enum: `switch`
	Type                 string                 `json:"type"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for ConstDeviceSwitch,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (c ConstDeviceSwitch) String() string {
	return fmt.Sprintf(
		"ConstDeviceSwitch[Alias=%v, AoscxDevice=%v, CxL2Only=%v, Defaults=%v, Description=%v, Display=%v, EvolvedOs=%v, EvpnRiType=%v, Experimental=%v, FansPluggable=%v, HasBgp=%v, HasEts=%v, HasEvpn=%v, HasIrb=%v, HasOob=%v, HasPoeOut=%v, HasQosDwrr=%v, HasSnapshot=%v, HasVc=%v, MaxSlots=%v, Model=%v, Modular=%v, NoShapingRate=%v, NumberFans=%v, OcDevice=%v, OobInterface=%v, PacketActionDropOnly=%v, Pic=%v, Skus=%v, SubRequired=%v, Type=%v, AdditionalProperties=%v]",
		c.Alias, c.AoscxDevice, c.CxL2Only, c.Defaults, c.Description, c.Display, c.EvolvedOs, c.EvpnRiType, c.Experimental, c.FansPluggable, c.HasBgp, c.HasEts, c.HasEvpn, c.HasIrb, c.HasOob, c.HasPoeOut, c.HasQosDwrr, c.HasSnapshot, c.HasVc, c.MaxSlots, c.Model, c.Modular, c.NoShapingRate, c.NumberFans, c.OcDevice, c.OobInterface, c.PacketActionDropOnly, c.Pic, c.Skus, c.SubRequired, c.Type, c.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for ConstDeviceSwitch.
// It customizes the JSON marshaling process for ConstDeviceSwitch objects.
func (c ConstDeviceSwitch) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(c.AdditionalProperties,
		"alias", "aoscx_device", "cx_l2_only", "defaults", "description", "display", "evolved_os", "evpn_ri_type", "experimental", "fans_pluggable", "has_bgp", "has_ets", "has_evpn", "has_irb", "has_oob", "has_poe_out", "has_qos_dwrr", "has_snapshot", "has_vc", "max_slots", "model", "modular", "no_shaping_rate", "number_fans", "oc_device", "oob_interface", "packet_action_drop_only", "pic", "skus", "sub_required", "type"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(c.toMap())
}

// toMap converts the ConstDeviceSwitch object to a map representation for JSON marshaling.
func (c ConstDeviceSwitch) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, c.AdditionalProperties)
	if c.Alias != nil {
		structMap["alias"] = c.Alias
	}
	if c.AoscxDevice != nil {
		structMap["aoscx_device"] = c.AoscxDevice
	}
	if c.CxL2Only != nil {
		structMap["cx_l2_only"] = c.CxL2Only
	}
	if c.Defaults != nil {
		structMap["defaults"] = c.Defaults.toMap()
	}
	if c.Description != nil {
		structMap["description"] = c.Description
	}
	if c.Display != nil {
		structMap["display"] = c.Display
	}
	if c.EvolvedOs != nil {
		structMap["evolved_os"] = c.EvolvedOs
	}
	if c.EvpnRiType != nil {
		structMap["evpn_ri_type"] = c.EvpnRiType
	}
	if c.Experimental != nil {
		structMap["experimental"] = c.Experimental
	}
	if c.FansPluggable != nil {
		structMap["fans_pluggable"] = c.FansPluggable
	}
	if c.HasBgp != nil {
		structMap["has_bgp"] = c.HasBgp
	}
	if c.HasEts != nil {
		structMap["has_ets"] = c.HasEts
	}
	if c.HasEvpn != nil {
		structMap["has_evpn"] = c.HasEvpn
	}
	if c.HasIrb != nil {
		structMap["has_irb"] = c.HasIrb
	}
	if c.HasOob != nil {
		structMap["has_oob"] = c.HasOob
	}
	if c.HasPoeOut != nil {
		structMap["has_poe_out"] = c.HasPoeOut
	}
	if c.HasQosDwrr != nil {
		structMap["has_qos_dwrr"] = c.HasQosDwrr
	}
	if c.HasSnapshot != nil {
		structMap["has_snapshot"] = c.HasSnapshot
	}
	if c.HasVc != nil {
		structMap["has_vc"] = c.HasVc
	}
	if c.MaxSlots != nil {
		structMap["max_slots"] = c.MaxSlots
	}
	if c.Model != nil {
		structMap["model"] = c.Model
	}
	if c.Modular != nil {
		structMap["modular"] = c.Modular
	}
	if c.NoShapingRate != nil {
		structMap["no_shaping_rate"] = c.NoShapingRate
	}
	if c.NumberFans != nil {
		structMap["number_fans"] = c.NumberFans
	}
	if c.OcDevice != nil {
		structMap["oc_device"] = c.OcDevice
	}
	if c.OobInterface != nil {
		structMap["oob_interface"] = c.OobInterface
	}
	if c.PacketActionDropOnly != nil {
		structMap["packet_action_drop_only"] = c.PacketActionDropOnly
	}
	if c.Pic != nil {
		structMap["pic"] = c.Pic
	}
	if c.Skus != nil {
		structMap["skus"] = c.Skus
	}
	if c.SubRequired != nil {
		structMap["sub_required"] = c.SubRequired
	}
	structMap["type"] = c.Type
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for ConstDeviceSwitch.
// It customizes the JSON unmarshaling process for ConstDeviceSwitch objects.
func (c *ConstDeviceSwitch) UnmarshalJSON(input []byte) error {
	var temp tempConstDeviceSwitch
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	err = temp.validate()
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "alias", "aoscx_device", "cx_l2_only", "defaults", "description", "display", "evolved_os", "evpn_ri_type", "experimental", "fans_pluggable", "has_bgp", "has_ets", "has_evpn", "has_irb", "has_oob", "has_poe_out", "has_qos_dwrr", "has_snapshot", "has_vc", "max_slots", "model", "modular", "no_shaping_rate", "number_fans", "oc_device", "oob_interface", "packet_action_drop_only", "pic", "skus", "sub_required", "type")
	if err != nil {
		return err
	}
	c.AdditionalProperties = additionalProperties

	c.Alias = temp.Alias
	c.AoscxDevice = temp.AoscxDevice
	c.CxL2Only = temp.CxL2Only
	c.Defaults = temp.Defaults
	c.Description = temp.Description
	c.Display = temp.Display
	c.EvolvedOs = temp.EvolvedOs
	c.EvpnRiType = temp.EvpnRiType
	c.Experimental = temp.Experimental
	c.FansPluggable = temp.FansPluggable
	c.HasBgp = temp.HasBgp
	c.HasEts = temp.HasEts
	c.HasEvpn = temp.HasEvpn
	c.HasIrb = temp.HasIrb
	c.HasOob = temp.HasOob
	c.HasPoeOut = temp.HasPoeOut
	c.HasQosDwrr = temp.HasQosDwrr
	c.HasSnapshot = temp.HasSnapshot
	c.HasVc = temp.HasVc
	c.MaxSlots = temp.MaxSlots
	c.Model = temp.Model
	c.Modular = temp.Modular
	c.NoShapingRate = temp.NoShapingRate
	c.NumberFans = temp.NumberFans
	c.OcDevice = temp.OcDevice
	c.OobInterface = temp.OobInterface
	c.PacketActionDropOnly = temp.PacketActionDropOnly
	c.Pic = temp.Pic
	c.Skus = temp.Skus
	c.SubRequired = temp.SubRequired
	c.Type = *temp.Type
	return nil
}

// tempConstDeviceSwitch is a temporary struct used for validating the fields of ConstDeviceSwitch.
type tempConstDeviceSwitch struct {
	Alias                *string                   `json:"alias,omitempty"`
	AoscxDevice          *bool                     `json:"aoscx_device,omitempty"`
	CxL2Only             *bool                     `json:"cx_l2_only,omitempty"`
	Defaults             *ConstDeviceSwitchDefault `json:"defaults,omitempty"`
	Description          *string                   `json:"description,omitempty"`
	Display              *string                   `json:"display,omitempty"`
	EvolvedOs            *bool                     `json:"evolved_os,omitempty"`
	EvpnRiType           *string                   `json:"evpn_ri_type,omitempty"`
	Experimental         *bool                     `json:"experimental,omitempty"`
	FansPluggable        *bool                     `json:"fans_pluggable,omitempty"`
	HasBgp               *bool                     `json:"has_bgp,omitempty"`
	HasEts               *bool                     `json:"has_ets,omitempty"`
	HasEvpn              *bool                     `json:"has_evpn,omitempty"`
	HasIrb               *bool                     `json:"has_irb,omitempty"`
	HasOob               *bool                     `json:"has_oob,omitempty"`
	HasPoeOut            *bool                     `json:"has_poe_out,omitempty"`
	HasQosDwrr           *bool                     `json:"has_qos_dwrr,omitempty"`
	HasSnapshot          *bool                     `json:"has_snapshot,omitempty"`
	HasVc                *bool                     `json:"has_vc,omitempty"`
	MaxSlots             *int                      `json:"max_slots,omitempty"`
	Model                *string                   `json:"model,omitempty"`
	Modular              *bool                     `json:"modular,omitempty"`
	NoShapingRate        *bool                     `json:"no_shaping_rate,omitempty"`
	NumberFans           *int                      `json:"number_fans,omitempty"`
	OcDevice             *bool                     `json:"oc_device,omitempty"`
	OobInterface         *string                   `json:"oob_interface,omitempty"`
	PacketActionDropOnly *bool                     `json:"packet_action_drop_only,omitempty"`
	Pic                  map[string]string         `json:"pic,omitempty"`
	Skus                 []string                  `json:"skus,omitempty"`
	SubRequired          *string                   `json:"sub_required,omitempty"`
	Type                 *string                   `json:"type"`
}

func (c *tempConstDeviceSwitch) validate() error {
	var errs []string
	if c.Type == nil {
		errs = append(errs, "required field `type` is missing for type `const_device_switch`")
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "\n"))
}
