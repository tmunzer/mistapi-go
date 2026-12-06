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
)

// SitesSecurityZones represents a controller struct.
type SitesSecurityZones struct {
	baseController
}

// NewSitesSecurityZones creates a new instance of SitesSecurityZones.
// It takes a baseController as a parameter and returns a pointer to the SitesSecurityZones.
func NewSitesSecurityZones(baseController baseController) *SitesSecurityZones {
	sitesSecurityZones := SitesSecurityZones{baseController: baseController}
	return &sitesSecurityZones
}

// ListSiteSecurityZonesDerived takes context, siteId, resolve as parameters and
// returns an models.ApiResponse with []models.Securityzone data and
// an error if there was an issue with the request or response.
// Get the list of derived Security Zones for a Site
func (s *SitesSecurityZones) ListSiteSecurityZonesDerived(
	ctx context.Context,
	siteId uuid.UUID,
	resolve *bool) (
	models.ApiResponse[[]models.Securityzone],
	error) {
	req := s.prepareRequest(ctx, "GET", "/api/v1/sites/%v/securityzones/derived")
	req.AppendTemplateParams(siteId)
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
	if resolve != nil {
		req.QueryParam("resolve", *resolve)
	}

	var result []models.Securityzone
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[[]models.Securityzone](decoder)
	return models.NewApiResponse(result, resp), err
}
