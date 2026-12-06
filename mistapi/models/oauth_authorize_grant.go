// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// OauthAuthorizeGrant represents a OauthAuthorizeGrant struct.
// Consent granted by the user for an OAuth2 authorization request. The user must hold at least the role the API token grants for every scope it covers (hierarchy-aware, e.g. an org admin can authorize a site-scoped token and an MSP admin can authorize an org-scoped token)
type OauthAuthorizeGrant struct {
	// Composite `<org_id>.<token_id>` of the API token (`oauth_client_id`)
	ClientId string `json:"client_id"`
	// Required for a loopback redirect or when the client has `oauth_pkce_required` set. BASE64URL(SHA256(code_verifier))
	CodeChallenge *string `json:"code_challenge,omitempty"`
	// Must exactly match one of the registered `oauth_redirect_uris` of the API token, or be the loopback URL `http://127.0.0.1[:port]`
	RedirectUri string `json:"redirect_uri"`
	// Opaque value returned unchanged to the client
	State                string                 `json:"state"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for OauthAuthorizeGrant,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (o OauthAuthorizeGrant) String() string {
	return fmt.Sprintf(
		"OauthAuthorizeGrant[ClientId=%v, CodeChallenge=%v, RedirectUri=%v, State=%v, AdditionalProperties=%v]",
		o.ClientId, o.CodeChallenge, o.RedirectUri, o.State, o.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for OauthAuthorizeGrant.
// It customizes the JSON marshaling process for OauthAuthorizeGrant objects.
func (o OauthAuthorizeGrant) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(o.AdditionalProperties,
		"client_id", "code_challenge", "redirect_uri", "state"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(o.toMap())
}

// toMap converts the OauthAuthorizeGrant object to a map representation for JSON marshaling.
func (o OauthAuthorizeGrant) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, o.AdditionalProperties)
	structMap["client_id"] = o.ClientId
	if o.CodeChallenge != nil {
		structMap["code_challenge"] = o.CodeChallenge
	}
	structMap["redirect_uri"] = o.RedirectUri
	structMap["state"] = o.State
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for OauthAuthorizeGrant.
// It customizes the JSON unmarshaling process for OauthAuthorizeGrant objects.
func (o *OauthAuthorizeGrant) UnmarshalJSON(input []byte) error {
	var temp tempOauthAuthorizeGrant
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	err = temp.validate()
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "client_id", "code_challenge", "redirect_uri", "state")
	if err != nil {
		return err
	}
	o.AdditionalProperties = additionalProperties

	o.ClientId = *temp.ClientId
	o.CodeChallenge = temp.CodeChallenge
	o.RedirectUri = *temp.RedirectUri
	o.State = *temp.State
	return nil
}

// tempOauthAuthorizeGrant is a temporary struct used for validating the fields of OauthAuthorizeGrant.
type tempOauthAuthorizeGrant struct {
	ClientId      *string `json:"client_id"`
	CodeChallenge *string `json:"code_challenge,omitempty"`
	RedirectUri   *string `json:"redirect_uri"`
	State         *string `json:"state"`
}

func (o *tempOauthAuthorizeGrant) validate() error {
	var errs []string
	if o.ClientId == nil {
		errs = append(errs, "required field `client_id` is missing for type `oauth_authorize_grant`")
	}
	if o.RedirectUri == nil {
		errs = append(errs, "required field `redirect_uri` is missing for type `oauth_authorize_grant`")
	}
	if o.State == nil {
		errs = append(errs, "required field `state` is missing for type `oauth_authorize_grant`")
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "\n"))
}
