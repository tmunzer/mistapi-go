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

// UtilitiesLAN represents a controller struct.
type UtilitiesLAN struct {
	baseController
}

// NewUtilitiesLAN creates a new instance of UtilitiesLAN.
// It takes a baseController as a parameter and returns a pointer to the UtilitiesLAN.
func NewUtilitiesLAN(baseController baseController) *UtilitiesLAN {
	utilitiesLAN := UtilitiesLAN{baseController: baseController}
	return &utilitiesLAN
}

// ReauthOrgDot1xWiredClient takes context, orgId, clientMac as parameters and
// returns an models.ApiResponse with models.ResponseWiredCoa data and
// an error if there was an issue with the request or response.
// Trigger a CoA (change of authorization) against a Wired client
func (u *UtilitiesLAN) ReauthOrgDot1xWiredClient(
	ctx context.Context,
	orgId uuid.UUID,
	clientMac string) (
	models.ApiResponse[models.ResponseWiredCoa],
	error) {
	req := u.prepareRequest(ctx, "POST", "/api/v1/orgs/%v/wired_clients/%v/coa")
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

	var result models.ResponseWiredCoa
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.ResponseWiredCoa](decoder)
	return models.NewApiResponse(result, resp), err
}

// ClearSiteMultipleDevicePendingVersion takes context, siteId, body as parameters and
// returns an *Response and
// an error if there was an issue with the request or response.
// Clear device pending fw version (Available on Junos OS EX2300-, EX3400-, EX4000-, EX4100-, EX4400- devices)
func (u *UtilitiesLAN) ClearSiteMultipleDevicePendingVersion(
	ctx context.Context,
	siteId uuid.UUID,
	body *models.DevicesIds) (
	*http.Response,
	error) {
	req := u.prepareRequest(
		ctx,
		"POST",
		"/api/v1/sites/%v/devices/clear_pending_version",
	)
	req.AppendTemplateParams(siteId)
	req.Authenticate(
		NewOrAuth(
			NewAuth("apiToken"),
			NewAuth("csrfToken"),
			NewAuth("oauth2"),
		),
	)
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "Bad Request"},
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

// RestoreSiteMultipleDeviceBackupVersion takes context, siteId, body as parameters and
// returns an *Response and
// an error if there was an issue with the request or response.
// Restore device backup fw version (Available on Junos OS EX4000-, EX4100-, EX4400- devices)
func (u *UtilitiesLAN) RestoreSiteMultipleDeviceBackupVersion(
	ctx context.Context,
	siteId uuid.UUID,
	body *models.DevicesIds) (
	*http.Response,
	error) {
	req := u.prepareRequest(
		ctx,
		"POST",
		"/api/v1/sites/%v/devices/restore_backup_version",
	)
	req.AppendTemplateParams(siteId)
	req.Authenticate(
		NewOrAuth(
			NewAuth("apiToken"),
			NewAuth("csrfToken"),
			NewAuth("oauth2"),
		),
	)
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "Bad Request"},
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

