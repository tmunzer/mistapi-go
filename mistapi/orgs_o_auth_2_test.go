// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package mistapi

import (
	"context"
	"encoding/json"
	"github.com/apimatic/go-core-runtime/testHelper"
	"github.com/tmunzer/mistapi-go/mistapi/models"
	"testing"
)

// TestOrgsOAuth2TestExchangeOauthToken tests the behavior of the OrgsOAuth2
func TestOrgsOAuth2TestExchangeOauthToken(t *testing.T) {
	ctx := context.Background()
	var body models.OauthTokenRequest
	errBody := json.Unmarshal([]byte(`{"client_id":"bc411cd9-0d1b-4713-94df-eee8617758ed.7cc917df-630a-1508-1889-e18028052dde","code":"7d1b2f4e9a","code_verifier":"dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk","grant_type":"authorization_code","redirect_uri":"http://127.0.0.1:3000/callback"}`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	apiResponse, err := orgsOAuth2.ExchangeOauthToken(ctx, &body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"access_token":"eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJleGFtcGxlIn0.c2lnbmF0dXJl","expires_in":3600,"refresh_token":"2c1f7a4e9b8d4f0a9e6d","scope":"custom-ServiceNow Integration","token_type":"bearer"}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}

// TestOrgsOAuth2TestExchangeOauthToken1 tests the behavior of the OrgsOAuth2
func TestOrgsOAuth2TestExchangeOauthToken1(t *testing.T) {
	ctx := context.Background()
	var body models.OauthTokenRequest
	errBody := json.Unmarshal([]byte(`{"client_id":"bc411cd9-0d1b-4713-94df-eee8617758ed.7cc917df-630a-1508-1889-e18028052dde","code":"7d1b2f4e9a","code_verifier":"dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk","grant_type":"authorization_code","redirect_uri":"http://127.0.0.1:3000/callback"}`), &body)
	if errBody != nil {
		t.Errorf("Cannot parse the model object.")
	}
	apiResponse, err := orgsOAuth2.ExchangeOauthToken(ctx, &body)
	if err != nil {
		t.Errorf("Endpoint call failed: %v", err)
	}
	testHelper.CheckResponseStatusCode(t, apiResponse.Response.StatusCode, 200)
	expectedHeaders := []testHelper.TestHeader{
		testHelper.NewTestHeader(true, "Content-Type", "application/vnd.api+json"),
	}
	testHelper.CheckResponseHeaders(t, apiResponse.Response.Header, expectedHeaders, true)
	expected := `{"access_token":"eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJleGFtcGxlIn0.c2lnbmF0dXJl","expires_in":3600,"refresh_token":"2c1f7a4e9b8d4f0a9e6d","scope":"custom-ServiceNow Integration","token_type":"bearer"}`
	testHelper.KeysBodyMatcher(t, expected, apiResponse.Response.Body, false, false)
}
