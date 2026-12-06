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

// OrgsStats represents a controller struct.
type OrgsStats struct {
	baseController
}

// NewOrgsStats creates a new instance of OrgsStats.
// It takes a baseController as a parameter and returns a pointer to the OrgsStats.
func NewOrgsStats(baseController baseController) *OrgsStats {
	orgsStats := OrgsStats{baseController: baseController}
	return &orgsStats
}

// GetOrgStats takes context, orgId as parameters and
// returns an models.ApiResponse with models.StatsOrg data and
// an error if there was an issue with the request or response.
// Return an organization statistics summary, including device, inventory, and site counts, connected and disconnected device counts, organization group membership, and SLE summaries.
func (o *OrgsStats) GetOrgStats(
	ctx context.Context,
	orgId uuid.UUID) (
	models.ApiResponse[models.StatsOrg],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/%v/stats")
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

	var result models.StatsOrg
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.StatsOrg](decoder)
	return models.NewApiResponse(result, resp), err
}
