// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package mistapi

import (
	"context"
	"encoding/json"
	"github.com/apimatic/go-core-runtime/testHelper"
	"github.com/google/uuid"
	"github.com/tmunzer/mistapi-go/mistapi/models"
	"testing"
)

// TestUtilitiesLANTestReauthOrgDot1xWiredClient tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestReauthOrgDot1xWiredClient(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	clientMac := "0000000000ab"
	apiResponse, err := utilitiesLan.ReauthOrgDot1xWiredClient(ctx, orgId, clientMac)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"device_mac":"5c5b35000002","port_id":"ge-0/0/0","session":"0a2a11b8-4b30-40d8-a6d1-e91ea540d86f"}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestUtilitiesLANTestReauthOrgDot1xWiredClient1 tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestReauthOrgDot1xWiredClient1(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	clientMac := "0000000000ab"
	apiResponse, err := utilitiesLan.ReauthOrgDot1xWiredClient(ctx, orgId, clientMac)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"device_mac":"5c5b35000002","port_id":"ge-0/0/0","session":"0a2a11b8-4b30-40d8-a6d1-e91ea540d86f"}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestUtilitiesLANTestClearSiteMultipleDevicePendingVersion tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestClearSiteMultipleDevicePendingVersion(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	var body models.DevicesIds
	errBody := json.Unmarshal([]byte(`{"device_ids":["00000000-0000-0000-1000-5c5b35584a6f","00000000-0000-0000-1000-5c5b350ea3b3"]}`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	resp, err := utilitiesLan.ClearSiteMultipleDevicePendingVersion(ctx, siteId, &body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, resp.StatusCode, 200)
}

// TestUtilitiesLANTestRestoreSiteMultipleDeviceBackupVersion tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestRestoreSiteMultipleDeviceBackupVersion(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	var body models.DevicesIds
	errBody := json.Unmarshal([]byte(`{"device_ids":["00000000-0000-0000-1000-5c5b35584a6f","00000000-0000-0000-1000-5c5b350ea3b3"]}`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	resp, err := utilitiesLan.RestoreSiteMultipleDeviceBackupVersion(ctx, siteId, &body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, resp.StatusCode, 200)
}

// TestUtilitiesLANTestUpgradeSiteDevicesBios tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestUpgradeSiteDevicesBios(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}

	resp, err := utilitiesLan.UpgradeSiteDevicesBios(ctx, siteId, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, resp.StatusCode, 200)
}

// TestUtilitiesLANTestUpgradeSiteDevicesFpga tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestUpgradeSiteDevicesFpga(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}

	resp, err := utilitiesLan.UpgradeSiteDevicesFpga(ctx, siteId, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, resp.StatusCode, 200)
}

// TestUtilitiesLANTestAddSiteDeviceGbpTag tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestAddSiteDeviceGbpTag(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	body := map[string]int{"a0c4e7001543": 300, "b0c4e7001543": 100}
	apiResponse, err := utilitiesLan.AddSiteDeviceGbpTag(ctx, siteId, deviceId, body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"a0c4e7001543":300,"b0c4e7001543":100}`
	testHelper.RawBodyMatcher(t, expected, apiResponse.Response.Body)
}

// TestUtilitiesLANTestCableTestFromSwitch tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestCableTestFromSwitch(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	var body models.UtilsCableTests
	errBody := json.Unmarshal([]byte(`{"port":"ge-0/0/0"}`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	apiResponse, err := utilitiesLan.CableTestFromSwitch(ctx, siteId, deviceId, &body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
}

// TestUtilitiesLANTestCableTestFromSwitch1 tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestCableTestFromSwitch1(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	var body models.UtilsCableTests
	errBody := json.Unmarshal([]byte(`{"port":"ge-0/0/0"}`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	apiResponse, err := utilitiesLan.CableTestFromSwitch(ctx, siteId, deviceId, &body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
}

// TestUtilitiesLANTestClearBpduErrorsFromPortsOnSwitch tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestClearBpduErrorsFromPortsOnSwitch(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}

	resp, err := utilitiesLan.ClearBpduErrorsFromPortsOnSwitch(ctx, siteId, deviceId, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, resp.StatusCode, 200)
}

// TestUtilitiesLANTestClearSiteDeviceDot1xSession tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestClearSiteDeviceDot1xSession(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	var body models.ClearDot1xSession
	errBody := json.Unmarshal([]byte(`{"ports":["ge-0/0/0"]}`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	apiResponse, err := utilitiesLan.ClearSiteDeviceDot1xSession(ctx, siteId, deviceId, &body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
}

// TestUtilitiesLANTestClearSiteDeviceDot1xSession1 tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestClearSiteDeviceDot1xSession1(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	var body models.ClearDot1xSession
	errBody := json.Unmarshal([]byte(`{"ports":["ge-0/0/0"]}`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	apiResponse, err := utilitiesLan.ClearSiteDeviceDot1xSession(ctx, siteId, deviceId, &body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
}

// TestUtilitiesLANTestClearAllLearnedMacsFromPortOnSwitch tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestClearAllLearnedMacsFromPortOnSwitch(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	var body models.UtilsClearMacs
	errBody := json.Unmarshal([]byte(`{"ports":["ge-0/0/0.0"]}`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	resp, err := utilitiesLan.ClearAllLearnedMacsFromPortOnSwitch(ctx, siteId, deviceId, &body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, resp.StatusCode, 200)
}

// TestUtilitiesLANTestClearSiteDevicePendingVersion tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestClearSiteDevicePendingVersion(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	resp, err := utilitiesLan.ClearSiteDevicePendingVersion(ctx, siteId, deviceId)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, resp.StatusCode, 200)
}

// TestUtilitiesLANTestSearchSiteDeviceFlows tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestSearchSiteDeviceFlows(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}

	limit := int(100)
	sort := "timestamp"

	apiResponse, err := utilitiesLan.SearchSiteDeviceFlows(ctx, siteId, deviceId, nil, nil, &limit, &sort, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"end":1775003600,"limit":1000,"results":[{"device_mac":"5c5b350e020a","direction":"ingress","dst_ip":"8.8.8.8","dst_port":443,"duration":60,"end_time":1775000060,"flow_id":12345,"org_id":"2818e386-8dec-2562-9ede-5b8a0fbbdc71","protocol":"tcp","sampling_percentage":0.1,"site_id":"4ac1dcf4-9d8b-7211-65c4-057819f0862b","src_ip":"10.0.0.1","src_port":54321,"start_time":1775000000,"state":"aged-out","timestamp":1775000060,"total_bytes":150000,"total_pkts":100}],"start":1775000000,"total":1}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestUtilitiesLANTestSearchSiteDeviceFlows1 tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestSearchSiteDeviceFlows1(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}

	limit := int(100)
	sort := "timestamp"

	apiResponse, err := utilitiesLan.SearchSiteDeviceFlows(ctx, siteId, deviceId, nil, nil, &limit, &sort, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"end":1775003600,"limit":1000,"results":[{"device_mac":"5c5b350e020a","direction":"ingress","dst_ip":"8.8.8.8","dst_port":443,"duration":60,"end_time":1775000060,"flow_id":12345,"org_id":"2818e386-8dec-2562-9ede-5b8a0fbbdc71","protocol":"tcp","sampling_percentage":0.1,"site_id":"4ac1dcf4-9d8b-7211-65c4-057819f0862b","src_ip":"10.0.0.1","src_port":54321,"start_time":1775000000,"state":"aged-out","timestamp":1775000060,"total_bytes":150000,"total_pkts":100}],"start":1775000000,"total":1}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestUtilitiesLANTestPollSiteSwitchStats tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestPollSiteSwitchStats(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	resp, err := utilitiesLan.PollSiteSwitchStats(ctx, siteId, deviceId)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, resp.StatusCode, 200)
}

// TestUtilitiesLANTestRemoveSiteDeviceGbpTag tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestRemoveSiteDeviceGbpTag(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	var body map[string]interface{}
	errBody := json.Unmarshal([]byte(`{"a0c4e7001543":null,"b0c4e7001543":null}`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	apiResponse, err := utilitiesLan.RemoveSiteDeviceGbpTag(ctx, siteId, deviceId, body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"a0c4e7001543":null,"b0c4e7001543":null}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestUtilitiesLANTestRestoreSiteDeviceBackupVersion tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestRestoreSiteDeviceBackupVersion(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	resp, err := utilitiesLan.RestoreSiteDeviceBackupVersion(ctx, siteId, deviceId)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, resp.StatusCode, 200)
}

// TestUtilitiesLANTestShowSiteDeviceArpTable tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestShowSiteDeviceArpTable(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}

	apiResponse, err := utilitiesLan.ShowSiteDeviceArpTable(ctx, siteId, deviceId, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
}

// TestUtilitiesLANTestShowSiteDeviceArpTable1 tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestShowSiteDeviceArpTable1(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}

	apiResponse, err := utilitiesLan.ShowSiteDeviceArpTable(ctx, siteId, deviceId, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
}

// TestUtilitiesLANTestCreateSiteDeviceSnapshot tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestCreateSiteDeviceSnapshot(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	resp, err := utilitiesLan.CreateSiteDeviceSnapshot(ctx, siteId, deviceId)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, resp.StatusCode, 200)
}

// TestUtilitiesLANTestUpgradeDeviceBios tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestUpgradeDeviceBios(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}

	apiResponse, err := utilitiesLan.UpgradeDeviceBios(ctx, siteId, deviceId, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"status":"inprogress","timestamp":1428949501}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestUtilitiesLANTestUpgradeDeviceBios1 tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestUpgradeDeviceBios1(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}

	apiResponse, err := utilitiesLan.UpgradeDeviceBios(ctx, siteId, deviceId, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"status":"inprogress","timestamp":1428949501}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestUtilitiesLANTestUpgradeDeviceFPGA tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestUpgradeDeviceFPGA(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}

	apiResponse, err := utilitiesLan.UpgradeDeviceFPGA(ctx, siteId, deviceId, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"status":"inprogress","timestamp":1428949501}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestUtilitiesLANTestUpgradeDeviceFPGA1 tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestUpgradeDeviceFPGA1(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}

	apiResponse, err := utilitiesLan.UpgradeDeviceFPGA(ctx, siteId, deviceId, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"status":"inprogress","timestamp":1428949501}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestUtilitiesLANTestToogleSiteDeviceVcRoutingEnginesRole tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestToogleSiteDeviceVcRoutingEnginesRole(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	deviceId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	resp, err := utilitiesLan.ToogleSiteDeviceVcRoutingEnginesRole(ctx, siteId, deviceId)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, resp.StatusCode, 200)
}

// TestUtilitiesLANTestSearchSiteFlows tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestSearchSiteFlows(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}

	limit := int(100)
	sort := "timestamp"
	deviceMac := "5c5b350e020a"

	apiResponse, err := utilitiesLan.SearchSiteFlows(ctx, siteId, nil, nil, &limit, &sort, &deviceMac, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"end":1775003600,"limit":1000,"results":[{"device_mac":"5c5b350e020a","direction":"ingress","dst_ip":"8.8.8.8","dst_port":443,"duration":60,"end_time":1775000060,"flow_id":12345,"org_id":"2818e386-8dec-2562-9ede-5b8a0fbbdc71","protocol":"tcp","sampling_percentage":0.1,"site_id":"4ac1dcf4-9d8b-7211-65c4-057819f0862b","src_ip":"10.0.0.1","src_port":54321,"start_time":1775000000,"state":"aged-out","timestamp":1775000060,"total_bytes":150000,"total_pkts":100}],"start":1775000000,"total":1}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestUtilitiesLANTestSearchSiteFlows1 tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestSearchSiteFlows1(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}

	limit := int(100)
	sort := "timestamp"
	deviceMac := "5c5b350e020a"

	apiResponse, err := utilitiesLan.SearchSiteFlows(ctx, siteId, nil, nil, &limit, &sort, &deviceMac, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"end":1775003600,"limit":1000,"results":[{"device_mac":"5c5b350e020a","direction":"ingress","dst_ip":"8.8.8.8","dst_port":443,"duration":60,"end_time":1775000060,"flow_id":12345,"org_id":"2818e386-8dec-2562-9ede-5b8a0fbbdc71","protocol":"tcp","sampling_percentage":0.1,"site_id":"4ac1dcf4-9d8b-7211-65c4-057819f0862b","src_ip":"10.0.0.1","src_port":54321,"start_time":1775000000,"state":"aged-out","timestamp":1775000060,"total_bytes":150000,"total_pkts":100}],"start":1775000000,"total":1}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestUtilitiesLANTestReauthSiteDot1xWiredClient tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestReauthSiteDot1xWiredClient(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	clientMac := "0000000000ab"
	apiResponse, err := utilitiesLan.ReauthSiteDot1xWiredClient(ctx, siteId, clientMac)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"device_mac":"5c5b35000002","port_id":"ge-0/0/0","session":"0a2a11b8-4b30-40d8-a6d1-e91ea540d86f"}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestUtilitiesLANTestReauthSiteDot1xWiredClient1 tests the behavior of the UtilitiesLAN
func TestUtilitiesLANTestReauthSiteDot1xWiredClient1(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	clientMac := "0000000000ab"
	apiResponse, err := utilitiesLan.ReauthSiteDot1xWiredClient(ctx, siteId, clientMac)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"device_mac":"5c5b35000002","port_id":"ge-0/0/0","session":"0a2a11b8-4b30-40d8-a6d1-e91ea540d86f"}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}
