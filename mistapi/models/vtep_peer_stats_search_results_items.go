// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
)

// VtepPeerStatsSearchResultsItems represents a VtepPeerStatsSearchResultsItems struct.
// VTEP peer statistic record reported by a device
type VtepPeerStatsSearchResultsItems struct {
	// Local device source VTEP IP (SVTEP-IP)
	Ip *string `json:"ip,omitempty"`
	// Device MAC address
	Mac *string `json:"mac,omitempty"`
	// Unique identifier of a Mist organization
	OrgId *uuid.UUID `json:"org_id,omitempty"`
	// Remote VTEP (peer) endpoint IP
	PeerIp *string `json:"peer_ip,omitempty"`
	// Remote VTEP device MAC address, when the peer is another device in the same org
	PeerMac *string `json:"peer_mac,omitempty"`
	// Received bytes
	RxBytes *int `json:"rx_bytes,omitempty"`
	// Received packets
	RxPkts *int `json:"rx_pkts,omitempty"`
	// Unique identifier of a Mist site
	SiteId *uuid.UUID `json:"site_id,omitempty"`
	// Epoch timestamp, in seconds
	Timestamp *float64 `json:"timestamp,omitempty"`
	// Transmitted bytes
	TxBytes *int `json:"tx_bytes,omitempty"`
	// Transmitted packets
	TxPkts               *int                   `json:"tx_pkts,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for VtepPeerStatsSearchResultsItems,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (v VtepPeerStatsSearchResultsItems) String() string {
	return fmt.Sprintf(
		"VtepPeerStatsSearchResultsItems[Ip=%v, Mac=%v, OrgId=%v, PeerIp=%v, PeerMac=%v, RxBytes=%v, RxPkts=%v, SiteId=%v, Timestamp=%v, TxBytes=%v, TxPkts=%v, AdditionalProperties=%v]",
		v.Ip, v.Mac, v.OrgId, v.PeerIp, v.PeerMac, v.RxBytes, v.RxPkts, v.SiteId, v.Timestamp, v.TxBytes, v.TxPkts, v.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for VtepPeerStatsSearchResultsItems.
// It customizes the JSON marshaling process for VtepPeerStatsSearchResultsItems objects.
func (v VtepPeerStatsSearchResultsItems) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(v.AdditionalProperties,
		"ip", "mac", "org_id", "peer_ip", "peer_mac", "rx_bytes", "rx_pkts", "site_id", "timestamp", "tx_bytes", "tx_pkts"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(v.toMap())
}

// toMap converts the VtepPeerStatsSearchResultsItems object to a map representation for JSON marshaling.
func (v VtepPeerStatsSearchResultsItems) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, v.AdditionalProperties)
	if v.Ip != nil {
		structMap["ip"] = v.Ip
	}
	if v.Mac != nil {
		structMap["mac"] = v.Mac
	}
	if v.OrgId != nil {
		structMap["org_id"] = v.OrgId
	}
	if v.PeerIp != nil {
		structMap["peer_ip"] = v.PeerIp
	}
	if v.PeerMac != nil {
		structMap["peer_mac"] = v.PeerMac
	}
	if v.RxBytes != nil {
		structMap["rx_bytes"] = v.RxBytes
	}
	if v.RxPkts != nil {
		structMap["rx_pkts"] = v.RxPkts
	}
	if v.SiteId != nil {
		structMap["site_id"] = v.SiteId
	}
	if v.Timestamp != nil {
		structMap["timestamp"] = v.Timestamp
	}
	if v.TxBytes != nil {
		structMap["tx_bytes"] = v.TxBytes
	}
	if v.TxPkts != nil {
		structMap["tx_pkts"] = v.TxPkts
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for VtepPeerStatsSearchResultsItems.
// It customizes the JSON unmarshaling process for VtepPeerStatsSearchResultsItems objects.
func (v *VtepPeerStatsSearchResultsItems) UnmarshalJSON(input []byte) error {
	var temp tempVtepPeerStatsSearchResultsItems
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "ip", "mac", "org_id", "peer_ip", "peer_mac", "rx_bytes", "rx_pkts", "site_id", "timestamp", "tx_bytes", "tx_pkts")
	if err != nil {
		return err
	}
	v.AdditionalProperties = additionalProperties

	v.Ip = temp.Ip
	v.Mac = temp.Mac
	v.OrgId = temp.OrgId
	v.PeerIp = temp.PeerIp
	v.PeerMac = temp.PeerMac
	v.RxBytes = temp.RxBytes
	v.RxPkts = temp.RxPkts
	v.SiteId = temp.SiteId
	v.Timestamp = temp.Timestamp
	v.TxBytes = temp.TxBytes
	v.TxPkts = temp.TxPkts
	return nil
}

// tempVtepPeerStatsSearchResultsItems is a temporary struct used for validating the fields of VtepPeerStatsSearchResultsItems.
type tempVtepPeerStatsSearchResultsItems struct {
	Ip        *string    `json:"ip,omitempty"`
	Mac       *string    `json:"mac,omitempty"`
	OrgId     *uuid.UUID `json:"org_id,omitempty"`
	PeerIp    *string    `json:"peer_ip,omitempty"`
	PeerMac   *string    `json:"peer_mac,omitempty"`
	RxBytes   *int       `json:"rx_bytes,omitempty"`
	RxPkts    *int       `json:"rx_pkts,omitempty"`
	SiteId    *uuid.UUID `json:"site_id,omitempty"`
	Timestamp *float64   `json:"timestamp,omitempty"`
	TxBytes   *int       `json:"tx_bytes,omitempty"`
	TxPkts    *int       `json:"tx_pkts,omitempty"`
}
