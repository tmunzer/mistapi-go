// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

// AamwProfileActionEnum is a string enum.
// Action applied to files by an Advanced Anti Malware profile. enum: `block`, `permit`
type AamwProfileActionEnum string

const (
	AamwProfileActionEnum_BLOCK  AamwProfileActionEnum = "block"
	AamwProfileActionEnum_PERMIT AamwProfileActionEnum = "permit"
)

// AamwProfileCategoryCategoryEnum is a string enum.
// enum: `archive`, `document`, `pdf`, `executable`, `rich_application`, `library`, `os_package`, `mobile`, `java`, `configuration`, `script`
type AamwProfileCategoryCategoryEnum string

const (
	AamwProfileCategoryCategoryEnum_ARCHIVE         AamwProfileCategoryCategoryEnum = "archive"
	AamwProfileCategoryCategoryEnum_DOCUMENT        AamwProfileCategoryCategoryEnum = "document"
	AamwProfileCategoryCategoryEnum_PDF             AamwProfileCategoryCategoryEnum = "pdf"
	AamwProfileCategoryCategoryEnum_EXECUTABLE      AamwProfileCategoryCategoryEnum = "executable"
	AamwProfileCategoryCategoryEnum_RICHAPPLICATION AamwProfileCategoryCategoryEnum = "rich_application"
	AamwProfileCategoryCategoryEnum_LIBRARY         AamwProfileCategoryCategoryEnum = "library"
	AamwProfileCategoryCategoryEnum_OSPACKAGE       AamwProfileCategoryCategoryEnum = "os_package"
	AamwProfileCategoryCategoryEnum_MOBILE          AamwProfileCategoryCategoryEnum = "mobile"
	AamwProfileCategoryCategoryEnum_JAVA            AamwProfileCategoryCategoryEnum = "java"
	AamwProfileCategoryCategoryEnum_CONFIGURATION   AamwProfileCategoryCategoryEnum = "configuration"
	AamwProfileCategoryCategoryEnum_SCRIPT          AamwProfileCategoryCategoryEnum = "script"
)

// AccountInfobloxCloudNameEnum is a string enum.
// Region keyword of the Infoblox CSP console the account lives in. enum: `eu`, `us` (default)
type AccountInfobloxCloudNameEnum string

const (
	AccountInfobloxCloudNameEnum_EU AccountInfobloxCloudNameEnum = "eu"
	AccountInfobloxCloudNameEnum_US AccountInfobloxCloudNameEnum = "us"
)

// AccountSkyatpCloudNameEnum is a string enum.
// Sky ATP cloud name. enum: `www.amerskyatp.com`, `www.apacskyatp.com`, `www.euroskyatp.com`, `www.canadaskyatp.com`
type AccountSkyatpCloudNameEnum string

const (
	AccountSkyatpCloudNameEnum_ENUMWWWAMERSKYATPCOM   AccountSkyatpCloudNameEnum = "www.amerskyatp.com"
	AccountSkyatpCloudNameEnum_ENUMWWWAPACSKYATPCOM   AccountSkyatpCloudNameEnum = "www.apacskyatp.com"
	AccountSkyatpCloudNameEnum_ENUMWWWEUROSKYATPCOM   AccountSkyatpCloudNameEnum = "www.euroskyatp.com"
	AccountSkyatpCloudNameEnum_ENUMWWWCANADASKYATPCOM AccountSkyatpCloudNameEnum = "www.canadaskyatp.com"
)

// AccountVmwareCloudNameEnum is a string enum.
// Workspace ONE UEM datacenter. enum: `apac` (Tokyo, JP), `emea` (Frankfurt, DE), `na` (Virginia, US), `uat` (test)
type AccountVmwareCloudNameEnum string

const (
	AccountVmwareCloudNameEnum_APAC AccountVmwareCloudNameEnum = "apac"
	AccountVmwareCloudNameEnum_EMEA AccountVmwareCloudNameEnum = "emea"
	AccountVmwareCloudNameEnum_NA   AccountVmwareCloudNameEnum = "na"
	AccountVmwareCloudNameEnum_UAT  AccountVmwareCloudNameEnum = "uat"
)

// AclTagTypeEnum is a string enum.
// enum:
// * `any`: matching anything not identified
// * `aruba_user_role`: Aruba user role matched via `radius_group`
// * `dynamic_gbp`: from the gbp_tag received from RADIUS
// * `gbp_resource`: can only be used in `dst_tags`
// * `mac`
// * `network`
// * `port_usage`
// * `radius_group`
// * `resource`: can only be used in `dst_tags`
// * `static_gbp`: applying gbp tag against matching conditions
// * `subnet`'
type AclTagTypeEnum string

const (
	AclTagTypeEnum_ANY           AclTagTypeEnum = "any"
	AclTagTypeEnum_ARUBAUSERROLE AclTagTypeEnum = "aruba_user_role"
	AclTagTypeEnum_DYNAMICGBP    AclTagTypeEnum = "dynamic_gbp"
	AclTagTypeEnum_GBPRESOURCE   AclTagTypeEnum = "gbp_resource"
	AclTagTypeEnum_MAC           AclTagTypeEnum = "mac"
	AclTagTypeEnum_NETWORK       AclTagTypeEnum = "network"
	AclTagTypeEnum_PORTUSAGE     AclTagTypeEnum = "port_usage"
	AclTagTypeEnum_RADIUSGROUP   AclTagTypeEnum = "radius_group"
	AclTagTypeEnum_RESOURCE      AclTagTypeEnum = "resource"
	AclTagTypeEnum_STATICGBP     AclTagTypeEnum = "static_gbp"
	AclTagTypeEnum_SUBNET        AclTagTypeEnum = "subnet"
)

// AdminComplianceStatusEnum is a string enum.
// trade compliance status. enum: `blocked`, `restricted`
type AdminComplianceStatusEnum string

const (
	AdminComplianceStatusEnum_BLOCKED    AdminComplianceStatusEnum = "blocked"
	AdminComplianceStatusEnum_RESTRICTED AdminComplianceStatusEnum = "restricted"
)

// AdminPrivilegeRoleEnum is a string enum.
// access permissions. enum: `admin`, `helpdesk`, `installer`, `read`, `write`
type AdminPrivilegeRoleEnum string

const (
	AdminPrivilegeRoleEnum_ADMIN     AdminPrivilegeRoleEnum = "admin"
	AdminPrivilegeRoleEnum_HELPDESK  AdminPrivilegeRoleEnum = "helpdesk"
	AdminPrivilegeRoleEnum_INSTALLER AdminPrivilegeRoleEnum = "installer"
	AdminPrivilegeRoleEnum_READ      AdminPrivilegeRoleEnum = "read"
	AdminPrivilegeRoleEnum_WRITE     AdminPrivilegeRoleEnum = "write"
)

// AdminPrivilegeScopeEnum is a string enum.
// enum: `msp`, `org`, `orggroup`, `site`, `sitegroup`
type AdminPrivilegeScopeEnum string

const (
	AdminPrivilegeScopeEnum_MSP       AdminPrivilegeScopeEnum = "msp"
	AdminPrivilegeScopeEnum_ORG       AdminPrivilegeScopeEnum = "org"
	AdminPrivilegeScopeEnum_ORGGROUP  AdminPrivilegeScopeEnum = "orggroup"
	AdminPrivilegeScopeEnum_SITE      AdminPrivilegeScopeEnum = "site"
	AdminPrivilegeScopeEnum_SITEGROUP AdminPrivilegeScopeEnum = "sitegroup"
)

// AdminPrivilegeViewEnum is a string enum.
// UI view name allowed by a custom admin role. enum: `lobby_admin`, `location`, `marketing`, `mxedge_admin`, `reporting`, `security`, `super_observer`, `switch_admin`
type AdminPrivilegeViewEnum string

const (
	AdminPrivilegeViewEnum_LOBBYADMIN    AdminPrivilegeViewEnum = "lobby_admin"
	AdminPrivilegeViewEnum_LOCATION      AdminPrivilegeViewEnum = "location"
	AdminPrivilegeViewEnum_MARKETING     AdminPrivilegeViewEnum = "marketing"
	AdminPrivilegeViewEnum_MXEDGEADMIN   AdminPrivilegeViewEnum = "mxedge_admin"
	AdminPrivilegeViewEnum_REPORTING     AdminPrivilegeViewEnum = "reporting"
	AdminPrivilegeViewEnum_SECURITY      AdminPrivilegeViewEnum = "security"
	AdminPrivilegeViewEnum_SUPEROBSERVER AdminPrivilegeViewEnum = "super_observer"
	AdminPrivilegeViewEnum_SWITCHADMIN   AdminPrivilegeViewEnum = "switch_admin"
)

// AlarmCountDistinctEnum is a string enum.
// enum: `acked`, `group`, `severity`, `type`
type AlarmCountDistinctEnum string

const (
	AlarmCountDistinctEnum_ACKED    AlarmCountDistinctEnum = "acked"
	AlarmCountDistinctEnum_GROUP    AlarmCountDistinctEnum = "group"
	AlarmCountDistinctEnum_SEVERITY AlarmCountDistinctEnum = "severity"
	AlarmCountDistinctEnum_ENUMTYPE AlarmCountDistinctEnum = "type"
)

// AlarmGroupEnum is a string enum.
// Alarm group. enum: `certificate_expiry`, `infrastructure`, `marvis`, `security`
type AlarmGroupEnum string

const (
	AlarmGroupEnum_CERTIFICATEEXPIRY AlarmGroupEnum = "certificate_expiry"
	AlarmGroupEnum_INFRASTRUCTURE    AlarmGroupEnum = "infrastructure"
	AlarmGroupEnum_MARVIS            AlarmGroupEnum = "marvis"
	AlarmGroupEnum_SECURITY          AlarmGroupEnum = "security"
)

// AlarmSeverityEnum is a string enum.
// Severity of the alarm. enum: `critical`, `info`, `warn`
type AlarmSeverityEnum string

const (
	AlarmSeverityEnum_CRITICAL AlarmSeverityEnum = "critical"
	AlarmSeverityEnum_INFO     AlarmSeverityEnum = "info"
	AlarmSeverityEnum_WARN     AlarmSeverityEnum = "warn"
)

// AlarmStatusEnum is a string enum.
// Current lifecycle status of this alarm. enum: `open`, `resolved`
type AlarmStatusEnum string

const (
	AlarmStatusEnum_OPEN     AlarmStatusEnum = "open"
	AlarmStatusEnum_RESOLVED AlarmStatusEnum = "resolved"
)

// AllowDenyEnum is a string enum.
// Policy action value that either allows or denies matching traffic. enum: `allow`, `deny`
type AllowDenyEnum string

const (
	AllowDenyEnum_ALLOW AllowDenyEnum = "allow"
	AllowDenyEnum_DENY  AllowDenyEnum = "deny"
)

// AntennaSelectEnum is a string enum.
// Antenna Mode for AP which supports selectable antennas. enum: `""` (default), `external`, `internal`
type AntennaSelectEnum string

const (
	AntennaSelectEnum_EXTERNAL AntennaSelectEnum = "external"
	AntennaSelectEnum_INTERNAL AntennaSelectEnum = "internal"
)

// ApClientBridgeAuthTypeEnum is a string enum.
// wpa2-AES/CCMPp is assumed when `type`==`psk`. enum: `open`, `psk`
type ApClientBridgeAuthTypeEnum string

const (
	ApClientBridgeAuthTypeEnum_OPEN ApClientBridgeAuthTypeEnum = "open"
	ApClientBridgeAuthTypeEnum_PSK  ApClientBridgeAuthTypeEnum = "psk"
)

// ApEslTypeEnum is a string enum.
// note: ble_config will be ignored if esl_config is enabled and with native mode. enum: `hanshow`, `imagotag`, `native`, `solum`, `vusion`
type ApEslTypeEnum string

const (
	ApEslTypeEnum_HANSHOW  ApEslTypeEnum = "hanshow"
	ApEslTypeEnum_IMAGOTAG ApEslTypeEnum = "imagotag"
	ApEslTypeEnum_NATIVE   ApEslTypeEnum = "native"
	ApEslTypeEnum_SOLUM    ApEslTypeEnum = "solum"
	ApEslTypeEnum_VUSION   ApEslTypeEnum = "vusion"
)

// ApIotPullupEnum is a string enum.
// the type of pull-up the pin uses. enum: `external`, `internal`, `none`
type ApIotPullupEnum string

const (
	ApIotPullupEnum_EXTERNAL ApIotPullupEnum = "external"
	ApIotPullupEnum_INTERNAL ApIotPullupEnum = "internal"
	ApIotPullupEnum_NONE     ApIotPullupEnum = "none"
)

// Dot11BandEnum is a string enum.
// enum: `24`, `5`, `5-dedicated`, `5-selectable`, `6`, `6-dedicated`, `6-selectable`
type Dot11BandEnum string

const (
	Dot11BandEnum_ENUM24          Dot11BandEnum = "24"
	Dot11BandEnum_ENUM5           Dot11BandEnum = "5"
	Dot11BandEnum_ENUM5DEDICATED  Dot11BandEnum = "5-dedicated"
	Dot11BandEnum_ENUM5SELECTABLE Dot11BandEnum = "5-selectable"
	Dot11BandEnum_ENUM6           Dot11BandEnum = "6"
	Dot11BandEnum_ENUM6DEDICATED  Dot11BandEnum = "6-dedicated"
	Dot11BandEnum_ENUM6SELECTABLE Dot11BandEnum = "6-selectable"
)

// ApMeshRoleEnum is a string enum.
// Mesh role for this AP, either base or remote. enum: `base`, `remote`
type ApMeshRoleEnum string

const (
	ApMeshRoleEnum_BASE   ApMeshRoleEnum = "base"
	ApMeshRoleEnum_REMOTE ApMeshRoleEnum = "remote"
)

// ApMqttBrokerProtoEnum is a string enum.
// MQTT broker transport protocol. enum: `ssl`, `tcp`
type ApMqttBrokerProtoEnum string

const (
	ApMqttBrokerProtoEnum_SSL ApMqttBrokerProtoEnum = "ssl"
	ApMqttBrokerProtoEnum_TCP ApMqttBrokerProtoEnum = "tcp"
)

// ApMqttFormatEnum is a string enum.
// Payload format for MQTT published messages. enum: `json`, `raw`
type ApMqttFormatEnum string

const (
	ApMqttFormatEnum_JSON ApMqttFormatEnum = "json"
	ApMqttFormatEnum_RAW  ApMqttFormatEnum = "raw"
)

// ApPortConfigDynamicVlanTypeEnum is a string enum.
// Mapping mode for interpreting dynamic VLAN attributes returned by RADIUS.\ \ enum: `airespace-interface-name`, where the VLAN is determined by parsing\ \ the RADIUS attribute as an Airespace interface name (e.g. "guest"\ \ would map to VLAN 100), or `standard`, where the VLAN is determined by parsing\ \ the RADIUS attribute as a standard VLAN ID number
type ApPortConfigDynamicVlanTypeEnum string

const (
	ApPortConfigDynamicVlanTypeEnum_AIRESPACEINTERFACENAME ApPortConfigDynamicVlanTypeEnum = "airespace-interface-name"
	ApPortConfigDynamicVlanTypeEnum_STANDARD               ApPortConfigDynamicVlanTypeEnum = "standard"
)

// ApPortConfigForwardingEnum is a string enum.
// enum:
// * `all`: local breakout, All VLANs
// * `limited`: local breakout, only the VLANs configured in `port_vlan_id` and `vlan_ids`
// * `mxtunnel`: central breakout to an Org Mist Edge (requires `mxtunnel_id`)
// * `site_mxedge`: central breakout to a Site Mist Edge (requires `mxtunnel_name`)
// * `wxtunnel`': central breakout to an Org WxTunnel (requires `wxtunnel_id`)
type ApPortConfigForwardingEnum string

const (
	ApPortConfigForwardingEnum_ALL        ApPortConfigForwardingEnum = "all"
	ApPortConfigForwardingEnum_LIMITED    ApPortConfigForwardingEnum = "limited"
	ApPortConfigForwardingEnum_MXTUNNEL   ApPortConfigForwardingEnum = "mxtunnel"
	ApPortConfigForwardingEnum_SITEMXEDGE ApPortConfigForwardingEnum = "site_mxedge"
	ApPortConfigForwardingEnum_WXTUNNEL   ApPortConfigForwardingEnum = "wxtunnel"
)

// ApPortConfigMacAuthProtocolEnum is a string enum.
// if `enable_mac_auth`==`true`, allows user to select an authentication protocol. When Mist NAC is enabled, this is forced to `pap`, unless the Org `mist_nac.enable_eap_md5_for_mab` setting is enabled: in that case `eap-md5` is kept and the port still performs MAB (mac-radius) but sends the request as EAP-MD5. enum: `eap-md5`, `eap-peap`, `pap`
type ApPortConfigMacAuthProtocolEnum string

const (
	ApPortConfigMacAuthProtocolEnum_EAPMD5  ApPortConfigMacAuthProtocolEnum = "eap-md5"
	ApPortConfigMacAuthProtocolEnum_EAPPEAP ApPortConfigMacAuthProtocolEnum = "eap-peap"
	ApPortConfigMacAuthProtocolEnum_PAP     ApPortConfigMacAuthProtocolEnum = "pap"
)

// ApPortConfigPortAuthEnum is a string enum.
// When doing port auth. enum: `dot1x`, `none`
type ApPortConfigPortAuthEnum string

const (
	ApPortConfigPortAuthEnum_DOT1X ApPortConfigPortAuthEnum = "dot1x"
	ApPortConfigPortAuthEnum_NONE  ApPortConfigPortAuthEnum = "none"
)

// ApRadioAntennaModeEnum is a string enum.
// enum: `1x1`, `1x4`, `2x2`, `3x3`, `4x4`, `default`
type ApRadioAntennaModeEnum string

const (
	ApRadioAntennaModeEnum_ENUM1X1     ApRadioAntennaModeEnum = "1x1"
	ApRadioAntennaModeEnum_ENUM1X4     ApRadioAntennaModeEnum = "1x4"
	ApRadioAntennaModeEnum_ENUM2X2     ApRadioAntennaModeEnum = "2x2"
	ApRadioAntennaModeEnum_ENUM3X3     ApRadioAntennaModeEnum = "3x3"
	ApRadioAntennaModeEnum_ENUM4X4     ApRadioAntennaModeEnum = "4x4"
	ApRadioAntennaModeEnum_ENUMDEFAULT ApRadioAntennaModeEnum = "default"
)

// ApUsbTypeEnum is a string enum.
// usb config type. enum: `hanshow`, `imagotag`, `solum`, `vusion`
type ApUsbTypeEnum string

const (
	ApUsbTypeEnum_HANSHOW  ApUsbTypeEnum = "hanshow"
	ApUsbTypeEnum_IMAGOTAG ApUsbTypeEnum = "imagotag"
	ApUsbTypeEnum_SOLUM    ApUsbTypeEnum = "solum"
	ApUsbTypeEnum_VUSION   ApUsbTypeEnum = "vusion"
)

// ApUwbConfigTypeEnum is a string enum.
// UWB integration type. enum: `zigpos`
type ApUwbConfigTypeEnum string

const (
	ApUwbConfigTypeEnum_ZIGPOS ApUwbConfigTypeEnum = "zigpos"
)

// ApZigbeeAllowJoinEnum is a string enum.
// Controls whether new Zigbee devices are allowed to join the network. enum: `always`, `manual`
type ApZigbeeAllowJoinEnum string

const (
	ApZigbeeAllowJoinEnum_ALWAYS ApZigbeeAllowJoinEnum = "always"
	ApZigbeeAllowJoinEnum_MANUAL ApZigbeeAllowJoinEnum = "manual"
)

// ApZigbeePowerModeEnum is a string enum.
// enum: `custom`, `default`
type ApZigbeePowerModeEnum string

const (
	ApZigbeePowerModeEnum_CUSTOM      ApZigbeePowerModeEnum = "custom"
	ApZigbeePowerModeEnum_ENUMDEFAULT ApZigbeePowerModeEnum = "default"
)

// ApZigbeeTypeEnum is a string enum.
// enum: `visionline`, `vostio`
type ApZigbeeTypeEnum string

const (
	ApZigbeeTypeEnum_VISIONLINE ApZigbeeTypeEnum = "visionline"
	ApZigbeeTypeEnum_VOSTIO     ApZigbeeTypeEnum = "vostio"
)

// AppProbingCustomAppProtocolEnum is a string enum.
// Probe protocol for a custom application. enum: `http`, `icmp`
type AppProbingCustomAppProtocolEnum string

const (
	AppProbingCustomAppProtocolEnum_HTTP AppProbingCustomAppProtocolEnum = "http"
	AppProbingCustomAppProtocolEnum_ICMP AppProbingCustomAppProtocolEnum = "icmp"
)

// AuditLogCategoryEnum is a string enum.
// Category of a configuration change. enum: `device_config_change`, `nac_change`, `wan_config_change`, `wired_config_change`, `wireless_config_change`
type AuditLogCategoryEnum string

const (
	AuditLogCategoryEnum_DEVICECONFIGCHANGE   AuditLogCategoryEnum = "device_config_change"
	AuditLogCategoryEnum_NACCHANGE            AuditLogCategoryEnum = "nac_change"
	AuditLogCategoryEnum_WANCONFIGCHANGE      AuditLogCategoryEnum = "wan_config_change"
	AuditLogCategoryEnum_WIREDCONFIGCHANGE    AuditLogCategoryEnum = "wired_config_change"
	AuditLogCategoryEnum_WIRELESSCONFIGCHANGE AuditLogCategoryEnum = "wireless_config_change"
)

// AutoPlacementInfoStatusEnum is a string enum.
// the status of autoplacement for a given map. enum: `done`, `error`, `inprogress`, `pending`
type AutoPlacementInfoStatusEnum string

const (
	AutoPlacementInfoStatusEnum_DONE       AutoPlacementInfoStatusEnum = "done"
	AutoPlacementInfoStatusEnum_ENUMERROR  AutoPlacementInfoStatusEnum = "error"
	AutoPlacementInfoStatusEnum_INPROGRESS AutoPlacementInfoStatusEnum = "inprogress"
	AutoPlacementInfoStatusEnum_PENDING    AutoPlacementInfoStatusEnum = "pending"
)

// AutoplacementLocalizationSelectorForEnum is a string enum.
// The selector to choose auto placement or auto orientation. enum: `orientation`, `placement`
type AutoplacementLocalizationSelectorForEnum string

const (
	AutoplacementLocalizationSelectorForEnum_ORIENTATION AutoplacementLocalizationSelectorForEnum = "orientation"
	AutoplacementLocalizationSelectorForEnum_PLACEMENT   AutoplacementLocalizationSelectorForEnum = "placement"
)

// AvprofileFallbackActionEnum is a string enum.
// Action applied when antivirus scanning cannot complete. enum: `block`, `log-and-permit`, `permit`
type AvprofileFallbackActionEnum string

const (
	AvprofileFallbackActionEnum_BLOCK        AvprofileFallbackActionEnum = "block"
	AvprofileFallbackActionEnum_LOGANDPERMIT AvprofileFallbackActionEnum = "log-and-permit"
	AvprofileFallbackActionEnum_PERMIT       AvprofileFallbackActionEnum = "permit"
)

// AvprofileProtocolEnum is a string enum.
// Protocol that can be inspected by an antivirus profile. enum: `ftp`, `http`, `imap`, `pop3`, `smtp`
type AvprofileProtocolEnum string

const (
	AvprofileProtocolEnum_FTP  AvprofileProtocolEnum = "ftp"
	AvprofileProtocolEnum_HTTP AvprofileProtocolEnum = "http"
	AvprofileProtocolEnum_IMAP AvprofileProtocolEnum = "imap"
	AvprofileProtocolEnum_POP3 AvprofileProtocolEnum = "pop3"
	AvprofileProtocolEnum_SMTP AvprofileProtocolEnum = "smtp"
)

// BeaconTypeEnum is a string enum.
// enum: `eddystone-uid`, `eddystone-url`, `ibeacon`
type BeaconTypeEnum string

const (
	BeaconTypeEnum_EDDYSTONEUID BeaconTypeEnum = "eddystone-uid"
	BeaconTypeEnum_EDDYSTONEURL BeaconTypeEnum = "eddystone-url"
	BeaconTypeEnum_IBEACON      BeaconTypeEnum = "ibeacon"
)

// BgpConfigTypeEnum is a string enum.
// Required if `via`==`lan`, `via`==`tunnel` or `via`==`wan`. enum: `external`, `internal`
type BgpConfigTypeEnum string

const (
	BgpConfigTypeEnum_EXTERNAL BgpConfigTypeEnum = "external"
	BgpConfigTypeEnum_INTERNAL BgpConfigTypeEnum = "internal"
)

// BgpConfigViaEnum is a string enum.
// enum: `lan`, `tunnel`, `vpn`, `wan`
type BgpConfigViaEnum string

const (
	BgpConfigViaEnum_LAN    BgpConfigViaEnum = "lan"
	BgpConfigViaEnum_TUNNEL BgpConfigViaEnum = "tunnel"
	BgpConfigViaEnum_VPN    BgpConfigViaEnum = "vpn"
	BgpConfigViaEnum_WAN    BgpConfigViaEnum = "wan"
)

// BgpStatsStateEnum is a string enum.
// enum: `active`, `connect`, `established`, `idle`, `open_config`, `open_sent`
type BgpStatsStateEnum string

const (
	BgpStatsStateEnum_ACTIVE      BgpStatsStateEnum = "active"
	BgpStatsStateEnum_CONNECT     BgpStatsStateEnum = "connect"
	BgpStatsStateEnum_ESTABLISHED BgpStatsStateEnum = "established"
	BgpStatsStateEnum_IDLE        BgpStatsStateEnum = "idle"
	BgpStatsStateEnum_OPENCONFIG  BgpStatsStateEnum = "open_config"
	BgpStatsStateEnum_OPENSENT    BgpStatsStateEnum = "open_sent"
)

// BleConfigBeaconRateModeEnum is a string enum.
// Beacon rate mode for Mist BLE beacons; use custom to set beacon_rate. enum: `custom`, `default`
type BleConfigBeaconRateModeEnum string

const (
	BleConfigBeaconRateModeEnum_CUSTOM      BleConfigBeaconRateModeEnum = "custom"
	BleConfigBeaconRateModeEnum_ENUMDEFAULT BleConfigBeaconRateModeEnum = "default"
)

// BleConfigPowerModeEnum is a string enum.
// Transmit power mode for BLE beacons; use `custom` to set explicit power. enum: `custom`, `default`
type BleConfigPowerModeEnum string

const (
	BleConfigPowerModeEnum_CUSTOM      BleConfigPowerModeEnum = "custom"
	BleConfigPowerModeEnum_ENUMDEFAULT BleConfigPowerModeEnum = "default"
)

// CaptureClientTypeEnum is a string enum.
// Packet capture type discriminator for client captures. enum: `client`
type CaptureClientTypeEnum string

const (
	CaptureClientTypeEnum_CLIENT CaptureClientTypeEnum = "client"
)

// CaptureGatewayFormatEnum is a string enum.
// Output format for the gateway packet capture. enum: `stream`
type CaptureGatewayFormatEnum string

const (
	CaptureGatewayFormatEnum_STREAM CaptureGatewayFormatEnum = "stream"
)

// CaptureGatewayTypeEnum is a string enum.
// Packet capture type discriminator for gateway captures. enum: `gateway`
type CaptureGatewayTypeEnum string

const (
	CaptureGatewayTypeEnum_GATEWAY CaptureGatewayTypeEnum = "gateway"
)

// CaptureMxedgeFormatEnum is a string enum.
// PCAP format. enum:
// * `stream`: to Mist cloud
// * `tzsp`: stream packets (over UDP as TZSP packets) to a remote host (typically running Wireshark)
type CaptureMxedgeFormatEnum string

const (
	CaptureMxedgeFormatEnum_STREAM CaptureMxedgeFormatEnum = "stream"
	CaptureMxedgeFormatEnum_TZSP   CaptureMxedgeFormatEnum = "tzsp"
)

// CaptureMxedgeTypeEnum is a string enum.
// Packet capture type discriminator for Mist Edge captures. enum: `mxedge`
type CaptureMxedgeTypeEnum string

const (
	CaptureMxedgeTypeEnum_MXEDGE CaptureMxedgeTypeEnum = "mxedge"
)

// CaptureNewAssocTypeEnum is a string enum.
// Packet capture type discriminator for new association captures. enum: `new_assoc`
type CaptureNewAssocTypeEnum string

const (
	CaptureNewAssocTypeEnum_NEWASSOC CaptureNewAssocTypeEnum = "new_assoc"
)

// CaptureRadiotapBandEnum is a string enum.
// enum: `24`, `24,5,6`, `5`, `6`
type CaptureRadiotapBandEnum string

const (
	CaptureRadiotapBandEnum_ENUM24   CaptureRadiotapBandEnum = "24"
	CaptureRadiotapBandEnum_ENUM2456 CaptureRadiotapBandEnum = "24,5,6"
	CaptureRadiotapBandEnum_ENUM5    CaptureRadiotapBandEnum = "5"
	CaptureRadiotapBandEnum_ENUM6    CaptureRadiotapBandEnum = "6"
)

// CaptureRadiotapFormatEnum is a string enum.
// Output format for the radiotap packet capture. enum: `pcap`, `stream`
type CaptureRadiotapFormatEnum string

const (
	CaptureRadiotapFormatEnum_PCAP   CaptureRadiotapFormatEnum = "pcap"
	CaptureRadiotapFormatEnum_STREAM CaptureRadiotapFormatEnum = "stream"
)

// CaptureRadiotapTypeEnum is a string enum.
// Packet capture type discriminator for radiotap captures. enum: `radiotap`
type CaptureRadiotapTypeEnum string

const (
	CaptureRadiotapTypeEnum_RADIOTAP CaptureRadiotapTypeEnum = "radiotap"
)

// CaptureRadiotapwiredBandEnum is a string enum.
// only used for radiotap. enum: `24`, `24,5,6`, `5`, `6`
type CaptureRadiotapwiredBandEnum string

const (
	CaptureRadiotapwiredBandEnum_ENUM24   CaptureRadiotapwiredBandEnum = "24"
	CaptureRadiotapwiredBandEnum_ENUM2456 CaptureRadiotapwiredBandEnum = "24,5,6"
	CaptureRadiotapwiredBandEnum_ENUM5    CaptureRadiotapwiredBandEnum = "5"
	CaptureRadiotapwiredBandEnum_ENUM6    CaptureRadiotapwiredBandEnum = "6"
)

// CaptureRadiotapwiredFormatEnum is a string enum.
// Output format for the combined packet capture. enum: `pcap`, `stream`
type CaptureRadiotapwiredFormatEnum string

const (
	CaptureRadiotapwiredFormatEnum_PCAP   CaptureRadiotapwiredFormatEnum = "pcap"
	CaptureRadiotapwiredFormatEnum_STREAM CaptureRadiotapwiredFormatEnum = "stream"
)

// CaptureRadiotapwiredTypeEnum is a string enum.
// Packet capture type discriminator for combined radiotap and wired captures. enum: `radiotap,wired`
type CaptureRadiotapwiredTypeEnum string

const (
	CaptureRadiotapwiredTypeEnum_ENUMRADIOTAPWIRED CaptureRadiotapwiredTypeEnum = "radiotap,wired"
)

// CaptureScanApsBandEnum is a string enum.
// Only Single value allowed. enum: `24`, `5`, `6`
type CaptureScanApsBandEnum string

const (
	CaptureScanApsBandEnum_ENUM24 CaptureScanApsBandEnum = "24"
	CaptureScanApsBandEnum_ENUM5  CaptureScanApsBandEnum = "5"
	CaptureScanApsBandEnum_ENUM6  CaptureScanApsBandEnum = "6"
)

// CaptureScanBandEnum is a string enum.
// Only Single value allowed, default value gets applied when user provides wrong values. enum: `24`, `5`, `6`
type CaptureScanBandEnum string

const (
	CaptureScanBandEnum_ENUM24 CaptureScanBandEnum = "24"
	CaptureScanBandEnum_ENUM5  CaptureScanBandEnum = "5"
	CaptureScanBandEnum_ENUM6  CaptureScanBandEnum = "6"
)

// CaptureScanFormatEnum is a string enum.
// Output format for the scan radio packet capture. enum: `pcap`, `stream`
type CaptureScanFormatEnum string

const (
	CaptureScanFormatEnum_PCAP   CaptureScanFormatEnum = "pcap"
	CaptureScanFormatEnum_STREAM CaptureScanFormatEnum = "stream"
)

// CaptureScanTypeEnum is a string enum.
// Packet capture type discriminator for scan radio captures. enum: `scan`
type CaptureScanTypeEnum string

const (
	CaptureScanTypeEnum_SCAN CaptureScanTypeEnum = "scan"
)

// CaptureSwitchFormatEnum is a string enum.
// Output format for the switch packet capture. enum: `stream`
type CaptureSwitchFormatEnum string

const (
	CaptureSwitchFormatEnum_STREAM CaptureSwitchFormatEnum = "stream"
)

// CaptureSwitchTypeEnum is a string enum.
// Packet capture type discriminator for switch captures. enum: `switch`
type CaptureSwitchTypeEnum string

const (
	CaptureSwitchTypeEnum_ENUMSWITCH CaptureSwitchTypeEnum = "switch"
)

// CaptureWiredFormatEnum is a string enum.
// pcap format. enum: `pcap`, `stream`
type CaptureWiredFormatEnum string

const (
	CaptureWiredFormatEnum_PCAP   CaptureWiredFormatEnum = "pcap"
	CaptureWiredFormatEnum_STREAM CaptureWiredFormatEnum = "stream"
)

// CaptureWiredTypeEnum is a string enum.
// Packet capture type discriminator for wired captures. enum: `wired`
type CaptureWiredTypeEnum string

const (
	CaptureWiredTypeEnum_WIRED CaptureWiredTypeEnum = "wired"
)

// CaptureWirelessBandEnum is a string enum.
// enum: `24`, `5`, `6`
type CaptureWirelessBandEnum string

const (
	CaptureWirelessBandEnum_ENUM24 CaptureWirelessBandEnum = "24"
	CaptureWirelessBandEnum_ENUM5  CaptureWirelessBandEnum = "5"
	CaptureWirelessBandEnum_ENUM6  CaptureWirelessBandEnum = "6"
)

// CaptureWirelessFormatEnum is a string enum.
// pcap format. enum: `pcap`, `stream`
type CaptureWirelessFormatEnum string

const (
	CaptureWirelessFormatEnum_PCAP   CaptureWirelessFormatEnum = "pcap"
	CaptureWirelessFormatEnum_STREAM CaptureWirelessFormatEnum = "stream"
)

// CaptureWirelessTypeEnum is a string enum.
// Packet capture type discriminator for wireless captures. enum: `wireless`
type CaptureWirelessTypeEnum string

const (
	CaptureWirelessTypeEnum_WIRELESS CaptureWirelessTypeEnum = "wireless"
)

// ClaimTypeEnum is a string enum.
// what to claim. enum: `all`, `inventory`, `license`
type ClaimTypeEnum string

const (
	ClaimTypeEnum_ALL       ClaimTypeEnum = "all"
	ClaimTypeEnum_INVENTORY ClaimTypeEnum = "inventory"
	ClaimTypeEnum_LICENSE   ClaimTypeEnum = "license"
)

// ClaimTypeAsyncEnum is a string enum.
// Claim scope for async inventory claiming. enum: `all`, `inventory`
type ClaimTypeAsyncEnum string

const (
	ClaimTypeAsyncEnum_ALL       ClaimTypeAsyncEnum = "all"
	ClaimTypeAsyncEnum_INVENTORY ClaimTypeAsyncEnum = "inventory"
)

// ClientInfoSourceEnum is a string enum.
// source from where the client was learned (lldp, mac). enum: `lldp`, `mac`
type ClientInfoSourceEnum string

const (
	ClientInfoSourceEnum_LLDP ClientInfoSourceEnum = "lldp"
	ClientInfoSourceEnum_MAC  ClientInfoSourceEnum = "mac"
)

// ClientKeyMgmtEnum is a string enum.
// Key management protocol used for the latest authentication. enum: `WPA2-PSK`, `WPA2-PSK/CCMP`, `WPA2-PSK-FT`, `WPA2-PSK-SHA256`, `WPA3-EAP-SHA256`, `WPA3-EAP-SHA256/CCMP`, `WPA3-EAP-FT/GCMP256`, `WPA3-SAE-FT`, `WPA3-SAE-PSK`
type ClientKeyMgmtEnum string

const (
	ClientKeyMgmtEnum_WPA2PSK               ClientKeyMgmtEnum = "WPA2-PSK"
	ClientKeyMgmtEnum_ENUMWPA2PSKCCMP       ClientKeyMgmtEnum = "WPA2-PSK/CCMP"
	ClientKeyMgmtEnum_WPA2PSKFT             ClientKeyMgmtEnum = "WPA2-PSK-FT"
	ClientKeyMgmtEnum_WPA2PSKSHA256         ClientKeyMgmtEnum = "WPA2-PSK-SHA256"
	ClientKeyMgmtEnum_WPA3EAPSHA256         ClientKeyMgmtEnum = "WPA3-EAP-SHA256"
	ClientKeyMgmtEnum_ENUMWPA3EAPSHA256CCMP ClientKeyMgmtEnum = "WPA3-EAP-SHA256/CCMP"
	ClientKeyMgmtEnum_ENUMWPA3EAPFTGCMP256  ClientKeyMgmtEnum = "WPA3-EAP-FT/GCMP256"
	ClientKeyMgmtEnum_WPA3SAEFT             ClientKeyMgmtEnum = "WPA3-SAE-FT"
	ClientKeyMgmtEnum_WPA3SAEPSK            ClientKeyMgmtEnum = "WPA3-SAE-PSK"
)

// ConfigSwitchLocalAccountsUserRoleEnum is a string enum.
// enum: `admin`, `helpdesk`, `none`, `read`
type ConfigSwitchLocalAccountsUserRoleEnum string

const (
	ConfigSwitchLocalAccountsUserRoleEnum_ADMIN    ConfigSwitchLocalAccountsUserRoleEnum = "admin"
	ConfigSwitchLocalAccountsUserRoleEnum_HELPDESK ConfigSwitchLocalAccountsUserRoleEnum = "helpdesk"
	ConfigSwitchLocalAccountsUserRoleEnum_NONE     ConfigSwitchLocalAccountsUserRoleEnum = "none"
	ConfigSwitchLocalAccountsUserRoleEnum_READ     ConfigSwitchLocalAccountsUserRoleEnum = "read"
)

// ConstApplicationsDeviceTypeEnum is a string enum.
// Device family used to filter the recognized applications. enum: `ap`, `gateway`
type ConstApplicationsDeviceTypeEnum string

const (
	ConstApplicationsDeviceTypeEnum_AP      ConstApplicationsDeviceTypeEnum = "ap"
	ConstApplicationsDeviceTypeEnum_GATEWAY ConstApplicationsDeviceTypeEnum = "gateway"
)

// ConstDeviceApBand24UsageEnum is a string enum.
// enum: `24`, `5`, `6`
type ConstDeviceApBand24UsageEnum string

const (
	ConstDeviceApBand24UsageEnum_ENUM24 ConstDeviceApBand24UsageEnum = "24"
	ConstDeviceApBand24UsageEnum_ENUM5  ConstDeviceApBand24UsageEnum = "5"
	ConstDeviceApBand24UsageEnum_ENUM6  ConstDeviceApBand24UsageEnum = "6"
)

// ConstDeviceApExtiosDefaultDirEnum is a string enum.
// Default direction for this external I/O port. enum: `IN`, `OUT`
type ConstDeviceApExtiosDefaultDirEnum string

const (
	ConstDeviceApExtiosDefaultDirEnum_IN  ConstDeviceApExtiosDefaultDirEnum = "IN"
	ConstDeviceApExtiosDefaultDirEnum_OUT ConstDeviceApExtiosDefaultDirEnum = "OUT"
)

// ConstDeviceTypeApEnum is a string enum.
// Device Type. enum: `ap`
type ConstDeviceTypeApEnum string

const (
	ConstDeviceTypeApEnum_AP ConstDeviceTypeApEnum = "ap"
)

// ConstDeviceTypeGatewayEnum is a string enum.
// Device Type. enum: `gateway`
type ConstDeviceTypeGatewayEnum string

const (
	ConstDeviceTypeGatewayEnum_GATEWAY ConstDeviceTypeGatewayEnum = "gateway"
)

// ConstDeviceTypeSwitchEnum is a string enum.
// Device Type. enum: `switch`
type ConstDeviceTypeSwitchEnum string

const (
	ConstDeviceTypeSwitchEnum_ENUMSWITCH ConstDeviceTypeSwitchEnum = "switch"
)

// ConstInsightMetricsPropertyScopeEnum is a string enum.
// enum: `ap`, `client`, `device`, `gateway`, `map`, `msp`, `mxcluster`, `mxedge`, `org`, `otherdevice`, `rssizone`, `sdkclient`, `site`, `switch`, `wlan`, `zone`
type ConstInsightMetricsPropertyScopeEnum string

const (
	ConstInsightMetricsPropertyScopeEnum_AP          ConstInsightMetricsPropertyScopeEnum = "ap"
	ConstInsightMetricsPropertyScopeEnum_CLIENT      ConstInsightMetricsPropertyScopeEnum = "client"
	ConstInsightMetricsPropertyScopeEnum_DEVICE      ConstInsightMetricsPropertyScopeEnum = "device"
	ConstInsightMetricsPropertyScopeEnum_GATEWAY     ConstInsightMetricsPropertyScopeEnum = "gateway"
	ConstInsightMetricsPropertyScopeEnum_ENUMMAP     ConstInsightMetricsPropertyScopeEnum = "map"
	ConstInsightMetricsPropertyScopeEnum_MSP         ConstInsightMetricsPropertyScopeEnum = "msp"
	ConstInsightMetricsPropertyScopeEnum_MXCLUSTER   ConstInsightMetricsPropertyScopeEnum = "mxcluster"
	ConstInsightMetricsPropertyScopeEnum_MXEDGE      ConstInsightMetricsPropertyScopeEnum = "mxedge"
	ConstInsightMetricsPropertyScopeEnum_ORG         ConstInsightMetricsPropertyScopeEnum = "org"
	ConstInsightMetricsPropertyScopeEnum_OTHERDEVICE ConstInsightMetricsPropertyScopeEnum = "otherdevice"
	ConstInsightMetricsPropertyScopeEnum_RSSIZONE    ConstInsightMetricsPropertyScopeEnum = "rssizone"
	ConstInsightMetricsPropertyScopeEnum_SDKCLIENT   ConstInsightMetricsPropertyScopeEnum = "sdkclient"
	ConstInsightMetricsPropertyScopeEnum_SITE        ConstInsightMetricsPropertyScopeEnum = "site"
	ConstInsightMetricsPropertyScopeEnum_ENUMSWITCH  ConstInsightMetricsPropertyScopeEnum = "switch"
	ConstInsightMetricsPropertyScopeEnum_WLAN        ConstInsightMetricsPropertyScopeEnum = "wlan"
	ConstInsightMetricsPropertyScopeEnum_ZONE        ConstInsightMetricsPropertyScopeEnum = "zone"
)

// ConstLicenseTypeEnforcementLevelEnum is a string enum.
// Level at which the license is enforced. enum: `org`, `site`.
type ConstLicenseTypeEnforcementLevelEnum string

const (
	ConstLicenseTypeEnforcementLevelEnum_ORG  ConstLicenseTypeEnforcementLevelEnum = "org"
	ConstLicenseTypeEnforcementLevelEnum_SITE ConstLicenseTypeEnforcementLevelEnum = "site"
)

// CountOrgDevicesMxtunnelStatusEnum is a string enum.
// Mist Tunnel status value used when counting organization devices. enum: `down`, `up`
type CountOrgDevicesMxtunnelStatusEnum string

const (
	CountOrgDevicesMxtunnelStatusEnum_DOWN CountOrgDevicesMxtunnelStatusEnum = "down"
	CountOrgDevicesMxtunnelStatusEnum_UP   CountOrgDevicesMxtunnelStatusEnum = "up"
)

// CountPbnDistinctEnum is a string enum.
// Fields that can be used to group PBN advisory count results. enum: `versions`, `models`, `customer_risk`, `bug_type`
type CountPbnDistinctEnum string

const (
	CountPbnDistinctEnum_VERSIONS     CountPbnDistinctEnum = "versions"
	CountPbnDistinctEnum_ENUMMODELS   CountPbnDistinctEnum = "models"
	CountPbnDistinctEnum_CUSTOMERRISK CountPbnDistinctEnum = "customer_risk"
	CountPbnDistinctEnum_BUGTYPE      CountPbnDistinctEnum = "bug_type"
)

// CountSirtDistinctEnum is a string enum.
// Fields that can be used to group SIRT advisory count results. enum: `versions`, `models`, `severity`, `jsa_updated_date`
type CountSirtDistinctEnum string

const (
	CountSirtDistinctEnum_VERSIONS       CountSirtDistinctEnum = "versions"
	CountSirtDistinctEnum_ENUMMODELS     CountSirtDistinctEnum = "models"
	CountSirtDistinctEnum_SEVERITY       CountSirtDistinctEnum = "severity"
	CountSirtDistinctEnum_JSAUPDATEDDATE CountSirtDistinctEnum = "jsa_updated_date"
)

// CountSiteCallsDistinctEnum is a string enum.
// Distinct field used when counting site call statistics. enum: `mac`
type CountSiteCallsDistinctEnum string

const (
	CountSiteCallsDistinctEnum_MAC CountSiteCallsDistinctEnum = "mac"
)

// CountUsermacDistinctEnum is a string enum.
// Fields that can be used to group user MAC count results. enum: `mac`, `name`, `labels`, `org_id`
type CountUsermacDistinctEnum string

const (
	CountUsermacDistinctEnum_MAC    CountUsermacDistinctEnum = "mac"
	CountUsermacDistinctEnum_NAME   CountUsermacDistinctEnum = "name"
	CountUsermacDistinctEnum_LABELS CountUsermacDistinctEnum = "labels"
	CountUsermacDistinctEnum_ORGID  CountUsermacDistinctEnum = "org_id"
)

// DayOfWeekEnum is a string enum.
// enum: `any`, `fri`, `mon`, `sat`, `sun`, `thu`, `tue`, `wed`
type DayOfWeekEnum string

const (
	DayOfWeekEnum_ANY DayOfWeekEnum = "any"
	DayOfWeekEnum_FRI DayOfWeekEnum = "fri"
	DayOfWeekEnum_MON DayOfWeekEnum = "mon"
	DayOfWeekEnum_SAT DayOfWeekEnum = "sat"
	DayOfWeekEnum_SUN DayOfWeekEnum = "sun"
	DayOfWeekEnum_THU DayOfWeekEnum = "thu"
	DayOfWeekEnum_TUE DayOfWeekEnum = "tue"
	DayOfWeekEnum_WED DayOfWeekEnum = "wed"
)

// DeviceEnumWithAllEnum is a string enum.
// device type. enum: `all`, `ap`, `gateway`, `switch`. Default is `ap`
type DeviceEnumWithAllEnum string

const (
	DeviceEnumWithAllEnum_ALL        DeviceEnumWithAllEnum = "all"
	DeviceEnumWithAllEnum_AP         DeviceEnumWithAllEnum = "ap"
	DeviceEnumWithAllEnum_ENUMSWITCH DeviceEnumWithAllEnum = "switch"
	DeviceEnumWithAllEnum_GATEWAY    DeviceEnumWithAllEnum = "gateway"
)

// DeviceSearchRadiusFilterStatusEnum is a string enum.
// Status of the device search RADIUS filter. enum: `up`, `down`, `unreachable`
type DeviceSearchRadiusFilterStatusEnum string

const (
	DeviceSearchRadiusFilterStatusEnum_UP          DeviceSearchRadiusFilterStatusEnum = "up"
	DeviceSearchRadiusFilterStatusEnum_DOWN        DeviceSearchRadiusFilterStatusEnum = "down"
	DeviceSearchRadiusFilterStatusEnum_UNREACHABLE DeviceSearchRadiusFilterStatusEnum = "unreachable"
)

// DeviceStatusEnum is a string enum.
// enum: `all`, `connected`, `disconnected`
type DeviceStatusEnum string

const (
	DeviceStatusEnum_ALL          DeviceStatusEnum = "all"
	DeviceStatusEnum_CONNECTED    DeviceStatusEnum = "connected"
	DeviceStatusEnum_DISCONNECTED DeviceStatusEnum = "disconnected"
)

// DeviceStatusFilterEnum is a string enum.
// Filter devices based on their status. enum: `connected`, `disconnected`
type DeviceStatusFilterEnum string

const (
	DeviceStatusFilterEnum_CONNECTED    DeviceStatusFilterEnum = "connected"
	DeviceStatusFilterEnum_DISCONNECTED DeviceStatusFilterEnum = "disconnected"
)

// DeviceTypeEnum is a string enum.
// enum: `ap`, `gateway`, `switch`
type DeviceTypeEnum string

const (
	DeviceTypeEnum_AP         DeviceTypeEnum = "ap"
	DeviceTypeEnum_GATEWAY    DeviceTypeEnum = "gateway"
	DeviceTypeEnum_ENUMSWITCH DeviceTypeEnum = "switch"
)

// DeviceTypeApEnum is a string enum.
// Device Type. enum: `ap`
type DeviceTypeApEnum string

const (
	DeviceTypeApEnum_AP DeviceTypeApEnum = "ap"
)

// DeviceTypeDefaultApEnum is a string enum.
// enum: `ap`, `gateway`, `switch`
type DeviceTypeDefaultApEnum string

const (
	DeviceTypeDefaultApEnum_AP         DeviceTypeDefaultApEnum = "ap"
	DeviceTypeDefaultApEnum_GATEWAY    DeviceTypeDefaultApEnum = "gateway"
	DeviceTypeDefaultApEnum_ENUMSWITCH DeviceTypeDefaultApEnum = "switch"
)

// DeviceTypeGatewayEnum is a string enum.
// Device Type. enum: `gateway`
type DeviceTypeGatewayEnum string

const (
	DeviceTypeGatewayEnum_GATEWAY DeviceTypeGatewayEnum = "gateway"
)

// DeviceTypeSwitchEnum is a string enum.
// Device Type. enum: `switch`
type DeviceTypeSwitchEnum string

const (
	DeviceTypeSwitchEnum_ENUMSWITCH DeviceTypeSwitchEnum = "switch"
)

// DeviceVersionsTypeEnum is a string enum.
// enum: `ap`, `gateway`, `router`, `switch`
type DeviceVersionsTypeEnum string

const (
	DeviceVersionsTypeEnum_AP         DeviceVersionsTypeEnum = "ap"
	DeviceVersionsTypeEnum_GATEWAY    DeviceVersionsTypeEnum = "gateway"
	DeviceVersionsTypeEnum_ROUTER     DeviceVersionsTypeEnum = "router"
	DeviceVersionsTypeEnum_ENUMSWITCH DeviceVersionsTypeEnum = "switch"
)

// DhcpdConfigOptionTypeEnum is a string enum.
// enum: `boolean`, `hex`, `int16`, `int32`, `ip`, `string`, `uint16`, `uint32`
type DhcpdConfigOptionTypeEnum string

const (
	DhcpdConfigOptionTypeEnum_BOOLEAN    DhcpdConfigOptionTypeEnum = "boolean"
	DhcpdConfigOptionTypeEnum_HEX        DhcpdConfigOptionTypeEnum = "hex"
	DhcpdConfigOptionTypeEnum_ENUMINT16  DhcpdConfigOptionTypeEnum = "int16"
	DhcpdConfigOptionTypeEnum_ENUMINT32  DhcpdConfigOptionTypeEnum = "int32"
	DhcpdConfigOptionTypeEnum_IP         DhcpdConfigOptionTypeEnum = "ip"
	DhcpdConfigOptionTypeEnum_ENUMSTRING DhcpdConfigOptionTypeEnum = "string"
	DhcpdConfigOptionTypeEnum_ENUMUINT16 DhcpdConfigOptionTypeEnum = "uint16"
	DhcpdConfigOptionTypeEnum_ENUMUINT32 DhcpdConfigOptionTypeEnum = "uint32"
)

// DhcpdConfigTypeEnum is a string enum.
// enum: `local` (DHCP Server), `none`, `relay` (DHCP Relay)
type DhcpdConfigTypeEnum string

const (
	DhcpdConfigTypeEnum_LOCAL DhcpdConfigTypeEnum = "local"
	DhcpdConfigTypeEnum_NONE  DhcpdConfigTypeEnum = "none"
	DhcpdConfigTypeEnum_RELAY DhcpdConfigTypeEnum = "relay"
)

// DhcpdConfigVendorOptionTypeEnum is a string enum.
// enum: `boolean`, `hex`, `int16`, `int32`, `ip`, `string`, `uint16`, `uint32`
type DhcpdConfigVendorOptionTypeEnum string

const (
	DhcpdConfigVendorOptionTypeEnum_BOOLEAN    DhcpdConfigVendorOptionTypeEnum = "boolean"
	DhcpdConfigVendorOptionTypeEnum_HEX        DhcpdConfigVendorOptionTypeEnum = "hex"
	DhcpdConfigVendorOptionTypeEnum_ENUMINT16  DhcpdConfigVendorOptionTypeEnum = "int16"
	DhcpdConfigVendorOptionTypeEnum_ENUMINT32  DhcpdConfigVendorOptionTypeEnum = "int32"
	DhcpdConfigVendorOptionTypeEnum_IP         DhcpdConfigVendorOptionTypeEnum = "ip"
	DhcpdConfigVendorOptionTypeEnum_ENUMSTRING DhcpdConfigVendorOptionTypeEnum = "string"
	DhcpdConfigVendorOptionTypeEnum_ENUMUINT16 DhcpdConfigVendorOptionTypeEnum = "uint16"
	DhcpdConfigVendorOptionTypeEnum_ENUMUINT32 DhcpdConfigVendorOptionTypeEnum = "uint32"
)

// DiscoveredDeviceTypeEnum is a string enum.
// Type of the discovered device. enum: `ap`, `camera`, `digital_signage`, `endpoint`, `gateway`, `switch`, `unknown`, `voip`
type DiscoveredDeviceTypeEnum string

const (
	DiscoveredDeviceTypeEnum_AP             DiscoveredDeviceTypeEnum = "ap"
	DiscoveredDeviceTypeEnum_CAMERA         DiscoveredDeviceTypeEnum = "camera"
	DiscoveredDeviceTypeEnum_DIGITALSIGNAGE DiscoveredDeviceTypeEnum = "digital_signage"
	DiscoveredDeviceTypeEnum_ENDPOINT       DiscoveredDeviceTypeEnum = "endpoint"
	DiscoveredDeviceTypeEnum_GATEWAY        DiscoveredDeviceTypeEnum = "gateway"
	DiscoveredDeviceTypeEnum_ENUMSWITCH     DiscoveredDeviceTypeEnum = "switch"
	DiscoveredDeviceTypeEnum_UNKNOWN        DiscoveredDeviceTypeEnum = "unknown"
	DiscoveredDeviceTypeEnum_VOIP           DiscoveredDeviceTypeEnum = "voip"
)

// DiscoveredSwitchMetricTypeEnum is a string enum.
// enum: `inactive_wired_vlans`, `poe_compliance`, `switch_ap_affinity`, `version_compliance`
type DiscoveredSwitchMetricTypeEnum string

const (
	DiscoveredSwitchMetricTypeEnum_INACTIVEWIREDVLANS DiscoveredSwitchMetricTypeEnum = "inactive_wired_vlans"
	DiscoveredSwitchMetricTypeEnum_POECOMPLIANCE      DiscoveredSwitchMetricTypeEnum = "poe_compliance"
	DiscoveredSwitchMetricTypeEnum_SWITCHAPAFFINITY   DiscoveredSwitchMetricTypeEnum = "switch_ap_affinity"
	DiscoveredSwitchMetricTypeEnum_VERSIONCOMPLIANCE  DiscoveredSwitchMetricTypeEnum = "version_compliance"
)

// DiscoveredSwitchesMetricScopeEnum is a string enum.
// Scope level used when querying discovered switch metrics. enum: `site`, `switch`
type DiscoveredSwitchesMetricScopeEnum string

const (
	DiscoveredSwitchesMetricScopeEnum_SITE       DiscoveredSwitchesMetricScopeEnum = "site"
	DiscoveredSwitchesMetricScopeEnum_ENUMSWITCH DiscoveredSwitchesMetricScopeEnum = "switch"
)

// Dot11BandwidthEnum is a int enum.
// channel width for the band.enum: `0`(disabled, response only), `20`, `40`, `80` (only applicable for band_5 and band_6), `160` (only for band_6)
type Dot11BandwidthEnum int

const (
	Dot11BandwidthEnum_ENUM0   Dot11BandwidthEnum = 0
	Dot11BandwidthEnum_ENUM20  Dot11BandwidthEnum = 20
	Dot11BandwidthEnum_ENUM40  Dot11BandwidthEnum = 40
	Dot11BandwidthEnum_ENUM80  Dot11BandwidthEnum = 80
	Dot11BandwidthEnum_ENUM160 Dot11BandwidthEnum = 160
)

// Dot11Bandwidth24Enum is a int enum.
// channel width for the 2.4GHz band. enum: `0`(disabled, response only), `20`, `40`
type Dot11Bandwidth24Enum int

const (
	Dot11Bandwidth24Enum_ENUM0  Dot11Bandwidth24Enum = 0
	Dot11Bandwidth24Enum_ENUM20 Dot11Bandwidth24Enum = 20
	Dot11Bandwidth24Enum_ENUM40 Dot11Bandwidth24Enum = 40
)

// Dot11Bandwidth5Enum is a int enum.
// channel width for the 5GHz band. enum: `0`(disabled, response only), `20`, `40`, `80`
type Dot11Bandwidth5Enum int

const (
	Dot11Bandwidth5Enum_ENUM0  Dot11Bandwidth5Enum = 0
	Dot11Bandwidth5Enum_ENUM20 Dot11Bandwidth5Enum = 20
	Dot11Bandwidth5Enum_ENUM40 Dot11Bandwidth5Enum = 40
	Dot11Bandwidth5Enum_ENUM80 Dot11Bandwidth5Enum = 80
)

// Dot11Bandwidth6Enum is a int enum.
// channel width for the 6GHz band. enum: `0`(disabled, response only), `20`, `40`, `80`, `160`
type Dot11Bandwidth6Enum int

const (
	Dot11Bandwidth6Enum_ENUM0   Dot11Bandwidth6Enum = 0
	Dot11Bandwidth6Enum_ENUM20  Dot11Bandwidth6Enum = 20
	Dot11Bandwidth6Enum_ENUM40  Dot11Bandwidth6Enum = 40
	Dot11Bandwidth6Enum_ENUM80  Dot11Bandwidth6Enum = 80
	Dot11Bandwidth6Enum_ENUM160 Dot11Bandwidth6Enum = 160
)

// Dot11ProtoEnum is a string enum.
// enum: `a`, `ac`, `ax`, `b`, `be`, `g`, `n`
type Dot11ProtoEnum string

const (
	Dot11ProtoEnum_A  Dot11ProtoEnum = "a"
	Dot11ProtoEnum_AC Dot11ProtoEnum = "ac"
	Dot11ProtoEnum_AX Dot11ProtoEnum = "ax"
	Dot11ProtoEnum_B  Dot11ProtoEnum = "b"
	Dot11ProtoEnum_BE Dot11ProtoEnum = "be"
	Dot11ProtoEnum_G  Dot11ProtoEnum = "g"
	Dot11ProtoEnum_N  Dot11ProtoEnum = "n"
)

// DynamicPskSourceEnum is a string enum.
// Origin used to retrieve per-user PSKs. enum: `cloud_psks`, `radius`
type DynamicPskSourceEnum string

const (
	DynamicPskSourceEnum_CLOUDPSKS DynamicPskSourceEnum = "cloud_psks"
	DynamicPskSourceEnum_RADIUS    DynamicPskSourceEnum = "radius"
)

// EdrProviderEnum is a string enum.
// EDR provider associated with the NAC client. enum: `crowdstrike`, `sentinelone`
type EdrProviderEnum string

const (
	EdrProviderEnum_CROWDSTRIKE EdrProviderEnum = "crowdstrike"
	EdrProviderEnum_SENTINELONE EdrProviderEnum = "sentinelone"
)

// EdrStatusEnum is a string enum.
// EDR Status of the NAC client. enum: `sentinelone_healthy`, `sentinelone_infected`, `crowdstrike_low`, `crowdstrike_medium`, `crowdstrike_high`, `crowdstrike_critical`, `crowdstrike_informational`
type EdrStatusEnum string

const (
	EdrStatusEnum_SENTINELONEHEALTHY       EdrStatusEnum = "sentinelone_healthy"
	EdrStatusEnum_SENTINELONEINFECTED      EdrStatusEnum = "sentinelone_infected"
	EdrStatusEnum_CROWDSTRIKELOW           EdrStatusEnum = "crowdstrike_low"
	EdrStatusEnum_CROWDSTRIKEMEDIUM        EdrStatusEnum = "crowdstrike_medium"
	EdrStatusEnum_CROWDSTRIKEHIGH          EdrStatusEnum = "crowdstrike_high"
	EdrStatusEnum_CROWDSTRIKECRITICAL      EdrStatusEnum = "crowdstrike_critical"
	EdrStatusEnum_CROWDSTRIKEINFORMATIONAL EdrStatusEnum = "crowdstrike_informational"
)

// EventFastroamTypeEnum is a string enum.
// enum: `fail`, `none`, `pingpong`, `poor`, `slow`, `success`
type EventFastroamTypeEnum string

const (
	EventFastroamTypeEnum_FAIL     EventFastroamTypeEnum = "fail"
	EventFastroamTypeEnum_NONE     EventFastroamTypeEnum = "none"
	EventFastroamTypeEnum_PINGPONG EventFastroamTypeEnum = "pingpong"
	EventFastroamTypeEnum_POOR     EventFastroamTypeEnum = "poor"
	EventFastroamTypeEnum_SLOW     EventFastroamTypeEnum = "slow"
	EventFastroamTypeEnum_SUCCESS  EventFastroamTypeEnum = "success"
)

// EventSeverityEnum is a string enum.
// Severity level for an event. enum: `normal`, `critical`, `high`, `warning`
type EventSeverityEnum string

const (
	EventSeverityEnum_NORMAL   EventSeverityEnum = "normal"
	EventSeverityEnum_CRITICAL EventSeverityEnum = "critical"
	EventSeverityEnum_HIGH     EventSeverityEnum = "high"
	EventSeverityEnum_WARNING  EventSeverityEnum = "warning"
)

// EvpnConfigRoleEnum is a string enum.
// enum: `access`, `border`, `collapsed-core`, `core`, `distribution`, `esilag-access`, `none`
type EvpnConfigRoleEnum string

const (
	EvpnConfigRoleEnum_ACCESS        EvpnConfigRoleEnum = "access"
	EvpnConfigRoleEnum_BORDER        EvpnConfigRoleEnum = "border"
	EvpnConfigRoleEnum_COLLAPSEDCORE EvpnConfigRoleEnum = "collapsed-core"
	EvpnConfigRoleEnum_CORE          EvpnConfigRoleEnum = "core"
	EvpnConfigRoleEnum_DISTRIBUTION  EvpnConfigRoleEnum = "distribution"
	EvpnConfigRoleEnum_ESILAGACCESS  EvpnConfigRoleEnum = "esilag-access"
	EvpnConfigRoleEnum_NONE          EvpnConfigRoleEnum = "none"
)

// EvpnOptionsRoutedAtEnum is a string enum.
// optional, where virtual-gateway should reside. enum: `core`, `distribution`, `edge`
type EvpnOptionsRoutedAtEnum string

const (
	EvpnOptionsRoutedAtEnum_CORE         EvpnOptionsRoutedAtEnum = "core"
	EvpnOptionsRoutedAtEnum_DISTRIBUTION EvpnOptionsRoutedAtEnum = "distribution"
	EvpnOptionsRoutedAtEnum_EDGE         EvpnOptionsRoutedAtEnum = "edge"
)

// EvpnTopologySwitchRoleEnum is a string enum.
// use `role`==`none` to remove a switch from the topology. enum: `access`, `border`, `collapsed-core`, `core`, `distribution`, `esilag-access`, `none`
type EvpnTopologySwitchRoleEnum string

const (
	EvpnTopologySwitchRoleEnum_ACCESS        EvpnTopologySwitchRoleEnum = "access"
	EvpnTopologySwitchRoleEnum_BORDER        EvpnTopologySwitchRoleEnum = "border"
	EvpnTopologySwitchRoleEnum_COLLAPSEDCORE EvpnTopologySwitchRoleEnum = "collapsed-core"
	EvpnTopologySwitchRoleEnum_CORE          EvpnTopologySwitchRoleEnum = "core"
	EvpnTopologySwitchRoleEnum_DISTRIBUTION  EvpnTopologySwitchRoleEnum = "distribution"
	EvpnTopologySwitchRoleEnum_ESILAGACCESS  EvpnTopologySwitchRoleEnum = "esilag-access"
	EvpnTopologySwitchRoleEnum_NONE          EvpnTopologySwitchRoleEnum = "none"
)

// FastRoamResultEnum is a string enum.
// enum: `fail`, `none`, `success`
type FastRoamResultEnum string

const (
	FastRoamResultEnum_FAIL    FastRoamResultEnum = "fail"
	FastRoamResultEnum_NONE    FastRoamResultEnum = "none"
	FastRoamResultEnum_SUCCESS FastRoamResultEnum = "success"
)

// FingerprintsCountDistinctEnum is a string enum.
// enum: `family`, `model`, `os`, `os_type`
type FingerprintsCountDistinctEnum string

const (
	FingerprintsCountDistinctEnum_FAMILY FingerprintsCountDistinctEnum = "family"
	FingerprintsCountDistinctEnum_MODEL  FingerprintsCountDistinctEnum = "model"
	FingerprintsCountDistinctEnum_OS     FingerprintsCountDistinctEnum = "os"
	FingerprintsCountDistinctEnum_OSTYPE FingerprintsCountDistinctEnum = "os_type"
)

// FlowCaptureDirectionEnum is a string enum.
// Direction of the captured flow. enum: `egress`, `ingress`
type FlowCaptureDirectionEnum string

const (
	FlowCaptureDirectionEnum_EGRESS  FlowCaptureDirectionEnum = "egress"
	FlowCaptureDirectionEnum_INGRESS FlowCaptureDirectionEnum = "ingress"
)

// FlowCaptureProtocolEnum is a string enum.
// Flow capture protocol filter. enum: `tcp`, `udp`, `icmp`, `icmp6`
type FlowCaptureProtocolEnum string

const (
	FlowCaptureProtocolEnum_TCP   FlowCaptureProtocolEnum = "tcp"
	FlowCaptureProtocolEnum_UDP   FlowCaptureProtocolEnum = "udp"
	FlowCaptureProtocolEnum_ICMP  FlowCaptureProtocolEnum = "icmp"
	FlowCaptureProtocolEnum_ICMP6 FlowCaptureProtocolEnum = "icmp6"
)

// FlowRecordDirectionEnum is a string enum.
// Flow direction. enum: `egress`, `ingress`
type FlowRecordDirectionEnum string

const (
	FlowRecordDirectionEnum_EGRESS  FlowRecordDirectionEnum = "egress"
	FlowRecordDirectionEnum_INGRESS FlowRecordDirectionEnum = "ingress"
)

// FlowRecordStateEnum is a string enum.
// Flow state. enum: `active`, `aged-out`
type FlowRecordStateEnum string

const (
	FlowRecordStateEnum_ACTIVE  FlowRecordStateEnum = "active"
	FlowRecordStateEnum_AGEDOUT FlowRecordStateEnum = "aged-out"
)

// ForSiteEnum is a string enum.
// enum: `any`, `true`, `false`
type ForSiteEnum string

const (
	ForSiteEnum_ANY   ForSiteEnum = "any"
	ForSiteEnum_TRUE  ForSiteEnum = "true"
	ForSiteEnum_FALSE ForSiteEnum = "false"
)

// FwupdateStatStatusEnum is a string enum.
// enum: `inprogress`, `failed`, `upgraded`, `success`, `scheduled`, `error`
type FwupdateStatStatusEnum string

const (
	FwupdateStatStatusEnum_INPROGRESS FwupdateStatStatusEnum = "inprogress"
	FwupdateStatStatusEnum_FAILED     FwupdateStatStatusEnum = "failed"
	FwupdateStatStatusEnum_UPGRADED   FwupdateStatStatusEnum = "upgraded"
	FwupdateStatStatusEnum_SUCCESS    FwupdateStatStatusEnum = "success"
	FwupdateStatStatusEnum_SCHEDULED  FwupdateStatStatusEnum = "scheduled"
	FwupdateStatStatusEnum_ENUMERROR  FwupdateStatStatusEnum = "error"
)

// GatewayPathStrategyEnum is a string enum.
// enum: `ecmp`, `ordered`, `weighted`
type GatewayPathStrategyEnum string

const (
	GatewayPathStrategyEnum_ECMP     GatewayPathStrategyEnum = "ecmp"
	GatewayPathStrategyEnum_ORDERED  GatewayPathStrategyEnum = "ordered"
	GatewayPathStrategyEnum_WEIGHTED GatewayPathStrategyEnum = "weighted"
)

// GatewayPathTypeEnum is a string enum.
// enum: `local`, `tunnel`, `vpn`, `wan`
type GatewayPathTypeEnum string

const (
	GatewayPathTypeEnum_LOCAL  GatewayPathTypeEnum = "local"
	GatewayPathTypeEnum_TUNNEL GatewayPathTypeEnum = "tunnel"
	GatewayPathTypeEnum_VPN    GatewayPathTypeEnum = "vpn"
	GatewayPathTypeEnum_WAN    GatewayPathTypeEnum = "wan"
)

// GatewayPortConfigWanSpeedtestModeEnum is a string enum.
// Controls whether Marvis/scheduler can run speedtest on this port. enum: `auto`, `enabled`, `disabled`
type GatewayPortConfigWanSpeedtestModeEnum string

const (
	GatewayPortConfigWanSpeedtestModeEnum_AUTO     GatewayPortConfigWanSpeedtestModeEnum = "auto"
	GatewayPortConfigWanSpeedtestModeEnum_ENABLED  GatewayPortConfigWanSpeedtestModeEnum = "enabled"
	GatewayPortConfigWanSpeedtestModeEnum_DISABLED GatewayPortConfigWanSpeedtestModeEnum = "disabled"
)

// GatewayPortDslTypeEnum is a string enum.
// if `wan_type`==`dsl`. enum: `adsl`, `vdsl`
type GatewayPortDslTypeEnum string

const (
	GatewayPortDslTypeEnum_ADSL GatewayPortDslTypeEnum = "adsl"
	GatewayPortDslTypeEnum_VDSL GatewayPortDslTypeEnum = "vdsl"
)

// GatewayPortDuplexEnum is a string enum.
// enum: `auto`, `full`, `half`
type GatewayPortDuplexEnum string

const (
	GatewayPortDuplexEnum_AUTO GatewayPortDuplexEnum = "auto"
	GatewayPortDuplexEnum_FULL GatewayPortDuplexEnum = "full"
	GatewayPortDuplexEnum_HALF GatewayPortDuplexEnum = "half"
)

// GatewayPortLteAuthEnum is a string enum.
// if `wan_type`==`lte`. enum: `chap`, `none`, `pap`
type GatewayPortLteAuthEnum string

const (
	GatewayPortLteAuthEnum_CHAP GatewayPortLteAuthEnum = "chap"
	GatewayPortLteAuthEnum_NONE GatewayPortLteAuthEnum = "none"
	GatewayPortLteAuthEnum_PAP  GatewayPortLteAuthEnum = "pap"
)

// GatewayPortUsageEnum is a string enum.
// port usage name. enum: `ha_control`, `ha_data`, `ha_link`, `lan`, `wan`
type GatewayPortUsageEnum string

const (
	GatewayPortUsageEnum_HACONTROL GatewayPortUsageEnum = "ha_control"
	GatewayPortUsageEnum_HADATA    GatewayPortUsageEnum = "ha_data"
	GatewayPortUsageEnum_HALINK    GatewayPortUsageEnum = "ha_link"
	GatewayPortUsageEnum_LAN       GatewayPortUsageEnum = "lan"
	GatewayPortUsageEnum_WAN       GatewayPortUsageEnum = "wan"
)

// GatewayPortVpnPathBfdProfileEnum is a string enum.
// Only if the VPN `type`==`hub_spoke`. enum: `broadband`, `lte`
type GatewayPortVpnPathBfdProfileEnum string

const (
	GatewayPortVpnPathBfdProfileEnum_BROADBAND GatewayPortVpnPathBfdProfileEnum = "broadband"
	GatewayPortVpnPathBfdProfileEnum_LTE       GatewayPortVpnPathBfdProfileEnum = "lte"
)

// GatewayPortVpnPathRoleEnum is a string enum.
// If the VPN `type`==`hub_spoke`, enum: `hub`, `spoke`. If the VPN `type`==`mesh`, enum: `mesh`
type GatewayPortVpnPathRoleEnum string

const (
	GatewayPortVpnPathRoleEnum_HUB   GatewayPortVpnPathRoleEnum = "hub"
	GatewayPortVpnPathRoleEnum_MESH  GatewayPortVpnPathRoleEnum = "mesh"
	GatewayPortVpnPathRoleEnum_SPOKE GatewayPortVpnPathRoleEnum = "spoke"
)

// GatewayPortWanArpPolicerEnum is a string enum.
// Only when `wan_type`==`broadband`. enum: `default`, `max`, `recommended`
type GatewayPortWanArpPolicerEnum string

const (
	GatewayPortWanArpPolicerEnum_ENUMDEFAULT GatewayPortWanArpPolicerEnum = "default"
	GatewayPortWanArpPolicerEnum_MAX         GatewayPortWanArpPolicerEnum = "max"
	GatewayPortWanArpPolicerEnum_RECOMMENDED GatewayPortWanArpPolicerEnum = "recommended"
)

// GatewayPortWanTypeEnum is a string enum.
// Only if `usage`==`wan`. enum: `broadband`, `dsl`, `lte`
type GatewayPortWanTypeEnum string

const (
	GatewayPortWanTypeEnum_BROADBAND GatewayPortWanTypeEnum = "broadband"
	GatewayPortWanTypeEnum_DSL       GatewayPortWanTypeEnum = "dsl"
	GatewayPortWanTypeEnum_LTE       GatewayPortWanTypeEnum = "lte"
)

// GatewayTemplateTypeEnum is a string enum.
// Gateway template deployment type. enum: `spoke`, `standalone`
type GatewayTemplateTypeEnum string

const (
	GatewayTemplateTypeEnum_SPOKE      GatewayTemplateTypeEnum = "spoke"
	GatewayTemplateTypeEnum_STANDALONE GatewayTemplateTypeEnum = "standalone"
)

// GatewayWanPpoeAuthEnum is a string enum.
// if `type`==`pppoe`. enum: `chap`, `none`, `pap`
type GatewayWanPpoeAuthEnum string

const (
	GatewayWanPpoeAuthEnum_CHAP GatewayWanPpoeAuthEnum = "chap"
	GatewayWanPpoeAuthEnum_NONE GatewayWanPpoeAuthEnum = "none"
	GatewayWanPpoeAuthEnum_PAP  GatewayWanPpoeAuthEnum = "pap"
)

// GatewayWanProbeOverrideProbeProfileEnum is a string enum.
// WAN probe profile used for health checks on this port. enum: `broadband`, `lte`
type GatewayWanProbeOverrideProbeProfileEnum string

const (
	GatewayWanProbeOverrideProbeProfileEnum_BROADBAND GatewayWanProbeOverrideProbeProfileEnum = "broadband"
	GatewayWanProbeOverrideProbeProfileEnum_LTE       GatewayWanProbeOverrideProbeProfileEnum = "lte"
)

// GatewayWanTypeEnum is a string enum.
// enum: `dhcp`, `pppoe`, `static`
type GatewayWanTypeEnum string

const (
	GatewayWanTypeEnum_DHCP   GatewayWanTypeEnum = "dhcp"
	GatewayWanTypeEnum_PPPOE  GatewayWanTypeEnum = "pppoe"
	GatewayWanTypeEnum_STATIC GatewayWanTypeEnum = "static"
)

// GatewayWanType6Enum is a string enum.
// enum: `autoconf`, `dhcp`, `static`
type GatewayWanType6Enum string

const (
	GatewayWanType6Enum_AUTOCONF GatewayWanType6Enum = "autoconf"
	GatewayWanType6Enum_DHCP     GatewayWanType6Enum = "dhcp"
	GatewayWanType6Enum_STATIC   GatewayWanType6Enum = "static"
)

// GetOrgMxedgeUpgradeInfoChannelEnum is a string enum.
// enum: `alpha`, `beta`, `stable`
type GetOrgMxedgeUpgradeInfoChannelEnum string

const (
	GetOrgMxedgeUpgradeInfoChannelEnum_ALPHA  GetOrgMxedgeUpgradeInfoChannelEnum = "alpha"
	GetOrgMxedgeUpgradeInfoChannelEnum_BETA   GetOrgMxedgeUpgradeInfoChannelEnum = "beta"
	GetOrgMxedgeUpgradeInfoChannelEnum_STABLE GetOrgMxedgeUpgradeInfoChannelEnum = "stable"
)

// GwRoutingPolicyTermMatchingProtocolEnum is a string enum.
// enum: `aggregate`, `bgp`, `direct`, `ospf`, `static` (SRX Only)
type GwRoutingPolicyTermMatchingProtocolEnum string

const (
	GwRoutingPolicyTermMatchingProtocolEnum_AGGREGATE GwRoutingPolicyTermMatchingProtocolEnum = "aggregate"
	GwRoutingPolicyTermMatchingProtocolEnum_BGP       GwRoutingPolicyTermMatchingProtocolEnum = "bgp"
	GwRoutingPolicyTermMatchingProtocolEnum_DIRECT    GwRoutingPolicyTermMatchingProtocolEnum = "direct"
	GwRoutingPolicyTermMatchingProtocolEnum_OSPF      GwRoutingPolicyTermMatchingProtocolEnum = "ospf"
	GwRoutingPolicyTermMatchingProtocolEnum_STATIC    GwRoutingPolicyTermMatchingProtocolEnum = "static"
)

// HaClusterNodeEnum is a string enum.
// HA cluster node selector. enum: `node0`, `node1`
type HaClusterNodeEnum string

const (
	HaClusterNodeEnum_NODE0 HaClusterNodeEnum = "node0"
	HaClusterNodeEnum_NODE1 HaClusterNodeEnum = "node1"
)

// IdpMachineCertLookupFieldEnum is a string enum.
// allow customer to choose the EAP-TLS client certificate's field to use for IDP Machine Groups lookup. enum: `automatic`, `cn`, `dns`
type IdpMachineCertLookupFieldEnum string

const (
	IdpMachineCertLookupFieldEnum_AUTOMATIC IdpMachineCertLookupFieldEnum = "automatic"
	IdpMachineCertLookupFieldEnum_CN        IdpMachineCertLookupFieldEnum = "cn"
	IdpMachineCertLookupFieldEnum_DNS       IdpMachineCertLookupFieldEnum = "dns"
)

// IdpProfileActionEnum is a string enum.
// IDP profile action. enum: `alert`, `close`, `drop`. `alert` is the default, `drop` silently drops packets, and `close` asks the client/server to close the connection
type IdpProfileActionEnum string

const (
	IdpProfileActionEnum_ALERT IdpProfileActionEnum = "alert"
	IdpProfileActionEnum_CLOSE IdpProfileActionEnum = "close"
	IdpProfileActionEnum_DROP  IdpProfileActionEnum = "drop"
)

// IdpProfileBaseProfileEnum is a string enum.
// enum: `critical`, `standard`, `strict`
type IdpProfileBaseProfileEnum string

const (
	IdpProfileBaseProfileEnum_CRITICAL IdpProfileBaseProfileEnum = "critical"
	IdpProfileBaseProfileEnum_STANDARD IdpProfileBaseProfileEnum = "standard"
	IdpProfileBaseProfileEnum_STRICT   IdpProfileBaseProfileEnum = "strict"
)

// IdpProfileMatchingSeverityValueEnum is a string enum.
// enum: `critical`, `info`, `major`, `minor`
type IdpProfileMatchingSeverityValueEnum string

const (
	IdpProfileMatchingSeverityValueEnum_CRITICAL IdpProfileMatchingSeverityValueEnum = "critical"
	IdpProfileMatchingSeverityValueEnum_INFO     IdpProfileMatchingSeverityValueEnum = "info"
	IdpProfileMatchingSeverityValueEnum_MAJOR    IdpProfileMatchingSeverityValueEnum = "major"
	IdpProfileMatchingSeverityValueEnum_MINOR    IdpProfileMatchingSeverityValueEnum = "minor"
)

// IdpUserCertLookupFieldEnum is a string enum.
// allow customer to choose the EAP-TLS client certificate's field to use for IDP User Groups lookup. enum: `automatic`, `cn`, `email`, `upn`
type IdpUserCertLookupFieldEnum string

const (
	IdpUserCertLookupFieldEnum_AUTOMATIC IdpUserCertLookupFieldEnum = "automatic"
	IdpUserCertLookupFieldEnum_CN        IdpUserCertLookupFieldEnum = "cn"
	IdpUserCertLookupFieldEnum_EMAIL     IdpUserCertLookupFieldEnum = "email"
	IdpUserCertLookupFieldEnum_UPN       IdpUserCertLookupFieldEnum = "upn"
)

// ImportSiteAssetsUpsertEnum is a string enum.
// Whether site asset import should update matching existing assets. enum: `False`, `True`
type ImportSiteAssetsUpsertEnum string

const (
	ImportSiteAssetsUpsertEnum_FALSE ImportSiteAssetsUpsertEnum = "False"
	ImportSiteAssetsUpsertEnum_TRUE  ImportSiteAssetsUpsertEnum = "True"
)

// InventoryCountDistinctEnum is a string enum.
// enum: `model`, `status`, `site_id`, `sku`, `version`
type InventoryCountDistinctEnum string

const (
	InventoryCountDistinctEnum_MODEL   InventoryCountDistinctEnum = "model"
	InventoryCountDistinctEnum_STATUS  InventoryCountDistinctEnum = "status"
	InventoryCountDistinctEnum_SITEID  InventoryCountDistinctEnum = "site_id"
	InventoryCountDistinctEnum_SKU     InventoryCountDistinctEnum = "sku"
	InventoryCountDistinctEnum_VERSION InventoryCountDistinctEnum = "version"
)

// InventoryUpdateOperationEnum is a string enum.
// enum:
// * `upgrade_to_mist`: Upgrade to mist-managed
// * `downgrade_to_jsi`: Downgrade to basic monitoring. When downgrading a VC member to jsi, we will move the cloud connection of the VC to jsi-terminator and keep all VC device/inventories intact for pain-free upgrading back to mist.
// * `assign`: Assign inventory to a site
// * `unassign`: Unassign inventory from a site
// * `delete`: Delete multiple inventory from org. If the device is already assigned to a site, it will be unassigned
type InventoryUpdateOperationEnum string

const (
	InventoryUpdateOperationEnum_ASSIGN         InventoryUpdateOperationEnum = "assign"
	InventoryUpdateOperationEnum_DELETE         InventoryUpdateOperationEnum = "delete"
	InventoryUpdateOperationEnum_DOWNGRADETOJSI InventoryUpdateOperationEnum = "downgrade_to_jsi"
	InventoryUpdateOperationEnum_UNASSIGN       InventoryUpdateOperationEnum = "unassign"
	InventoryUpdateOperationEnum_UPGRADETOMIST  InventoryUpdateOperationEnum = "upgrade_to_mist"
)

// IpTypeEnum is a string enum.
// IP address assignment mode, either DHCP or static. enum: `dhcp`, `static`
type IpTypeEnum string

const (
	IpTypeEnum_DHCP   IpTypeEnum = "dhcp"
	IpTypeEnum_STATIC IpTypeEnum = "static"
)

// IpType6Enum is a string enum.
// enum: `autoconf`, `dhcp`, `disabled`, `static`
type IpType6Enum string

const (
	IpType6Enum_AUTOCONF IpType6Enum = "autoconf"
	IpType6Enum_DHCP     IpType6Enum = "dhcp"
	IpType6Enum_DISABLED IpType6Enum = "disabled"
	IpType6Enum_STATIC   IpType6Enum = "static"
)

// JsiInventoryCountDistinctEnum is a string enum.
// Distinct field used when counting Juniper Support Insight inventory records. enum: `account_id`, `claimed`, `has_support`, `end_of_sale_time`, `eos_time`, `version_time`, `model`, `sku`, `status`, `type`, `version`, `warranty_type`
type JsiInventoryCountDistinctEnum string

const (
	JsiInventoryCountDistinctEnum_ACCOUNTID     JsiInventoryCountDistinctEnum = "account_id"
	JsiInventoryCountDistinctEnum_CLAIMED       JsiInventoryCountDistinctEnum = "claimed"
	JsiInventoryCountDistinctEnum_HASSUPPORT    JsiInventoryCountDistinctEnum = "has_support"
	JsiInventoryCountDistinctEnum_ENDOFSALETIME JsiInventoryCountDistinctEnum = "end_of_sale_time"
	JsiInventoryCountDistinctEnum_EOSTIME       JsiInventoryCountDistinctEnum = "eos_time"
	JsiInventoryCountDistinctEnum_VERSIONTIME   JsiInventoryCountDistinctEnum = "version_time"
	JsiInventoryCountDistinctEnum_MODEL         JsiInventoryCountDistinctEnum = "model"
	JsiInventoryCountDistinctEnum_SKU           JsiInventoryCountDistinctEnum = "sku"
	JsiInventoryCountDistinctEnum_STATUS        JsiInventoryCountDistinctEnum = "status"
	JsiInventoryCountDistinctEnum_ENUMTYPE      JsiInventoryCountDistinctEnum = "type"
	JsiInventoryCountDistinctEnum_VERSION       JsiInventoryCountDistinctEnum = "version"
	JsiInventoryCountDistinctEnum_WARRANTYTYPE  JsiInventoryCountDistinctEnum = "warranty_type"
)

// JsiPbnBugTypeEnum is a string enum.
// Type of the bug. enum: `Day-1`, `Regression`
type JsiPbnBugTypeEnum string

const (
	JsiPbnBugTypeEnum_DAY1       JsiPbnBugTypeEnum = "Day-1"
	JsiPbnBugTypeEnum_REGRESSION JsiPbnBugTypeEnum = "Regression"
)

// JsiSirtSeverityEnum is a string enum.
// Security severity assigned to the SIRT advisory. enum: `Critical`, `High`, `Low`, `Medium`
type JsiSirtSeverityEnum string

const (
	JsiSirtSeverityEnum_CRITICAL JsiSirtSeverityEnum = "Critical"
	JsiSirtSeverityEnum_HIGH     JsiSirtSeverityEnum = "High"
	JsiSirtSeverityEnum_LOW      JsiSirtSeverityEnum = "Low"
	JsiSirtSeverityEnum_MEDIUM   JsiSirtSeverityEnum = "Medium"
)

// JunosPortConfigDuplexEnum is a string enum.
// enum: `auto`, `full`, `half`
type JunosPortConfigDuplexEnum string

const (
	JunosPortConfigDuplexEnum_AUTO JunosPortConfigDuplexEnum = "auto"
	JunosPortConfigDuplexEnum_FULL JunosPortConfigDuplexEnum = "full"
	JunosPortConfigDuplexEnum_HALF JunosPortConfigDuplexEnum = "half"
)

// JunosPortConfigSpeedEnum is a string enum.
// enum: `100m`, `10m`, `1g`, `2.5g`, `5g`, `10g`, `25g`, `40g`, `100g`,`auto`
type JunosPortConfigSpeedEnum string

const (
	JunosPortConfigSpeedEnum_ENUM10M  JunosPortConfigSpeedEnum = "10m"
	JunosPortConfigSpeedEnum_ENUM100M JunosPortConfigSpeedEnum = "100m"
	JunosPortConfigSpeedEnum_ENUM1G   JunosPortConfigSpeedEnum = "1g"
	JunosPortConfigSpeedEnum_ENUM25G  JunosPortConfigSpeedEnum = "2.5g"
	JunosPortConfigSpeedEnum_ENUM5G   JunosPortConfigSpeedEnum = "5g"
	JunosPortConfigSpeedEnum_ENUM10G  JunosPortConfigSpeedEnum = "10g"
	JunosPortConfigSpeedEnum_ENUM25G1 JunosPortConfigSpeedEnum = "25g"
	JunosPortConfigSpeedEnum_ENUM40G  JunosPortConfigSpeedEnum = "40g"
	JunosPortConfigSpeedEnum_ENUM100G JunosPortConfigSpeedEnum = "100g"
	JunosPortConfigSpeedEnum_AUTO     JunosPortConfigSpeedEnum = "auto"
)

// L2tpStateEnum is a string enum.
// enum: `established`, `established_with_session`, `idle`, `wait-ctrl-conn`, `wait-ctrl-reply`
type L2tpStateEnum string

const (
	L2tpStateEnum_ESTABLISHED            L2tpStateEnum = "established"
	L2tpStateEnum_ESTABLISHEDWITHSESSION L2tpStateEnum = "established_with_session"
	L2tpStateEnum_IDLE                   L2tpStateEnum = "idle"
	L2tpStateEnum_WAITCTRLCONN           L2tpStateEnum = "wait-ctrl-conn"
	L2tpStateEnum_WAITCTRLREPLY          L2tpStateEnum = "wait-ctrl-reply"
)

// LastConfigDeviceTypeEnum is a string enum.
// enum: `ap`, `gateway`, `mxedge`, `switch`
type LastConfigDeviceTypeEnum string

const (
	LastConfigDeviceTypeEnum_AP         LastConfigDeviceTypeEnum = "ap"
	LastConfigDeviceTypeEnum_GATEWAY    LastConfigDeviceTypeEnum = "gateway"
	LastConfigDeviceTypeEnum_ENUMSWITCH LastConfigDeviceTypeEnum = "switch"
	LastConfigDeviceTypeEnum_MXEDGE     LastConfigDeviceTypeEnum = "mxedge"
)

// ListMspLogsSortEnum is a string enum.
// enum: `-timestamp`, `admin_id`, `site_id`, `timestamp`
type ListMspLogsSortEnum string

const (
	ListMspLogsSortEnum_ENUMTIMESTAMP ListMspLogsSortEnum = "-timestamp"
	ListMspLogsSortEnum_ADMINID       ListMspLogsSortEnum = "admin_id"
	ListMspLogsSortEnum_SITEID        ListMspLogsSortEnum = "site_id"
	ListMspLogsSortEnum_TIMESTAMP     ListMspLogsSortEnum = "timestamp"
)

// ListOrgLogsSortEnum is a string enum.
// enum: `-timestamp`, `admin_id`, `site_id`, `timestamp`
type ListOrgLogsSortEnum string

const (
	ListOrgLogsSortEnum_ENUMTIMESTAMP ListOrgLogsSortEnum = "-timestamp"
	ListOrgLogsSortEnum_ADMINID       ListOrgLogsSortEnum = "admin_id"
	ListOrgLogsSortEnum_SITEID        ListOrgLogsSortEnum = "site_id"
	ListOrgLogsSortEnum_TIMESTAMP     ListOrgLogsSortEnum = "timestamp"
)

// MapImportJsonVendorNameEnum is a string enum.
// Map import vendor for the uploaded JSON. enum: `ekahau`, `ibwave`
type MapImportJsonVendorNameEnum string

const (
	MapImportJsonVendorNameEnum_EKAHAU MapImportJsonVendorNameEnum = "ekahau"
	MapImportJsonVendorNameEnum_IBWAVE MapImportJsonVendorNameEnum = "ibwave"
)

// MapJibestreamVendorNameEnum is a string enum.
// The vendor ‘jibestream’. enum: `jibestream`
type MapJibestreamVendorNameEnum string

const (
	MapJibestreamVendorNameEnum_JIBESTREAM MapJibestreamVendorNameEnum = "jibestream"
)

// MapMazeMapVendorNameEnum is a string enum.
// The vendor ‘maze_map’. enum: `maze_map`
type MapMazeMapVendorNameEnum string

const (
	MapMazeMapVendorNameEnum_MAZEMAP MapMazeMapVendorNameEnum = "maze_map"
)

// MapMicelloVendorNameEnum is a string enum.
// The vendor ‘micello’. enum: `micello`
type MapMicelloVendorNameEnum string

const (
	MapMicelloVendorNameEnum_MICELLO MapMicelloVendorNameEnum = "micello"
)

// MapOrgImportFileJsonVendorNameEnum is a string enum.
// Map import vendor for the uploaded file. enum: `ekahau`, `ibwave`
type MapOrgImportFileJsonVendorNameEnum string

const (
	MapOrgImportFileJsonVendorNameEnum_EKAHAU MapOrgImportFileJsonVendorNameEnum = "ekahau"
	MapOrgImportFileJsonVendorNameEnum_IBWAVE MapOrgImportFileJsonVendorNameEnum = "ibwave"
)

// MapTypeEnum is a string enum.
// Map type, such as `image` or `google`. enum: `google`, `image`
type MapTypeEnum string

const (
	MapTypeEnum_GOOGLE MapTypeEnum = "google"
	MapTypeEnum_IMAGE  MapTypeEnum = "image"
)

// MapViewEnum is a string enum.
// if `type`==`google`. enum: `hybrid`, `roadmap`, `satellite`, `terrain`
type MapViewEnum string

const (
	MapViewEnum_HYBRID    MapViewEnum = "hybrid"
	MapViewEnum_ROADMAP   MapViewEnum = "roadmap"
	MapViewEnum_SATELLITE MapViewEnum = "satellite"
	MapViewEnum_TERRAIN   MapViewEnum = "terrain"
)

// MarvisConfigFeedbackTypeEnum is a string enum.
// Feedback type. enum: `invalid`
type MarvisConfigFeedbackTypeEnum string

const (
	MarvisConfigFeedbackTypeEnum_INVALID MarvisConfigFeedbackTypeEnum = "invalid"
)

// MfaSecretTypeEnum is a string enum.
// MFA secret representation format for enrollment. enum: `qrcode`
type MfaSecretTypeEnum string

const (
	MfaSecretTypeEnum_QRCODE MfaSecretTypeEnum = "qrcode"
)

// MspLicenseActionOperationEnum is a string enum.
// enum: `amend`, `annotate`, `delete`, `unamend`
type MspLicenseActionOperationEnum string

const (
	MspLicenseActionOperationEnum_AMEND    MspLicenseActionOperationEnum = "amend"
	MspLicenseActionOperationEnum_ANNOTATE MspLicenseActionOperationEnum = "annotate"
	MspLicenseActionOperationEnum_DELETE   MspLicenseActionOperationEnum = "delete"
	MspLicenseActionOperationEnum_UNAMEND  MspLicenseActionOperationEnum = "unamend"
)

// MspLogsCountDistinctEnum is a string enum.
// enum: `admin_id`, `admin_name`, `message`, `org_id`
type MspLogsCountDistinctEnum string

const (
	MspLogsCountDistinctEnum_ADMINID   MspLogsCountDistinctEnum = "admin_id"
	MspLogsCountDistinctEnum_ADMINNAME MspLogsCountDistinctEnum = "admin_name"
	MspLogsCountDistinctEnum_MESSAGE   MspLogsCountDistinctEnum = "message"
	MspLogsCountDistinctEnum_ORGID     MspLogsCountDistinctEnum = "org_id"
)

// MspMarvisSuggestionsCountDistinctEnum is a string enum.
// Distinct field used when counting MSP Marvis suggestions. enum: `org_id`, `status`
type MspMarvisSuggestionsCountDistinctEnum string

const (
	MspMarvisSuggestionsCountDistinctEnum_ORGID  MspMarvisSuggestionsCountDistinctEnum = "org_id"
	MspMarvisSuggestionsCountDistinctEnum_STATUS MspMarvisSuggestionsCountDistinctEnum = "status"
)

// MspOrgChangeOperationEnum is a string enum.
// Assignment operation to apply to the listed org IDs. enum: `assign`, `unassign`
type MspOrgChangeOperationEnum string

const (
	MspOrgChangeOperationEnum_ASSIGN   MspOrgChangeOperationEnum = "assign"
	MspOrgChangeOperationEnum_UNASSIGN MspOrgChangeOperationEnum = "unassign"
)

// MspSearchTypeEnum is a string enum.
// Search result type returned by MSP organization search. enum: `orgs`
type MspSearchTypeEnum string

const (
	MspSearchTypeEnum_ORGS MspSearchTypeEnum = "orgs"
)

// MspTicketsCountDistinctEnum is a string enum.
// enum: `org_id`, `status`, `type`
type MspTicketsCountDistinctEnum string

const (
	MspTicketsCountDistinctEnum_ORGID    MspTicketsCountDistinctEnum = "org_id"
	MspTicketsCountDistinctEnum_STATUS   MspTicketsCountDistinctEnum = "status"
	MspTicketsCountDistinctEnum_ENUMTYPE MspTicketsCountDistinctEnum = "type"
)

// MspTierEnum is a string enum.
// Service tier for the MSP account. enum: `advanced`, `base`
type MspTierEnum string

const (
	MspTierEnum_ADVANCED MspTierEnum = "advanced"
	MspTierEnum_BASE     MspTierEnum = "base"
)

// MxclusterNacClientVendorEnum is a string enum.
// convention to be followed is : "<vendor>-<variant>", <variant> could be an os/platform/model/company. For ex: for cisco vendor, there could variants wrt os (such as ios, nxos etc), platforms (asa etc), or acquired companies (such as meraki, aironet) etc. enum: `aruba`, `cisco-aironet`, `cisco-dnac`, `cisco-ios`, `cisco-meraki`, `brocade`, `generic`, `juniper`, `paloalto`
type MxclusterNacClientVendorEnum string

const (
	MxclusterNacClientVendorEnum_ARUBA        MxclusterNacClientVendorEnum = "aruba"
	MxclusterNacClientVendorEnum_CISCOAIRONET MxclusterNacClientVendorEnum = "cisco-aironet"
	MxclusterNacClientVendorEnum_CISCODNAC    MxclusterNacClientVendorEnum = "cisco-dnac"
	MxclusterNacClientVendorEnum_CISCOIOS     MxclusterNacClientVendorEnum = "cisco-ios"
	MxclusterNacClientVendorEnum_CISCOMERAKI  MxclusterNacClientVendorEnum = "cisco-meraki"
	MxclusterNacClientVendorEnum_BROCADE      MxclusterNacClientVendorEnum = "brocade"
	MxclusterNacClientVendorEnum_GENERIC      MxclusterNacClientVendorEnum = "generic"
	MxclusterNacClientVendorEnum_JUNIPER      MxclusterNacClientVendorEnum = "juniper"
	MxclusterNacClientVendorEnum_PALOALTO     MxclusterNacClientVendorEnum = "paloalto"
)

// MxclusterRadAuthServerKeywrapFormatEnum is a string enum.
// if used for Mist APs. enum: `ascii`, `hex`
type MxclusterRadAuthServerKeywrapFormatEnum string

const (
	MxclusterRadAuthServerKeywrapFormatEnum_ASCII MxclusterRadAuthServerKeywrapFormatEnum = "ascii"
	MxclusterRadAuthServerKeywrapFormatEnum_HEX   MxclusterRadAuthServerKeywrapFormatEnum = "hex"
)

// MxclusterRadsecNasIpSourceEnum is a string enum.
// SSpecify NAS-IP-ADDRESS, NAS-IPv6-ADDRESS to use with auth_servers. enum: `any`, `oob`, `oob6`, `tunnel`, `tunnel6`
type MxclusterRadsecNasIpSourceEnum string

const (
	MxclusterRadsecNasIpSourceEnum_ANY     MxclusterRadsecNasIpSourceEnum = "any"
	MxclusterRadsecNasIpSourceEnum_OOB     MxclusterRadsecNasIpSourceEnum = "oob"
	MxclusterRadsecNasIpSourceEnum_OOB6    MxclusterRadsecNasIpSourceEnum = "oob6"
	MxclusterRadsecNasIpSourceEnum_TUNNEL  MxclusterRadsecNasIpSourceEnum = "tunnel"
	MxclusterRadsecNasIpSourceEnum_TUNNEL6 MxclusterRadsecNasIpSourceEnum = "tunnel6"
)

// MxclusterRadsecServerSelectionEnum is a string enum.
// When ordered, Mist Edge will prefer and go back to the first RADIUS server if possible. enum: `ordered`, `unordered`
type MxclusterRadsecServerSelectionEnum string

const (
	MxclusterRadsecServerSelectionEnum_ORDERED   MxclusterRadsecServerSelectionEnum = "ordered"
	MxclusterRadsecServerSelectionEnum_UNORDERED MxclusterRadsecServerSelectionEnum = "unordered"
)

// MxclusterRadsecSrcIpSourceEnum is a string enum.
// Specify IP address to connect to auth_servers and acct_servers. enum: `any`, `oob`, `oob6`, `tunnel`, `tunnel6`
type MxclusterRadsecSrcIpSourceEnum string

const (
	MxclusterRadsecSrcIpSourceEnum_ANY     MxclusterRadsecSrcIpSourceEnum = "any"
	MxclusterRadsecSrcIpSourceEnum_OOB     MxclusterRadsecSrcIpSourceEnum = "oob"
	MxclusterRadsecSrcIpSourceEnum_OOB6    MxclusterRadsecSrcIpSourceEnum = "oob6"
	MxclusterRadsecSrcIpSourceEnum_TUNNEL  MxclusterRadsecSrcIpSourceEnum = "tunnel"
	MxclusterRadsecSrcIpSourceEnum_TUNNEL6 MxclusterRadsecSrcIpSourceEnum = "tunnel6"
)

// MxclusterTuntermHostsSelectionEnum is a string enum.
// Ordering of tunterm_hosts for Mist Edge within the same mxcluster. enum:
// * `shuffle`: the ordering of tunterm_hosts is randomized by the device''s MAC
// * `shuffle-by-site`: shuffle by site_id+tunnel_id (so when client connects to a specific Tunnel, it will go to the same (order of) mxedge, and we load-balancing between tunnels)
// * `ordered`: order decided by tunterm_hosts_order
type MxclusterTuntermHostsSelectionEnum string

const (
	MxclusterTuntermHostsSelectionEnum_ORDERED       MxclusterTuntermHostsSelectionEnum = "ordered"
	MxclusterTuntermHostsSelectionEnum_SHUFFLE       MxclusterTuntermHostsSelectionEnum = "shuffle"
	MxclusterTuntermHostsSelectionEnum_SHUFFLEBYSITE MxclusterTuntermHostsSelectionEnum = "shuffle-by-site"
)

// MxedgeForSiteEnum is a string enum.
// enum: `any`, `false`, `true`
type MxedgeForSiteEnum string

const (
	MxedgeForSiteEnum_ANY   MxedgeForSiteEnum = "any"
	MxedgeForSiteEnum_FALSE MxedgeForSiteEnum = "false"
	MxedgeForSiteEnum_TRUE  MxedgeForSiteEnum = "true"
)

// MxedgeMgmtOobIpTypeEnum is a string enum.
// enum: `dhcp`, `disabled`, `static`
type MxedgeMgmtOobIpTypeEnum string

const (
	MxedgeMgmtOobIpTypeEnum_DHCP     MxedgeMgmtOobIpTypeEnum = "dhcp"
	MxedgeMgmtOobIpTypeEnum_DISABLED MxedgeMgmtOobIpTypeEnum = "disabled"
	MxedgeMgmtOobIpTypeEnum_STATIC   MxedgeMgmtOobIpTypeEnum = "static"
)

// MxedgeMgmtOobIpType6Enum is a string enum.
// enum: `autoconf`, `dhcp`, `disabled`, `static`
type MxedgeMgmtOobIpType6Enum string

const (
	MxedgeMgmtOobIpType6Enum_AUTOCONF MxedgeMgmtOobIpType6Enum = "autoconf"
	MxedgeMgmtOobIpType6Enum_DHCP     MxedgeMgmtOobIpType6Enum = "dhcp"
	MxedgeMgmtOobIpType6Enum_DISABLED MxedgeMgmtOobIpType6Enum = "disabled"
	MxedgeMgmtOobIpType6Enum_STATIC   MxedgeMgmtOobIpType6Enum = "static"
)

// MxedgeServiceActionEnum is a string enum.
// enum: `restart`, `start`, `stop`
type MxedgeServiceActionEnum string

const (
	MxedgeServiceActionEnum_RESTART MxedgeServiceActionEnum = "restart"
	MxedgeServiceActionEnum_START   MxedgeServiceActionEnum = "start"
	MxedgeServiceActionEnum_STOP    MxedgeServiceActionEnum = "stop"
)

// MxedgeServiceNameEnum is a string enum.
// Mist Edge service name. enum: `mxagent`, `mxdas`, `mxnacedge`, `mxocproxy`, `radsecproxy`, `tunterm`
type MxedgeServiceNameEnum string

const (
	MxedgeServiceNameEnum_MXAGENT     MxedgeServiceNameEnum = "mxagent"
	MxedgeServiceNameEnum_MXDAS       MxedgeServiceNameEnum = "mxdas"
	MxedgeServiceNameEnum_MXNACEDGE   MxedgeServiceNameEnum = "mxnacedge"
	MxedgeServiceNameEnum_MXOCPROXY   MxedgeServiceNameEnum = "mxocproxy"
	MxedgeServiceNameEnum_RADSECPROXY MxedgeServiceNameEnum = "radsecproxy"
	MxedgeServiceNameEnum_TUNTERM     MxedgeServiceNameEnum = "tunterm"
)

// MxedgeTuntermDhcpdConfigTypeEnum is a string enum.
// DHCP handling mode for this tunneled VLAN. enum: `relay`
type MxedgeTuntermDhcpdConfigTypeEnum string

const (
	MxedgeTuntermDhcpdConfigTypeEnum_RELAY MxedgeTuntermDhcpdConfigTypeEnum = "relay"
)

// MxedgeTuntermDhcpdTypeEnum is a string enum.
// DHCP handling mode for the global tunnel termination config. enum: `relay`
type MxedgeTuntermDhcpdTypeEnum string

const (
	MxedgeTuntermDhcpdTypeEnum_RELAY MxedgeTuntermDhcpdTypeEnum = "relay"
)

// MxedgeUpgradeChannelEnum is a string enum.
// upgrade channel to follow. enum: `alpha`, `beta`, `stable`
type MxedgeUpgradeChannelEnum string

const (
	MxedgeUpgradeChannelEnum_ALPHA  MxedgeUpgradeChannelEnum = "alpha"
	MxedgeUpgradeChannelEnum_BETA   MxedgeUpgradeChannelEnum = "beta"
	MxedgeUpgradeChannelEnum_STABLE MxedgeUpgradeChannelEnum = "stable"
)

// MxedgeUpgradeStrategyEnum is a string enum.
// enum:
// * `big_bang`: upgrade all at once, no orchestration
// * `serial`: one at a time'
// * `canary`: upgrade in phases
type MxedgeUpgradeStrategyEnum string

const (
	MxedgeUpgradeStrategyEnum_CANARY  MxedgeUpgradeStrategyEnum = "canary"
	MxedgeUpgradeStrategyEnum_BIGBANG MxedgeUpgradeStrategyEnum = "big_bang"
	MxedgeUpgradeStrategyEnum_SERIAL  MxedgeUpgradeStrategyEnum = "serial"
)

// MxtunnelProtocolEnum is a string enum.
// Encapsulation protocol used for Mist Tunnel traffic. enum: `ip`, `udp`
type MxtunnelProtocolEnum string

const (
	MxtunnelProtocolEnum_IP  MxtunnelProtocolEnum = "ip"
	MxtunnelProtocolEnum_UDP MxtunnelProtocolEnum = "udp"
)

// NacAccessTypeEnum is a string enum.
// Type of network access. enum: `wireless`, `wired`, `vty`
type NacAccessTypeEnum string

const (
	NacAccessTypeEnum_WIRELESS NacAccessTypeEnum = "wireless"
	NacAccessTypeEnum_WIRED    NacAccessTypeEnum = "wired"
	NacAccessTypeEnum_VTY      NacAccessTypeEnum = "vty"
)

// NacAuthTypeEnum is a string enum.
// enum: `cert`, `device-auth`, `eap-teap`, `eap-tls`, `eap-ttls`, `idp`, `mab`, `eap-peap`
type NacAuthTypeEnum string

const (
	NacAuthTypeEnum_CERT       NacAuthTypeEnum = "cert"
	NacAuthTypeEnum_DEVICEAUTH NacAuthTypeEnum = "device-auth"
	NacAuthTypeEnum_EAPTEAP    NacAuthTypeEnum = "eap-teap"
	NacAuthTypeEnum_EAPTLS     NacAuthTypeEnum = "eap-tls"
	NacAuthTypeEnum_EAPTTLS    NacAuthTypeEnum = "eap-ttls"
	NacAuthTypeEnum_IDP        NacAuthTypeEnum = "idp"
	NacAuthTypeEnum_MAB        NacAuthTypeEnum = "mab"
	NacAuthTypeEnum_EAPPEAP    NacAuthTypeEnum = "eap-peap"
)

// NacClientLastStatusEnum is a string enum.
// Latest Authentication status of the client. enum: `denied`, `permitted`, `session_started`, `session_stopped`
type NacClientLastStatusEnum string

const (
	NacClientLastStatusEnum_PERMITTED      NacClientLastStatusEnum = "permitted"
	NacClientLastStatusEnum_SESSIONSTARTED NacClientLastStatusEnum = "session_started"
	NacClientLastStatusEnum_SESSIONSTOPPED NacClientLastStatusEnum = "session_stopped"
	NacClientLastStatusEnum_DENIED         NacClientLastStatusEnum = "denied"
)

// NacCoaTypeEnum is a string enum.
// CoA type to send. enum: `reauth`, `disconnect`
type NacCoaTypeEnum string

const (
	NacCoaTypeEnum_REAUTH     NacCoaTypeEnum = "reauth"
	NacCoaTypeEnum_DISCONNECT NacCoaTypeEnum = "disconnect"
)

// NacPortalAccessTypeEnum is a string enum.
// if `type`==`marvis_client`. enum: `wireless`, `wireless+wired`
type NacPortalAccessTypeEnum string

const (
	NacPortalAccessTypeEnum_WIRELESS          NacPortalAccessTypeEnum = "wireless"
	NacPortalAccessTypeEnum_ENUMWIRELESSWIRED NacPortalAccessTypeEnum = "wireless+wired"
)

// NacPortalEapTypeEnum is a string enum.
// EAP mode used when onboarding wireless clients through the NAC portal. enum: `wpa2`, `wpa3`
type NacPortalEapTypeEnum string

const (
	NacPortalEapTypeEnum_WPA2 NacPortalEapTypeEnum = "wpa2"
	NacPortalEapTypeEnum_WPA3 NacPortalEapTypeEnum = "wpa3"
)

// NacPortalGuestPortalAuthEnum is a string enum.
// Guest portal authentication type. enum: `external`, `multi`, `none`
type NacPortalGuestPortalAuthEnum string

const (
	NacPortalGuestPortalAuthEnum_EXTERNAL NacPortalGuestPortalAuthEnum = "external"
	NacPortalGuestPortalAuthEnum_MULTI    NacPortalGuestPortalAuthEnum = "multi"
	NacPortalGuestPortalAuthEnum_NONE     NacPortalGuestPortalAuthEnum = "none"
)

// NacPortalSsoIdpSignAlgoEnum is a string enum.
// Signing algorithm for SAML Assertion. enum: `sha1`, `sha256`, `sha384`, `sha512`.
type NacPortalSsoIdpSignAlgoEnum string

const (
	NacPortalSsoIdpSignAlgoEnum_SHA1   NacPortalSsoIdpSignAlgoEnum = "sha1"
	NacPortalSsoIdpSignAlgoEnum_SHA256 NacPortalSsoIdpSignAlgoEnum = "sha256"
	NacPortalSsoIdpSignAlgoEnum_SHA384 NacPortalSsoIdpSignAlgoEnum = "sha384"
	NacPortalSsoIdpSignAlgoEnum_SHA512 NacPortalSsoIdpSignAlgoEnum = "sha512"
)

// NacPortalTypeEnum is a string enum.
// enum:
// * `guest_admin`: NAC-Based Portal Admin for Pre Created Guest Authentication
// * `guest_portal`: NAC-Based Guest Portal
// * `marvis_client`
type NacPortalTypeEnum string

const (
	NacPortalTypeEnum_GUESTADMIN   NacPortalTypeEnum = "guest_admin"
	NacPortalTypeEnum_GUESTPORTAL  NacPortalTypeEnum = "guest_portal"
	NacPortalTypeEnum_MARVISCLIENT NacPortalTypeEnum = "marvis_client"
)

// NacRuleActionEnum is a string enum.
// Allow or block decision applied when the NAC rule matches. enum: `allow`, `block`
type NacRuleActionEnum string

const (
	NacRuleActionEnum_ALLOW NacRuleActionEnum = "allow"
	NacRuleActionEnum_BLOCK NacRuleActionEnum = "block"
)

// NacRuleGuestAuthStateEnum is a string enum.
// Guest portal authorization state. enum: `authorized`, `unknown`
type NacRuleGuestAuthStateEnum string

const (
	NacRuleGuestAuthStateEnum_AUTHORIZED NacRuleGuestAuthStateEnum = "authorized"
	NacRuleGuestAuthStateEnum_UNKNOWN    NacRuleGuestAuthStateEnum = "unknown"
)

// NacRuleMatchingPortTypeEnum is a string enum.
// Port attachment type matched by a NAC rule. enum: `wired`, `wireless`
type NacRuleMatchingPortTypeEnum string

const (
	NacRuleMatchingPortTypeEnum_WIRED    NacRuleMatchingPortTypeEnum = "wired"
	NacRuleMatchingPortTypeEnum_WIRELESS NacRuleMatchingPortTypeEnum = "wireless"
)

// NacTagMatchEnum is a string enum.
// if `type`==`match`. enum: `cert_cn`, `cert_eku`, `cert_issuer`, `cert_san`, `cert_serial`, `cert_sub`, `cert_template`, `client_mac`, `edr_status`, `gbp_tag`, `hostname`, `idp_role`, `ingress_vlan`, `mdm_status`, `nas_ip`, `radius_group`, `realm`, `ssid`, `user_name`, `usermac_label`
type NacTagMatchEnum string

const (
	NacTagMatchEnum_CERTCN       NacTagMatchEnum = "cert_cn"
	NacTagMatchEnum_CERTEKU      NacTagMatchEnum = "cert_eku"
	NacTagMatchEnum_CERTISSUER   NacTagMatchEnum = "cert_issuer"
	NacTagMatchEnum_CERTSAN      NacTagMatchEnum = "cert_san"
	NacTagMatchEnum_CERTSERIAL   NacTagMatchEnum = "cert_serial"
	NacTagMatchEnum_CERTSUB      NacTagMatchEnum = "cert_sub"
	NacTagMatchEnum_CERTTEMPLATE NacTagMatchEnum = "cert_template"
	NacTagMatchEnum_CLIENTMAC    NacTagMatchEnum = "client_mac"
	NacTagMatchEnum_EDRSTATUS    NacTagMatchEnum = "edr_status"
	NacTagMatchEnum_GBPTAG       NacTagMatchEnum = "gbp_tag"
	NacTagMatchEnum_HOSTNAME     NacTagMatchEnum = "hostname"
	NacTagMatchEnum_IDPROLE      NacTagMatchEnum = "idp_role"
	NacTagMatchEnum_INGRESSVLAN  NacTagMatchEnum = "ingress_vlan"
	NacTagMatchEnum_MDMSTATUS    NacTagMatchEnum = "mdm_status"
	NacTagMatchEnum_NASIP        NacTagMatchEnum = "nas_ip"
	NacTagMatchEnum_RADIUSGROUP  NacTagMatchEnum = "radius_group"
	NacTagMatchEnum_REALM        NacTagMatchEnum = "realm"
	NacTagMatchEnum_SSID         NacTagMatchEnum = "ssid"
	NacTagMatchEnum_USERNAME     NacTagMatchEnum = "user_name"
	NacTagMatchEnum_USERMACLABEL NacTagMatchEnum = "usermac_label"
)

// NacTagTypeEnum is a string enum.
// enum: `egress_vlan_names`, `gbp_tag`, `match`, `radius_attrs`, `radius_group`, `radius_vendor_attrs`, `redirect_nacportal_id`, `session_timeout`, `username_attr`, `vlan`
type NacTagTypeEnum string

const (
	NacTagTypeEnum_EGRESSVLANNAMES     NacTagTypeEnum = "egress_vlan_names"
	NacTagTypeEnum_GBPTAG              NacTagTypeEnum = "gbp_tag"
	NacTagTypeEnum_MATCH               NacTagTypeEnum = "match"
	NacTagTypeEnum_RADIUSATTRS         NacTagTypeEnum = "radius_attrs"
	NacTagTypeEnum_RADIUSGROUP         NacTagTypeEnum = "radius_group"
	NacTagTypeEnum_RADIUSVENDORATTRS   NacTagTypeEnum = "radius_vendor_attrs"
	NacTagTypeEnum_REDIRECTNACPORTALID NacTagTypeEnum = "redirect_nacportal_id"
	NacTagTypeEnum_SESSIONTIMEOUT      NacTagTypeEnum = "session_timeout"
	NacTagTypeEnum_USERNAMEATTR        NacTagTypeEnum = "username_attr"
	NacTagTypeEnum_VLAN                NacTagTypeEnum = "vlan"
)

// NacTagUsernameAttrEnum is a string enum.
// enum: `automatic`, `cn`, `dns`, `email`, `upn`
type NacTagUsernameAttrEnum string

const (
	NacTagUsernameAttrEnum_AUTOMATIC NacTagUsernameAttrEnum = "automatic"
	NacTagUsernameAttrEnum_CN        NacTagUsernameAttrEnum = "cn"
	NacTagUsernameAttrEnum_DNS       NacTagUsernameAttrEnum = "dns"
	NacTagUsernameAttrEnum_EMAIL     NacTagUsernameAttrEnum = "email"
	NacTagUsernameAttrEnum_UPN       NacTagUsernameAttrEnum = "upn"
)

// OauthAppNameEnum is a string enum.
// enum: `crowdstrike`, `infoblox`, `intune`, `jamf`, `mobicontrol`, `prisma`, `sentinelone`, `teams`, `vmware`, `zdx`, `zoom`
type OauthAppNameEnum string

const (
	OauthAppNameEnum_CROWDSTRIKE OauthAppNameEnum = "crowdstrike"
	OauthAppNameEnum_INFOBLOX    OauthAppNameEnum = "infoblox"
	OauthAppNameEnum_INTUNE      OauthAppNameEnum = "intune"
	OauthAppNameEnum_JAMF        OauthAppNameEnum = "jamf"
	OauthAppNameEnum_MOBICONTROL OauthAppNameEnum = "mobicontrol"
	OauthAppNameEnum_PRISMA      OauthAppNameEnum = "prisma"
	OauthAppNameEnum_SENTINELONE OauthAppNameEnum = "sentinelone"
	OauthAppNameEnum_TEAMS       OauthAppNameEnum = "teams"
	OauthAppNameEnum_VMWARE      OauthAppNameEnum = "vmware"
	OauthAppNameEnum_ZDX         OauthAppNameEnum = "zdx"
	OauthAppNameEnum_ZOOM        OauthAppNameEnum = "zoom"
)

// OauthPingIdentityRegionEnum is a string enum.
// enum: `us` (United States, default), `ca` (Canada), `eu` (Europe), `asia` (Asia), `au` (Australia)
type OauthPingIdentityRegionEnum string

const (
	OauthPingIdentityRegionEnum_ASIA OauthPingIdentityRegionEnum = "asia"
	OauthPingIdentityRegionEnum_AU   OauthPingIdentityRegionEnum = "au"
	OauthPingIdentityRegionEnum_CA   OauthPingIdentityRegionEnum = "ca"
	OauthPingIdentityRegionEnum_EU   OauthPingIdentityRegionEnum = "eu"
	OauthPingIdentityRegionEnum_US   OauthPingIdentityRegionEnum = "us"
)

// OauthProviderDomainEnum is a string enum.
// If `oauth_type`==`okta`, specifies the region-specific OAuth provider domain. enum: `okta.com`, `oktapreview.com`, `okta-emea.com`, `okta-gov.com`, `okta.mil`, `mtls.okta.com`
type OauthProviderDomainEnum string

const (
	OauthProviderDomainEnum_ENUMOKTACOM        OauthProviderDomainEnum = "okta.com"
	OauthProviderDomainEnum_ENUMOKTAPREVIEWCOM OauthProviderDomainEnum = "oktapreview.com"
	OauthProviderDomainEnum_ENUMOKTAEMEACOM    OauthProviderDomainEnum = "okta-emea.com"
	OauthProviderDomainEnum_ENUMOKTAGOVCOM     OauthProviderDomainEnum = "okta-gov.com"
	OauthProviderDomainEnum_ENUMOKTAMIL        OauthProviderDomainEnum = "okta.mil"
	OauthProviderDomainEnum_ENUMMTLSOKTACOM    OauthProviderDomainEnum = "mtls.okta.com"
)

// OrgAssetCountDistinctEnum is a string enum.
// enum: `altbeacon_major`, `altbeacon_minor`, `altbeacon_uuid`, `by`, `device_name`, `eddystone_uid_instance`, `eddystone_uid_namespace`, `eddystone_url`, `ibeacon_major`, `ibeacon_minor`, `ibeacon_uuid`, `mac`, `map_id`, `name`, `site_id`
type OrgAssetCountDistinctEnum string

const (
	OrgAssetCountDistinctEnum_ALTBEACONMAJOR        OrgAssetCountDistinctEnum = "altbeacon_major"
	OrgAssetCountDistinctEnum_ALTBEACONMINOR        OrgAssetCountDistinctEnum = "altbeacon_minor"
	OrgAssetCountDistinctEnum_ALTBEACONUUID         OrgAssetCountDistinctEnum = "altbeacon_uuid"
	OrgAssetCountDistinctEnum_BY                    OrgAssetCountDistinctEnum = "by"
	OrgAssetCountDistinctEnum_DEVICENAME            OrgAssetCountDistinctEnum = "device_name"
	OrgAssetCountDistinctEnum_EDDYSTONEUIDINSTANCE  OrgAssetCountDistinctEnum = "eddystone_uid_instance"
	OrgAssetCountDistinctEnum_EDDYSTONEUIDNAMESPACE OrgAssetCountDistinctEnum = "eddystone_uid_namespace"
	OrgAssetCountDistinctEnum_EDDYSTONEURL          OrgAssetCountDistinctEnum = "eddystone_url"
	OrgAssetCountDistinctEnum_IBEACONMAJOR          OrgAssetCountDistinctEnum = "ibeacon_major"
	OrgAssetCountDistinctEnum_IBEACONMINOR          OrgAssetCountDistinctEnum = "ibeacon_minor"
	OrgAssetCountDistinctEnum_IBEACONUUID           OrgAssetCountDistinctEnum = "ibeacon_uuid"
	OrgAssetCountDistinctEnum_MAC                   OrgAssetCountDistinctEnum = "mac"
	OrgAssetCountDistinctEnum_MAPID                 OrgAssetCountDistinctEnum = "map_id"
	OrgAssetCountDistinctEnum_NAME                  OrgAssetCountDistinctEnum = "name"
	OrgAssetCountDistinctEnum_SITEID                OrgAssetCountDistinctEnum = "site_id"
)

// OrgClientSessionsCountDistinctEnum is a string enum.
// enum: `ap`, `device`, `hostname`, `ip`, `model`, `os`, `ssid`, `vlan`
type OrgClientSessionsCountDistinctEnum string

const (
	OrgClientSessionsCountDistinctEnum_AP       OrgClientSessionsCountDistinctEnum = "ap"
	OrgClientSessionsCountDistinctEnum_DEVICE   OrgClientSessionsCountDistinctEnum = "device"
	OrgClientSessionsCountDistinctEnum_HOSTNAME OrgClientSessionsCountDistinctEnum = "hostname"
	OrgClientSessionsCountDistinctEnum_IP       OrgClientSessionsCountDistinctEnum = "ip"
	OrgClientSessionsCountDistinctEnum_MODEL    OrgClientSessionsCountDistinctEnum = "model"
	OrgClientSessionsCountDistinctEnum_OS       OrgClientSessionsCountDistinctEnum = "os"
	OrgClientSessionsCountDistinctEnum_SSID     OrgClientSessionsCountDistinctEnum = "ssid"
	OrgClientSessionsCountDistinctEnum_VLAN     OrgClientSessionsCountDistinctEnum = "vlan"
)

// OrgClientsCountDistinctEnum is a string enum.
// enum: `ap`, `device`, `hostname`, `ip`, `mac`, `model`, `os`, `ssid`, `vlan`
type OrgClientsCountDistinctEnum string

const (
	OrgClientsCountDistinctEnum_AP       OrgClientsCountDistinctEnum = "ap"
	OrgClientsCountDistinctEnum_DEVICE   OrgClientsCountDistinctEnum = "device"
	OrgClientsCountDistinctEnum_HOSTNAME OrgClientsCountDistinctEnum = "hostname"
	OrgClientsCountDistinctEnum_IP       OrgClientsCountDistinctEnum = "ip"
	OrgClientsCountDistinctEnum_MAC      OrgClientsCountDistinctEnum = "mac"
	OrgClientsCountDistinctEnum_MODEL    OrgClientsCountDistinctEnum = "model"
	OrgClientsCountDistinctEnum_OS       OrgClientsCountDistinctEnum = "os"
	OrgClientsCountDistinctEnum_SSID     OrgClientsCountDistinctEnum = "ssid"
	OrgClientsCountDistinctEnum_VLAN     OrgClientsCountDistinctEnum = "vlan"
)

// OrgDevicesCountDistinctEnum is a string enum.
// enum: `hostname`, `ip`, `lldp_mgmt_addr`, `lldp_port_id`, `lldp_system_desc`, `lldp_system_name`, `mac`, `model`, `mxedge_id`, `mxtunnel_status`, `site_id`, `version`
type OrgDevicesCountDistinctEnum string

const (
	OrgDevicesCountDistinctEnum_HOSTNAME       OrgDevicesCountDistinctEnum = "hostname"
	OrgDevicesCountDistinctEnum_IP             OrgDevicesCountDistinctEnum = "ip"
	OrgDevicesCountDistinctEnum_LLDPMGMTADDR   OrgDevicesCountDistinctEnum = "lldp_mgmt_addr"
	OrgDevicesCountDistinctEnum_LLDPPORTID     OrgDevicesCountDistinctEnum = "lldp_port_id"
	OrgDevicesCountDistinctEnum_LLDPSYSTEMDESC OrgDevicesCountDistinctEnum = "lldp_system_desc"
	OrgDevicesCountDistinctEnum_LLDPSYSTEMNAME OrgDevicesCountDistinctEnum = "lldp_system_name"
	OrgDevicesCountDistinctEnum_MAC            OrgDevicesCountDistinctEnum = "mac"
	OrgDevicesCountDistinctEnum_MODEL          OrgDevicesCountDistinctEnum = "model"
	OrgDevicesCountDistinctEnum_MXEDGEID       OrgDevicesCountDistinctEnum = "mxedge_id"
	OrgDevicesCountDistinctEnum_MXTUNNELSTATUS OrgDevicesCountDistinctEnum = "mxtunnel_status"
	OrgDevicesCountDistinctEnum_SITEID         OrgDevicesCountDistinctEnum = "site_id"
	OrgDevicesCountDistinctEnum_VERSION        OrgDevicesCountDistinctEnum = "version"
)

// OrgDevicesEventsCountDistinctEnum is a string enum.
// enum: `ap`, `apfw`, `model`, `org_id`, `site_id`, `text`, `timestamp`, `type`
type OrgDevicesEventsCountDistinctEnum string

const (
	OrgDevicesEventsCountDistinctEnum_AP        OrgDevicesEventsCountDistinctEnum = "ap"
	OrgDevicesEventsCountDistinctEnum_APFW      OrgDevicesEventsCountDistinctEnum = "apfw"
	OrgDevicesEventsCountDistinctEnum_MODEL     OrgDevicesEventsCountDistinctEnum = "model"
	OrgDevicesEventsCountDistinctEnum_ORGID     OrgDevicesEventsCountDistinctEnum = "org_id"
	OrgDevicesEventsCountDistinctEnum_SITEID    OrgDevicesEventsCountDistinctEnum = "site_id"
	OrgDevicesEventsCountDistinctEnum_TEXT      OrgDevicesEventsCountDistinctEnum = "text"
	OrgDevicesEventsCountDistinctEnum_TIMESTAMP OrgDevicesEventsCountDistinctEnum = "timestamp"
	OrgDevicesEventsCountDistinctEnum_ENUMTYPE  OrgDevicesEventsCountDistinctEnum = "type"
)

// OrgDevicesLastConfigsCountDistinctEnum is a string enum.
// enum: `mac`, `name`, `site_id`, `version`
type OrgDevicesLastConfigsCountDistinctEnum string

const (
	OrgDevicesLastConfigsCountDistinctEnum_MAC     OrgDevicesLastConfigsCountDistinctEnum = "mac"
	OrgDevicesLastConfigsCountDistinctEnum_NAME    OrgDevicesLastConfigsCountDistinctEnum = "name"
	OrgDevicesLastConfigsCountDistinctEnum_SITEID  OrgDevicesLastConfigsCountDistinctEnum = "site_id"
	OrgDevicesLastConfigsCountDistinctEnum_VERSION OrgDevicesLastConfigsCountDistinctEnum = "version"
)

// OrgE911ReportStatusEnum is a string enum.
// Current status of E911 report generation. enum: `disabled`, `scheduled`, `available`
type OrgE911ReportStatusEnum string

const (
	OrgE911ReportStatusEnum_DISABLED  OrgE911ReportStatusEnum = "disabled"
	OrgE911ReportStatusEnum_SCHEDULED OrgE911ReportStatusEnum = "scheduled"
	OrgE911ReportStatusEnum_AVAILABLE OrgE911ReportStatusEnum = "available"
)

// OrgGuestsCountDistinctEnum is a string enum.
// enum: `auth_method`, `company`, `ssid`
type OrgGuestsCountDistinctEnum string

const (
	OrgGuestsCountDistinctEnum_AUTHMETHOD OrgGuestsCountDistinctEnum = "auth_method"
	OrgGuestsCountDistinctEnum_COMPANY    OrgGuestsCountDistinctEnum = "company"
	OrgGuestsCountDistinctEnum_SSID       OrgGuestsCountDistinctEnum = "ssid"
)

// OrgLicenseActionOperationEnum is a string enum.
// to move a license, use the `amend` operation. enum: `amend`, `annotate`, `delete`, `unamend`
type OrgLicenseActionOperationEnum string

const (
	OrgLicenseActionOperationEnum_AMEND    OrgLicenseActionOperationEnum = "amend"
	OrgLicenseActionOperationEnum_ANNOTATE OrgLicenseActionOperationEnum = "annotate"
	OrgLicenseActionOperationEnum_DELETE   OrgLicenseActionOperationEnum = "delete"
	OrgLicenseActionOperationEnum_UNAMEND  OrgLicenseActionOperationEnum = "unamend"
)

// OrgLogsCountDistinctEnum is a string enum.
// enum: `admin_id`, `admin_name`, `category`, `message`, `site_id`
type OrgLogsCountDistinctEnum string

const (
	OrgLogsCountDistinctEnum_ADMINID   OrgLogsCountDistinctEnum = "admin_id"
	OrgLogsCountDistinctEnum_ADMINNAME OrgLogsCountDistinctEnum = "admin_name"
	OrgLogsCountDistinctEnum_CATEGORY  OrgLogsCountDistinctEnum = "category"
	OrgLogsCountDistinctEnum_MESSAGE   OrgLogsCountDistinctEnum = "message"
	OrgLogsCountDistinctEnum_SITEID    OrgLogsCountDistinctEnum = "site_id"
)

// OrgMxedgeCountDistinctEnum is a string enum.
// enum: `distro`, `model`, `mxcluster_id`, `site_id`, `tunterm_version`
type OrgMxedgeCountDistinctEnum string

const (
	OrgMxedgeCountDistinctEnum_DISTRO         OrgMxedgeCountDistinctEnum = "distro"
	OrgMxedgeCountDistinctEnum_MODEL          OrgMxedgeCountDistinctEnum = "model"
	OrgMxedgeCountDistinctEnum_MXCLUSTERID    OrgMxedgeCountDistinctEnum = "mxcluster_id"
	OrgMxedgeCountDistinctEnum_SITEID         OrgMxedgeCountDistinctEnum = "site_id"
	OrgMxedgeCountDistinctEnum_TUNTERMVERSION OrgMxedgeCountDistinctEnum = "tunterm_version"
)

// OrgMxedgeEventsCountDistinctEnum is a string enum.
// enum: `mxcluster_id`, `mxedge_id`, `package`, `type`
type OrgMxedgeEventsCountDistinctEnum string

const (
	OrgMxedgeEventsCountDistinctEnum_MXCLUSTERID OrgMxedgeEventsCountDistinctEnum = "mxcluster_id"
	OrgMxedgeEventsCountDistinctEnum_MXEDGEID    OrgMxedgeEventsCountDistinctEnum = "mxedge_id"
	OrgMxedgeEventsCountDistinctEnum_ENUMPACKAGE OrgMxedgeEventsCountDistinctEnum = "package"
	OrgMxedgeEventsCountDistinctEnum_ENUMTYPE    OrgMxedgeEventsCountDistinctEnum = "type"
)

// OrgNacClientEventsCountDistinctEnum is a string enum.
// enum: `ap`, `auth_type`, `dryrun_nacrule_id`, `mac`, `nacrule_id`, `nas_vendor`, `ssid`, `type`, `username`, `vlan`
type OrgNacClientEventsCountDistinctEnum string

const (
	OrgNacClientEventsCountDistinctEnum_AP              OrgNacClientEventsCountDistinctEnum = "ap"
	OrgNacClientEventsCountDistinctEnum_AUTHTYPE        OrgNacClientEventsCountDistinctEnum = "auth_type"
	OrgNacClientEventsCountDistinctEnum_DRYRUNNACRULEID OrgNacClientEventsCountDistinctEnum = "dryrun_nacrule_id"
	OrgNacClientEventsCountDistinctEnum_MAC             OrgNacClientEventsCountDistinctEnum = "mac"
	OrgNacClientEventsCountDistinctEnum_NACRULEID       OrgNacClientEventsCountDistinctEnum = "nacrule_id"
	OrgNacClientEventsCountDistinctEnum_NASVENDOR       OrgNacClientEventsCountDistinctEnum = "nas_vendor"
	OrgNacClientEventsCountDistinctEnum_SSID            OrgNacClientEventsCountDistinctEnum = "ssid"
	OrgNacClientEventsCountDistinctEnum_ENUMTYPE        OrgNacClientEventsCountDistinctEnum = "type"
	OrgNacClientEventsCountDistinctEnum_USERNAME        OrgNacClientEventsCountDistinctEnum = "username"
	OrgNacClientEventsCountDistinctEnum_VLAN            OrgNacClientEventsCountDistinctEnum = "vlan"
)

// OrgNacClientsCountDistinctEnum is a string enum.
// enum: `ap`, `auth_type`, `device_mac`, `edr_managed`, `edr_providers`, `edr_status`, `family`, `hostname`, `idp_id`, `mfg`, `mdm_compliance`, `mdm_managed`, `mdm_provider`, `model`, `mxedge_id`, `nacrule_matched`, `nacrule_name`, `nacrule_id`, `nas_ip`, `nas_vendor`, `os`, `site_id`, `ssid`, `status`, `type`, `usermac_label`, `username`, `vlan`
type OrgNacClientsCountDistinctEnum string

const (
	OrgNacClientsCountDistinctEnum_AP             OrgNacClientsCountDistinctEnum = "ap"
	OrgNacClientsCountDistinctEnum_AUTHTYPE       OrgNacClientsCountDistinctEnum = "auth_type"
	OrgNacClientsCountDistinctEnum_DEVICEMAC      OrgNacClientsCountDistinctEnum = "device_mac"
	OrgNacClientsCountDistinctEnum_EDRMANAGED     OrgNacClientsCountDistinctEnum = "edr_managed"
	OrgNacClientsCountDistinctEnum_EDRPROVIDERS   OrgNacClientsCountDistinctEnum = "edr_providers"
	OrgNacClientsCountDistinctEnum_EDRSTATUS      OrgNacClientsCountDistinctEnum = "edr_status"
	OrgNacClientsCountDistinctEnum_FAMILY         OrgNacClientsCountDistinctEnum = "family"
	OrgNacClientsCountDistinctEnum_HOSTNAME       OrgNacClientsCountDistinctEnum = "hostname"
	OrgNacClientsCountDistinctEnum_IDPID          OrgNacClientsCountDistinctEnum = "idp_id"
	OrgNacClientsCountDistinctEnum_MFG            OrgNacClientsCountDistinctEnum = "mfg"
	OrgNacClientsCountDistinctEnum_MDMCOMPLIANCE  OrgNacClientsCountDistinctEnum = "mdm_compliance"
	OrgNacClientsCountDistinctEnum_MDMMANAGED     OrgNacClientsCountDistinctEnum = "mdm_managed"
	OrgNacClientsCountDistinctEnum_MDMPROVIDER    OrgNacClientsCountDistinctEnum = "mdm_provider"
	OrgNacClientsCountDistinctEnum_MODEL          OrgNacClientsCountDistinctEnum = "model"
	OrgNacClientsCountDistinctEnum_MXEDGEID       OrgNacClientsCountDistinctEnum = "mxedge_id"
	OrgNacClientsCountDistinctEnum_NACRULEMATCHED OrgNacClientsCountDistinctEnum = "nacrule_matched"
	OrgNacClientsCountDistinctEnum_NACRULENAME    OrgNacClientsCountDistinctEnum = "nacrule_name"
	OrgNacClientsCountDistinctEnum_NACRULEID      OrgNacClientsCountDistinctEnum = "nacrule_id"
	OrgNacClientsCountDistinctEnum_NASIP          OrgNacClientsCountDistinctEnum = "nas_ip"
	OrgNacClientsCountDistinctEnum_NASVENDOR      OrgNacClientsCountDistinctEnum = "nas_vendor"
	OrgNacClientsCountDistinctEnum_OS             OrgNacClientsCountDistinctEnum = "os"
	OrgNacClientsCountDistinctEnum_SITEID         OrgNacClientsCountDistinctEnum = "site_id"
	OrgNacClientsCountDistinctEnum_SSID           OrgNacClientsCountDistinctEnum = "ssid"
	OrgNacClientsCountDistinctEnum_STATUS         OrgNacClientsCountDistinctEnum = "status"
	OrgNacClientsCountDistinctEnum_ENUMTYPE       OrgNacClientsCountDistinctEnum = "type"
	OrgNacClientsCountDistinctEnum_USERMACLABEL   OrgNacClientsCountDistinctEnum = "usermac_label"
	OrgNacClientsCountDistinctEnum_USERNAME       OrgNacClientsCountDistinctEnum = "username"
	OrgNacClientsCountDistinctEnum_VLAN           OrgNacClientsCountDistinctEnum = "vlan"
)

// OrgOtherdevicesEventsCountDistinctEnum is a string enum.
// enum: `mac`, `site_id`, `type`, `vendor`
type OrgOtherdevicesEventsCountDistinctEnum string

const (
	OrgOtherdevicesEventsCountDistinctEnum_MAC      OrgOtherdevicesEventsCountDistinctEnum = "mac"
	OrgOtherdevicesEventsCountDistinctEnum_SITEID   OrgOtherdevicesEventsCountDistinctEnum = "site_id"
	OrgOtherdevicesEventsCountDistinctEnum_ENUMTYPE OrgOtherdevicesEventsCountDistinctEnum = "type"
	OrgOtherdevicesEventsCountDistinctEnum_VENDOR   OrgOtherdevicesEventsCountDistinctEnum = "vendor"
)

// OrgPskPortalLogsCountDistinctEnum is a string enum.
// enum: `admin_id`, `admin_name`, `psk_id`, `psk_name`, `pskportal_id`, `user_id`
type OrgPskPortalLogsCountDistinctEnum string

const (
	OrgPskPortalLogsCountDistinctEnum_ADMINID     OrgPskPortalLogsCountDistinctEnum = "admin_id"
	OrgPskPortalLogsCountDistinctEnum_ADMINNAME   OrgPskPortalLogsCountDistinctEnum = "admin_name"
	OrgPskPortalLogsCountDistinctEnum_PSKID       OrgPskPortalLogsCountDistinctEnum = "psk_id"
	OrgPskPortalLogsCountDistinctEnum_PSKNAME     OrgPskPortalLogsCountDistinctEnum = "psk_name"
	OrgPskPortalLogsCountDistinctEnum_PSKPORTALID OrgPskPortalLogsCountDistinctEnum = "pskportal_id"
	OrgPskPortalLogsCountDistinctEnum_USERID      OrgPskPortalLogsCountDistinctEnum = "user_id"
)

// OrgScepEventsSearchTypeEnum is a string enum.
// Filter by event type. enum:
// * `failure`: PKI operation failed, e.g. invalid CN, invalid/expired challenge, CA rejection
// * `success`: PKI operation succeeded, certificate issued successfully
type OrgScepEventsSearchTypeEnum string

const (
	OrgScepEventsSearchTypeEnum_FAILURE OrgScepEventsSearchTypeEnum = "failure"
	OrgScepEventsSearchTypeEnum_SUCCESS OrgScepEventsSearchTypeEnum = "success"
)

// OrgSettingAutoDeviceNamingRuleSrcEnum is a string enum.
// Device attribute used to generate the name. enum: `lldp_port_desc`, `mac`
type OrgSettingAutoDeviceNamingRuleSrcEnum string

const (
	OrgSettingAutoDeviceNamingRuleSrcEnum_LLDPPORTDESC OrgSettingAutoDeviceNamingRuleSrcEnum = "lldp_port_desc"
	OrgSettingAutoDeviceNamingRuleSrcEnum_MAC          OrgSettingAutoDeviceNamingRuleSrcEnum = "mac"
)

// OrgSettingAutoSiteAssignmentSrcEnum is a string enum.
// enum: `ext_ip`, `dns_suffix`, `geoip`, `lldp_port_desc`, `lldp_system_name`, `model`, `name`, `subnet`
type OrgSettingAutoSiteAssignmentSrcEnum string

const (
	OrgSettingAutoSiteAssignmentSrcEnum_EXTIP          OrgSettingAutoSiteAssignmentSrcEnum = "ext_ip"
	OrgSettingAutoSiteAssignmentSrcEnum_DNSSUFFIX      OrgSettingAutoSiteAssignmentSrcEnum = "dns_suffix"
	OrgSettingAutoSiteAssignmentSrcEnum_GEOIP          OrgSettingAutoSiteAssignmentSrcEnum = "geoip"
	OrgSettingAutoSiteAssignmentSrcEnum_LLDPPORTDESC   OrgSettingAutoSiteAssignmentSrcEnum = "lldp_port_desc"
	OrgSettingAutoSiteAssignmentSrcEnum_LLDPSYSTEMNAME OrgSettingAutoSiteAssignmentSrcEnum = "lldp_system_name"
	OrgSettingAutoSiteAssignmentSrcEnum_MODEL          OrgSettingAutoSiteAssignmentSrcEnum = "model"
	OrgSettingAutoSiteAssignmentSrcEnum_NAME           OrgSettingAutoSiteAssignmentSrcEnum = "name"
	OrgSettingAutoSiteAssignmentSrcEnum_SUBNET         OrgSettingAutoSiteAssignmentSrcEnum = "subnet"
)

// OrgSettingJunosShellAccessAdminEnum is a string enum.
// enum: `admin`, `viewer`, `none`
type OrgSettingJunosShellAccessAdminEnum string

const (
	OrgSettingJunosShellAccessAdminEnum_ADMIN  OrgSettingJunosShellAccessAdminEnum = "admin"
	OrgSettingJunosShellAccessAdminEnum_NONE   OrgSettingJunosShellAccessAdminEnum = "none"
	OrgSettingJunosShellAccessAdminEnum_VIEWER OrgSettingJunosShellAccessAdminEnum = "viewer"
)

// OrgSettingJunosShellAccessHelpdeskEnum is a string enum.
// enum: `admin`, `viewer`, `none`
type OrgSettingJunosShellAccessHelpdeskEnum string

const (
	OrgSettingJunosShellAccessHelpdeskEnum_ADMIN  OrgSettingJunosShellAccessHelpdeskEnum = "admin"
	OrgSettingJunosShellAccessHelpdeskEnum_NONE   OrgSettingJunosShellAccessHelpdeskEnum = "none"
	OrgSettingJunosShellAccessHelpdeskEnum_VIEWER OrgSettingJunosShellAccessHelpdeskEnum = "viewer"
)

// OrgSettingJunosShellAccessReadEnum is a string enum.
// enum: `admin`, `viewer`, `none`
type OrgSettingJunosShellAccessReadEnum string

const (
	OrgSettingJunosShellAccessReadEnum_ADMIN  OrgSettingJunosShellAccessReadEnum = "admin"
	OrgSettingJunosShellAccessReadEnum_NONE   OrgSettingJunosShellAccessReadEnum = "none"
	OrgSettingJunosShellAccessReadEnum_VIEWER OrgSettingJunosShellAccessReadEnum = "viewer"
)

// OrgSettingJunosShellAccessWriteEnum is a string enum.
// enum: `admin`, `viewer`, `none`
type OrgSettingJunosShellAccessWriteEnum string

const (
	OrgSettingJunosShellAccessWriteEnum_ADMIN  OrgSettingJunosShellAccessWriteEnum = "admin"
	OrgSettingJunosShellAccessWriteEnum_NONE   OrgSettingJunosShellAccessWriteEnum = "none"
	OrgSettingJunosShellAccessWriteEnum_VIEWER OrgSettingJunosShellAccessWriteEnum = "viewer"
)

// OrgSettingMistNacFingerprintingWirelessCoaEnum is a string enum.
// Change of Authorization action sent to wireless clients when fingerprints change. enum: `reauth`, `disconnect`
type OrgSettingMistNacFingerprintingWirelessCoaEnum string

const (
	OrgSettingMistNacFingerprintingWirelessCoaEnum_REAUTH     OrgSettingMistNacFingerprintingWirelessCoaEnum = "reauth"
	OrgSettingMistNacFingerprintingWirelessCoaEnum_DISCONNECT OrgSettingMistNacFingerprintingWirelessCoaEnum = "disconnect"
)

// OrgSettingMistNacIpVersionEnum is a string enum.
// by default, NAS devices(switches/aps) and proxies(mxedge) are configured to reach mist-nac via IPv4. enum: `v4`, `v6`
type OrgSettingMistNacIpVersionEnum string

const (
	OrgSettingMistNacIpVersionEnum_V4 OrgSettingMistNacIpVersionEnum = "v4"
	OrgSettingMistNacIpVersionEnum_V6 OrgSettingMistNacIpVersionEnum = "v6"
)

// OrgSettingScepCertProviderEnum is a string enum.
// enum: `intune`, `jamf`, `byod`
type OrgSettingScepCertProviderEnum string

const (
	OrgSettingScepCertProviderEnum_INTUNE OrgSettingScepCertProviderEnum = "intune"
	OrgSettingScepCertProviderEnum_JAMF   OrgSettingScepCertProviderEnum = "jamf"
	OrgSettingScepCertProviderEnum_BYOD   OrgSettingScepCertProviderEnum = "byod"
)

// OrgSiteSleTypeEnum is a string enum.
// enum: `wan`, `wifi`, `wired`
type OrgSiteSleTypeEnum string

const (
	OrgSiteSleTypeEnum_WAN   OrgSiteSleTypeEnum = "wan"
	OrgSiteSleTypeEnum_WIFI  OrgSiteSleTypeEnum = "wifi"
	OrgSiteSleTypeEnum_WIRED OrgSiteSleTypeEnum = "wired"
)

// OrgSitesCountDistinctEnum is a string enum.
// enum: `analytic_enabled`, `app_waking`, `asset_enabled`, `auto_upgrade_enabled`, `auto_upgrade_version`, `country_code`, `honeypot_enabled`, `id`, `locate_unconnected`, `mesh_enabled`, `name`, `remote_syslog_enabled`, `rogue_enabled`, `rtsa_enabled`, `vna_enabled`, `wifi_enabled`
type OrgSitesCountDistinctEnum string

const (
	OrgSitesCountDistinctEnum_ANALYTICENABLED     OrgSitesCountDistinctEnum = "analytic_enabled"
	OrgSitesCountDistinctEnum_APPWAKING           OrgSitesCountDistinctEnum = "app_waking"
	OrgSitesCountDistinctEnum_ASSETENABLED        OrgSitesCountDistinctEnum = "asset_enabled"
	OrgSitesCountDistinctEnum_AUTOUPGRADEENABLED  OrgSitesCountDistinctEnum = "auto_upgrade_enabled"
	OrgSitesCountDistinctEnum_AUTOUPGRADEVERSION  OrgSitesCountDistinctEnum = "auto_upgrade_version"
	OrgSitesCountDistinctEnum_COUNTRYCODE         OrgSitesCountDistinctEnum = "country_code"
	OrgSitesCountDistinctEnum_HONEYPOTENABLED     OrgSitesCountDistinctEnum = "honeypot_enabled"
	OrgSitesCountDistinctEnum_ID                  OrgSitesCountDistinctEnum = "id"
	OrgSitesCountDistinctEnum_LOCATEUNCONNECTED   OrgSitesCountDistinctEnum = "locate_unconnected"
	OrgSitesCountDistinctEnum_MESHENABLED         OrgSitesCountDistinctEnum = "mesh_enabled"
	OrgSitesCountDistinctEnum_NAME                OrgSitesCountDistinctEnum = "name"
	OrgSitesCountDistinctEnum_REMOTESYSLOGENABLED OrgSitesCountDistinctEnum = "remote_syslog_enabled"
	OrgSitesCountDistinctEnum_ROGUEENABLED        OrgSitesCountDistinctEnum = "rogue_enabled"
	OrgSitesCountDistinctEnum_RTSAENABLED         OrgSitesCountDistinctEnum = "rtsa_enabled"
	OrgSitesCountDistinctEnum_VNAENABLED          OrgSitesCountDistinctEnum = "vna_enabled"
	OrgSitesCountDistinctEnum_WIFIENABLED         OrgSitesCountDistinctEnum = "wifi_enabled"
)

// OrgTicketsCountDistinctEnum is a string enum.
// Distinct field used when counting organization tickets. enum: `status`, `type`
type OrgTicketsCountDistinctEnum string

const (
	OrgTicketsCountDistinctEnum_STATUS   OrgTicketsCountDistinctEnum = "status"
	OrgTicketsCountDistinctEnum_ENUMTYPE OrgTicketsCountDistinctEnum = "type"
)

// OrgTunnelCountDistinctEnum is a string enum.
// enum: `ap`, `auth_algo`, `encrypt_algo`, `ike_version`, `ip`, `last_event`, `mac`, `mxcluster_id`, `mxedge_id`, `node`, `peer_host`, `peer_ip`, `peer_mxedge_id`, `protocol`, `remote_ip`, `remote_port`, `site_id`, `state`, `tunnel_name`, `up`, `wxtunnel_id`
type OrgTunnelCountDistinctEnum string

const (
	OrgTunnelCountDistinctEnum_AP           OrgTunnelCountDistinctEnum = "ap"
	OrgTunnelCountDistinctEnum_AUTHALGO     OrgTunnelCountDistinctEnum = "auth_algo"
	OrgTunnelCountDistinctEnum_ENCRYPTALGO  OrgTunnelCountDistinctEnum = "encrypt_algo"
	OrgTunnelCountDistinctEnum_IKEVERSION   OrgTunnelCountDistinctEnum = "ike_version"
	OrgTunnelCountDistinctEnum_IP           OrgTunnelCountDistinctEnum = "ip"
	OrgTunnelCountDistinctEnum_LASTEVENT    OrgTunnelCountDistinctEnum = "last_event"
	OrgTunnelCountDistinctEnum_MAC          OrgTunnelCountDistinctEnum = "mac"
	OrgTunnelCountDistinctEnum_MXCLUSTERID  OrgTunnelCountDistinctEnum = "mxcluster_id"
	OrgTunnelCountDistinctEnum_MXEDGEID     OrgTunnelCountDistinctEnum = "mxedge_id"
	OrgTunnelCountDistinctEnum_NODE         OrgTunnelCountDistinctEnum = "node"
	OrgTunnelCountDistinctEnum_PEERHOST     OrgTunnelCountDistinctEnum = "peer_host"
	OrgTunnelCountDistinctEnum_PEERIP       OrgTunnelCountDistinctEnum = "peer_ip"
	OrgTunnelCountDistinctEnum_PEERMXEDGEID OrgTunnelCountDistinctEnum = "peer_mxedge_id"
	OrgTunnelCountDistinctEnum_PROTOCOL     OrgTunnelCountDistinctEnum = "protocol"
	OrgTunnelCountDistinctEnum_REMOTEIP     OrgTunnelCountDistinctEnum = "remote_ip"
	OrgTunnelCountDistinctEnum_REMOTEPORT   OrgTunnelCountDistinctEnum = "remote_port"
	OrgTunnelCountDistinctEnum_SITEID       OrgTunnelCountDistinctEnum = "site_id"
	OrgTunnelCountDistinctEnum_STATE        OrgTunnelCountDistinctEnum = "state"
	OrgTunnelCountDistinctEnum_TUNNELNAME   OrgTunnelCountDistinctEnum = "tunnel_name"
	OrgTunnelCountDistinctEnum_UP           OrgTunnelCountDistinctEnum = "up"
	OrgTunnelCountDistinctEnum_WXTUNNELID   OrgTunnelCountDistinctEnum = "wxtunnel_id"
)

// OrgTunnelTypeCountEnum is a string enum.
// Tunnel type used when counting organization tunnels. enum: `wan`, `wxtunnel`
type OrgTunnelTypeCountEnum string

const (
	OrgTunnelTypeCountEnum_WAN      OrgTunnelTypeCountEnum = "wan"
	OrgTunnelTypeCountEnum_WXTUNNEL OrgTunnelTypeCountEnum = "wxtunnel"
)

// OrgUiSettingsPurposeEnum is a string enum.
// UI surface or purpose for this databoard. enum: `marvisdashboard`
type OrgUiSettingsPurposeEnum string

const (
	OrgUiSettingsPurposeEnum_MARVISDASHBOARD OrgUiSettingsPurposeEnum = "marvisdashboard"
)

// OrgVarsCountDistinctEnum is a string enum.
// enum: `site_id`, `src`, `var`
type OrgVarsCountDistinctEnum string

const (
	OrgVarsCountDistinctEnum_SITEID  OrgVarsCountDistinctEnum = "site_id"
	OrgVarsCountDistinctEnum_SRC     OrgVarsCountDistinctEnum = "src"
	OrgVarsCountDistinctEnum_ENUMVAR OrgVarsCountDistinctEnum = "var"
)

// OrgWanClientsCountDistinctEnum is a string enum.
// enum: `hostname`, `ip`, `mac`, `mfg`, `network`
type OrgWanClientsCountDistinctEnum string

const (
	OrgWanClientsCountDistinctEnum_HOSTNAME OrgWanClientsCountDistinctEnum = "hostname"
	OrgWanClientsCountDistinctEnum_IP       OrgWanClientsCountDistinctEnum = "ip"
	OrgWanClientsCountDistinctEnum_MAC      OrgWanClientsCountDistinctEnum = "mac"
	OrgWanClientsCountDistinctEnum_MFG      OrgWanClientsCountDistinctEnum = "mfg"
	OrgWanClientsCountDistinctEnum_NETWORK  OrgWanClientsCountDistinctEnum = "network"
)

// OrgWanClientsEventsCountDistinctEnum is a string enum.
// enum: `hostname`, `ip`, `mac`, `mfg`, `type`
type OrgWanClientsEventsCountDistinctEnum string

const (
	OrgWanClientsEventsCountDistinctEnum_HOSTNAME OrgWanClientsEventsCountDistinctEnum = "hostname"
	OrgWanClientsEventsCountDistinctEnum_IP       OrgWanClientsEventsCountDistinctEnum = "ip"
	OrgWanClientsEventsCountDistinctEnum_MAC      OrgWanClientsEventsCountDistinctEnum = "mac"
	OrgWanClientsEventsCountDistinctEnum_MFG      OrgWanClientsEventsCountDistinctEnum = "mfg"
	OrgWanClientsEventsCountDistinctEnum_ENUMTYPE OrgWanClientsEventsCountDistinctEnum = "type"
)

// OrgWiredClientsCountDistinctEnum is a string enum.
// enum: `device_mac`, `mac`, `port_id`, `site_id`, `type`, `vlan`
type OrgWiredClientsCountDistinctEnum string

const (
	OrgWiredClientsCountDistinctEnum_DEVICEMAC OrgWiredClientsCountDistinctEnum = "device_mac"
	OrgWiredClientsCountDistinctEnum_MAC       OrgWiredClientsCountDistinctEnum = "mac"
	OrgWiredClientsCountDistinctEnum_PORTID    OrgWiredClientsCountDistinctEnum = "port_id"
	OrgWiredClientsCountDistinctEnum_SITEID    OrgWiredClientsCountDistinctEnum = "site_id"
	OrgWiredClientsCountDistinctEnum_ENUMTYPE  OrgWiredClientsCountDistinctEnum = "type"
	OrgWiredClientsCountDistinctEnum_VLAN      OrgWiredClientsCountDistinctEnum = "vlan"
)

// OspfAreaNetworkAuthTypeEnum is a string enum.
// auth type. enum: `md5`, `none`, `password`
type OspfAreaNetworkAuthTypeEnum string

const (
	OspfAreaNetworkAuthTypeEnum_MD5      OspfAreaNetworkAuthTypeEnum = "md5"
	OspfAreaNetworkAuthTypeEnum_NONE     OspfAreaNetworkAuthTypeEnum = "none"
	OspfAreaNetworkAuthTypeEnum_PASSWORD OspfAreaNetworkAuthTypeEnum = "password"
)

// OspfAreaNetworkInterfaceTypeEnum is a string enum.
// interface type (nbma = non-broadcast multi-access). enum: `broadcast`, `nbma`, `p2mp`, `p2p`
type OspfAreaNetworkInterfaceTypeEnum string

const (
	OspfAreaNetworkInterfaceTypeEnum_BROADCAST OspfAreaNetworkInterfaceTypeEnum = "broadcast"
	OspfAreaNetworkInterfaceTypeEnum_NBMA      OspfAreaNetworkInterfaceTypeEnum = "nbma"
	OspfAreaNetworkInterfaceTypeEnum_P2MP      OspfAreaNetworkInterfaceTypeEnum = "p2mp"
	OspfAreaNetworkInterfaceTypeEnum_P2P       OspfAreaNetworkInterfaceTypeEnum = "p2p"
)

// OspfAreaTypeEnum is a string enum.
// OSPF type. enum: `default`, `nssa`, `stub`
type OspfAreaTypeEnum string

const (
	OspfAreaTypeEnum_ENUMDEFAULT OspfAreaTypeEnum = "default"
	OspfAreaTypeEnum_NSSA        OspfAreaTypeEnum = "nssa"
	OspfAreaTypeEnum_STUB        OspfAreaTypeEnum = "stub"
)

// OspfPeerStatsCountDistinctEnum is a string enum.
// enum: `site_id`, `org_id`, `mac`, `peer_ip`, `port_id`, `state`, `vrf_name`
type OspfPeerStatsCountDistinctEnum string

const (
	OspfPeerStatsCountDistinctEnum_SITEID  OspfPeerStatsCountDistinctEnum = "site_id"
	OspfPeerStatsCountDistinctEnum_ORGID   OspfPeerStatsCountDistinctEnum = "org_id"
	OspfPeerStatsCountDistinctEnum_MAC     OspfPeerStatsCountDistinctEnum = "mac"
	OspfPeerStatsCountDistinctEnum_PEERIP  OspfPeerStatsCountDistinctEnum = "peer_ip"
	OspfPeerStatsCountDistinctEnum_PORTID  OspfPeerStatsCountDistinctEnum = "port_id"
	OspfPeerStatsCountDistinctEnum_STATE   OspfPeerStatsCountDistinctEnum = "state"
	OspfPeerStatsCountDistinctEnum_VRFNAME OspfPeerStatsCountDistinctEnum = "vrf_name"
)

// OtherDeviceUpdateOperationEnum is a string enum.
// The operation being performed. enum: `assign`, `unassign`
type OtherDeviceUpdateOperationEnum string

const (
	OtherDeviceUpdateOperationEnum_ASSIGN   OtherDeviceUpdateOperationEnum = "assign"
	OtherDeviceUpdateOperationEnum_UNASSIGN OtherDeviceUpdateOperationEnum = "unassign"
)

// PcapTypeEnum is a string enum.
// enum: `client`, `gateway`, `new_assoc`, `radiotap`, `radiotap,wired`, `wired`, `wireless`
type PcapTypeEnum string

const (
	PcapTypeEnum_CLIENT            PcapTypeEnum = "client"
	PcapTypeEnum_GATEWAY           PcapTypeEnum = "gateway"
	PcapTypeEnum_NEWASSOC          PcapTypeEnum = "new_assoc"
	PcapTypeEnum_RADIOTAP          PcapTypeEnum = "radiotap"
	PcapTypeEnum_ENUMRADIOTAPWIRED PcapTypeEnum = "radiotap,wired"
	PcapTypeEnum_WIRED             PcapTypeEnum = "wired"
	PcapTypeEnum_WIRELESS          PcapTypeEnum = "wireless"
)

// PoePriorityEnum is a string enum.
// PoE priority. enum: `low`, `high`
type PoePriorityEnum string

const (
	PoePriorityEnum_LOW  PoePriorityEnum = "low"
	PoePriorityEnum_HIGH PoePriorityEnum = "high"
)

// PortAuthStateEnum is a string enum.
// Port authentication state. enum: `""`, `authenticated`, `authenticating`, `held`, `init`
type PortAuthStateEnum string

const (
	PortAuthStateEnum_AUTHENTICATED  PortAuthStateEnum = "authenticated"
	PortAuthStateEnum_AUTHENTICATING PortAuthStateEnum = "authenticating"
	PortAuthStateEnum_HELD           PortAuthStateEnum = "held"
	PortAuthStateEnum_INIT           PortAuthStateEnum = "init"
)

// PortStpRoleEnum is a string enum.
// Spanning Tree Protocol role for the port. enum: `""`, `alternate`, `backup`, `designated`, `disabled`, `root`, `root-prevented`
type PortStpRoleEnum string

const (
	PortStpRoleEnum_ALTERNATE     PortStpRoleEnum = "alternate"
	PortStpRoleEnum_BACKUP        PortStpRoleEnum = "backup"
	PortStpRoleEnum_DESIGNATED    PortStpRoleEnum = "designated"
	PortStpRoleEnum_DISABLED      PortStpRoleEnum = "disabled"
	PortStpRoleEnum_ROOT          PortStpRoleEnum = "root"
	PortStpRoleEnum_ROOTPREVENTED PortStpRoleEnum = "root-prevented"
)

// PortStpStateEnum is a string enum.
// Spanning Tree Protocol state for the port. enum: `""`, `blocking`, `disabled`, `forwarding`, `learning`, `listening`
type PortStpStateEnum string

const (
	PortStpStateEnum_BLOCKING   PortStpStateEnum = "blocking"
	PortStpStateEnum_DISABLED   PortStpStateEnum = "disabled"
	PortStpStateEnum_FORWARDING PortStpStateEnum = "forwarding"
	PortStpStateEnum_LEARNING   PortStpStateEnum = "learning"
	PortStpStateEnum_LISTENING  PortStpStateEnum = "listening"
)

// PortalTemplateAlignmentEnum is a string enum.
// defines alignment on portal. enum: `center`, `left`, `right`
type PortalTemplateAlignmentEnum string

const (
	PortalTemplateAlignmentEnum_CENTER PortalTemplateAlignmentEnum = "center"
	PortalTemplateAlignmentEnum_LEFT   PortalTemplateAlignmentEnum = "left"
	PortalTemplateAlignmentEnum_RIGHT  PortalTemplateAlignmentEnum = "right"
)

// PrivilegeMspRoleEnum is a string enum.
// access permissions. enum: `admin`, `helpdesk`, `installer`, `read`, `write`
type PrivilegeMspRoleEnum string

const (
	PrivilegeMspRoleEnum_ADMIN     PrivilegeMspRoleEnum = "admin"
	PrivilegeMspRoleEnum_HELPDESK  PrivilegeMspRoleEnum = "helpdesk"
	PrivilegeMspRoleEnum_INSTALLER PrivilegeMspRoleEnum = "installer"
	PrivilegeMspRoleEnum_READ      PrivilegeMspRoleEnum = "read"
	PrivilegeMspRoleEnum_WRITE     PrivilegeMspRoleEnum = "write"
)

// PrivilegeMspScopeEnum is a string enum.
// enum: `msp`, `org`, `orggroup`
type PrivilegeMspScopeEnum string

const (
	PrivilegeMspScopeEnum_MSP      PrivilegeMspScopeEnum = "msp"
	PrivilegeMspScopeEnum_ORG      PrivilegeMspScopeEnum = "org"
	PrivilegeMspScopeEnum_ORGGROUP PrivilegeMspScopeEnum = "orggroup"
)

// PrivilegeOrgRoleEnum is a string enum.
// access permissions. enum: `admin`, `helpdesk`, `installer`, `read`, `write`
type PrivilegeOrgRoleEnum string

const (
	PrivilegeOrgRoleEnum_ADMIN     PrivilegeOrgRoleEnum = "admin"
	PrivilegeOrgRoleEnum_HELPDESK  PrivilegeOrgRoleEnum = "helpdesk"
	PrivilegeOrgRoleEnum_INSTALLER PrivilegeOrgRoleEnum = "installer"
	PrivilegeOrgRoleEnum_READ      PrivilegeOrgRoleEnum = "read"
	PrivilegeOrgRoleEnum_WRITE     PrivilegeOrgRoleEnum = "write"
)

// PrivilegeOrgScopeEnum is a string enum.
// enum: `org`, `site`, `sitegroup`, `orgsites`
type PrivilegeOrgScopeEnum string

const (
	PrivilegeOrgScopeEnum_ORG       PrivilegeOrgScopeEnum = "org"
	PrivilegeOrgScopeEnum_SITE      PrivilegeOrgScopeEnum = "site"
	PrivilegeOrgScopeEnum_SITEGROUP PrivilegeOrgScopeEnum = "sitegroup"
	PrivilegeOrgScopeEnum_ORGSITES  PrivilegeOrgScopeEnum = "orgsites"
)

// ProtectReAllowedServiceEnum is a string enum.
// Services allowed through protect-RE filters. enum: `icmp`, `ssh`
type ProtectReAllowedServiceEnum string

const (
	ProtectReAllowedServiceEnum_ICMP ProtectReAllowedServiceEnum = "icmp"
	ProtectReAllowedServiceEnum_SSH  ProtectReAllowedServiceEnum = "ssh"
)

// ProtectReCustomProtocolEnum is a string enum.
// enum: `any`, `icmp`, `tcp`, `udp`
type ProtectReCustomProtocolEnum string

const (
	ProtectReCustomProtocolEnum_ANY  ProtectReCustomProtocolEnum = "any"
	ProtectReCustomProtocolEnum_ICMP ProtectReCustomProtocolEnum = "icmp"
	ProtectReCustomProtocolEnum_TCP  ProtectReCustomProtocolEnum = "tcp"
	ProtectReCustomProtocolEnum_UDP  ProtectReCustomProtocolEnum = "udp"
)

// PskPortalAuthEnum is a string enum.
// Portal access method for guest authentication, either `sponsor` or `sso`. enum: `sponsor`, `sso`
type PskPortalAuthEnum string

const (
	PskPortalAuthEnum_SPONSOR PskPortalAuthEnum = "sponsor"
	PskPortalAuthEnum_SSO     PskPortalAuthEnum = "sso"
)

// PskPortalSsoIdpSignAlgoEnum is a string enum.
// Signing algorithm for SAML Assertion. enum: `sha1`, `sha256`, `sha384`, `sha512`. enum: `sha1`, `sha256`, `sha384`, `sha512`
type PskPortalSsoIdpSignAlgoEnum string

const (
	PskPortalSsoIdpSignAlgoEnum_SHA1   PskPortalSsoIdpSignAlgoEnum = "sha1"
	PskPortalSsoIdpSignAlgoEnum_SHA256 PskPortalSsoIdpSignAlgoEnum = "sha256"
	PskPortalSsoIdpSignAlgoEnum_SHA384 PskPortalSsoIdpSignAlgoEnum = "sha384"
	PskPortalSsoIdpSignAlgoEnum_SHA512 PskPortalSsoIdpSignAlgoEnum = "sha512"
)

// PskPortalTypeEnum is a string enum.
// for personal psk portal. enum: `admin`, `byod`
type PskPortalTypeEnum string

const (
	PskPortalTypeEnum_ADMIN PskPortalTypeEnum = "admin"
	PskPortalTypeEnum_BYOD  PskPortalTypeEnum = "byod"
)

// PskUsageEnum is a string enum.
// enum: `macs`, `multi`, `single`, `usermac_labels`
type PskUsageEnum string

const (
	PskUsageEnum_MACS          PskUsageEnum = "macs"
	PskUsageEnum_MULTI         PskUsageEnum = "multi"
	PskUsageEnum_SINGLE        PskUsageEnum = "single"
	PskUsageEnum_USERMACLABELS PskUsageEnum = "usermac_labels"
)

// RadioBand24UsageEnum is a string enum.
// enum: `24`, `5`, `6`, `auto`
type RadioBand24UsageEnum string

const (
	RadioBand24UsageEnum_ENUM24 RadioBand24UsageEnum = "24"
	RadioBand24UsageEnum_ENUM5  RadioBand24UsageEnum = "5"
	RadioBand24UsageEnum_ENUM6  RadioBand24UsageEnum = "6"
	RadioBand24UsageEnum_AUTO   RadioBand24UsageEnum = "auto"
)

// RadioBandAntennaBeamPatternEnum is a string enum.
// enum: `narrow`, `medium`, `wide`
type RadioBandAntennaBeamPatternEnum string

const (
	RadioBandAntennaBeamPatternEnum_NARROW RadioBandAntennaBeamPatternEnum = "narrow"
	RadioBandAntennaBeamPatternEnum_MEDIUM RadioBandAntennaBeamPatternEnum = "medium"
	RadioBandAntennaBeamPatternEnum_WIDE   RadioBandAntennaBeamPatternEnum = "wide"
)

// RadioBandAntennaModeEnum is a string enum.
// enum: `1x1`, `1x4`, `2x2`, `3x3`, `4x4`, `default`
type RadioBandAntennaModeEnum string

const (
	RadioBandAntennaModeEnum_ENUM1X1     RadioBandAntennaModeEnum = "1x1"
	RadioBandAntennaModeEnum_ENUM1X4     RadioBandAntennaModeEnum = "1x4"
	RadioBandAntennaModeEnum_ENUM2X2     RadioBandAntennaModeEnum = "2x2"
	RadioBandAntennaModeEnum_ENUM3X3     RadioBandAntennaModeEnum = "3x3"
	RadioBandAntennaModeEnum_ENUM4X4     RadioBandAntennaModeEnum = "4x4"
	RadioBandAntennaModeEnum_ENUMDEFAULT RadioBandAntennaModeEnum = "default"
)

// RadioBandPreambleEnum is a string enum.
// enum: `auto`, `long`, `short`
type RadioBandPreambleEnum string

const (
	RadioBandPreambleEnum_AUTO  RadioBandPreambleEnum = "auto"
	RadioBandPreambleEnum_LONG  RadioBandPreambleEnum = "long"
	RadioBandPreambleEnum_SHORT RadioBandPreambleEnum = "short"
)

// RadiusKeywrapFormatEnum is a string enum.
// Encoding format for RADIUS keywrap KEK and MACK values. enum: `ascii`, `hex`
type RadiusKeywrapFormatEnum string

const (
	RadiusKeywrapFormatEnum_ASCII RadiusKeywrapFormatEnum = "ascii"
	RadiusKeywrapFormatEnum_HEX   RadiusKeywrapFormatEnum = "hex"
)

// RandomMacEnum is a string enum.
// Whether the client is using randomized MAC address or not. enum: `true`, `false`
type RandomMacEnum string

const (
	RandomMacEnum_TRUE  RandomMacEnum = "true"
	RandomMacEnum_FALSE RandomMacEnum = "false"
)

// RecaptchaFlavorEnum is a string enum.
// CAPTCHA provider flavor. enum: `google`, `hcaptcha`
type RecaptchaFlavorEnum string

const (
	RecaptchaFlavorEnum_GOOGLE   RecaptchaFlavorEnum = "google"
	RecaptchaFlavorEnum_HCAPTCHA RecaptchaFlavorEnum = "hcaptcha"
)

// RemoteSyslogFacilityEnum is a string enum.
// enum: `any`, `authorization`, `change-log`, `config`, `conflict-log`, `daemon`, `dfc`, `external`, `firewall`, `ftp`, `interactive-commands`, `kernel`, `ntp`, `pfe`, `security`, `user`
type RemoteSyslogFacilityEnum string

const (
	RemoteSyslogFacilityEnum_ANY                 RemoteSyslogFacilityEnum = "any"
	RemoteSyslogFacilityEnum_AUTHORIZATION       RemoteSyslogFacilityEnum = "authorization"
	RemoteSyslogFacilityEnum_CHANGELOG           RemoteSyslogFacilityEnum = "change-log"
	RemoteSyslogFacilityEnum_CONFIG              RemoteSyslogFacilityEnum = "config"
	RemoteSyslogFacilityEnum_CONFLICTLOG         RemoteSyslogFacilityEnum = "conflict-log"
	RemoteSyslogFacilityEnum_DAEMON              RemoteSyslogFacilityEnum = "daemon"
	RemoteSyslogFacilityEnum_DFC                 RemoteSyslogFacilityEnum = "dfc"
	RemoteSyslogFacilityEnum_EXTERNAL            RemoteSyslogFacilityEnum = "external"
	RemoteSyslogFacilityEnum_FIREWALL            RemoteSyslogFacilityEnum = "firewall"
	RemoteSyslogFacilityEnum_FTP                 RemoteSyslogFacilityEnum = "ftp"
	RemoteSyslogFacilityEnum_INTERACTIVECOMMANDS RemoteSyslogFacilityEnum = "interactive-commands"
	RemoteSyslogFacilityEnum_KERNEL              RemoteSyslogFacilityEnum = "kernel"
	RemoteSyslogFacilityEnum_NTP                 RemoteSyslogFacilityEnum = "ntp"
	RemoteSyslogFacilityEnum_PFE                 RemoteSyslogFacilityEnum = "pfe"
	RemoteSyslogFacilityEnum_SECURITY            RemoteSyslogFacilityEnum = "security"
	RemoteSyslogFacilityEnum_USER                RemoteSyslogFacilityEnum = "user"
)

// RemoteSyslogServerProtocolEnum is a string enum.
// Transport protocol used for this remote syslog server. enum: `tcp`, `udp`
type RemoteSyslogServerProtocolEnum string

const (
	RemoteSyslogServerProtocolEnum_TCP RemoteSyslogServerProtocolEnum = "tcp"
	RemoteSyslogServerProtocolEnum_UDP RemoteSyslogServerProtocolEnum = "udp"
)

// RemoteSyslogSeverityEnum is a string enum.
// enum: `alert`, `any`, `critical`, `emergency`, `error`, `info`, `notice`, `warning`
type RemoteSyslogSeverityEnum string

const (
	RemoteSyslogSeverityEnum_ALERT     RemoteSyslogSeverityEnum = "alert"
	RemoteSyslogSeverityEnum_ANY       RemoteSyslogSeverityEnum = "any"
	RemoteSyslogSeverityEnum_CRITICAL  RemoteSyslogSeverityEnum = "critical"
	RemoteSyslogSeverityEnum_EMERGENCY RemoteSyslogSeverityEnum = "emergency"
	RemoteSyslogSeverityEnum_ENUMERROR RemoteSyslogSeverityEnum = "error"
	RemoteSyslogSeverityEnum_INFO      RemoteSyslogSeverityEnum = "info"
	RemoteSyslogSeverityEnum_NOTICE    RemoteSyslogSeverityEnum = "notice"
	RemoteSyslogSeverityEnum_WARNING   RemoteSyslogSeverityEnum = "warning"
)

// RemoteSyslogTimeFormatEnum is a string enum.
// enum: `millisecond`, `year`, `year millisecond`
type RemoteSyslogTimeFormatEnum string

const (
	RemoteSyslogTimeFormatEnum_MILLISECOND         RemoteSyslogTimeFormatEnum = "millisecond"
	RemoteSyslogTimeFormatEnum_YEAR                RemoteSyslogTimeFormatEnum = "year"
	RemoteSyslogTimeFormatEnum_ENUMYEARMILLISECOND RemoteSyslogTimeFormatEnum = "year millisecond"
)

// ResolutionEnum is a string enum.
// Location resolution mode for map or placement calculations. enum: `default`, `fine`
type ResolutionEnum string

const (
	ResolutionEnum_ENUMDEFAULT ResolutionEnum = "default"
	ResolutionEnum_FINE        ResolutionEnum = "fine"
)

// ResponseAsyncLicenseStatusEnum is a string enum.
// Processing state for an asynchronous license claim. enum: `prepared`, `ongoing`, `done`
type ResponseAsyncLicenseStatusEnum string

const (
	ResponseAsyncLicenseStatusEnum_PREPARED ResponseAsyncLicenseStatusEnum = "prepared"
	ResponseAsyncLicenseStatusEnum_ONGOING  ResponseAsyncLicenseStatusEnum = "ongoing"
	ResponseAsyncLicenseStatusEnum_DONE     ResponseAsyncLicenseStatusEnum = "done"
)

// ResponseAutoMapAssignmentInfoStatusEnum is a string enum.
// The status of auto map assignment for a given site. enum:
// * `not_started`: Auto map assignment has not been requested
// * `in_progress`: Auto map assignment is currently processing
// * `completed`: The auto map assignment process has completed
// * `error`: There was an error in the auto map assignment process
type ResponseAutoMapAssignmentInfoStatusEnum string

const (
	ResponseAutoMapAssignmentInfoStatusEnum_NOTSTARTED ResponseAutoMapAssignmentInfoStatusEnum = "not_started"
	ResponseAutoMapAssignmentInfoStatusEnum_INPROGRESS ResponseAutoMapAssignmentInfoStatusEnum = "in_progress"
	ResponseAutoMapAssignmentInfoStatusEnum_COMPLETED  ResponseAutoMapAssignmentInfoStatusEnum = "completed"
	ResponseAutoMapAssignmentInfoStatusEnum_ENUMERROR  ResponseAutoMapAssignmentInfoStatusEnum = "error"
)

// ResponseAutoOrientationInfoStatusEnum is a string enum.
// The status of auto orient for a given map. enum:
// * `pending`: Auto orient has not been requested for this map
// * `inprogress`: Auto orient is currently processing
// * `done`: The auto orient process has completed
// * `error`: There was an error in the auto orient process
type ResponseAutoOrientationInfoStatusEnum string

const (
	ResponseAutoOrientationInfoStatusEnum_PENDING    ResponseAutoOrientationInfoStatusEnum = "pending"
	ResponseAutoOrientationInfoStatusEnum_INPROGRESS ResponseAutoOrientationInfoStatusEnum = "inprogress"
	ResponseAutoOrientationInfoStatusEnum_DONE       ResponseAutoOrientationInfoStatusEnum = "done"
	ResponseAutoOrientationInfoStatusEnum_ENUMERROR  ResponseAutoOrientationInfoStatusEnum = "error"
)

// ResponseAutoZoneStatusEnum is a string enum.
// Status of auto-zone generation for a map. enum: `in_progress`, `awaiting_review`, `not_started`, `error`. `not_started` means the service has not run or results were cleared, `in_progress` means generation is active, `awaiting_review` means suggested zones are ready for review, and `error` means generation failed
type ResponseAutoZoneStatusEnum string

const (
	ResponseAutoZoneStatusEnum_INPROGRESS     ResponseAutoZoneStatusEnum = "in_progress"
	ResponseAutoZoneStatusEnum_AWAITINGREVIEW ResponseAutoZoneStatusEnum = "awaiting_review"
	ResponseAutoZoneStatusEnum_NOTSTARTED     ResponseAutoZoneStatusEnum = "not_started"
	ResponseAutoZoneStatusEnum_ENUMERROR      ResponseAutoZoneStatusEnum = "error"
)

// ResponseMapImportApActionEnum is a string enum.
// enum: `assigned-named-placed`, `assigned-placed`, `ignored`, `named-placed`, `placed`
type ResponseMapImportApActionEnum string

const (
	ResponseMapImportApActionEnum_ASSIGNEDNAMEDPLACED ResponseMapImportApActionEnum = "assigned-named-placed"
	ResponseMapImportApActionEnum_ASSIGNEDPLACED      ResponseMapImportApActionEnum = "assigned-placed"
	ResponseMapImportApActionEnum_IGNORED             ResponseMapImportApActionEnum = "ignored"
	ResponseMapImportApActionEnum_NAMEDPLACED         ResponseMapImportApActionEnum = "named-placed"
	ResponseMapImportApActionEnum_PLACED              ResponseMapImportApActionEnum = "placed"
)

// ResponseOrgInventoryChangeOpEnum is a string enum.
// enum: `assign`, `delete`, `downgrade_to_jsi`, `unassign`, `upgrade_to_mist`
type ResponseOrgInventoryChangeOpEnum string

const (
	ResponseOrgInventoryChangeOpEnum_ASSIGN         ResponseOrgInventoryChangeOpEnum = "assign"
	ResponseOrgInventoryChangeOpEnum_DELETE         ResponseOrgInventoryChangeOpEnum = "delete"
	ResponseOrgInventoryChangeOpEnum_DOWNGRADETOJSI ResponseOrgInventoryChangeOpEnum = "downgrade_to_jsi"
	ResponseOrgInventoryChangeOpEnum_UNASSIGN       ResponseOrgInventoryChangeOpEnum = "unassign"
	ResponseOrgInventoryChangeOpEnum_UPGRADETOMIST  ResponseOrgInventoryChangeOpEnum = "upgrade_to_mist"
)

// RfClientTypeEnum is a string enum.
// enum: `asset`, `client`, `sdkclient`
type RfClientTypeEnum string

const (
	RfClientTypeEnum_ASSET     RfClientTypeEnum = "asset"
	RfClientTypeEnum_CLIENT    RfClientTypeEnum = "client"
	RfClientTypeEnum_SDKCLIENT RfClientTypeEnum = "sdkclient"
)

// RogueTypeEnum is a string enum.
// enum: `honeypot`, `lan`, `others`, `spoof`
type RogueTypeEnum string

const (
	RogueTypeEnum_HONEYPOT RogueTypeEnum = "honeypot"
	RogueTypeEnum_LAN      RogueTypeEnum = "lan"
	RogueTypeEnum_OTHERS   RogueTypeEnum = "others"
	RogueTypeEnum_SPOOF    RogueTypeEnum = "spoof"
)

// RrmEventPreBandwidthEnum is a int enum.
// (previously) channel width for the band , 0 means no previously available. enum: `0`, `20`, `40`, `80`, `160`
type RrmEventPreBandwidthEnum int

const (
	RrmEventPreBandwidthEnum_ENUM0   RrmEventPreBandwidthEnum = 0
	RrmEventPreBandwidthEnum_ENUM20  RrmEventPreBandwidthEnum = 20
	RrmEventPreBandwidthEnum_ENUM40  RrmEventPreBandwidthEnum = 40
	RrmEventPreBandwidthEnum_ENUM80  RrmEventPreBandwidthEnum = 80
	RrmEventPreBandwidthEnum_ENUM160 RrmEventPreBandwidthEnum = 160
)

// RrmEventTypeEnum is a string enum.
// enum: `interference-ap-co-channel`, `interference-ap-non-wifi`, `neighbor-ap-down`, `neighbor-ap-recovered`, `radar-detected`, `rrm-radar`, `scheduled-site_rrm`, `triggered-site_rrm`
type RrmEventTypeEnum string

const (
	RrmEventTypeEnum_INTERFERENCEAPCOCHANNEL RrmEventTypeEnum = "interference-ap-co-channel"
	RrmEventTypeEnum_INTERFERENCEAPNONWIFI   RrmEventTypeEnum = "interference-ap-non-wifi"
	RrmEventTypeEnum_NEIGHBORAPDOWN          RrmEventTypeEnum = "neighbor-ap-down"
	RrmEventTypeEnum_NEIGHBORAPRECOVERED     RrmEventTypeEnum = "neighbor-ap-recovered"
	RrmEventTypeEnum_RADARDETECTED           RrmEventTypeEnum = "radar-detected"
	RrmEventTypeEnum_RRMRADAR                RrmEventTypeEnum = "rrm-radar"
	RrmEventTypeEnum_SCHEDULEDSITERRM        RrmEventTypeEnum = "scheduled-site_rrm"
	RrmEventTypeEnum_TRIGGEREDSITERRM        RrmEventTypeEnum = "triggered-site_rrm"
)

// RrmStatusEnum is a string enum.
// enum: `ready`, `unknown`, `updating`
type RrmStatusEnum string

const (
	RrmStatusEnum_READY    RrmStatusEnum = "ready"
	RrmStatusEnum_UNKNOWN  RrmStatusEnum = "unknown"
	RrmStatusEnum_UPDATING RrmStatusEnum = "updating"
)

// ScanDataItemBandEnum is a string enum.
// 5GHz or 2.4GHz band, associated with the BSSID scanned. enum: `2.4`, `5`
type ScanDataItemBandEnum string

const (
	ScanDataItemBandEnum_ENUM24 ScanDataItemBandEnum = "2.4"
	ScanDataItemBandEnum_ENUM5  ScanDataItemBandEnum = "5"
)

// ScepEventTypeEnum is a string enum.
// enum: `SCEP_PKI_OPERATION_FAILURE`, `SCEP_PKI_OPERATION_SUCCESS`
type ScepEventTypeEnum string

const (
	ScepEventTypeEnum_SCEPPKIOPERATIONFAILURE ScepEventTypeEnum = "SCEP_PKI_OPERATION_FAILURE"
	ScepEventTypeEnum_SCEPPKIOPERATIONSUCCESS ScepEventTypeEnum = "SCEP_PKI_OPERATION_SUCCESS"
)

// SearchOrgDevicesMxtunnelStatusEnum is a string enum.
// Mist Tunnel status filter for organization device search. enum: `down`, `up`
type SearchOrgDevicesMxtunnelStatusEnum string

const (
	SearchOrgDevicesMxtunnelStatusEnum_DOWN SearchOrgDevicesMxtunnelStatusEnum = "down"
	SearchOrgDevicesMxtunnelStatusEnum_UP   SearchOrgDevicesMxtunnelStatusEnum = "up"
)

// SearchOrgSwOrGwPortsTypeEnum is a string enum.
// enum: `switch`, `gateway`, `all`
type SearchOrgSwOrGwPortsTypeEnum string

const (
	SearchOrgSwOrGwPortsTypeEnum_ENUMSWITCH SearchOrgSwOrGwPortsTypeEnum = "switch"
	SearchOrgSwOrGwPortsTypeEnum_GATEWAY    SearchOrgSwOrGwPortsTypeEnum = "gateway"
	SearchOrgSwOrGwPortsTypeEnum_ALL        SearchOrgSwOrGwPortsTypeEnum = "all"
)

// SearchSiteDevicesDescSortEnum is a string enum.
// enum: `mac`, `model`, `sku`, `timestamp`
type SearchSiteDevicesDescSortEnum string

const (
	SearchSiteDevicesDescSortEnum_MAC       SearchSiteDevicesDescSortEnum = "mac"
	SearchSiteDevicesDescSortEnum_MODEL     SearchSiteDevicesDescSortEnum = "model"
	SearchSiteDevicesDescSortEnum_SKU       SearchSiteDevicesDescSortEnum = "sku"
	SearchSiteDevicesDescSortEnum_TIMESTAMP SearchSiteDevicesDescSortEnum = "timestamp"
)

// SearchSiteDevicesMxtunnelStatusEnum is a string enum.
// Mist Tunnel status filter for site device search. enum: `down`, `up`
type SearchSiteDevicesMxtunnelStatusEnum string

const (
	SearchSiteDevicesMxtunnelStatusEnum_DOWN SearchSiteDevicesMxtunnelStatusEnum = "down"
	SearchSiteDevicesMxtunnelStatusEnum_UP   SearchSiteDevicesMxtunnelStatusEnum = "up"
)

// SearchSiteDevicesSortEnum is a string enum.
// enum: `mac`, `model`, `sku`, `timestamp`
type SearchSiteDevicesSortEnum string

const (
	SearchSiteDevicesSortEnum_MAC       SearchSiteDevicesSortEnum = "mac"
	SearchSiteDevicesSortEnum_MODEL     SearchSiteDevicesSortEnum = "model"
	SearchSiteDevicesSortEnum_SKU       SearchSiteDevicesSortEnum = "sku"
	SearchSiteDevicesSortEnum_TIMESTAMP SearchSiteDevicesSortEnum = "timestamp"
)

// SecintelProfileProfileActionEnum is a string enum.
// enum: `default`, `standard`, `strict`
type SecintelProfileProfileActionEnum string

const (
	SecintelProfileProfileActionEnum_ENUMDEFAULT SecintelProfileProfileActionEnum = "default"
	SecintelProfileProfileActionEnum_STANDARD    SecintelProfileProfileActionEnum = "standard"
	SecintelProfileProfileActionEnum_STRICT      SecintelProfileProfileActionEnum = "strict"
)

// SecintelProfileProfileCategoryEnum is a string enum.
// enum: `CC`, `IH` (Infected Host), `DNS`
type SecintelProfileProfileCategoryEnum string

const (
	SecintelProfileProfileCategoryEnum_CC  SecintelProfileProfileCategoryEnum = "CC"
	SecintelProfileProfileCategoryEnum_DNS SecintelProfileProfileCategoryEnum = "DNS"
	SecintelProfileProfileCategoryEnum_IH  SecintelProfileProfileCategoryEnum = "IH"
)

// ServiceFailoverPolicyEnum is a string enum.
// enum: `non_revertible`, `none`, `revertible`
type ServiceFailoverPolicyEnum string

const (
	ServiceFailoverPolicyEnum_NONREVERTIBLE ServiceFailoverPolicyEnum = "non_revertible"
	ServiceFailoverPolicyEnum_NONE          ServiceFailoverPolicyEnum = "none"
	ServiceFailoverPolicyEnum_REVERTIBLE    ServiceFailoverPolicyEnum = "revertible"
)

// ServicePolicyAamwProfileEnum is a string enum.
// enum: `docsonly`, `executables`, `standard`
type ServicePolicyAamwProfileEnum string

const (
	ServicePolicyAamwProfileEnum_DOCSONLY    ServicePolicyAamwProfileEnum = "docsonly"
	ServicePolicyAamwProfileEnum_EXECUTABLES ServicePolicyAamwProfileEnum = "executables"
	ServicePolicyAamwProfileEnum_STANDARD    ServicePolicyAamwProfileEnum = "standard"
)

// ServicePolicyEwfRuleProfileEnum is a string enum.
// enum: `critical`, `standard`, `strict`
type ServicePolicyEwfRuleProfileEnum string

const (
	ServicePolicyEwfRuleProfileEnum_CRITICAL ServicePolicyEwfRuleProfileEnum = "critical"
	ServicePolicyEwfRuleProfileEnum_STANDARD ServicePolicyEwfRuleProfileEnum = "standard"
	ServicePolicyEwfRuleProfileEnum_STRICT   ServicePolicyEwfRuleProfileEnum = "strict"
)

// ServicePolicySecintelProfileEnum is a string enum.
// enum: `default`, `standard`, `strict`
type ServicePolicySecintelProfileEnum string

const (
	ServicePolicySecintelProfileEnum_ENUMDEFAULT ServicePolicySecintelProfileEnum = "default"
	ServicePolicySecintelProfileEnum_STANDARD    ServicePolicySecintelProfileEnum = "standard"
	ServicePolicySecintelProfileEnum_STRICT      ServicePolicySecintelProfileEnum = "strict"
)

// ServicePolicySkyatpDnsDgaDetectionProfileEnum is a string enum.
// enum: `default`, `standard`, `strict`
type ServicePolicySkyatpDnsDgaDetectionProfileEnum string

const (
	ServicePolicySkyatpDnsDgaDetectionProfileEnum_ENUMDEFAULT ServicePolicySkyatpDnsDgaDetectionProfileEnum = "default"
	ServicePolicySkyatpDnsDgaDetectionProfileEnum_STANDARD    ServicePolicySkyatpDnsDgaDetectionProfileEnum = "standard"
	ServicePolicySkyatpDnsDgaDetectionProfileEnum_STRICT      ServicePolicySkyatpDnsDgaDetectionProfileEnum = "strict"
)

// ServicePolicySkyatpDnsTunnelDetectionProfileEnum is a string enum.
// enum: `default`, `standard`, `strict`
type ServicePolicySkyatpDnsTunnelDetectionProfileEnum string

const (
	ServicePolicySkyatpDnsTunnelDetectionProfileEnum_ENUMDEFAULT ServicePolicySkyatpDnsTunnelDetectionProfileEnum = "default"
	ServicePolicySkyatpDnsTunnelDetectionProfileEnum_STANDARD    ServicePolicySkyatpDnsTunnelDetectionProfileEnum = "standard"
	ServicePolicySkyatpDnsTunnelDetectionProfileEnum_STRICT      ServicePolicySkyatpDnsTunnelDetectionProfileEnum = "strict"
)

// ServicePolicySkyatpHttpInspectionProfileEnum is a string enum.
// Sky ATP HTTP inspection profile to apply. enum: `standard`, `strict`
type ServicePolicySkyatpHttpInspectionProfileEnum string

const (
	ServicePolicySkyatpHttpInspectionProfileEnum_STANDARD ServicePolicySkyatpHttpInspectionProfileEnum = "standard"
	ServicePolicySkyatpHttpInspectionProfileEnum_STRICT   ServicePolicySkyatpHttpInspectionProfileEnum = "strict"
)

// ServiceTrafficClassEnum is a string enum.
// when `traffic_type`==`custom`. enum: `best_effort`, `high`, `low`, `medium`
type ServiceTrafficClassEnum string

const (
	ServiceTrafficClassEnum_BESTEFFORT ServiceTrafficClassEnum = "best_effort"
	ServiceTrafficClassEnum_HIGH       ServiceTrafficClassEnum = "high"
	ServiceTrafficClassEnum_LOW        ServiceTrafficClassEnum = "low"
	ServiceTrafficClassEnum_MEDIUM     ServiceTrafficClassEnum = "medium"
)

// ServiceTypeEnum is a string enum.
// enum: `app_categories`, `apps`, `custom`, `urls`
type ServiceTypeEnum string

const (
	ServiceTypeEnum_APPCATEGORIES ServiceTypeEnum = "app_categories"
	ServiceTypeEnum_APPS          ServiceTypeEnum = "apps"
	ServiceTypeEnum_CUSTOM        ServiceTypeEnum = "custom"
	ServiceTypeEnum_URLS          ServiceTypeEnum = "urls"
)

// SiteAppsCountDistinctEnum is a string enum.
// enum: `ap`, `app`, `category`, `device_mac`, `port_id`, `service`, `src_ip`, `ssid`, `wcid`, `wlan_id app`
type SiteAppsCountDistinctEnum string

const (
	SiteAppsCountDistinctEnum_AP            SiteAppsCountDistinctEnum = "ap"
	SiteAppsCountDistinctEnum_APP           SiteAppsCountDistinctEnum = "app"
	SiteAppsCountDistinctEnum_CATEGORY      SiteAppsCountDistinctEnum = "category"
	SiteAppsCountDistinctEnum_DEVICEMAC     SiteAppsCountDistinctEnum = "device_mac"
	SiteAppsCountDistinctEnum_PORTID        SiteAppsCountDistinctEnum = "port_id"
	SiteAppsCountDistinctEnum_SERVICE       SiteAppsCountDistinctEnum = "service"
	SiteAppsCountDistinctEnum_SRCIP         SiteAppsCountDistinctEnum = "src_ip"
	SiteAppsCountDistinctEnum_SSID          SiteAppsCountDistinctEnum = "ssid"
	SiteAppsCountDistinctEnum_WCID          SiteAppsCountDistinctEnum = "wcid"
	SiteAppsCountDistinctEnum_ENUMWLANIDAPP SiteAppsCountDistinctEnum = "wlan_id app"
)

// SiteAssetsCountDistinctEnum is a string enum.
// enum: `altbeacon_major`, `altbeacon_minor`, `altbeacon_uuid`, `by`, `device_name`, `eddystone_uid_instance`, `eddystone_uid_namespace`, `eddystone_url`, `ibeacon_major`, `ibeacon_minor`, `ibeacon_uuid`, `mac`, `map_id`, `name`, `site_id`
type SiteAssetsCountDistinctEnum string

const (
	SiteAssetsCountDistinctEnum_ALTBEACONMAJOR        SiteAssetsCountDistinctEnum = "altbeacon_major"
	SiteAssetsCountDistinctEnum_ALTBEACONMINOR        SiteAssetsCountDistinctEnum = "altbeacon_minor"
	SiteAssetsCountDistinctEnum_ALTBEACONUUID         SiteAssetsCountDistinctEnum = "altbeacon_uuid"
	SiteAssetsCountDistinctEnum_BY                    SiteAssetsCountDistinctEnum = "by"
	SiteAssetsCountDistinctEnum_DEVICENAME            SiteAssetsCountDistinctEnum = "device_name"
	SiteAssetsCountDistinctEnum_EDDYSTONEUIDINSTANCE  SiteAssetsCountDistinctEnum = "eddystone_uid_instance"
	SiteAssetsCountDistinctEnum_EDDYSTONEUIDNAMESPACE SiteAssetsCountDistinctEnum = "eddystone_uid_namespace"
	SiteAssetsCountDistinctEnum_EDDYSTONEURL          SiteAssetsCountDistinctEnum = "eddystone_url"
	SiteAssetsCountDistinctEnum_IBEACONMAJOR          SiteAssetsCountDistinctEnum = "ibeacon_major"
	SiteAssetsCountDistinctEnum_IBEACONMINOR          SiteAssetsCountDistinctEnum = "ibeacon_minor"
	SiteAssetsCountDistinctEnum_IBEACONUUID           SiteAssetsCountDistinctEnum = "ibeacon_uuid"
	SiteAssetsCountDistinctEnum_MAC                   SiteAssetsCountDistinctEnum = "mac"
	SiteAssetsCountDistinctEnum_MAPID                 SiteAssetsCountDistinctEnum = "map_id"
	SiteAssetsCountDistinctEnum_NAME                  SiteAssetsCountDistinctEnum = "name"
	SiteAssetsCountDistinctEnum_SITEID                SiteAssetsCountDistinctEnum = "site_id"
)

// SiteAutoUpgradeVersionEnum is a string enum.
// desired version. enum: `beta`, `custom`, `stable`
type SiteAutoUpgradeVersionEnum string

const (
	SiteAutoUpgradeVersionEnum_BETA   SiteAutoUpgradeVersionEnum = "beta"
	SiteAutoUpgradeVersionEnum_CUSTOM SiteAutoUpgradeVersionEnum = "custom"
	SiteAutoUpgradeVersionEnum_STABLE SiteAutoUpgradeVersionEnum = "stable"
)

// SiteClientEventsCountDistinctEnum is a string enum.
// enum: `band`, `channel`, `proto`, `ssid`, `type`, `wlan_id`
type SiteClientEventsCountDistinctEnum string

const (
	SiteClientEventsCountDistinctEnum_BAND     SiteClientEventsCountDistinctEnum = "band"
	SiteClientEventsCountDistinctEnum_CHANNEL  SiteClientEventsCountDistinctEnum = "channel"
	SiteClientEventsCountDistinctEnum_PROTO    SiteClientEventsCountDistinctEnum = "proto"
	SiteClientEventsCountDistinctEnum_SSID     SiteClientEventsCountDistinctEnum = "ssid"
	SiteClientEventsCountDistinctEnum_ENUMTYPE SiteClientEventsCountDistinctEnum = "type"
	SiteClientEventsCountDistinctEnum_WLANID   SiteClientEventsCountDistinctEnum = "wlan_id"
)

// SiteClientSessionsCountDistinctEnum is a string enum.
// enum: `ap`, `client_family`, `client_manufacture`, `client_model`, `client_os`, `mac`, `ssid`, `wlan_id`
type SiteClientSessionsCountDistinctEnum string

const (
	SiteClientSessionsCountDistinctEnum_AP                SiteClientSessionsCountDistinctEnum = "ap"
	SiteClientSessionsCountDistinctEnum_CLIENTFAMILY      SiteClientSessionsCountDistinctEnum = "client_family"
	SiteClientSessionsCountDistinctEnum_CLIENTMANUFACTURE SiteClientSessionsCountDistinctEnum = "client_manufacture"
	SiteClientSessionsCountDistinctEnum_CLIENTMODEL       SiteClientSessionsCountDistinctEnum = "client_model"
	SiteClientSessionsCountDistinctEnum_CLIENTOS          SiteClientSessionsCountDistinctEnum = "client_os"
	SiteClientSessionsCountDistinctEnum_MAC               SiteClientSessionsCountDistinctEnum = "mac"
	SiteClientSessionsCountDistinctEnum_SSID              SiteClientSessionsCountDistinctEnum = "ssid"
	SiteClientSessionsCountDistinctEnum_WLANID            SiteClientSessionsCountDistinctEnum = "wlan_id"
)

// SiteClientsCountDistinctEnum is a string enum.
// enum: `ap`, `device`, `hostname`, `ip`, `model`, `os`, `ssid`, `vlan`
type SiteClientsCountDistinctEnum string

const (
	SiteClientsCountDistinctEnum_AP       SiteClientsCountDistinctEnum = "ap"
	SiteClientsCountDistinctEnum_DEVICE   SiteClientsCountDistinctEnum = "device"
	SiteClientsCountDistinctEnum_HOSTNAME SiteClientsCountDistinctEnum = "hostname"
	SiteClientsCountDistinctEnum_IP       SiteClientsCountDistinctEnum = "ip"
	SiteClientsCountDistinctEnum_MODEL    SiteClientsCountDistinctEnum = "model"
	SiteClientsCountDistinctEnum_OS       SiteClientsCountDistinctEnum = "os"
	SiteClientsCountDistinctEnum_SSID     SiteClientsCountDistinctEnum = "ssid"
	SiteClientsCountDistinctEnum_VLAN     SiteClientsCountDistinctEnum = "vlan"
)

// SiteDeviceEventsCountDistinctEnum is a string enum.
// enum: `mac`, `model`, `type`, `type_code`
type SiteDeviceEventsCountDistinctEnum string

const (
	SiteDeviceEventsCountDistinctEnum_MAC      SiteDeviceEventsCountDistinctEnum = "mac"
	SiteDeviceEventsCountDistinctEnum_MODEL    SiteDeviceEventsCountDistinctEnum = "model"
	SiteDeviceEventsCountDistinctEnum_ENUMTYPE SiteDeviceEventsCountDistinctEnum = "type"
	SiteDeviceEventsCountDistinctEnum_TYPECODE SiteDeviceEventsCountDistinctEnum = "type_code"
)

// SiteDeviceLastConfigCountDistinctEnum is a string enum.
// enum: `mac`, `name`, `site_id`, `version`
type SiteDeviceLastConfigCountDistinctEnum string

const (
	SiteDeviceLastConfigCountDistinctEnum_MAC     SiteDeviceLastConfigCountDistinctEnum = "mac"
	SiteDeviceLastConfigCountDistinctEnum_NAME    SiteDeviceLastConfigCountDistinctEnum = "name"
	SiteDeviceLastConfigCountDistinctEnum_SITEID  SiteDeviceLastConfigCountDistinctEnum = "site_id"
	SiteDeviceLastConfigCountDistinctEnum_VERSION SiteDeviceLastConfigCountDistinctEnum = "version"
)

// SiteDevicesCountDistinctEnum is a string enum.
// enum: `hostname`, `lldp_mgmt_addr`, `lldp_port_id`, `lldp_system_desc`, `lldp_system_name`, `map_id`, `model`, `mxedge_id`, `mxtunnel_status`, `version`
type SiteDevicesCountDistinctEnum string

const (
	SiteDevicesCountDistinctEnum_HOSTNAME       SiteDevicesCountDistinctEnum = "hostname"
	SiteDevicesCountDistinctEnum_LLDPMGMTADDR   SiteDevicesCountDistinctEnum = "lldp_mgmt_addr"
	SiteDevicesCountDistinctEnum_LLDPPORTID     SiteDevicesCountDistinctEnum = "lldp_port_id"
	SiteDevicesCountDistinctEnum_LLDPSYSTEMDESC SiteDevicesCountDistinctEnum = "lldp_system_desc"
	SiteDevicesCountDistinctEnum_LLDPSYSTEMNAME SiteDevicesCountDistinctEnum = "lldp_system_name"
	SiteDevicesCountDistinctEnum_MAPID          SiteDevicesCountDistinctEnum = "map_id"
	SiteDevicesCountDistinctEnum_MODEL          SiteDevicesCountDistinctEnum = "model"
	SiteDevicesCountDistinctEnum_MXEDGEID       SiteDevicesCountDistinctEnum = "mxedge_id"
	SiteDevicesCountDistinctEnum_MXTUNNELSTATUS SiteDevicesCountDistinctEnum = "mxtunnel_status"
	SiteDevicesCountDistinctEnum_VERSION        SiteDevicesCountDistinctEnum = "version"
)

// SiteDiscoveredSwitchesCountDistinctEnum is a string enum.
// enum: `device_type`, `hostname`, `mgmt_addr`, `model`, `system_name`, `vendor`, `version`
type SiteDiscoveredSwitchesCountDistinctEnum string

const (
	SiteDiscoveredSwitchesCountDistinctEnum_DEVICETYPE SiteDiscoveredSwitchesCountDistinctEnum = "device_type"
	SiteDiscoveredSwitchesCountDistinctEnum_HOSTNAME   SiteDiscoveredSwitchesCountDistinctEnum = "hostname"
	SiteDiscoveredSwitchesCountDistinctEnum_MGMTADDR   SiteDiscoveredSwitchesCountDistinctEnum = "mgmt_addr"
	SiteDiscoveredSwitchesCountDistinctEnum_MODEL      SiteDiscoveredSwitchesCountDistinctEnum = "model"
	SiteDiscoveredSwitchesCountDistinctEnum_SYSTEMNAME SiteDiscoveredSwitchesCountDistinctEnum = "system_name"
	SiteDiscoveredSwitchesCountDistinctEnum_VENDOR     SiteDiscoveredSwitchesCountDistinctEnum = "vendor"
	SiteDiscoveredSwitchesCountDistinctEnum_VERSION    SiteDiscoveredSwitchesCountDistinctEnum = "version"
)

// SiteGuestsCountDistinctEnum is a string enum.
// enum: `auth_method`, `company`, `ssid`
type SiteGuestsCountDistinctEnum string

const (
	SiteGuestsCountDistinctEnum_AUTHMETHOD SiteGuestsCountDistinctEnum = "auth_method"
	SiteGuestsCountDistinctEnum_COMPANY    SiteGuestsCountDistinctEnum = "company"
	SiteGuestsCountDistinctEnum_SSID       SiteGuestsCountDistinctEnum = "ssid"
)

// SiteIotendpointsCountDistinctEnum is a string enum.
// enum: `ap_mac`, `mac`, `site_id`, `type`
type SiteIotendpointsCountDistinctEnum string

const (
	SiteIotendpointsCountDistinctEnum_APMAC    SiteIotendpointsCountDistinctEnum = "ap_mac"
	SiteIotendpointsCountDistinctEnum_MAC      SiteIotendpointsCountDistinctEnum = "mac"
	SiteIotendpointsCountDistinctEnum_SITEID   SiteIotendpointsCountDistinctEnum = "site_id"
	SiteIotendpointsCountDistinctEnum_ENUMTYPE SiteIotendpointsCountDistinctEnum = "type"
)

// SiteMxedgeEventsCountDistinctEnum is a string enum.
// enum: `mxcluster_id`, `mxedge_id`, `package`, `type`
type SiteMxedgeEventsCountDistinctEnum string

const (
	SiteMxedgeEventsCountDistinctEnum_MXCLUSTERID SiteMxedgeEventsCountDistinctEnum = "mxcluster_id"
	SiteMxedgeEventsCountDistinctEnum_MXEDGEID    SiteMxedgeEventsCountDistinctEnum = "mxedge_id"
	SiteMxedgeEventsCountDistinctEnum_ENUMPACKAGE SiteMxedgeEventsCountDistinctEnum = "package"
	SiteMxedgeEventsCountDistinctEnum_ENUMTYPE    SiteMxedgeEventsCountDistinctEnum = "type"
)

// SiteMxtunnelProtocolEnum is a string enum.
// Encapsulation protocol used for this additional Mist Tunnel. enum: `ip`, `udp`
type SiteMxtunnelProtocolEnum string

const (
	SiteMxtunnelProtocolEnum_IP  SiteMxtunnelProtocolEnum = "ip"
	SiteMxtunnelProtocolEnum_UDP SiteMxtunnelProtocolEnum = "udp"
)

// SiteNacClientEventsCountDistinctEnum is a string enum.
// enum: `ap`, `auth_type`, `dryrun_nacrule_id`, `mac`, `nacrule_id`, `nas_vendor`, `ssid`, `type`, `username`, `vlan`
type SiteNacClientEventsCountDistinctEnum string

const (
	SiteNacClientEventsCountDistinctEnum_AP              SiteNacClientEventsCountDistinctEnum = "ap"
	SiteNacClientEventsCountDistinctEnum_AUTHTYPE        SiteNacClientEventsCountDistinctEnum = "auth_type"
	SiteNacClientEventsCountDistinctEnum_DRYRUNNACRULEID SiteNacClientEventsCountDistinctEnum = "dryrun_nacrule_id"
	SiteNacClientEventsCountDistinctEnum_MAC             SiteNacClientEventsCountDistinctEnum = "mac"
	SiteNacClientEventsCountDistinctEnum_NACRULEID       SiteNacClientEventsCountDistinctEnum = "nacrule_id"
	SiteNacClientEventsCountDistinctEnum_NASVENDOR       SiteNacClientEventsCountDistinctEnum = "nas_vendor"
	SiteNacClientEventsCountDistinctEnum_SSID            SiteNacClientEventsCountDistinctEnum = "ssid"
	SiteNacClientEventsCountDistinctEnum_ENUMTYPE        SiteNacClientEventsCountDistinctEnum = "type"
	SiteNacClientEventsCountDistinctEnum_USERNAME        SiteNacClientEventsCountDistinctEnum = "username"
	SiteNacClientEventsCountDistinctEnum_VLAN            SiteNacClientEventsCountDistinctEnum = "vlan"
)

// SiteNacClientsCountDistinctEnum is a string enum.
// enum: `ap`, `auth_type`, `device_mac`, `edr_managed`, `edr_provider`, `edr_status`, `family`, `hostname`, `idp_id`, `mfg`, `mdm_compliance`, `mdm_managed`, `mdm_provider`, `model`, `mxedge_id`, `nacrule_matched`, `nacrule_name`, `nacrule_id`, `nas_ip`, `nas_vendor`, `os`, `ssid`, `status`, `type`, `usermac_label`, `username`, `vlan`
type SiteNacClientsCountDistinctEnum string

const (
	SiteNacClientsCountDistinctEnum_AP             SiteNacClientsCountDistinctEnum = "ap"
	SiteNacClientsCountDistinctEnum_AUTHTYPE       SiteNacClientsCountDistinctEnum = "auth_type"
	SiteNacClientsCountDistinctEnum_DEVICEMAC      SiteNacClientsCountDistinctEnum = "device_mac"
	SiteNacClientsCountDistinctEnum_EDRMANAGED     SiteNacClientsCountDistinctEnum = "edr_managed"
	SiteNacClientsCountDistinctEnum_EDRPROVIDER    SiteNacClientsCountDistinctEnum = "edr_provider"
	SiteNacClientsCountDistinctEnum_EDRSTATUS      SiteNacClientsCountDistinctEnum = "edr_status"
	SiteNacClientsCountDistinctEnum_FAMILY         SiteNacClientsCountDistinctEnum = "family"
	SiteNacClientsCountDistinctEnum_HOSTNAME       SiteNacClientsCountDistinctEnum = "hostname"
	SiteNacClientsCountDistinctEnum_IDPID          SiteNacClientsCountDistinctEnum = "idp_id"
	SiteNacClientsCountDistinctEnum_MFG            SiteNacClientsCountDistinctEnum = "mfg"
	SiteNacClientsCountDistinctEnum_MDMCOMPLIANCE  SiteNacClientsCountDistinctEnum = "mdm_compliance"
	SiteNacClientsCountDistinctEnum_MDMMANAGED     SiteNacClientsCountDistinctEnum = "mdm_managed"
	SiteNacClientsCountDistinctEnum_MDMPROVIDER    SiteNacClientsCountDistinctEnum = "mdm_provider"
	SiteNacClientsCountDistinctEnum_MODEL          SiteNacClientsCountDistinctEnum = "model"
	SiteNacClientsCountDistinctEnum_MXEDGEID       SiteNacClientsCountDistinctEnum = "mxedge_id"
	SiteNacClientsCountDistinctEnum_NACRULEMATCHED SiteNacClientsCountDistinctEnum = "nacrule_matched"
	SiteNacClientsCountDistinctEnum_NACRULENAME    SiteNacClientsCountDistinctEnum = "nacrule_name"
	SiteNacClientsCountDistinctEnum_NACRULEID      SiteNacClientsCountDistinctEnum = "nacrule_id"
	SiteNacClientsCountDistinctEnum_NASIP          SiteNacClientsCountDistinctEnum = "nas_ip"
	SiteNacClientsCountDistinctEnum_NASVENDOR      SiteNacClientsCountDistinctEnum = "nas_vendor"
	SiteNacClientsCountDistinctEnum_OS             SiteNacClientsCountDistinctEnum = "os"
	SiteNacClientsCountDistinctEnum_SSID           SiteNacClientsCountDistinctEnum = "ssid"
	SiteNacClientsCountDistinctEnum_STATUS         SiteNacClientsCountDistinctEnum = "status"
	SiteNacClientsCountDistinctEnum_ENUMTYPE       SiteNacClientsCountDistinctEnum = "type"
	SiteNacClientsCountDistinctEnum_USERMACLABEL   SiteNacClientsCountDistinctEnum = "usermac_label"
	SiteNacClientsCountDistinctEnum_USERNAME       SiteNacClientsCountDistinctEnum = "username"
	SiteNacClientsCountDistinctEnum_VLAN           SiteNacClientsCountDistinctEnum = "vlan"
)

// SiteOtherDeviceEventsCountDistinctEnum is a string enum.
// enum: `mac`, `site_id`, `type`, `vendor`
type SiteOtherDeviceEventsCountDistinctEnum string

const (
	SiteOtherDeviceEventsCountDistinctEnum_MAC      SiteOtherDeviceEventsCountDistinctEnum = "mac"
	SiteOtherDeviceEventsCountDistinctEnum_SITEID   SiteOtherDeviceEventsCountDistinctEnum = "site_id"
	SiteOtherDeviceEventsCountDistinctEnum_ENUMTYPE SiteOtherDeviceEventsCountDistinctEnum = "type"
	SiteOtherDeviceEventsCountDistinctEnum_VENDOR   SiteOtherDeviceEventsCountDistinctEnum = "vendor"
)

// SitePortsCountDistinctEnum is a string enum.
// enum: `full_duplex`, `mac`, `neighbor_mac`, `neighbor_port_desc`, `neighbor_system_name`, `poe_disabled`, `poe_mode`, `poe_on`, `port_id`, `port_mac`, `speed`, `up`
type SitePortsCountDistinctEnum string

const (
	SitePortsCountDistinctEnum_FULLDUPLEX         SitePortsCountDistinctEnum = "full_duplex"
	SitePortsCountDistinctEnum_MAC                SitePortsCountDistinctEnum = "mac"
	SitePortsCountDistinctEnum_NEIGHBORMAC        SitePortsCountDistinctEnum = "neighbor_mac"
	SitePortsCountDistinctEnum_NEIGHBORPORTDESC   SitePortsCountDistinctEnum = "neighbor_port_desc"
	SitePortsCountDistinctEnum_NEIGHBORSYSTEMNAME SitePortsCountDistinctEnum = "neighbor_system_name"
	SitePortsCountDistinctEnum_POEDISABLED        SitePortsCountDistinctEnum = "poe_disabled"
	SitePortsCountDistinctEnum_POEMODE            SitePortsCountDistinctEnum = "poe_mode"
	SitePortsCountDistinctEnum_POEON              SitePortsCountDistinctEnum = "poe_on"
	SitePortsCountDistinctEnum_PORTID             SitePortsCountDistinctEnum = "port_id"
	SitePortsCountDistinctEnum_PORTMAC            SitePortsCountDistinctEnum = "port_mac"
	SitePortsCountDistinctEnum_SPEED              SitePortsCountDistinctEnum = "speed"
	SitePortsCountDistinctEnum_UP                 SitePortsCountDistinctEnum = "up"
)

// SiteRogueEventsCountDistinctEnum is a string enum.
// enum: `ap`, `bssid`, `ssid`, `type`
type SiteRogueEventsCountDistinctEnum string

const (
	SiteRogueEventsCountDistinctEnum_AP       SiteRogueEventsCountDistinctEnum = "ap"
	SiteRogueEventsCountDistinctEnum_BSSID    SiteRogueEventsCountDistinctEnum = "bssid"
	SiteRogueEventsCountDistinctEnum_SSID     SiteRogueEventsCountDistinctEnum = "ssid"
	SiteRogueEventsCountDistinctEnum_ENUMTYPE SiteRogueEventsCountDistinctEnum = "type"
)

// SiteServiceEventsCountDistinctEnum is a string enum.
// enum: `mac`, `model`, `policy`, `port_id`, `site_id`, `type`, `vpn_name`, `vpn_path`
type SiteServiceEventsCountDistinctEnum string

const (
	SiteServiceEventsCountDistinctEnum_MAC      SiteServiceEventsCountDistinctEnum = "mac"
	SiteServiceEventsCountDistinctEnum_MODEL    SiteServiceEventsCountDistinctEnum = "model"
	SiteServiceEventsCountDistinctEnum_POLICY   SiteServiceEventsCountDistinctEnum = "policy"
	SiteServiceEventsCountDistinctEnum_PORTID   SiteServiceEventsCountDistinctEnum = "port_id"
	SiteServiceEventsCountDistinctEnum_SITEID   SiteServiceEventsCountDistinctEnum = "site_id"
	SiteServiceEventsCountDistinctEnum_ENUMTYPE SiteServiceEventsCountDistinctEnum = "type"
	SiteServiceEventsCountDistinctEnum_VPNNAME  SiteServiceEventsCountDistinctEnum = "vpn_name"
	SiteServiceEventsCountDistinctEnum_VPNPATH  SiteServiceEventsCountDistinctEnum = "vpn_path"
)

// SystemDefinedPortUsagesEnum is a string enum.
// system-default port usages. enum: `ap`, `iot`, `uplink``
type SystemDefinedPortUsagesEnum string

const (
	SystemDefinedPortUsagesEnum_AP     SystemDefinedPortUsagesEnum = "ap"
	SystemDefinedPortUsagesEnum_IOT    SystemDefinedPortUsagesEnum = "iot"
	SystemDefinedPortUsagesEnum_UPLINK SystemDefinedPortUsagesEnum = "uplink"
)

// SiteSettingMistNacUserRoleSourceEnum is a string enum.
// Source of the Mist NAC user role sent to firewall gateways. enum: `idp_role`, `radius_group`, `none`
type SiteSettingMistNacUserRoleSourceEnum string

const (
	SiteSettingMistNacUserRoleSourceEnum_IDPROLE     SiteSettingMistNacUserRoleSourceEnum = "idp_role"
	SiteSettingMistNacUserRoleSourceEnum_RADIUSGROUP SiteSettingMistNacUserRoleSourceEnum = "radius_group"
	SiteSettingMistNacUserRoleSourceEnum_NONE        SiteSettingMistNacUserRoleSourceEnum = "none"
)

// SiteSkyAtpEventsCountDistinctEnum is a string enum.
// enum: `device_mac`, `mac`, `threat_level`, `type`
type SiteSkyAtpEventsCountDistinctEnum string

const (
	SiteSkyAtpEventsCountDistinctEnum_DEVICEMAC   SiteSkyAtpEventsCountDistinctEnum = "device_mac"
	SiteSkyAtpEventsCountDistinctEnum_MAC         SiteSkyAtpEventsCountDistinctEnum = "mac"
	SiteSkyAtpEventsCountDistinctEnum_THREATLEVEL SiteSkyAtpEventsCountDistinctEnum = "threat_level"
	SiteSkyAtpEventsCountDistinctEnum_ENUMTYPE    SiteSkyAtpEventsCountDistinctEnum = "type"
)

// SiteSleHistogramScopeParametersEnum is a string enum.
// enum: `ap`, `client`, `gateway`, `site`, `switch`
type SiteSleHistogramScopeParametersEnum string

const (
	SiteSleHistogramScopeParametersEnum_AP         SiteSleHistogramScopeParametersEnum = "ap"
	SiteSleHistogramScopeParametersEnum_CLIENT     SiteSleHistogramScopeParametersEnum = "client"
	SiteSleHistogramScopeParametersEnum_GATEWAY    SiteSleHistogramScopeParametersEnum = "gateway"
	SiteSleHistogramScopeParametersEnum_SITE       SiteSleHistogramScopeParametersEnum = "site"
	SiteSleHistogramScopeParametersEnum_ENUMSWITCH SiteSleHistogramScopeParametersEnum = "switch"
)

// SiteSleImpactSummaryFieldsParameterEnum is a string enum.
// enum: `ap`, `band`, `chassis`, `client`, `device_os`, `device_type`, `gateway`, `gateway_zones`, `interface`, `mxedge`, `peer_path`, `server`, `switch`, `vlan`, `wlan`
type SiteSleImpactSummaryFieldsParameterEnum string

const (
	SiteSleImpactSummaryFieldsParameterEnum_AP            SiteSleImpactSummaryFieldsParameterEnum = "ap"
	SiteSleImpactSummaryFieldsParameterEnum_BAND          SiteSleImpactSummaryFieldsParameterEnum = "band"
	SiteSleImpactSummaryFieldsParameterEnum_CHASSIS       SiteSleImpactSummaryFieldsParameterEnum = "chassis"
	SiteSleImpactSummaryFieldsParameterEnum_CLIENT        SiteSleImpactSummaryFieldsParameterEnum = "client"
	SiteSleImpactSummaryFieldsParameterEnum_DEVICEOS      SiteSleImpactSummaryFieldsParameterEnum = "device_os"
	SiteSleImpactSummaryFieldsParameterEnum_DEVICETYPE    SiteSleImpactSummaryFieldsParameterEnum = "device_type"
	SiteSleImpactSummaryFieldsParameterEnum_GATEWAY       SiteSleImpactSummaryFieldsParameterEnum = "gateway"
	SiteSleImpactSummaryFieldsParameterEnum_GATEWAYZONES  SiteSleImpactSummaryFieldsParameterEnum = "gateway_zones"
	SiteSleImpactSummaryFieldsParameterEnum_ENUMINTERFACE SiteSleImpactSummaryFieldsParameterEnum = "interface"
	SiteSleImpactSummaryFieldsParameterEnum_MXEDGE        SiteSleImpactSummaryFieldsParameterEnum = "mxedge"
	SiteSleImpactSummaryFieldsParameterEnum_PEERPATH      SiteSleImpactSummaryFieldsParameterEnum = "peer_path"
	SiteSleImpactSummaryFieldsParameterEnum_SERVER        SiteSleImpactSummaryFieldsParameterEnum = "server"
	SiteSleImpactSummaryFieldsParameterEnum_ENUMSWITCH    SiteSleImpactSummaryFieldsParameterEnum = "switch"
	SiteSleImpactSummaryFieldsParameterEnum_VLAN          SiteSleImpactSummaryFieldsParameterEnum = "vlan"
	SiteSleImpactSummaryFieldsParameterEnum_WLAN          SiteSleImpactSummaryFieldsParameterEnum = "wlan"
)

// SiteSleImpactSummaryScopeParametersEnum is a string enum.
// enum: `ap`, `client`, `gateway`, `site`, `switch`
type SiteSleImpactSummaryScopeParametersEnum string

const (
	SiteSleImpactSummaryScopeParametersEnum_AP         SiteSleImpactSummaryScopeParametersEnum = "ap"
	SiteSleImpactSummaryScopeParametersEnum_CLIENT     SiteSleImpactSummaryScopeParametersEnum = "client"
	SiteSleImpactSummaryScopeParametersEnum_GATEWAY    SiteSleImpactSummaryScopeParametersEnum = "gateway"
	SiteSleImpactSummaryScopeParametersEnum_SITE       SiteSleImpactSummaryScopeParametersEnum = "site"
	SiteSleImpactSummaryScopeParametersEnum_ENUMSWITCH SiteSleImpactSummaryScopeParametersEnum = "switch"
)

// SiteSleImpactedApsScopeParametersEnum is a string enum.
// Scope parameter value for impacted AP SLE queries. enum: `site`
type SiteSleImpactedApsScopeParametersEnum string

const (
	SiteSleImpactedApsScopeParametersEnum_SITE SiteSleImpactedApsScopeParametersEnum = "site"
)

// SiteSleImpactedChassisScopeParametersEnum is a string enum.
// enum: `gateway`, `site`, `switch`
type SiteSleImpactedChassisScopeParametersEnum string

const (
	SiteSleImpactedChassisScopeParametersEnum_GATEWAY    SiteSleImpactedChassisScopeParametersEnum = "gateway"
	SiteSleImpactedChassisScopeParametersEnum_SITE       SiteSleImpactedChassisScopeParametersEnum = "site"
	SiteSleImpactedChassisScopeParametersEnum_ENUMSWITCH SiteSleImpactedChassisScopeParametersEnum = "switch"
)

// SiteSleImpactedClientsScopeParametersEnum is a string enum.
// enum: `gateway`, `site`, `switch`
type SiteSleImpactedClientsScopeParametersEnum string

const (
	SiteSleImpactedClientsScopeParametersEnum_GATEWAY    SiteSleImpactedClientsScopeParametersEnum = "gateway"
	SiteSleImpactedClientsScopeParametersEnum_SITE       SiteSleImpactedClientsScopeParametersEnum = "site"
	SiteSleImpactedClientsScopeParametersEnum_ENUMSWITCH SiteSleImpactedClientsScopeParametersEnum = "switch"
)

// SiteSleImpactedGatewaysScopeParametersEnum is a string enum.
// Scope parameter value for impacted gateway SLE queries. enum: `site`
type SiteSleImpactedGatewaysScopeParametersEnum string

const (
	SiteSleImpactedGatewaysScopeParametersEnum_SITE SiteSleImpactedGatewaysScopeParametersEnum = "site"
)

// SiteSleImpactedInterfacesScopeParametersEnum is a string enum.
// enum: `gateway`, `site`, `switch`
type SiteSleImpactedInterfacesScopeParametersEnum string

const (
	SiteSleImpactedInterfacesScopeParametersEnum_GATEWAY    SiteSleImpactedInterfacesScopeParametersEnum = "gateway"
	SiteSleImpactedInterfacesScopeParametersEnum_SITE       SiteSleImpactedInterfacesScopeParametersEnum = "site"
	SiteSleImpactedInterfacesScopeParametersEnum_ENUMSWITCH SiteSleImpactedInterfacesScopeParametersEnum = "switch"
)

// SiteSleImpactedSwitchesScopeParametersEnum is a string enum.
// Scope parameter value for impacted switch SLE queries. enum: `site`
type SiteSleImpactedSwitchesScopeParametersEnum string

const (
	SiteSleImpactedSwitchesScopeParametersEnum_SITE SiteSleImpactedSwitchesScopeParametersEnum = "site"
)

// SiteSleImpactedUsersScopeParameterEnum is a string enum.
// Scope parameter value for impacted user SLE queries. enum: `ap`, `site`
type SiteSleImpactedUsersScopeParameterEnum string

const (
	SiteSleImpactedUsersScopeParameterEnum_AP   SiteSleImpactedUsersScopeParameterEnum = "ap"
	SiteSleImpactedUsersScopeParameterEnum_SITE SiteSleImpactedUsersScopeParameterEnum = "site"
)

// SiteSleMetricClassifiersScopeParametersEnum is a string enum.
// enum: `ap`, `client`, `gateway`, `site`, `switch`
type SiteSleMetricClassifiersScopeParametersEnum string

const (
	SiteSleMetricClassifiersScopeParametersEnum_AP         SiteSleMetricClassifiersScopeParametersEnum = "ap"
	SiteSleMetricClassifiersScopeParametersEnum_CLIENT     SiteSleMetricClassifiersScopeParametersEnum = "client"
	SiteSleMetricClassifiersScopeParametersEnum_GATEWAY    SiteSleMetricClassifiersScopeParametersEnum = "gateway"
	SiteSleMetricClassifiersScopeParametersEnum_SITE       SiteSleMetricClassifiersScopeParametersEnum = "site"
	SiteSleMetricClassifiersScopeParametersEnum_ENUMSWITCH SiteSleMetricClassifiersScopeParametersEnum = "switch"
)

// SiteSleMetricSummaryScopeParametersEnum is a string enum.
// enum: `ap`, `client`, `gateway`, `site`, `switch`
type SiteSleMetricSummaryScopeParametersEnum string

const (
	SiteSleMetricSummaryScopeParametersEnum_AP         SiteSleMetricSummaryScopeParametersEnum = "ap"
	SiteSleMetricSummaryScopeParametersEnum_CLIENT     SiteSleMetricSummaryScopeParametersEnum = "client"
	SiteSleMetricSummaryScopeParametersEnum_GATEWAY    SiteSleMetricSummaryScopeParametersEnum = "gateway"
	SiteSleMetricSummaryScopeParametersEnum_SITE       SiteSleMetricSummaryScopeParametersEnum = "site"
	SiteSleMetricSummaryScopeParametersEnum_ENUMSWITCH SiteSleMetricSummaryScopeParametersEnum = "switch"
)

// SiteSleMetricsScopeParametersEnum is a string enum.
// enum: `ap`, `client`, `gateway`, `site`, `switch`
type SiteSleMetricsScopeParametersEnum string

const (
	SiteSleMetricsScopeParametersEnum_AP         SiteSleMetricsScopeParametersEnum = "ap"
	SiteSleMetricsScopeParametersEnum_CLIENT     SiteSleMetricsScopeParametersEnum = "client"
	SiteSleMetricsScopeParametersEnum_GATEWAY    SiteSleMetricsScopeParametersEnum = "gateway"
	SiteSleMetricsScopeParametersEnum_SITE       SiteSleMetricsScopeParametersEnum = "site"
	SiteSleMetricsScopeParametersEnum_ENUMSWITCH SiteSleMetricsScopeParametersEnum = "switch"
)

// SiteSleScopeEnum is a string enum.
// enum: `gateway`, `site`, `switch`
type SiteSleScopeEnum string

const (
	SiteSleScopeEnum_GATEWAY    SiteSleScopeEnum = "gateway"
	SiteSleScopeEnum_SITE       SiteSleScopeEnum = "site"
	SiteSleScopeEnum_ENUMSWITCH SiteSleScopeEnum = "switch"
)

// SiteSleThresholdScopeParameterEnum is a string enum.
// enum: `ap`, `client`, `gateway`, `site`, `switch`
type SiteSleThresholdScopeParameterEnum string

const (
	SiteSleThresholdScopeParameterEnum_AP         SiteSleThresholdScopeParameterEnum = "ap"
	SiteSleThresholdScopeParameterEnum_CLIENT     SiteSleThresholdScopeParameterEnum = "client"
	SiteSleThresholdScopeParameterEnum_GATEWAY    SiteSleThresholdScopeParameterEnum = "gateway"
	SiteSleThresholdScopeParameterEnum_SITE       SiteSleThresholdScopeParameterEnum = "site"
	SiteSleThresholdScopeParameterEnum_ENUMSWITCH SiteSleThresholdScopeParameterEnum = "switch"
)

// SiteSystemEventsCountDistinctEnum is a string enum.
// Distinct field used when counting site system events. enum: `type`
type SiteSystemEventsCountDistinctEnum string

const (
	SiteSystemEventsCountDistinctEnum_ENUMTYPE SiteSystemEventsCountDistinctEnum = "type"
)

// SiteWanClientEventsDistinctEnum is a string enum.
// enum: `hostname`, `ip`, `mac`, `mfg`, `type`
type SiteWanClientEventsDistinctEnum string

const (
	SiteWanClientEventsDistinctEnum_HOSTNAME SiteWanClientEventsDistinctEnum = "hostname"
	SiteWanClientEventsDistinctEnum_IP       SiteWanClientEventsDistinctEnum = "ip"
	SiteWanClientEventsDistinctEnum_MAC      SiteWanClientEventsDistinctEnum = "mac"
	SiteWanClientEventsDistinctEnum_MFG      SiteWanClientEventsDistinctEnum = "mfg"
	SiteWanClientEventsDistinctEnum_ENUMTYPE SiteWanClientEventsDistinctEnum = "type"
)

// SiteWanClientsCountDistinctEnum is a string enum.
// enum: `hostname`, `ip`, `mac`, `mfg`
type SiteWanClientsCountDistinctEnum string

const (
	SiteWanClientsCountDistinctEnum_HOSTNAME SiteWanClientsCountDistinctEnum = "hostname"
	SiteWanClientsCountDistinctEnum_IP       SiteWanClientsCountDistinctEnum = "ip"
	SiteWanClientsCountDistinctEnum_MAC      SiteWanClientsCountDistinctEnum = "mac"
	SiteWanClientsCountDistinctEnum_MFG      SiteWanClientsCountDistinctEnum = "mfg"
)

// SiteWifiProxyArpEnum is a string enum.
// enum: `default`, `disabled`, `enabled`
type SiteWifiProxyArpEnum string

const (
	SiteWifiProxyArpEnum_ENUMDEFAULT SiteWifiProxyArpEnum = "default"
	SiteWifiProxyArpEnum_DISABLED    SiteWifiProxyArpEnum = "disabled"
	SiteWifiProxyArpEnum_ENABLED     SiteWifiProxyArpEnum = "enabled"
)

// SiteWiredClientsCountDistinctEnum is a string enum.
// enum: `mac`, `port_id`, `vlan`
type SiteWiredClientsCountDistinctEnum string

const (
	SiteWiredClientsCountDistinctEnum_MAC    SiteWiredClientsCountDistinctEnum = "mac"
	SiteWiredClientsCountDistinctEnum_PORTID SiteWiredClientsCountDistinctEnum = "port_id"
	SiteWiredClientsCountDistinctEnum_VLAN   SiteWiredClientsCountDistinctEnum = "vlan"
)

// SiteZoneCountDistinctEnum is a string enum.
// enum: `scope`, `scope_id`, `user`, `user_type`
type SiteZoneCountDistinctEnum string

const (
	SiteZoneCountDistinctEnum_SCOPE    SiteZoneCountDistinctEnum = "scope"
	SiteZoneCountDistinctEnum_SCOPEID  SiteZoneCountDistinctEnum = "scope_id"
	SiteZoneCountDistinctEnum_USER     SiteZoneCountDistinctEnum = "user"
	SiteZoneCountDistinctEnum_USERTYPE SiteZoneCountDistinctEnum = "user_type"
)

// SleSummaryScopeEnum is a string enum.
// enum: `ap`, `client`, `gateway`, `site`, `switch`
type SleSummaryScopeEnum string

const (
	SleSummaryScopeEnum_AP         SleSummaryScopeEnum = "ap"
	SleSummaryScopeEnum_CLIENT     SleSummaryScopeEnum = "client"
	SleSummaryScopeEnum_GATEWAY    SleSummaryScopeEnum = "gateway"
	SleSummaryScopeEnum_SITE       SleSummaryScopeEnum = "site"
	SleSummaryScopeEnum_ENUMSWITCH SleSummaryScopeEnum = "switch"
)

// SnmpConfigEngineIdTypeEnum is a string enum.
// Method used to derive the SNMP engine ID. enum: `local`, `use_mac_address`
type SnmpConfigEngineIdTypeEnum string

const (
	SnmpConfigEngineIdTypeEnum_LOCAL         SnmpConfigEngineIdTypeEnum = "local"
	SnmpConfigEngineIdTypeEnum_USEMACADDRESS SnmpConfigEngineIdTypeEnum = "use_mac_address"
)

// SnmpConfigTrapVersionEnum is a string enum.
// enum: `all`, `v1`, `v2`
type SnmpConfigTrapVersionEnum string

const (
	SnmpConfigTrapVersionEnum_ALL SnmpConfigTrapVersionEnum = "all"
	SnmpConfigTrapVersionEnum_V1  SnmpConfigTrapVersionEnum = "v1"
	SnmpConfigTrapVersionEnum_V2  SnmpConfigTrapVersionEnum = "v2"
)

// SnmpUsmEngineTypeEnum is a string enum.
// SNMP engine type used for this USM configuration. enum: `local_engine`, `remote_engine`
type SnmpUsmEngineTypeEnum string

const (
	SnmpUsmEngineTypeEnum_LOCALENGINE  SnmpUsmEngineTypeEnum = "local_engine"
	SnmpUsmEngineTypeEnum_REMOTEENGINE SnmpUsmEngineTypeEnum = "remote_engine"
)

// SnmpUsmUserAuthenticationTypeEnum is a string enum.
// sha224, sha256, sha384, sha512 are supported in 21.1 and newer release. enum: `authentication-md5`, `authentication-none`, `authentication-sha`, `authentication-sha224`, `authentication-sha256`, `authentication-sha384`, `authentication-sha512`
type SnmpUsmUserAuthenticationTypeEnum string

const (
	SnmpUsmUserAuthenticationTypeEnum_AUTHENTICATIONMD5    SnmpUsmUserAuthenticationTypeEnum = "authentication-md5"
	SnmpUsmUserAuthenticationTypeEnum_AUTHENTICATIONNONE   SnmpUsmUserAuthenticationTypeEnum = "authentication-none"
	SnmpUsmUserAuthenticationTypeEnum_AUTHENTICATIONSHA    SnmpUsmUserAuthenticationTypeEnum = "authentication-sha"
	SnmpUsmUserAuthenticationTypeEnum_AUTHENTICATIONSHA224 SnmpUsmUserAuthenticationTypeEnum = "authentication-sha224"
	SnmpUsmUserAuthenticationTypeEnum_AUTHENTICATIONSHA256 SnmpUsmUserAuthenticationTypeEnum = "authentication-sha256"
	SnmpUsmUserAuthenticationTypeEnum_AUTHENTICATIONSHA384 SnmpUsmUserAuthenticationTypeEnum = "authentication-sha384"
	SnmpUsmUserAuthenticationTypeEnum_AUTHENTICATIONSHA512 SnmpUsmUserAuthenticationTypeEnum = "authentication-sha512"
)

// SnmpUsmUserEncryptionTypeEnum is a string enum.
// enum: `privacy-3des`, `privacy-aes128`, `privacy-des`, `privacy-none`
type SnmpUsmUserEncryptionTypeEnum string

const (
	SnmpUsmUserEncryptionTypeEnum_PRIVACY3DES   SnmpUsmUserEncryptionTypeEnum = "privacy-3des"
	SnmpUsmUserEncryptionTypeEnum_PRIVACYAES128 SnmpUsmUserEncryptionTypeEnum = "privacy-aes128"
	SnmpUsmUserEncryptionTypeEnum_PRIVACYDES    SnmpUsmUserEncryptionTypeEnum = "privacy-des"
	SnmpUsmUserEncryptionTypeEnum_PRIVACYNONE   SnmpUsmUserEncryptionTypeEnum = "privacy-none"
)

// SnmpVacmAccessItemPrefixListItemLevelEnum is a string enum.
// enum: `authentication`, `none`, `privacy`
type SnmpVacmAccessItemPrefixListItemLevelEnum string

const (
	SnmpVacmAccessItemPrefixListItemLevelEnum_AUTHENTICATION SnmpVacmAccessItemPrefixListItemLevelEnum = "authentication"
	SnmpVacmAccessItemPrefixListItemLevelEnum_NONE           SnmpVacmAccessItemPrefixListItemLevelEnum = "none"
	SnmpVacmAccessItemPrefixListItemLevelEnum_PRIVACY        SnmpVacmAccessItemPrefixListItemLevelEnum = "privacy"
)

// SnmpVacmAccessItemPrefixListItemModelEnum is a string enum.
// enum: `any`, `usm`, `v1`, `v2c`
type SnmpVacmAccessItemPrefixListItemModelEnum string

const (
	SnmpVacmAccessItemPrefixListItemModelEnum_ANY SnmpVacmAccessItemPrefixListItemModelEnum = "any"
	SnmpVacmAccessItemPrefixListItemModelEnum_USM SnmpVacmAccessItemPrefixListItemModelEnum = "usm"
	SnmpVacmAccessItemPrefixListItemModelEnum_V1  SnmpVacmAccessItemPrefixListItemModelEnum = "v1"
	SnmpVacmAccessItemPrefixListItemModelEnum_V2C SnmpVacmAccessItemPrefixListItemModelEnum = "v2c"
)

// SnmpVacmAccessItemTypeEnum is a string enum.
// VACM context matching type for this access rule. enum: `context_prefix`, `default_context_prefix`
type SnmpVacmAccessItemTypeEnum string

const (
	SnmpVacmAccessItemTypeEnum_CONTEXTPREFIX        SnmpVacmAccessItemTypeEnum = "context_prefix"
	SnmpVacmAccessItemTypeEnum_DEFAULTCONTEXTPREFIX SnmpVacmAccessItemTypeEnum = "default_context_prefix"
)

// SnmpVacmSecurityModelEnum is a string enum.
// enum: `usm`, `v1`, `v2c`
type SnmpVacmSecurityModelEnum string

const (
	SnmpVacmSecurityModelEnum_USM SnmpVacmSecurityModelEnum = "usm"
	SnmpVacmSecurityModelEnum_V1  SnmpVacmSecurityModelEnum = "v1"
	SnmpVacmSecurityModelEnum_V2C SnmpVacmSecurityModelEnum = "v2c"
)

// Snmpv3ConfigNotifyTypeEnum is a string enum.
// Delivery mode for this SNMPv3 notification, such as trap or inform. enum: `inform`, `trap`
type Snmpv3ConfigNotifyTypeEnum string

const (
	Snmpv3ConfigNotifyTypeEnum_INFORM Snmpv3ConfigNotifyTypeEnum = "inform"
	Snmpv3ConfigNotifyTypeEnum_TRAP   Snmpv3ConfigNotifyTypeEnum = "trap"
)

// Snmpv3ConfigTargetParamMessProcessModelEnum is a string enum.
// enum: `v1`, `v2c`, `v3`
type Snmpv3ConfigTargetParamMessProcessModelEnum string

const (
	Snmpv3ConfigTargetParamMessProcessModelEnum_V1  Snmpv3ConfigTargetParamMessProcessModelEnum = "v1"
	Snmpv3ConfigTargetParamMessProcessModelEnum_V2C Snmpv3ConfigTargetParamMessProcessModelEnum = "v2c"
	Snmpv3ConfigTargetParamMessProcessModelEnum_V3  Snmpv3ConfigTargetParamMessProcessModelEnum = "v3"
)

// Snmpv3ConfigTargetParamSecurityLevelEnum is a string enum.
// enum: `authentication`, `none`, `privacy`
type Snmpv3ConfigTargetParamSecurityLevelEnum string

const (
	Snmpv3ConfigTargetParamSecurityLevelEnum_AUTHENTICATION Snmpv3ConfigTargetParamSecurityLevelEnum = "authentication"
	Snmpv3ConfigTargetParamSecurityLevelEnum_NONE           Snmpv3ConfigTargetParamSecurityLevelEnum = "none"
	Snmpv3ConfigTargetParamSecurityLevelEnum_PRIVACY        Snmpv3ConfigTargetParamSecurityLevelEnum = "privacy"
)

// Snmpv3ConfigTargetParamSecurityModelEnum is a string enum.
// enum: `usm`, `v1`, `v2c`
type Snmpv3ConfigTargetParamSecurityModelEnum string

const (
	Snmpv3ConfigTargetParamSecurityModelEnum_USM Snmpv3ConfigTargetParamSecurityModelEnum = "usm"
	Snmpv3ConfigTargetParamSecurityModelEnum_V1  Snmpv3ConfigTargetParamSecurityModelEnum = "v1"
	Snmpv3ConfigTargetParamSecurityModelEnum_V2C Snmpv3ConfigTargetParamSecurityModelEnum = "v2c"
)

// SpectrumAnalysisBandEnum is a string enum.
// Band for spectrum analysis. enum: `24`, `5`, `6`
type SpectrumAnalysisBandEnum string

const (
	SpectrumAnalysisBandEnum_ENUM24 SpectrumAnalysisBandEnum = "24"
	SpectrumAnalysisBandEnum_ENUM5  SpectrumAnalysisBandEnum = "5"
	SpectrumAnalysisBandEnum_ENUM6  SpectrumAnalysisBandEnum = "6"
)

// SpectrumAnalysisFormatEnum is a string enum.
// Format of the spectrum analysis data. enum: `json`, `stream`
type SpectrumAnalysisFormatEnum string

const (
	SpectrumAnalysisFormatEnum_JSON   SpectrumAnalysisFormatEnum = "json"
	SpectrumAnalysisFormatEnum_STREAM SpectrumAnalysisFormatEnum = "stream"
)

// SslProxyCiphersCategoryEnum is a string enum.
// enum: `medium`, `strong`, `weak`
type SslProxyCiphersCategoryEnum string

const (
	SslProxyCiphersCategoryEnum_MEDIUM SslProxyCiphersCategoryEnum = "medium"
	SslProxyCiphersCategoryEnum_STRONG SslProxyCiphersCategoryEnum = "strong"
	SslProxyCiphersCategoryEnum_WEAK   SslProxyCiphersCategoryEnum = "weak"
)

// SsoIdpSignAlgoEnum is a string enum.
// Required if `idp_type`==`saml`, Signing algorithm for SAML Assertion. enum: `sha1`, `sha256`, `sha384`, `sha512`
type SsoIdpSignAlgoEnum string

const (
	SsoIdpSignAlgoEnum_SHA1   SsoIdpSignAlgoEnum = "sha1"
	SsoIdpSignAlgoEnum_SHA256 SsoIdpSignAlgoEnum = "sha256"
	SsoIdpSignAlgoEnum_SHA384 SsoIdpSignAlgoEnum = "sha384"
	SsoIdpSignAlgoEnum_SHA512 SsoIdpSignAlgoEnum = "sha512"
)

// SsoIdpTypeEnum is a string enum.
// SSO IDP Type:
// * For Admin SSO, enum: `saml`
// * For NAC SSO, enum: `ldap`, `mxedge_proxy`, `oauth`, `openroaming`
type SsoIdpTypeEnum string

const (
	SsoIdpTypeEnum_LDAP        SsoIdpTypeEnum = "ldap"
	SsoIdpTypeEnum_MXEDGEPROXY SsoIdpTypeEnum = "mxedge_proxy"
	SsoIdpTypeEnum_OAUTH       SsoIdpTypeEnum = "oauth"
	SsoIdpTypeEnum_SAML        SsoIdpTypeEnum = "saml"
	SsoIdpTypeEnum_OPENROAMING SsoIdpTypeEnum = "openroaming"
)

// SsoLdapTypeEnum is a string enum.
// if `idp_type`==`ldap`. enum: `azure`, `custom`, `google`, `okta`, `ping_identity`
type SsoLdapTypeEnum string

const (
	SsoLdapTypeEnum_AZURE  SsoLdapTypeEnum = "azure"
	SsoLdapTypeEnum_CUSTOM SsoLdapTypeEnum = "custom"
	SsoLdapTypeEnum_GOOGLE SsoLdapTypeEnum = "google"
	SsoLdapTypeEnum_OKTA   SsoLdapTypeEnum = "okta"
)

// SsoNameidFormatEnum is a string enum.
// if `idp_type`==`saml`. enum: `email`, `unspecified`
type SsoNameidFormatEnum string

const (
	SsoNameidFormatEnum_EMAIL       SsoNameidFormatEnum = "email"
	SsoNameidFormatEnum_UNSPECIFIED SsoNameidFormatEnum = "unspecified"
)

// SsoOauthTypeEnum is a string enum.
// if `idp_type`==`oauth`. enum: `azure`, `azure-gov`, `okta`, `ping_identity`
type SsoOauthTypeEnum string

const (
	SsoOauthTypeEnum_AZURE        SsoOauthTypeEnum = "azure"
	SsoOauthTypeEnum_AZUREGOV     SsoOauthTypeEnum = "azure-gov"
	SsoOauthTypeEnum_STANDARDS    SsoOauthTypeEnum = "standards"
	SsoOauthTypeEnum_OKTA         SsoOauthTypeEnum = "okta"
	SsoOauthTypeEnum_PINGIDENTITY SsoOauthTypeEnum = "ping_identity"
)

// SsrUpgradeChannelEnum is a string enum.
// upgrade channel to follow. enum: `alpha`, `beta`, `stable`
type SsrUpgradeChannelEnum string

const (
	SsrUpgradeChannelEnum_ALPHA  SsrUpgradeChannelEnum = "alpha"
	SsrUpgradeChannelEnum_BETA   SsrUpgradeChannelEnum = "beta"
	SsrUpgradeChannelEnum_STABLE SsrUpgradeChannelEnum = "stable"
)

// SsrUpgradeStrategyEnum is a string enum.
// enum:
// * `big_bang`: upgrade all at once
// * `serial`: one at a time
type SsrUpgradeStrategyEnum string

const (
	SsrUpgradeStrategyEnum_BIGBANG SsrUpgradeStrategyEnum = "big_bang"
	SsrUpgradeStrategyEnum_SERIAL  SsrUpgradeStrategyEnum = "serial"
)

// SsrVersionChannelEnum is a string enum.
// enum: `stable`, `beta`, `alpha`
type SsrVersionChannelEnum string

const (
	SsrVersionChannelEnum_ALPHA  SsrVersionChannelEnum = "alpha"
	SsrVersionChannelEnum_BETA   SsrVersionChannelEnum = "beta"
	SsrVersionChannelEnum_STABLE SsrVersionChannelEnum = "stable"
)

// StatDeviceStatusFilterEnum is a string enum.
// enum: `all`, `connected`, `disconnected`
type StatDeviceStatusFilterEnum string

const (
	StatDeviceStatusFilterEnum_ALL          StatDeviceStatusFilterEnum = "all"
	StatDeviceStatusFilterEnum_CONNECTED    StatDeviceStatusFilterEnum = "connected"
	StatDeviceStatusFilterEnum_DISCONNECTED StatDeviceStatusFilterEnum = "disconnected"
)

// StatsApGpsStatSrcEnum is a string enum.
// The origin of the GPS data. enum: `gps`: from this device GPS estimates, `other_aps` from neighboring devices GPS estimates. Note: API responses may return `other_aps` which should be treated as `other_ap`
type StatsApGpsStatSrcEnum string

const (
	StatsApGpsStatSrcEnum_GPS      StatsApGpsStatSrcEnum = "gps"
	StatsApGpsStatSrcEnum_OTHERAP  StatsApGpsStatSrcEnum = "other_ap"
	StatsApGpsStatSrcEnum_OTHERAPS StatsApGpsStatSrcEnum = "other_aps"
)

// StatsMxtunnelStateEnum is a string enum.
// enum: `established`, `established_with_sessions`, `idle`, `wait-ctrl-conn`, `wait-ctrl-reply`
type StatsMxtunnelStateEnum string

const (
	StatsMxtunnelStateEnum_ESTABLISHED             StatsMxtunnelStateEnum = "established"
	StatsMxtunnelStateEnum_ESTABLISHEDWITHSESSIONS StatsMxtunnelStateEnum = "established_with_sessions"
	StatsMxtunnelStateEnum_IDLE                    StatsMxtunnelStateEnum = "idle"
	StatsMxtunnelStateEnum_WAITCTRLCONN            StatsMxtunnelStateEnum = "wait-ctrl-conn"
	StatsMxtunnelStateEnum_WAITCTRLREPLY           StatsMxtunnelStateEnum = "wait-ctrl-reply"
)

// StatsSwitchPortPoeModeEnum is a string enum.
// enum: `802.3af`, `802.3at`, `802.3bt`
type StatsSwitchPortPoeModeEnum string

const (
	StatsSwitchPortPoeModeEnum_ENUM8023AF StatsSwitchPortPoeModeEnum = "802.3af"
	StatsSwitchPortPoeModeEnum_ENUM8023AT StatsSwitchPortPoeModeEnum = "802.3at"
	StatsSwitchPortPoeModeEnum_ENUM8023BT StatsSwitchPortPoeModeEnum = "802.3bt"
)

// StatsSwitchPortTypeEnum is a string enum.
// device type. enum: `ap`, `ble`, `gateway`, `mxedge`, `nac`, `switch`
type StatsSwitchPortTypeEnum string

const (
	StatsSwitchPortTypeEnum_AP         StatsSwitchPortTypeEnum = "ap"
	StatsSwitchPortTypeEnum_BLE        StatsSwitchPortTypeEnum = "ble"
	StatsSwitchPortTypeEnum_GATEWAY    StatsSwitchPortTypeEnum = "gateway"
	StatsSwitchPortTypeEnum_MXEDGE     StatsSwitchPortTypeEnum = "mxedge"
	StatsSwitchPortTypeEnum_NAC        StatsSwitchPortTypeEnum = "nac"
	StatsSwitchPortTypeEnum_ENUMSWITCH StatsSwitchPortTypeEnum = "switch"
)

// StatsWxruleActionEnum is a string enum.
// Allow or block behavior enforced by this WxLAN rule. enum: `allow`, `block`
type StatsWxruleActionEnum string

const (
	StatsWxruleActionEnum_ALLOW StatsWxruleActionEnum = "allow"
	StatsWxruleActionEnum_BLOCK StatsWxruleActionEnum = "block"
)

// SupportContractStatusEnum is a string enum.
// Service contract status. enum: `Active`, `Declined`, `EOL`, `Service Available`
type SupportContractStatusEnum string

const (
	SupportContractStatusEnum_ACTIVE               SupportContractStatusEnum = "Active"
	SupportContractStatusEnum_DECLINED             SupportContractStatusEnum = "Declined"
	SupportContractStatusEnum_EOL                  SupportContractStatusEnum = "EOL"
	SupportContractStatusEnum_ENUMSERVICEAVAILABLE SupportContractStatusEnum = "Service Available"
)

// SuppressedAlarmScopeEnum is a string enum.
// level of scope. enum: `org`, `site`
type SuppressedAlarmScopeEnum string

const (
	SuppressedAlarmScopeEnum_ORG  SuppressedAlarmScopeEnum = "org"
	SuppressedAlarmScopeEnum_SITE SuppressedAlarmScopeEnum = "site"
)

// SwRoutingPolicyTermMatchingProtocolEnum is a string enum.
// enum: `bgp`, `direct`, `evpn`, `ospf`, `static`
type SwRoutingPolicyTermMatchingProtocolEnum string

const (
	SwRoutingPolicyTermMatchingProtocolEnum_BGP    SwRoutingPolicyTermMatchingProtocolEnum = "bgp"
	SwRoutingPolicyTermMatchingProtocolEnum_DIRECT SwRoutingPolicyTermMatchingProtocolEnum = "direct"
	SwRoutingPolicyTermMatchingProtocolEnum_EVPN   SwRoutingPolicyTermMatchingProtocolEnum = "evpn"
	SwRoutingPolicyTermMatchingProtocolEnum_OSPF   SwRoutingPolicyTermMatchingProtocolEnum = "ospf"
	SwRoutingPolicyTermMatchingProtocolEnum_STATIC SwRoutingPolicyTermMatchingProtocolEnum = "static"
)

// SwitchBgpConfigHoldTimeZeroEnum is a int enum.
// BGP hold time value of 0
type SwitchBgpConfigHoldTimeZeroEnum int

const (
	SwitchBgpConfigHoldTimeZeroEnum_ENUM0 SwitchBgpConfigHoldTimeZeroEnum = 0
)

// SwitchBgpConfigTypeEnum is a string enum.
// BGP session type for this switch BGP configuration. enum: `external`, `internal`
type SwitchBgpConfigTypeEnum string

const (
	SwitchBgpConfigTypeEnum_EXTERNAL SwitchBgpConfigTypeEnum = "external"
	SwitchBgpConfigTypeEnum_INTERNAL SwitchBgpConfigTypeEnum = "internal"
)

// SwitchDhcpdConfigTypeEnum is a string enum.
// enum: `none`, `relay` (DHCP Relay), `server` (DHCP Server)
type SwitchDhcpdConfigTypeEnum string

const (
	SwitchDhcpdConfigTypeEnum_NONE   SwitchDhcpdConfigTypeEnum = "none"
	SwitchDhcpdConfigTypeEnum_RELAY  SwitchDhcpdConfigTypeEnum = "relay"
	SwitchDhcpdConfigTypeEnum_SERVER SwitchDhcpdConfigTypeEnum = "server"
)

// SwitchIotPortAlarmClassEnum is a string enum.
// Alarm class for the switch iot port in. enum: `minor`, `major`
type SwitchIotPortAlarmClassEnum string

const (
	SwitchIotPortAlarmClassEnum_MINOR SwitchIotPortAlarmClassEnum = "minor"
	SwitchIotPortAlarmClassEnum_MAJOR SwitchIotPortAlarmClassEnum = "major"
)

// SwitchIotPortInputSrcEnum is a string enum.
// Only for "OUT" ports, input source for the switch iot port out. enum: `IN0`, `IN1`
type SwitchIotPortInputSrcEnum string

const (
	SwitchIotPortInputSrcEnum_IN0 SwitchIotPortInputSrcEnum = "IN0"
	SwitchIotPortInputSrcEnum_IN1 SwitchIotPortInputSrcEnum = "IN1"
)

// SwitchMetricScopeEnum is a string enum.
// Scope level used when querying switch metrics. enum: `site`, `switch`
type SwitchMetricScopeEnum string

const (
	SwitchMetricScopeEnum_SITE       SwitchMetricScopeEnum = "site"
	SwitchMetricScopeEnum_ENUMSWITCH SwitchMetricScopeEnum = "switch"
)

// SwitchMetricTypeEnum is a string enum.
// Switch metric type requested for active port summaries. enum: `active_ports_summary`
type SwitchMetricTypeEnum string

const (
	SwitchMetricTypeEnum_ACTIVEPORTSSUMMARY SwitchMetricTypeEnum = "active_ports_summary"
)

// SwitchNetworkMulticastIgmpVersionEnum is a string enum.
// IGMP version. '2' (default, ASM/IGMPv2) / '3' (SSM/IGMPv3)
type SwitchNetworkMulticastIgmpVersionEnum string

const (
	SwitchNetworkMulticastIgmpVersionEnum_ENUM2 SwitchNetworkMulticastIgmpVersionEnum = "2"
	SwitchNetworkMulticastIgmpVersionEnum_ENUM3 SwitchNetworkMulticastIgmpVersionEnum = "3"
)

// SwitchPortLocalUsageDot1xEnum is a string enum.
// if dot1x is desired, set to dot1x. enum: `dot1x`
type SwitchPortLocalUsageDot1xEnum string

const (
	SwitchPortLocalUsageDot1xEnum_DOT1X SwitchPortLocalUsageDot1xEnum = "dot1x"
)

// SwitchPortLocalUsageDuplexEnum is a string enum.
// link connection mode. enum: `auto`, `full`, `half`
type SwitchPortLocalUsageDuplexEnum string

const (
	SwitchPortLocalUsageDuplexEnum_AUTO SwitchPortLocalUsageDuplexEnum = "auto"
	SwitchPortLocalUsageDuplexEnum_FULL SwitchPortLocalUsageDuplexEnum = "full"
	SwitchPortLocalUsageDuplexEnum_HALF SwitchPortLocalUsageDuplexEnum = "half"
)

// SwitchPortLocalUsageMacAuthProtocolEnum is a string enum.
// Only if `enable_mac_auth` ==`true`. When Mist NAC is enabled, this is forced to `pap`, unless the Org `mist_nac.enable_eap_md5_for_mab` setting is enabled: in that case `eap-md5` is kept and the port still performs MAB (mac-radius) but sends the request as EAP-MD5. enum: `eap-md5`, `eap-peap`, `pap`
type SwitchPortLocalUsageMacAuthProtocolEnum string

const (
	SwitchPortLocalUsageMacAuthProtocolEnum_EAPMD5  SwitchPortLocalUsageMacAuthProtocolEnum = "eap-md5"
	SwitchPortLocalUsageMacAuthProtocolEnum_EAPPEAP SwitchPortLocalUsageMacAuthProtocolEnum = "eap-peap"
	SwitchPortLocalUsageMacAuthProtocolEnum_PAP     SwitchPortLocalUsageMacAuthProtocolEnum = "pap"
)

// SwitchPortLocalUsageModeEnum is a string enum.
// enum: `access`, `inet`, `trunk`
type SwitchPortLocalUsageModeEnum string

const (
	SwitchPortLocalUsageModeEnum_ACCESS SwitchPortLocalUsageModeEnum = "access"
	SwitchPortLocalUsageModeEnum_INET   SwitchPortLocalUsageModeEnum = "inet"
	SwitchPortLocalUsageModeEnum_TRUNK  SwitchPortLocalUsageModeEnum = "trunk"
)

// SwitchPortUsageDot1xEnum is a string enum.
// Only if `mode`!=`dynamic`. If dot1x is desired, set to dot1x. enum: `dot1x`
type SwitchPortUsageDot1xEnum string

const (
	SwitchPortUsageDot1xEnum_DOT1X SwitchPortUsageDot1xEnum = "dot1x"
)

// SwitchPortUsageDuplexEnum is a string enum.
// Only if `mode`!=`dynamic`. Link connection mode. enum: `auto`, `full`, `half`
type SwitchPortUsageDuplexEnum string

const (
	SwitchPortUsageDuplexEnum_AUTO SwitchPortUsageDuplexEnum = "auto"
	SwitchPortUsageDuplexEnum_FULL SwitchPortUsageDuplexEnum = "full"
	SwitchPortUsageDuplexEnum_HALF SwitchPortUsageDuplexEnum = "half"
)

// SwitchPortUsageDuplexOverwriteEnum is a string enum.
// Link connection mode. enum: `auto`, `full`, `half`
type SwitchPortUsageDuplexOverwriteEnum string

const (
	SwitchPortUsageDuplexOverwriteEnum_AUTO SwitchPortUsageDuplexOverwriteEnum = "auto"
	SwitchPortUsageDuplexOverwriteEnum_FULL SwitchPortUsageDuplexOverwriteEnum = "full"
	SwitchPortUsageDuplexOverwriteEnum_HALF SwitchPortUsageDuplexOverwriteEnum = "half"
)

// SwitchPortUsageDynamicResetDefaultWhenEnum is a string enum.
// Only if `mode`==`dynamic` Control when the DPC port should be changed to the default port usage. enum: `link_down`, `none` (let the DPC port keep at the current port usage)
type SwitchPortUsageDynamicResetDefaultWhenEnum string

const (
	SwitchPortUsageDynamicResetDefaultWhenEnum_LINKDOWN SwitchPortUsageDynamicResetDefaultWhenEnum = "link_down"
	SwitchPortUsageDynamicResetDefaultWhenEnum_NONE     SwitchPortUsageDynamicResetDefaultWhenEnum = "none"
)

// SwitchPortUsageDynamicRuleSrcEnum is a string enum.
// enum: `link_peermac`, `lldp_chassis_id`, `lldp_hardware_revision`, `lldp_manufacturer_name`, `lldp_oui`, `lldp_serial_number`, `lldp_system_description`, `lldp_system_name`, `radius_dynamicfilter`, `radius_usermac`, `radius_username`
type SwitchPortUsageDynamicRuleSrcEnum string

const (
	SwitchPortUsageDynamicRuleSrcEnum_LINKPEERMAC           SwitchPortUsageDynamicRuleSrcEnum = "link_peermac"
	SwitchPortUsageDynamicRuleSrcEnum_LLDPCHASSISID         SwitchPortUsageDynamicRuleSrcEnum = "lldp_chassis_id"
	SwitchPortUsageDynamicRuleSrcEnum_LLDPHARDWAREREVISION  SwitchPortUsageDynamicRuleSrcEnum = "lldp_hardware_revision"
	SwitchPortUsageDynamicRuleSrcEnum_LLDPMANUFACTURERNAME  SwitchPortUsageDynamicRuleSrcEnum = "lldp_manufacturer_name"
	SwitchPortUsageDynamicRuleSrcEnum_LLDPOUI               SwitchPortUsageDynamicRuleSrcEnum = "lldp_oui"
	SwitchPortUsageDynamicRuleSrcEnum_LLDPSERIALNUMBER      SwitchPortUsageDynamicRuleSrcEnum = "lldp_serial_number"
	SwitchPortUsageDynamicRuleSrcEnum_LLDPSYSTEMDESCRIPTION SwitchPortUsageDynamicRuleSrcEnum = "lldp_system_description"
	SwitchPortUsageDynamicRuleSrcEnum_LLDPSYSTEMNAME        SwitchPortUsageDynamicRuleSrcEnum = "lldp_system_name"
	SwitchPortUsageDynamicRuleSrcEnum_RADIUSDYNAMICFILTER   SwitchPortUsageDynamicRuleSrcEnum = "radius_dynamicfilter"
	SwitchPortUsageDynamicRuleSrcEnum_RADIUSUSERMAC         SwitchPortUsageDynamicRuleSrcEnum = "radius_usermac"
	SwitchPortUsageDynamicRuleSrcEnum_RADIUSUSERNAME        SwitchPortUsageDynamicRuleSrcEnum = "radius_username"
)

// SwitchPortUsageFamilyEnum is a string enum.
// Switch platform(s) this port usage is applied to. enum: `aos`, `aoscx`, `all`, `junos`, `junos+aoscx`
type SwitchPortUsageFamilyEnum string

const (
	SwitchPortUsageFamilyEnum_AOS            SwitchPortUsageFamilyEnum = "aos"
	SwitchPortUsageFamilyEnum_AOSCX          SwitchPortUsageFamilyEnum = "aoscx"
	SwitchPortUsageFamilyEnum_ALL            SwitchPortUsageFamilyEnum = "all"
	SwitchPortUsageFamilyEnum_JUNOS          SwitchPortUsageFamilyEnum = "junos"
	SwitchPortUsageFamilyEnum_ENUMJUNOSAOSCX SwitchPortUsageFamilyEnum = "junos+aoscx"
)

// SwitchPortUsageMacAuthProtocolEnum is a string enum.
// Only if `mode`!=`dynamic` and `enable_mac_auth` ==`true`. When Mist NAC is enabled, this is forced to `pap`, unless the Org `mist_nac.enable_eap_md5_for_mab` setting is enabled: in that case `eap-md5` is kept and the port still performs MAB (mac-radius) but sends the request as EAP-MD5. enum: `eap-md5`, `eap-peap`, `pap`
type SwitchPortUsageMacAuthProtocolEnum string

const (
	SwitchPortUsageMacAuthProtocolEnum_EAPMD5  SwitchPortUsageMacAuthProtocolEnum = "eap-md5"
	SwitchPortUsageMacAuthProtocolEnum_EAPPEAP SwitchPortUsageMacAuthProtocolEnum = "eap-peap"
	SwitchPortUsageMacAuthProtocolEnum_PAP     SwitchPortUsageMacAuthProtocolEnum = "pap"
)

// SwitchPortUsageModeEnum is a string enum.
// `mode`==`dynamic` must only be used if the port usage name is `dynamic`. enum: `access`, `dynamic`, `inet`, `trunk`
type SwitchPortUsageModeEnum string

const (
	SwitchPortUsageModeEnum_ACCESS  SwitchPortUsageModeEnum = "access"
	SwitchPortUsageModeEnum_DYNAMIC SwitchPortUsageModeEnum = "dynamic"
	SwitchPortUsageModeEnum_INET    SwitchPortUsageModeEnum = "inet"
	SwitchPortUsageModeEnum_TRUNK   SwitchPortUsageModeEnum = "trunk"
)

// SwitchPortUsageSpeedEnum is a string enum.
// Only if `mode`!=`dynamic`, Port speed, default is auto to automatically negotiate speed enum: `100m`, `10m`, `1g`, `2.5g`, `5g`, `10g`, `25g`, `40g`, `100g`,`auto`
type SwitchPortUsageSpeedEnum string

const (
	SwitchPortUsageSpeedEnum_ENUM10M  SwitchPortUsageSpeedEnum = "10m"
	SwitchPortUsageSpeedEnum_ENUM100M SwitchPortUsageSpeedEnum = "100m"
	SwitchPortUsageSpeedEnum_ENUM1G   SwitchPortUsageSpeedEnum = "1g"
	SwitchPortUsageSpeedEnum_ENUM25G  SwitchPortUsageSpeedEnum = "2.5g"
	SwitchPortUsageSpeedEnum_ENUM5G   SwitchPortUsageSpeedEnum = "5g"
	SwitchPortUsageSpeedEnum_ENUM10G  SwitchPortUsageSpeedEnum = "10g"
	SwitchPortUsageSpeedEnum_ENUM25G1 SwitchPortUsageSpeedEnum = "25g"
	SwitchPortUsageSpeedEnum_ENUM40G  SwitchPortUsageSpeedEnum = "40g"
	SwitchPortUsageSpeedEnum_ENUM100G SwitchPortUsageSpeedEnum = "100g"
	SwitchPortUsageSpeedEnum_AUTO     SwitchPortUsageSpeedEnum = "auto"
)

// SwitchPortUsageSpeedOverwriteEnum is a string enum.
// Port Speed, default is auto to automatically negotiate speed enum: `100m`, `10m`, `1g`, `2.5g`, `5g`, `10g`, `25g`, `40g`, `100g`,`auto`
type SwitchPortUsageSpeedOverwriteEnum string

const (
	SwitchPortUsageSpeedOverwriteEnum_ENUM10M  SwitchPortUsageSpeedOverwriteEnum = "10m"
	SwitchPortUsageSpeedOverwriteEnum_ENUM100M SwitchPortUsageSpeedOverwriteEnum = "100m"
	SwitchPortUsageSpeedOverwriteEnum_ENUM1G   SwitchPortUsageSpeedOverwriteEnum = "1g"
	SwitchPortUsageSpeedOverwriteEnum_ENUM25G  SwitchPortUsageSpeedOverwriteEnum = "2.5g"
	SwitchPortUsageSpeedOverwriteEnum_ENUM5G   SwitchPortUsageSpeedOverwriteEnum = "5g"
	SwitchPortUsageSpeedOverwriteEnum_ENUM10G  SwitchPortUsageSpeedOverwriteEnum = "10g"
	SwitchPortUsageSpeedOverwriteEnum_ENUM25G1 SwitchPortUsageSpeedOverwriteEnum = "25g"
	SwitchPortUsageSpeedOverwriteEnum_ENUM40G  SwitchPortUsageSpeedOverwriteEnum = "40g"
	SwitchPortUsageSpeedOverwriteEnum_ENUM100G SwitchPortUsageSpeedOverwriteEnum = "100g"
	SwitchPortUsageSpeedOverwriteEnum_AUTO     SwitchPortUsageSpeedOverwriteEnum = "auto"
)

// SwitchRadiusConfigAuthServerSelectionEnum is a string enum.
// Selection strategy for RADIUS authentication servers. enum: `ordered`, `unordered`
type SwitchRadiusConfigAuthServerSelectionEnum string

const (
	SwitchRadiusConfigAuthServerSelectionEnum_ORDERED   SwitchRadiusConfigAuthServerSelectionEnum = "ordered"
	SwitchRadiusConfigAuthServerSelectionEnum_UNORDERED SwitchRadiusConfigAuthServerSelectionEnum = "unordered"
)

// SwitchVirtualChassisMemberVcRoleEnum is a string enum.
// Both vc_role master and backup will be matched to routing-engine role in Junos preprovisioned VC config. enum: `backup`, `linecard`, `master`
type SwitchVirtualChassisMemberVcRoleEnum string

const (
	SwitchVirtualChassisMemberVcRoleEnum_BACKUP   SwitchVirtualChassisMemberVcRoleEnum = "backup"
	SwitchVirtualChassisMemberVcRoleEnum_LINECARD SwitchVirtualChassisMemberVcRoleEnum = "linecard"
	SwitchVirtualChassisMemberVcRoleEnum_MASTER   SwitchVirtualChassisMemberVcRoleEnum = "master"
)

// SynthetictestConfigAggressivenessEnum is a string enum.
// Aggressiveness level for a synthetic test. enum: `auto`, `high`, `med`, `low`
type SynthetictestConfigAggressivenessEnum string

const (
	SynthetictestConfigAggressivenessEnum_AUTO SynthetictestConfigAggressivenessEnum = "auto"
	SynthetictestConfigAggressivenessEnum_HIGH SynthetictestConfigAggressivenessEnum = "high"
	SynthetictestConfigAggressivenessEnum_MED  SynthetictestConfigAggressivenessEnum = "med"
	SynthetictestConfigAggressivenessEnum_LOW  SynthetictestConfigAggressivenessEnum = "low"
)

// SynthetictestConfigCustomProbeTypeEnum is a string enum.
// enum: `application`, `curl`, `icmp`, `reachability`, `tcp`
type SynthetictestConfigCustomProbeTypeEnum string

const (
	SynthetictestConfigCustomProbeTypeEnum_APPLICATION  SynthetictestConfigCustomProbeTypeEnum = "application"
	SynthetictestConfigCustomProbeTypeEnum_CURL         SynthetictestConfigCustomProbeTypeEnum = "curl"
	SynthetictestConfigCustomProbeTypeEnum_ICMP         SynthetictestConfigCustomProbeTypeEnum = "icmp"
	SynthetictestConfigCustomProbeTypeEnum_REACHABILITY SynthetictestConfigCustomProbeTypeEnum = "reachability"
	SynthetictestConfigCustomProbeTypeEnum_TCP          SynthetictestConfigCustomProbeTypeEnum = "tcp"
)

// SynthetictestDeviceProtocolEnum is a string enum.
// If `type`==`lan_connectivity`. Protocol or protocol combination used by the LAN connectivity test. enum: `ping`, `traceroute`, `ping+traceroute`
type SynthetictestDeviceProtocolEnum string

const (
	SynthetictestDeviceProtocolEnum_PING               SynthetictestDeviceProtocolEnum = "ping"
	SynthetictestDeviceProtocolEnum_ENUMPINGTRACEROUTE SynthetictestDeviceProtocolEnum = "ping+traceroute"
	SynthetictestDeviceProtocolEnum_TRACEROUTE         SynthetictestDeviceProtocolEnum = "traceroute"
)

// SynthetictestProtocolEnum is a string enum.
// Protocol used by a synthetic test probe. enum: `ping`, `traceroute`
type SynthetictestProtocolEnum string

const (
	SynthetictestProtocolEnum_PING       SynthetictestProtocolEnum = "ping"
	SynthetictestProtocolEnum_TRACEROUTE SynthetictestProtocolEnum = "traceroute"
)

// SynthetictestTypeEnum is a string enum.
// enum: `arp`, `curl`, `dhcp`, `dhcp6`, `dns`, `lan_connectivity`, `radius`, `speedtest`
type SynthetictestTypeEnum string

const (
	SynthetictestTypeEnum_ARP             SynthetictestTypeEnum = "arp"
	SynthetictestTypeEnum_CURL            SynthetictestTypeEnum = "curl"
	SynthetictestTypeEnum_DHCP            SynthetictestTypeEnum = "dhcp"
	SynthetictestTypeEnum_DHCP6           SynthetictestTypeEnum = "dhcp6"
	SynthetictestTypeEnum_DNS             SynthetictestTypeEnum = "dns"
	SynthetictestTypeEnum_LANCONNECTIVITY SynthetictestTypeEnum = "lan_connectivity"
	SynthetictestTypeEnum_RADIUS          SynthetictestTypeEnum = "radius"
	SynthetictestTypeEnum_SPEEDTEST       SynthetictestTypeEnum = "speedtest"
)

// TacacsDefaultRoleEnum is a string enum.
// enum: `admin`, `helpdesk`, `none`, `read`
type TacacsDefaultRoleEnum string

const (
	TacacsDefaultRoleEnum_ADMIN    TacacsDefaultRoleEnum = "admin"
	TacacsDefaultRoleEnum_HELPDESK TacacsDefaultRoleEnum = "helpdesk"
	TacacsDefaultRoleEnum_NONE     TacacsDefaultRoleEnum = "none"
	TacacsDefaultRoleEnum_READ     TacacsDefaultRoleEnum = "read"
)

// TestCradlepointLastStatusEnum is a string enum.
// status of integration detected during last sync. enum: `active`, `inactive`
type TestCradlepointLastStatusEnum string

const (
	TestCradlepointLastStatusEnum_ACTIVE   TestCradlepointLastStatusEnum = "active"
	TestCradlepointLastStatusEnum_INACTIVE TestCradlepointLastStatusEnum = "inactive"
)

// TicketStatusEnum is a string enum.
// Ticket status. enum: `closed`, `open`, `pending`, `solved`. `open` means Mist is working on it, `pending` means requester attention is needed, `solved` means Mist considers it resolved but it can still be updated or rated, and `closed` means it is archived
type TicketStatusEnum string

const (
	TicketStatusEnum_CLOSED  TicketStatusEnum = "closed"
	TicketStatusEnum_OPEN    TicketStatusEnum = "open"
	TicketStatusEnum_PENDING TicketStatusEnum = "pending"
	TicketStatusEnum_SOLVED  TicketStatusEnum = "solved"
)

// TroubleshootTypeEnum is a string enum.
// enum: `wan`, `wired`, `wireless`
type TroubleshootTypeEnum string

const (
	TroubleshootTypeEnum_WAN      TroubleshootTypeEnum = "wan"
	TroubleshootTypeEnum_WIRED    TroubleshootTypeEnum = "wired"
	TroubleshootTypeEnum_WIRELESS TroubleshootTypeEnum = "wireless"
)

// TunnelConfigAuthAlgoEnum is a string enum.
// enum: `md5`, `sha1`, `sha2`
type TunnelConfigAuthAlgoEnum string

const (
	TunnelConfigAuthAlgoEnum_MD5  TunnelConfigAuthAlgoEnum = "md5"
	TunnelConfigAuthAlgoEnum_SHA1 TunnelConfigAuthAlgoEnum = "sha1"
	TunnelConfigAuthAlgoEnum_SHA2 TunnelConfigAuthAlgoEnum = "sha2"
)

// TunnelConfigAutoProvisionProviderEnum is a string enum.
// Tunnel provider used for automatic endpoint provisioning. enum: `jse-ipsec`, `zscaler-ipsec`
type TunnelConfigAutoProvisionProviderEnum string

const (
	TunnelConfigAutoProvisionProviderEnum_JSEIPSEC     TunnelConfigAutoProvisionProviderEnum = "jse-ipsec"
	TunnelConfigAutoProvisionProviderEnum_ZSCALERIPSEC TunnelConfigAutoProvisionProviderEnum = "zscaler-ipsec"
)

// TunnelConfigDhGroupEnum is a string enum.
// Only if `provider`==`custom-ipsec`. Diffie-Hellman group for IPsec phase 2. enum: `1`, `14`, `15`, `16`, `19`, `2`, `20`, `21`, `24`, `5`. `14` is the default 2048-bit group; `19`, `20`, `21`, and `24` are ECP groups
type TunnelConfigDhGroupEnum string

const (
	TunnelConfigDhGroupEnum_ENUM1  TunnelConfigDhGroupEnum = "1"
	TunnelConfigDhGroupEnum_ENUM14 TunnelConfigDhGroupEnum = "14"
	TunnelConfigDhGroupEnum_ENUM15 TunnelConfigDhGroupEnum = "15"
	TunnelConfigDhGroupEnum_ENUM16 TunnelConfigDhGroupEnum = "16"
	TunnelConfigDhGroupEnum_ENUM19 TunnelConfigDhGroupEnum = "19"
	TunnelConfigDhGroupEnum_ENUM2  TunnelConfigDhGroupEnum = "2"
	TunnelConfigDhGroupEnum_ENUM20 TunnelConfigDhGroupEnum = "20"
	TunnelConfigDhGroupEnum_ENUM21 TunnelConfigDhGroupEnum = "21"
	TunnelConfigDhGroupEnum_ENUM24 TunnelConfigDhGroupEnum = "24"
	TunnelConfigDhGroupEnum_ENUM5  TunnelConfigDhGroupEnum = "5"
)

// TunnelConfigEncAlgoEnum is a string enum.
// enum: `3des`, `aes128`, `aes256`, `aes_gcm128`, `aes_gcm256`
type TunnelConfigEncAlgoEnum string

const (
	TunnelConfigEncAlgoEnum_ENUM3DES  TunnelConfigEncAlgoEnum = "3des"
	TunnelConfigEncAlgoEnum_AES128    TunnelConfigEncAlgoEnum = "aes128"
	TunnelConfigEncAlgoEnum_AES256    TunnelConfigEncAlgoEnum = "aes256"
	TunnelConfigEncAlgoEnum_AESGCM128 TunnelConfigEncAlgoEnum = "aes_gcm128"
	TunnelConfigEncAlgoEnum_AESGCM256 TunnelConfigEncAlgoEnum = "aes_gcm256"
)

// TunnelConfigIkeDhGroupEnum is a string enum.
// Diffie-Hellman group for IKE phase 1. enum: `1`, `14`, `15`, `16`, `19`, `2`, `20`, `21`, `24`, `5`. `14` is the default 2048-bit group; `19`, `20`, `21`, and `24` are ECP groups
type TunnelConfigIkeDhGroupEnum string

const (
	TunnelConfigIkeDhGroupEnum_ENUM1  TunnelConfigIkeDhGroupEnum = "1"
	TunnelConfigIkeDhGroupEnum_ENUM14 TunnelConfigIkeDhGroupEnum = "14"
	TunnelConfigIkeDhGroupEnum_ENUM15 TunnelConfigIkeDhGroupEnum = "15"
	TunnelConfigIkeDhGroupEnum_ENUM16 TunnelConfigIkeDhGroupEnum = "16"
	TunnelConfigIkeDhGroupEnum_ENUM19 TunnelConfigIkeDhGroupEnum = "19"
	TunnelConfigIkeDhGroupEnum_ENUM2  TunnelConfigIkeDhGroupEnum = "2"
	TunnelConfigIkeDhGroupEnum_ENUM20 TunnelConfigIkeDhGroupEnum = "20"
	TunnelConfigIkeDhGroupEnum_ENUM21 TunnelConfigIkeDhGroupEnum = "21"
	TunnelConfigIkeDhGroupEnum_ENUM24 TunnelConfigIkeDhGroupEnum = "24"
	TunnelConfigIkeDhGroupEnum_ENUM5  TunnelConfigIkeDhGroupEnum = "5"
)

// TunnelConfigIkeModeEnum is a string enum.
// Only if `provider`==`custom-ipsec`. enum: `aggressive`, `main`
type TunnelConfigIkeModeEnum string

const (
	TunnelConfigIkeModeEnum_AGGRESSIVE TunnelConfigIkeModeEnum = "aggressive"
	TunnelConfigIkeModeEnum_MAIN       TunnelConfigIkeModeEnum = "main"
)

// TunnelConfigProbeTypeEnum is a string enum.
// Protocol used by the custom IPsec tunnel health probe. `http` is deprecated — use `probe_ips`/`probe_hostnames` for ICMP probes and `probe_http` for HTTP probes instead. enum: `http`, `icmp`
type TunnelConfigProbeTypeEnum string

const (
	TunnelConfigProbeTypeEnum_HTTP TunnelConfigProbeTypeEnum = "http"
	TunnelConfigProbeTypeEnum_ICMP TunnelConfigProbeTypeEnum = "icmp"
)

// TunnelConfigProtocolEnum is a string enum.
// Only if `provider`==`custom-ipsec`. enum: `gre`, `ipsec`
type TunnelConfigProtocolEnum string

const (
	TunnelConfigProtocolEnum_GRE   TunnelConfigProtocolEnum = "gre"
	TunnelConfigProtocolEnum_IPSEC TunnelConfigProtocolEnum = "ipsec"
)

// TunnelConfigProviderEnum is a string enum.
// Only if `auto_provision.enabled`==`false`. enum: `custom-ipsec`, `custom-gre`, `jse-ipsec`, `prisma-ipsec`, `zscaler-gre`, `zscaler-ipsec`
type TunnelConfigProviderEnum string

const (
	TunnelConfigProviderEnum_CUSTOMIPSEC  TunnelConfigProviderEnum = "custom-ipsec"
	TunnelConfigProviderEnum_CUSTOMGRE    TunnelConfigProviderEnum = "custom-gre"
	TunnelConfigProviderEnum_JSEIPSEC     TunnelConfigProviderEnum = "jse-ipsec"
	TunnelConfigProviderEnum_PRISMAIPSEC  TunnelConfigProviderEnum = "prisma-ipsec"
	TunnelConfigProviderEnum_ZSCALERGRE   TunnelConfigProviderEnum = "zscaler-gre"
	TunnelConfigProviderEnum_ZSCALERIPSEC TunnelConfigProviderEnum = "zscaler-ipsec"
)

// TunnelConfigTunnelModeEnum is a string enum.
// Required if `provider`==`zscaler-gre`, `provider`==`jse-ipsec`. enum: `active-active`, `active-standby`
type TunnelConfigTunnelModeEnum string

const (
	TunnelConfigTunnelModeEnum_ACTIVEACTIVE  TunnelConfigTunnelModeEnum = "active-active"
	TunnelConfigTunnelModeEnum_ACTIVESTANDBY TunnelConfigTunnelModeEnum = "active-standby"
)

// TunnelConfigVersionEnum is a string enum.
// Only if `provider`==`custom-gre` or `provider`==`custom-ipsec`. enum: `1`, `2`
type TunnelConfigVersionEnum string

const (
	TunnelConfigVersionEnum_ENUM1 TunnelConfigVersionEnum = "1"
	TunnelConfigVersionEnum_ENUM2 TunnelConfigVersionEnum = "2"
)

// TunnelPriorityEnum is a string enum.
// Relative preference assigned to the tunnel. enum: `primary`, `secondary`
type TunnelPriorityEnum string

const (
	TunnelPriorityEnum_PRIMARY   TunnelPriorityEnum = "primary"
	TunnelPriorityEnum_SECONDARY TunnelPriorityEnum = "secondary"
)

// TunnelTypeEnum is a string enum.
// Tunnel category, either WAN tunnel or WxLAN tunnel. enum: `wan`, `wxtunnel`
type TunnelTypeEnum string

const (
	TunnelTypeEnum_WAN      TunnelTypeEnum = "wan"
	TunnelTypeEnum_WXTUNNEL TunnelTypeEnum = "wxtunnel"
)

// TunnelViaEnum is a string enum.
// If `via`==`tunnel`, specifies which tunnel (primary/secondary) this neighbor is associated with. enum: `primary`, `secondary`
type TunnelViaEnum string

const (
	TunnelViaEnum_PRIMARY   TunnelViaEnum = "primary"
	TunnelViaEnum_SECONDARY TunnelViaEnum = "secondary"
)

// TuntermDhcpdTypeEnum is a string enum.
// DHCP handling mode for tunnel termination. enum: `relay`
type TuntermDhcpdTypeEnum string

const (
	TuntermDhcpdTypeEnum_RELAY TuntermDhcpdTypeEnum = "relay"
)

// TuntermMonitoringProtocolEnum is a string enum.
// enum: `arp`, `ping`, `tcp`
type TuntermMonitoringProtocolEnum string

const (
	TuntermMonitoringProtocolEnum_ARP  TuntermMonitoringProtocolEnum = "arp"
	TuntermMonitoringProtocolEnum_PING TuntermMonitoringProtocolEnum = "ping"
	TuntermMonitoringProtocolEnum_TCP  TuntermMonitoringProtocolEnum = "tcp"
)

// UpgradeDeviceRrmMeshUpgradeEnum is a string enum.
// For APs only and if `strategy`==`rrm`. Whether to upgrade mesh AP’s parallelly or sequentially at the end of the upgrade. enum: `parallel`, `sequential`
type UpgradeDeviceRrmMeshUpgradeEnum string

const (
	UpgradeDeviceRrmMeshUpgradeEnum_PARALLEL   UpgradeDeviceRrmMeshUpgradeEnum = "parallel"
	UpgradeDeviceRrmMeshUpgradeEnum_SEQUENTIAL UpgradeDeviceRrmMeshUpgradeEnum = "sequential"
)

// UpgradeDeviceRrmNodeOrderEnum is a string enum.
// For APs only and if `strategy`==`rrm`. Used in rrm to determine whether to start upgrade from fringe or center AP’s. enum: `center_to_fringe`, `fringe_to_center`
type UpgradeDeviceRrmNodeOrderEnum string

const (
	UpgradeDeviceRrmNodeOrderEnum_CENTERTOFRINGE UpgradeDeviceRrmNodeOrderEnum = "center_to_fringe"
	UpgradeDeviceRrmNodeOrderEnum_FRINGETOCENTER UpgradeDeviceRrmNodeOrderEnum = "fringe_to_center"
)

// UpgradeDeviceStatusEnum is a string enum.
// status upgrade is in. enum: `cancelled`, `completed`, `created`, `downloaded`, `downloading`, `failed`, `upgrading`, `queued`
type UpgradeDeviceStatusEnum string

const (
	UpgradeDeviceStatusEnum_CANCELLED   UpgradeDeviceStatusEnum = "cancelled"
	UpgradeDeviceStatusEnum_COMPLETED   UpgradeDeviceStatusEnum = "completed"
	UpgradeDeviceStatusEnum_CREATED     UpgradeDeviceStatusEnum = "created"
	UpgradeDeviceStatusEnum_DOWNLOADED  UpgradeDeviceStatusEnum = "downloaded"
	UpgradeDeviceStatusEnum_DOWNLOADING UpgradeDeviceStatusEnum = "downloading"
	UpgradeDeviceStatusEnum_FAILED      UpgradeDeviceStatusEnum = "failed"
	UpgradeDeviceStatusEnum_QUEUED      UpgradeDeviceStatusEnum = "queued"
	UpgradeDeviceStatusEnum_UPGRADING   UpgradeDeviceStatusEnum = "upgrading"
)

// UpgradeDeviceStrategyEnum is a string enum.
// enum: `big_bang` (upgrade all at once), `canary`, `rrm` (APs only), `serial` (one at a time)
type UpgradeDeviceStrategyEnum string

const (
	UpgradeDeviceStrategyEnum_BIGBANG UpgradeDeviceStrategyEnum = "big_bang"
	UpgradeDeviceStrategyEnum_CANARY  UpgradeDeviceStrategyEnum = "canary"
	UpgradeDeviceStrategyEnum_RRM     UpgradeDeviceStrategyEnum = "rrm"
	UpgradeDeviceStrategyEnum_SERIAL  UpgradeDeviceStrategyEnum = "serial"
)

// UpgradeDeviceStrategyDeprecatedEnum is a string enum.
// Deprecated; use `download_strategy` and `reboot_strategy` instead. `big_bang` (upgrade all at once, no orchestration), `serial` (one at a time), `canary`, or `rrm` (AP only); default is big_bang
type UpgradeDeviceStrategyDeprecatedEnum string

const (
	UpgradeDeviceStrategyDeprecatedEnum_BIGBANG UpgradeDeviceStrategyDeprecatedEnum = "big_bang"
	UpgradeDeviceStrategyDeprecatedEnum_CANARY  UpgradeDeviceStrategyDeprecatedEnum = "canary"
	UpgradeDeviceStrategyDeprecatedEnum_RRM     UpgradeDeviceStrategyDeprecatedEnum = "rrm"
	UpgradeDeviceStrategyDeprecatedEnum_SERIAL  UpgradeDeviceStrategyDeprecatedEnum = "serial"
)

// UpgradeInfoStatusEnum is a string enum.
// enum: `error`, `inprogress`, `scheduled`, `starting`, `success`
type UpgradeInfoStatusEnum string

const (
	UpgradeInfoStatusEnum_ENUMERROR  UpgradeInfoStatusEnum = "error"
	UpgradeInfoStatusEnum_INPROGRESS UpgradeInfoStatusEnum = "inprogress"
	UpgradeInfoStatusEnum_SCHEDULED  UpgradeInfoStatusEnum = "scheduled"
	UpgradeInfoStatusEnum_STARTING   UpgradeInfoStatusEnum = "starting"
	UpgradeInfoStatusEnum_SUCCESS    UpgradeInfoStatusEnum = "success"
)

// UpgradeOrgDevicesDeviceTypeEnum is a string enum.
// Device family selected for the organization upgrade. `router` is for Junos MX devices. enum: `ap`, `gateway`, `router`, `switch`
type UpgradeOrgDevicesDeviceTypeEnum string

const (
	UpgradeOrgDevicesDeviceTypeEnum_AP         UpgradeOrgDevicesDeviceTypeEnum = "ap"
	UpgradeOrgDevicesDeviceTypeEnum_GATEWAY    UpgradeOrgDevicesDeviceTypeEnum = "gateway"
	UpgradeOrgDevicesDeviceTypeEnum_ROUTER     UpgradeOrgDevicesDeviceTypeEnum = "router"
	UpgradeOrgDevicesDeviceTypeEnum_ENUMSWITCH UpgradeOrgDevicesDeviceTypeEnum = "switch"
)

// UpgradeOrgDevicesDownloadStrategyEnum is a string enum.
// enum:
// * `big_bang`: download all at once, no orchestration
// * `serial`: one at a time'
// * `canary`: upgrade in phases
type UpgradeOrgDevicesDownloadStrategyEnum string

const (
	UpgradeOrgDevicesDownloadStrategyEnum_CANARY  UpgradeOrgDevicesDownloadStrategyEnum = "canary"
	UpgradeOrgDevicesDownloadStrategyEnum_BIGBANG UpgradeOrgDevicesDownloadStrategyEnum = "big_bang"
	UpgradeOrgDevicesDownloadStrategyEnum_SERIAL  UpgradeOrgDevicesDownloadStrategyEnum = "serial"
)

// UpgradeOrgDevicesVersionFirmwareTypeEnum is a string enum.
// Firmware family this version entry applies to. enum: `ap`, `junos`, `ssr`
type UpgradeOrgDevicesVersionFirmwareTypeEnum string

const (
	UpgradeOrgDevicesVersionFirmwareTypeEnum_AP    UpgradeOrgDevicesVersionFirmwareTypeEnum = "ap"
	UpgradeOrgDevicesVersionFirmwareTypeEnum_JUNOS UpgradeOrgDevicesVersionFirmwareTypeEnum = "junos"
	UpgradeOrgDevicesVersionFirmwareTypeEnum_SSR   UpgradeOrgDevicesVersionFirmwareTypeEnum = "ssr"
)

// UseAutoApValuesForEnum is a string enum.
// The selector to choose auto placement or auto orientation. enum: `orientation`, `placement`
type UseAutoApValuesForEnum string

const (
	UseAutoApValuesForEnum_ORIENTATION UseAutoApValuesForEnum = "orientation"
	UseAutoApValuesForEnum_PLACEMENT   UseAutoApValuesForEnum = "placement"
)

// UtilsClearBgpTypeEnum is a string enum.
// enum: `hard`, `in`, `out`, `soft`
type UtilsClearBgpTypeEnum string

const (
	UtilsClearBgpTypeEnum_HARD UtilsClearBgpTypeEnum = "hard"
	UtilsClearBgpTypeEnum_IN   UtilsClearBgpTypeEnum = "in"
	UtilsClearBgpTypeEnum_OUT  UtilsClearBgpTypeEnum = "out"
	UtilsClearBgpTypeEnum_SOFT UtilsClearBgpTypeEnum = "soft"
)

// UtilsDevicesRestartNodeEnum is a string enum.
// only for SRX/SSR: if node is not present, both nodes are restarted. For other devices: node should not be present. enum: `node0`, `node1`
type UtilsDevicesRestartNodeEnum string

const (
	UtilsDevicesRestartNodeEnum_NODE0 UtilsDevicesRestartNodeEnum = "node0"
	UtilsDevicesRestartNodeEnum_NODE1 UtilsDevicesRestartNodeEnum = "node1"
)

// UtilsSendSupportLogsInfoEnum is a string enum.
// Optional, enum:
// * `code-dumps`: Upload all core dump files, if any found. Uploads for all members of VC on switches.
// * `full`: Upload 1 file with output of `request support information`, 1 file that concatenates all `/var/log/outbound-ssh.log*` files, all core dump files, the 5 most recent `/var/log/messages*` files, and Mist agent logs
// * `messages`: Upload 1 to 10 `/var/log/messages*` files
// * `outbound-ssh`: Upload 1 file that concatenates all `/var/log/outbound-ssh.log*` files
// * `process`: Upload 1 file with output of show `system processes extensive``
// * `var-logs`: Upload all non-empty files in the `/var/log/` directory
type UtilsSendSupportLogsInfoEnum string

const (
	UtilsSendSupportLogsInfoEnum_CODEDUMPS   UtilsSendSupportLogsInfoEnum = "code-dumps"
	UtilsSendSupportLogsInfoEnum_FULL        UtilsSendSupportLogsInfoEnum = "full"
	UtilsSendSupportLogsInfoEnum_MESSAGES    UtilsSendSupportLogsInfoEnum = "messages"
	UtilsSendSupportLogsInfoEnum_OUTBOUNDSSH UtilsSendSupportLogsInfoEnum = "outbound-ssh"
	UtilsSendSupportLogsInfoEnum_PROCESS     UtilsSendSupportLogsInfoEnum = "process"
	UtilsSendSupportLogsInfoEnum_VARLOGS     UtilsSendSupportLogsInfoEnum = "var-logs"
)

// UtilsShowRouteProtocolEnum is a string enum.
// enum: `any`, `bgp`, `direct`, `evpn`, `ospf`, `static`
type UtilsShowRouteProtocolEnum string

const (
	UtilsShowRouteProtocolEnum_ANY    UtilsShowRouteProtocolEnum = "any"
	UtilsShowRouteProtocolEnum_BGP    UtilsShowRouteProtocolEnum = "bgp"
	UtilsShowRouteProtocolEnum_DIRECT UtilsShowRouteProtocolEnum = "direct"
	UtilsShowRouteProtocolEnum_EVPN   UtilsShowRouteProtocolEnum = "evpn"
	UtilsShowRouteProtocolEnum_OSPF   UtilsShowRouteProtocolEnum = "ospf"
	UtilsShowRouteProtocolEnum_STATIC UtilsShowRouteProtocolEnum = "static"
)

// UtilsTracerouteProtocolEnum is a string enum.
// enum: `icmp` (Only supported by AP/MxEdge), `udp`
type UtilsTracerouteProtocolEnum string

const (
	UtilsTracerouteProtocolEnum_ICMP UtilsTracerouteProtocolEnum = "icmp"
	UtilsTracerouteProtocolEnum_UDP  UtilsTracerouteProtocolEnum = "udp"
)

// VarSourceEnum is a string enum.
// Source level where a variable is defined. enum: `deviceprofile`, `site`
type VarSourceEnum string

const (
	VarSourceEnum_DEVICEPROFILE VarSourceEnum = "deviceprofile"
	VarSourceEnum_SITE          VarSourceEnum = "site"
)

// VcPortModeEnum is a string enum.
// enum: `network`, `vcp-higig`, `vcp-hgoe`
type VcPortModeEnum string

const (
	VcPortModeEnum_NETWORK  VcPortModeEnum = "network"
	VcPortModeEnum_VCPHIGIG VcPortModeEnum = "vcp-higig"
	VcPortModeEnum_VCPHGOE  VcPortModeEnum = "vcp-hgoe"
)

// VirtualChassisConfigMemberVcRoleEnum is a string enum.
// enum: `backup`, `linecard`, `master`
type VirtualChassisConfigMemberVcRoleEnum string

const (
	VirtualChassisConfigMemberVcRoleEnum_BACKUP   VirtualChassisConfigMemberVcRoleEnum = "backup"
	VirtualChassisConfigMemberVcRoleEnum_LINECARD VirtualChassisConfigMemberVcRoleEnum = "linecard"
	VirtualChassisConfigMemberVcRoleEnum_MASTER   VirtualChassisConfigMemberVcRoleEnum = "master"
)

// VirtualChassisMemberUpdateVcRoleEnum is a string enum.
// Required if `op`==`add` or `op`==`preprovision`. enum: `backup`, `linecard`, `master`
type VirtualChassisMemberUpdateVcRoleEnum string

const (
	VirtualChassisMemberUpdateVcRoleEnum_BACKUP   VirtualChassisMemberUpdateVcRoleEnum = "backup"
	VirtualChassisMemberUpdateVcRoleEnum_LINECARD VirtualChassisMemberUpdateVcRoleEnum = "linecard"
	VirtualChassisMemberUpdateVcRoleEnum_MASTER   VirtualChassisMemberUpdateVcRoleEnum = "master"
)

// VirtualChassisPortOperationEnum is a string enum.
// Action to perform on the specified Virtual Chassis ports. enum: `delete`, `set`
type VirtualChassisPortOperationEnum string

const (
	VirtualChassisPortOperationEnum_DELETE VirtualChassisPortOperationEnum = "delete"
	VirtualChassisPortOperationEnum_SET    VirtualChassisPortOperationEnum = "set"
)

// VirtualChassisUpdateOpEnum is a string enum.
// enum: `add`, `preprovision`, `remove`, `renumber`
type VirtualChassisUpdateOpEnum string

const (
	VirtualChassisUpdateOpEnum_ADD          VirtualChassisUpdateOpEnum = "add"
	VirtualChassisUpdateOpEnum_PREPROVISION VirtualChassisUpdateOpEnum = "preprovision"
	VirtualChassisUpdateOpEnum_REMOVE       VirtualChassisUpdateOpEnum = "remove"
	VirtualChassisUpdateOpEnum_RENUMBER     VirtualChassisUpdateOpEnum = "renumber"
)

// VisitsScopeEnum is a string enum.
// enum: `map`, `rssizone`, `site`, `zone`
type VisitsScopeEnum string

const (
	VisitsScopeEnum_ENUMMAP  VisitsScopeEnum = "map"
	VisitsScopeEnum_RSSIZONE VisitsScopeEnum = "rssizone"
	VisitsScopeEnum_SITE     VisitsScopeEnum = "site"
	VisitsScopeEnum_ZONE     VisitsScopeEnum = "zone"
)

// VpnModeEnum is a string enum.
// VPN topology mode for this configuration. enum: `hub_spoke`, `mesh`
type VpnModeEnum string

const (
	VpnModeEnum_HUBSPOKE VpnModeEnum = "hub_spoke"
	VpnModeEnum_MESH     VpnModeEnum = "mesh"
)

// VpnPathBfdProfileEnum is a string enum.
// BFD profile used for this VPN path. enum: `broadband`, `lte`
type VpnPathBfdProfileEnum string

const (
	VpnPathBfdProfileEnum_BROADBAND VpnPathBfdProfileEnum = "broadband"
	VpnPathBfdProfileEnum_LTE       VpnPathBfdProfileEnum = "lte"
)

// VpnPathSelectionStrategyEnum is a string enum.
// enum: `disabled`, `simple`, `manual`
type VpnPathSelectionStrategyEnum string

const (
	VpnPathSelectionStrategyEnum_DISABLED VpnPathSelectionStrategyEnum = "disabled"
	VpnPathSelectionStrategyEnum_SIMPLE   VpnPathSelectionStrategyEnum = "simple"
	VpnPathSelectionStrategyEnum_MANUAL   VpnPathSelectionStrategyEnum = "manual"
)

// VpnTypeEnum is a string enum.
// VPN type for tunnel or peer configuration. enum: `ipsec`, `svr`
type VpnTypeEnum string

const (
	VpnTypeEnum_IPSEC VpnTypeEnum = "ipsec"
	VpnTypeEnum_SVR   VpnTypeEnum = "svr"
)

// VrrpGroupAuthTypeEnum is a string enum.
// Authentication method used by the VRRP group. enum: `md5`, `simple`
type VrrpGroupAuthTypeEnum string

const (
	VrrpGroupAuthTypeEnum_MD5    VrrpGroupAuthTypeEnum = "md5"
	VrrpGroupAuthTypeEnum_SIMPLE VrrpGroupAuthTypeEnum = "simple"
)

// VtepPeerStatsCountDistinctEnum is a string enum.
// enum: `ip`, `mac`, `peer_ip`, `peer_mac`, `site_id`
type VtepPeerStatsCountDistinctEnum string

const (
	VtepPeerStatsCountDistinctEnum_IP      VtepPeerStatsCountDistinctEnum = "ip"
	VtepPeerStatsCountDistinctEnum_MAC     VtepPeerStatsCountDistinctEnum = "mac"
	VtepPeerStatsCountDistinctEnum_PEERIP  VtepPeerStatsCountDistinctEnum = "peer_ip"
	VtepPeerStatsCountDistinctEnum_PEERMAC VtepPeerStatsCountDistinctEnum = "peer_mac"
	VtepPeerStatsCountDistinctEnum_SITEID  VtepPeerStatsCountDistinctEnum = "site_id"
)

// WanTunnelProtocolEnum is a string enum.
// Tunnel protocol used for the connection. enum: `gre`, `ipsec`
type WanTunnelProtocolEnum string

const (
	WanTunnelProtocolEnum_GRE   WanTunnelProtocolEnum = "gre"
	WanTunnelProtocolEnum_IPSEC WanTunnelProtocolEnum = "ipsec"
)

// WanUsagesCountDistinctEnum is a string enum.
// enum: `mac`, `path_type`, `peer_mac`, `peer_port_id`, `policy`, `port_id`, `tenant`
type WanUsagesCountDistinctEnum string

const (
	WanUsagesCountDistinctEnum_MAC        WanUsagesCountDistinctEnum = "mac"
	WanUsagesCountDistinctEnum_PATHTYPE   WanUsagesCountDistinctEnum = "path_type"
	WanUsagesCountDistinctEnum_PEERMAC    WanUsagesCountDistinctEnum = "peer_mac"
	WanUsagesCountDistinctEnum_PEERPORTID WanUsagesCountDistinctEnum = "peer_port_id"
	WanUsagesCountDistinctEnum_POLICY     WanUsagesCountDistinctEnum = "policy"
	WanUsagesCountDistinctEnum_PORTID     WanUsagesCountDistinctEnum = "port_id"
	WanUsagesCountDistinctEnum_TENANT     WanUsagesCountDistinctEnum = "tenant"
)

// WebhookActionEnum is a string enum.
// Webhook filtering action. enum: `permit`, `block`
type WebhookActionEnum string

const (
	WebhookActionEnum_PERMIT WebhookActionEnum = "permit"
	WebhookActionEnum_BLOCK  WebhookActionEnum = "block"
)

// WebhookAlarmsTopicEnum is a string enum.
// Webhook topic name for alarm event deliveries. enum: `alarms`
type WebhookAlarmsTopicEnum string

const (
	WebhookAlarmsTopicEnum_ALARMS WebhookAlarmsTopicEnum = "alarms"
)

// WebhookAssetRawRssiTopicEnum is a string enum.
// Webhook topic name for asset raw RSSI deliveries. enum: `asset-raw-rssi`
type WebhookAssetRawRssiTopicEnum string

const (
	WebhookAssetRawRssiTopicEnum_ASSETRAWRSSI WebhookAssetRawRssiTopicEnum = "asset-raw-rssi"
)

// WebhookAuditsTopicEnum is a string enum.
// Webhook topic name for audit event deliveries. enum: `audits`
type WebhookAuditsTopicEnum string

const (
	WebhookAuditsTopicEnum_AUDITS WebhookAuditsTopicEnum = "audits"
)

// WebhookClientInfoTopicEnum is a string enum.
// Webhook topic name for client information deliveries. enum: `client-info`
type WebhookClientInfoTopicEnum string

const (
	WebhookClientInfoTopicEnum_CLIENTINFO WebhookClientInfoTopicEnum = "client-info"
)

// WebhookClientJoinTopicEnum is a string enum.
// Webhook topic name for client join deliveries. enum: `client-join`
type WebhookClientJoinTopicEnum string

const (
	WebhookClientJoinTopicEnum_CLIENTJOIN WebhookClientJoinTopicEnum = "client-join"
)

// WebhookClientLatencyTopicEnum is a string enum.
// Webhook topic name for client latency deliveries. enum: `client-latency`
type WebhookClientLatencyTopicEnum string

const (
	WebhookClientLatencyTopicEnum_CLIENTLATENCY WebhookClientLatencyTopicEnum = "client-latency"
)

// WebhookClientSessionsTopicEnum is a string enum.
// Webhook topic name for client session deliveries. enum: `client-sessions`
type WebhookClientSessionsTopicEnum string

const (
	WebhookClientSessionsTopicEnum_CLIENTSESSIONS WebhookClientSessionsTopicEnum = "client-sessions"
)

// WebhookDeliveryDistinctEnum is a string enum.
// webhook topic. enum: `status`, `status_code`, `topic`, `webhook_id`
type WebhookDeliveryDistinctEnum string

const (
	WebhookDeliveryDistinctEnum_STATUS     WebhookDeliveryDistinctEnum = "status"
	WebhookDeliveryDistinctEnum_STATUSCODE WebhookDeliveryDistinctEnum = "status_code"
	WebhookDeliveryDistinctEnum_TOPIC      WebhookDeliveryDistinctEnum = "topic"
	WebhookDeliveryDistinctEnum_WEBHOOKID  WebhookDeliveryDistinctEnum = "webhook_id"
)

// WebhookDeliveryStatusEnum is a string enum.
// webhook delivery status. enum: `failure`, `success`
type WebhookDeliveryStatusEnum string

const (
	WebhookDeliveryStatusEnum_FAILURE WebhookDeliveryStatusEnum = "failure"
	WebhookDeliveryStatusEnum_SUCCESS WebhookDeliveryStatusEnum = "success"
)

// WebhookDeliveryTopicEnum is a string enum.
// webhook topic. enum: `alarms`, `audits`, `device-updowns`, `occupancy-alerts`, `ping`
type WebhookDeliveryTopicEnum string

const (
	WebhookDeliveryTopicEnum_ALARMS          WebhookDeliveryTopicEnum = "alarms"
	WebhookDeliveryTopicEnum_AUDITS          WebhookDeliveryTopicEnum = "audits"
	WebhookDeliveryTopicEnum_DEVICEUPDOWNS   WebhookDeliveryTopicEnum = "device-updowns"
	WebhookDeliveryTopicEnum_OCCUPANCYALERTS WebhookDeliveryTopicEnum = "occupancy-alerts"
	WebhookDeliveryTopicEnum_PING            WebhookDeliveryTopicEnum = "ping"
)

// WebhookDeviceEventsEventEvTypeEnum is a string enum.
// (optional) event advisory. enum: `notice`, `warn`
type WebhookDeviceEventsEventEvTypeEnum string

const (
	WebhookDeviceEventsEventEvTypeEnum_NOTICE WebhookDeviceEventsEventEvTypeEnum = "notice"
	WebhookDeviceEventsEventEvTypeEnum_WARN   WebhookDeviceEventsEventEvTypeEnum = "warn"
)

// WebhookDeviceEventsTopicEnum is a string enum.
// Webhook topic name for device event deliveries. enum: `device-events`
type WebhookDeviceEventsTopicEnum string

const (
	WebhookDeviceEventsTopicEnum_DEVICEEVENTS WebhookDeviceEventsTopicEnum = "device-events"
)

// WebhookDeviceUpdownsTopicEnum is a string enum.
// Webhook topic name for device up/down deliveries. enum: `device-updowns`
type WebhookDeviceUpdownsTopicEnum string

const (
	WebhookDeviceUpdownsTopicEnum_DEVICEUPDOWNS WebhookDeviceUpdownsTopicEnum = "device-updowns"
)

// WebhookDiscoveredRawRssiTopicEnum is a string enum.
// Webhook topic name for discovered raw RSSI deliveries. enum: `discovered-raw-rssi`
type WebhookDiscoveredRawRssiTopicEnum string

const (
	WebhookDiscoveredRawRssiTopicEnum_DISCOVEREDRAWRSSI WebhookDiscoveredRawRssiTopicEnum = "discovered-raw-rssi"
)

// WebhookGuestAuthorizationsTopicEnum is a string enum.
// Webhook topic name for guest authorization deliveries. enum: `guest-authorizations`
type WebhookGuestAuthorizationsTopicEnum string

const (
	WebhookGuestAuthorizationsTopicEnum_GUESTAUTHORIZATIONS WebhookGuestAuthorizationsTopicEnum = "guest-authorizations"
)

// WebhookLocationAssetTopicEnum is a string enum.
// Webhook topic name for asset location deliveries. enum: `location-asset`
type WebhookLocationAssetTopicEnum string

const (
	WebhookLocationAssetTopicEnum_LOCATIONASSET WebhookLocationAssetTopicEnum = "location-asset"
)

// WebhookLocationCentrakEventTypeEnum is a string enum.
// Location object type for CenTrak Wi-Fi beacon events. enum: `wifi`
type WebhookLocationCentrakEventTypeEnum string

const (
	WebhookLocationCentrakEventTypeEnum_WIFI WebhookLocationCentrakEventTypeEnum = "wifi"
)

// WebhookLocationCentrakTopicEnum is a string enum.
// Webhook topic name for CenTrak location deliveries. enum: `location-centrak`
type WebhookLocationCentrakTopicEnum string

const (
	WebhookLocationCentrakTopicEnum_LOCATIONCENTRAK WebhookLocationCentrakTopicEnum = "location-centrak"
)

// WebhookLocationClientTopicEnum is a string enum.
// Webhook topic name for connected client location deliveries. enum: `location-client`
type WebhookLocationClientTopicEnum string

const (
	WebhookLocationClientTopicEnum_LOCATIONCLIENT WebhookLocationClientTopicEnum = "location-client"
)

// WebhookLocationSdkTopicEnum is a string enum.
// Webhook topic name for SDK client location deliveries. enum: `location-sdk`
type WebhookLocationSdkTopicEnum string

const (
	WebhookLocationSdkTopicEnum_LOCATIONSDK WebhookLocationSdkTopicEnum = "location-sdk"
)

// WebhookLocationTopicEnum is a string enum.
// Webhook topic name for generic location deliveries. enum: `location`
type WebhookLocationTopicEnum string

const (
	WebhookLocationTopicEnum_LOCATION WebhookLocationTopicEnum = "location"
)

// WebhookLocationUnclientTopicEnum is a string enum.
// Webhook topic name for unconnected client location deliveries. enum: `location-unclient`
type WebhookLocationUnclientTopicEnum string

const (
	WebhookLocationUnclientTopicEnum_LOCATIONUNCLIENT WebhookLocationUnclientTopicEnum = "location-unclient"
)

// WebhookMinisApplicationTopicEnum is a string enum.
// Webhook topic name for Minis application test deliveries. enum: `minis-application`
type WebhookMinisApplicationTopicEnum string

const (
	WebhookMinisApplicationTopicEnum_MINISAPPLICATION WebhookMinisApplicationTopicEnum = "minis-application"
)

// WebhookMinisReachabilityTopicEnum is a string enum.
// Webhook topic name for Minis reachability test deliveries. enum: `minis-reachability`
type WebhookMinisReachabilityTopicEnum string

const (
	WebhookMinisReachabilityTopicEnum_MINISREACHABILITY WebhookMinisReachabilityTopicEnum = "minis-reachability"
)

// WebhookMxedgeEventTopicEnum is a string enum.
// Webhook topic name for Mist Edge event deliveries. enum: `mxedge-events`
type WebhookMxedgeEventTopicEnum string

const (
	WebhookMxedgeEventTopicEnum_MXEDGEEVENTS WebhookMxedgeEventTopicEnum = "mxedge-events"
)

// WebhookNacAccountingTopicEnum is a string enum.
// Webhook topic name for NAC accounting deliveries. enum: `nac-accounting`
type WebhookNacAccountingTopicEnum string

const (
	WebhookNacAccountingTopicEnum_NACACCOUNTING WebhookNacAccountingTopicEnum = "nac-accounting"
)

// WebhookNacEventsTopicEnum is a string enum.
// Webhook topic name for NAC event deliveries. enum: `nac-events`
type WebhookNacEventsTopicEnum string

const (
	WebhookNacEventsTopicEnum_NACEVENTS WebhookNacEventsTopicEnum = "nac-events"
)

// WebhookOauth2GrantTypeEnum is a string enum.
// required when `type`==`oauth2`. enum: `client_credentials`, `password`
type WebhookOauth2GrantTypeEnum string

const (
	WebhookOauth2GrantTypeEnum_CLIENTCREDENTIALS WebhookOauth2GrantTypeEnum = "client_credentials"
	WebhookOauth2GrantTypeEnum_PASSWORD          WebhookOauth2GrantTypeEnum = "password"
)

// WebhookOccupancyAlertTypeEnum is a string enum.
// Occupancy compliance state reported for the zone. enum: `COMPLIANCE-OK`, `COMPLIANCE-VIOLATION`
type WebhookOccupancyAlertTypeEnum string

const (
	WebhookOccupancyAlertTypeEnum_COMPLIANCEOK        WebhookOccupancyAlertTypeEnum = "COMPLIANCE-OK"
	WebhookOccupancyAlertTypeEnum_COMPLIANCEVIOLATION WebhookOccupancyAlertTypeEnum = "COMPLIANCE-VIOLATION"
)

// WebhookOccupancyAlertsTopicEnum is a string enum.
// Webhook topic name for occupancy alert deliveries. enum: `occupancy-alerts`
type WebhookOccupancyAlertsTopicEnum string

const (
	WebhookOccupancyAlertsTopicEnum_OCCUPANCYALERTS WebhookOccupancyAlertsTopicEnum = "occupancy-alerts"
)

// WebhookPingTopicEnum is a string enum.
// Webhook topic name for ping deliveries. enum: `ping`
type WebhookPingTopicEnum string

const (
	WebhookPingTopicEnum_PING WebhookPingTopicEnum = "ping"
)

// WebhookRssizoneTopicEnum is a string enum.
// Webhook topic name for RSSI zone event deliveries. enum: `rssizone`
type WebhookRssizoneTopicEnum string

const (
	WebhookRssizoneTopicEnum_RSSIZONE WebhookRssizoneTopicEnum = "rssizone"
)

// WebhookRuleActionEnum is a string enum.
// enum: `accept`, `drop`
type WebhookRuleActionEnum string

const (
	WebhookRuleActionEnum_ACCEPT WebhookRuleActionEnum = "accept"
	WebhookRuleActionEnum_DROP   WebhookRuleActionEnum = "drop"
)

// WebhookSdkclientScanDataTopicEnum is a string enum.
// Webhook topic name for SDK client scan data deliveries. enum: `sdkclient-scan-data`
type WebhookSdkclientScanDataTopicEnum string

const (
	WebhookSdkclientScanDataTopicEnum_SDKCLIENTSCANDATA WebhookSdkclientScanDataTopicEnum = "sdkclient-scan-data"
)

// WebhookSiteSleTopicEnum is a string enum.
// Webhook topic name for site SLE score deliveries. enum: `site-sle`
type WebhookSiteSleTopicEnum string

const (
	WebhookSiteSleTopicEnum_SITESLE WebhookSiteSleTopicEnum = "site-sle"
)

// WebhookTypeEnum is a string enum.
// enum: `aws-sns`, `google-pubsub`, `http-post`, `oauth2`, `splunk`
type WebhookTypeEnum string

const (
	WebhookTypeEnum_AWSSNS       WebhookTypeEnum = "aws-sns"
	WebhookTypeEnum_GOOGLEPUBSUB WebhookTypeEnum = "google-pubsub"
	WebhookTypeEnum_HTTPPOST     WebhookTypeEnum = "http-post"
	WebhookTypeEnum_OAUTH2       WebhookTypeEnum = "oauth2"
	WebhookTypeEnum_SPLUNK       WebhookTypeEnum = "splunk"
)

// WebhookWifiConnRawTopicEnum is a string enum.
// Webhook topic name for connected Wi-Fi raw packet deliveries. enum: `wifi-conn-raw`
type WebhookWifiConnRawTopicEnum string

const (
	WebhookWifiConnRawTopicEnum_WIFICONNRAW WebhookWifiConnRawTopicEnum = "wifi-conn-raw"
)

// WebhookWifiUnconnRawTopicEnum is a string enum.
// Webhook topic name for unconnected Wi-Fi raw packet deliveries. enum: `wifi-unconn-raw`
type WebhookWifiUnconnRawTopicEnum string

const (
	WebhookWifiUnconnRawTopicEnum_WIFIUNCONNRAW WebhookWifiUnconnRawTopicEnum = "wifi-unconn-raw"
)

// WebhookZoneEventTriggerEnum is a string enum.
// Zone transition direction, either enter or exit. enum: `enter`, `exit`
type WebhookZoneEventTriggerEnum string

const (
	WebhookZoneEventTriggerEnum_ENTER WebhookZoneEventTriggerEnum = "enter"
	WebhookZoneEventTriggerEnum_EXIT  WebhookZoneEventTriggerEnum = "exit"
)

// WebhookZoneEventTypeEnum is a string enum.
// Type of client. enum: `asset` (BLE Tag), `sdk`, `wifi`
type WebhookZoneEventTypeEnum string

const (
	WebhookZoneEventTypeEnum_ASSET WebhookZoneEventTypeEnum = "asset"
	WebhookZoneEventTypeEnum_SDK   WebhookZoneEventTypeEnum = "sdk"
	WebhookZoneEventTypeEnum_WIFI  WebhookZoneEventTypeEnum = "wifi"
)

// WebhookZoneTopicEnum is a string enum.
// Webhook topic name for zone transition deliveries. enum: `zone`
type WebhookZoneTopicEnum string

const (
	WebhookZoneTopicEnum_ZONE WebhookZoneTopicEnum = "zone"
)

// WlanApplyToEnum is a string enum.
// enum: `aps`, `site`, `wxtags`
type WlanApplyToEnum string

const (
	WlanApplyToEnum_APS    WlanApplyToEnum = "aps"
	WlanApplyToEnum_SITE   WlanApplyToEnum = "site"
	WlanApplyToEnum_WXTAGS WlanApplyToEnum = "wxtags"
)

// WlanAuthOweEnum is a string enum.
// if `type`==`open`. enum: `disabled`, `enabled` (means transition mode), `required`
type WlanAuthOweEnum string

const (
	WlanAuthOweEnum_DISABLED WlanAuthOweEnum = "disabled"
	WlanAuthOweEnum_ENABLED  WlanAuthOweEnum = "enabled"
	WlanAuthOweEnum_REQUIRED WlanAuthOweEnum = "required"
)

// WlanAuthPairwiseItemEnum is a string enum.
// enum: `wpa1-ccmp`, `wpa1-tkip`, `wpa2-ccmp`, `wpa2-tkip`, `wpa3`
type WlanAuthPairwiseItemEnum string

const (
	WlanAuthPairwiseItemEnum_WPA1CCMP WlanAuthPairwiseItemEnum = "wpa1-ccmp"
	WlanAuthPairwiseItemEnum_WPA1TKIP WlanAuthPairwiseItemEnum = "wpa1-tkip"
	WlanAuthPairwiseItemEnum_WPA2CCMP WlanAuthPairwiseItemEnum = "wpa2-ccmp"
	WlanAuthPairwiseItemEnum_WPA2TKIP WlanAuthPairwiseItemEnum = "wpa2-tkip"
	WlanAuthPairwiseItemEnum_WPA3     WlanAuthPairwiseItemEnum = "wpa3"
)

// WlanAuthServerSelectionEnum is a string enum.
// When ordered, AP will prefer and go back to the first server if possible. enum: `ordered`, `unordered`
type WlanAuthServerSelectionEnum string

const (
	WlanAuthServerSelectionEnum_ORDERED   WlanAuthServerSelectionEnum = "ordered"
	WlanAuthServerSelectionEnum_UNORDERED WlanAuthServerSelectionEnum = "unordered"
)

// WlanAuthTypeEnum is a string enum.
// enum: `eap`, `eap192`, `open`, `psk`, `psk-tkip`, `psk-wpa2-tkip`, `wep`
type WlanAuthTypeEnum string

const (
	WlanAuthTypeEnum_EAP         WlanAuthTypeEnum = "eap"
	WlanAuthTypeEnum_EAP192      WlanAuthTypeEnum = "eap192"
	WlanAuthTypeEnum_OPEN        WlanAuthTypeEnum = "open"
	WlanAuthTypeEnum_PSK         WlanAuthTypeEnum = "psk"
	WlanAuthTypeEnum_PSKTKIP     WlanAuthTypeEnum = "psk-tkip"
	WlanAuthTypeEnum_PSKWPA2TKIP WlanAuthTypeEnum = "psk-wpa2-tkip"
	WlanAuthTypeEnum_WEP         WlanAuthTypeEnum = "wep"
)

// WlanBonjourServicePropertiesScopeEnum is a string enum.
// how bonjour services should be discovered for the same WLAN. enum: `same_ap`, `same_map`, `same_site`
type WlanBonjourServicePropertiesScopeEnum string

const (
	WlanBonjourServicePropertiesScopeEnum_SAMEAP   WlanBonjourServicePropertiesScopeEnum = "same_ap"
	WlanBonjourServicePropertiesScopeEnum_SAMEMAP  WlanBonjourServicePropertiesScopeEnum = "same_map"
	WlanBonjourServicePropertiesScopeEnum_SAMESITE WlanBonjourServicePropertiesScopeEnum = "same_site"
)

// WlanDataratesLegacyItemEnum is a string enum.
// enum: `1`, `11`, `11b`, `12`, `12b`, `18`, `18b`, `1b`, `2`, `24`, `24b`, `2b`, `36`, `36b`, `48`, `48b`, `5.5`, `5.5b`, `54`, `54b`, `6`, `6b`, `9`, `9b`
type WlanDataratesLegacyItemEnum string

const (
	WlanDataratesLegacyItemEnum_ENUM1   WlanDataratesLegacyItemEnum = "1"
	WlanDataratesLegacyItemEnum_ENUM11  WlanDataratesLegacyItemEnum = "11"
	WlanDataratesLegacyItemEnum_ENUM11B WlanDataratesLegacyItemEnum = "11b"
	WlanDataratesLegacyItemEnum_ENUM12  WlanDataratesLegacyItemEnum = "12"
	WlanDataratesLegacyItemEnum_ENUM12B WlanDataratesLegacyItemEnum = "12b"
	WlanDataratesLegacyItemEnum_ENUM18  WlanDataratesLegacyItemEnum = "18"
	WlanDataratesLegacyItemEnum_ENUM18B WlanDataratesLegacyItemEnum = "18b"
	WlanDataratesLegacyItemEnum_ENUM1B  WlanDataratesLegacyItemEnum = "1b"
	WlanDataratesLegacyItemEnum_ENUM2   WlanDataratesLegacyItemEnum = "2"
	WlanDataratesLegacyItemEnum_ENUM24  WlanDataratesLegacyItemEnum = "24"
	WlanDataratesLegacyItemEnum_ENUM24B WlanDataratesLegacyItemEnum = "24b"
	WlanDataratesLegacyItemEnum_ENUM2B  WlanDataratesLegacyItemEnum = "2b"
	WlanDataratesLegacyItemEnum_ENUM36  WlanDataratesLegacyItemEnum = "36"
	WlanDataratesLegacyItemEnum_ENUM36B WlanDataratesLegacyItemEnum = "36b"
	WlanDataratesLegacyItemEnum_ENUM48  WlanDataratesLegacyItemEnum = "48"
	WlanDataratesLegacyItemEnum_ENUM48B WlanDataratesLegacyItemEnum = "48b"
	WlanDataratesLegacyItemEnum_ENUM55  WlanDataratesLegacyItemEnum = "5.5"
	WlanDataratesLegacyItemEnum_ENUM55B WlanDataratesLegacyItemEnum = "5.5b"
	WlanDataratesLegacyItemEnum_ENUM54  WlanDataratesLegacyItemEnum = "54"
	WlanDataratesLegacyItemEnum_ENUM54B WlanDataratesLegacyItemEnum = "54b"
	WlanDataratesLegacyItemEnum_ENUM6   WlanDataratesLegacyItemEnum = "6"
	WlanDataratesLegacyItemEnum_ENUM6B  WlanDataratesLegacyItemEnum = "6b"
	WlanDataratesLegacyItemEnum_ENUM9   WlanDataratesLegacyItemEnum = "9"
	WlanDataratesLegacyItemEnum_ENUM9B  WlanDataratesLegacyItemEnum = "9b"
)

// WlanDataratesTemplateEnum is a string enum.
// Data Rates template to apply. enum:
// * `no-legacy`: no 11b
// * `compatible`: all, like before, default setting that Broadcom/Atheros used
// * `legacy-only`: disable 802.11n and 802.11ac
// * `high-density`: no 11b, no low rates
// * `custom`: user defined
type WlanDataratesTemplateEnum string

const (
	WlanDataratesTemplateEnum_COMPATIBLE  WlanDataratesTemplateEnum = "compatible"
	WlanDataratesTemplateEnum_LEGACYONLY  WlanDataratesTemplateEnum = "legacy-only"
	WlanDataratesTemplateEnum_CUSTOM      WlanDataratesTemplateEnum = "custom"
	WlanDataratesTemplateEnum_NOLEGACY    WlanDataratesTemplateEnum = "no-legacy"
	WlanDataratesTemplateEnum_HIGHDENSITY WlanDataratesTemplateEnum = "high-density"
)

// WlanDynamicVlanTypeEnum is a string enum.
// standard (using Tunnel-Private-Group-ID, widely supported), airespace-interface-name (Airespace/Cisco). enum: `airespace-interface-name`, `standard`
type WlanDynamicVlanTypeEnum string

const (
	WlanDynamicVlanTypeEnum_AIRESPACEINTERFACENAME WlanDynamicVlanTypeEnum = "airespace-interface-name"
	WlanDynamicVlanTypeEnum_STANDARD               WlanDynamicVlanTypeEnum = "standard"
)

// WlanHotspot20OperatorsItemEnum is a string enum.
// enum: `ameriband`, `att`, `boingo`, `charter`, `eduroam`, `global_reach`, `google`, `hughes_systique`, `openroaming_legacy`, `openroaming_settled`, `openroaming_settlement_free`, `single_digits`, `tmobile`, `verizon`
type WlanHotspot20OperatorsItemEnum string

const (
	WlanHotspot20OperatorsItemEnum_AMERIBAND                 WlanHotspot20OperatorsItemEnum = "ameriband"
	WlanHotspot20OperatorsItemEnum_ATT                       WlanHotspot20OperatorsItemEnum = "att"
	WlanHotspot20OperatorsItemEnum_BOINGO                    WlanHotspot20OperatorsItemEnum = "boingo"
	WlanHotspot20OperatorsItemEnum_CHARTER                   WlanHotspot20OperatorsItemEnum = "charter"
	WlanHotspot20OperatorsItemEnum_EDUROAM                   WlanHotspot20OperatorsItemEnum = "eduroam"
	WlanHotspot20OperatorsItemEnum_GLOBALREACH               WlanHotspot20OperatorsItemEnum = "global_reach"
	WlanHotspot20OperatorsItemEnum_GOOGLE                    WlanHotspot20OperatorsItemEnum = "google"
	WlanHotspot20OperatorsItemEnum_HUGHESSYSTIQUE            WlanHotspot20OperatorsItemEnum = "hughes_systique"
	WlanHotspot20OperatorsItemEnum_OPENROAMINGLEGACY         WlanHotspot20OperatorsItemEnum = "openroaming_legacy"
	WlanHotspot20OperatorsItemEnum_OPENROAMINGSETTLED        WlanHotspot20OperatorsItemEnum = "openroaming_settled"
	WlanHotspot20OperatorsItemEnum_OPENROAMINGSETTLEMENTFREE WlanHotspot20OperatorsItemEnum = "openroaming_settlement_free"
	WlanHotspot20OperatorsItemEnum_SINGLEDIGITS              WlanHotspot20OperatorsItemEnum = "single_digits"
	WlanHotspot20OperatorsItemEnum_TMOBILE                   WlanHotspot20OperatorsItemEnum = "tmobile"
	WlanHotspot20OperatorsItemEnum_VERIZON                   WlanHotspot20OperatorsItemEnum = "verizon"
)

// WlanInterfaceEnum is a string enum.
// where this WLAN will be connected to. enum: `all`, `eth0`, `eth1`, `eth2`, `eth3`, `mxtunnel`, `site_mxedge`, `wxtunnel`
type WlanInterfaceEnum string

const (
	WlanInterfaceEnum_ALL        WlanInterfaceEnum = "all"
	WlanInterfaceEnum_ETH0       WlanInterfaceEnum = "eth0"
	WlanInterfaceEnum_ETH1       WlanInterfaceEnum = "eth1"
	WlanInterfaceEnum_ETH2       WlanInterfaceEnum = "eth2"
	WlanInterfaceEnum_ETH3       WlanInterfaceEnum = "eth3"
	WlanInterfaceEnum_MXTUNNEL   WlanInterfaceEnum = "mxtunnel"
	WlanInterfaceEnum_SITEMXEDGE WlanInterfaceEnum = "site_mxedge"
	WlanInterfaceEnum_WXTUNNEL   WlanInterfaceEnum = "wxtunnel"
)

// WlanPortalAuthEnum is a string enum.
// authentication scheme. enum: `amazon`, `azure`, `email`, `external`, `facebook`, `google`, `microsoft`, `multi`, `none`, `password`, `sms`, `sponsor`, `sso`
type WlanPortalAuthEnum string

const (
	WlanPortalAuthEnum_AMAZON    WlanPortalAuthEnum = "amazon"
	WlanPortalAuthEnum_AZURE     WlanPortalAuthEnum = "azure"
	WlanPortalAuthEnum_EMAIL     WlanPortalAuthEnum = "email"
	WlanPortalAuthEnum_EXTERNAL  WlanPortalAuthEnum = "external"
	WlanPortalAuthEnum_FACEBOOK  WlanPortalAuthEnum = "facebook"
	WlanPortalAuthEnum_GOOGLE    WlanPortalAuthEnum = "google"
	WlanPortalAuthEnum_MICROSOFT WlanPortalAuthEnum = "microsoft"
	WlanPortalAuthEnum_MULTI     WlanPortalAuthEnum = "multi"
	WlanPortalAuthEnum_NONE      WlanPortalAuthEnum = "none"
	WlanPortalAuthEnum_PASSWORD  WlanPortalAuthEnum = "password"
	WlanPortalAuthEnum_SMS       WlanPortalAuthEnum = "sms"
	WlanPortalAuthEnum_SPONSOR   WlanPortalAuthEnum = "sponsor"
	WlanPortalAuthEnum_SSO       WlanPortalAuthEnum = "sso"
)

// WlanPortalIdpSignAlgoEnum is a string enum.
// Optional if `wlan_portal_auth`==`sso`, Signing algorithm for SAML Assertion. enum: `sha1`, `sha256`, `sha384`, `sha512`
type WlanPortalIdpSignAlgoEnum string

const (
	WlanPortalIdpSignAlgoEnum_SHA1   WlanPortalIdpSignAlgoEnum = "sha1"
	WlanPortalIdpSignAlgoEnum_SHA256 WlanPortalIdpSignAlgoEnum = "sha256"
	WlanPortalIdpSignAlgoEnum_SHA384 WlanPortalIdpSignAlgoEnum = "sha384"
	WlanPortalIdpSignAlgoEnum_SHA512 WlanPortalIdpSignAlgoEnum = "sha512"
)

// WlanPortalSmsProviderEnum is a string enum.
// Optional if `sms_enabled`==`true`. enum: `broadnet`, `clickatell`, `gupshup`, `manual`, `puzzel`, `smsglobal`, `telstra`, `twilio`
type WlanPortalSmsProviderEnum string

const (
	WlanPortalSmsProviderEnum_BROADNET   WlanPortalSmsProviderEnum = "broadnet"
	WlanPortalSmsProviderEnum_CLICKATELL WlanPortalSmsProviderEnum = "clickatell"
	WlanPortalSmsProviderEnum_GUPSHUP    WlanPortalSmsProviderEnum = "gupshup"
	WlanPortalSmsProviderEnum_MANUAL     WlanPortalSmsProviderEnum = "manual"
	WlanPortalSmsProviderEnum_PUZZEL     WlanPortalSmsProviderEnum = "puzzel"
	WlanPortalSmsProviderEnum_TELSTRA    WlanPortalSmsProviderEnum = "telstra"
	WlanPortalSmsProviderEnum_TWILIO     WlanPortalSmsProviderEnum = "twilio"
	WlanPortalSmsProviderEnum_SMSGLOBAL  WlanPortalSmsProviderEnum = "smsglobal"
)

// WlanPortalSsoNameidFormatEnum is a string enum.
// Optional if `wlan_portal_auth`==`sso`. enum: `email`, `unspecified`
type WlanPortalSsoNameidFormatEnum string

const (
	WlanPortalSsoNameidFormatEnum_EMAIL       WlanPortalSsoNameidFormatEnum = "email"
	WlanPortalSsoNameidFormatEnum_UNSPECIFIED WlanPortalSsoNameidFormatEnum = "unspecified"
)

// WlanQosClassEnum is a string enum.
// enum: `background`, `best_effort`, `video`, `voice`
type WlanQosClassEnum string

const (
	WlanQosClassEnum_BACKGROUND WlanQosClassEnum = "background"
	WlanQosClassEnum_BESTEFFORT WlanQosClassEnum = "best_effort"
	WlanQosClassEnum_VIDEO      WlanQosClassEnum = "video"
	WlanQosClassEnum_VOICE      WlanQosClassEnum = "voice"
)

// WlanRoamModeEnum is a string enum.
// enum: `11r`, `OKC`, `NONE`
type WlanRoamModeEnum string

const (
	WlanRoamModeEnum_ENUM11R WlanRoamModeEnum = "11r"
	WlanRoamModeEnum_NONE    WlanRoamModeEnum = "NONE"
	WlanRoamModeEnum_OKC     WlanRoamModeEnum = "OKC"
)

// WxlanRuleActionEnum is a string enum.
// type of action, allow / block. enum: `allow`, `block`
type WxlanRuleActionEnum string

const (
	WxlanRuleActionEnum_ALLOW WxlanRuleActionEnum = "allow"
	WxlanRuleActionEnum_BLOCK WxlanRuleActionEnum = "block"
)

// WxlanTagMatchEnum is a string enum.
// required if `type`==`match`. enum: `ap_id`, `app`, `asset_mac`, `client_mac`, `gbp_tag`, `hostname`, `ip_range_subnet`, `port`, `psk_name`, `psk_role`, `radius_attr`, `radius_class`, `radius_group`, `radius_username`, `sdkclient_uuid`, `wlan_id`
type WxlanTagMatchEnum string

const (
	WxlanTagMatchEnum_APID           WxlanTagMatchEnum = "ap_id"
	WxlanTagMatchEnum_APP            WxlanTagMatchEnum = "app"
	WxlanTagMatchEnum_ASSETMAC       WxlanTagMatchEnum = "asset_mac"
	WxlanTagMatchEnum_CLIENTMAC      WxlanTagMatchEnum = "client_mac"
	WxlanTagMatchEnum_GBPTAG         WxlanTagMatchEnum = "gbp_tag"
	WxlanTagMatchEnum_HOSTNAME       WxlanTagMatchEnum = "hostname"
	WxlanTagMatchEnum_IPRANGESUBNET  WxlanTagMatchEnum = "ip_range_subnet"
	WxlanTagMatchEnum_PORT           WxlanTagMatchEnum = "port"
	WxlanTagMatchEnum_PSKNAME        WxlanTagMatchEnum = "psk_name"
	WxlanTagMatchEnum_PSKROLE        WxlanTagMatchEnum = "psk_role"
	WxlanTagMatchEnum_RADIUSATTR     WxlanTagMatchEnum = "radius_attr"
	WxlanTagMatchEnum_RADIUSCLASS    WxlanTagMatchEnum = "radius_class"
	WxlanTagMatchEnum_RADIUSGROUP    WxlanTagMatchEnum = "radius_group"
	WxlanTagMatchEnum_RADIUSUSERNAME WxlanTagMatchEnum = "radius_username"
	WxlanTagMatchEnum_SDKCLIENTUUID  WxlanTagMatchEnum = "sdkclient_uuid"
	WxlanTagMatchEnum_WLANID         WxlanTagMatchEnum = "wlan_id"
)

// WxlanTagOperationEnum is a string enum.
// required if `type`==`match`, type of tag (inclusive/exclusive). enum: `in`, `not_in`
type WxlanTagOperationEnum string

const (
	WxlanTagOperationEnum_IN    WxlanTagOperationEnum = "in"
	WxlanTagOperationEnum_NOTIN WxlanTagOperationEnum = "not_in"
)

// WxlanTagTypeEnum is a string enum.
// enum: `client`, `gbp_resource`, `match`, `resource`, `spec`, `subnet`, `vlan`
type WxlanTagTypeEnum string

const (
	WxlanTagTypeEnum_CLIENT      WxlanTagTypeEnum = "client"
	WxlanTagTypeEnum_GBPRESOURCE WxlanTagTypeEnum = "gbp_resource"
	WxlanTagTypeEnum_MATCH       WxlanTagTypeEnum = "match"
	WxlanTagTypeEnum_RESOURCE    WxlanTagTypeEnum = "resource"
	WxlanTagTypeEnum_SPEC        WxlanTagTypeEnum = "spec"
	WxlanTagTypeEnum_SUBNET      WxlanTagTypeEnum = "subnet"
	WxlanTagTypeEnum_VLAN        WxlanTagTypeEnum = "vlan"
)

// WxlanTunnelSessionEthertypeEnum is a string enum.
// Frame type carried by this tunnel session. enum: `ethernet`, `vlan`
type WxlanTunnelSessionEthertypeEnum string

const (
	WxlanTunnelSessionEthertypeEnum_ETHERNET WxlanTunnelSessionEthertypeEnum = "ethernet"
	WxlanTunnelSessionEthertypeEnum_VLAN     WxlanTunnelSessionEthertypeEnum = "vlan"
)

// ZoneScopeEnum is a string enum.
// enum: `map`, `rssizone`, `site`, `zone`
type ZoneScopeEnum string

const (
	ZoneScopeEnum_ENUMMAP  ZoneScopeEnum = "map"
	ZoneScopeEnum_RSSIZONE ZoneScopeEnum = "rssizone"
	ZoneScopeEnum_SITE     ZoneScopeEnum = "site"
	ZoneScopeEnum_ZONE     ZoneScopeEnum = "zone"
)

// ZoneTypeEnum is a string enum.
// Zone collection type, either regular zones or RSSI zones. enum: `rssizones`, `zones`
type ZoneTypeEnum string

const (
	ZoneTypeEnum_RSSIZONES ZoneTypeEnum = "rssizones"
	ZoneTypeEnum_ZONES     ZoneTypeEnum = "zones"
)

// CodeChallengeMethodEnum is a string enum.
type CodeChallengeMethodEnum string

const (
	CodeChallengeMethodEnum_S256 CodeChallengeMethodEnum = "S256"
)

// ErrorEnum is a string enum.
// Error code. enum: `login_required`
type ErrorEnum string

const (
	ErrorEnum_LOGINREQUIRED ErrorEnum = "login_required"
)

// ResponseTypeEnum is a string enum.
type ResponseTypeEnum string

const (
	ResponseTypeEnum_CODE ResponseTypeEnum = "code"
)

// OAuthProviderErrorEnum is a string enum.
// OAuth 2 Authorization error codes
type OAuthProviderErrorEnum string

const (
	OAuthProviderErrorEnum_INVALIDREQUEST       OAuthProviderErrorEnum = "invalid_request"
	OAuthProviderErrorEnum_INVALIDCLIENT        OAuthProviderErrorEnum = "invalid_client"
	OAuthProviderErrorEnum_INVALIDGRANT         OAuthProviderErrorEnum = "invalid_grant"
	OAuthProviderErrorEnum_UNAUTHORIZEDCLIENT   OAuthProviderErrorEnum = "unauthorized_client"
	OAuthProviderErrorEnum_UNSUPPORTEDGRANTTYPE OAuthProviderErrorEnum = "unsupported_grant_type"
	OAuthProviderErrorEnum_INVALIDSCOPE         OAuthProviderErrorEnum = "invalid_scope"
)
