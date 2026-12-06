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

// TestOrgsInventoryTestGetOrgInventory tests the behavior of the OrgsInventory
func TestOrgsInventoryTestGetOrgInventory(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	serial := "PE3717390301,EY2523AN0523"
	model := "EX4300-48T,EX4100-48MP"
	mType := "switch,ap"
	mac := "5c5b53010101,5c5b53020202"
	siteId, errUUID := uuid.Parse("4ac1dcf4-9d8b-7211-65c4-057819f0862b")
	if errUUID != nil {
		t.Error(errUUID)
	}
	vcMac := "5c5b53010101,5c5b53020202"
	vc := bool(false)
	unassigned := bool(true)
	modifiedAfter := int(1703003296)
	disconnectedBefore := int(1733522845)
	limit := int(100)
	page := int(1)
	apiResponse, err := orgsInventory.GetOrgInventory(ctx, orgId, &serial, &model, &mType, &mac, &siteId, &vcMac, &vc, &unassigned, &modifiedAfter, &disconnectedBefore, &limit, &page)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `[{"connected":true,"created_time":1542328276,"deviceprofile_id":"6f4bf402-45f9-2a56-6c8b-7f83d3bc98e9","id":"00000000-0000-0000-0000-5c5b35000018","last_disconnected":1542828000,"mac":"5c5b35000018","model":"AP41","modified_time":1542829778,"name":"hallway","serial":"FXLH2015150025","site_id":"4ac1dcf4-9d8b-7211-65c4-057819f0862b","type":"ap"}]`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsInventoryTestGetOrgInventory1 tests the behavior of the OrgsInventory
func TestOrgsInventoryTestGetOrgInventory1(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	serial := "PE3717390301,EY2523AN0523"
	model := "EX4300-48T,EX4100-48MP"
	mType := "switch,ap"
	mac := "5c5b53010101,5c5b53020202"
	siteId, errUUID := uuid.Parse("4ac1dcf4-9d8b-7211-65c4-057819f0862b")
	if errUUID != nil {
		t.Error(errUUID)
	}
	vcMac := "5c5b53010101,5c5b53020202"
	vc := bool(false)
	unassigned := bool(true)
	modifiedAfter := int(1703003296)
	disconnectedBefore := int(1733522845)
	limit := int(100)
	page := int(1)
	apiResponse, err := orgsInventory.GetOrgInventory(ctx, orgId, &serial, &model, &mType, &mac, &siteId, &vcMac, &vc, &unassigned, &modifiedAfter, &disconnectedBefore, &limit, &page)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `[{"connected":true,"created_time":1542328276,"deviceprofile_id":"6f4bf402-45f9-2a56-6c8b-7f83d3bc98e9","id":"00000000-0000-0000-0000-5c5b35000018","last_disconnected":1542828000,"mac":"5c5b35000018","model":"AP41","modified_time":1542829778,"name":"hallway","serial":"FXLH2015150025","site_id":"4ac1dcf4-9d8b-7211-65c4-057819f0862b","type":"ap"}]`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsInventoryTestAddOrgInventory tests the behavior of the OrgsInventory
func TestOrgsInventoryTestAddOrgInventory(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	body := []string{"6JG8E-PTFV2-A9Z2N", "DVH4V-SNMSZ-PDXBR"}
	apiResponse, err := orgsInventory.AddOrgInventory(ctx, orgId, body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"added":["6JG8E-PTFV2-A9Z2N"],"duplicated":["DVH4V-SNMSZ-PDXBR"],"error":["PO1025335ohoh"],"inventory_added":[{"mac":"5c5b35000018","magic":"6JG8EPTFV2A9Z2N","model":"AP41","serial":"FXLH2015150025","type":"ap"}],"inventory_duplicated":[{"mac":"5c5b35000012","magic":"DVH4VSNMSZPDXBR","model":"AP41","serial":"FXLH2015150027","type":"ap"}],"reason":["belongs to another org ('e2f543f7-d6e1-409f-a565-e77a1f098d3b' (other) != '0de5d6fc-219a-414d-a840-67d6b919ad8f' (you))"]}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsInventoryTestAddOrgInventory1 tests the behavior of the OrgsInventory
func TestOrgsInventoryTestAddOrgInventory1(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	body := []string{"6JG8E-PTFV2-A9Z2N", "DVH4V-SNMSZ-PDXBR"}
	apiResponse, err := orgsInventory.AddOrgInventory(ctx, orgId, body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"added":["6JG8E-PTFV2-A9Z2N"],"duplicated":["DVH4V-SNMSZ-PDXBR"],"error":["PO1025335ohoh"],"inventory_added":[{"mac":"5c5b35000018","magic":"6JG8EPTFV2A9Z2N","model":"AP41","serial":"FXLH2015150025","type":"ap"}],"inventory_duplicated":[{"mac":"5c5b35000012","magic":"DVH4VSNMSZPDXBR","model":"AP41","serial":"FXLH2015150027","type":"ap"}],"reason":["belongs to another org ('e2f543f7-d6e1-409f-a565-e77a1f098d3b' (other) != '0de5d6fc-219a-414d-a840-67d6b919ad8f' (you))"]}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsInventoryTestUpdateOrgInventoryAssignment tests the behavior of the OrgsInventory
func TestOrgsInventoryTestUpdateOrgInventoryAssignment(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	var body models.InventoryUpdate
	errBody := json.Unmarshal([]byte(`{"disable_auto_config":false,"macs":["5c5b350e0001"],"no_reassign":false,"op":"assign","site_id":"4ac1dcf4-9d8b-7211-65c4-057819f0862b"}`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	apiResponse, err := orgsInventory.UpdateOrgInventoryAssignment(ctx, orgId, &body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"error":[],"op":"assign","reason":[],"success":["5c5b350e0001"]}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsInventoryTestUpdateOrgInventoryAssignment1 tests the behavior of the OrgsInventory
func TestOrgsInventoryTestUpdateOrgInventoryAssignment1(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	var body models.InventoryUpdate
	errBody := json.Unmarshal([]byte(`{"disable_auto_config":false,"macs":["5c5b350e0001"],"no_reassign":false,"op":"assign","site_id":"4ac1dcf4-9d8b-7211-65c4-057819f0862b"}`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	apiResponse, err := orgsInventory.UpdateOrgInventoryAssignment(ctx, orgId, &body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"error":[],"op":"assign","reason":[],"success":["5c5b350e0001"]}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsInventoryTestCountOrgInventory tests the behavior of the OrgsInventory
func TestOrgsInventoryTestCountOrgInventory(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	distinct := models.InventoryCountDistinctEnum("model")
	mType := models.DeviceTypeDefaultApEnum("ap")

	model := "AP45,BT11"

	limit := int(100)
	apiResponse, err := orgsInventory.CountOrgInventory(ctx, orgId, &distinct, &mType, nil, &model, nil, nil, &limit)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"distinct":"string","end":0,"limit":0,"results":[{"count":0,"property":"string"}],"start":0,"total":0}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsInventoryTestCountOrgInventory1 tests the behavior of the OrgsInventory
func TestOrgsInventoryTestCountOrgInventory1(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	distinct := models.InventoryCountDistinctEnum("model")
	mType := models.DeviceTypeDefaultApEnum("ap")

	model := "AP45,BT11"

	limit := int(100)
	apiResponse, err := orgsInventory.CountOrgInventory(ctx, orgId, &distinct, &mType, nil, &model, nil, nil, &limit)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"distinct":"string","end":0,"limit":0,"results":[{"count":0,"property":"string"}],"start":0,"total":0}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsInventoryTestCreateOrgGatewayHaCluster tests the behavior of the OrgsInventory
func TestOrgsInventoryTestCreateOrgGatewayHaCluster(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	var body models.HaClusterConfig
	errBody := json.Unmarshal([]byte(`{"disable_auto_config":true,"mist_configured":true,"nodes":[{"mac":"aff827549235"},{"mac":"8396cd006c8c"}],"site_id":"4ac1dcf4-9d8b-7211-65c4-057819f0862b"}`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	resp, err := orgsInventory.CreateOrgGatewayHaCluster(ctx, orgId, &body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, resp.StatusCode, 200)
}

// TestOrgsInventoryTestDeleteOrgGatewayHaCluster tests the behavior of the OrgsInventory
func TestOrgsInventoryTestDeleteOrgGatewayHaCluster(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}

	resp, err := orgsInventory.DeleteOrgGatewayHaCluster(ctx, orgId, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, resp.StatusCode, 200)
}

// TestOrgsInventoryTestReevaluateOrgAutoAssignment tests the behavior of the OrgsInventory
func TestOrgsInventoryTestReevaluateOrgAutoAssignment(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	resp, err := orgsInventory.ReevaluateOrgAutoAssignment(ctx, orgId)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, resp.StatusCode, 200)
}

// TestOrgsInventoryTestReplaceOrgDevices tests the behavior of the OrgsInventory
func TestOrgsInventoryTestReplaceOrgDevices(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	var body models.ReplaceDevice
	errBody := json.Unmarshal([]byte(`{"discard":[],"inventory_mac":"5c5b35000301","mac":"5c5b35000101","site_id":"4ac1dcf4-9d8b-7211-65c4-057819f0862b"}`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	apiResponse, err := orgsInventory.ReplaceOrgDevices(ctx, orgId, &body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"error":[],"op":"assign","reason":[],"success":["5c5b350e0001"]}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsInventoryTestReplaceOrgDevices1 tests the behavior of the OrgsInventory
func TestOrgsInventoryTestReplaceOrgDevices1(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	var body models.ReplaceDevice
	errBody := json.Unmarshal([]byte(`{"discard":[],"inventory_mac":"5c5b35000301","mac":"5c5b35000101","site_id":"4ac1dcf4-9d8b-7211-65c4-057819f0862b"}`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	apiResponse, err := orgsInventory.ReplaceOrgDevices(ctx, orgId, &body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"error":[],"op":"assign","reason":[],"success":["5c5b350e0001"]}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsInventoryTestSearchOrgInventory tests the behavior of the OrgsInventory
func TestOrgsInventoryTestSearchOrgInventory(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	mType := models.DeviceTypeDefaultApEnum("ap")
	mac := "5c5b350e0001,*5b35*"
	vcMac := "5c5b53010101,5c5b53020202"
	masterMac := "5c5b53010101,5c5b53020202"
	model := "AP43,AP4*"
	name := "name-a,name-b"

	serial := "AB123CD,*123*"
	magic := "WVTFBLTNPXD23H2"
	master := "true"
	sku := "EX2300-F-12P,*2300*"
	version := "21.2R3-S3.5,*2R3*"
	status := "connected,disconnected"

	modifiedAfter := int(1733522845)
	disconnectedBefore := int(1781519042)
	limit := int(100)
	sort := "timestamp"

	apiResponse, err := orgsInventory.SearchOrgInventory(ctx, orgId, &mType, &mac, &vcMac, &masterMac, &model, &name, nil, &serial, &magic, &master, &sku, &version, &status, nil, &modifiedAfter, &disconnectedBefore, &limit, &sort, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"limit":1000,"results":[{"last_disconnected":1616109044,"last_name_change":1784007045.409,"mac":"f01c2df166e0","magic":"WVTFBLTNPXD23H2","master":true,"members":[{"mac":"f01c2df166e0","model":"EX4300-48P","serial":"PD3714460200"}],"model":"EX4300-48P","name":"mist-wa-ex4300-VC","org_id":"9b853544-51e4-45fb-81ac-a442e4a111d0","serial":"PD3714460200","site_id":"01dc141d-b6af-4baa-b00f-0e31ef954c4f","sku":"EX4300-48P","status":"disconnected","timestamp":1616108044,"type":"switch","vc_mac":"f01c2df166e0","version":"21.4R3.5"}],"total":1}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsInventoryTestSearchOrgInventory1 tests the behavior of the OrgsInventory
func TestOrgsInventoryTestSearchOrgInventory1(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	mType := models.DeviceTypeDefaultApEnum("ap")
	mac := "5c5b350e0001,*5b35*"
	vcMac := "5c5b53010101,5c5b53020202"
	masterMac := "5c5b53010101,5c5b53020202"
	model := "AP43,AP4*"
	name := "name-a,name-b"

	serial := "AB123CD,*123*"
	magic := "WVTFBLTNPXD23H2"
	master := "true"
	sku := "EX2300-F-12P,*2300*"
	version := "21.2R3-S3.5,*2R3*"
	status := "connected,disconnected"

	modifiedAfter := int(1733522845)
	disconnectedBefore := int(1781519042)
	limit := int(100)
	sort := "timestamp"

	apiResponse, err := orgsInventory.SearchOrgInventory(ctx, orgId, &mType, &mac, &vcMac, &masterMac, &model, &name, nil, &serial, &magic, &master, &sku, &version, &status, nil, &modifiedAfter, &disconnectedBefore, &limit, &sort, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"limit":1000,"results":[{"last_disconnected":1616109044,"last_name_change":1784007045.409,"mac":"f01c2df166e0","magic":"WVTFBLTNPXD23H2","master":true,"members":[{"mac":"f01c2df166e0","model":"EX4300-48P","serial":"PD3714460200"}],"model":"EX4300-48P","name":"mist-wa-ex4300-VC","org_id":"9b853544-51e4-45fb-81ac-a442e4a111d0","serial":"PD3714460200","site_id":"01dc141d-b6af-4baa-b00f-0e31ef954c4f","sku":"EX4300-48P","status":"disconnected","timestamp":1616108044,"type":"switch","vc_mac":"f01c2df166e0","version":"21.4R3.5"}],"total":1}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsInventoryTestUpdateOrgInventoryModel tests the behavior of the OrgsInventory
func TestOrgsInventoryTestUpdateOrgInventoryModel(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	var body []models.InventoryUpdateModel
	errBody := json.Unmarshal([]byte(`[{"mac":"aff827549235","model":"MX304"},{"mac":"8396cd006c8c","model":"PTX10004"}]`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	apiResponse, err := orgsInventory.UpdateOrgInventoryModel(ctx, orgId, body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"error":["8396cd006c8c"],"reason":["invalid model for JNP10004-CHAS"],"success":["aff827549235"]}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsInventoryTestUpdateOrgInventoryModel1 tests the behavior of the OrgsInventory
func TestOrgsInventoryTestUpdateOrgInventoryModel1(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	var body []models.InventoryUpdateModel
	errBody := json.Unmarshal([]byte(`[{"mac":"aff827549235","model":"MX304"},{"mac":"8396cd006c8c","model":"PTX10004"}]`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	apiResponse, err := orgsInventory.UpdateOrgInventoryModel(ctx, orgId, body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"error":["8396cd006c8c"],"reason":["invalid model for JNP10004-CHAS"],"success":["aff827549235"]}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}
