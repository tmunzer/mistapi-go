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

// SitesStatsAssets represents a controller struct.
type SitesStatsAssets struct {
	baseController
}

// NewSitesStatsAssets creates a new instance of SitesStatsAssets.
// It takes a baseController as a parameter and returns a pointer to the SitesStatsAssets.
func NewSitesStatsAssets(baseController baseController) *SitesStatsAssets {
	sitesStatsAssets := SitesStatsAssets{baseController: baseController}
	return &sitesStatsAssets
}

// ListSiteAssetsStats takes context, siteId, mapId, start, end, duration, limit, page as parameters and
// returns an models.ApiResponse with []models.StatsAsset data and
// an error if there was an issue with the request or response.
// List asset statistics for a site over the requested time range. Use [List Org Asset Stats]($e/Orgs%20Stats%20-%20Assets/listOrgAssetsStats) to retrieve asset statistics across the organization.
func (s *SitesStatsAssets) ListSiteAssetsStats(
	ctx context.Context,
	siteId uuid.UUID,
	mapId *uuid.UUID,
	start *string,
	end *string,
	duration *string,
	limit *int,
	page *int) (
	models.ApiResponse[[]models.StatsAsset],
	error) {
	req := s.prepareRequest(ctx, "GET", "/api/v1/sites/%v/stats/assets")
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
	if mapId != nil {
		req.QueryParam("map_id", *mapId)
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
	if page != nil {
		req.QueryParam("page", *page)
	}

	var result []models.StatsAsset
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[[]models.StatsAsset](decoder)
	return models.NewApiResponse(result, resp), err
}

// CountSiteAssets takes context, siteId, distinct, limit as parameters and
// returns an models.ApiResponse with models.ResponseCount data and
// an error if there was an issue with the request or response.
// Count by Distinct Attributes of Site Asset
func (s *SitesStatsAssets) CountSiteAssets(
	ctx context.Context,
	siteId uuid.UUID,
	distinct *models.SiteAssetsCountDistinctEnum,
	limit *int) (
	models.ApiResponse[models.ResponseCount],
	error) {
	req := s.prepareRequest(ctx, "GET", "/api/v1/sites/%v/stats/assets/count")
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

// SearchSiteAssets takes context, siteId, mac, mapId, ibeaconUuid, ibeaconMajor, ibeaconMinor, altbeaconUuid, altbeaconMajor, altbeaconMinor, eddystoneUidNamespace, eddystoneUidInstance, eddystoneUrl, deviceName, by, name, apMac, beam, rssi, limit, start, end, duration, sort, searchAfter as parameters and
// returns an models.ApiResponse with models.ResponseStatsAssets data and
// an error if there was an issue with the request or response.
// Search asset statistics for a site with filters for asset identifiers, device, map, beacon, AP, RSSI, and time range. Use [Search Org Assets]($e/Orgs%20Stats%20-%20Assets/searchOrgAssets) to search asset statistics across the organization.
func (s *SitesStatsAssets) SearchSiteAssets(
	ctx context.Context,
	siteId uuid.UUID,
	mac *string,
	mapId *string,
	ibeaconUuid *string,
	ibeaconMajor *int,
	ibeaconMinor *int,
	altbeaconUuid *string,
	altbeaconMajor *int,
	altbeaconMinor *int,
	eddystoneUidNamespace *string,
	eddystoneUidInstance *string,
	eddystoneUrl *string,
	deviceName *string,
	by *string,
	name *string,
	apMac *string,
	beam *string,
	rssi *string,
	limit *int,
	start *string,
	end *string,
	duration *string,
	sort *string,
	searchAfter *string) (
	models.ApiResponse[models.ResponseStatsAssets],
	error) {
	req := s.prepareRequest(ctx, "GET", "/api/v1/sites/%v/stats/assets/search")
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
	if mapId != nil {
		req.QueryParam("map_id", *mapId)
	}
	if ibeaconUuid != nil {
		req.QueryParam("ibeacon_uuid", *ibeaconUuid)
	}
	if ibeaconMajor != nil {
		req.QueryParam("ibeacon_major", *ibeaconMajor)
	}
	if ibeaconMinor != nil {
		req.QueryParam("ibeacon_minor", *ibeaconMinor)
	}
	if altbeaconUuid != nil {
		req.QueryParam("altbeacon_uuid", *altbeaconUuid)
	}
	if altbeaconMajor != nil {
		req.QueryParam("altbeacon_major", *altbeaconMajor)
	}
	if altbeaconMinor != nil {
		req.QueryParam("altbeacon_minor", *altbeaconMinor)
	}
	if eddystoneUidNamespace != nil {
		req.QueryParam("eddystone_uid_namespace", *eddystoneUidNamespace)
	}
	if eddystoneUidInstance != nil {
		req.QueryParam("eddystone_uid_instance", *eddystoneUidInstance)
	}
	if eddystoneUrl != nil {
		req.QueryParam("eddystone_url", *eddystoneUrl)
	}
	if deviceName != nil {
		req.QueryParam("device_name", *deviceName)
	}
	if by != nil {
		req.QueryParam("by", *by)
	}
	if name != nil {
		req.QueryParam("name", *name)
	}
	if apMac != nil {
		req.QueryParam("ap_mac", *apMac)
	}
	if beam != nil {
		req.QueryParam("beam", *beam)
	}
	if rssi != nil {
		req.QueryParam("rssi", *rssi)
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

	var result models.ResponseStatsAssets
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.ResponseStatsAssets](decoder)
	return models.NewApiResponse(result, resp), err
}

// GetSiteAssetStats takes context, siteId, assetId, start, end, duration as parameters and
// returns an models.ApiResponse with models.StatsAsset data and
// an error if there was an issue with the request or response.
// Get Site Asset Details
func (s *SitesStatsAssets) GetSiteAssetStats(
	ctx context.Context,
	siteId uuid.UUID,
	assetId uuid.UUID,
	start *string,
	end *string,
	duration *string) (
	models.ApiResponse[models.StatsAsset],
	error) {
	req := s.prepareRequest(ctx, "GET", "/api/v1/sites/%v/stats/assets/%v")
	req.AppendTemplateParams(siteId, assetId)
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
	if start != nil {
		req.QueryParam("start", *start)
	}
	if end != nil {
		req.QueryParam("end", *end)
	}
	if duration != nil {
		req.QueryParam("duration", *duration)
	}

	var result models.StatsAsset
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.StatsAsset](decoder)
	return models.NewApiResponse(result, resp), err
}

// ListSiteDiscoveredAssets takes context, siteId, start, end, duration, limit, page as parameters and
// returns an models.ApiResponse with []models.Asset data and
// an error if there was an issue with the request or response.
// Get List of Site Discovered BLE Assets that doesn’t match any of the Asset / Assetfilters
func (s *SitesStatsAssets) ListSiteDiscoveredAssets(
	ctx context.Context,
	siteId uuid.UUID,
	start *string,
	end *string,
	duration *string,
	limit *int,
	page *int) (
	models.ApiResponse[[]models.Asset],
	error) {
	req := s.prepareRequest(ctx, "GET", "/api/v1/sites/%v/stats/discovered_assets")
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
	if page != nil {
		req.QueryParam("page", *page)
	}

	var result []models.Asset
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[[]models.Asset](decoder)
	return models.NewApiResponse(result, resp), err
}

// GetSiteAssetsOfInterest takes context, siteId, duration, start, end, limit, page as parameters and
// returns an models.ApiResponse with []models.AssetOfInterest data and
// an error if there was an issue with the request or response.
// Get a list of BLE beacons that matches Asset or AssetFilter
func (s *SitesStatsAssets) GetSiteAssetsOfInterest(
	ctx context.Context,
	siteId uuid.UUID,
	duration *string,
	start *string,
	end *string,
	limit *int,
	page *int) (
	models.ApiResponse[[]models.AssetOfInterest],
	error) {
	req := s.prepareRequest(ctx, "GET", "/api/v1/sites/%v/stats/filtered_assets")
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
	if duration != nil {
		req.QueryParam("duration", *duration)
	}
	if start != nil {
		req.QueryParam("start", *start)
	}
	if end != nil {
		req.QueryParam("end", *end)
	}
	if limit != nil {
		req.QueryParam("limit", *limit)
	}
	if page != nil {
		req.QueryParam("page", *page)
	}

	var result []models.AssetOfInterest
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[[]models.AssetOfInterest](decoder)
	return models.NewApiResponse(result, resp), err
}

// GetSiteDiscoveredAssetByMap takes context, siteId, mapId, duration as parameters and
// returns an models.ApiResponse with []models.StatsAsset data and
// an error if there was an issue with the request or response.
// Get a list of BLE beacons that we discovered (whether they’ re defined as assets or not)
func (s *SitesStatsAssets) GetSiteDiscoveredAssetByMap(
	ctx context.Context,
	siteId uuid.UUID,
	mapId uuid.UUID,
	duration *int) (
	models.ApiResponse[[]models.StatsAsset],
	error) {
	req := s.prepareRequest(
		ctx,
		"GET",
		"/api/v1/sites/%v/stats/maps/%v/discovered_assets",
	)
	req.AppendTemplateParams(siteId, mapId)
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
	if duration != nil {
		req.QueryParam("duration", *duration)
	}

	var result []models.StatsAsset
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[[]models.StatsAsset](decoder)
	return models.NewApiResponse(result, resp), err
}
