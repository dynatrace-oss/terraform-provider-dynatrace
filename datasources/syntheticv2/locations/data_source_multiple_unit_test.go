//go:build unit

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
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	coreapi "github.com/dynatrace/dynatrace-configuration-as-code-core/api"
	"github.com/dynatrace/dynatrace-configuration-as-code-core/clients/synthetic"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/datasources/syntheticv2/locations"
)

func newMultipleResourceData(t *testing.T, raw map[string]any) *schema.ResourceData {
	t.Helper()
	return schema.TestResourceDataRaw(t, locations.DataSourceMultiple().Schema, raw)
}

var bothSummaries = []string{
	summary("SYNTHETIC_LOCATION-0000000000000001", "Linz Location"),
	summary("SYNTHETIC_LOCATION-0000000000000002", "Amazon US East"),
}

func TestDataSourceMultiple_SchemaIsValid(t *testing.T) {
	assert.NoError(t, locations.DataSourceMultiple().InternalValidate(nil, false))
}

func TestDataSourceMultipleReadWithClient_PassesFiltersToTheClient(t *testing.T) {
	tests := []struct {
		name     string
		raw      map[string]any
		expected synthetic.ListLocationsOptions
	}{
		{name: "no filter", raw: map[string]any{}, expected: synthetic.ListLocationsOptions{}},
		{name: "cloud platform", raw: map[string]any{"cloud_platform": "AWS"}, expected: synthetic.ListLocationsOptions{CloudPlatform: "AWS"}},
		{name: "type", raw: map[string]any{"type": "PUBLIC"}, expected: synthetic.ListLocationsOptions{Type: "PUBLIC"}},
		{name: "capability", raw: map[string]any{"capability": "BROWSER"}, expected: synthetic.ListLocationsOptions{Capability: "BROWSER"}},
		{name: "name is not passed", raw: map[string]any{"name": "Linz Location"}, expected: synthetic.ListLocationsOptions{}},
		{
			name:     "all filters",
			raw:      map[string]any{"cloud_platform": "AZURE", "type": "PRIVATE", "capability": "HTTP", "name": "x"},
			expected: synthetic.ListLocationsOptions{CloudPlatform: "AZURE", Type: "PRIVATE", Capability: "HTTP"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var gotOpts synthetic.ListLocationsOptions

			diagnostics := locations.DataSourceMultipleReadWithClient(t.Context(), newMultipleResourceData(t, test.raw), newMockClient(nil, nil, &gotOpts, nil))

			require.Empty(t, diagnostics)
			assert.Equal(t, test.expected, gotOpts)
		})
	}
}

const publicSummaryJSON = `{
	"capabilities": ["BROWSER", "HTTP"],
	"cloudPlatform": "AMAZON_EC2",
	"geoCity": "Amazon US East (N. Virginia)",
	"geoContinent": "North America",
	"geoCountry": "United States",
	"geoLatitude": 39.0436,
	"geoLocationId": "GEOLOCATION-0000000000000002",
	"geoLongitude": -77.4875,
	"id": "SYNTHETIC_LOCATION-0000000000000002",
	"ips": ["134.189.153.97", "134.189.153.98"],
	"name": "Amazon US East",
	"stage": "GA",
	"status": "ENABLED",
	"type": "PUBLIC"
}`

const privateSummaryJSON = `{
	"deploymentType": "KUBERNETES",
	"geoCity": "Linz",
	"geoContinent": "Europe",
	"geoCountry": "Austria",
	"geoLatitude": 48.306351,
	"geoLocationId": "GEOLOCATION-0000000000000001",
	"geoLongitude": 14.287399,
	"id": "SYNTHETIC_LOCATION-0000000000000001",
	"lastModificationTimeMillis": 1700000000000,
	"name": "Linz Location",
	"nodes": ["93302281"],
	"status": "ENABLED",
	"type": "PRIVATE"
}`