// UpgradeSiteDevicesBios takes context, siteId, body as parameters and
// returns an *Response and
// an error if there was an issue with the request or response.
// Upgrade Bios on Multiple Device
func (u *UtilitiesLAN) UpgradeSiteDevicesBios(
	ctx context.Context,
	siteId uuid.UUID,
	body *models.UpgradeBiosMulti) (
	*http.Response,
	error) {
	req := u.prepareRequest(ctx, "POST", "/api/v1/sites/%v/devices/upgrade_bios")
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

// UpgradeSiteDevicesFpga takes context, siteId, body as parameters and
// returns an *Response and
// an error if there was an issue with the request or response.
// Upgrade Bios on Multiple Device
func (u *UtilitiesLAN) UpgradeSiteDevicesFpga(
	ctx context.Context,
	siteId uuid.UUID,
	body *models.UpgradeFpgaMulti) (
	*http.Response,
	error) {
	req := u.prepareRequest(ctx, "POST", "/api/v1/sites/%v/devices/upgrade_fpga")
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

// AddSiteDeviceGbpTag takes context, siteId, deviceId, body as parameters and
// returns an models.ApiResponse with map[string]int data and
// an error if there was an issue with the request or response.
// Incrementally add GBP (Group Based Policy) tags for wired-client MACs on a specific switch. The request is a `{mac: gbp_tag}` map, so many MACs can be batched in one call and each MAC carries exactly one tag. The switch resolves each MAC to its port from live state and owns the lifecycle/cleanup (e.g. removal when the client leaves). This is an incremental operation, send only the MACs to add, not the full desired list.
// The batch is all-or-nothing: if any entry is invalid, nothing is sent to the switch and the response lists every invalid entry.
// **Validation**
// * MACs must be valid, any common format is accepted (e.g. `b0:c4:e7:00:15:43`) and normalized to lowercase hex
// * The GBP tag must be an integer in `[1, 65535]`
// * Two keys normalizing to the same MAC with different tags are rejected
// * At most 8000 MACs per request
// The response is the normalized map forwarded to the switch as the `add-gbp-tag` device command.
func (u *UtilitiesLAN) AddSiteDeviceGbpTag(
	ctx context.Context,
	siteId uuid.UUID,
	deviceId uuid.UUID,
	body map[string]int) (
	models.ApiResponse[map[string]int],
	error) {
	req := u.prepareRequest(ctx, "POST", "/api/v1/sites/%v/devices/%v/add_gbp_tag")
	req.AppendTemplateParams(siteId, deviceId)
	req.Authenticate(
		NewOrAuth(
			NewAuth("apiToken"),
			NewAuth("csrfToken"),
			NewAuth("oauth2"),
		),
	)
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "Bad Request, the batch contains invalid entries", Unmarshaller: errors.NewResponseDeviceGbpTagInvalid},
		"401": {Message: "Unauthorized", Unmarshaller: errors.NewResponseHttp401},
		"403": {Message: "Permission Denied", Unmarshaller: errors.NewResponseHttp403},
		"404": {Message: "Not found. The API endpoint doesn’t exist or resource doesn’ t exist", Unmarshaller: errors.NewResponseHttp404},
		"429": {Message: "Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold", Unmarshaller: errors.NewResponseHttp429},
	})
	req.Header("Content-Type", "application/json")
	if body != nil {
		req.Json(body)
	}

	var result map[string]int
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[map[string]int](decoder)
	return models.NewApiResponse(result, resp), err
}

// CableTestFromSwitch takes context, siteId, deviceId, body as parameters and
// returns an models.ApiResponse with models.WebsocketSession data and
// an error if there was an issue with the request or response.
// TDR can be performed from the Switch. The output will be available through websocket. As there can be multiple commands issued against the same Switch at the same time and the output all goes through the same websocket stream, session is introduced for demux.
// #### Subscribe to Device Command outputs
// `WS /api-ws/v1/stream`
// ```json
// {
// "subscribe": "/sites/{site_id}/devices/{device_id}/cmd"
// }
// ```
// ##### Example output from ws stream
// ```json
// {
// "event": "data",
// "channel": "/sites/4ac1dcf4-9d8b-7211-65c4-057819f0862b/devices/00000000-0000-0000-1000-5c5b350e0060/cmd",
// "data": {
// "session": "session_id",
// "raw": "Interface TDR detail:\nTest status : Test successfully executed  ge-0/0/0\n"
// }
// }
// ```
func (u *UtilitiesLAN) CableTestFromSwitch(
	ctx context.Context,
	siteId uuid.UUID,
	deviceId uuid.UUID,
	body *models.UtilsCableTests) (
	models.ApiResponse[models.WebsocketSession],
	error) {
	req := u.prepareRequest(ctx, "POST", "/api/v1/sites/%v/devices/%v/cable_test")
	req.AppendTemplateParams(siteId, deviceId)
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

	var result models.WebsocketSession
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.WebsocketSession](decoder)
	return models.NewApiResponse(result, resp), err
}

