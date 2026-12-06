// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package mistapi

import (
	"context"
	"github.com/apimatic/go-core-runtime/https"
	"github.com/apimatic/go-core-runtime/utilities"
	"github.com/google/uuid"
	"github.com/tmunzer/mistapi-go/mistapi/errors"
	"github.com/tmunzer/mistapi-go/mistapi/models"
	"net/http"
)

// OrgsLinkedApplications represents a controller struct.
type OrgsLinkedApplications struct {
	baseController
}

// NewOrgsLinkedApplications creates a new instance of OrgsLinkedApplications.
// It takes a baseController as a parameter and returns a pointer to the OrgsLinkedApplications.
func NewOrgsLinkedApplications(baseController baseController) *OrgsLinkedApplications {
	orgsLinkedApplications := OrgsLinkedApplications{baseController: baseController}
	return &orgsLinkedApplications
}

// GetOrgOauthAppLinkedStatus takes context, orgId, appName, forward as parameters and
// returns an models.ApiResponse with models.AccountOauthInfo data and
// an error if there was an issue with the request or response.
// Return linked-account status for the specified organization OAuth application and the authorization URL used to start account linking.
func (o *OrgsLinkedApplications) GetOrgOauthAppLinkedStatus(
	ctx context.Context,
	orgId uuid.UUID,
	appName models.OauthAppNameEnum,
	forward string) (
	models.ApiResponse[models.AccountOauthInfo],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/%v/setting/%v/link_accounts")
	req.AppendTemplateParams(orgId, appName)
	req.Authenticate(
		NewOrAuth(
			NewAuth("apiToken"),
			NewAuth("csrfToken"),
			NewAuth("oauth2"),
		),
	)
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "Bad Syntax", Unmarshaller: errors.NewResponseHttp400},
		"401": {Message: "Unauthorized", Unmarshaller: errors.NewResponseHttp401},
		"403": {Message: "Permission Denied", Unmarshaller: errors.NewResponseHttp403},
		"404": {Message: "Not found. The API endpoint doesn’t exist or resource doesn’ t exist", Unmarshaller: errors.NewResponseHttp404},
		"429": {Message: "Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold", Unmarshaller: errors.NewResponseHttp429},
	})
	req.QueryParam("forward", forward)

	var result models.AccountOauthInfo
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.AccountOauthInfo](decoder)
	return models.NewApiResponse(result, resp), err
}

// AddOrgOauthAppAccounts takes context, orgId, appName, body as parameters and
// returns an models.ApiResponse with models.AccountOauthInfo data and
// an error if there was an issue with the request or response.
// Add a linked account for the specified OAuth application using the app-specific account configuration payload.
func (o *OrgsLinkedApplications) AddOrgOauthAppAccounts(
	ctx context.Context,
	orgId uuid.UUID,
	appName models.OauthAppNameEnum,
	body *models.AccountOauthAdd) (
	models.ApiResponse[models.AccountOauthInfo],
	error) {
	req := o.prepareRequest(ctx, "POST", "/api/v1/orgs/%v/setting/%v/link_accounts")
	req.AppendTemplateParams(orgId, appName)
	req.Authenticate(
		NewOrAuth(
			NewAuth("apiToken"),
			NewAuth("csrfToken"),
			NewAuth("oauth2"),
		),
	)
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "Unsuccessful. For VMware, `{\"detail\": \"Invalid cloud_name\"}` is returned when `cloud_name` is not a supported datacenter. For Infoblox, `detail` is one of `Missing infoblox credentials`, `Invalid cloud_name`, `Account already added`, `Invalid API Key` or `infoblox integration disabled`"},
		"401": {Message: "Unauthorized", Unmarshaller: errors.NewResponseHttp401},
		"403": {Message: "Permission Denied", Unmarshaller: errors.NewResponseHttp403},
		"404": {Message: "Not found. The API endpoint doesn’t exist or resource doesn’ t exist", Unmarshaller: errors.NewResponseHttp404},
		"429": {Message: "Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold", Unmarshaller: errors.NewResponseHttp429},
	})
	req.Header("Content-Type", "application/json")
	if body != nil {
		req.Json(body)
	}

	var result models.AccountOauthInfo
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.AccountOauthInfo](decoder)
	return models.NewApiResponse(result, resp), err
}

