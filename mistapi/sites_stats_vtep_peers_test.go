// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package mistapi

import (
	"context"
	"github.com/apimatic/go-core-runtime/testHelper"
	"github.com/google/uuid"
	"github.com/tmunzer/mistapi-go/mistapi/models"
	"testing"
)

// TestSitesStatsVTEPPeersTestCountSiteVtepStats tests the behavior of the SitesStatsVTEPPeers
func TestSitesStatsVTEPPeersTestCountSiteVtepStats(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	distinct := models.VtepPeerStatsCountDistinctEnum("mac")

	duration := "1d"
	limit := int(100)
	apiResponse, err := sitesStatsVtepPeers.CountSiteVtepStats(ctx, siteId, &distinct, nil, nil, &duration, &limit)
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

// TestSitesStatsVTEPPeersTestCountSiteVtepStats1 tests the behavior of the SitesStatsVTEPPeers
func TestSitesStatsVTEPPeersTestCountSiteVtepStats1(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	distinct := models.VtepPeerStatsCountDistinctEnum("mac")

	duration := "1d"
	limit := int(100)
	apiResponse, err := sitesStatsVtepPeers.CountSiteVtepStats(ctx, siteId, &distinct, nil, nil, &duration, &limit)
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

// TestSitesStatsVTEPPeersTestSearchSiteVtepStats tests the behavior of the SitesStatsVTEPPeers
func TestSitesStatsVTEPPeersTestSearchSiteVtepStats(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	mac := "5c5b53010101,5c5b53020202"
	ip := "15.8.3.1"
	peerIp := "15.8.3.5"
	peerMac := "020001e53153"
	limit := int(100)

	duration := "1d"
	sort := "timestamp"

	apiResponse, err := sitesStatsVtepPeers.SearchSiteVtepStats(ctx, siteId, &mac, &ip, &peerIp, &peerMac, &limit, nil, nil, &duration, &sort, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"end":1619518989.4989712,"limit":10,"results":[{"ip":"15.8.3.1","mac":"020001c04668","org_id":"0c160b7f-1027-4cd1-923b-744534c4b070","peer_ip":"15.8.3.5","peer_mac":"020001e53153","rx_bytes":633660,"rx_pkts":63366,"site_id":"725a8d34-a126-4f2c-b990-d1219421cb75","timestamp":1666251056.07,"tx_bytes":17350,"tx_pkts":1735}],"start":1619518689.4989705,"total":1}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestSitesStatsVTEPPeersTestSearchSiteVtepStats1 tests the behavior of the SitesStatsVTEPPeers
func TestSitesStatsVTEPPeersTestSearchSiteVtepStats1(t *testing.T) {
	ctx := context.Background()
	siteId, errUUID := uuid.Parse("000000ab-00ab-00ab-00ab-0000000000ab")
	if errUUID != nil {
		t.Error(errUUID)
	}
	mac := "5c5b53010101,5c5b53020202"
	ip := "15.8.3.1"
	peerIp := "15.8.3.5"
	peerMac := "020001e53153"
	limit := int(100)

	duration := "1d"
	sort := "timestamp"

	apiResponse, err := sitesStatsVtepPeers.SearchSiteVtepStats(ctx, siteId, &mac, &ip, &peerIp, &peerMac, &limit, nil, nil, &duration, &sort, nil)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"end":1619518989.4989712,"limit":10,"results":[{"ip":"15.8.3.1","mac":"020001c04668","org_id":"0c160b7f-1027-4cd1-923b-744534c4b070","peer_ip":"15.8.3.5","peer_mac":"020001e53153","rx_bytes":633660,"rx_pkts":63366,"site_id":"725a8d34-a126-4f2c-b990-d1219421cb75","timestamp":1666251056.07,"tx_bytes":17350,"tx_pkts":1735}],"start":1619518689.4989705,"total":1}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}
