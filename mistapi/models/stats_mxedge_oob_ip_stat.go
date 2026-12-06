// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// StatsMxedgeOobIpStat represents a StatsMxedgeOobIpStat struct.
// Observed out-of-band management IP settings for a Mist Edge
type StatsMxedgeOobIpStat struct {
	// Unique string values returned or accepted by this schema
	Dns []string `json:"dns,omitempty"`
	// Whether the out-of-band management interface is operating in full-duplex mode
	FullDuplex *bool `json:"full_duplex,omitempty"`
	// IPv4 default gateway for out-of-band management
	Gateway *string `json:"gateway,omitempty"`
	// IPv6 default gateway for out-of-band management
	Gateway6 *string `json:"gateway6,omitempty"`
	// Name of the out-of-band management interface
	Ifname *string `json:"ifname,omitempty"`
	// Out-of-band management IPv4 address
	Ip *string `json:"ip,omitempty"`
	// Out-of-band management IPv6 address
	Ip6 *string `json:"ip6,omitempty"`
	// LLDP neighbors discovered on the out-of-band management interface
	LldpNd []StatsMxedgeOobIpStatLldpNd `json:"lldp_nd,omitempty"`
	// MAC address of the out-of-band management interface
	Mac *string `json:"mac,omitempty"`
	// MTU of the out-of-band management interface
	Mtu *int `json:"mtu,omitempty"`
	// IPv4 netmask for the out-of-band management interface
	Netmask *string `json:"netmask,omitempty"`
	// IPv6 prefix length for the out-of-band management interface
	Netmask6 *string `json:"netmask6,omitempty"`
	// Amount of traffic received since connection
	RxBytes Optional[int64] `json:"rx_bytes"`
	// Number of received packets dropped on the out-of-band management interface
	RxDropped *int `json:"rx_dropped,omitempty"`
	// Number of receive errors observed on the out-of-band management interface
	RxErrors *int `json:"rx_errors,omitempty"`
	// Number of multicast packets received on the out-of-band management interface
	RxMulticast *int `json:"rx_multicast,omitempty"`
	// Amount of packets received since connection
	RxPkts Optional[int64] `json:"rx_pkts"`
	// Current link speed of the out-of-band management interface, in Mbps
	Speed *int `json:"speed,omitempty"`
	// Amount of traffic sent since connection
	TxBytes Optional[int64] `json:"tx_bytes"`
	// Number of transmitted packets dropped on the out-of-band management interface
	TxDropped *int `json:"tx_dropped,omitempty"`
	// Number of transmit errors observed on the out-of-band management interface
	TxErrors *int `json:"tx_errors,omitempty"`
	// Amount of packets sent since connection
	TxPkts Optional[int64] `json:"tx_pkts"`
	// enum: `dhcp`, `disabled`, `static`
	Type *MxedgeMgmtOobIpTypeEnum `json:"type,omitempty"`
	// enum: `autoconf`, `dhcp`, `disabled`, `static`
	Type6                *MxedgeMgmtOobIpType6Enum `json:"type6,omitempty"`
	AdditionalProperties map[string]interface{}    `json:"_"`
}

