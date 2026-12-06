// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
)

// AccountOauthInfoAccount represents a AccountOauthInfoAccount struct.
// OAuth linked apps account info
type AccountOauthInfoAccount struct {
	// Linked app account id
	AccountId *string `json:"account_id,omitempty"`
	// For Prisma accounts only, tunnel auto probe subnet
	AutoProbeSubnet *string `json:"auto_probe_subnet,omitempty"`
	// Customer account Client ID
	ClientId *string `json:"client_id,omitempty"`
	// Cloud/datacenter the linked account authenticates against. For VMware accounts, the Workspace ONE UEM datacenter (`na`, `emea`, `apac`, `uat`) and for Infoblox accounts, the CSP console region (`us`, `eu`); may be absent or `null` for accounts linked before it was supported
	CloudName *string `json:"cloud_name,omitempty"`
	// Name of the company whose account mist has subscribed to
	Company *string `json:"company,omitempty"`
	// For Infoblox accounts only, numeric CSP ID associated with the linked account
	CspId Optional[string] `json:"csp_id"`
	// For Prisma accounts only, tunnel probe enable/disable
	EnableProbe *bool `json:"enable_probe,omitempty"`
	// This error is provided when the account fails to fetch token/data
	Error *string `json:"error,omitempty"`
	// Read-only OAuth account error messages
	Errors []string `json:"errors,omitempty"`
	// For Infoblox accounts only, epoch timestamp when the API key will expire
	ExpiresAt *int `json:"expires_at,omitempty"`
	// For Infoblox accounts only, Infoblox's own account UUID. A link is rejected if this account is already linked
	InfobloxAccountId *string `json:"infoblox_account_id,omitempty"`
	// Customer account instance URL
	InstanceUrl *string `json:"instance_url,omitempty"`
	// For ZDX Account only, Customer account API key ID
	KeyId *string `json:"key_id,omitempty"`
	// Is the last data pull for account is successful or not
	LastStatus *string `json:"last_status,omitempty"`
	// Last data pull timestamp, background jobs that pull account data
	LastSync *int64 `json:"last_sync,omitempty"`
	// First name of the user who linked the account
	LinkedBy *string `json:"linked_by,omitempty"`
	// Timestamp when this third-party account was linked
	LinkedTimestamp *float64 `json:"linked_timestamp,omitempty"`
	// Zoom daily api request quota, https://developers.zoom.us/docs/api/rest/rate-limits/
	MaxDailyApiRequests *int `json:"max_daily_api_requests,omitempty"`
	// Display name of the linked third-party account or company
	Name *string `json:"name,omitempty"`
	// Customer account password instance URL
	Password *string `json:"password,omitempty"`
	// For Prisma accounts, the Prisma region. For CrowdStrike accounts, the CrowdStrike cloud region the account is hosted in
	Region *string `json:"region,omitempty"`
	// For Prisma accounts only, property key is the region name. Regions with allocated bandwidth
	Regions map[string]AccountOauthInfoAccountRegion `json:"regions,omitempty"`
	// For Prisma accounts only
	ServiceAccountName *string `json:"service_account_name,omitempty"`
	// For Prisma accounts only, property key is the service connection name
	ServiceConnections map[string]AccountOauthInfoAccountServiceConnection `json:"service_connections,omitempty"`
	// Smart group membership for determining compliance status
	SmartgroupName *string `json:"smartgroup_name,omitempty"`
	// For Prisma accounts only, Prisma Tenant Service Group id
	TsgId *string `json:"tsg_id,omitempty"`
	// Login name configured for the linked third-party account
	Username *string `json:"username,omitempty"`
	// For Crowdstrike, JAMF, SentinelOne and VMWare accounts only
	WebhookAuthType *string `json:"webhook_auth_type,omitempty"`
	// For Crowdstrike, JAMF, SentinelOne and VMWare accounts only
	WebhookEnabled *bool `json:"webhook_enabled,omitempty"`
	// For VMWare accounts only
	WebhookPassword *string `json:"webhook_password,omitempty"`
	// For Crowdstrike accounts only
	WebhookSecret *string `json:"webhook_secret,omitempty"`
	// For JAMF and SentinelOne accounts only
	WebhookToken *string `json:"webhook_token,omitempty"`
	// For Crowdstrike, JAMF, SentinelOne and VMWare accounts only
	WebhookUrl *string `json:"webhook_url,omitempty"`
	// For VMWare accounts only
	WebhookUsername *string `json:"webhook_username,omitempty"`
	// For ZDX Account only, ZDX organization id
	ZdxOrgId             *string                `json:"zdx_org_id,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for AccountOauthInfoAccount,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (a AccountOauthInfoAccount) String() string {
	return fmt.Sprintf(
		"AccountOauthInfoAccount[AccountId=%v, AutoProbeSubnet=%v, ClientId=%v, CloudName=%v, Company=%v, CspId=%v, EnableProbe=%v, Error=%v, Errors=%v, ExpiresAt=%v, InfobloxAccountId=%v, InstanceUrl=%v, KeyId=%v, LastStatus=%v, LastSync=%v, LinkedBy=%v, LinkedTimestamp=%v, MaxDailyApiRequests=%v, Name=%v, Password=%v, Region=%v, Regions=%v, ServiceAccountName=%v, ServiceConnections=%v, SmartgroupName=%v, TsgId=%v, Username=%v, WebhookAuthType=%v, WebhookEnabled=%v, WebhookPassword=%v, WebhookSecret=%v, WebhookToken=%v, WebhookUrl=%v, WebhookUsername=%v, ZdxOrgId=%v, AdditionalProperties=%v]",
		a.AccountId, a.AutoProbeSubnet, a.ClientId, a.CloudName, a.Company, a.CspId, a.EnableProbe, a.Error, a.Errors, a.ExpiresAt, a.InfobloxAccountId, a.InstanceUrl, a.KeyId, a.LastStatus, a.LastSync, a.LinkedBy, a.LinkedTimestamp, a.MaxDailyApiRequests, a.Name, a.Password, a.Region, a.Regions, a.ServiceAccountName, a.ServiceConnections, a.SmartgroupName, a.TsgId, a.Username, a.WebhookAuthType, a.WebhookEnabled, a.WebhookPassword, a.WebhookSecret, a.WebhookToken, a.WebhookUrl, a.WebhookUsername, a.ZdxOrgId, a.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for AccountOauthInfoAccount.
// It customizes the JSON marshaling process for AccountOauthInfoAccount objects.
func (a AccountOauthInfoAccount) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(a.AdditionalProperties,
		"account_id", "auto_probe_subnet", "client_id", "cloud_name", "company", "csp_id", "enable_probe", "error", "errors", "expires_at", "infoblox_account_id", "instance_url", "key_id", "last_status", "last_sync", "linked_by", "linked_timestamp", "max_daily_api_requests", "name", "password", "region", "regions", "service_account_name", "service_connections", "smartgroup_name", "tsg_id", "username", "webhook_auth_type", "webhook_enabled", "webhook_password", "webhook_secret", "webhook_token", "webhook_url", "webhook_username", "zdx_org_id"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(a.toMap())
}

// toMap converts the AccountOauthInfoAccount object to a map representation for JSON marshaling.
func (a AccountOauthInfoAccount) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, a.AdditionalProperties)
	if a.AccountId != nil {
		structMap["account_id"] = a.AccountId
	}
	if a.AutoProbeSubnet != nil {
		structMap["auto_probe_subnet"] = a.AutoProbeSubnet
	}
	if a.ClientId != nil {
		structMap["client_id"] = a.ClientId
	}
	if a.CloudName != nil {
		structMap["cloud_name"] = a.CloudName
	}
	if a.Company != nil {
		structMap["company"] = a.Company
	}
	if a.CspId.IsValueSet() {
		if a.CspId.Value() != nil {
			structMap["csp_id"] = a.CspId.Value()
		} else {
			structMap["csp_id"] = nil
		}
	}
	if a.EnableProbe != nil {
		structMap["enable_probe"] = a.EnableProbe
	}
	if a.Error != nil {
		structMap["error"] = a.Error
	}
	if a.Errors != nil {
		structMap["errors"] = a.Errors
	}
	if a.ExpiresAt != nil {
		structMap["expires_at"] = a.ExpiresAt
	}
	if a.InfobloxAccountId != nil {
		structMap["infoblox_account_id"] = a.InfobloxAccountId
	}
	if a.InstanceUrl != nil {
		structMap["instance_url"] = a.InstanceUrl
	}
	if a.KeyId != nil {
		structMap["key_id"] = a.KeyId
	}
	if a.LastStatus != nil {
		structMap["last_status"] = a.LastStatus
	}
	if a.LastSync != nil {
		structMap["last_sync"] = a.LastSync
	}
	if a.LinkedBy != nil {
		structMap["linked_by"] = a.LinkedBy
	}
	if a.LinkedTimestamp != nil {
		structMap["linked_timestamp"] = a.LinkedTimestamp
	}
	if a.MaxDailyApiRequests != nil {
		structMap["max_daily_api_requests"] = a.MaxDailyApiRequests
	}
	if a.Name != nil {
		structMap["name"] = a.Name
	}
	if a.Password != nil {
		structMap["password"] = a.Password
	}
	if a.Region != nil {
		structMap["region"] = a.Region
	}
	if a.Regions != nil {
		structMap["regions"] = a.Regions
	}
	if a.ServiceAccountName != nil {
		structMap["service_account_name"] = a.ServiceAccountName
	}
	if a.ServiceConnections != nil {
		structMap["service_connections"] = a.ServiceConnections
	}
	if a.SmartgroupName != nil {
		structMap["smartgroup_name"] = a.SmartgroupName
	}
	if a.TsgId != nil {
		structMap["tsg_id"] = a.TsgId
	}
	if a.Username != nil {
		structMap["username"] = a.Username
	}
	if a.WebhookAuthType != nil {
		structMap["webhook_auth_type"] = a.WebhookAuthType
	}
	if a.WebhookEnabled != nil {
		structMap["webhook_enabled"] = a.WebhookEnabled
	}
	if a.WebhookPassword != nil {
		structMap["webhook_password"] = a.WebhookPassword
	}
	if a.WebhookSecret != nil {
		structMap["webhook_secret"] = a.WebhookSecret
	}
	if a.WebhookToken != nil {
		structMap["webhook_token"] = a.WebhookToken
	}
	if a.WebhookUrl != nil {
		structMap["webhook_url"] = a.WebhookUrl
	}
	if a.WebhookUsername != nil {
		structMap["webhook_username"] = a.WebhookUsername
	}
	if a.ZdxOrgId != nil {
		structMap["zdx_org_id"] = a.ZdxOrgId
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for AccountOauthInfoAccount.
// It customizes the JSON unmarshaling process for AccountOauthInfoAccount objects.
func (a *AccountOauthInfoAccount) UnmarshalJSON(input []byte) error {
	var temp tempAccountOauthInfoAccount
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "account_id", "auto_probe_subnet", "client_id", "cloud_name", "company", "csp_id", "enable_probe", "error", "errors", "expires_at", "infoblox_account_id", "instance_url", "key_id", "last_status", "last_sync", "linked_by", "linked_timestamp", "max_daily_api_requests", "name", "password", "region", "regions", "service_account_name", "service_connections", "smartgroup_name", "tsg_id", "username", "webhook_auth_type", "webhook_enabled", "webhook_password", "webhook_secret", "webhook_token", "webhook_url", "webhook_username", "zdx_org_id")
	if err != nil {
		return err
	}
	a.AdditionalProperties = additionalProperties

	a.AccountId = temp.AccountId
	a.AutoProbeSubnet = temp.AutoProbeSubnet
	a.ClientId = temp.ClientId
	a.CloudName = temp.CloudName
	a.Company = temp.Company
	a.CspId = temp.CspId
	a.EnableProbe = temp.EnableProbe
	a.Error = temp.Error
	a.Errors = temp.Errors
	a.ExpiresAt = temp.ExpiresAt
	a.InfobloxAccountId = temp.InfobloxAccountId
	a.InstanceUrl = temp.InstanceUrl
	a.KeyId = temp.KeyId
	a.LastStatus = temp.LastStatus
	a.LastSync = temp.LastSync
	a.LinkedBy = temp.LinkedBy
	a.LinkedTimestamp = temp.LinkedTimestamp
	a.MaxDailyApiRequests = temp.MaxDailyApiRequests
	a.Name = temp.Name
	a.Password = temp.Password
	a.Region = temp.Region
	a.Regions = temp.Regions
	a.ServiceAccountName = temp.ServiceAccountName
	a.ServiceConnections = temp.ServiceConnections
	a.SmartgroupName = temp.SmartgroupName
	a.TsgId = temp.TsgId
	a.Username = temp.Username
	a.WebhookAuthType = temp.WebhookAuthType
	a.WebhookEnabled = temp.WebhookEnabled
	a.WebhookPassword = temp.WebhookPassword
	a.WebhookSecret = temp.WebhookSecret
	a.WebhookToken = temp.WebhookToken
	a.WebhookUrl = temp.WebhookUrl
	a.WebhookUsername = temp.WebhookUsername
	a.ZdxOrgId = temp.ZdxOrgId
	return nil
}

// tempAccountOauthInfoAccount is a temporary struct used for validating the fields of AccountOauthInfoAccount.
type tempAccountOauthInfoAccount struct {
	AccountId           *string                                             `json:"account_id,omitempty"`
	AutoProbeSubnet     *string                                             `json:"auto_probe_subnet,omitempty"`
	ClientId            *string                                             `json:"client_id,omitempty"`
	CloudName           *string                                             `json:"cloud_name,omitempty"`
	Company             *string                                             `json:"company,omitempty"`
	CspId               Optional[string]                                    `json:"csp_id"`
	EnableProbe         *bool                                               `json:"enable_probe,omitempty"`
	Error               *string                                             `json:"error,omitempty"`
	Errors              []string                                            `json:"errors,omitempty"`
	ExpiresAt           *int                                                `json:"expires_at,omitempty"`
	InfobloxAccountId   *string                                             `json:"infoblox_account_id,omitempty"`
	InstanceUrl         *string                                             `json:"instance_url,omitempty"`
	KeyId               *string                                             `json:"key_id,omitempty"`
	LastStatus          *string                                             `json:"last_status,omitempty"`
	LastSync            *int64                                              `json:"last_sync,omitempty"`
	LinkedBy            *string                                             `json:"linked_by,omitempty"`
	LinkedTimestamp     *float64                                            `json:"linked_timestamp,omitempty"`
	MaxDailyApiRequests *int                                                `json:"max_daily_api_requests,omitempty"`
	Name                *string                                             `json:"name,omitempty"`
	Password            *string                                             `json:"password,omitempty"`
	Region              *string                                             `json:"region,omitempty"`
	Regions             map[string]AccountOauthInfoAccountRegion            `json:"regions,omitempty"`
	ServiceAccountName  *string                                             `json:"service_account_name,omitempty"`
	ServiceConnections  map[string]AccountOauthInfoAccountServiceConnection `json:"service_connections,omitempty"`
	SmartgroupName      *string                                             `json:"smartgroup_name,omitempty"`
	TsgId               *string                                             `json:"tsg_id,omitempty"`
	Username            *string                                             `json:"username,omitempty"`
	WebhookAuthType     *string                                             `json:"webhook_auth_type,omitempty"`
	WebhookEnabled      *bool                                               `json:"webhook_enabled,omitempty"`
	WebhookPassword     *string                                             `json:"webhook_password,omitempty"`
	WebhookSecret       *string                                             `json:"webhook_secret,omitempty"`
	WebhookToken        *string                                             `json:"webhook_token,omitempty"`
	WebhookUrl          *string                                             `json:"webhook_url,omitempty"`
	WebhookUsername     *string                                             `json:"webhook_username,omitempty"`
	ZdxOrgId            *string                                             `json:"zdx_org_id,omitempty"`
}
