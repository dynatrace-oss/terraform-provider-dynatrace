/**
* @license
* Copyright 2026 Dynatrace LLC
*
* Licensed under the Apache License, Version 2.0 (the "License");
* you may not use this file except in compliance with the License.
* You may obtain a copy of the License at
*
*     http://www.apache.org/licenses/LICENSE-2.0
*
* Unless required by applicable law or agreed to in writing, software
* distributed under the License is distributed on an "AS IS" BASIS,
* WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
* See the License for the specific language governing permissions and
* limitations under the License.
 */

package locations_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	coreapi "github.com/dynatrace/dynatrace-configuration-as-code-core/api"
	"github.com/dynatrace/dynatrace-configuration-as-code-core/clients/synthetic"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/datasources/syntheticv2/locations"
	testing2 "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/testing"
)

const privateLocationJSON = `{
	"id": "SYNTHETIC_LOCATION-0000000000000001",
	"type": "PRIVATE",
	"name": "Linz Location",
	"autoUpdateChromium": true,
	"availabilityLocationOutage": true,
	"availabilityNodeOutage": true,
	"availabilityNotificationsEnabled": true,
	"browserExecutionSupported": true,
	"city": "Linz",
	"countryCode": "AT",
	"countryName": "Austria",
	"deploymentType": "KUBERNETES",
	"fipsMode": "ENABLED",
	"geoLocationId": "GEOLOCATION-0000000000000001",
	"latitude": 48.306351,
	"longitude": 14.287399,
	"locationNodeOutageDelayInMinutes": 5,
	"maxActiveGateCount": 5,
	"minActiveGateCount": 2,
	"namExecutionSupported": true,
	"nodeNames": {"93302281": "node-a"},
	"nodeSize": "S",
	"nodes": ["93302281"],
	"regionCode": "4",
	"regionName": "Upper Austria",
	"status": "ENABLED",
	"useNewKubernetesVersion": true
}`

const publicLocationJSON = `{
	"id": "SYNTHETIC_LOCATION-0000000000000002",
	"type": "PUBLIC",
	"name": "Amazon US East",
	"browserType": "Chrome",
	"browserVersion": "69.0.3497.81",
	"capabilities": ["BROWSER", "HTTP"],
	"city": "Amazon US East (N. Virginia)",
	"cloudPlatform": "AMAZON_EC2",
	"countryCode": "US",
	"countryName": "United States",
	"geoLocationId": "GEOLOCATION-0000000000000002",
	"ips": ["134.189.153.97", "134.189.153.98"],
	"latitude": 39.0436,
	"longitude": -77.4875,
	"regionCode": "VA",
	"regionName": "Virginia",
	"stage": "GA",
	"status": "ENABLED"
}`

// newMockClient returns a client listing the given summaries and returning the given details by ID; the IDs requested via GET are recorded in gotIDs.
func newMockClient(summaries []string, details map[string]string, gotOpts *synthetic.ListLocationsOptions, gotIDs *[]string) *testing2.MockSyntheticLocationsClient {
	return &testing2.MockSyntheticLocationsClient{
		ListLocationsFn: func(_ context.Context, opts synthetic.ListLocationsOptions) (coreapi.ListResponse, error) {
			if gotOpts != nil {
				*gotOpts = opts
			}
			response := coreapi.ListResponse{}
			for _, summary := range summaries {
				response.Objects = append(response.Objects, []byte(summary))
			}
			return response, nil
		},
		GetLocationFn: func(_ context.Context, id string) (coreapi.Response, error) {
			if gotIDs != nil {
				*gotIDs = append(*gotIDs, id)
			}
			detail, ok := details[id]
			if !ok {
				return coreapi.Response{}, coreapi.APIError{StatusCode: http.StatusNotFound}
			}
			return coreapi.Response{StatusCode: http.StatusOK, Data: []byte(detail)}, nil
		},
	}
}

func summary(id, name string) string {
	return fmt.Sprintf(`{"id": %q, "name": %q, "geoLocationId": "GEOLOCATION-X", "nodes": []}`, id, name)
}

var allDetails = map[string]string{
	"SYNTHETIC_LOCATION-0000000000000001": privateLocationJSON,
	"SYNTHETIC_LOCATION-0000000000000002": publicLocationJSON,
}

func newResourceData(t *testing.T, raw map[string]any) *schema.ResourceData {
	t.Helper()
	return schema.TestResourceDataRaw(t, locations.DataSource().Schema, raw)
}

func TestDataSource_SchemaIsValid(t *testing.T) {
	assert.NoError(t, locations.DataSource().InternalValidate(nil, false))
}

