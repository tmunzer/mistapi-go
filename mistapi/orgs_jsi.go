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

// OrgsJSI represents a controller struct.
type OrgsJSI struct {
	baseController
}

// NewOrgsJSI creates a new instance of OrgsJSI.
// It takes a baseController as a parameter and returns a pointer to the OrgsJSI.
func NewOrgsJSI(baseController baseController) *OrgsJSI {
	orgsJSI := OrgsJSI{baseController: baseController}
	return &orgsJSI
}

// ListOrgJsiDevices takes context, orgId, limit, page, model, serial, mac as parameters and
// returns an models.ApiResponse with []models.JseDevice data and
// an error if there was an issue with the request or response.
// List organization devices connected to Juniper Support Insights (JSI), optionally filtered by model, serial number, or MAC address.
func (o *OrgsJSI) ListOrgJsiDevices(
	ctx context.Context,
	orgId uuid.UUID,
	limit *int,
	page *int,
	model *string,
	serial *string,
	mac *string) (
	models.ApiResponse[[]models.JseDevice],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/%v/jsi/devices")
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
	if model != nil {
		req.QueryParam("model", *model)
	}
	if serial != nil {
		req.QueryParam("serial", *serial)
	}
	if mac != nil {
		req.QueryParam("mac", *mac)
	}

	var result []models.JseDevice
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[[]models.JseDevice](decoder)
	return models.NewApiResponse(result, resp), err
}

// AdoptOrgJsiDevice takes context, orgId as parameters and
// returns an models.ApiResponse with models.ResponseDeviceConfigCmd data and
// an error if there was an issue with the request or response.
// Return the outbound SSH registration command used to onboard Junos devices to Juniper Support Insights (JSI).
func (o *OrgsJSI) AdoptOrgJsiDevice(
	ctx context.Context,
	orgId uuid.UUID) (
	models.ApiResponse[models.ResponseDeviceConfigCmd],
	error) {
	req := o.prepareRequest(
		ctx,
		"GET",
		"/api/v1/orgs/%v/jsi/devices/outbound_ssh_cmd",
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

	var result models.ResponseDeviceConfigCmd
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.ResponseDeviceConfigCmd](decoder)
	return models.NewApiResponse(result, resp), err
}

// CreateOrgJsiDeviceShellSession takes context, orgId, deviceMac as parameters and
// returns an models.ApiResponse with models.WebsocketSessionWithUrl data and
// an error if there was an issue with the request or response.
// Create a WebSocket-backed shell session for a JSI-connected device identified by MAC address.
func (o *OrgsJSI) CreateOrgJsiDeviceShellSession(
	ctx context.Context,
	orgId uuid.UUID,
	deviceMac string) (
	models.ApiResponse[models.WebsocketSessionWithUrl],
	error) {
	req := o.prepareRequest(ctx, "POST", "/api/v1/orgs/%v/jsi/devices/%v/shell")
	req.AppendTemplateParams(orgId, deviceMac)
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

	var result models.WebsocketSessionWithUrl
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.WebsocketSessionWithUrl](decoder)
	return models.NewApiResponse(result, resp), err
}

// ListOrgJsiPastPurchases takes context, orgId, limit, page, model, serial as parameters and
// returns an models.ApiResponse with []models.JsInventoryItem data and
// an error if there was an issue with the request or response.
// This gets all devices purchased from the accounts associated with the Org
// * Fetch Install base devices for all linked accounts and associated account of the linked accounts.
// * The primary and the associated account ids will be queries from SFDC by passing the linked account
// * Returns only the device centric details of the Install base device. No customer specific information will be returned.
func (o *OrgsJSI) ListOrgJsiPastPurchases(
	ctx context.Context,
	orgId uuid.UUID,
	limit *int,
	page *int,
	model *string,
	serial *string) (
	models.ApiResponse[[]models.JsInventoryItem],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/%v/jsi/inventory")
	req.AppendTemplateParams(orgId)
	req.Authenticate(
		NewOrAuth(
			NewAuth("apiToken"),
			NewAuth("csrfToken"),
			NewAuth("oauth2"),
		),
	)
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "Bad Request - no Juniper Account Linked", Unmarshaller: errors.NewResponseDetailString},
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
	if model != nil {
		req.QueryParam("model", *model)
	}
	if serial != nil {
		req.QueryParam("serial", *serial)
	}

	var result []models.JsInventoryItem
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[[]models.JsInventoryItem](decoder)
	return models.NewApiResponse(result, resp), err
}