// DeleteOrgOauthAppAuthorization takes context, orgId, appName, accountId as parameters and
// returns an *Response and
// an error if there was an issue with the request or response.
// Remove a linked account authorization for the specified OAuth application and account ID.
func (o *OrgsLinkedApplications) DeleteOrgOauthAppAuthorization(
	ctx context.Context,
	orgId uuid.UUID,
	appName models.OauthAppNameEnum,
	accountId string) (
	*http.Response,
	error) {
	req := o.prepareRequest(
		ctx,
		"DELETE",
		"/api/v1/orgs/%v/setting/%v/link_accounts/%v",
	)
	req.AppendTemplateParams(orgId, appName, accountId)
	req.Authenticate(
		NewOrAuth(
			NewAuth("apiToken"),
			NewAuth("csrfToken"),
			NewAuth("oauth2"),
		),
	)
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "Unsuccessful. For Infoblox, `detail` is `Account id is required to unlink the infoblox app` or `infoblox integration disabled`"},
		"401": {Message: "Unauthorized", Unmarshaller: errors.NewResponseHttp401},
		"403": {Message: "Permission Denied", Unmarshaller: errors.NewResponseHttp403},
		"404": {Message: "Not found. The API endpoint doesn’t exist or resource doesn’ t exist", Unmarshaller: errors.NewResponseHttp404},
		"429": {Message: "Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold", Unmarshaller: errors.NewResponseHttp429},
	})

	httpCtx, err := req.Call()
	if err != nil {
		return httpCtx.Response, err
	}
	return httpCtx.Response, err
}

// UpdateOrgOauthAppAccount takes context, orgId, appName, accountId, body as parameters and
// returns an models.ApiResponse with models.AccountInfobloxUpdateResponse data and
// an error if there was an issue with the request or response.
// Update app-specific settings for a linked OAuth application account, such as Zoom or Teams guest redaction settings, a Zoom daily API request quota, or the Infoblox API key and region. For Infoblox, the account is identified by the `account_id` path parameter, the response is the updated account only, and a `400` is returned with `detail` set to `Account id not found to update the app settings`, `No updatable fields provided`, `Invalid cloud_name`, `Invalid API Key` or `infoblox integration disabled`.
func (o *OrgsLinkedApplications) UpdateOrgOauthAppAccount(
	ctx context.Context,
	orgId uuid.UUID,
	appName models.OauthAppNameEnum,
	accountId string,
	body *models.AccountOauthUpdate) (
	models.ApiResponse[models.AccountInfobloxUpdateResponse],
	error) {
	req := o.prepareRequest(
		ctx,
		"PUT",
		"/api/v1/orgs/%v/setting/%v/link_accounts/%v",
	)
	req.AppendTemplateParams(orgId, appName, accountId)
	req.Authenticate(
		NewOrAuth(
			NewAuth("apiToken"),
			NewAuth("csrfToken"),
			NewAuth("oauth2"),
		),
	)
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "Bad Syntax", Unmarshaller: errors.NewResponseHttp400},
		"401": {Message: "Unauthorized", Unmarshaller: errors.NewResponseHttp401},
		"403": {Message: "Permission Denied", Unmarshaller: errors.NewResponseHttp403},
		"404": {Message: "Not found. The API endpoint doesn’t exist or resource doesn’ t exist", Unmarshaller: errors.NewResponseHttp404},
		"429": {Message: "Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold", Unmarshaller: errors.NewResponseHttp429},
	})
	req.Header("Content-Type", "application/json")
	if body != nil {
		req.Json(body)
	}

	var result models.AccountInfobloxUpdateResponse
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.AccountInfobloxUpdateResponse](decoder)
	return models.NewApiResponse(result, resp), err
}