func TestDataSource_RequiresExactlyOneOfIDOrName(t *testing.T) {
	ds := locations.DataSource()
	assert.Equal(t, []string{"id", "name"}, ds.Schema["id"].ExactlyOneOf)
	assert.Equal(t, []string{"id", "name"}, ds.Schema["name"].ExactlyOneOf)
}

func TestDataSourceReadWithClient_ByIDMapsAllPrivateFields(t *testing.T) {
	d := newResourceData(t, map[string]any{"id": "SYNTHETIC_LOCATION-0000000000000001"})

	diagnostics := locations.DataSourceReadWithClient(t.Context(), d, newMockClient(nil, allDetails, nil, nil))

	require.Empty(t, diagnostics)
	assert.Equal(t, "SYNTHETIC_LOCATION-0000000000000001", d.Id())
	expected := map[string]any{
		"id":                                    "SYNTHETIC_LOCATION-0000000000000001",
		"type":                                  "PRIVATE",
		"name":                                  "Linz Location",
		"auto_update_chromium":                  true,
		"availability_location_outage":          true,
		"availability_node_outage":              true,
		"availability_notifications_enabled":    true,
		"browser_execution_supported":           true,
		"city":                                  "Linz",
		"country_code":                          "AT",
		"country_name":                          "Austria",
		"deployment_type":                       "KUBERNETES",
		"fips_mode":                             "ENABLED",
		"geo_location_id":                       "GEOLOCATION-0000000000000001",
		"latitude":                              48.306351,
		"longitude":                             14.287399,
		"location_node_outage_delay_in_minutes": 5,
		"max_active_gate_count":                 5,
		"min_active_gate_count":                 2,
		"nam_execution_supported":               true,
		"node_names":                            map[string]any{"93302281": "node-a"},
		"node_size":                             "S",
		"region_code":                           "4",
		"region_name":                           "Upper Austria",
		"status":                                "ENABLED",
		"use_new_kubernetes_version":            true,
		"browser_type":                          "",
		"browser_version":                       "",
		"capabilities":                          []any{},
		"cloud_platform":                        "",
		"ips":                                   []any{},
		"stage":                                 "",
	}
	for k, v := range expected {
		assert.Equal(t, v, d.Get(k), k)
	}
	assert.Equal(t, []any{"93302281"}, d.Get("nodes").(*schema.Set).List())
}

func TestDataSourceReadWithClient_ByIDMapsAllPublicFields(t *testing.T) {
	d := newResourceData(t, map[string]any{"id": "SYNTHETIC_LOCATION-0000000000000002"})

	diagnostics := locations.DataSourceReadWithClient(t.Context(), d, newMockClient(nil, allDetails, nil, nil))

	require.Empty(t, diagnostics)
	expected := map[string]any{
		"id":              "SYNTHETIC_LOCATION-0000000000000002",
		"type":            "PUBLIC",
		"name":            "Amazon US East",
		"browser_type":    "Chrome",
		"browser_version": "69.0.3497.81",
		"capabilities":    []any{"BROWSER", "HTTP"},
		"city":            "Amazon US East (N. Virginia)",
		"cloud_platform":  "AMAZON_EC2",
		"country_code":    "US",
		"country_name":    "United States",
		"geo_location_id": "GEOLOCATION-0000000000000002",
		"ips":             []any{"134.189.153.97", "134.189.153.98"},
		"latitude":        39.0436,
		"longitude":       -77.4875,
		"region_code":     "VA",
		"region_name":     "Virginia",
		"stage":           "GA",
		"status":          "ENABLED",
	}
	for k, v := range expected {
		assert.Equal(t, v, d.Get(k), k)
	}
}

func TestDataSourceReadWithClient_ByIDDoesNotList(t *testing.T) {
	d := newResourceData(t, map[string]any{"id": "SYNTHETIC_LOCATION-0000000000000002"})
	client := newMockClient(nil, allDetails, nil, nil)
	client.ListLocationsFn = func(context.Context, synthetic.ListLocationsOptions) (coreapi.ListResponse, error) {
		t.Fatal("ListLocations must not be called for a lookup by id")
		return coreapi.ListResponse{}, nil
	}

	require.Empty(t, locations.DataSourceReadWithClient(t.Context(), d, client))
}

func TestDataSourceReadWithClient_ByIDNotFound(t *testing.T) {
	d := newResourceData(t, map[string]any{"id": "SYNTHETIC_LOCATION-UNKNOWN"})

	diagnostics := locations.DataSourceReadWithClient(t.Context(), d, newMockClient(nil, allDetails, nil, nil))

	assert.Equal(t, diag.Errorf(`no synthetic location found with id "SYNTHETIC_LOCATION-UNKNOWN"`), diagnostics)
	assert.Empty(t, d.Id())
}

