// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package mistapi

import (
	"context"
	"github.com/apimatic/go-core-runtime/testHelper"
	"github.com/google/uuid"
	"testing"
)

// TestSitesZonePoliciesTestListSiteZonePoliciesDerived tests the behavior of the SitesZonePolicies
func TestSitesZonePoliciesTestListSiteZonePoliciesDerived(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	resolve := bool(false)
	apiResponse, err := sitesZonePolicies.ListSiteZonePoliciesDerived(ctx, siteId, &resolve)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `[{"action":"allow","created_time":1656353525,"from_zones":["wan1","wan2"],"id":"a045ea40-ccd0-4660-8f35-0305fae26e9c","modified_time":1656353525,"name":"DC-APPs","org_id":"b069b358-4c97-5319-1f8c-7c5ca64d6ab1","services":["dc-apps"],"tenants":["pos.store","camera.store"],"to_zones":["vpn_OrgOverlay"]}]`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestSitesZonePoliciesTestListSiteZonePoliciesDerived1 tests the behavior of the SitesZonePolicies
func TestSitesZonePoliciesTestListSiteZonePoliciesDerived1(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	resolve := bool(false)
	apiResponse, err := sitesZonePolicies.ListSiteZonePoliciesDerived(ctx, siteId, &resolve)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `[{"action":"allow","created_time":1656353525,"from_zones":["wan1","wan2"],"id":"a045ea40-ccd0-4660-8f35-0305fae26e9c","modified_time":1656353525,"name":"DC-APPs","org_id":"b069b358-4c97-5319-1f8c-7c5ca64d6ab1","services":["dc-apps"],"tenants":["pos.store","camera.store"],"to_zones":["vpn_OrgOverlay"]}]`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}