func TestDataSourceMultipleReadWithClient_MapsListFieldsWithoutGettingLocations(t *testing.T) {
	d := newMultipleResourceData(t, map[string]any{})
	var gotIDs []string

	diagnostics := locations.DataSourceMultipleReadWithClient(t.Context(), d, newMockClient([]string{privateSummaryJSON, publicSummaryJSON}, allDetails, nil, &gotIDs))

	require.Empty(t, diagnostics)
	assert.Empty(t, gotIDs)
	assert.Equal(t, "synthetic-v2-locations", d.Id())
	assert.Equal(t, []any{
		map[string]any{
			"capabilities":                  []any{},
			"cloud_platform":                "",
			"deployment_type":               "KUBERNETES",
			"geo_city":                      "Linz",
			"geo_continent":                 "Europe",
			"geo_country":                   "Austria",
			"geo_latitude":                  48.306351,
			"geo_location_id":               "GEOLOCATION-0000000000000001",
			"geo_longitude":                 14.287399,
			"id":                            "SYNTHETIC_LOCATION-0000000000000001",
			"ips":                           []any{},
			"last_modification_time_millis": 1700000000000,
			"name":                          "Linz Location",
			"nodes":                         []any{"93302281"},
			"stage":                         "",
			"status":                        "ENABLED",
			"type":                          "PRIVATE",
		},
		map[string]any{
			"capabilities":                  []any{"BROWSER", "HTTP"},
			"cloud_platform":                "AMAZON_EC2",
			"deployment_type":               "",
			"geo_city":                      "Amazon US East (N. Virginia)",
			"geo_continent":                 "North America",
			"geo_country":                   "United States",
			"geo_latitude":                  39.0436,
			"geo_location_id":               "GEOLOCATION-0000000000000002",
			"geo_longitude":                 -77.4875,
			"id":                            "SYNTHETIC_LOCATION-0000000000000002",
			"ips":                           []any{"134.189.153.97", "134.189.153.98"},
			"last_modification_time_millis": 0,
			"name":                          "Amazon US East",
			"nodes":                         []any{},
			"stage":                         "GA",
			"status":                        "ENABLED",
			"type":                          "PUBLIC",
		},
	}, d.Get("locations"))
}

func TestDataSourceMultipleReadWithClient_FiltersByExactName(t *testing.T) {
	d := newMultipleResourceData(t, map[string]any{"name": "Amazon US East"})
	summaries := append(slices.Clone(bothSummaries), summary("SYNTHETIC_LOCATION-0000000000000003", "amazon us east"))

	diagnostics := locations.DataSourceMultipleReadWithClient(t.Context(), d, newMockClient(summaries, nil, nil, nil))

	require.Empty(t, diagnostics)
	assert.Equal(t, 1, d.Get("locations.#"))
	assert.Equal(t, "SYNTHETIC_LOCATION-0000000000000002", d.Get("locations.0.id"))
}

func TestDataSourceMultipleReadWithClient_ReturnsEmptyListWhenNothingMatches(t *testing.T) {
	d := newMultipleResourceData(t, map[string]any{"name": "missing"})

	diagnostics := locations.DataSourceMultipleReadWithClient(t.Context(), d, newMockClient(bothSummaries, nil, nil, nil))

	assert.Empty(t, diagnostics)
	assert.Equal(t, "synthetic-v2-locations", d.Id())
	assert.Equal(t, []any{}, d.Get("locations"))
}

func TestDataSourceMultipleReadWithClient_ReturnsEmptyListWhenNoLocationsAreListed(t *testing.T) {
	d := newMultipleResourceData(t, map[string]any{})

	diagnostics := locations.DataSourceMultipleReadWithClient(t.Context(), d, newMockClient(nil, nil, nil, nil))

	assert.Empty(t, diagnostics)
	assert.Equal(t, "synthetic-v2-locations", d.Id())
	assert.Equal(t, []any{}, d.Get("locations"))
}

func TestDataSourceMultipleReadWithClient_PropagatesListError(t *testing.T) {
	d := newMultipleResourceData(t, map[string]any{})
	client := newMockClient(nil, nil, nil, nil)
	client.ListLocationsFn = func(context.Context, synthetic.ListLocationsOptions) (coreapi.ListResponse, error) {
		return coreapi.ListResponse{}, assert.AnError
	}

	assert.Equal(t, diag.FromErr(assert.AnError), locations.DataSourceMultipleReadWithClient(t.Context(), d, client))
	assert.Empty(t, d.Id())
}
