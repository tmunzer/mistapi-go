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

// TestOrgsZonePoliciesTestListOrgZonePolicies tests the behavior of the OrgsZonePolicies
func TestOrgsZonePoliciesTestListOrgZonePolicies(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	limit := int(100)
	page := int(1)
	apiResponse, err := orgsZonePolicies.ListOrgZonePolicies(ctx, orgId, &limit, &page)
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

// TestOrgsZonePoliciesTestListOrgZonePolicies1 tests the behavior of the OrgsZonePolicies
func TestOrgsZonePoliciesTestListOrgZonePolicies1(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	limit := int(100)
	page := int(1)
	apiResponse, err := orgsZonePolicies.ListOrgZonePolicies(ctx, orgId, &limit, &page)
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

// TestOrgsZonePoliciesTestCreateOrgZonePolicy tests the behavior of the OrgsZonePolicies
func TestOrgsZonePoliciesTestCreateOrgZonePolicy(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	var body models.Zonepolicy
	errBody := json.Unmarshal([]byte(`{"action":"allow","from_zones":["wan1","wan2"],"name":"DC-APPs","services":["dc-apps"],"tenants":["pos.store","camera.store"],"to_zones":["vpn_OrgOverlay"]}`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	apiResponse, err := orgsZonePolicies.CreateOrgZonePolicy(ctx, orgId, &body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"action":"allow","created_time":1656353525,"from_zones":["wan1","wan2"],"id":"a045ea40-ccd0-4660-8f35-0305fae26e9c","modified_time":1656353525,"name":"DC-APPs","org_id":"b069b358-4c97-5319-1f8c-7c5ca64d6ab1","services":["dc-apps"],"tenants":["pos.store","camera.store"],"to_zones":["vpn_OrgOverlay"]}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsZonePoliciesTestCreateOrgZonePolicy1 tests the behavior of the OrgsZonePolicies
func TestOrgsZonePoliciesTestCreateOrgZonePolicy1(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	var body models.Zonepolicy
	errBody := json.Unmarshal([]byte(`{"action":"allow","from_zones":["wan1","wan2"],"name":"DC-APPs","services":["dc-apps"],"tenants":["pos.store","camera.store"],"to_zones":["vpn_OrgOverlay"]}`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	apiResponse, err := orgsZonePolicies.CreateOrgZonePolicy(ctx, orgId, &body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"action":"allow","created_time":1656353525,"from_zones":["wan1","wan2"],"id":"a045ea40-ccd0-4660-8f35-0305fae26e9c","modified_time":1656353525,"name":"DC-APPs","org_id":"b069b358-4c97-5319-1f8c-7c5ca64d6ab1","services":["dc-apps"],"tenants":["pos.store","camera.store"],"to_zones":["vpn_OrgOverlay"]}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsZonePoliciesTestDeleteOrgZonePolicy tests the behavior of the OrgsZonePolicies
func TestOrgsZonePoliciesTestDeleteOrgZonePolicy(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	zonepolicyId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	resp, err := orgsZonePolicies.DeleteOrgZonePolicy(ctx, orgId, zonepolicyId)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, resp.StatusCode, 200)
}

// TestOrgsZonePoliciesTestGetOrgZonePolicy tests the behavior of the OrgsZonePolicies
func TestOrgsZonePoliciesTestGetOrgZonePolicy(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	zonepolicyId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	apiResponse, err := orgsZonePolicies.GetOrgZonePolicy(ctx, orgId, zonepolicyId)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"action":"allow","created_time":1656353525,"from_zones":["wan1","wan2"],"id":"a045ea40-ccd0-4660-8f35-0305fae26e9c","modified_time":1656353525,"name":"DC-APPs","org_id":"b069b358-4c97-5319-1f8c-7c5ca64d6ab1","services":["dc-apps"],"tenants":["pos.store","camera.store"],"to_zones":["vpn_OrgOverlay"]}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsZonePoliciesTestGetOrgZonePolicy1 tests the behavior of the OrgsZonePolicies
func TestOrgsZonePoliciesTestGetOrgZonePolicy1(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	zonepolicyId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	apiResponse, err := orgsZonePolicies.GetOrgZonePolicy(ctx, orgId, zonepolicyId)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"action":"allow","created_time":1656353525,"from_zones":["wan1","wan2"],"id":"a045ea40-ccd0-4660-8f35-0305fae26e9c","modified_time":1656353525,"name":"DC-APPs","org_id":"b069b358-4c97-5319-1f8c-7c5ca64d6ab1","services":["dc-apps"],"tenants":["pos.store","camera.store"],"to_zones":["vpn_OrgOverlay"]}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsZonePoliciesTestUpdateOrgZonePolicy tests the behavior of the OrgsZonePolicies
func TestOrgsZonePoliciesTestUpdateOrgZonePolicy(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	zonepolicyId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	var body models.Zonepolicy
	errBody := json.Unmarshal([]byte(`{"action":"deny","from_zones":["wan1"],"name":"DC-APPs","services":["dc-apps"],"to_zones":["vpn_OrgOverlay"]}`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	apiResponse, err := orgsZonePolicies.UpdateOrgZonePolicy(ctx, orgId, zonepolicyId, &body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"action":"allow","created_time":1656353525,"from_zones":["wan1","wan2"],"id":"a045ea40-ccd0-4660-8f35-0305fae26e9c","modified_time":1656353525,"name":"DC-APPs","org_id":"b069b358-4c97-5319-1f8c-7c5ca64d6ab1","services":["dc-apps"],"tenants":["pos.store","camera.store"],"to_zones":["vpn_OrgOverlay"]}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsZonePoliciesTestUpdateOrgZonePolicy1 tests the behavior of the OrgsZonePolicies
func TestOrgsZonePoliciesTestUpdateOrgZonePolicy1(t *testing.T) {
	ctx := context.Background()
	orgId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	zonepolicyId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	var body models.Zonepolicy
	errBody := json.Unmarshal([]byte(`{"action":"deny","from_zones":["wan1"],"name":"DC-APPs","services":["dc-apps"],"to_zones":["vpn_OrgOverlay"]}`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	apiResponse, err := orgsZonePolicies.UpdateOrgZonePolicy(ctx, orgId, zonepolicyId, &body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"action":"allow","created_time":1656353525,"from_zones":["wan1","wan2"],"id":"a045ea40-ccd0-4660-8f35-0305fae26e9c","modified_time":1656353525,"name":"DC-APPs","org_id":"b069b358-4c97-5319-1f8c-7c5ca64d6ab1","services":["dc-apps"],"tenants":["pos.store","camera.store"],"to_zones":["vpn_OrgOverlay"]}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}
