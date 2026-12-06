// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package mistapi

import (
	"os"
)

// ConfigurationOptions represents a function type that can be used to apply options to the Configuration struct.
type ConfigurationOptions func(*Configuration)

// Configuration holds configuration settings.
type Configuration struct {
	accept               string
	environment          Environment
	httpConfiguration    HttpConfiguration
	apiTokenCredentials  ApiTokenCredentials
	csrfTokenCredentials CsrfTokenCredentials
	oauth2Credentials    Oauth2Credentials
	loggerConfiguration  LoggerConfiguration
}

// newConfiguration creates a new Configuration with the provided options.
func newConfiguration(options ...ConfigurationOptions) Configuration {
	config := Configuration{}

	for _, option := range options {
		option(&config)
	}
	return config
}

// cloneWithOptions provides configuration with the provided options.
func (config Configuration) cloneWithOptions(options ...ConfigurationOptions) Configuration {
	for _, option := range options {
		option(&config)
	}
	return config
}

// WithAccept is an option that sets the Accept in the Configuration.
func WithAccept(accept string) ConfigurationOptions {
	return func(c *Configuration) {
		c.accept = accept
	}
}

// WithEnvironment is an option that sets the Environment in the Configuration.
func WithEnvironment(environment Environment) ConfigurationOptions {
	return func(c *Configuration) {
		c.environment = environment
	}
}

// WithHttpConfiguration is an option that sets the HttpConfiguration in the Configuration.
func WithHttpConfiguration(httpConfiguration HttpConfiguration) ConfigurationOptions {
	return func(c *Configuration) {
		c.httpConfiguration = httpConfiguration
	}
}

// WithApiTokenCredentials is an option that sets the ApiTokenCredentials in the Configuration.
func WithApiTokenCredentials(apiTokenCredentials ApiTokenCredentials) ConfigurationOptions {
	return func(c *Configuration) {
		c.apiTokenCredentials = apiTokenCredentials
	}
}

// WithCsrfTokenCredentials is an option that sets the CsrfTokenCredentials in the Configuration.
func WithCsrfTokenCredentials(csrfTokenCredentials CsrfTokenCredentials) ConfigurationOptions {
	return func(c *Configuration) {
		c.csrfTokenCredentials = csrfTokenCredentials
	}
}

// WithOauth2Credentials is an option that sets the Oauth2Credentials in the Configuration.
func WithOauth2Credentials(oauth2Credentials Oauth2Credentials) ConfigurationOptions {
	return func(c *Configuration) {
		c.oauth2Credentials = oauth2Credentials
	}
}

// WithLoggerConfiguration is an option that sets the LoggerConfiguration in the Configuration.
func WithLoggerConfiguration(options ...LoggerOptions) ConfigurationOptions {
	return func(c *Configuration) {
		c.loggerConfiguration = NewLoggerConfiguration(options...)
	}
}

// Accept returns the accept from the Configuration.
func (c Configuration) Accept() string {
	return c.accept
}

// Environment returns the environment from the Configuration.
func (c Configuration) Environment() Environment {
	return c.environment
}

// HttpConfiguration returns the httpConfiguration from the Configuration.
func (c Configuration) HttpConfiguration() HttpConfiguration {
	return c.httpConfiguration
}

// ApiTokenCredentials returns the apiTokenCredentials from the Configuration.
func (c Configuration) ApiTokenCredentials() ApiTokenCredentials {
	return c.apiTokenCredentials
}

// CsrfTokenCredentials returns the csrfTokenCredentials from the Configuration.
func (c Configuration) CsrfTokenCredentials() CsrfTokenCredentials {
	return c.csrfTokenCredentials
}

// Oauth2Credentials returns the oauth2Credentials from the Configuration.
func (c Configuration) Oauth2Credentials() Oauth2Credentials {
	return c.oauth2Credentials
}

// CreateConfigurationFromEnvironment creates a new Configuration with default settings.
// It also configures various Configuration options.
func CreateConfigurationFromEnvironment(options ...ConfigurationOptions) Configuration {
	config := DefaultConfiguration()

	accept := os.Getenv("MISTAPI_ACCEPT")
	if accept != "" {
		config.accept = accept
	}
	environment := os.Getenv("MISTAPI_ENVIRONMENT")
	if environment != "" {
		config.environment = Environment(environment)
	}
	authorization := os.Getenv("MISTAPI_AUTHORIZATION")
	if authorization != "" {
		config.apiTokenCredentials.authorization = authorization
	}
	xCSRFToken := os.Getenv("MISTAPI_X_CSRF_TOKEN")
	if xCSRFToken != "" {
		config.csrfTokenCredentials.xCSRFToken = xCSRFToken
	}
	oAuthClientId := os.Getenv("MISTAPI_O_AUTH_CLIENT_ID")
	if oAuthClientId != "" {
		config.oauth2Credentials.oAuthClientId = oAuthClientId
	}
	oAuthClientSecret := os.Getenv("MISTAPI_O_AUTH_CLIENT_SECRET")
	if oAuthClientSecret != "" {
		config.oauth2Credentials.oAuthClientSecret = oAuthClientSecret
	}
	oAuthRedirectUri := os.Getenv("MISTAPI_O_AUTH_REDIRECT_URI")
	if oAuthRedirectUri != "" {
		config.oauth2Credentials.oAuthRedirectUri = oAuthRedirectUri
	}
	for _, option := range options {
		option(&config)
	}
	return config
}

// Server represents available servers.
type Server string

const (
	APIHOST Server = "API Host"
)

// Environment represents available environments.
type Environment string

const (
	MIST_GLOBAL_01 Environment = "Mist Global 01"
	MIST_GLOBAL_02 Environment = "Mist Global 02"
	MIST_GLOBAL_03 Environment = "Mist Global 03"
	MIST_GLOBAL_04 Environment = "Mist Global 04"
	MIST_GLOBAL_05 Environment = "Mist Global 05"
	MIST_EMEA_01   Environment = "Mist EMEA 01"
	MIST_EMEA_02   Environment = "Mist EMEA 02"
	MIST_EMEA_03   Environment = "Mist EMEA 03"
	MIST_EMEA_04   Environment = "Mist EMEA 04"
	MIST_APAC_01   Environment = "Mist APAC 01"
	AWS_STAGING    Environment = "AWS Staging"
	GOV_CLOUD      Environment = "GOV CLOUD"
	MIST_APAC_02   Environment = "Mist APAC 02"
	MIST_APAC_03   Environment = "Mist APAC 03"
)

// CreateRetryConfiguration creates a new RetryConfiguration with the provided options.
func CreateRetryConfiguration(options ...RetryConfigurationOptions) RetryConfiguration {
	config := DefaultRetryConfiguration()

	for _, option := range options {
		option(&config)
	}
	return config
}

// CreateHttpConfiguration creates a new HttpConfiguration with the provided options.
func CreateHttpConfiguration(options ...HttpConfigurationOptions) HttpConfiguration {
	config := DefaultHttpConfiguration()

	for _, option := range options {
		option(&config)
	}
	return config
}

// CreateConfiguration creates a new Configuration with the provided options.
func CreateConfiguration(options ...ConfigurationOptions) Configuration {
	config := DefaultConfiguration()

	for _, option := range options {
		option(&config)
	}
	return config
}
