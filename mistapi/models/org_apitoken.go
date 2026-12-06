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

// OrgApitoken represents a OrgApitoken struct.
// Organization API token with scoped privileges
// **Note:**
// `privileges` is required to create the object, but may not be returned in the POST API response. Retrieve the token afterward to inspect it.
type OrgApitoken struct {
	// email of the token creator / null if creator is deleted
	CreatedBy Optional[string] `json:"created_by"`
	// When the object has been created, in epoch
	CreatedTime *float64 `json:"created_time,omitempty"`
	// Unique ID of the object instance in the Mist Organization
	Id *uuid.UUID `json:"id,omitempty"`
	// Token secret key. The full API Token is only returned when the API token is created and can only be partially retrieved afterward
	Key *string `json:"key,omitempty"`
	// Epoch timestamp when the token was last used, or null if it has not been used
	LastUsed Optional[float64] `json:"last_used"`
	// Display name of the organization API token
	Name string `json:"name"`
	// Composite OAuth2 `client_id` (`<org_id>.<token_id>`) to use when the token is used as an OAuth2 client. Only present when `oauth_enabled`==`true`
	OauthClientId *string `json:"oauth_client_id,omitempty"`
	// Whether this token can be used as an OAuth2 client. When enabled, the response includes an `oauth_client_id` to use as the OAuth2 `client_id`, and the token `key` is the `client_secret`
	OauthEnabled *bool `json:"oauth_enabled,omitempty"`
	// Require PKCE (`code_challenge` with `S256`) on the authorize request for all redirect URIs. PKCE is always enforced for loopback (`http://127.0.0.1[:port]`) redirects regardless of this flag; set this to also mandate it for the pre-registered `https` redirect URIs
	OauthPkceRequired *bool `json:"oauth_pkce_required,omitempty"`
	// Pre-registered OAuth2 redirect URIs. Each must be an absolute `https` URL and is matched exactly at `/orgs/oauth/authorize`. The loopback URL `http://127.0.0.1[:port]` is always allowed for native/CLI clients and need not be listed
	OauthRedirectUris []string `json:"oauth_redirect_uris,omitempty"`
	// Access token TTL in seconds when the token is used as an OAuth2 client
	OauthTtl *int `json:"oauth_ttl,omitempty"`
	// Unique identifier of a Mist organization
	OrgId *uuid.UUID `json:"org_id,omitempty"`
	// List of privileges the token has on the orgs/sites
	Privileges []PrivilegeOrg `json:"privileges,omitempty"`
	// List of allowed IP addresses from where the token can be used from. At most 10 IP addresses can be specified.
	SrcIps               []string               `json:"src_ips,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for OrgApitoken,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (o OrgApitoken) String() string {
	return fmt.Sprintf(
		"OrgApitoken[CreatedBy=%v, CreatedTime=%v, Id=%v, Key=%v, LastUsed=%v, Name=%v, OauthClientId=%v, OauthEnabled=%v, OauthPkceRequired=%v, OauthRedirectUris=%v, OauthTtl=%v, OrgId=%v, Privileges=%v, SrcIps=%v, AdditionalProperties=%v]",
		o.CreatedBy, o.CreatedTime, o.Id, o.Key, o.LastUsed, o.Name, o.OauthClientId, o.OauthEnabled, o.OauthPkceRequired, o.OauthRedirectUris, o.OauthTtl, o.OrgId, o.Privileges, o.SrcIps, o.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for OrgApitoken.
// It customizes the JSON marshaling process for OrgApitoken objects.
func (o OrgApitoken) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(o.AdditionalProperties,
		"created_by", "created_time", "id", "key", "last_used", "name", "oauth_client_id", "oauth_enabled", "oauth_pkce_required", "oauth_redirect_uris", "oauth_ttl", "org_id", "privileges", "src_ips"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(o.toMap())
}

// toMap converts the OrgApitoken object to a map representation for JSON marshaling.
func (o OrgApitoken) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, o.AdditionalProperties)
	if o.CreatedBy.IsValueSet() {
		if o.CreatedBy.Value() != nil {
			structMap["created_by"] = o.CreatedBy.Value()
		} else {
			structMap["created_by"] = nil
		}
	}
	if o.CreatedTime != nil {
		structMap["created_time"] = o.CreatedTime
	}
	if o.Id != nil {
		structMap["id"] = o.Id
	}
	if o.Key != nil {
		structMap["key"] = o.Key
	}
	if o.LastUsed.IsValueSet() {
		if o.LastUsed.Value() != nil {
			structMap["last_used"] = o.LastUsed.Value()
		} else {
			structMap["last_used"] = nil
		}
	}
	structMap["name"] = o.Name
	if o.OauthClientId != nil {
		structMap["oauth_client_id"] = o.OauthClientId
	}
	if o.OauthEnabled != nil {
		structMap["oauth_enabled"] = o.OauthEnabled
	}
	if o.OauthPkceRequired != nil {
		structMap["oauth_pkce_required"] = o.OauthPkceRequired
	}
	if o.OauthRedirectUris != nil {
		structMap["oauth_redirect_uris"] = o.OauthRedirectUris
	}
	if o.OauthTtl != nil {
		structMap["oauth_ttl"] = o.OauthTtl
	}
	if o.OrgId != nil {
		structMap["org_id"] = o.OrgId
	}
	if o.Privileges != nil {
		structMap["privileges"] = o.Privileges
	}
	if o.SrcIps != nil {
		structMap["src_ips"] = o.SrcIps
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for OrgApitoken.
// It customizes the JSON unmarshaling process for OrgApitoken objects.
func (o *OrgApitoken) UnmarshalJSON(input []byte) error {
	var temp tempOrgApitoken
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	err = temp.validate()
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "created_by", "created_time", "id", "key", "last_used", "name", "oauth_client_id", "oauth_enabled", "oauth_pkce_required", "oauth_redirect_uris", "oauth_ttl", "org_id", "privileges", "src_ips")
	if err != nil {
		return err
	}
	o.AdditionalProperties = additionalProperties

	o.CreatedBy = temp.CreatedBy
	o.CreatedTime = temp.CreatedTime
	o.Id = temp.Id
	o.Key = temp.Key
	o.LastUsed = temp.LastUsed
	o.Name = *temp.Name
	o.OauthClientId = temp.OauthClientId
	o.OauthEnabled = temp.OauthEnabled
	o.OauthPkceRequired = temp.OauthPkceRequired
	o.OauthRedirectUris = temp.OauthRedirectUris
	o.OauthTtl = temp.OauthTtl
	o.OrgId = temp.OrgId
	o.Privileges = temp.Privileges
	o.SrcIps = temp.SrcIps
	return nil
}

// tempOrgApitoken is a temporary struct used for validating the fields of OrgApitoken.
type tempOrgApitoken struct {
	CreatedBy         Optional[string]  `json:"created_by"`
	CreatedTime       *float64          `json:"created_time,omitempty"`
	Id                *uuid.UUID        `json:"id,omitempty"`
	Key               *string           `json:"key,omitempty"`
	LastUsed          Optional[float64] `json:"last_used"`
	Name              *string           `json:"name"`
	OauthClientId     *string           `json:"oauth_client_id,omitempty"`
	OauthEnabled      *bool             `json:"oauth_enabled,omitempty"`
	OauthPkceRequired *bool             `json:"oauth_pkce_required,omitempty"`
	OauthRedirectUris []string          `json:"oauth_redirect_uris,omitempty"`
	OauthTtl          *int              `json:"oauth_ttl,omitempty"`
	OrgId             *uuid.UUID        `json:"org_id,omitempty"`
	Privileges        []PrivilegeOrg    `json:"privileges,omitempty"`
	SrcIps            []string          `json:"src_ips,omitempty"`
}

func (o *tempOrgApitoken) validate() error {
	var errs []string
	if o.Name == nil {
		errs = append(errs, "required field `name` is missing for type `org_apitoken`")
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "\n"))
}