// CountOrgJsiAssetsAndContracts takes context, orgId, distinct, limit as parameters and
// returns an models.ApiResponse with models.ResponseCount data and
// an error if there was an issue with the request or response.
// Count devices purchased from the accounts associated with the Org
func (o *OrgsJSI) CountOrgJsiAssetsAndContracts(
	ctx context.Context,
	orgId uuid.UUID,
	distinct *models.JsiInventoryCountDistinctEnum,
	limit *int) (
	models.ApiResponse[models.ResponseCount],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/%v/jsi/inventory/count")
	req.AppendTemplateParams(orgId)
	req.Authenticate(
		NewOrAuth(
			NewAuth("apiToken"),
			NewAuth("csrfToken"),
			NewAuth("oauth2"),
		),
	)
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "Bad Request - no Juniper Account Linked", Unmarshaller: errors.NewResponseDetailString},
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

// SearchOrgJsiAssetsAndContracts takes context, orgId, claimed, model, serial, sku, status, warrantyType, endOfSaleAfter, endOfSaleBefore, eosAfter, eosBefore, versionEosAfter, versionEosBefore, contractEndBefore, contractEndAfter, contractType, contractSku, endOfServiceTime, supportContractStatus, hasSupport, sirtId, pbnId, text, limit, sort, searchAfter as parameters and
// returns an models.ApiResponse with models.JsInventorySearch data and
// an error if there was an issue with the request or response.
// This gets all devices purchased from the accounts associated with the Org
// * Fetch Install base devices for all linked accounts and associated account of the linked accounts.
// * The primary and the associated account ids will be queries from SFDC by passing the linked account
// * Returns only the device centric details of the Install base device. No customer specific information will be returned.
func (o *OrgsJSI) SearchOrgJsiAssetsAndContracts(
	ctx context.Context,
	orgId uuid.UUID,
	claimed *bool,
	model *string,
	serial *string,
	sku *string,
	status *models.DeviceStatusEnum,
	warrantyType *string,
	endOfSaleAfter *string,
	endOfSaleBefore *string,
	eosAfter *string,
	eosBefore *string,
	versionEosAfter *string,
	versionEosBefore *string,
	contractEndBefore *string,
	contractEndAfter *string,
	contractType *string,
	contractSku *string,
	endOfServiceTime *string,
	supportContractStatus *models.SupportContractStatusEnum,
	hasSupport *bool,
	sirtId *string,
	pbnId *string,
	text *string,
	limit *int,
	sort *string,
	searchAfter *string) (
	models.ApiResponse[models.JsInventorySearch],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/%v/jsi/inventory/search")
	req.AppendTemplateParams(orgId)
	req.Authenticate(
		NewOrAuth(
			NewAuth("apiToken"),
			NewAuth("csrfToken"),
			NewAuth("oauth2"),
		),
	)
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "Bad Request - no Juniper Account Linked", Unmarshaller: errors.NewResponseDetailString},
		"401": {Message: "Unauthorized", Unmarshaller: errors.NewResponseHttp401},
		"403": {Message: "Permission Denied", Unmarshaller: errors.NewResponseHttp403},
		"404": {Message: "Not found. The API endpoint doesn’t exist or resource doesn’ t exist", Unmarshaller: errors.NewResponseHttp404},
		"429": {Message: "Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold", Unmarshaller: errors.NewResponseHttp429},
	})
	if claimed != nil {
		req.QueryParam("claimed", *claimed)
	}
	if model != nil {
		req.QueryParam("model", *model)
	}
	if serial != nil {
		req.QueryParam("serial", *serial)
	}
	if sku != nil {
		req.QueryParam("sku", *sku)
	}
	if status != nil {
		req.QueryParam("status", *status)
	}
	if warrantyType != nil {
		req.QueryParam("warranty_type", *warrantyType)
	}
	if endOfSaleAfter != nil {
		req.QueryParam("end_of_sale_after", *endOfSaleAfter)
	}
	if endOfSaleBefore != nil {
		req.QueryParam("end_of_sale_before", *endOfSaleBefore)
	}
	if eosAfter != nil {
		req.QueryParam("eos_after", *eosAfter)
	}
	if eosBefore != nil {
		req.QueryParam("eos_before", *eosBefore)
	}
	if versionEosAfter != nil {
		req.QueryParam("version_eos_after", *versionEosAfter)
	}
	if versionEosBefore != nil {
		req.QueryParam("version_eos_before", *versionEosBefore)
	}
	if contractEndBefore != nil {
		req.QueryParam("contract_end_before", *contractEndBefore)
	}
	if contractEndAfter != nil {
		req.QueryParam("contract_end_after", *contractEndAfter)
	}
	if contractType != nil {
		req.QueryParam("contract_type", *contractType)
	}
	if contractSku != nil {
		req.QueryParam("contract_sku", *contractSku)
	}
	if endOfServiceTime != nil {
		req.QueryParam("end_of_service_time", *endOfServiceTime)
	}
	if supportContractStatus != nil {
		req.QueryParam("support_contract_status", *supportContractStatus)
	}
	if hasSupport != nil {
		req.QueryParam("has_support", *hasSupport)
	}
	if sirtId != nil {
		req.QueryParam("sirt_id", *sirtId)
	}
	if pbnId != nil {
		req.QueryParam("pbn_id", *pbnId)
	}
	if text != nil {
		req.QueryParam("text", *text)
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

	var result models.JsInventorySearch
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.JsInventorySearch](decoder)
	return models.NewApiResponse(result, resp), err
}