// ClearBpduErrorsFromPortsOnSwitch takes context, siteId, deviceId, body as parameters and
// returns an *Response and
// an error if there was an issue with the request or response.
// Clear bridge protocol data unit (BPDU) error condition caused by the detection of a possible bridging loop from Spanning Tree Protocol (STP) operation that renders the port unoperational.
func (u *UtilitiesLAN) ClearBpduErrorsFromPortsOnSwitch(
	ctx context.Context,
	siteId uuid.UUID,
	deviceId uuid.UUID,
	body *models.UtilsClearBpdu) (
	*http.Response,
	error) {
	req := u.prepareRequest(
		ctx,
		"POST",
		"/api/v1/sites/%v/devices/%v/clear_bpdu_error",
	)
	req.AppendTemplateParams(siteId, deviceId)
	req.Authenticate(
		NewOrAuth(
			NewAuth("apiToken"),
			NewAuth("csrfToken"),
			NewAuth("oauth2"),
		),
	)
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "Ports not specified"},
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

// ClearSiteDeviceDot1xSession takes context, siteId, deviceId, body as parameters and
// returns an models.ApiResponse with models.WebsocketSession data and
// an error if there was an issue with the request or response.
// Clear Dot1x Session. The output will be available through websocket.
func (u *UtilitiesLAN) ClearSiteDeviceDot1xSession(
	ctx context.Context,
	siteId uuid.UUID,
	deviceId uuid.UUID,
	body *models.ClearDot1xSession) (
	models.ApiResponse[models.WebsocketSession],
	error) {
	req := u.prepareRequest(ctx, "POST", "/api/v1/sites/%v/devices/%v/clear_dot1x")
	req.AppendTemplateParams(siteId, deviceId)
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

	var result models.WebsocketSession
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.WebsocketSession](decoder)
	return models.NewApiResponse(result, resp), err
}

// ClearAllLearnedMacsFromPortOnSwitch takes context, siteId, deviceId, body as parameters and
// returns an *Response and
// an error if there was an issue with the request or response.
// Clear all learned MAC addresses, including persistent MAC addresses, on a port.
func (u *UtilitiesLAN) ClearAllLearnedMacsFromPortOnSwitch(
	ctx context.Context,
	siteId uuid.UUID,
	deviceId uuid.UUID,
	body *models.UtilsClearMacs) (
	*http.Response,
	error) {
	req := u.prepareRequest(ctx, "POST", "/api/v1/sites/%v/devices/%v/clear_macs")
	req.AppendTemplateParams(siteId, deviceId)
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

// ClearSiteDevicePendingVersion takes context, siteId, deviceId as parameters and
// returns an *Response and
// an error if there was an issue with the request or response.
// Clear device pending fw version (Available on Junos OS EX2300-, EX3400-, EX4000-, EX4100-, EX4400- devices)
func (u *UtilitiesLAN) ClearSiteDevicePendingVersion(
	ctx context.Context,
	siteId uuid.UUID,
	deviceId uuid.UUID) (
	*http.Response,
	error) {
	req := u.prepareRequest(
		ctx,
		"POST",
		"/api/v1/sites/%v/devices/%v/clear_pending_version",
	)
	req.AppendTemplateParams(siteId, deviceId)
	req.Authenticate(
		NewOrAuth(
			NewAuth("apiToken"),
			NewAuth("csrfToken"),
			NewAuth("oauth2"),
		),
	)
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "Bad Request"},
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

// SearchSiteDeviceFlows takes context, siteId, deviceId, start, end, limit, sort, srcIp, dstIp, srcPort, dstPort, protocol, state, direction, searchAfter as parameters and
// returns an models.ApiResponse with models.ResponseDeviceFlowRecordsSearch data and
// an error if there was an issue with the request or response.
// Search network flows for a specific device within a site.
// Note: Only supported for switch devices. The device must be manageable. The `device_mac` is automatically scoped to the device in the URL path and cannot be overridden by query parameter.
func (u *UtilitiesLAN) SearchSiteDeviceFlows(
	ctx context.Context,
	siteId uuid.UUID,
	deviceId uuid.UUID,
	start *string,
	end *string,
	limit *int,
	sort *string,
	srcIp *string,
	dstIp *string,
	srcPort *string,
	dstPort *string,
	protocol *string,
	state *string,
	direction *string,
	searchAfter *string) (
	models.ApiResponse[models.ResponseDeviceFlowRecordsSearch],
	error) {
	req := u.prepareRequest(ctx, "GET", "/api/v1/sites/%v/devices/%v/flows/search")
	req.AppendTemplateParams(siteId, deviceId)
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
	if limit != nil {
		req.QueryParam("limit", *limit)
	}
	if sort != nil {
		req.QueryParam("sort", *sort)
	}
	if srcIp != nil {
		req.QueryParam("src_ip", *srcIp)
	}
	if dstIp != nil {
		req.QueryParam("dst_ip", *dstIp)
	}
	if srcPort != nil {
		req.QueryParam("src_port", *srcPort)
	}
	if dstPort != nil {
		req.QueryParam("dst_port", *dstPort)
	}
	if protocol != nil {
		req.QueryParam("protocol", *protocol)
	}
	if state != nil {
		req.QueryParam("state", *state)
	}
	if direction != nil {
		req.QueryParam("direction", *direction)
	}
	if searchAfter != nil {
		req.QueryParam("search_after", *searchAfter)
	}

	var result models.ResponseDeviceFlowRecordsSearch
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.ResponseDeviceFlowRecordsSearch](decoder)
	return models.NewApiResponse(result, resp), err
}

