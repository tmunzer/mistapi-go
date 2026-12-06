// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package mistapi

import (
	"context"
	"github.com/apimatic/go-core-runtime/testHelper"
	"github.com/google/uuid"
	"testing"
)

// TestOrgsSiteTemplatesTestListOrgSiteTemplates tests the behavior of the OrgsSiteTemplates
func TestOrgsSiteTemplatesTestListOrgSiteTemplates(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	limit := int(100)
	page := int(1)
	apiResponse, err := orgsSiteTemplates.ListOrgSiteTemplates(ctx, orgId, &limit, &page)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `[{"auto_upgrade":{"day_of_week":"mon","enabled":true,"time_of_day":"string","version":"string"},"name":"string","vars":{"SSID_STR":"string","VLAN_ID":"string"}}]`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsSiteTemplatesTestListOrgSiteTemplates1 tests the behavior of the OrgsSiteTemplates
func TestOrgsSiteTemplatesTestListOrgSiteTemplates1(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	limit := int(100)
	page := int(1)
	apiResponse, err := orgsSiteTemplates.ListOrgSiteTemplates(ctx, orgId, &limit, &page)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `[{"auto_upgrade":{"day_of_week":"mon","enabled":true,"time_of_day":"string","version":"string"},"name":"string","vars":{"SSID_STR":"string","VLAN_ID":"string"}}]`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsSiteTemplatesTestCreateOrgSiteTemplate tests the behavior of the OrgsSiteTemplates
func TestOrgsSiteTemplatesTestCreateOrgSiteTemplate(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}

	apiResponse, err := orgsSiteTemplates.CreateOrgSiteTemplate(ctx, orgId, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"alarmtemplate_id":"684dfc5c-fe77-2290-eb1d-ef3d677fe168","aptemplate_id":"16bdf952-ade2-4491-80b0-85ce506c760b","auto_upgrade":{"day_of_week":"mon","enabled":true,"time_of_day":"string","version":"string"},"gatewaytemplate_id":"6f9b2e75-9b2f-b5ae-81e3-e14c76f1a90f","name":"string","networktemplate_id":"12ae9bd2-e0ab-107b-72e8-a7a005565ec2","rftemplate_id":"bb8a9017-1e36-5d6c-6f2b-551abe8a76a2","routertemplate_id":"1e214f6a-9e33-4e2b-8f1a-4b7c0d9a2c11","secpolicy_id":"3bcd0beb-5d0a-4cbd-92c1-14aea91e98ef","sitegroup_ids":["581328b6-e382-f54e-c9dc-999983183a34","f57096b9-0c2f-4df6-c77b-ae6ae87a3d43"],"vars":{"SSID_STR":"string","VLAN_ID":"string"}}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsSiteTemplatesTestCreateOrgSiteTemplate1 tests the behavior of the OrgsSiteTemplates
func TestOrgsSiteTemplatesTestCreateOrgSiteTemplate1(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}

	apiResponse, err := orgsSiteTemplates.CreateOrgSiteTemplate(ctx, orgId, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"alarmtemplate_id":"684dfc5c-fe77-2290-eb1d-ef3d677fe168","aptemplate_id":"16bdf952-ade2-4491-80b0-85ce506c760b","auto_upgrade":{"day_of_week":"mon","enabled":true,"time_of_day":"string","version":"string"},"gatewaytemplate_id":"6f9b2e75-9b2f-b5ae-81e3-e14c76f1a90f","name":"string","networktemplate_id":"12ae9bd2-e0ab-107b-72e8-a7a005565ec2","rftemplate_id":"bb8a9017-1e36-5d6c-6f2b-551abe8a76a2","routertemplate_id":"1e214f6a-9e33-4e2b-8f1a-4b7c0d9a2c11","secpolicy_id":"3bcd0beb-5d0a-4cbd-92c1-14aea91e98ef","sitegroup_ids":["581328b6-e382-f54e-c9dc-999983183a34","f57096b9-0c2f-4df6-c77b-ae6ae87a3d43"],"vars":{"SSID_STR":"string","VLAN_ID":"string"}}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsSiteTemplatesTestDeleteOrgSiteTemplate tests the behavior of the OrgsSiteTemplates
func TestOrgsSiteTemplatesTestDeleteOrgSiteTemplate(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	sitetemplateId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	resp, err := orgsSiteTemplates.DeleteOrgSiteTemplate(ctx, orgId, sitetemplateId)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, resp.StatusCode, 200)
}

// TestOrgsSiteTemplatesTestGetOrgSiteTemplate tests the behavior of the OrgsSiteTemplates
func TestOrgsSiteTemplatesTestGetOrgSiteTemplate(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	sitetemplateId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	apiResponse, err := orgsSiteTemplates.GetOrgSiteTemplate(ctx, orgId, sitetemplateId)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"alarmtemplate_id":"684dfc5c-fe77-2290-eb1d-ef3d677fe168","aptemplate_id":"16bdf952-ade2-4491-80b0-85ce506c760b","auto_upgrade":{"day_of_week":"mon","enabled":true,"time_of_day":"string","version":"string"},"gatewaytemplate_id":"6f9b2e75-9b2f-b5ae-81e3-e14c76f1a90f","name":"string","networktemplate_id":"12ae9bd2-e0ab-107b-72e8-a7a005565ec2","rftemplate_id":"bb8a9017-1e36-5d6c-6f2b-551abe8a76a2","routertemplate_id":"1e214f6a-9e33-4e2b-8f1a-4b7c0d9a2c11","secpolicy_id":"3bcd0beb-5d0a-4cbd-92c1-14aea91e98ef","sitegroup_ids":["581328b6-e382-f54e-c9dc-999983183a34","f57096b9-0c2f-4df6-c77b-ae6ae87a3d43"],"vars":{"SSID_STR":"string","VLAN_ID":"string"}}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsSiteTemplatesTestGetOrgSiteTemplate1 tests the behavior of the OrgsSiteTemplates
func TestOrgsSiteTemplatesTestGetOrgSiteTemplate1(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	sitetemplateId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	apiResponse, err := orgsSiteTemplates.GetOrgSiteTemplate(ctx, orgId, sitetemplateId)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"alarmtemplate_id":"684dfc5c-fe77-2290-eb1d-ef3d677fe168","aptemplate_id":"16bdf952-ade2-4491-80b0-85ce506c760b","auto_upgrade":{"day_of_week":"mon","enabled":true,"time_of_day":"string","version":"string"},"gatewaytemplate_id":"6f9b2e75-9b2f-b5ae-81e3-e14c76f1a90f","name":"string","networktemplate_id":"12ae9bd2-e0ab-107b-72e8-a7a005565ec2","rftemplate_id":"bb8a9017-1e36-5d6c-6f2b-551abe8a76a2","routertemplate_id":"1e214f6a-9e33-4e2b-8f1a-4b7c0d9a2c11","secpolicy_id":"3bcd0beb-5d0a-4cbd-92c1-14aea91e98ef","sitegroup_ids":["581328b6-e382-f54e-c9dc-999983183a34","f57096b9-0c2f-4df6-c77b-ae6ae87a3d43"],"vars":{"SSID_STR":"string","VLAN_ID":"string"}}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsSiteTemplatesTestUpdateOrgSiteTemplate tests the behavior of the OrgsSiteTemplates
func TestOrgsSiteTemplatesTestUpdateOrgSiteTemplate(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	sitetemplateId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}

	apiResponse, err := orgsSiteTemplates.UpdateOrgSiteTemplate(ctx, orgId, sitetemplateId, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"alarmtemplate_id":"684dfc5c-fe77-2290-eb1d-ef3d677fe168","aptemplate_id":"16bdf952-ade2-4491-80b0-85ce506c760b","auto_upgrade":{"day_of_week":"mon","enabled":true,"time_of_day":"string","version":"string"},"gatewaytemplate_id":"6f9b2e75-9b2f-b5ae-81e3-e14c76f1a90f","name":"string","networktemplate_id":"12ae9bd2-e0ab-107b-72e8-a7a005565ec2","rftemplate_id":"bb8a9017-1e36-5d6c-6f2b-551abe8a76a2","routertemplate_id":"1e214f6a-9e33-4e2b-8f1a-4b7c0d9a2c11","secpolicy_id":"3bcd0beb-5d0a-4cbd-92c1-14aea91e98ef","sitegroup_ids":["581328b6-e382-f54e-c9dc-999983183a34","f57096b9-0c2f-4df6-c77b-ae6ae87a3d43"],"vars":{"SSID_STR":"string","VLAN_ID":"string"}}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsSiteTemplatesTestUpdateOrgSiteTemplate1 tests the behavior of the OrgsSiteTemplates
func TestOrgsSiteTemplatesTestUpdateOrgSiteTemplate1(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	sitetemplateId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}

	apiResponse, err := orgsSiteTemplates.UpdateOrgSiteTemplate(ctx, orgId, sitetemplateId, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"alarmtemplate_id":"684dfc5c-fe77-2290-eb1d-ef3d677fe168","aptemplate_id":"16bdf952-ade2-4491-80b0-85ce506c760b","auto_upgrade":{"day_of_week":"mon","enabled":true,"time_of_day":"string","version":"string"},"gatewaytemplate_id":"6f9b2e75-9b2f-b5ae-81e3-e14c76f1a90f","name":"string","networktemplate_id":"12ae9bd2-e0ab-107b-72e8-a7a005565ec2","rftemplate_id":"bb8a9017-1e36-5d6c-6f2b-551abe8a76a2","routertemplate_id":"1e214f6a-9e33-4e2b-8f1a-4b7c0d9a2c11","secpolicy_id":"3bcd0beb-5d0a-4cbd-92c1-14aea91e98ef","sitegroup_ids":["581328b6-e382-f54e-c9dc-999983183a34","f57096b9-0c2f-4df6-c77b-ae6ae87a3d43"],"vars":{"SSID_STR":"string","VLAN_ID":"string"}}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}
