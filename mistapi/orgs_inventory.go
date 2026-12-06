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

// OrgsInventory represents a controller struct.
type OrgsInventory struct {
	baseController
}

// NewOrgsInventory creates a new instance of OrgsInventory.
// It takes a baseController as a parameter and returns a pointer to the OrgsInventory.
func NewOrgsInventory(baseController baseController) *OrgsInventory {
	orgsInventory := OrgsInventory{baseController: baseController}
	return &orgsInventory
}

// GetOrgInventory takes context, orgId, serial, model, mType, mac, siteId, vcMac, vc, unassigned, modifiedAfter, disconnectedBefore, limit, page as parameters and
// returns an models.ApiResponse with []models.Inventory data and
// an error if there was an issue with the request or response.
// Get Org Inventory
// ### VC (Virtual-Chassis) Management
// Starting with the April release, Virtual Chassis devices in Mist will now use
// a cloud-assigned virtual MAC address as the device ID, instead of the physical
// MAC address of the FPC0 member.
// **Retrieving the device ID or Site ID of a Virtual Chassis:**
// 1. Use this API call with the query parameters `vc=true` and `mac` set to the MAC address of the VC member.
// 2. In the response, check the `vc_mac` and `mac` fields:
// - If `vc_mac` is empty or not present, the device is not part of a Virtual Chassis.
// The `device_id` and `site_id` will be available in the device information.
// - If `vc_mac` differs from the `mac` field, the device is part of a Virtual Chassis
// but is not the device used to generate the Virtual Chassis ID. Use the `vc_mac` value with the [Get Org Inventory]($e/Orgs%20Inventory/getOrgInventory)
// API call to retrieve the `device_id` and `site_id`.
// - If `vc_mac` matches the `mac` field, the device is the device used to generate the Virtual Chassis ID and he `device_id` and `site_id` will be available
// in the device information.
// This is the case if the device is the Virtual Chassis "virtual device" (MAC starting with `020003`) or if the device is the Virtual Chassis FPC0 and the Virtual Chassis is still using the FPC0 MAC address to generate the device ID.
func (o *OrgsInventory) GetOrgInventory(
	ctx context.Context,
	orgId uuid.UUID,
	serial *string,
	model *string,
	mType *string,
	mac *string,
	siteId *uuid.UUID,
	vcMac *string,
	vc *bool,
	unassigned *bool,
	modifiedAfter *int,
	disconnectedBefore *int,
	limit *int,
	page *int) (
	models.ApiResponse[[]models.Inventory],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/%v/inventory")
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
	if serial != nil {
		req.QueryParam("serial", *serial)
	}
	if model != nil {
		req.QueryParam("model", *model)
	}
	if mType != nil {
		req.QueryParam("type", *mType)
	}
	if mac != nil {
		req.QueryParam("mac", *mac)
	}
	if siteId != nil {
		req.QueryParam("site_id", *siteId)
	}
	if vcMac != nil {
		req.QueryParam("vc_mac", *vcMac)
	}
	if vc != nil {
		req.QueryParam("vc", *vc)
	}
	if unassigned != nil {
		req.QueryParam("unassigned", *unassigned)
	}
	if modifiedAfter != nil {
		req.QueryParam("modified_after", *modifiedAfter)
	}
	if disconnectedBefore != nil {
		req.QueryParam("disconnected_before", *disconnectedBefore)
	}
	if limit != nil {
		req.QueryParam("limit", *limit)
	}
	if page != nil {
		req.QueryParam("page", *page)
	}

	var result []models.Inventory
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[[]models.Inventory](decoder)
	return models.NewApiResponse(result, resp), err
}

// AddOrgInventory takes context, orgId, body as parameters and
// returns an models.ApiResponse with models.ResponseInventory data and
// an error if there was an issue with the request or response.
// Claim devices into the organization inventory using order activation codes or device claim codes.
func (o *OrgsInventory) AddOrgInventory(
	ctx context.Context,
	orgId uuid.UUID,
	body []string) (
	models.ApiResponse[models.ResponseInventory],
	error) {
	req := o.prepareRequest(ctx, "POST", "/api/v1/orgs/%v/inventory")
	req.AppendTemplateParams(orgId)
	req.Authenticate(
		NewOrAuth(
			NewAuth("apiToken"),
			NewAuth("csrfToken"),
			NewAuth("oauth2"),
		),
	)
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "OK - if any of entries are valid or there’s no errors", Unmarshaller: errors.NewResponseInventoryError},
		"401": {Message: "Unauthorized", Unmarshaller: errors.NewResponseHttp401},
		"403": {Message: "Permission Denied", Unmarshaller: errors.NewResponseHttp403},
		"404": {Message: "Not found. The API endpoint doesn’t exist or resource doesn’ t exist", Unmarshaller: errors.NewResponseHttp404},
		"429": {Message: "Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold", Unmarshaller: errors.NewResponseHttp429},
	})
	req.Header("Content-Type", "application/json")
	if body != nil {
		req.Json(body)
	}

	var result models.ResponseInventory
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.ResponseInventory](decoder)
	return models.NewApiResponse(result, resp), err
}