// CountOrgJsiPbn takes context, orgId, distinct, limit, start, end as parameters and
// returns an models.ApiResponse with models.ResponseCount data and
// an error if there was an issue with the request or response.
// Get count of PBN advisories grouped by specified field
func (o *OrgsJSI) CountOrgJsiPbn(
	ctx context.Context,
	orgId uuid.UUID,
	distinct models.CountPbnDistinctEnum,
	limit *int,
	start *string,
	end *string) (
	models.ApiResponse[models.ResponseCount],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/%v/jsi/pbn/count")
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
	req.QueryParam("distinct", distinct)
	if limit != nil {
		req.QueryParam("limit", *limit)
	}
	if start != nil {
		req.QueryParam("start", *start)
	}
	if end != nil {
		req.QueryParam("end", *end)
	}

	var result models.ResponseCount
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.ResponseCount](decoder)
	return models.NewApiResponse(result, resp), err
}

// SearchOrgJsiPbn takes context, orgId, versions, mModels, customerRisk, id, bugType, text, limit, page, sort, searchAfter, start, end as parameters and
// returns an models.ApiResponse with models.JsiPbnSearch data and
// an error if there was an issue with the request or response.
// Text search for PBN (Problem Bug Notification) advisories. Search can be done on versions, models, customer_risk, id, and bug_type fields.
func (o *OrgsJSI) SearchOrgJsiPbn(
	ctx context.Context,
	orgId uuid.UUID,
	versions *string,
	mModels *string,
	customerRisk *string,
	id *string,
	bugType *models.JsiPbnBugTypeEnum,
	text *string,
	limit *int,
	page *int,
	sort *string,
	searchAfter *string,
	start *string,
	end *string) (
	models.ApiResponse[models.JsiPbnSearch],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/%v/jsi/pbn/search")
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
	if versions != nil {
		req.QueryParam("versions", *versions)
	}
	if mModels != nil {
		req.QueryParam("models", *mModels)
	}
	if customerRisk != nil {
		req.QueryParam("customer_risk", *customerRisk)
	}
	if id != nil {
		req.QueryParam("id", *id)
	}
	if bugType != nil {
		req.QueryParam("bug_type", *bugType)
	}
	if text != nil {
		req.QueryParam("text", *text)
	}
	if limit != nil {
		req.QueryParam("limit", *limit)
	}
	if page != nil {
		req.QueryParam("page", *page)
	}
	if sort != nil {
		req.QueryParam("sort", *sort)
	}
	if searchAfter != nil {
		req.QueryParam("search_after", *searchAfter)
	}
	if start != nil {
		req.QueryParam("start", *start)
	}
	if end != nil {
		req.QueryParam("end", *end)
	}

	var result models.JsiPbnSearch
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.JsiPbnSearch](decoder)
	return models.NewApiResponse(result, resp), err
}