// String implements the fmt.Stringer interface for StatsMxedgeOobIpStat,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (s StatsMxedgeOobIpStat) String() string {
	return fmt.Sprintf(
		"StatsMxedgeOobIpStat[Dns=%v, FullDuplex=%v, Gateway=%v, Gateway6=%v, Ifname=%v, Ip=%v, Ip6=%v, LldpNd=%v, Mac=%v, Mtu=%v, Netmask=%v, Netmask6=%v, RxBytes=%v, RxDropped=%v, RxErrors=%v, RxMulticast=%v, RxPkts=%v, Speed=%v, TxBytes=%v, TxDropped=%v, TxErrors=%v, TxPkts=%v, Type=%v, Type6=%v, AdditionalProperties=%v]",
		s.Dns, s.FullDuplex, s.Gateway, s.Gateway6, s.Ifname, s.Ip, s.Ip6, s.LldpNd, s.Mac, s.Mtu, s.Netmask, s.Netmask6, s.RxBytes, s.RxDropped, s.RxErrors, s.RxMulticast, s.RxPkts, s.Speed, s.TxBytes, s.TxDropped, s.TxErrors, s.TxPkts, s.Type, s.Type6, s.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for StatsMxedgeOobIpStat.
// It customizes the JSON marshaling process for StatsMxedgeOobIpStat objects.
func (s StatsMxedgeOobIpStat) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(s.AdditionalProperties,
		"dns", "full_duplex", "gateway", "gateway6", "ifname", "ip", "ip6", "lldp_nd", "mac", "mtu", "netmask", "netmask6", "rx_bytes", "rx_dropped", "rx_errors", "rx_multicast", "rx_pkts", "speed", "tx_bytes", "tx_dropped", "tx_errors", "tx_pkts", "type", "type6"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(s.toMap())
}

// toMap converts the StatsMxedgeOobIpStat object to a map representation for JSON marshaling.
func (s StatsMxedgeOobIpStat) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, s.AdditionalProperties)
	if s.Dns != nil {
		structMap["dns"] = s.Dns
	}
	if s.FullDuplex != nil {
		structMap["full_duplex"] = s.FullDuplex
	}
	if s.Gateway != nil {
		structMap["gateway"] = s.Gateway
	}
	if s.Gateway6 != nil {
		structMap["gateway6"] = s.Gateway6
	}
	if s.Ifname != nil {
		structMap["ifname"] = s.Ifname
	}
	if s.Ip != nil {
		structMap["ip"] = s.Ip
	}
	if s.Ip6 != nil {
		structMap["ip6"] = s.Ip6
	}
	if s.LldpNd != nil {
		structMap["lldp_nd"] = s.LldpNd
	}
	if s.Mac != nil {
		structMap["mac"] = s.Mac
	}
	if s.Mtu != nil {
		structMap["mtu"] = s.Mtu
	}
	if s.Netmask != nil {
		structMap["netmask"] = s.Netmask
	}
	if s.Netmask6 != nil {
		structMap["netmask6"] = s.Netmask6
	}
	if s.RxBytes.IsValueSet() {
		if s.RxBytes.Value() != nil {
			structMap["rx_bytes"] = s.RxBytes.Value()
		} else {
			structMap["rx_bytes"] = nil
		}
	}
	if s.RxDropped != nil {
		structMap["rx_dropped"] = s.RxDropped
	}
	if s.RxErrors != nil {
		structMap["rx_errors"] = s.RxErrors
	}
	if s.RxMulticast != nil {
		structMap["rx_multicast"] = s.RxMulticast
	}
	if s.RxPkts.IsValueSet() {
		if s.RxPkts.Value() != nil {
			structMap["rx_pkts"] = s.RxPkts.Value()
		} else {
			structMap["rx_pkts"] = nil
		}
	}
	if s.Speed != nil {
		structMap["speed"] = s.Speed
	}
	if s.TxBytes.IsValueSet() {
		if s.TxBytes.Value() != nil {
			structMap["tx_bytes"] = s.TxBytes.Value()
		} else {
			structMap["tx_bytes"] = nil
		}
	}
	if s.TxDropped != nil {
		structMap["tx_dropped"] = s.TxDropped
	}
	if s.TxErrors != nil {
		structMap["tx_errors"] = s.TxErrors
	}
	if s.TxPkts.IsValueSet() {
		if s.TxPkts.Value() != nil {
			structMap["tx_pkts"] = s.TxPkts.Value()
		} else {
			structMap["tx_pkts"] = nil
		}
	}
	if s.Type != nil {
		structMap["type"] = s.Type
	}
	if s.Type6 != nil {
		structMap["type6"] = s.Type6
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for StatsMxedgeOobIpStat.
// It customizes the JSON unmarshaling process for StatsMxedgeOobIpStat objects.
func (s *StatsMxedgeOobIpStat) UnmarshalJSON(input []byte) error {
	var temp tempStatsMxedgeOobIpStat
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "dns", "full_duplex", "gateway", "gateway6", "ifname", "ip", "ip6", "lldp_nd", "mac", "mtu", "netmask", "netmask6", "rx_bytes", "rx_dropped", "rx_errors", "rx_multicast", "rx_pkts", "speed", "tx_bytes", "tx_dropped", "tx_errors", "tx_pkts", "type", "type6")
	if err != nil {
		return err
	}
	s.AdditionalProperties = additionalProperties

	s.Dns = temp.Dns
	s.FullDuplex = temp.FullDuplex
	s.Gateway = temp.Gateway
	s.Gateway6 = temp.Gateway6
	s.Ifname = temp.Ifname
	s.Ip = temp.Ip
	s.Ip6 = temp.Ip6
	s.LldpNd = temp.LldpNd
	s.Mac = temp.Mac
	s.Mtu = temp.Mtu
	s.Netmask = temp.Netmask
	s.Netmask6 = temp.Netmask6
	s.RxBytes = temp.RxBytes
	s.RxDropped = temp.RxDropped
	s.RxErrors = temp.RxErrors
	s.RxMulticast = temp.RxMulticast
	s.RxPkts = temp.RxPkts
	s.Speed = temp.Speed
	s.TxBytes = temp.TxBytes
	s.TxDropped = temp.TxDropped
	s.TxErrors = temp.TxErrors
	s.TxPkts = temp.TxPkts
	s.Type = temp.Type
	s.Type6 = temp.Type6
	return nil
}

// tempStatsMxedgeOobIpStat is a temporary struct used for validating the fields of StatsMxedgeOobIpStat.
type tempStatsMxedgeOobIpStat struct {
	Dns         []string                     `json:"dns,omitempty"`
	FullDuplex  *bool                        `json:"full_duplex,omitempty"`
	Gateway     *string                      `json:"gateway,omitempty"`
	Gateway6    *string                      `json:"gateway6,omitempty"`
	Ifname      *string                      `json:"ifname,omitempty"`
	Ip          *string                      `json:"ip,omitempty"`
	Ip6         *string                      `json:"ip6,omitempty"`
	LldpNd      []StatsMxedgeOobIpStatLldpNd `json:"lldp_nd,omitempty"`
	Mac         *string                      `json:"mac,omitempty"`
	Mtu         *int                         `json:"mtu,omitempty"`
	Netmask     *string                      `json:"netmask,omitempty"`
	Netmask6    *string                      `json:"netmask6,omitempty"`
	RxBytes     Optional[int64]              `json:"rx_bytes"`
	RxDropped   *int                         `json:"rx_dropped,omitempty"`
	RxErrors    *int                         `json:"rx_errors,omitempty"`
	RxMulticast *int                         `json:"rx_multicast,omitempty"`
	RxPkts      Optional[int64]              `json:"rx_pkts"`
	Speed       *int                         `json:"speed,omitempty"`
	TxBytes     Optional[int64]              `json:"tx_bytes"`
	TxDropped   *int                         `json:"tx_dropped,omitempty"`
	TxErrors    *int                         `json:"tx_errors,omitempty"`
	TxPkts      Optional[int64]              `json:"tx_pkts"`
	Type        *MxedgeMgmtOobIpTypeEnum     `json:"type,omitempty"`
	Type6       *MxedgeMgmtOobIpType6Enum    `json:"type6,omitempty"`
}