func TestDataSourceReadWithClient_ByIDPropagatesOtherErrors(t *testing.T) {
	d := newResourceData(t, map[string]any{"id": "SYNTHETIC_LOCATION-0000000000000001"})
	client := newMockClient(nil, nil, nil, nil)
	client.GetLocationFn = func(context.Context, string) (coreapi.Response, error) {
		return coreapi.Response{}, assert.AnError
	}

	assert.Equal(t, diag.FromErr(assert.AnError), locations.DataSourceReadWithClient(t.Context(), d, client))
}

func TestDataSourceReadWithClient_ByNameGetsTheMatch(t *testing.T) {
	d := newResourceData(t, map[string]any{"name": "Amazon US East"})
	var gotOpts synthetic.ListLocationsOptions
	var gotIDs []string
	client := newMockClient([]string{
		summary("SYNTHETIC_LOCATION-0000000000000001", "Linz Location"),
		summary("SYNTHETIC_LOCATION-0000000000000002", "Amazon US East"),
	}, allDetails, &gotOpts, &gotIDs)

	diagnostics := locations.DataSourceReadWithClient(t.Context(), d, client)

	require.Empty(t, diagnostics)
	assert.Equal(t, synthetic.ListLocationsOptions{}, gotOpts)
	assert.Equal(t, []string{"SYNTHETIC_LOCATION-0000000000000002"}, gotIDs)
	assert.Equal(t, "SYNTHETIC_LOCATION-0000000000000002", d.Id())
	assert.Equal(t, "SYNTHETIC_LOCATION-0000000000000002", d.Get("id"))
	assert.Equal(t, "Chrome", d.Get("browser_type"))
}

func TestDataSourceReadWithClient_ByNameMatchesExactly(t *testing.T) {
	d := newResourceData(t, map[string]any{"name": "amazon us east"})
	client := newMockClient([]string{summary("SYNTHETIC_LOCATION-0000000000000002", "Amazon US East")}, allDetails, nil, nil)

	diagnostics := locations.DataSourceReadWithClient(t.Context(), d, client)

	assert.Equal(t, diag.Errorf(`no synthetic location found with name "amazon us east"`), diagnostics)
}

func TestDataSourceReadWithClient_ByNameNoMatch(t *testing.T) {
	d := newResourceData(t, map[string]any{"name": "missing"})
	var gotIDs []string
	client := newMockClient([]string{summary("SYNTHETIC_LOCATION-0000000000000001", "Linz Location")}, allDetails, nil, &gotIDs)

	diagnostics := locations.DataSourceReadWithClient(t.Context(), d, client)

	assert.Equal(t, diag.Errorf(`no synthetic location found with name "missing"`), diagnostics)
	assert.Empty(t, gotIDs)
	assert.Empty(t, d.Id())
}

func TestDataSourceReadWithClient_ByNameMultipleMatches(t *testing.T) {
	d := newResourceData(t, map[string]any{"name": "shared"})
	var gotIDs []string
	client := newMockClient([]string{
		summary("SYNTHETIC_LOCATION-A", "shared"),
		summary("SYNTHETIC_LOCATION-B", "other"),
		summary("SYNTHETIC_LOCATION-C", "shared"),
	}, allDetails, nil, &gotIDs)

	diagnostics := locations.DataSourceReadWithClient(t.Context(), d, client)

	assert.Equal(t, diag.Errorf(`found 2 synthetic locations named "shared" (ids: SYNTHETIC_LOCATION-A, SYNTHETIC_LOCATION-C); use id instead`), diagnostics)
	assert.Empty(t, gotIDs)
	assert.Empty(t, d.Id())
}

func TestDataSourceReadWithClient_ByNamePropagatesListError(t *testing.T) {
	d := newResourceData(t, map[string]any{"name": "any"})
	client := newMockClient(nil, nil, nil, nil)
	client.ListLocationsFn = func(context.Context, synthetic.ListLocationsOptions) (coreapi.ListResponse, error) {
		return coreapi.ListResponse{}, assert.AnError
	}

	assert.Equal(t, diag.FromErr(assert.AnError), locations.DataSourceReadWithClient(t.Context(), d, client))
}

func TestDataSourceReadWithClient_FailsOnInvalidJSON(t *testing.T) {
	d := newResourceData(t, map[string]any{"id": "X"})
	client := newMockClient(nil, map[string]string{"X": "not-valid-json"}, nil, nil)

	assert.True(t, locations.DataSourceReadWithClient(t.Context(), d, client).HasError())
}