// PollSiteSwitchStats takes context, siteId, deviceId as parameters and
// returns an *Response and
// an error if there was an issue with the request or response.
// This API can be used to poll statistics from the Switch proactively once. After it is called, the statistics will be pushed back to the cloud within the statistics interval.
func (u *UtilitiesLAN) PollSiteSwitchStats(
	ctx context.Context,
	siteId uuid.UUID,
	deviceId uuid.UUID) (
	*http.Response,
	error) {
	req := u.prepareRequest(ctx, "POST", "/api/v1/sites/%v/devices/%v/poll_stats")
	req.AppendTemplateParams(siteId, deviceId)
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

// RemoveSiteDeviceGbpTag takes context, siteId, deviceId, body as parameters and
// returns an models.ApiResponse with map[string]interface{} data and
// an error if there was an issue with the request or response.
// Incrementally remove GBP (Group Based Policy) tags for wired-client MACs on a specific switch. The request is a map of MAC to `null` (the tag is not needed to remove, any value is ignored), so many MACs can be batched in one call. The switch resolves each MAC to its port from live state and owns the lifecycle/cleanup. This is an incremental operation, send only the MACs to remove, not the full desired list.
// The batch is all-or-nothing: if any entry is invalid, nothing is sent to the switch and the response lists every invalid entry.
// **Validation**
// * MACs must be valid, any common format is accepted (e.g. `b0:c4:e7:00:15:43`) and normalized to lowercase hex
// * At most 8000 MACs per request
// The response is the normalized map forwarded to the switch as the `remove-gbp-tag` device command.
func (u *UtilitiesLAN) RemoveSiteDeviceGbpTag(
	ctx context.Context,
	siteId uuid.UUID,
	deviceId uuid.UUID,
	body map[string]interface{}) (
	models.ApiResponse[map[string]interface{}],
	error) {
	req := u.prepareRequest(
		ctx,
		"POST",
		"/api/v1/sites/%v/devices/%v/remove_gbp_tag",
	)
	req.AppendTemplateParams(siteId, deviceId)
	req.Authenticate(
		NewOrAuth(
			NewAuth("apiToken"),
			NewAuth("csrfToken"),
			NewAuth("oauth2"),
		),
	)
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "Bad Request, the batch contains invalid entries", Unmarshaller: errors.NewResponseDeviceGbpTagInvalid},
		"401": {Message: "Unauthorized", Unmarshaller: errors.NewResponseHttp401},
		"403": {Message: "Permission Denied", Unmarshaller: errors.NewResponseHttp403},
		"404": {Message: "Not found. The API endpoint doesn’t exist or resource doesn’ t exist", Unmarshaller: errors.NewResponseHttp404},
		"429": {Message: "Too Many Request. The API Token used for the request reached the 5000 API Calls per hour threshold", Unmarshaller: errors.NewResponseHttp429},
	})
	req.Header("Content-Type", "application/json")
	if body != nil {
		req.Json(body)
	}

	var result map[string]interface{}
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[map[string]interface{}](decoder)
	return models.NewApiResponse(result, resp), err
}

