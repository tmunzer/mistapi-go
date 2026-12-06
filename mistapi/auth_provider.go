// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package mistapi

import (
	"github.com/apimatic/go-core-runtime/https"
)

// createAuthenticationFromConfig returns a map of auth interfaces that provides authentications for API calls.
func createAuthenticationFromConfig(config Configuration) map[string]https.AuthInterface {
	return map[string]https.AuthInterface{
		"apiToken":  config.ApiTokenCredentials(),
		"csrfToken": config.CsrfTokenCredentials(),
		"oauth2":    config.Oauth2Credentials(),
	}
}