// UpdateOrgInventoryAssignment takes context, orgId, body as parameters and
// returns an models.ApiResponse with models.ResponseOrgInventoryChange data and
// an error if there was an issue with the request or response.
// Update inventory assignment for one or more devices, such as assigning them to a site, unassigning them, or deleting inventory records by MAC address or serial number.
func (o *OrgsInventory) UpdateOrgInventoryAssignment(
	ctx context.Context,
	orgId uuid.UUID,
	body *models.InventoryUpdate) (
	models.ApiResponse[models.ResponseOrgInventoryChange],
	error) {
	req := o.prepareRequest(ctx, "PUT", "/api/v1/orgs/%v/inventory")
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

	var result models.ResponseOrgInventoryChange
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.ResponseOrgInventoryChange](decoder)
	return models.NewApiResponse(result, resp), err
}

// CountOrgInventory takes context, orgId, distinct, mType, siteId, model, version, status, limit as parameters and
// returns an models.ApiResponse with models.ResponseCount data and
// an error if there was an issue with the request or response.
// Count organization inventory records, optionally grouped by `distinct` and filtered by device type, site, model, version, and status.
func (o *OrgsInventory) CountOrgInventory(
	ctx context.Context,
	orgId uuid.UUID,
	distinct *models.InventoryCountDistinctEnum,
	mType *models.DeviceTypeDefaultApEnum,
	siteId *string,
	model *string,
	version *string,
	status *models.DeviceStatusFilterEnum,
	limit *int) (
	models.ApiResponse[models.ResponseCount],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/%v/inventory/count")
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
	if distinct != nil {
		req.QueryParam("distinct", *distinct)
	}
	if mType != nil {
		req.QueryParam("type", *mType)
	}
	if siteId != nil {
		req.QueryParam("site_id", *siteId)
	}
	if model != nil {
		req.QueryParam("model", *model)
	}
	if version != nil {
		req.QueryParam("version", *version)
	}
	if status != nil {
		req.QueryParam("status", *status)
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

// CreateOrgGatewayHaCluster takes context, orgId, body as parameters and
// returns an *Response and
// an error if there was an issue with the request or response.
// Create a gateway HA cluster from unassigned gateway inventory nodes and assign the cluster to the specified site.
func (o *OrgsInventory) CreateOrgGatewayHaCluster(
	ctx context.Context,
	orgId uuid.UUID,
	body *models.HaClusterConfig) (
	*http.Response,
	error) {
	req := o.prepareRequest(
		ctx,
		"POST",
		"/api/v1/orgs/%v/inventory/create_ha_cluster",
	)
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

	httpCtx, err := req.Call()
	if err != nil {
		return httpCtx.Response, err
	}
	return httpCtx.Response, err
}

// DeleteOrgGatewayHaCluster takes context, orgId, body as parameters and
// returns an *Response and
// an error if there was an issue with the request or response.
// Delete HA Cluster
// After HA cluster deleted, both of the nodes will be unassigned.
func (o *OrgsInventory) DeleteOrgGatewayHaCluster(
	ctx context.Context,
	orgId uuid.UUID,
	body *models.HaClusterDelete) (
	*http.Response,
	error) {
	req := o.prepareRequest(
		ctx,
		"POST",
		"/api/v1/orgs/%v/inventory/delete_ha_cluster",
	)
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

	httpCtx, err := req.Call()
	if err != nil {
		return httpCtx.Response, err
	}
	return httpCtx.Response, err
}

// ReevaluateOrgAutoAssignment takes context, orgId as parameters and
// returns an *Response and
// an error if there was an issue with the request or response.
// Re-run organization inventory auto-assignment rules against devices that are eligible for automatic site assignment.
func (o *OrgsInventory) ReevaluateOrgAutoAssignment(
	ctx context.Context,
	orgId uuid.UUID) (
	*http.Response,
	error) {
	req := o.prepareRequest(
		ctx,
		"POST",
		"/api/v1/orgs/%v/inventory/reevaluate_auto_assignment",
	)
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

	httpCtx, err := req.Call()
	if err != nil {
		return httpCtx.Response, err
	}
	return httpCtx.Response, err
}

// ReplaceOrgDevices takes context, orgId, body as parameters and
// returns an models.ApiResponse with models.ResponseOrgInventoryChange data and
// an error if there was an issue with the request or response.
// It’s a common request we get from the customers. When a AP HW has problem and need a replacement, they would want to copy the existing attributes (Device Config) of this old AP to the new one. It can be done by providing the MAC of a device that’s currently in the inventory but not assigned. The Device replaced will become unassigned.
// This API also supports replacement of Mist Edges. This API copies device agnostic attributes from old Mist edge to new one.
// Mist manufactured Mist Edges will be reset to factory settings but will still be in Inventory.Brownfield or VM’s will be
// deleted from Inventory
// **Note:** For Gateway devices only like-for-like replacements (can only replace a SRX320 with a SRX320 and not some other model) are allowed.
func (o *OrgsInventory) ReplaceOrgDevices(
	ctx context.Context,
	orgId uuid.UUID,
	body *models.ReplaceDevice) (
	models.ApiResponse[models.ResponseOrgInventoryChange],
	error) {
	req := o.prepareRequest(ctx, "POST", "/api/v1/orgs/%v/inventory/replace")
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

	var result models.ResponseOrgInventoryChange
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.ResponseOrgInventoryChange](decoder)
	return models.NewApiResponse(result, resp), err
}

// SearchOrgInventory takes context, orgId, mType, mac, vcMac, masterMac, model, name, siteId, serial, magic, master, sku, version, status, text, modifiedAfter, disconnectedBefore, limit, sort, searchAfter as parameters and
// returns an models.ApiResponse with models.InventorySearch data and
// an error if there was an issue with the request or response.
// Search organization inventory records with filters for type, MAC address, Virtual Chassis MAC address, Virtual Chassis master MAC address, model, name, site, serial number, Virtual Chassis master state, SKU, version, status, and text.
func (o *OrgsInventory) SearchOrgInventory(
	ctx context.Context,
	orgId uuid.UUID,
	mType *models.DeviceTypeDefaultApEnum,
	mac *string,
	vcMac *string,
	masterMac *string,
	model *string,
	name *string,
	siteId *uuid.UUID,
	serial *string,
	magic *string,
	master *string,
	sku *string,
	version *string,
	status *string,
	text *string,
	modifiedAfter *int,
	disconnectedBefore *int,
	limit *int,
	sort *string,
	searchAfter *string) (
	models.ApiResponse[models.InventorySearch],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/%v/inventory/search")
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
	if mType != nil {
		req.QueryParam("type", *mType)
	}
	if mac != nil {
		req.QueryParam("mac", *mac)
	}
	if vcMac != nil {
		req.QueryParam("vc_mac", *vcMac)
	}
	if masterMac != nil {
		req.QueryParam("master_mac", *masterMac)
	}
	if model != nil {
		req.QueryParam("model", *model)
	}
	if name != nil {
		req.QueryParam("name", *name)
	}
	if siteId != nil {
		req.QueryParam("site_id", *siteId)
	}
	if serial != nil {
		req.QueryParam("serial", *serial)
	}
	if magic != nil {
		req.QueryParam("magic", *magic)
	}
	if master != nil {
		req.QueryParam("master", *master)
	}
	if sku != nil {
		req.QueryParam("sku", *sku)
	}
	if version != nil {
		req.QueryParam("version", *version)
	}
	if status != nil {
		req.QueryParam("status", *status)
	}
	if text != nil {
		req.QueryParam("text", *text)
	}
	if modifiedAfter != nil {
		req.QueryParam("modified_after", *modifiedAfter)
	}
	if disconnectedBefore != nil {
		req.QueryParam("disconnected_before", *disconnectedBefore)
	}
	if limit != nil {
		req.QueryParam("limit", *limit)
	}
	if sort != nil {
		req.QueryParam("sort", *sort)
	}
	if searchAfter != nil {
		req.QueryParam("search_after", *searchAfter)
	}

	var result models.InventorySearch
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.InventorySearch](decoder)
	return models.NewApiResponse(result, resp), err
}

// UpdateOrgInventoryModel takes context, orgId, body as parameters and
// returns an models.ApiResponse with models.ResponseInventoryUpdateModel data and
// an error if there was an issue with the request or response.
// Update Inventory Model Set the intended model (and resulting device type) of common hardware **before** the device onboards. This ensures that the device is displayed under the correct device type category in the UI. Once the device onboards, its reported model is authoritative and can no longer be changed with this API.
// Only devices whose current model is a common-hardware chassis can be updated, and only to a model supported by the chassis. Use [Get Org Inventory]($e/Orgs%20Inventory/getOrgInventory) with the `model=mutable` query parameter to list eligible devices.
// The response is a per-MAC result: `reason` is parallel to `error` and gives the failure reason for each failed MAC address.
func (o *OrgsInventory) UpdateOrgInventoryModel(
	ctx context.Context,
	orgId uuid.UUID,
	body []models.InventoryUpdateModel) (
	models.ApiResponse[models.ResponseInventoryUpdateModel],
	error) {
	req := o.prepareRequest(ctx, "POST", "/api/v1/orgs/%v/inventory/update_model")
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

	var result models.ResponseInventoryUpdateModel
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.ResponseInventoryUpdateModel](decoder)
	return models.NewApiResponse(result, resp), err
}
