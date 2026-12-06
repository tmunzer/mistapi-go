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

// SitesStatsVTEPPeers represents a controller struct.
type SitesStatsVTEPPeers struct {
	baseController
}

// NewSitesStatsVTEPPeers creates a new instance of SitesStatsVTEPPeers.
// It takes a baseController as a parameter and returns a pointer to the SitesStatsVTEPPeers.
func NewSitesStatsVTEPPeers(baseController baseController) *SitesStatsVTEPPeers {
	sitesStatsVTEPPeers := SitesStatsVTEPPeers{baseController: baseController}
	return &sitesStatsVTEPPeers
}

// CountSiteVtepStats takes context, siteId, distinct, start, end, duration, limit as parameters and
// returns an models.ApiResponse with models.ResponseCount data and
// an error if there was an issue with the request or response.
// Count VTEP peer stats by distinct attribute name
func (s *SitesStatsVTEPPeers) CountSiteVtepStats(
	ctx context.Context,
	siteId uuid.UUID,
	distinct *models.VtepPeerStatsCountDistinctEnum,
	start *string,
	end *string,
	duration *string,
	limit *int) (
	models.ApiResponse[models.ResponseCount],
	error) {
	req := s.prepareRequest(ctx, "GET", "/api/v1/sites/%v/stats/vtep_peers/count")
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
	if distinct != nil {
		req.QueryParam("distinct", *distinct)
	}
	if start != nil {
		req.QueryParam("start", *start)
	}
	if end != nil {
		req.QueryParam("end", *end)
	}
	if duration != nil {
		req.QueryParam("duration", *duration)
	}
	if limit != nil {
		req.QueryParam("limit", *limit)
	}

	var result models.ResponseCount
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.ResponseCount](decoder)
	return models.NewApiResponse(result, resp), err
}

// SearchSiteVtepStats takes context, siteId, mac, ip, peerIp, peerMac, limit, start, end, duration, sort, searchAfter as parameters and
// returns an models.ApiResponse with models.VtepPeerStatsSearchResult data and
// an error if there was an issue with the request or response.
// Search VTEP peer stats. Results are sorted by time in descending order
func (s *SitesStatsVTEPPeers) SearchSiteVtepStats(
	ctx context.Context,
	siteId uuid.UUID,
	mac *string,
	ip *string,
	peerIp *string,
	peerMac *string,
	limit *int,
	start *string,
	end *string,
	duration *string,
	sort *string,
	searchAfter *string) (
	models.ApiResponse[models.VtepPeerStatsSearchResult],
	error) {
	req := s.prepareRequest(ctx, "GET", "/api/v1/sites/%v/stats/vtep_peers/search")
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
	if mac != nil {
		req.QueryParam("mac", *mac)
	}
	if ip != nil {
		req.QueryParam("ip", *ip)
	}
	if peerIp != nil {
		req.QueryParam("peer_ip", *peerIp)
	}
	if peerMac != nil {
		req.QueryParam("peer_mac", *peerMac)
	}
	if limit != nil {
		req.QueryParam("limit", *limit)
	}
	if start != nil {
		req.QueryParam("start", *start)
	}
	if end != nil {
		req.QueryParam("end", *end)
	}
	if duration != nil {
		req.QueryParam("duration", *duration)
	}
	if sort != nil {
		req.QueryParam("sort", *sort)
	}
	if searchAfter != nil {
		req.QueryParam("search_after", *searchAfter)
	}

	var result models.VtepPeerStatsSearchResult
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.VtepPeerStatsSearchResult](decoder)
	return models.NewApiResponse(result, resp), err
}
