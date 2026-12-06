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

// OrgsClientsNAC represents a controller struct.
type OrgsClientsNAC struct {
	baseController
}

// NewOrgsClientsNAC creates a new instance of OrgsClientsNAC.
// It takes a baseController as a parameter and returns a pointer to the OrgsClientsNAC.
func NewOrgsClientsNAC(baseController baseController) *OrgsClientsNAC {
	orgsClientsNAC := OrgsClientsNAC{baseController: baseController}
	return &orgsClientsNAC
}

// CountOrgNacClients takes context, orgId, distinct, lastNacruleId, nacruleMatched, authType, lastVlanId, lastNasVendor, idpId, lastSsid, lastUsername, siteId, lastAp, mac, lastStatus, mType, mdmComplianceStatus, mdmProvider, start, end, duration, limit as parameters and
// returns an models.ApiResponse with models.ResponseCount data and
// an error if there was an issue with the request or response.
// Count NAC clients across the organization, optionally grouped by `distinct` and filtered by authentication, identity, endpoint, network, site, and time attributes.
func (o *OrgsClientsNAC) CountOrgNacClients(
	ctx context.Context,
	orgId uuid.UUID,
	distinct *models.OrgNacClientsCountDistinctEnum,
	lastNacruleId *string,
	nacruleMatched *bool,
	authType *string,
	lastVlanId *string,
	lastNasVendor *string,
	idpId *string,
	lastSsid *string,
	lastUsername *string,
	siteId *string,
	lastAp *string,
	mac *string,
	lastStatus *string,
	mType *string,
	mdmComplianceStatus *string,
	mdmProvider *string,
	start *string,
	end *string,
	duration *string,
	limit *int) (
	models.ApiResponse[models.ResponseCount],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/%v/nac_clients/count")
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
	if lastNacruleId != nil {
		req.QueryParam("last_nacrule_id", *lastNacruleId)
	}
	if nacruleMatched != nil {
		req.QueryParam("nacrule_matched", *nacruleMatched)
	}
	if authType != nil {
		req.QueryParam("auth_type", *authType)
	}
	if lastVlanId != nil {
		req.QueryParam("last_vlan_id", *lastVlanId)
	}
	if lastNasVendor != nil {
		req.QueryParam("last_nas_vendor", *lastNasVendor)
	}
	if idpId != nil {
		req.QueryParam("idp_id", *idpId)
	}
	if lastSsid != nil {
		req.QueryParam("last_ssid", *lastSsid)
	}
	if lastUsername != nil {
		req.QueryParam("last_username", *lastUsername)
	}
	if siteId != nil {
		req.QueryParam("site_id", *siteId)
	}
	if lastAp != nil {
		req.QueryParam("last_ap", *lastAp)
	}
	if mac != nil {
		req.QueryParam("mac", *mac)
	}
	if lastStatus != nil {
		req.QueryParam("last_status", *lastStatus)
	}
	if mType != nil {
		req.QueryParam("type", *mType)
	}
	if mdmComplianceStatus != nil {
		req.QueryParam("mdm_compliance_status", *mdmComplianceStatus)
	}
	if mdmProvider != nil {
		req.QueryParam("mdm_provider", *mdmProvider)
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

// CountOrgNacClientEvents takes context, orgId, distinct, mType, start, end, duration, limit as parameters and
// returns an models.ApiResponse with models.ResponseCount data and
// an error if there was an issue with the request or response.
// Count NAC client events across the organization, optionally grouped by `distinct` and filtered by event type and time range.
func (o *OrgsClientsNAC) CountOrgNacClientEvents(
	ctx context.Context,
	orgId uuid.UUID,
	distinct *models.OrgNacClientEventsCountDistinctEnum,
	mType *string,
	start *string,
	end *string,
	duration *string,
	limit *int) (
	models.ApiResponse[models.ResponseCount],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/%v/nac_clients/events/count")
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

// SearchOrgNacClientEvents takes context, orgId, mType, nacruleId, nacruleMatched, dryrunNacruleId, dryrunNacruleMatched, authType, vlan, nasVendor, bssid, idpId, idpRole, idpUsername, respAttrs, ssid, username, siteId, ap, randomMac, mac, usermacLabel, text, nasIp, nasIp6, ingressVlan, limit, start, end, duration, sort, searchAfter as parameters and
// returns an models.ApiResponse with models.ResponseEventsNacClientSearch data and
// an error if there was an issue with the request or response.
// Search NAC client authentication event records across the organization with filters for authentication, NAC rule, identity provider, RADIUS, network, endpoint, site, and time attributes.
func (o *OrgsClientsNAC) SearchOrgNacClientEvents(
	ctx context.Context,
	orgId uuid.UUID,
	mType *string,
	nacruleId *uuid.UUID,
	nacruleMatched *bool,
	dryrunNacruleId *string,
	dryrunNacruleMatched *bool,
	authType *string,
	vlan *int,
	nasVendor *string,
	bssid *string,
	idpId *uuid.UUID,
	idpRole *string,
	idpUsername *string,
	respAttrs []string,
	ssid *string,
	username *string,
	siteId *string,
	ap *string,
	randomMac *bool,
	mac *string,
	usermacLabel *string,
	text *string,
	nasIp *string,
	nasIp6 *string,
	ingressVlan *string,
	limit *int,
	start *string,
	end *string,
	duration *string,
	sort *string,
	searchAfter *string) (
	models.ApiResponse[models.ResponseEventsNacClientSearch],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/%v/nac_clients/events/search")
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
	if nacruleId != nil {
		req.QueryParam("nacrule_id", *nacruleId)
	}
	if nacruleMatched != nil {
		req.QueryParam("nacrule_matched", *nacruleMatched)
	}
	if dryrunNacruleId != nil {
		req.QueryParam("dryrun_nacrule_id", *dryrunNacruleId)
	}
	if dryrunNacruleMatched != nil {
		req.QueryParam("dryrun_nacrule_matched", *dryrunNacruleMatched)
	}
	if authType != nil {
		req.QueryParam("auth_type", *authType)
	}
	if vlan != nil {
		req.QueryParam("vlan", *vlan)
	}
	if nasVendor != nil {
		req.QueryParam("nas_vendor", *nasVendor)
	}
	if bssid != nil {
		req.QueryParam("bssid", *bssid)
	}
	if idpId != nil {
		req.QueryParam("idp_id", *idpId)
	}
	if idpRole != nil {
		req.QueryParam("idp_role", *idpRole)
	}
	if idpUsername != nil {
		req.QueryParam("idp_username", *idpUsername)
	}
	if respAttrs != nil {
		req.QueryParam("resp_attrs", respAttrs)
	}
	if ssid != nil {
		req.QueryParam("ssid", *ssid)
	}
	if username != nil {
		req.QueryParam("username", *username)
	}
	if siteId != nil {
		req.QueryParam("site_id", *siteId)
	}
	if ap != nil {
		req.QueryParam("ap", *ap)
	}
	if randomMac != nil {
		req.QueryParam("random_mac", *randomMac)
	}
	if mac != nil {
		req.QueryParam("mac", *mac)
	}
	if usermacLabel != nil {
		req.QueryParam("usermac_label", *usermacLabel)
	}
	if text != nil {
		req.QueryParam("text", *text)
	}
	if nasIp != nil {
		req.QueryParam("nas_ip", *nasIp)
	}
	if nasIp6 != nil {
		req.QueryParam("nas_ip6", *nasIp6)
	}
	if ingressVlan != nil {
		req.QueryParam("ingress_vlan", *ingressVlan)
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

	var result models.ResponseEventsNacClientSearch
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.ResponseEventsNacClientSearch](decoder)
	return models.NewApiResponse(result, resp), err
}

// SearchOrgNacClients takes context, orgId, ap, authType, certExpiryDuration, edrManaged, edrProviders, edrStatus, family, hostname, idpId, mac, mdmCompliance, mdmProvider, mdmManaged, mfg, model, nacruleName, nacruleId, nacruleMatched, nasVendor, nasIp, nasIp6, ingressVlan, os, ssid, status, text, mType, usermacLabel, username, vlan, siteId, limit, start, end, duration, sort, searchAfter as parameters and
// returns an models.ApiResponse with models.ResponseClientNacSearch data and
// an error if there was an issue with the request or response.
// Search NAC client records across the organization with filters for authentication, endpoint posture, identity, network, NAC rule, site, and time attributes.
func (o *OrgsClientsNAC) SearchOrgNacClients(
	ctx context.Context,
	orgId uuid.UUID,
	ap *string,
	authType *string,
	certExpiryDuration *string,
	edrManaged *bool,
	edrProviders *models.EdrProviderEnum,
	edrStatus *models.EdrStatusEnum,
	family *string,
	hostname *string,
	idpId *string,
	mac *string,
	mdmCompliance *string,
	mdmProvider *string,
	mdmManaged *bool,
	mfg *string,
	model *string,
	nacruleName *string,
	nacruleId *string,
	nacruleMatched *bool,
	nasVendor *string,
	nasIp *string,
	nasIp6 *string,
	ingressVlan *string,
	os *string,
	ssid *string,
	status *models.NacClientLastStatusEnum,
	text *string,
	mType *string,
	usermacLabel []string,
	username *string,
	vlan *string,
	siteId *string,
	limit *int,
	start *string,
	end *string,
	duration *string,
	sort *string,
	searchAfter *string) (
	models.ApiResponse[models.ResponseClientNacSearch],
	error) {
	req := o.prepareRequest(ctx, "GET", "/api/v1/orgs/%v/nac_clients/search")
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
	if ap != nil {
		req.QueryParam("ap", *ap)
	}
	if authType != nil {
		req.QueryParam("auth_type", *authType)
	}
	if certExpiryDuration != nil {
		req.QueryParam("cert_expiry_duration", *certExpiryDuration)
	}
	if edrManaged != nil {
		req.QueryParam("edr_managed", *edrManaged)
	}
	if edrProviders != nil {
		req.QueryParam("edr_providers", *edrProviders)
	}
	if edrStatus != nil {
		req.QueryParam("edr_status", *edrStatus)
	}
	if family != nil {
		req.QueryParam("family", *family)
	}
	if hostname != nil {
		req.QueryParam("hostname", *hostname)
	}
	if idpId != nil {
		req.QueryParam("idp_id", *idpId)
	}
	if mac != nil {
		req.QueryParam("mac", *mac)
	}
	if mdmCompliance != nil {
		req.QueryParam("mdm_compliance", *mdmCompliance)
	}
	if mdmProvider != nil {
		req.QueryParam("mdm_provider", *mdmProvider)
	}
	if mdmManaged != nil {
		req.QueryParam("mdm_managed", *mdmManaged)
	}
	if mfg != nil {
		req.QueryParam("mfg", *mfg)
	}
	if model != nil {
		req.QueryParam("model", *model)
	}
	if nacruleName != nil {
		req.QueryParam("nacrule_name", *nacruleName)
	}
	if nacruleId != nil {
		req.QueryParam("nacrule_id", *nacruleId)
	}
	if nacruleMatched != nil {
		req.QueryParam("nacrule_matched", *nacruleMatched)
	}
	if nasVendor != nil {
		req.QueryParam("nas_vendor", *nasVendor)
	}
	if nasIp != nil {
		req.QueryParam("nas_ip", *nasIp)
	}
	if nasIp6 != nil {
		req.QueryParam("nas_ip6", *nasIp6)
	}
	if ingressVlan != nil {
		req.QueryParam("ingress_vlan", *ingressVlan)
	}
	if os != nil {
		req.QueryParam("os", *os)
	}
	if ssid != nil {
		req.QueryParam("ssid", *ssid)
	}
	if status != nil {
		req.QueryParam("status", *status)
	}
	if text != nil {
		req.QueryParam("text", *text)
	}
	if mType != nil {
		req.QueryParam("type", *mType)
	}
	if usermacLabel != nil {
		req.QueryParam("usermac_label", usermacLabel)
	}
	if username != nil {
		req.QueryParam("username", *username)
	}
	if vlan != nil {
		req.QueryParam("vlan", *vlan)
	}
	if siteId != nil {
		req.QueryParam("site_id", *siteId)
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

	var result models.ResponseClientNacSearch
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.ResponseClientNacSearch](decoder)
	return models.NewApiResponse(result, resp), err
}

// SendOrgNacClientCoA takes context, orgId, clientMac, body as parameters and
// returns an models.ApiResponse with models.NacClientCoaResponse data and
// an error if there was an issue with the request or response.
// Sends CoA (Change of Authorization) command to a NAC client.
func (o *OrgsClientsNAC) SendOrgNacClientCoA(
	ctx context.Context,
	orgId uuid.UUID,
	clientMac string,
	body *models.NacClientCoa) (
	models.ApiResponse[models.NacClientCoaResponse],
	error) {
	req := o.prepareRequest(ctx, "POST", "/api/v1/orgs/%v/nac_clients/%v/coa")
	req.AppendTemplateParams(orgId, clientMac)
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

	var result models.NacClientCoaResponse
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.NacClientCoaResponse](decoder)
	return models.NewApiResponse(result, resp), err
}
