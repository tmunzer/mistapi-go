// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"errors"
	"fmt"
)

// AccountOauthUpdate represents a AccountOauthUpdate struct.
// Account settings payload for updating a linked OAuth application account. Infoblox accounts use `api_key` and `cloud_name` (the account is identified by the path); other apps use `account_id` and their app-specific settings
type AccountOauthUpdate struct {
	value                   any
	isAccountOauthConfig    bool
	isAccountInfobloxUpdate bool
}

// String implements the fmt.Stringer interface for AccountOauthUpdate,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (a AccountOauthUpdate) String() string {
	return fmt.Sprintf("%v", a.value)
}

// MarshalJSON implements the json.Marshaler interface for AccountOauthUpdate.
// It customizes the JSON marshaling process for AccountOauthUpdate objects.
func (a AccountOauthUpdate) MarshalJSON() (
	[]byte,
	error) {
	if a.value == nil {
		return nil, errors.New("No underlying type is set. Please use any of the `models.AccountOauthUpdateContainer.From*` functions to initialize the AccountOauthUpdate object.")
	}
	return json.Marshal(a.toMap())
}

// toMap converts the AccountOauthUpdate object to a map representation for JSON marshaling.
func (a *AccountOauthUpdate) toMap() any {
	switch obj := a.value.(type) {
	case *AccountOauthConfig:
		return obj.toMap()
	case *AccountInfobloxUpdate:
		return obj.toMap()
	}
	return nil
}

// UnmarshalJSON implements the json.Unmarshaler interface for AccountOauthUpdate.
// It customizes the JSON unmarshaling process for AccountOauthUpdate objects.
func (a *AccountOauthUpdate) UnmarshalJSON(input []byte) error {
	result, err := UnmarshallOneOf(input,
		NewTypeHolder(&AccountOauthConfig{}, false, &a.isAccountOauthConfig),
		NewTypeHolder(&AccountInfobloxUpdate{}, false, &a.isAccountInfobloxUpdate),
	)

	a.value = result
	return err
}

func (a *AccountOauthUpdate) AsAccountOauthConfig() (
	*AccountOauthConfig,
	bool) {
	if !a.isAccountOauthConfig {
		return nil, false
	}
	return a.value.(*AccountOauthConfig), true
}

func (a *AccountOauthUpdate) AsAccountInfobloxUpdate() (
	*AccountInfobloxUpdate,
	bool) {
	if !a.isAccountInfobloxUpdate {
		return nil, false
	}
	return a.value.(*AccountInfobloxUpdate), true
}

// internalAccountOauthUpdate represents a accountOauthUpdate struct.
// Account settings payload for updating a linked OAuth application account. Infoblox accounts use `api_key` and `cloud_name` (the account is identified by the path); other apps use `account_id` and their app-specific settings
type internalAccountOauthUpdate struct{}

var AccountOauthUpdateContainer internalAccountOauthUpdate

// The internalAccountOauthUpdate instance, wrapping the provided AccountOauthConfig value.
func (a *internalAccountOauthUpdate) FromAccountOauthConfig(val AccountOauthConfig) AccountOauthUpdate {
	return AccountOauthUpdate{value: &val}
}

// The internalAccountOauthUpdate instance, wrapping the provided AccountInfobloxUpdate value.
func (a *internalAccountOauthUpdate) FromAccountInfobloxUpdate(val AccountInfobloxUpdate) AccountOauthUpdate {
	return AccountOauthUpdate{value: &val}
}