// RestoreSiteDeviceBackupVersion takes context, siteId, deviceId as parameters and
// returns an *Response and
// an error if there was an issue with the request or response.
// Restore device backup fw version (Available on Junos OS EX4000-, EX4100-, EX4400- devices)
func (u *UtilitiesLAN) RestoreSiteDeviceBackupVersion(
	ctx context.Context,
	siteId uuid.UUID,
	deviceId uuid.UUID) (
	*http.Response,
	error) {
	req := u.prepareRequest(
		ctx,
		"POST",
		"/api/v1/sites/%v/devices/%v/restore_backup_version",
	)
	req.AppendTemplateParams(siteId, deviceId)
	req.Authenticate(
		NewOrAuth(
			NewAuth("apiToken"),
			NewAuth("csrfToken"),
			NewAuth("oauth2"),
		),
	)
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "Bad Request"},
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

// ShowSiteDeviceArpTable takes context, siteId, deviceId, body as parameters and
// returns an models.ApiResponse with models.WebsocketSession data and
// an error if there was an issue with the request or response.
// Get ARP Table from the Device.
// The output will be available through websocket. As there can be multiple commands issued against the same device at the same time and the output all goes through the same websocket stream, `session` is introduced for demux.
// #### Subscribe to Device Command outputs
// `WS /api-ws/v1/stream`
// ```json
// {
// "subscribe": "/sites/{site_id}/devices/{device_id}/cmd"
// }
// ```
func (u *UtilitiesLAN) ShowSiteDeviceArpTable(
	ctx context.Context,
	siteId uuid.UUID,
	deviceId uuid.UUID,
	body *models.UtilsShowArp) (
	models.ApiResponse[models.WebsocketSession],
	error) {
	req := u.prepareRequest(ctx, "POST", "/api/v1/sites/%v/devices/%v/show_arp")
	req.AppendTemplateParams(siteId, deviceId)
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

	var result models.WebsocketSession
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.WebsocketSession](decoder)
	return models.NewApiResponse(result, resp), err
}

// CreateSiteDeviceSnapshot takes context, siteId, deviceId as parameters and
// returns an *Response and
// an error if there was an issue with the request or response.
// Create recovery device snapshot (Available on Junos OS EX2300-, EX3400-, EX4400- devices)
func (u *UtilitiesLAN) CreateSiteDeviceSnapshot(
	ctx context.Context,
	siteId uuid.UUID,
	deviceId uuid.UUID) (
	*http.Response,
	error) {
	req := u.prepareRequest(ctx, "POST", "/api/v1/sites/%v/devices/%v/snapshot")
	req.AppendTemplateParams(siteId, deviceId)
	req.Authenticate(
		NewOrAuth(
			NewAuth("apiToken"),
			NewAuth("csrfToken"),
			NewAuth("oauth2"),
		),
	)
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "Bad Request"},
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

// UpgradeDeviceBios takes context, siteId, deviceId, body as parameters and
// returns an models.ApiResponse with models.ResponseDeviceBiosUpgrade data and
// an error if there was an issue with the request or response.
// Upgrade device bios
func (u *UtilitiesLAN) UpgradeDeviceBios(
	ctx context.Context,
	siteId uuid.UUID,
	deviceId uuid.UUID,
	body *models.UpgradeBios) (
	models.ApiResponse[models.ResponseDeviceBiosUpgrade],
	error) {
	req := u.prepareRequest(ctx, "POST", "/api/v1/sites/%v/devices/%v/upgrade_bios")
	req.AppendTemplateParams(siteId, deviceId)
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

	var result models.ResponseDeviceBiosUpgrade
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.ResponseDeviceBiosUpgrade](decoder)
	return models.NewApiResponse(result, resp), err
}

// UpgradeDeviceFPGA takes context, siteId, deviceId, body as parameters and
// returns an models.ApiResponse with models.ResponseDeviceBiosUpgrade data and
// an error if there was an issue with the request or response.
// Upgrade device fpga
func (u *UtilitiesLAN) UpgradeDeviceFPGA(
	ctx context.Context,
	siteId uuid.UUID,
	deviceId uuid.UUID,
	body *models.UpgradeFpga) (
	models.ApiResponse[models.ResponseDeviceBiosUpgrade],
	error) {
	req := u.prepareRequest(ctx, "POST", "/api/v1/sites/%v/devices/%v/upgrade_fpga")
	req.AppendTemplateParams(siteId, deviceId)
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

	var result models.ResponseDeviceBiosUpgrade
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.ResponseDeviceBiosUpgrade](decoder)
	return models.NewApiResponse(result, resp), err
}

