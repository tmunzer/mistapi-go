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

// OrgsZonePolicies represents a controller struct.
type OrgsZonePolicies struct {
	baseController
}

// NewOrgsZonePolicies creates a new instance of OrgsZonePolicies.
// It takes a baseController as a parameter and returns a pointer to the OrgsZonePolicies.
func NewOrgsZonePolicies(baseController baseController) *OrgsZonePolicies {
	orgsZonePolicies := OrgsZonePolicies{baseController: baseController}
	return &orgsZonePolicies
}

// ListOrgZonePolicies takes context, orgId, limit, page as parameters and
// returns an models.ApiResponse with []models.Zonepolicy data and
// an error if there was an issue with the request or response.
// List organization-level zone policies. Zone policies allow or deny traffic from source zones to destination zones for tenants and services.
func (o *OrgsZonePolicies) ListOrgZonePolicies(
	ctx context.Context,
	orgId uuid.UUID,
	limit *int,
	page *int) (
	models.ApiResponse[[]models.Zonepolicy],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/%v/zonepolicies")
	req.AppendTemplateParams(orgId)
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
	if limit != nil {
		req.QueryParam("limit", *limit)
	}
	if page != nil {
		req.QueryParam("page", *page)
	}

	var result []models.Zonepolicy
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[[]models.Zonepolicy](decoder)
	return models.NewApiResponse(result, resp), err
}

// CreateOrgZonePolicy takes context, orgId, body as parameters and
// returns an models.ApiResponse with models.Zonepolicy data and
// an error if there was an issue with the request or response.
// Create an organization-level zone policy that allows or denies traffic from source zones to destination zones for the given tenants and services. Omit `tenants` to match any source address.
func (o *OrgsZonePolicies) CreateOrgZonePolicy(
	ctx context.Context,
	orgId uuid.UUID,
	body *models.Zonepolicy) (
	models.ApiResponse[models.Zonepolicy],
	error) {
	req := o.prepareRequest(ctx, "POST", "/api/v1/orgs/%v/zonepolicies")
	req.AppendTemplateParams(orgId)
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

	var result models.Zonepolicy
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.Zonepolicy](decoder)
	return models.NewApiResponse(result, resp), err
}

// DeleteOrgZonePolicy takes context, orgId, zonepolicyId as parameters and
// returns an *Response and
// an error if there was an issue with the request or response.
// Delete an organization zone policy by ID.
func (o *OrgsZonePolicies) DeleteOrgZonePolicy(
	ctx context.Context,
	orgId uuid.UUID,
	zonepolicyId uuid.UUID) (
	*http.Response,
	error) {
	req := o.prepareRequest(ctx, "DELETE", "/api/v1/orgs/%v/zonepolicies/%v")
	req.AppendTemplateParams(orgId, zonepolicyId)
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

	httpCtx, err := req.Call()
	if err != nil {
		return httpCtx.Response, err
	}
	return httpCtx.Response, err
}

// GetOrgZonePolicy takes context, orgId, zonepolicyId as parameters and
// returns an models.ApiResponse with models.Zonepolicy data and
// an error if there was an issue with the request or response.
// Retrieve details for a specific organization zone policy.
func (o *OrgsZonePolicies) GetOrgZonePolicy(
	ctx context.Context,
	orgId uuid.UUID,
	zonepolicyId uuid.UUID) (
	models.ApiResponse[models.Zonepolicy],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/%v/zonepolicies/%v")
	req.AppendTemplateParams(orgId, zonepolicyId)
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

	var result models.Zonepolicy
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.Zonepolicy](decoder)
	return models.NewApiResponse(result, resp), err
}

// UpdateOrgZonePolicy takes context, orgId, zonepolicyId, body as parameters and
// returns an models.ApiResponse with models.Zonepolicy data and
// an error if there was an issue with the request or response.
// Update an organization zone policy.
func (o *OrgsZonePolicies) UpdateOrgZonePolicy(
	ctx context.Context,
	orgId uuid.UUID,
	zonepolicyId uuid.UUID,
	body *models.Zonepolicy) (
	models.ApiResponse[models.Zonepolicy],
	error) {
	req := o.prepareRequest(ctx, "PUT", "/api/v1/orgs/%v/zonepolicies/%v")
	req.AppendTemplateParams(orgId, zonepolicyId)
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

	var result models.Zonepolicy
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.Zonepolicy](decoder)
	return models.NewApiResponse(result, resp), err
}