// CountOrgJsiSirt takes context, orgId, distinct, limit, start, end as parameters and
// returns an models.ApiResponse with models.ResponseCount data and
// an error if there was an issue with the request or response.
// Get count of SIRT advisories grouped by specified field
func (o *OrgsJSI) CountOrgJsiSirt(
	ctx context.Context,
	orgId uuid.UUID,
	distinct models.CountSirtDistinctEnum,
	limit *int,
	start *string,
	end *string) (
	models.ApiResponse[models.ResponseCount],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/%v/jsi/sirt/count")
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
	req.QueryParam("distinct", distinct)
	if limit != nil {
		req.QueryParam("limit", *limit)
	}
	if start != nil {
		req.QueryParam("start", *start)
	}
	if end != nil {
		req.QueryParam("end", *end)
	}

	var result models.ResponseCount
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.ResponseCount](decoder)
	return models.NewApiResponse(result, resp), err
}

// SearchOrgJsiSirt takes context, orgId, severity, id, updatedAfter, updatedBefore, publishedAfter, publishedBefore, mModels, versions, text, limit, page, sort, searchAfter, start, end as parameters and
// returns an models.ApiResponse with models.JsiSirtSearch data and
// an error if there was an issue with the request or response.
// Search and get all the SIRT for the onboarded devices. Search can be done on severity, id, updated_after, updated_before, published_after, published_before, models, versions, and text fields.
func (o *OrgsJSI) SearchOrgJsiSirt(
	ctx context.Context,
	orgId uuid.UUID,
	severity *models.JsiSirtSeverityEnum,
	id *string,
	updatedAfter *string,
	updatedBefore *string,
	publishedAfter *string,
	publishedBefore *string,
	mModels *string,
	versions *string,
	text *string,
	limit *int,
	page *int,
	sort *string,
	searchAfter *string,
	start *string,
	end *string) (
	models.ApiResponse[models.JsiSirtSearch],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/%v/jsi/sirt/search")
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
	if severity != nil {
		req.QueryParam("severity", *severity)
	}
	if id != nil {
		req.QueryParam("id", *id)
	}
	if updatedAfter != nil {
		req.QueryParam("updated_after", *updatedAfter)
	}
	if updatedBefore != nil {
		req.QueryParam("updated_before", *updatedBefore)
	}
	if publishedAfter != nil {
		req.QueryParam("published_after", *publishedAfter)
	}
	if publishedBefore != nil {
		req.QueryParam("published_before", *publishedBefore)
	}
	if mModels != nil {
		req.QueryParam("models", *mModels)
	}
	if versions != nil {
		req.QueryParam("versions", *versions)
	}
	if text != nil {
		req.QueryParam("text", *text)
	}
	if limit != nil {
		req.QueryParam("limit", *limit)
	}
	if page != nil {
		req.QueryParam("page", *page)
	}
	if sort != nil {
		req.QueryParam("sort", *sort)
	}
	if searchAfter != nil {
		req.QueryParam("search_after", *searchAfter)
	}
	if start != nil {
		req.QueryParam("start", *start)
	}
	if end != nil {
		req.QueryParam("end", *end)
	}

	var result models.JsiSirtSearch
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.JsiSirtSearch](decoder)
	return models.NewApiResponse(result, resp), err
}