// ToogleSiteDeviceVcRoutingEnginesRole takes context, siteId, deviceId as parameters and
// returns an *Response and
// an error if there was an issue with the request or response.
// In a pre-provisioned VC, mastership is system-determined. This command allows manual toggling between primary and backup Routing Engines.
func (u *UtilitiesLAN) ToogleSiteDeviceVcRoutingEnginesRole(
	ctx context.Context,
	siteId uuid.UUID,
	deviceId uuid.UUID) (
	*http.Response,
	error) {
	req := u.prepareRequest(
		ctx,
		"POST",
		"/api/v1/sites/%v/devices/%v/vc/switch_master",
	)
	req.AppendTemplateParams(siteId, deviceId)
	req.Authenticate(
		NewOrAuth(
			NewAuth("apiToken"),
			NewAuth("csrfToken"),
			NewAuth("oauth2"),
		),
	)
	req.AppendErrors(map[string]https.ErrorBuilder[error]{
		"400": {Message: "Bad Request"},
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

// SearchSiteFlows takes context, siteId, start, end, limit, sort, deviceMac, srcIp, dstIp, srcPort, dstPort, protocol, state, direction, searchAfter as parameters and
// returns an models.ApiResponse with models.ResponseDeviceFlowRecordsSearch data and
// an error if there was an issue with the request or response.
// Search network flows across all switch devices in a site
func (u *UtilitiesLAN) SearchSiteFlows(
	ctx context.Context,
	siteId uuid.UUID,
	start *string,
	end *string,
	limit *int,
	sort *string,
	deviceMac *string,
	srcIp *string,
	dstIp *string,
	srcPort *string,
	dstPort *string,
	protocol *string,
	state *string,
	direction *string,
	searchAfter *string) (
	models.ApiResponse[models.ResponseDeviceFlowRecordsSearch],
	error) {
	req := u.prepareRequest(ctx, "GET", "/api/v1/sites/%v/flows/search")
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
	if limit != nil {
		req.QueryParam("limit", *limit)
	}
	if sort != nil {
		req.QueryParam("sort", *sort)
	}
	if deviceMac != nil {
		req.QueryParam("device_mac", *deviceMac)
	}
	if srcIp != nil {
		req.QueryParam("src_ip", *srcIp)
	}
	if dstIp != nil {
		req.QueryParam("dst_ip", *dstIp)
	}
	if srcPort != nil {
		req.QueryParam("src_port", *srcPort)
	}
	if dstPort != nil {
		req.QueryParam("dst_port", *dstPort)
	}
	if protocol != nil {
		req.QueryParam("protocol", *protocol)
	}
	if state != nil {
		req.QueryParam("state", *state)
	}
	if direction != nil {
		req.QueryParam("direction", *direction)
	}
	if searchAfter != nil {
		req.QueryParam("search_after", *searchAfter)
	}

	var result models.ResponseDeviceFlowRecordsSearch
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.ResponseDeviceFlowRecordsSearch](decoder)
	return models.NewApiResponse(result, resp), err
}

// ReauthSiteDot1xWiredClient takes context, siteId, clientMac as parameters and
// returns an models.ApiResponse with models.ResponseWiredCoa data and
// an error if there was an issue with the request or response.
// Trigger a CoA (change of authorization) against a Wired client
func (u *UtilitiesLAN) ReauthSiteDot1xWiredClient(
	ctx context.Context,
	siteId uuid.UUID,
	clientMac string) (
	models.ApiResponse[models.ResponseWiredCoa],
	error) {
	req := u.prepareRequest(ctx, "POST", "/api/v1/sites/%v/wired_clients/%v/coa")
	req.AppendTemplateParams(siteId, clientMac)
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

	var result models.ResponseWiredCoa
	decoder, resp, err := req.CallAsJson()
	if err != nil {
		return models.NewApiResponse(result, resp), err
	}

	result, err = utilities.DecodeResults[models.ResponseWiredCoa](decoder)
	return models.NewApiResponse(result, resp), err
}
